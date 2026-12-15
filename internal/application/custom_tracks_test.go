package application

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCustomTracksDirectoryUsesLocalAppData(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	got, err := CustomTracksDirectory()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "ChiptuneChampion", "custom_tracks")
	if got != want {
		t.Fatalf("directory = %q, want %q", got, want)
	}
}

func TestCustomTracksDirectoryRequiresLocalAppData(t *testing.T) {
	t.Setenv("LOCALAPPDATA", "")
	if _, err := CustomTracksDirectory(); err == nil {
		t.Fatal("expected missing LOCALAPPDATA error")
	}
}

func TestCustomTrackOutputPathNormalizesFilenameAndFolder(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	got, err := CustomTrackOutputPath("My Custom Song")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "ChiptuneChampion", "custom_tracks", "My_Custom_Song", "My_Custom_Song.trk")
	if got != want {
		t.Fatalf("path = %q, want %q", got, want)
	}
}

func TestCustomTrackOutputPathAcceptsTRKExtensionCaseInsensitively(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	got, err := CustomTrackOutputPath("My Song.TRK")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got) != "My_Song.TRK" || filepath.Base(filepath.Dir(got)) != "My_Song" {
		t.Fatalf("path = %q, want matching My_Song folder and file", got)
	}
}

func TestCustomTrackOutputPathRejectsInvalidNames(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	for _, name := range []string{"", "../outside", `folder\song`, "bad:name", "song.chart", "CON"} {
		if _, err := CustomTrackOutputPath(name); err == nil {
			t.Errorf("CustomTrackOutputPath(%q) succeeded; want error", name)
		}
	}
}

func TestConvertChartToCustomTracksDoesNotOverwrite(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	path, err := CustomTrackOutputPath("Existing Track")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("keep me"), 0644); err != nil {
		t.Fatal(err)
	}
	chartPath := filepath.Join(root, "input.chart")
	chartData := "[Song]\n{\nResolution = 192\n}\n[SyncTrack]\n{\n0 = B 120000\n}\n[ExpertSingle]\n{\n192 = N 0 0\n}\n"
	if err := os.WriteFile(chartPath, []byte(chartData), 0644); err != nil {
		t.Fatal(err)
	}
	_, err = ConvertChartToCustomTracks(ReverseRequest{InputPath: chartPath}, "Existing Track")
	if err == nil || !strings.Contains(err.Error(), "without overwriting") {
		t.Fatalf("error = %v, want existing destination protection error", err)
	}
	content, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(content) != "keep me" {
		t.Fatalf("existing file was modified: %q", content)
	}
}
