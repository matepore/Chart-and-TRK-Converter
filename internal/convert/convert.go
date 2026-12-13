// Package convert maps parsed Chiptune Champion tracks into the intermediate chart model.
package convert

import (
	"errors"
	"fmt"
	"sort"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
	"github.com/matepore/Chart-and-TRK-Converter/internal/timing"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

var (
	ErrNilTrack              = errors.New("source track is nil")
	ErrSustainBelowResolution = errors.New("positive sustain is shorter than the chart tick resolution")
)

// Convert converts all available difficulties to chart ticks. Tick zero is
// anchored at the first stored source BPM marker. Chiptune Champion applies its
// editor pixel offset to all stored note and BPM times, so the original audio
// origin is recovered by subtracting offset / 180 seconds. The resulting value
// is a candidate Clone Hero [Song] Offset; playback validation is still required.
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
		SourceOriginSeconds: tempoMap.OriginTimeSeconds(),
		SourceAudioOffsetSeconds: tempoMap.OriginTimeSeconds(),
		Resolution: timing.DefaultResolution,
		Difficulties: map[chart.Difficulty][]chart.Note{
			chart.Rookie: {},
			chart.Medium: {},
			chart.Expert: {},
		},
		Tempos: make([]chart.TempoChange, len(sourceTempos)),
	}
	if source.HasOffset {
		result.SourceAudioOffsetSeconds -= source.Offset / 180.0
	}

	for i, event := range sourceTempos {
		tick, tickErr := tempoMap.TickAt(event.Time)
		if tickErr != nil {
			return nil, fmt.Errorf("convert BPM event %d: %w", i, tickErr)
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
			startTick, tickErr := tempoMap.TickAt(note.Time)
			if tickErr != nil {
				return nil, fmt.Errorf("convert %s note %d start: %w", difficulty.source, i, tickErr)
			}

			sustainTicks := int64(0)
			if note.Sustain > 0 {
				endTick, endErr := tempoMap.TickAt(note.Time + note.Sustain)
				if endErr != nil {
					return nil, fmt.Errorf("convert %s note %d sustain end: %w", difficulty.source, i, endErr)
				}
				sustainTicks = endTick - startTick
				if sustainTicks <= 0 {
					return nil, fmt.Errorf("%w: %s note %d", ErrSustainBelowResolution, difficulty.source, i)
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
