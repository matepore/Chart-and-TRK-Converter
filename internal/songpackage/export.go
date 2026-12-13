// Package songpackage exports a converted chart and its audio as a Clone Hero song folder.
package songpackage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"
)

var (
	ErrInvalidMetadata = errors.New("song metadata is invalid")
	ErrInvalidAudio = errors.New("audio source must be a regular file with an extension")
	ErrOutputExists = errors.New("song output directory already exists")
	ErrEmptyChart = errors.New("chart data is empty")
	ErrMissingOutputRoot = errors.New("output root is required")
	ErrUnsafeFolderName = errors.New("song metadata produces an empty output folder name")
)

type Metadata struct {
	Name string
	Artist string
	Album string
	Genre string
	Year string
	Charter string
	SongLength string
	DiffGuitar string
	PreviewStartTime string
	Icon string
	Count string
}

// Export creates <Artist> - <Name>/{notes.chart,song.ini,song.<extension>}.
// Audio bytes are copied unchanged; the original file is never modified.
func Export(chartData []byte, audioPath, outputRoot string, metadata Metadata) (string, error) {
	if len(chartData) == 0 {
		return "", ErrEmptyChart
	}
	if err := validateMetadata(metadata); err != nil {
		return "", err
	}
	if strings.TrimSpace(outputRoot) == "" {
		return "", ErrMissingOutputRoot
	}
	ext := filepath.Ext(audioPath)
	if ext == "" || strings.TrimSpace(audioPath) == "" {
		return "", ErrInvalidAudio
	}
	info, err := os.Stat(audioPath)
	if err != nil {
		return "", fmt.Errorf("inspect audio source %q: %w", audioPath, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %q is not a regular file", ErrInvalidAudio, audioPath)
	}

	folder := safeFolderName(metadata.Artist + " - " + metadata.Name)
	if err := validateFolderName(folder); err != nil {
		return "", err
	}
	if err := os.MkdirAll(outputRoot, 0755); err != nil {
		return "", fmt.Errorf("create output root %q: %w", outputRoot, err)
	}
	finalDir := filepath.Join(outputRoot, folder)
	if _, err := os.Lstat(finalDir); err == nil {
		return "", fmt.Errorf("%w: %s", ErrOutputExists, finalDir)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect output directory %q: %w", finalDir, err)
	}

	stageDir, err := os.MkdirTemp(outputRoot, ".chart-trk-converter-*")
	if err != nil {
		return "", fmt.Errorf("create staging directory in %q: %w", outputRoot, err)
	}
	defer os.RemoveAll(stageDir)

	if err := os.WriteFile(filepath.Join(stageDir, "notes.chart"), chartData, 0644); err != nil {
		return "", fmt.Errorf("write notes.chart: %w", err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "song.ini"), []byte(iniText(metadata)), 0644); err != nil {
		return "", fmt.Errorf("write song.ini: %w", err)
	}
	if err := copyFile(audioPath, filepath.Join(stageDir, "song"+ext)); err != nil {
		return "", fmt.Errorf("copy audio source %q: %w", audioPath, err)
	}
	if err := os.Rename(stageDir, finalDir); err != nil {
		if _, statErr := os.Lstat(finalDir); statErr == nil {
			return "", fmt.Errorf("%w: %s", ErrOutputExists, finalDir)
		}
		return "", fmt.Errorf("publish song directory %q: %w", finalDir, err)
	}
	return finalDir, nil
}

func validateMetadata(m Metadata) error {
	required := []struct{name, value string}{
		{"name", m.Name}, {"artist", m.Artist}, {"charter", m.Charter},
	}
	optional := []struct{name, value string}{
		{"album", m.Album}, {"genre", m.Genre}, {"year", m.Year}, {"song_length", m.SongLength},
		{"diff_guitar", m.DiffGuitar}, {"preview_start_time", m.PreviewStartTime}, {"icon", m.Icon}, {"count", m.Count},
	}
	for _, field := range append(required, optional...) {
		if strings.ContainsAny(field.value, "\r\n") {
			return fmt.Errorf("%w: %s must not contain line breaks", ErrInvalidMetadata, field.name)
		}
	}
	for _, field := range required {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%w: %s is required and must not be blank", ErrInvalidMetadata, field.name)
		}
	}
	for _, field := range []struct{name, value string}{
		{"song_length", m.SongLength}, {"diff_guitar", m.DiffGuitar},
		{"preview_start_time", m.PreviewStartTime}, {"count", m.Count},
	} {
		if field.value != "" {
			if _, err := strconv.ParseUint(field.value, 10, 64); err != nil {
				return fmt.Errorf("%w: %s must be a non-negative base-10 integer (got %q)", ErrInvalidMetadata, field.name, field.value)
			}
		}
	}
	return nil
}

func iniText(m Metadata) string {
	var b strings.Builder
	b.WriteString("[song]\r\n")
	writeINIField(&b, "name", m.Name)
	writeINIField(&b, "artist", m.Artist)
	writeINIField(&b, "album", m.Album)
	writeINIField(&b, "genre", m.Genre)
	writeINIField(&b, "year", m.Year)
	writeINIField(&b, "charter", m.Charter)
	writeINIField(&b, "song_length", m.SongLength)
	writeINIField(&b, "diff_guitar", m.DiffGuitar)
	writeINIField(&b, "preview_start_time", m.PreviewStartTime)
	writeINIField(&b, "icon", m.Icon)
	writeINIField(&b, "count", m.Count)
	return b.String()
}

func writeINIField(b *strings.Builder, key, value string) {
	if value != "" {
		b.WriteString(key)
		b.WriteString(" = ")
		b.WriteString(value)
		b.WriteString("\r\n")
	}
}


func validateFolderName(folder string) error {
	if folder == "" {
		return fmt.Errorf("%w; artist and song name do not form a valid Windows folder name", ErrUnsafeFolderName)
	}
	if units := len(utf16.Encode([]rune(folder))); units > 255 {
		return fmt.Errorf("%w: generated folder name is %d UTF-16 code units; Windows allows at most 255", ErrUnsafeFolderName, units)
	}
	return nil
}

func safeFolderName(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\\|?*`, r) {
			return '_'
		}
		return r
	}, value)
	value = strings.TrimRight(strings.TrimSpace(value), ".")
	if value == "" || value == "." || value == ".." {
		return ""
	}
	base := strings.ToUpper(strings.SplitN(value, ".", 2)[0])
	switch base {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		value = "_" + value
	}
	return value
}

func copyFile(source, destination string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
