package trk

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
	"github.com/matepore/Chart-and-TRK-Converter/internal/timing"
)

var (
	ErrNilChartForWrite = errors.New("chart is nil")
	ErrNilTRKWriter = errors.New("TRK output writer is nil")
	ErrDuplicateTRKNote = errors.New("multiple notes occupy the same lane at the same tick")
	maxWritableGridCells = 1_000_000
)

// Write serializes a neutral chart as a Chiptune Champion version-601 TRK file.
// Imported Clone Hero notes use Auto strum (0).
func Write(w io.Writer, source *chart.Chart) error {
	if w == nil { return ErrNilTRKWriter }
	if source == nil { return ErrNilChartForWrite }
	if source.Resolution <= 0 || len(source.Tempos) == 0 { return fmt.Errorf("chart requires a positive resolution and tempo events") }
	sourceTempos := append([]chart.TempoChange(nil), source.Tempos...)
	sort.SliceStable(sourceTempos, func(i, j int) bool { return sourceTempos[i].Tick < sourceTempos[j].Tick })
	tempos := make([]timing.TickTempoEvent, len(sourceTempos))
	for i, event := range sourceTempos { tempos[i] = timing.TickTempoEvent{Tick:event.Tick, BPM:event.BPM} }
	tempoMap, err := timing.NewTickTempoMap(tempos, source.Resolution)
	if err != nil { return fmt.Errorf("build chart tempo map: %w", err) }

	bpmTimes, bpms := make([]float64, len(sourceTempos)), make([]float64, len(sourceTempos))
	for i, event := range sourceTempos {
		bpmTimes[i], err = tempoMap.SecondsAtTick(event.Tick)
		if err != nil { return fmt.Errorf("convert BPM event %d: %w", i+1, err) }
		bpms[i] = event.BPM
	}
	bpmValues := append(append([]float64(nil), bpmTimes...), bpms...)
	bpmGrid, err := encodeGrid(2, len(bpms), bpmValues)
	if err != nil { return err }

	var b strings.Builder
	b.WriteString("[Track]\r\n")
	b.WriteString("bpm="); b.WriteString(strconv.Quote(bpmGrid)); b.WriteString("\r\n")
	for _, pair := range []struct{difficulty chart.Difficulty; key string}{
		{chart.Rookie,"rookie"}, {chart.Medium,"medium"}, {chart.Expert,"expert"},
	} {
		notes := append([]chart.Note(nil), source.Difficulties[pair.difficulty]...)
		sortNotes(notes)
		for i := 1; i < len(notes); i++ {
			if notes[i].Tick == notes[i-1].Tick && notes[i].Lane == notes[i-1].Lane {
				return fmt.Errorf("%w in %s at tick %d, lane %d", ErrDuplicateTRKNote, pair.difficulty, notes[i].Tick, notes[i].Lane)
			}
		}
		values := make([]float64, 0, (len(notes)+1)*4)
		values = append(values, -1,-1,-1,-1)
		for i, note := range notes {
			if note.Tick < 0 || note.Lane < 0 || note.Lane > 4 || note.SustainTicks < 0 || note.Tick > math.MaxInt64-note.SustainTicks {
				return fmt.Errorf("invalid %s note %d", pair.difficulty, i+1)
			}
			start, startErr := tempoMap.SecondsAtTick(note.Tick)
			end, endErr := tempoMap.SecondsAtTick(note.Tick+note.SustainTicks)
			if startErr != nil || endErr != nil { return fmt.Errorf("convert %s note %d timing: %w", pair.difficulty, i+1, firstError(startErr,endErr)) }
			values = append(values, start, float64(note.Lane), end-start, 0)
		}
		if len(notes) == 0 { continue }
		grid, gridErr := encodeGrid(len(notes)+1, 4, values)
		if gridErr != nil { return gridErr }
		b.WriteString(pair.key); b.WriteByte('='); b.WriteString(strconv.Quote(grid)); b.WriteString("\r\n")
	}
	_, err = io.WriteString(w, b.String())
	if err != nil { return fmt.Errorf("write TRK file: %w", err) }
	return nil
}

func sortNotes(notes []chart.Note) {
	for i := 1; i < len(notes); i++ {
		for j := i; j > 0 && (notes[j].Tick < notes[j-1].Tick || (notes[j].Tick == notes[j-1].Tick && notes[j].Lane < notes[j-1].Lane)); j-- {
			notes[j], notes[j-1] = notes[j-1], notes[j]
		}
	}
}

func encodeGrid(width, height int, values []float64) (string, error) {
	if width <= 0 || height <= 0 || width > maxWritableGridCells/height || len(values) != width*height { return "", fmt.Errorf("invalid or oversized TRK grid dimensions") }
	buf := make([]byte, 12+len(values)*12)
	binary.LittleEndian.PutUint32(buf[0:4], SupportedVersion)
	binary.LittleEndian.PutUint32(buf[4:8], uint32(width))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(height))
	for i, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) { return "", fmt.Errorf("TRK grid cell %d is not finite", i) }
		offset := 12+i*12
		binary.LittleEndian.PutUint32(buf[offset:offset+4], 0)
		binary.LittleEndian.PutUint64(buf[offset+4:offset+12], math.Float64bits(value))
	}
	return hex.EncodeToString(buf), nil
}

func firstError(a,b error) error { if a != nil { return a }; return b }
