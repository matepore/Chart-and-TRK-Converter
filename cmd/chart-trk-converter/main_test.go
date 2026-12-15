package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

func testGrid(width, height int, values []float64) string {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(601))
	_ = binary.Write(&b, binary.LittleEndian, uint32(width))
	_ = binary.Write(&b, binary.LittleEndian, uint32(height))
	for _, value := range values {
		_ = binary.Write(&b, binary.LittleEndian, uint32(0))
		_ = binary.Write(&b, binary.LittleEndian, value)
	}
	return hex.EncodeToString(b.Bytes())
}

func TestRunConvertsSyntheticTRKEndToEnd(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.trk")
	output := filepath.Join(dir, "result.chart")

	bpm := testGrid(2, 1, []float64{0, 120})
	notes := testGrid(2, 4, []float64{
		-1, -1, -1, -1,
		1, 2, 0.5, -1,
	})
	raw := fmt.Sprintf(`[Track]
offset="47"
bpm="%s"
expert="%s"`, bpm, notes)
	if err := os.WriteFile(input, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"-in", input, "-out", output, "-name", "Synthetic", "-artist", "Test Artist", "-charter", "Test Charter"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	chartBytes, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	got := string(chartBytes)
	for _, expected := range []string{
		"Name = \"Synthetic\"",
		"Offset = 0",
		"0 = B 120000",
		"384 = N 2 192",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf("chart output missing %q:\n%s", expected, got)
		}
	}
	if !strings.Contains(stdout.String(), "Converted") {
		t.Errorf("success message missing: %s", stdout.String())
	}
}


func TestRunExportsCompleteSongFolder(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.trk")
	audio := filepath.Join(dir, "source.ogg")
	output := filepath.Join(dir, "songs")
	bpm := testGrid(2, 1, []float64{0, 120})
	notes := testGrid(2, 4, []float64{-1, -1, -1, -1, 1, 2, 0.5, -1})
	raw := fmt.Sprintf("[Track]\noffset=\"0\"\nbpm=\"%s\"\nexpert=\"%s\"\n", bpm, notes)
	if err := os.WriteFile(input, []byte(raw), 0600); err != nil { t.Fatal(err) }
	audioBytes := []byte("original audio bytes")
	if err := os.WriteFile(audio, audioBytes, 0600); err != nil { t.Fatal(err) }

	var stdout, stderr bytes.Buffer
	code := run([]string{"-in", input, "-audio", audio, "-out-dir", output, "-name", "Synthetic", "-artist", "Test Artist", "-charter", "Test Charter", "-album", "Test Album", "-genre", "Rock", "-year", "2026", "-song-length", "123456", "-diff-guitar", "2", "-preview-start-time", "30000", "-icon", "testicon"}, &stdout, &stderr)
	if code != 0 { t.Fatalf("exit code = %d, stderr = %s", code, stderr.String()) }
	songDir := filepath.Join(output, "Test Artist - Synthetic (Test Charter)")
	for _, name := range []string{"notes.chart", "song.ini", "song.ogg"} {
		if _, err := os.Stat(filepath.Join(songDir, name)); err != nil { t.Errorf("missing %s: %v", name, err) }
	}
	copied, err := os.ReadFile(filepath.Join(songDir, "song.ogg"))
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(copied, audioBytes) { t.Fatal("audio bytes changed") }
	ini, err := os.ReadFile(filepath.Join(songDir, "song.ini"))
	if err != nil { t.Fatal(err) }
	for _, expected := range []string{"album = Test Album", "genre = Rock", "year = 2026", "song_length = 123456", "diff_guitar = 2", "preview_start_time = 30000", "icon = testicon"} {
		if !strings.Contains(string(ini), expected) { t.Errorf("song.ini missing %q:\\n%s", expected, ini) }
	}
	if !strings.Contains(stdout.String(), "Exported") { t.Errorf("missing export success message: %s", stdout.String()) }
}

