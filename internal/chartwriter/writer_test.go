package chartwriter

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"strconv"
	"testing"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
)

func TestWriteProducesCloneHeroChart(t *testing.T) {
	source := &chart.Chart{
		Resolution: 192,
		Tempos: []chart.TempoChange{{Tick: 384, BPM: 100.1254}, {Tick: 0, BPM: 120}},
		Difficulties: map[chart.Difficulty][]chart.Note{
			chart.Rookie: {{Tick: 192, Lane: 0}},
			chart.Medium: {{Tick: 96, Lane: 2, SustainTicks: 48}},
			chart.Expert: {{Tick: 192, Lane: 3, SustainTicks: 96}, {Tick: 0, Lane: 4}, {Tick: 192, Lane: 1}},
		},
	}
	var output bytes.Buffer
	err := Write(&output, source, Options{Name: "A Song", Artist: "An Artist", Charter: "Converter"})
	if err != nil { t.Fatal(err) }
	got := output.String()
	for _, expected := range []string{
		"[Song]\r\n{\r\n  Name = \"A Song\"\r\n  Artist = \"An Artist\"\r\n  Charter = \"Converter\"\r\n  Offset = 0\r\n  Resolution = 192\r\n}",
		"[SyncTrack]\r\n{\r\n  0 = TS 4\r\n  0 = B 120000\r\n  384 = B 100125\r\n}",
		"[Events]\r\n{\r\n}",
		"[EasySingle]\r\n{\r\n  192 = N 0 0\r\n}",
		"[MediumSingle]\r\n{\r\n  96 = N 2 48\r\n}",
		"[ExpertSingle]\r\n{\r\n  0 = N 4 0\r\n  192 = N 1 0\r\n  192 = N 3 96\r\n}",
	} {
		if !strings.Contains(got, expected) { t.Errorf("missing expected block:\n%s\n--- output ---\n%s", expected, got) }
	}
}

func TestWriteEscapesMetadata(t *testing.T) {
	var output bytes.Buffer
	name := `Quote " and slash \\`
	err := Write(&output, &chart.Chart{Resolution: 192, Tempos: []chart.TempoChange{{Tick: 0, BPM: 120}}}, Options{Name: name})
	if err != nil { t.Fatal(err) }
	expected := "Name = " + strconv.Quote(name)
	if !strings.Contains(output.String(), expected) { t.Errorf("metadata was not safely quoted: expected %q in %s", expected, output.String()) }
}

func TestWriteRejectsInvalidInputs(t *testing.T) {
	valid := &chart.Chart{Resolution: 192, Tempos: []chart.TempoChange{{Tick: 0, BPM: 120}}}
	tests := []struct { name string; source *chart.Chart; options Options; want error }{
		{"nil chart", nil, Options{}, ErrNilChart},
		{"bad resolution", &chart.Chart{Tempos: valid.Tempos}, Options{}, ErrInvalidResolution},
		{"no tempo", &chart.Chart{Resolution: 192}, Options{}, ErrNoTempos},
		{"invalid offset", valid, Options{OffsetSeconds: math.Inf(1)}, ErrInvalidOffset},
		{"metadata newline", valid, Options{Name: "bad\nname"}, ErrInvalidMetadata},
		{"negative tempo tick", &chart.Chart{Resolution: 192, Tempos: []chart.TempoChange{{Tick: -1, BPM: 120}}}, Options{}, ErrInvalidTempo},
		{"tempo tick collision", &chart.Chart{Resolution: 192, Tempos: []chart.TempoChange{{Tick: 0, BPM: 120}, {Tick: 0, BPM: 100}}}, Options{}, ErrTempoTickCollision},
		{"invalid lane", &chart.Chart{Resolution: 192, Tempos: valid.Tempos, Difficulties: map[chart.Difficulty][]chart.Note{chart.Expert: {{Tick: 0, Lane: 5}}}}, Options{}, ErrInvalidNote},
		{"duplicate note lane", &chart.Chart{Resolution: 192, Tempos: valid.Tempos, Difficulties: map[chart.Difficulty][]chart.Note{chart.Expert: {{Tick: 10, Lane: 2}, {Tick: 10, Lane: 2}}}}, Options{}, ErrDuplicateNoteLane},
		{"sustain tick overflow", &chart.Chart{Resolution: 192, Tempos: valid.Tempos, Difficulties: map[chart.Difficulty][]chart.Note{chart.Expert: {{Tick: math.MaxInt64, Lane: 2, SustainTicks: 1}}}}, Options{}, ErrInvalidNote},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			err := Write(&output, test.source, test.options)
			if !errors.Is(err, test.want) { t.Fatalf("got %v, want %v", err, test.want) }
		})
	}
}

func TestWriteDoesNotMutateSourceSlices(t *testing.T) {
	source := &chart.Chart{
		Resolution: 192,
		Tempos: []chart.TempoChange{{Tick: 384, BPM: 100}, {Tick: 0, BPM: 120}},
		Difficulties: map[chart.Difficulty][]chart.Note{chart.Expert: {{Tick: 192, Lane: 2}, {Tick: 0, Lane: 0}}},
	}
	var output bytes.Buffer
	if err := Write(&output, source, Options{}); err != nil { t.Fatal(err) }
	if source.Tempos[0].Tick != 384 || source.Difficulties[chart.Expert][0].Tick != 192 { t.Fatal("writer modified source chart slices") }
}

func TestWriteRejectsNilWriter(t *testing.T) {
	err := Write(nil, &chart.Chart{Resolution: 192, Tempos: []chart.TempoChange{{Tick: 0, BPM: 120}}}, Options{})
	if !errors.Is(err, ErrNilWriter) {
		t.Fatalf("got %v, want ErrNilWriter", err)
	}
}
