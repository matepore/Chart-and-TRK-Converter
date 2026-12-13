// Package trk reads Chiptune Champion .trk track files.
package trk

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const (
	SupportedVersion uint32 = 601
	maxGridCells            = 1_000_000
)

var (
	ErrMissingTrackSection = errors.New("missing [Track] section")
	ErrMissingBPMGrid      = errors.New("missing BPM grid")
	ErrUnsupportedVersion  = errors.New("unsupported grid serialization version")
	ErrInvalidGrid         = errors.New("invalid serialized grid")
)

type Difficulty string

const (
	Rookie Difficulty = "rookie"
	Medium Difficulty = "medium"
	Expert Difficulty = "expert"
)

type BPMChange struct {
	Time float64
	BPM  float64
}

type Note struct {
	Time    float64
	Lane    int
	Sustain float64
	Strum   int
}

// Track contains the information needed to convert a Chiptune Champion chart.
// Offset is the editor's pixel offset, not seconds. HasOffset distinguishes an
// explicitly stored offset from the game's fallback when the key is absent.
type Track struct {
	Version      uint32
	Offset       float64
	HasOffset    bool
	BPMChanges   []BPMChange
	Difficulties map[Difficulty][]Note
}

type grid struct {
	version uint32
	width   int
	height  int
	cells   []float64
}

func (g *grid) at(x, y int) float64 {
	return g.cells[x*g.height+y]
}

// Parse reads a .trk INI container. The serialized grid payloads are hexadecimal
// strings containing a GameMaker ds_grid_write representation.
func Parse(r io.Reader) (*Track, error) {
	values, found, err := readTrackSection(r)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrMissingTrackSection
	}

	rawBPM, ok := values["bpm"]
	if !ok || rawBPM == "" {
		return nil, ErrMissingBPMGrid
	}
	bpmGrid, err := decodeGrid(rawBPM)
	if err != nil {
		return nil, fmt.Errorf("decode BPM grid: %w", err)
	}
	if bpmGrid.width != 2 || bpmGrid.height < 1 {
		return nil, fmt.Errorf("%w: BPM grid must have width 2 and at least one row (got %dx%d)", ErrInvalidGrid, bpmGrid.width, bpmGrid.height)
	}

	track := &Track{
		Version:      bpmGrid.version,
		Difficulties: make(map[Difficulty][]Note, 3),
	}
	for row := 0; row < bpmGrid.height; row++ {
		event := BPMChange{Time: bpmGrid.at(0, row), BPM: bpmGrid.at(1, row)}
		if !finite(event.Time) {
			return nil, fmt.Errorf("BPM marker %d (grid row %d) has a non-finite timestamp", row+1, row)
		}
		if !finite(event.BPM) || event.BPM <= 0 {
			return nil, fmt.Errorf("BPM marker %d (grid row %d) has an invalid BPM value %v; expected a finite value greater than zero", row+1, row, event.BPM)
		}
		if row > 0 && event.Time <= track.BPMChanges[row-1].Time {
			return nil, fmt.Errorf("BPM marker %d at %.9f seconds is not after the previous marker at %.9f seconds", row+1, event.Time, track.BPMChanges[row-1].Time)
		}
		track.BPMChanges = append(track.BPMChanges, event)
	}

	if raw, ok := values["offset"]; ok && raw != "" {
		offset, parseErr := strconv.ParseFloat(raw, 64)
		if parseErr != nil || !finite(offset) {
			return nil, fmt.Errorf("invalid Track offset %q", raw)
		}
		track.Offset = offset
		track.HasOffset = true
	}

	for _, difficulty := range []Difficulty{Rookie, Medium, Expert} {
		raw, exists := values[string(difficulty)]
		if !exists || raw == "" {
			track.Difficulties[difficulty] = []Note{}
			continue
		}
		noteGrid, decodeErr := decodeGrid(raw)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode %s grid: %w", difficulty, decodeErr)
		}
		if noteGrid.version != track.Version {
			return nil, fmt.Errorf("%s grid version %d differs from BPM grid version %d", difficulty, noteGrid.version, track.Version)
		}
		notes, parseErr := decodeNotes(noteGrid)
		if parseErr != nil {
			return nil, fmt.Errorf("decode %s notes: %w", difficulty, parseErr)
		}
		track.Difficulties[difficulty] = notes
	}

	return track, nil
}