func TestRunRejectsConflictingOutputModes(t *testing.T) {
	var stdout, stderr bytes.Buffer
	args := []string{"-in", "source.trk", "-out", "out.chart", "-audio", "song.ogg", "-out-dir", "songs", "-name", "Song", "-artist", "Artist", "-charter", "Charter"}
	if code := run(args, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}


func TestRunAutoOffsetUsesFirstStoredBPMTime(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.trk")
	output := filepath.Join(dir, "result.chart")
	bpm := testGrid(2, 1, []float64{0.31333333333333335, 100})
	notes := testGrid(2, 4, []float64{-1, -1, -1, -1, 9.915833333333333, 2, 0, -1})
	raw := fmt.Sprintf("[Track]\noffset=\"47\"\nbpm=\"%s\"\nexpert=\"%s\"\n", bpm, notes)
	if err := os.WriteFile(input, []byte(raw), 0600); err != nil { t.Fatal(err) }

	var stdout, stderr bytes.Buffer
	args := []string{"-in", input, "-out", output, "-name", "Song", "-artist", "Artist", "-charter", "Charter", "-auto-offset"}
	if code := run(args, &stdout, &stderr); code != 0 { t.Fatalf("exit code = %d, stderr = %s", code, stderr.String()) }
	data, err := os.ReadFile(output)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(string(data), "Offset = 0.31333333333333335") {
		t.Fatalf("chart does not contain first stored BPM timestamp: %s", data[:min(len(data), 500)])
	}
}

func TestRunRejectsAutoOffsetCombinedWithExplicitOffset(t *testing.T) {
	var stdout, stderr bytes.Buffer
	args := []string{"-in", "source.trk", "-out", "out.chart", "-name", "Song", "-artist", "Artist", "-charter", "Charter", "-auto-offset", "-offset", "0"}
	if code := run(args, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunRequiresInputAndOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if stderr.Len() == 0 {
		t.Fatal("expected usage/error output")
	}
}

func TestRunRequiresSongMetadata(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-in", "input.trk", "-out", "output.chart"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "-name, -artist, and -charter are required") {
		t.Fatalf("unexpected error: %s", stderr.String())
	}
}

func TestRunRejectsSameInputAndOutputPath(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-in", "same.trk", "-out", "same.trk", "-name", "Song", "-artist", "Artist", "-charter", "Charter"}, &stdout, &stderr); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}

func TestRunRejectsWhitespaceRequiredValues(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-in", "   ", "-out", "out.chart", "-name", "Song", "-artist", "Artist", "-charter", "Charter"}, &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "-in is required") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	stderr.Reset()
	code = run([]string{"-in", "in.trk", "-out", "out.chart", "-name", " ", "-artist", "Artist", "-charter", "Charter"}, &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "-name, -artist, and -charter are required") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}

func TestSameExistingFileDetectsHardLinkAliases(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "source.trk")
	second := filepath.Join(dir, "alias.trk")
	if err := os.WriteFile(first, []byte("data"), 0600); err != nil { t.Fatal(err) }
	if err := os.Link(first, second); err != nil {
		t.Skipf("hard links are not available: %v", err)
	}
	if !sameExistingFile(first, second) {
		t.Fatal("hard-link aliases should be detected as the same file")
	}
}


func TestRunConvertsChartToTRKEndToEnd(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.chart")
	output := filepath.Join(dir, "result.trk")
	source := `[Song]
{
  Resolution = 192
  Offset = 0
}
[SyncTrack]
{
  0 = TS 4
  0 = B 120000
  384 = B 60000
}
[ExpertSingle]
{
  192 = N 2 96
}
`
	if err := os.WriteFile(input, []byte(source), 0600); err != nil { t.Fatal(err) }
	var stdout, stderr bytes.Buffer
	code := run([]string{"-direction", "chart-to-trk", "-in", input, "-out", output}, &stdout, &stderr)
	if code != 0 { t.Fatalf("exit code = %d, stderr = %s", code, stderr.String()) }
	data, err := os.ReadFile(output)
	if err != nil { t.Fatal(err) }
	parsed, err := trk.Parse(bytes.NewReader(data))
	if err != nil { t.Fatal(err) }
	if len(parsed.BPMChanges) != 2 || parsed.BPMChanges[1].Time != 1 { t.Fatalf("BPM markers = %#v", parsed.BPMChanges) }
	notes := parsed.Difficulties[trk.Expert]
	if len(notes) != 1 || notes[0].Lane != 2 || notes[0].Strum != 0 { t.Fatalf("Expert notes = %#v", notes) }
	if notes[0].Time != .5 || notes[0].Sustain != .25 { t.Fatalf("note timing = %#v", notes[0]) }
	if !strings.Contains(stdout.String(), "Converted") { t.Fatalf("missing success message: %s", stdout.String()) }
}

func TestRunChartToTRKCanFixOverlappingSustains(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.chart")
	output := filepath.Join(dir, "result.trk")
	source := `[Song]
{
  Resolution = 192
}
[SyncTrack]
{
  0 = B 120000
}
[ExpertSingle]
{
  0 = N 1 384
  192 = N 1 0
}
`
	if err := os.WriteFile(input, []byte(source), 0600); err != nil { t.Fatal(err) }
	var stdout, stderr bytes.Buffer
	args := []string{"-direction", "chart-to-trk", "-in", input, "-out", output, "-fix-overlapping-sustains"}
	if code := run(args, &stdout, &stderr); code != 0 { t.Fatalf("exit code = %d, stderr = %s", code, stderr.String()) }
	data, err := os.ReadFile(output)
	if err != nil { t.Fatal(err) }
	parsed, err := trk.Parse(bytes.NewReader(data))
	if err != nil { t.Fatal(err) }
	notes := parsed.Difficulties[trk.Expert]
	if len(notes) != 2 { t.Fatalf("notes = %#v", notes) }
	if notes[0].Sustain >= .5 { t.Fatalf("sustain was not shortened: %#v", notes[0]) }
	gap := notes[1].Time - (notes[0].Time + notes[0].Sustain)
	if gap < .080-1e-9 { t.Fatalf("gap = %.9f seconds, want at least 0.08", gap) }
}


func TestRunTRKToChartCanFixOverlappingSustains(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "source.trk")
	output := filepath.Join(dir, "result.chart")
	bpm := testGrid(2, 1, []float64{0, 120})
	notes := testGrid(3, 4, []float64{
		-1, -1, -1, -1,
		0, 1, 1, 0,
		0.5, 1, 0, 0,
	})
	raw := fmt.Sprintf("[Track]\nbpm=\"%s\"\nexpert=\"%s\"\n", bpm, notes)
	if err := os.WriteFile(input, []byte(raw), 0600); err != nil { t.Fatal(err) }
	var stdout, stderr bytes.Buffer
	args := []string{"-in", input, "-out", output, "-name", "Song", "-artist", "Artist", "-charter", "Charter", "-fix-overlapping-sustains"}
	if code := run(args, &stdout, &stderr); code != 0 { t.Fatalf("exit code = %d, stderr = %s", code, stderr.String()) }
	data, err := os.ReadFile(output)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(string(data), "0 = N 1 161") {
		t.Fatalf("forward conversion did not shorten the sustain to leave an 80 ms gap:\n%s", data)
	}
}
