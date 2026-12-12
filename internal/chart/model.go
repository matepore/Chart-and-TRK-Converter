// Package chart defines the format-neutral musical events used by exporters.
package chart

// Difficulty identifies a playable five-lane difficulty.
type Difficulty string

const (
	Rookie Difficulty = "rookie"
	Medium Difficulty = "medium"
	Expert Difficulty = "expert"
)

// TempoChange changes the active tempo at an absolute chart tick.
type TempoChange struct {
	Tick int64
	BPM  float64
}

// Note is a five-lane note represented in chart ticks.
// SourceStrumMode retains Chiptune Champion metadata; it has no direct
// Clone Hero equivalent and must not be emitted as a target gameplay property.
type Note struct {
	Tick            int64
	Lane            int
	SustainTicks    int64
	SourceStrumMode int
}

// Chart is the intermediate representation shared by source readers and
// destination writers. AudioOffsetSeconds is the source-audio time at which chart tick zero occurs.
type Chart struct {
	AudioOffsetSeconds float64
	Resolution   int
	Tempos       []TempoChange
	Difficulties map[Difficulty][]Note
}
