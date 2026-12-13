package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chartwriter"
	"github.com/matepore/Chart-and-TRK-Converter/internal/convert"
	"github.com/matepore/Chart-and-TRK-Converter/internal/songpackage"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("chart-trk-converter", flag.ContinueOnError)
	flags.SetOutput(stderr)
	input := flags.String("in", "", "input Chiptune Champion .trk file")
	output := flags.String("out", "", "output Clone Hero .chart file (chart-only mode)")
	audio := flags.String("audio", "", "source song audio file (enables complete song-folder export)")
	outputDir := flags.String("out-dir", "", "parent directory for the exported Artist - Song folder")
	name := flags.String("name", "", "song name (required)")
	artist := flags.String("artist", "", "song artist (required)")
	charter := flags.String("charter", "", "chart author (required)")
	album := flags.String("album", "", "song album (optional)")
	genre := flags.String("genre", "", "song genre (optional)")
	year := flags.String("year", "", "release year (optional)")
	songLength := flags.String("song-length", "", "song duration in milliseconds (optional)")
	diffGuitar := flags.String("diff-guitar", "", "guitar difficulty value for song.ini (optional)")
	previewStart := flags.String("preview-start-time", "", "preview start time in milliseconds (optional)")
	icon := flags.String("icon", "", "Clone Hero song icon name (optional)")
	count := flags.String("count", "", "song.ini count value (optional)")
	offset := flags.Float64("offset", 0, "explicit Clone Hero [Song] Offset in seconds (default: 0)")
	autoOffset := flags.Bool("auto-offset", false, "use the first stored BPM marker time as a candidate Clone Hero offset")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Convert a Chiptune Champion .trk file to a Clone Hero chart or complete song folder.")
		fmt.Fprintln(stderr, "\nUsage:")
		fmt.Fprintln(stderr, "  Chart only: chart-trk-converter -in input.trk -out output.chart -name NAME -artist ARTIST -charter CHARTER [options]")
		fmt.Fprintln(stderr, "  Song folder: chart-trk-converter -in input.trk -audio song.ogg -out-dir OUTPUT -name NAME -artist ARTIST -charter CHARTER [options]")
		fmt.Fprintln(stderr, "  Timing: add -auto-offset to test the TRK-derived candidate offset; -offset overrides it and cannot be combined.")
		fmt.Fprintln(stderr, "\nOptions:")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if strings.TrimSpace(*input) == "" {
		flags.Usage()
		fmt.Fprintln(stderr, "\nError: -in is required.")
		return 2
	}

	packageMode := *audio != ""
	if packageMode && (*outputDir == "" || *output != "") {
		flags.Usage()
		fmt.Fprintln(stderr, "\nError: package mode requires -audio and -out-dir, and cannot be combined with -out.")
		return 2
	}
	if !packageMode && (*output == "" || *outputDir != "") {
		flags.Usage()
		fmt.Fprintln(stderr, "\nError: chart-only mode requires -out and cannot use -out-dir.")
		return 2
	}
	offsetExplicit := false
	flags.Visit(func(f *flag.Flag) { if f.Name == "offset" { offsetExplicit = true } })
	if *autoOffset && offsetExplicit {
		fmt.Fprintln(stderr, "Error: -auto-offset cannot be combined with -offset.")
		return 2
	}
	if strings.TrimSpace(*name) == "" || strings.TrimSpace(*artist) == "" || strings.TrimSpace(*charter) == "" {
		flags.Usage()
		fmt.Fprintln(stderr, "\nError: -name, -artist, and -charter are required.")
		return 2
	}

	inputPath, err := filepath.Abs(*input)
	if err != nil {
		fmt.Fprintf(stderr, "resolve input path: %v\n", err)
		return 1
	}

	var outputPath string
	if !packageMode {
		outputPath, err = filepath.Abs(*output)
		if err != nil {
			fmt.Fprintf(stderr, "resolve output path: %v\n", err)
			return 1
		}
		if inputPath == outputPath || sameExistingFile(inputPath, outputPath) {
			fmt.Fprintln(stderr, "Error: input and output refer to the same file; choose a different output path.")
			return 2
		}
		if info, statErr := os.Stat(outputPath); statErr == nil && info.IsDir() {
			fmt.Fprintf(stderr, "Error: output path %q is a directory; specify a .chart file path.\n", *output)
			return 2
		} else if statErr != nil && !os.IsNotExist(statErr) {
			fmt.Fprintf(stderr, "inspect output path %q: %v\n", outputPath, statErr)
			return 1
		}
	} else {
		audioPath, pathErr := filepath.Abs(*audio)
		if pathErr != nil {
			fmt.Fprintf(stderr, "resolve audio path: %v\n", pathErr)
			return 1
		}
		if inputPath == audioPath || sameExistingFile(inputPath, audioPath) {
			fmt.Fprintln(stderr, "Error: TRK input and audio source refer to the same file; choose separate files.")
			return 2
		}
	}

	inputFile, err := os.Open(inputPath)
	if err != nil {
		fmt.Fprintf(stderr, "open TRK input %q: %v\n", *input, err)
		return 1
	}
	track, parseErr := trk.Parse(inputFile)
	closeErr := inputFile.Close()
	if parseErr != nil {
		fmt.Fprintf(stderr, "invalid TRK file %q: %v\n", *input, parseErr)
		return 1
	}
	if closeErr != nil {
		fmt.Fprintf(stderr, "close input: %v\n", closeErr)
		return 1
	}

	converted, err := convert.Convert(track)
	if err != nil {
		fmt.Fprintf(stderr, "convert track: %v\n", err)
		return 1
	}

	chartOffset := *offset
	if *autoOffset {
		chartOffset = converted.SourceAudioOffsetSeconds
	}

	var chartData bytes.Buffer
	if err := chartwriter.Write(&chartData, converted, chartwriter.Options{
		Name: *name, Artist: *artist, Charter: *charter, OffsetSeconds: chartOffset,
	}); err != nil {
		fmt.Fprintf(stderr, "prepare chart output: %v\n", err)
		return 1
	}

	if packageMode {
		dir, exportErr := songpackage.Export(chartData.Bytes(), *audio, *outputDir, songpackage.Metadata{
			Name: *name, Artist: *artist, Album: *album, Genre: *genre, Year: *year, Charter: *charter,
			SongLength: *songLength, DiffGuitar: *diffGuitar, PreviewStartTime: *previewStart, Icon: *icon, Count: *count,
		})
		if exportErr != nil {
			fmt.Fprintf(stderr, "export song folder: %v\n", exportErr)
			return 1
		}
		fmt.Fprintf(stdout, "Exported %s -> %s\n", *input, dir)
	} else {
		if err := os.WriteFile(outputPath, chartData.Bytes(), 0644); err != nil {
			fmt.Fprintf(stderr, "write chart output %q: %v\n", *output, err)
			return 1
		}
		fmt.Fprintf(stdout, "Converted %s -> %s\n", *input, *output)
	}
	return 0
}

func sameExistingFile(first, second string) bool {
	firstInfo, firstErr := os.Stat(first)
	if firstErr != nil { return false }
	secondInfo, secondErr := os.Stat(second)
	if secondErr != nil { return false }
	return os.SameFile(firstInfo, secondInfo)
}
