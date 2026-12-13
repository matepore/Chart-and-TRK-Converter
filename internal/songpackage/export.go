// Package songpackage exports a converted chart and its audio as a Clone Hero song folder.
package songpackage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrInvalidMetadata = errors.New("song metadata must be non-empty and contain no line breaks")
	ErrInvalidAudio = errors.New("audio source must be a regular file with an extension")
	ErrOutputExists = errors.New("song output directory already exists")
)

type Metadata struct {
	Name string
	Artist string
	Charter string
}

// Export creates <Artist> - <Name>/{notes.chart,song.ini,song.<extension>}.
// Audio bytes are copied unchanged; the original file is never modified.
func Export(chartData []byte, audioPath, outputRoot string, metadata Metadata) (string, error) {
	if len(chartData) == 0 {
		return "", errors.New("chart data is empty")
	}
	if err := validateMetadata(metadata); err != nil {
		return "", err
	}
	if strings.TrimSpace(outputRoot) == "" {
		return "", errors.New("output root is required")
	}
	ext := filepath.Ext(audioPath)
	if ext == "" {
		return "", ErrInvalidAudio
	}
	info, err := os.Stat(audioPath)
	if err != nil {
		return "", fmt.Errorf("stat audio source: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", ErrInvalidAudio
	}

	folder := safeFolderName(metadata.Artist + " - " + metadata.Name)
	if folder == "" {
		return "", errors.New("song metadata produces an empty output folder name")
	}
	if err := os.MkdirAll(outputRoot, 0755); err != nil {
		return "", fmt.Errorf("create output root: %w", err)
	}
	finalDir := filepath.Join(outputRoot, folder)
	if _, err := os.Lstat(finalDir); err == nil {
		return "", fmt.Errorf("%w: %s", ErrOutputExists, finalDir)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect output directory: %w", err)
	}

	stageDir, err := os.MkdirTemp(outputRoot, ".chart-trk-converter-*")
	if err != nil {
		return "", fmt.Errorf("create staging directory: %w", err)
	}
	defer os.RemoveAll(stageDir)

	if err := os.WriteFile(filepath.Join(stageDir, "notes.chart"), chartData, 0644); err != nil {
		return "", fmt.Errorf("write notes.chart: %w", err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "song.ini"), []byte(iniText(metadata)), 0644); err != nil {
		return "", fmt.Errorf("write song.ini: %w", err)
	}
	if err := copyFile(audioPath, filepath.Join(stageDir, "song"+ext)); err != nil {
		return "", fmt.Errorf("copy song audio: %w", err)
	}
	if err := os.Rename(stageDir, finalDir); err != nil {
		if _, statErr := os.Lstat(finalDir); statErr == nil {
			return "", fmt.Errorf("%w: %s", ErrOutputExists, finalDir)
		}
		return "", fmt.Errorf("publish song directory: %w", err)
	}
	return finalDir, nil
}

func validateMetadata(m Metadata) error {
	for _, value := range []string{m.Name, m.Artist, m.Charter} {
		if strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n") {
			return ErrInvalidMetadata
		}
	}
	return nil
}

func iniText(m Metadata) string {
	return "[song]\r\n" +
		"name = " + m.Name + "\r\n" +
		"artist = " + m.Artist + "\r\n" +
		"charter = " + m.Charter + "\r\n"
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
