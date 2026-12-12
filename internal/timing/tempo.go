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
	if len(events) == 0 { return nil, ErrNoTempoEvents }
	if resolution <= 0 { return nil, fmt.Errorf("resolution must be positive: %d", resolution) }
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
	return append([]TempoEvent(nil), m.events...)
}

// AudioOffsetSeconds returns the first tempo marker's audio-relative time.
// Whether this should be written to Clone Hero's [Song] Offset is a policy
// decision that must be validated against real game playback.
func (m *TempoMap) AudioOffsetSeconds() float64 { return m.firstTime }

// TickAt converts an absolute source-audio time to chart ticks. Tick zero is
// anchored at the first tempo marker. For a sustain crossing a tempo change,
// convert both endpoints and subtract the resulting ticks.
func (m *TempoMap) TickAt(seconds float64) (int64, error) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) { return 0, fmt.Errorf("time must be finite") }
	if seconds < m.firstTime-1e-9 {
		return 0, fmt.Errorf("%w: %.9f < %.9f", ErrTimeBeforeOrigin, seconds, m.firstTime)
	}
	var beats float64
	for i, event := range m.events {
		if seconds <= event.Time { break }
		segmentEnd := seconds
		if i+1 < len(m.events) && m.events[i+1].Time < segmentEnd { segmentEnd = m.events[i+1].Time }
		if segmentEnd > event.Time { beats += (segmentEnd - event.Time) * event.BPM / 60 }
		if segmentEnd == seconds { break }
	}
	return int64(math.Round(beats * float64(m.resolution))), nil
}

func (m *TempoMap) TempoTicks() []int64 {
	ticks := make([]int64, len(m.events))
	for i := range m.events { ticks[i], _ = m.TickAt(m.events[i].Time) }
	return ticks
}
