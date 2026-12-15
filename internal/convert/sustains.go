package convert

import (
	"fmt"
	"math"
	"sort"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
	"github.com/matepore/Chart-and-TRK-Converter/internal/timing"
)

const OverlappingSustainGapSeconds = 0.080

// FixOverlappingSustains shortens sustains so each one ends at least gapSeconds
// before the next note in the same lane. Notes and tempo events are not moved.
func FixOverlappingSustains(source *chart.Chart, gapSeconds float64) error {
	if source == nil { return fmt.Errorf("chart is nil") }
	if math.IsNaN(gapSeconds) || math.IsInf(gapSeconds, 0) || gapSeconds < 0 { return fmt.Errorf("sustain gap must be finite and non-negative") }
	events := make([]timing.TickTempoEvent, len(source.Tempos))
	for i, tempo := range source.Tempos { events[i] = timing.TickTempoEvent{Tick:tempo.Tick, BPM:tempo.BPM} }
	tempoMap, err := timing.NewTickTempoMap(events, source.Resolution)
	if err != nil { return fmt.Errorf("build tempo map for sustain correction: %w", err) }
	for difficulty, notes := range source.Difficulties {
		sort.SliceStable(notes, func(i,j int) bool {
			if notes[i].Tick != notes[j].Tick { return notes[i].Tick < notes[j].Tick }
			return notes[i].Lane < notes[j].Lane
		})
		nextByIndex := make([]int, len(notes))
		lastByLane := [5]int{-1,-1,-1,-1,-1}
		for i := len(notes)-1; i >= 0; i-- {
			if notes[i].Lane < 0 || notes[i].Lane > 4 || notes[i].Tick < 0 || notes[i].SustainTicks < 0 {
				return fmt.Errorf("invalid %s note %d while correcting sustains", difficulty, i+1)
			}
			nextByIndex[i] = lastByLane[notes[i].Lane]
			lastByLane[notes[i].Lane] = i
		}
		for i := range notes {
			if notes[i].SustainTicks <= 0 || nextByIndex[i] < 0 { continue }
			next := nextByIndex[i]
			if notes[i].Tick > int64(^uint64(0)>>1)-notes[i].SustainTicks { return fmt.Errorf("invalid %s sustain endpoint at tick %d", difficulty, notes[i].Tick) }
			endTick := notes[i].Tick + notes[i].SustainTicks
			endSeconds, e1 := tempoMap.SecondsAtTick(endTick)
			nextSeconds, e2 := tempoMap.SecondsAtTick(notes[next].Tick)
			if e1 != nil || e2 != nil { return fmt.Errorf("correct %s sustain at tick %d: %w", difficulty, notes[i].Tick, firstSustainError(e1,e2)) }
			targetEnd := nextSeconds-gapSeconds
			if endSeconds <= targetEnd { continue }
			if targetEnd <= 0 { notes[i].SustainTicks = 0; continue }
			targetTick, tickErr := tempoMap.TickAtSeconds(targetEnd)
			if tickErr != nil { return fmt.Errorf("convert corrected %s sustain endpoint: %w", difficulty, tickErr) }
			// TickAtSeconds rounds to the nearest tick. Move back if rounding
			// would leave less than the requested real-time gap.
			actualEnd, endErr := tempoMap.SecondsAtTick(targetTick)
			if endErr != nil { return fmt.Errorf("validate corrected %s sustain endpoint: %w", difficulty, endErr) }
			if actualEnd > targetEnd && targetTick > 0 { targetTick-- }
			if targetTick <= notes[i].Tick { notes[i].SustainTicks = 0 } else { notes[i].SustainTicks = targetTick-notes[i].Tick }
		}
		source.Difficulties[difficulty] = notes
	}
	return nil
}


func firstSustainError(first, second error) error {
	if first != nil { return first }
	return second
}
