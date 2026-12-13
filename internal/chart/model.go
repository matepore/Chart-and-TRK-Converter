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
// destination writers. SourceOriginSeconds is the timestamp of the first stored
// BPM marker. SourceAudioOffsetSeconds retains that same timestamp as a
// candidate Clone Hero [Song] Offset for tick zero; playback semantics require validation.
type Chart struct {
	SourceOriginSeconds float64
	SourceAudioOffsetSeconds float64
	Resolution   int
	Tempos       []TempoChange
	Difficulties map[Difficulty][]Note
}
