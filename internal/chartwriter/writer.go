package chartwriter

import (
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
)

var (
	ErrNilChart = errors.New("chart is nil")
	ErrInvalidResolution = errors.New("chart resolution must be positive")
	ErrNoTempos = errors.New("chart has no tempo changes")
	ErrInvalidOffset = errors.New("song offset must be finite")
	ErrInvalidTempo = errors.New("tempo change is invalid")
	ErrTempoTickCollision = errors.New("tempo changes collapse to the same chart tick")
	ErrInvalidNote = errors.New("note is invalid")
	ErrDuplicateNoteLane = errors.New("multiple notes occupy the same lane at the same tick")
	ErrInvalidMetadata = errors.New("metadata contains a line break")
	ErrNilWriter = errors.New("chart output writer is nil")
)

type Options struct {
	Name string
	Artist string
	Charter string
	OffsetSeconds float64
}

// Write emits UTF-8 Clone Hero .chart text with CRLF endings.
// OffsetSeconds is the Song Offset in seconds; it is never inferred from TRK pixels.
func Write(w io.Writer, source *chart.Chart, options Options) error {
	if w == nil { return ErrNilWriter }
	if source == nil { return ErrNilChart }
	if source.Resolution <= 0 { return ErrInvalidResolution }
	if len(source.Tempos) == 0 { return ErrNoTempos }
	offsetSeconds := options.OffsetSeconds
	if math.IsNaN(offsetSeconds) || math.IsInf(offsetSeconds, 0) { return ErrInvalidOffset }

	for _, field := range []struct{name, value string}{
		{"Name", options.Name}, {"Artist", options.Artist}, {"Charter", options.Charter},
	} {
		if strings.ContainsAny(field.value, "\r\n") {
			return fmt.Errorf("%w: %s must not contain CR or LF characters", ErrInvalidMetadata, field.name)
		}
	}

	tempos := append([]chart.TempoChange(nil), source.Tempos...)
	sort.SliceStable(tempos, func(i, j int) bool { return tempos[i].Tick < tempos[j].Tick })
	for i, tempo := range tempos {
		if tempo.Tick < 0 || math.IsNaN(tempo.BPM) || math.IsInf(tempo.BPM, 0) || tempo.BPM <= 0 || tempo.BPM > float64(math.MaxInt64)/1000 {
			return fmt.Errorf("%w at tempo marker %d (tick=%d, BPM=%v)", ErrInvalidTempo, i+1, tempo.Tick, tempo.BPM)
		}
		if i > 0 && tempo.Tick <= tempos[i-1].Tick {
			return fmt.Errorf("%w: markers %d and %d both map to tick %d", ErrTempoTickCollision, i, i+1, tempo.Tick)
		}
		milli := math.Round(tempo.BPM * 1000)
		if milli < 1 || milli >= math.Ldexp(1, 63) {
			return fmt.Errorf("%w at tick %d: BPM precision/range cannot be represented as a Clone Hero integer", ErrInvalidTempo, tempo.Tick)
		}
	}

	difficulties := []struct { source chart.Difficulty; target string }{
		{chart.Rookie, "EasySingle"}, {chart.Medium, "MediumSingle"}, {chart.Expert, "ExpertSingle"},
	}
	sortedNotes := make(map[chart.Difficulty][]chart.Note, len(difficulties))
	for _, difficulty := range difficulties {
		notes := append([]chart.Note(nil), source.Difficulties[difficulty.source]...)
		sort.SliceStable(notes, func(i, j int) bool {
			if notes[i].Tick != notes[j].Tick { return notes[i].Tick < notes[j].Tick }
			return notes[i].Lane < notes[j].Lane
		})
		for i, note := range notes {
			if note.Tick < 0 || note.Lane < 0 || note.Lane > 4 || note.SustainTicks < 0 ||
				note.Tick > math.MaxInt64-note.SustainTicks {
				return fmt.Errorf("%w in %s note %d (tick=%d, lane=%d, sustain=%d)", ErrInvalidNote, difficulty.source, i+1, note.Tick, note.Lane, note.SustainTicks)
			}
			if i > 0 && notes[i-1].Tick == note.Tick && notes[i-1].Lane == note.Lane {
				return fmt.Errorf("%w in %s at tick %d, lane %d (notes %d and %d)", ErrDuplicateNoteLane, difficulty.source, note.Tick, note.Lane, i, i+1)
			}
		}
		sortedNotes[difficulty.source] = notes
	}

	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format, args...); b.WriteString("\r\n") }
	start := func(name string) { line("[%s]", name); line("{") }
	end := func() { line("}") }

	start("Song")
	if options.Name != "" { line("  Name = %s", strconv.Quote(options.Name)) }
	if options.Artist != "" { line("  Artist = %s", strconv.Quote(options.Artist)) }
	if options.Charter != "" { line("  Charter = %s", strconv.Quote(options.Charter)) }
	line("  Offset = %s", formatFloat(offsetSeconds))
	line("  Resolution = %d", source.Resolution)
	end()
	line("")
	start("SyncTrack")
	line("  0 = TS 4")
	for _, tempo := range tempos {
		milli := int64(math.Round(tempo.BPM * 1000))
		line("  %d = B %d", tempo.Tick, milli)
	}
	end()

	line("")
	start("Events")
	end()

	for _, difficulty := range difficulties {
		line("")
		start(difficulty.target)
		for _, note := range sortedNotes[difficulty.source] {
			line("  %d = N %d %d", note.Tick, note.Lane, note.SustainTicks)
		}
		end()
	}
	_, err := io.WriteString(w, b.String())
	if err != nil {
		return fmt.Errorf("write chart text: %w", err)
	}
	return nil
}

func formatFloat(value float64) string {
	if value == 0 { return "0" }
	return strconv.FormatFloat(value, 'f', -1, 64)
}
