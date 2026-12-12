package trk

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"testing"
)

func encodeTestGrid(width, height int, values []float64) string {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, SupportedVersion)
	_ = binary.Write(&b, binary.LittleEndian, uint32(width))
	_ = binary.Write(&b, binary.LittleEndian, uint32(height))
	for _, value := range values {
		_ = binary.Write(&b, binary.LittleEndian, uint32(0))
		_ = binary.Write(&b, binary.LittleEndian, value)
	}
	return hex.EncodeToString(b.Bytes())
}

func noteGrid(columns ...[]float64) string {
	values := make([]float64, 0, len(columns)*4)
	for _, column := range columns { values = append(values, column...) }
	return encodeTestGrid(len(columns), 4, values)
}

func bpmGrid(events ...BPMChange) string {
	times, bpms := make([]float64, len(events)), make([]float64, len(events))
	for i, event := range events { times[i], bpms[i] = event.Time, event.BPM }
	return encodeTestGrid(2, len(events), append(times, bpms...))
}

func TestParseTrackAndPreserveGridValues(t *testing.T) {
	raw := fmt.Sprintf("[Track]\noffset=\"47.000000\"\nbpm=\"%s\"\nexpert=\"%s\"\n",
		bpmGrid(BPMChange{.31333333333333335,100}, BPMChange{10,125}),
		noteGrid([]float64{-1,-1,-1,-1}, []float64{9.915833333333333,2,.25,-1}, []float64{10.1,4,0,0}),
	)
	track, err := Parse(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if track.Version != SupportedVersion { t.Errorf("version = %d", track.Version) }
	if !track.HasOffset || track.Offset != 47 { t.Errorf("offset = %v, present %v",track.Offset,track.HasOffset) }
	if len(track.BPMChanges) != 2 || track.BPMChanges[0].Time != .31333333333333335 || track.BPMChanges[1].BPM != 125 {
		t.Errorf("unexpected BPM map: %#v",track.BPMChanges)
	}
	if len(track.Difficulties[Expert]) != 2 { t.Fatalf("expert notes = %d, want 2",len(track.Difficulties[Expert])) }
	first := track.Difficulties[Expert][0]
	if first.Time != 9.915833333333333 || first.Lane != 2 || first.Sustain != .25 || first.Strum != -1 {
		t.Errorf("unexpected first note: %#v",first)
	}
	if len(track.Difficulties[Rookie]) != 0 || len(track.Difficulties[Medium]) != 0 {
		t.Errorf("missing difficulties should be empty: %#v",track.Difficulties)
	}
}

func TestParseAllowsMissingOffsetAndDifficulties(t *testing.T) {
	raw := fmt.Sprintf("[Track]\nbpm=\"%s\"\n", bpmGrid(BPMChange{0,120}))
	track, err := Parse(strings.NewReader(raw))
	if err != nil { t.Fatal(err) }
	if track.HasOffset { t.Fatal("offset should not be marked present") }
	for _, d := range []Difficulty{Rookie,Medium,Expert} {
		if len(track.Difficulties[d]) != 0 { t.Errorf("%s should be empty",d) }
	}
}

func TestParseRejectsMalformedFiles(t *testing.T) {
	validBPM := bpmGrid(BPMChange{0,120})
	cases := []struct{name, input string}{
		{"missing section", "offset=0\n"},
		{"missing bpm", "[Track]\noffset=\"0\"\n"},
		{"bad hex", "[Track]\nbpm=\"xyz\"\n"},
		{"bad offset", fmt.Sprintf("[Track]\nbpm=\"%s\"\noffset=\"abc\"\n",validBPM)},
		{"unsorted bpm", fmt.Sprintf("[Track]\nbpm=\"%s\"\n",bpmGrid(BPMChange{1,120},BPMChange{0,120}))},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T){ if _,err:=Parse(strings.NewReader(tc.input)); err==nil { t.Fatal("expected error") } })
	}
}

func TestParseRejectsInvalidNoteData(t *testing.T) {
	validBPM := bpmGrid(BPMChange{0,120})
	cases := []struct{name string; note []float64}{
		{"invalid lane", []float64{1,5,0,0}},
		{"fractional lane", []float64{1,1.5,0,0}},
		{"negative sustain", []float64{1,1,-.1,0}},
		{"invalid strum", []float64{1,1,0,2}},
		{"nonfinite time", []float64{math.NaN(),1,0,0}},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T){
			raw:=fmt.Sprintf("[Track]\nbpm=\"%s\"\nexpert=\"%s\"\n",validBPM,noteGrid([]float64{-1,-1,-1,-1},tc.note))
			if _,err:=Parse(strings.NewReader(raw)); err==nil { t.Fatal("expected error") }
		})
	}
}

func TestDecodeGridRejectsUnsupportedCellTagAndVersion(t *testing.T) {
	header:=[]byte{0x59,0x02,0,0,1,0,0,0,1,0,0,0}
	for _, tc:=range []struct{name string; mutate func([]byte)}{
		{"unsupported version",func(b []byte){binary.LittleEndian.PutUint32(b,999)}},
		{"unsupported cell tag",func(b []byte){binary.LittleEndian.PutUint32(b[12:16],7)}},
	} {
		t.Run(tc.name,func(t *testing.T){
			b:=append([]byte(nil),header...)
			b=append(b,make([]byte,12)...)
			tc.mutate(b)
			if _,err:=decodeGrid(hex.EncodeToString(b));err==nil{t.Fatal("expected error")}
		})
	}
}

func TestDecodeNotesPreservesUnsortedSourceColumns(t *testing.T) {
	grid := &grid{
		version: SupportedVersion,
		width:   3,
		height:  4,
		cells: []float64{
			-1, -1, -1, -1, // Sentinel column.
			2.0, 1, 0, 0, // First serialized note.
			1.0, 3, 0, -1, // Earlier note stored in a later column.
		},
	}

	notes, err := decodeNotes(grid)
	if err != nil {
		t.Fatalf("decodeNotes rejected source column order: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("got %d notes, want 2", len(notes))
	}
	if notes[0].Time != 2.0 || notes[1].Time != 1.0 {
		t.Fatalf("source order was not preserved: %#v", notes)
	}
}
