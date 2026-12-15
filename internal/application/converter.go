package application

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chartwriter"
	"github.com/matepore/Chart-and-TRK-Converter/internal/convert"
	"github.com/matepore/Chart-and-TRK-Converter/internal/songpackage"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

type Metadata struct {
	Name             string `json:"name"`
	Artist           string `json:"artist"`
	Charter          string `json:"charter"`
	Album            string `json:"album"`
	Genre            string `json:"genre"`
	Year             string `json:"year"`
	SongLength       string `json:"songLength"`
	DiffGuitar       string `json:"diffGuitar"`
	PreviewStartTime string `json:"previewStartTime"`
	Icon             string `json:"icon"`

}

type Request struct {
	InputPath     string   `json:"inputPath"`
	OutputPath    string   `json:"outputPath"`
	AudioPath     string   `json:"audioPath"`
	OutputDir     string   `json:"outputDir"`
	Metadata      Metadata `json:"metadata"`
	OffsetSeconds float64  `json:"offsetSeconds"`
	AutoOffset    bool     `json:"autoOffset"`
	FixOverlappingSustains bool `json:"fixOverlappingSustains"`
}

type Result struct {
	OutputPath string `json:"outputPath"`
}

// ConvertTRKToChart coordinates the forward TRK reader, neutral chart model,
// and Clone Hero exporters. Reverse conversion is implemented separately in
// ConvertChartToTRK while sharing the same intermediate model.
func ConvertTRKToChart(request Request) (Result, error) {
	if strings.TrimSpace(request.InputPath) == "" {
		return Result{}, fmt.Errorf("input TRK path is required")
	}
	if strings.TrimSpace(request.Metadata.Name) == "" ||
		strings.TrimSpace(request.Metadata.Artist) == "" ||
		strings.TrimSpace(request.Metadata.Charter) == "" {
		return Result{}, fmt.Errorf("song name, artist, and charter are required")
	}
	if math.IsNaN(request.OffsetSeconds) || math.IsInf(request.OffsetSeconds, 0) {
		return Result{}, fmt.Errorf("song offset must be finite")
	}

	packageMode := strings.TrimSpace(request.AudioPath) != ""
	if packageMode {
		if strings.TrimSpace(request.OutputDir) == "" || strings.TrimSpace(request.OutputPath) != "" {
			return Result{}, fmt.Errorf("song-folder mode requires an audio file and output directory, and cannot use a chart output path")
		}
	} else if strings.TrimSpace(request.OutputPath) == "" || strings.TrimSpace(request.OutputDir) != "" {
		return Result{}, fmt.Errorf("chart-only mode requires an output .chart path and cannot use an output directory")
	}

	inputPath, err := filepath.Abs(request.InputPath)
	if err != nil { return Result{}, fmt.Errorf("resolve input path: %w", err) }

	var outputPath string
	if !packageMode {
		outputPath, err = filepath.Abs(request.OutputPath)
		if err != nil { return Result{}, fmt.Errorf("resolve output path: %w", err) }
		if inputPath == outputPath || sameExistingFile(inputPath, outputPath) {
			return Result{}, fmt.Errorf("input and output refer to the same file; choose a different output path")
		}
		if info, statErr := os.Stat(outputPath); statErr == nil && info.IsDir() {
			return Result{}, fmt.Errorf("output path %q is a directory; specify a .chart file path", request.OutputPath)
		} else if statErr != nil && !os.IsNotExist(statErr) {
			return Result{}, fmt.Errorf("inspect output path %q: %w", outputPath, statErr)
		}
	} else {
		audioPath, pathErr := filepath.Abs(request.AudioPath)
		if pathErr != nil { return Result{}, fmt.Errorf("resolve audio path: %w", pathErr) }
		if inputPath == audioPath || sameExistingFile(inputPath, audioPath) {
			return Result{}, fmt.Errorf("TRK input and audio source refer to the same file; choose separate files")
		}
	}

	inputFile, err := os.Open(inputPath)
	if err != nil { return Result{}, fmt.Errorf("open TRK input %q: %w", request.InputPath, err) }
	track, parseErr := trk.Parse(inputFile)
	closeErr := inputFile.Close()
	if parseErr != nil { return Result{}, fmt.Errorf("invalid TRK file %q: %w", request.InputPath, parseErr) }
	if closeErr != nil { return Result{}, fmt.Errorf("close input: %w", closeErr) }

	converted, err := convert.Convert(track)
	if err != nil { return Result{}, fmt.Errorf("convert track: %w", err) }
	if request.FixOverlappingSustains {
		if err := convert.FixOverlappingSustains(converted, convert.OverlappingSustainGapSeconds); err != nil { return Result{}, fmt.Errorf("fix overlapping sustains: %w", err) }
	}
	offset := request.OffsetSeconds
	if request.AutoOffset { offset = converted.SourceAudioOffsetSeconds }

	var chartData bytes.Buffer
	if err := chartwriter.Write(&chartData, converted, chartwriter.Options{
		Name: request.Metadata.Name, Artist: request.Metadata.Artist,
		Charter: request.Metadata.Charter, OffsetSeconds: offset,
	}); err != nil { return Result{}, fmt.Errorf("prepare chart output: %w", err) }

	if packageMode {
		dir, err := songpackage.Export(chartData.Bytes(), request.AudioPath, request.OutputDir, songpackage.Metadata{
			Name: request.Metadata.Name, Artist: request.Metadata.Artist,
			Album: request.Metadata.Album, Genre: request.Metadata.Genre,
			Year: request.Metadata.Year, Charter: request.Metadata.Charter,
			SongLength: request.Metadata.SongLength, DiffGuitar: request.Metadata.DiffGuitar,
			PreviewStartTime: request.Metadata.PreviewStartTime, Icon: request.Metadata.Icon,

		})
		if err != nil { return Result{}, fmt.Errorf("export song folder: %w", err) }
		return Result{OutputPath: dir}, nil
	}
	if err := os.WriteFile(outputPath, chartData.Bytes(), 0644); err != nil {
		return Result{}, fmt.Errorf("write chart output %q: %w", request.OutputPath, err)
	}
	return Result{OutputPath: outputPath}, nil
}

func sameExistingFile(first, second string) bool {
	firstInfo, firstErr := os.Stat(first)
	if firstErr != nil { return false }
	secondInfo, secondErr := os.Stat(second)
	if secondErr != nil { return false }
	return os.SameFile(firstInfo, secondInfo)
}