func readTrackSection(r io.Reader) (map[string]string, bool, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 32*1024*1024)
	values := make(map[string]string)
	inTrack, found := false, false
	lineNumber := 0
	keyLines := make(map[string]int)

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inTrack = strings.EqualFold(strings.TrimSpace(line[1:len(line)-1]), "Track")
			found = found || inTrack
			continue
		}
		if !inTrack {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, found, fmt.Errorf("malformed Track entry on line %d", lineNumber)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if key == "" {
			return nil, found, fmt.Errorf("empty Track key on line %d", lineNumber)
		}
		if strings.HasPrefix(value, string('"')) {
			unquoted, err := strconv.Unquote(value)
			if err != nil {
				return nil, found, fmt.Errorf("invalid quoted value for %q on line %d: %w", key, lineNumber, err)
			}
			value = unquoted
		}
		if previousLine, duplicate := keyLines[key]; duplicate {
			return nil, found, fmt.Errorf("duplicate Track key %q on line %d (first declared on line %d)", key, lineNumber, previousLine)
		}
		keyLines[key] = lineNumber
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, found, fmt.Errorf("read .trk file: %w", err)
	}
	return values, found, nil
}

// decodeGrid decodes the GameMaker grid layout. The header stores version,
// width, and height as little-endian uint32 values. Cells follow in column-major
// order; each cell is a 4-byte type tag followed by an 8-byte float64.
func decodeGrid(encoded string) (*grid, error) {
	payload, err := hex.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("%w: invalid hexadecimal payload: %v", ErrInvalidGrid, err)
	}
	if len(payload) < 12 {
		return nil, fmt.Errorf("%w: payload is shorter than the 12-byte header", ErrInvalidGrid)
	}

	version := binary.LittleEndian.Uint32(payload[0:4])
	width32 := binary.LittleEndian.Uint32(payload[4:8])
	height32 := binary.LittleEndian.Uint32(payload[8:12])
	if version != SupportedVersion {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedVersion, version)
	}
	if width32 == 0 || height32 == 0 {
		return nil, fmt.Errorf("%w: zero-sized grid %dx%d", ErrInvalidGrid, width32, height32)
	}
	cellsCount := uint64(width32) * uint64(height32)
	if cellsCount > maxGridCells {
		return nil, fmt.Errorf("%w: grid has too many cells (%d)", ErrInvalidGrid, cellsCount)
	}
	expectedBytes := uint64(12) + cellsCount*12
	if uint64(len(payload)) != expectedBytes {
		return nil, fmt.Errorf("%w: payload length is %d bytes, expected %d", ErrInvalidGrid, len(payload), expectedBytes)
	}

	cells := make([]float64, int(cellsCount))
	for i := range cells {
		offset := 12 + i*12
		tag := binary.LittleEndian.Uint32(payload[offset : offset+4])
		if tag != 0 {
			return nil, fmt.Errorf("%w: unsupported cell type tag %d at cell %d", ErrInvalidGrid, tag, i)
		}
		value := math.Float64frombits(binary.LittleEndian.Uint64(payload[offset+4 : offset+12]))
		cells[i] = value
	}

	return &grid{version: version, width: int(width32), height: int(height32), cells: cells}, nil
}

func decodeNotes(g *grid) ([]Note, error) {
	if g.height != 4 || g.width < 1 {
		return nil, fmt.Errorf("%w: note grid must have height 4 and at least one column (got %dx%d)", ErrInvalidGrid, g.width, g.height)
	}

	// Column zero is the editor's sentinel column, not a playable note.
	notes := make([]Note, 0, g.width-1)
	for x := 1; x < g.width; x++ {
		time, laneValue := g.at(x, 0), g.at(x, 1)
		sustain, strumValue := g.at(x, 2), g.at(x, 3)
		if !finite(time) {
			return nil, fmt.Errorf("note %d (grid column %d) has a non-finite timestamp", x, x)
		}
		if !finite(laneValue) || laneValue != math.Trunc(laneValue) || laneValue < 0 || laneValue > 4 {
			return nil, fmt.Errorf("note at %.9f seconds (grid column %d) has invalid lane %v; expected an integer from 0 to 4", time, x, laneValue)
		}
		if !finite(sustain) || sustain < 0 {
			return nil, fmt.Errorf("note at %.9f seconds (grid column %d, lane %d) has invalid sustain duration %v; expected a finite non-negative value", time, x, int(laneValue), sustain)
		}
		if !finite(strumValue) || (strumValue != -1 && strumValue != 0 && strumValue != 1) {
			return nil, fmt.Errorf("note at %.9f seconds (grid column %d, lane %d) has invalid strum mode %v; expected -1, 0, or 1", time, x, int(laneValue), strumValue)
		}
		// Preserve the serialized column order. The editor generally inserts
		// notes in time order, but inspected saved tracks contain out-of-order
		// columns. Consumers that emit time-ordered formats must sort a copy.
		notes = append(notes, Note{Time: time, Lane: int(laneValue), Sustain: sustain, Strum: int(strumValue)})
	}
	return notes, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
