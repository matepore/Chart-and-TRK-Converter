package application

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chartreader"
	"github.com/matepore/Chart-and-TRK-Converter/internal/convert"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

type ReverseRequest struct {
	InputPath string `json:"inputPath"`
	OutputPath string `json:"outputPath"`
	FixOverlappingSustains bool `json:"fixOverlappingSustains"`
}

// ConvertChartToTRK converts a Clone Hero .chart file into a Chiptune Champion .trk file.
func ConvertChartToTRK(request ReverseRequest) (Result, error) {
	return convertChartToTRK(request, false)
}

func convertChartToTRK(request ReverseRequest, refuseOverwrite bool) (Result, error) {
	if strings.TrimSpace(request.InputPath) == "" { return Result{}, fmt.Errorf("input chart path is required") }
	if strings.TrimSpace(request.OutputPath) == "" { return Result{}, fmt.Errorf("output TRK path is required") }
	inputPath, err := filepath.Abs(request.InputPath)
	if err != nil { return Result{}, fmt.Errorf("resolve input path: %w", err) }
	outputPath, err := filepath.Abs(request.OutputPath)
	if err != nil { return Result{}, fmt.Errorf("resolve output path: %w", err) }
	if inputPath == outputPath || sameExistingFile(inputPath, outputPath) {
		return Result{}, fmt.Errorf("input and output refer to the same file; choose a different output path")
	}
	if info, statErr := os.Stat(outputPath); statErr == nil && info.IsDir() {
		return Result{}, fmt.Errorf("output path %q is a directory; specify a .trk file path", request.OutputPath)
	} else if statErr != nil && !os.IsNotExist(statErr) {
		return Result{}, fmt.Errorf("inspect output path %q: %w", outputPath, statErr)
	}
	input, err := os.Open(inputPath)
	if err != nil { return Result{}, fmt.Errorf("open chart input %q: %w", request.InputPath, err) }
	converted, parseErr := chartreader.Parse(input)
	closeErr := input.Close()
	if parseErr != nil { return Result{}, fmt.Errorf("invalid Clone Hero chart %q: %w", request.InputPath, parseErr) }
	if closeErr != nil { return Result{}, fmt.Errorf("close chart input: %w", closeErr) }
	if request.FixOverlappingSustains {
		if err := convert.FixOverlappingSustains(converted, convert.OverlappingSustainGapSeconds); err != nil {
			return Result{}, fmt.Errorf("fix overlapping sustains: %w", err)
		}
	}
	var output bytes.Buffer
	if err := trk.Write(&output, converted); err != nil { return Result{}, fmt.Errorf("prepare TRK output: %w", err) }
	if refuseOverwrite {
		file, createErr := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if createErr != nil {
			return Result{}, fmt.Errorf("create TRK output %q without overwriting an existing file: %w", request.OutputPath, createErr)
		}
		_, writeErr := file.Write(output.Bytes())
		closeErr := file.Close()
		if writeErr != nil {
			_ = os.Remove(outputPath)
			return Result{}, fmt.Errorf("write TRK output %q: %w", request.OutputPath, writeErr)
		}
		if closeErr != nil {
			_ = os.Remove(outputPath)
			return Result{}, fmt.Errorf("close TRK output %q: %w", request.OutputPath, closeErr)
		}
	} else if err := os.WriteFile(outputPath, output.Bytes(), 0644); err != nil {
		return Result{}, fmt.Errorf("write TRK output %q: %w", request.OutputPath, err)
	}
	return Result{OutputPath: outputPath}, nil
}
