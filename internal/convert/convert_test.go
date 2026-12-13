package convert

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
	"github.com/matepore/Chart-and-TRK-Converter/internal/timing"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

func TestConvertMapsTempoChangesAndSustainAcrossTempoChange(t *testing.T) {
	source := &trk.Track{
		BPMChanges: []trk.BPMChange{{Time: .1, BPM: 120}, {Time: 1.1, BPM: 60}},
		Difficulties: map[trk.Difficulty][]trk.Note{
			trk.Expert: {
				{Time: .6, Lane: 3, Sustain: 1, Strum: -1},
				{Time: 1.6, Lane: 1, Sustain: 0, Strum: 0},
				{Time: .6, Lane: 0, Sustain: 0, Strum: 1},
			},
		},
		Offset: 47, HasOffset: true,
	}

	got, err := Convert(source)
	if err != nil { t.Fatal(err) }
	if got.Resolution != 192 { t.Errorf("resolution = %d", got.Resolution) }
	if got.SourceOriginSeconds != .1 { t.Errorf("source origin = %v, want 0.1", got.SourceOriginSeconds) }
	if !reflect.DeepEqual(got.Tempos, []chart.TempoChange{{Tick: 0, BPM: 120}, {Tick: 384, BPM: 60}}) {
		t.Errorf("tempo changes = %#v", got.Tempos)
	}

	notes := got.Difficulties[chart.Expert]
	want := []chart.Note{
		{Tick: 192, Lane: 3, SustainTicks: 288, SourceStrumMode: -1},
		{Tick: 192, Lane: 0, SustainTicks: 0, SourceStrumMode: 1},
		{Tick: 480, Lane: 1, SustainTicks: 0, SourceStrumMode: 0},
	}
	if !reflect.DeepEqual(notes, want) { t.Errorf("notes = %#v, want %#v", notes, want) }

	// Conversion sorts a separate collection and does not reorder source data.
	if source.Difficulties[trk.Expert][0].Time != .6 || source.Difficulties[trk.Expert][1].Time != 1.6 {
		t.Fatal("source note order was modified")
	}
}

func TestConvertReconstructsAudioOriginFromEditorPixelOffset(t *testing.T) {
	source := &trk.Track{
		BPMChanges: []trk.BPMChange{{Time: .31333333333333335, BPM: 100}},
		Difficulties: map[trk.Difficulty][]trk.Note{
			trk.Expert: {{Time: 9.915833333333333, Lane: 2}},
		},
		Offset: 47, HasOffset: true,
	}
	got, err := Convert(source)
	if err != nil { t.Fatal(err) }
	if got.Difficulties[chart.Expert][0].Tick != 3073 {
		t.Errorf("note tick = %d, want 3073", got.Difficulties[chart.Expert][0].Tick)
	}
	wantOffset := .31333333333333335 - 47.0/180.0
	if math.Abs(got.SourceAudioOffsetSeconds-wantOffset) > 1e-12 {
		t.Errorf("candidate audio offset = %.12f, want %.12f", got.SourceAudioOffsetSeconds, wantOffset)
	}
}

func TestConvertRejectsNilOrInvalidSource(t *testing.T) {
	if _, err := Convert(nil); !errors.Is(err, ErrNilTrack) { t.Errorf("nil track error = %v", err) }
	if _, err := Convert(&trk.Track{}); !errors.Is(err, timing.ErrNoTempoEvents) { t.Errorf("missing BPM error = %v", err) }
}

func TestConvertRejectsNotesBeforeMusicalOrigin(t *testing.T) {
	source := &trk.Track{
		BPMChanges: []trk.BPMChange{{Time: 1, BPM: 120}},
		Difficulties: map[trk.Difficulty][]trk.Note{
			trk.Expert: {{Time: .5, Lane: 0}},
		},
	}
	_, err := Convert(source)
	if !errors.Is(err, timing.ErrTimeBeforeOrigin) { t.Fatalf("got %v, want ErrTimeBeforeOrigin", err) }
}

func TestConvertRejectsSustainThatCollapsesToZeroTicks(t *testing.T) {
	source := &trk.Track{
		BPMChanges: []trk.BPMChange{{Time: 0, BPM: 40}},
		Difficulties: map[trk.Difficulty][]trk.Note{
			trk.Expert: {{Time: 1, Lane: 0, Sustain: .0001}},
		},
	}
	_, err := Convert(source)
	if !errors.Is(err, ErrSustainBelowResolution) { t.Fatalf("got %v, want ErrSustainBelowResolution", err) }
}

func TestConvertInitializesMissingDifficulties(t *testing.T) {
	source := &trk.Track{BPMChanges: []trk.BPMChange{{Time: 0, BPM: 120}}}
	got, err := Convert(source)
	if err != nil { t.Fatal(err) }
	for _, difficulty := range []chart.Difficulty{chart.Rookie, chart.Medium, chart.Expert} {
		if notes, ok := got.Difficulties[difficulty]; !ok || len(notes) != 0 {
			t.Errorf("%s = %#v (present %v), want empty list", difficulty, notes, ok)
		}
	}
}
