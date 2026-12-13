// Package convert maps parsed Chiptune Champion tracks into the intermediate chart model.
package convert

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
	"github.com/matepore/Chart-and-TRK-Converter/internal/timing"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

var (
	ErrNilTrack               = errors.New("source track is nil")
	ErrSustainBelowResolution = errors.New("positive sustain is shorter than the chart tick resolution")
	ErrInvalidSourceNote      = errors.New("source note contains invalid data")
)

// Convert converts all available difficulties to chart ticks. Tick zero is
// anchored at the first stored BPM marker. Chiptune Champion has already applied
// its editor pixel offset to the stored timestamps, so do not apply it again.
// The first stored BPM time is retained as a candidate Clone Hero [Song] Offset;
// its playback semantics still require validation in Clone Hero.
func Convert(source *trk.Track) (*chart.Chart, error) {
	if source == nil {
		return nil, ErrNilTrack
	}
	if len(source.BPMChanges) == 0 {
		return nil, timing.ErrNoTempoEvents
	}

	sourceTempos := make([]timing.TempoEvent, len(source.BPMChanges))
	for i, event := range source.BPMChanges {
		sourceTempos[i] = timing.TempoEvent{Time: event.Time, BPM: event.BPM}
	}
	tempoMap, err := timing.NewTempoMap(sourceTempos, timing.DefaultResolution)
	if err != nil {
		return nil, fmt.Errorf("build source tempo map: %w", err)
	}

	result := &chart.Chart{
		SourceOriginSeconds:      tempoMap.OriginTimeSeconds(),
		SourceAudioOffsetSeconds: tempoMap.OriginTimeSeconds(),
		Resolution:               timing.DefaultResolution,
		Difficulties: map[chart.Difficulty][]chart.Note{
			chart.Rookie: {},
			chart.Medium: {},
			chart.Expert: {},
		},
		Tempos: make([]chart.TempoChange, len(sourceTempos)),
	}
	for i, event := range sourceTempos {
		tick, tickErr := tempoMap.TickAt(event.Time)
		if tickErr != nil {
			return nil, fmt.Errorf("convert BPM event %d at %.9f seconds: %w", i, event.Time, tickErr)
		}
		result.Tempos[i] = chart.TempoChange{Tick: tick, BPM: event.BPM}
	}

	difficultyMap := []struct {
		source trk.Difficulty
		target chart.Difficulty
	}{
		{trk.Rookie, chart.Rookie},
		{trk.Medium, chart.Medium},
		{trk.Expert, chart.Expert},
	}
	for _, difficulty := range difficultyMap {
		sourceNotes := source.Difficulties[difficulty.source]
		converted := make([]chart.Note, 0, len(sourceNotes))
		for i, note := range sourceNotes {
			if math.IsNaN(note.Time) || math.IsInf(note.Time, 0) ||
				math.IsNaN(note.Sustain) || math.IsInf(note.Sustain, 0) ||
				note.Sustain < 0 || note.Lane < 0 || note.Lane > 4 ||
				(note.Strum != -1 && note.Strum != 0 && note.Strum != 1) {
				return nil, fmt.Errorf("%w: %s note %d (time=%v, lane=%d, sustain=%v, strum=%d)",
					ErrInvalidSourceNote, difficulty.source, i, note.Time, note.Lane, note.Sustain, note.Strum)
			}
			endTime := note.Time + note.Sustain
			if math.IsInf(endTime, 0) || math.IsNaN(endTime) {
				return nil, fmt.Errorf("%w: %s note %d sustain endpoint overflows", ErrInvalidSourceNote, difficulty.source, i)
			}

			startTick, tickErr := tempoMap.TickAt(note.Time)
			if tickErr != nil {
				return nil, fmt.Errorf("convert %s note %d at %.9f seconds: %w", difficulty.source, i, note.Time, tickErr)
			}

			sustainTicks := int64(0)
			if note.Sustain > 0 {
				endTick, endErr := tempoMap.TickAt(endTime)
				if endErr != nil {
					return nil, fmt.Errorf("convert %s note %d sustain endpoint at %.9f seconds: %w", difficulty.source, i, endTime, endErr)
				}
				sustainTicks = endTick - startTick
				if sustainTicks <= 0 {
					return nil, fmt.Errorf("%w: %s note %d (%.9f seconds)", ErrSustainBelowResolution, difficulty.source, i, note.Sustain)
				}
			}

			converted = append(converted, chart.Note{
				Tick:            startTick,
				Lane:            note.Lane,
				SustainTicks:    sustainTicks,
				SourceStrumMode: note.Strum,
			})
		}

		// Sort a new slice, leaving the parsed source track untouched. Stable
		// sorting preserves the source order of notes that land on one tick.
		sort.SliceStable(converted, func(i, j int) bool {
			return converted[i].Tick < converted[j].Tick
		})
		result.Difficulties[difficulty.target] = converted
	}

	return result, nil
}
