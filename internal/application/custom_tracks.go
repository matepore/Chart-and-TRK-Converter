package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const customTracksRelativePath = "ChiptuneChampion/custom_tracks"

// CustomTracksDirectory returns the current Windows user's Chiptune Champion custom-track directory.
func CustomTracksDirectory() (string, error) {
	localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if localAppData == "" {
		return "", fmt.Errorf("LOCALAPPDATA is not set; cannot locate Chiptune Champion's custom_tracks directory")
	}
	return filepath.Join(localAppData, filepath.FromSlash(customTracksRelativePath)), nil
}

// CustomTrackOutputPath normalizes a user-provided track name and resolves it inside custom_tracks.
// Spaces are replaced with underscores and the .trk extension is added when omitted.
func CustomTrackOutputPath(fileName string) (string, error) {
	name := strings.TrimSpace(fileName)
	if name == "" {
		return "", fmt.Errorf("track filename is required")
	}
	if strings.ContainsAny(name, `/\\<>:"|?*`) {
		return "", fmt.Errorf("track filename must not contain path separators or Windows-invalid characters")
	}
	name = strings.ReplaceAll(name, " ", "_")
	ext := filepath.Ext(name)
	if ext == "" {
		name += ".trk"
	} else if !strings.EqualFold(ext, ".trk") {
		return "", fmt.Errorf("track filename must use the .trk extension")
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if base == "" || strings.HasSuffix(base, ".") || strings.HasSuffix(base, " ") {
		return "", fmt.Errorf("track filename is not valid on Windows")
	}
	if isReservedWindowsName(base) {
		return "", fmt.Errorf("track filename %q is reserved by Windows", base)
	}
	dir, err := CustomTracksDirectory()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func isReservedWindowsName(name string) bool {
	upper := strings.ToUpper(strings.TrimRight(name, ". "))
	switch upper {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) {
		return upper[3] >= '1' && upper[3] <= '9'
	}
	return false
}

// ConvertChartToCustomTracks saves a converted chart directly into the current user's Chiptune Champion folder.
func ConvertChartToCustomTracks(request ReverseRequest, fileName string) (Result, error) {
	outputPath, err := CustomTrackOutputPath(fileName)
	if err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return Result{}, fmt.Errorf("create Chiptune Champion custom_tracks directory %q: %w", filepath.Dir(outputPath), err)
	}
	request.OutputPath = outputPath
	return convertChartToTRK(request, true)
}
