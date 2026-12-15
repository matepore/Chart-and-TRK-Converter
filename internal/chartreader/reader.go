// Package chartreader parses Clone Hero .chart files into the neutral chart model.
package chartreader

import (
	"bufio"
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
	ErrNilReader = errors.New("chart input reader is nil")
	ErrMissingResolution = errors.New("chart has no valid Resolution")
	ErrMissingTempo = errors.New("chart has no BPM event at tick zero")
	ErrInvalidEvent = errors.New("invalid chart event")
)

type section string

const (
	sectionNone section = ""
	sectionSong section = "Song"
	sectionSync section = "SyncTrack"
	sectionEasy section = "EasySingle"
	sectionMedium section = "MediumSingle"
	sectionHard section = "HardSingle"
	sectionExpert section = "ExpertSingle"
)

func Parse(r io.Reader) (*chart.Chart, error) {
	if r == nil { return nil, ErrNilReader }
	result := &chart.Chart{Difficulties: make(map[chart.Difficulty][]chart.Note)}
	notes := map[section][]chart.Note{}
	tempos := []chart.TempoChange{}
	current := sectionNone
	inBlock := false
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 16*1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") { continue }
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = section(strings.TrimSpace(line[1:len(line)-1]))
			inBlock = false
			continue
		}
		if line == "{" { inBlock = true; continue }
		if line == "}" { inBlock = false; current = sectionNone; continue }
		if !inBlock { continue }
		key, value, ok := strings.Cut(line, "=")
		if !ok { return nil, fmt.Errorf("line %d: %w: expected key = value", lineNumber, ErrInvalidEvent) }
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch current {
		case sectionSong:
			switch strings.ToLower(key) {
			case "resolution":
				n, err := strconv.Atoi(value); if err != nil || n <= 0 { return nil, fmt.Errorf("line %d: invalid Resolution %q", lineNumber, value) }; result.Resolution = n
			case "offset":
				offset, err := strconv.ParseFloat(value, 64); if err != nil || math.IsNaN(offset) || math.IsInf(offset, 0) { return nil, fmt.Errorf("line %d: invalid Offset %q", lineNumber, value) }; result.SourceAudioOffsetSeconds = offset
			}
		case sectionSync:
			tick, err := parseTick(key); if err != nil { return nil, fmt.Errorf("line %d: %w: %v", lineNumber, ErrInvalidEvent, err) }
			fields := strings.Fields(value)
			if len(fields) == 2 && strings.EqualFold(fields[0], "B") {
				milli, parseErr := strconv.ParseInt(fields[1], 10, 64)
				if parseErr != nil || milli <= 0 { return nil, fmt.Errorf("line %d: invalid BPM value %q", lineNumber, value) }
				tempos = append(tempos, chart.TempoChange{Tick: tick, BPM: float64(milli)/1000})
			}
		case sectionEasy, sectionMedium, sectionHard, sectionExpert:
			tick, err := parseTick(key); if err != nil { return nil, fmt.Errorf("line %d: %w: %v", lineNumber, ErrInvalidEvent, err) }
			fields := strings.Fields(value)
			if len(fields) == 0 || !strings.EqualFold(fields[0], "N") { continue }
			if len(fields) != 3 { return nil, fmt.Errorf("line %d: malformed note event %q", lineNumber, value) }
			lane, e1 := strconv.Atoi(fields[1]); sustain, e2 := strconv.ParseInt(fields[2], 10, 64)
			if e1 != nil || e2 != nil || tick < 0 || lane < 0 || lane > 7 || sustain < 0 || tick > math.MaxInt64-sustain {
				return nil, fmt.Errorf("line %d: invalid note event %q", lineNumber, value)
			}
			// Clone Hero lanes 5 and 6 are forced-strum and tap modifiers,
			// not playable frets. Auto strum is used for all imported notes,
			// so these modifiers have no corresponding TRK data.
			if lane == 5 || lane == 6 {
				continue
			}
			// Clone Hero open notes (lane 7) have no dedicated lane in the
			// five-lane TRK format. Map them to the green fret (lane 0), as
			// in early Guitar Hero chart conventions.
			if lane == 7 {
				lane = 0
			}
			notes[current] = append(notes[current], chart.Note{Tick: tick, Lane: lane, SustainTicks: sustain, SourceStrumMode: 0})
		}
	}
	if err := scanner.Err(); err != nil { return nil, fmt.Errorf("read chart: %w", err) }
	if result.Resolution <= 0 { return nil, ErrMissingResolution }
	if len(tempos) == 0 { return nil, ErrMissingTempo }
	sort.SliceStable(tempos, func(i,j int) bool { return tempos[i].Tick < tempos[j].Tick })
	for i := 1; i < len(tempos); i++ {
		if tempos[i].Tick == tempos[i-1].Tick { return nil, fmt.Errorf("multiple BPM events at tick %d", tempos[i].Tick) }
	}
	if tempos[0].Tick != 0 { return nil, ErrMissingTempo }
	result.Tempos = tempos
	for _, pair := range []struct{src section; dst chart.Difficulty}{
		{sectionEasy, chart.Rookie}, {sectionMedium, chart.Medium}, {sectionExpert, chart.Expert},
	} {
		result.Difficulties[pair.dst] = normalizeNotes(notes[pair.src])
	}
	hard := normalizeNotes(notes[sectionHard])
	if len(hard) > 0 && len(result.Difficulties[chart.Rookie]) == 0 && len(result.Difficulties[chart.Medium]) == 0 && len(result.Difficulties[chart.Expert]) == 0 {
		result.Difficulties[chart.Expert] = hard
	}
	expert := result.Difficulties[chart.Expert]
	if len(expert) > 0 {
		if equalNotes(result.Difficulties[chart.Rookie], expert) { result.Difficulties[chart.Rookie] = nil }
		if equalNotes(result.Difficulties[chart.Medium], expert) { result.Difficulties[chart.Medium] = nil }
	}
	return result, nil
}

func parseTick(value string) (int64, error) {
	tick, err := strconv.ParseInt(value, 10, 64)
	if err != nil || tick < 0 { return 0, fmt.Errorf("invalid non-negative tick %q", value) }
	return tick, nil
}

func normalizeNotes(input []chart.Note) []chart.Note {
	out := append([]chart.Note(nil), input...)
	sort.SliceStable(out, func(i,j int) bool {
		if out[i].Tick != out[j].Tick { return out[i].Tick < out[j].Tick }
		if out[i].Lane != out[j].Lane { return out[i].Lane < out[j].Lane }
		return out[i].SustainTicks < out[j].SustainTicks
	})
	// Identical duplicate events do not add playable information.
	deduped := out[:0]
	for _, note := range out {
		if len(deduped) > 0 && deduped[len(deduped)-1] == note { continue }
		deduped = append(deduped, note)
	}
	return deduped
}

func equalNotes(a,b []chart.Note) bool {
	if len(a) == 0 || len(a) != len(b) { return false }
	a, b = normalizeNotes(a), normalizeNotes(b)
	if len(a) != len(b) { return false }
	for i := range a {
		if a[i].Tick != b[i].Tick || a[i].Lane != b[i].Lane || a[i].SustainTicks != b[i].SustainTicks { return false }
	}
	return true
}
