package timing

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// TickTempoEvent describes a tempo change at an absolute chart tick.
type TickTempoEvent struct {
	Tick int64
	BPM  float64
}

// TickTempoMap converts chart ticks to elapsed seconds and back.
type TickTempoMap struct {
	events     []TickTempoEvent
	seconds    []float64
	resolution int
}

var ErrInvalidTickTempoMap = errors.New("invalid tick tempo map")

func NewTickTempoMap(events []TickTempoEvent, resolution int) (*TickTempoMap, error) {
	if resolution <= 0 || len(events) == 0 {
		return nil, fmt.Errorf("%w: positive resolution and at least one tempo are required", ErrInvalidTickTempoMap)
	}
	copied := append([]TickTempoEvent(nil), events...)
	sort.SliceStable(copied, func(i, j int) bool { return copied[i].Tick < copied[j].Tick })
	if copied[0].Tick != 0 {
		return nil, fmt.Errorf("%w: first tempo must be at tick zero", ErrInvalidTickTempoMap)
	}
	seconds := make([]float64, len(copied))
	for i, event := range copied {
		if event.Tick < 0 || math.IsNaN(event.BPM) || math.IsInf(event.BPM, 0) || event.BPM <= 0 {
			return nil, fmt.Errorf("%w: tempo %d has tick %d and BPM %v", ErrInvalidTickTempoMap, i+1, event.Tick, event.BPM)
		}
		if i > 0 {
			if event.Tick <= copied[i-1].Tick {
				return nil, fmt.Errorf("%w: duplicate tempo tick %d", ErrInvalidTickTempoMap, event.Tick)
			}
			delta := float64(event.Tick-copied[i-1].Tick) * 60 / (float64(resolution) * copied[i-1].BPM)
			seconds[i] = seconds[i-1] + delta
			if math.IsInf(seconds[i], 0) || math.IsNaN(seconds[i]) {
				return nil, ErrTickOverflow
			}
		}
	}
	return &TickTempoMap{events: copied, seconds: seconds, resolution: resolution}, nil
}

func (m *TickTempoMap) SecondsAtTick(tick int64) (float64, error) {
	if m == nil || tick < 0 {
		return 0, ErrInvalidTickTempoMap
	}
	i := sort.Search(len(m.events), func(i int) bool { return m.events[i].Tick > tick }) - 1
	if i < 0 {
		return 0, ErrInvalidTickTempoMap
	}
	seconds := m.seconds[i] + float64(tick-m.events[i].Tick)*60/(float64(m.resolution)*m.events[i].BPM)
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0, ErrTickOverflow
	}
	return seconds, nil
}

func (m *TickTempoMap) TickAtSeconds(seconds float64) (int64, error) {
	if m == nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 {
		return 0, ErrInvalidTickTempoMap
	}
	i := sort.Search(len(m.seconds), func(i int) bool { return m.seconds[i] > seconds }) - 1
	if i < 0 {
		i = 0
	}
	ticks := float64(m.events[i].Tick) + (seconds-m.seconds[i])*m.events[i].BPM*float64(m.resolution)/60
	if math.IsNaN(ticks) || math.IsInf(ticks, 0) || ticks >= math.Ldexp(1, 63) {
		return 0, ErrTickOverflow
	}
	rounded := math.Round(ticks)
	if rounded < 0 || rounded >= math.Ldexp(1, 63) {
		return 0, ErrTickOverflow
	}
	return int64(rounded), nil
}
