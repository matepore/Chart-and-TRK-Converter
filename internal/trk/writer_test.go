package trk

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
)

func TestWriteRoundTripsThroughReaderAndUsesAutoStrum(t *testing.T) {
	source := &chart.Chart{
		Resolution: 192,
		Tempos: []chart.TempoChange{{Tick:384,BPM:90},{Tick:0,BPM:120}},
		Difficulties: map[chart.Difficulty][]chart.Note{
			chart.Rookie: {{Tick:192,Lane:0}},
			chart.Expert: {{Tick:192,Lane:2,SustainTicks:96,SourceStrumMode:-1}},
		},
	}
	var output bytes.Buffer
	if err := Write(&output, source); err != nil { t.Fatal(err) }
	if !strings.HasPrefix(output.String(), "[Track]\r\nbpm=") { t.Fatalf("unexpected TRK text: %q", output.String()[:min(30,output.Len())]) }
	parsed, err := Parse(strings.NewReader(output.String()))
	if err != nil { t.Fatal(err) }
	if len(parsed.BPMChanges) != 2 || parsed.BPMChanges[0].Time != 0 || parsed.BPMChanges[1].BPM != 90 { t.Fatalf("BPM events = %#v", parsed.BPMChanges) }
	if len(parsed.Difficulties[Expert]) != 1 { t.Fatalf("expert notes = %#v", parsed.Difficulties[Expert]) }
	note := parsed.Difficulties[Expert][0]
	if note.Lane != 2 || note.Strum != 0 || math.Abs(note.Sustain-.25) > 1e-9 { t.Fatalf("round-tripped note = %#v", note) }
	if len(parsed.Difficulties[Rookie]) != 1 || parsed.Difficulties[Rookie][0].Strum != 0 { t.Fatalf("rookie notes = %#v", parsed.Difficulties[Rookie]) }
}

func TestWriteOmitsEmptyDifficultyGrids(t *testing.T) {
	var output bytes.Buffer
	source := &chart.Chart{Resolution:192,Tempos:[]chart.TempoChange{{Tick:0,BPM:120}}}
	if err:=Write(&output,source);err!=nil{t.Fatal(err)}
	if strings.Contains(output.String(),"rookie=") || strings.Contains(output.String(),"medium=") || strings.Contains(output.String(),"expert=") {
		t.Fatalf("empty difficulty keys should be omitted: %s",output.String())
	}
}

func TestWriteRejectsNilInputs(t *testing.T) {
	if err:=Write(nil,&chart.Chart{});err!=ErrNilTRKWriter{t.Fatalf("got %v",err)}
	if err:=Write(&bytes.Buffer{},nil);err!=ErrNilChartForWrite{t.Fatalf("got %v",err)}
}
