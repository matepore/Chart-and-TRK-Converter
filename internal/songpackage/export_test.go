package songpackage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestExportCreatesCloneHeroSongFolder(t *testing.T) {
	root := t.TempDir()
	audio := filepath.Join(root, "source.ogg")
	audioBytes := []byte("audio bytes must be copied unchanged")
	if err := os.WriteFile(audio, audioBytes, 0600); err != nil {
		t.Fatal(err)
	}

	gotDir, err := Export([]byte("[Song]\r\n"), audio, filepath.Join(root, "output"), Metadata{
		Name: "Pixelated Rainbow", Artist: "Example Artist", Charter: "Example Charter",
	})
	if err != nil {
		t.Fatal(err)
	}
	wantDir := filepath.Join(root, "output", "Example Artist - Pixelated Rainbow")
	if gotDir != wantDir {
		t.Fatalf("output directory = %q, want %q", gotDir, wantDir)
	}

	chart, err := os.ReadFile(filepath.Join(gotDir, "notes.chart"))
	if err != nil || string(chart) != "[Song]\r\n" {
		t.Fatalf("notes.chart = %q, err = %v", chart, err)
	}
	ini, err := os.ReadFile(filepath.Join(gotDir, "song.ini"))
	if err != nil {
		t.Fatal(err)
	}
	wantINI := "[song]\r\nname = Pixelated Rainbow\r\nartist = Example Artist\r\ncharter = Example Charter\r\n"
	if string(ini) != wantINI {
		t.Fatalf("song.ini = %q, want %q", ini, wantINI)
	}
	copiedAudio, err := os.ReadFile(filepath.Join(gotDir, "song.ogg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(copiedAudio) != string(audioBytes) {
		t.Fatal("audio content changed during export")
	}
}


func TestINITextIncludesOptionalMetadataInCloneHeroOrder(t *testing.T) {
	got := iniText(Metadata{
		Name: "Song", Artist: "Artist", Album: "Album", Genre: "Rock", Year: "2026",
		Charter: "Charter", SongLength: "350206", DiffGuitar: "2",
		PreviewStartTime: "154450", Icon: "example", Count: "0",
	})
	want := "[song]\r\n" +
		"name = Song\r\n" +
		"artist = Artist\r\n" +
		"album = Album\r\n" +
		"genre = Rock\r\n" +
		"year = 2026\r\n" +
		"charter = Charter\r\n" +
		"song_length = 350206\r\n" +
		"diff_guitar = 2\r\n" +
		"preview_start_time = 154450\r\n" +
		"icon = example\r\n" +
		"count = 0\r\n"
	if got != want { t.Fatalf("INI text = %q, want %q", got, want) }
}

func TestValidateMetadataRejectsInvalidOptionalNumericFields(t *testing.T) {
	valid := Metadata{Name: "Song", Artist: "Artist", Charter: "Charter"}
	cases := []Metadata{
		func() Metadata { m := valid; m.SongLength = "-1"; return m }(),
		func() Metadata { m := valid; m.DiffGuitar = "easy"; return m }(),
		func() Metadata { m := valid; m.PreviewStartTime = "1.5"; return m }(),
		func() Metadata { m := valid; m.Count = "one"; return m }(),
	}
	for i, metadata := range cases {
		if err := validateMetadata(metadata); !errorsIs(err, ErrInvalidMetadata) {
			t.Errorf("case %d error = %v, want ErrInvalidMetadata", i, err)
		}
	}
}

func TestExportRejectsExistingSongDirectory(t *testing.T) {
	root := t.TempDir()
	audio := filepath.Join(root, "song.mp3")
	if err := os.WriteFile(audio, []byte("audio"), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	if _, err := Export([]byte("chart"), audio, out, Metadata{Name: "Song", Artist: "Artist", Charter: "Charter"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Export([]byte("chart"), audio, out, Metadata{Name: "Song", Artist: "Artist", Charter: "Charter"}); !errorsIs(err, ErrOutputExists) {
		t.Fatalf("second export error = %v, want ErrOutputExists", err)
	}
}

func TestExportSanitizesWindowsPathCharacters(t *testing.T) {
	root := t.TempDir()
	audio := filepath.Join(root, "song.wav")
	if err := os.WriteFile(audio, []byte("audio"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Export([]byte("chart"), audio, root, Metadata{Name: "Song/One", Artist: "A:B", Charter: "Charter"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(filepath.Base(got), `<>:"/\\|?*`) {
		t.Fatalf("unsafe output folder name %q", filepath.Base(got))
	}
}

func TestExportRejectsInvalidMetadataAndAudio(t *testing.T) {
	root := t.TempDir()
	audio := filepath.Join(root, "song")
	if err := os.WriteFile(audio, []byte("audio"), 0600); err != nil {
		t.Fatal(err)
	}
	valid := Metadata{Name: "Song", Artist: "Artist", Charter: "Charter"}
	if _, err := Export([]byte("chart"), audio, root, valid); !errorsIs(err, ErrInvalidAudio) {
		t.Fatalf("audio error = %v, want ErrInvalidAudio", err)
	}
	invalid := valid
	invalid.Name = "Song\nInjected = value"
	if _, err := Export([]byte("chart"), filepath.Join(root, "song.wav"), root, invalid); !errorsIs(err, ErrInvalidMetadata) {
		t.Fatalf("metadata error = %v, want ErrInvalidMetadata", err)
	}
}

// Keep the test compatible with the Go standard library version in go.mod.
func errorsIs(err, target error) bool {
	for err != nil {
		if err == target { return true }
		type unwrapper interface { Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok { return false }
		err = u.Unwrap()
	}
	return false
}

func TestValidateFolderNameUsesWindowsUTF16ComponentLimit(t *testing.T) {
	if err := validateFolderName(strings.Repeat("a", 255)); err != nil {
		t.Fatalf("255 ASCII UTF-16 units should be accepted: %v", err)
	}
	if err := validateFolderName(strings.Repeat("😀", 127)); err != nil {
		t.Fatalf("254 supplementary-character UTF-16 units should be accepted: %v", err)
	}
	if err := validateFolderName(strings.Repeat("😀", 128)); !errorsIs(err, ErrUnsafeFolderName) {
		t.Fatalf("256 UTF-16 units error = %v, want ErrUnsafeFolderName", err)
	}
	if err := validateFolderName(""); !errorsIs(err, ErrUnsafeFolderName) {
		t.Fatalf("empty folder error = %v, want ErrUnsafeFolderName", err)
	}
	if got := len(utf16.Encode([]rune(strings.Repeat("😀", 128)))); got != 256 {
		t.Fatalf("test fixture has %d UTF-16 units, want 256", got)
	}
}
