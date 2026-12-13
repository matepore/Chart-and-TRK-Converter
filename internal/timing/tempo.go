// Package timing converts absolute song times into chart ticks using a tempo map.
package timing

import (
	"errors"
	"fmt"
	"math"
)

const DefaultResolution = 192

var (
	ErrNoTempoEvents       = errors.New("tempo map has no events")
	ErrInvalidTempo        = errors.New("tempo must be finite and greater than zero")
	ErrInvalidTempoTime    = errors.New("tempo event time must be finite")
	ErrUnsortedTempoEvents = errors.New("tempo events must have unique, increasing times")
	ErrTimeBeforeOrigin    = errors.New("time precedes the first tempo event")
	ErrTickOverflow        = errors.New("time is too large to represent as chart ticks")
	ErrNilTempoMap         = errors.New("tempo map is nil")
)

// TempoEvent describes a tempo change at an absolute position in the source audio,
// measured in seconds from the beginning of the audio file.
type TempoEvent struct {
	Time float64
	BPM  float64
}

// TempoMap stores tempo events in chronological order. The first event establishes
// musical tick zero; its Time is therefore also the candidate audio offset.
type TempoMap struct {
	events     []TempoEvent
	resolution int
	firstTime  float64
}

func NewTempoMap(events []TempoEvent, resolution int) (*TempoMap, error) {
	if len(events) == 0 {
		return nil, ErrNoTempoEvents
	}
	if resolution <= 0 {
		return nil, fmt.Errorf("resolution must be positive: %d", resolution)
	}
	copied := append([]TempoEvent(nil), events...)
	for i, event := range copied {
		if math.IsNaN(event.Time) || math.IsInf(event.Time, 0) {
			return nil, fmt.Errorf("%w at index %d", ErrInvalidTempoTime, i)
		}
		if math.IsNaN(event.BPM) || math.IsInf(event.BPM, 0) || event.BPM <= 0 {
			return nil, fmt.Errorf("%w at index %d", ErrInvalidTempo, i)
		}
		if i > 0 && event.Time <= copied[i-1].Time {
			return nil, fmt.Errorf("%w at index %d", ErrUnsortedTempoEvents, i)
		}
	}
	return &TempoMap{events: copied, resolution: resolution, firstTime: copied[0].Time}, nil
}

func (m *TempoMap) Events() []TempoEvent {
	if m == nil {
		return nil
	}
	return append([]TempoEvent(nil), m.events...)
}

// OriginTimeSeconds returns the absolute source-audio timestamp of chart tick zero.
// It is source metadata and must not be assumed to be Clone Hero's [Song] Offset.
func (m *TempoMap) OriginTimeSeconds() float64 {
	if m == nil {
		return 0
	}
	return m.firstTime
}

// TickAt converts an absolute source-audio time to chart ticks. Tick zero is
// anchored at the first tempo marker. For a sustain crossing a tempo change,
// convert both endpoints and subtract the resulting ticks.
func (m *TempoMap) TickAt(seconds float64) (int64, error) {
	if m == nil {
		return 0, ErrNilTempoMap
	}
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0, fmt.Errorf("time must be finite")
	}
	if seconds < m.firstTime-1e-9 {
		return 0, fmt.Errorf("%w: %.9f < %.9f", ErrTimeBeforeOrigin, seconds, m.firstTime)
	}

	var beats float64
	for i, event := range m.events {
		if seconds <= event.Time {
			break
		}
		segmentEnd := seconds
		if i+1 < len(m.events) && m.events[i+1].Time < segmentEnd {
			segmentEnd = m.events[i+1].Time
		}
		if segmentEnd > event.Time {
			beats += (segmentEnd - event.Time) * event.BPM / 60
			if math.IsInf(beats, 0) || math.IsNaN(beats) {
				return 0, ErrTickOverflow
			}
		}
		if segmentEnd == seconds {
			break
		}
	}

	ticks := beats * float64(m.resolution)
	// float64(math.MaxInt64) rounds to 2^63, which is already out of int64 range.
	if math.IsInf(ticks, 0) || math.IsNaN(ticks) || ticks >= math.Ldexp(1, 63) {
		return 0, ErrTickOverflow
	}
	rounded := math.Round(ticks)
	if rounded >= math.Ldexp(1, 63) {
		return 0, ErrTickOverflow
	}
	return int64(rounded), nil
}

func (m *TempoMap) TempoTicks() []int64 {
	if m == nil {
		return nil
	}
	ticks := make([]int64, len(m.events))
	for i := range m.events {
		ticks[i], _ = m.TickAt(m.events[i].Time)
	}
	return ticks
}
