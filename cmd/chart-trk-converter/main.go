package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/matepore/Chart-and-TRK-Converter/internal/application"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("chart-trk-converter", flag.ContinueOnError)
	flags.SetOutput(stderr)
	direction := flags.String("direction", "trk-to-chart", "conversion direction: trk-to-chart or chart-to-trk")
	input := flags.String("in", "", "input file (.trk or .chart, depending on direction)")
	output := flags.String("out", "", "output file (.chart or .trk, depending on direction)")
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

	offset := flags.Float64("offset", 0, "explicit Clone Hero [Song] Offset in seconds (default: 0)")
	autoOffset := flags.Bool("auto-offset", false, "use the first stored BPM marker time as a candidate Clone Hero offset")
	fixSustains := flags.Bool("fix-overlapping-sustains", false, "leave an 80 ms gap before the next note in the same lane")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Convert between Chiptune Champion .trk and Clone Hero .chart files.")
		fmt.Fprintln(stderr, "Use -direction chart-to-trk for reverse conversion; default is trk-to-chart.")
		fmt.Fprintln(stderr, "\nUsage:")
		fmt.Fprintln(stderr, "  Reverse: chart-trk-converter -direction chart-to-trk -in input.chart -out output.trk [-fix-overlapping-sustains]")
		fmt.Fprintln(stderr, "  Chart only: chart-trk-converter -in input.trk -out output.chart -name NAME -artist ARTIST -charter CHARTER [options]")
		fmt.Fprintln(stderr, "  Song folder: chart-trk-converter -in input.trk -audio song.ogg -out-dir OUTPUT -name NAME -artist ARTIST -charter CHARTER [options]")
		fmt.Fprintln(stderr, "  Timing: add -auto-offset to test the TRK-derived candidate offset; -offset overrides it and cannot be combined.")
		fmt.Fprintln(stderr, "\nOptions:")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp { return 0 }
		return 2
	}
	if *direction == "chart-to-trk" {
		offsetExplicit := false
		flags.Visit(func(f *flag.Flag) { if f.Name == "offset" { offsetExplicit = true } })
		if *autoOffset || offsetExplicit {
			fmt.Fprintln(stderr, "Error: -offset and -auto-offset apply only to TRK-to-chart conversion.")
			return 2
		}
		if strings.TrimSpace(*input) == "" || strings.TrimSpace(*output) == "" || *audio != "" || *outputDir != "" {
			flags.Usage()
			fmt.Fprintln(stderr, "\nError: chart-to-trk requires -in and -out and cannot use -audio or -out-dir.")
			return 2
		}
		result, err := application.ConvertChartToTRK(application.ReverseRequest{
			InputPath: *input, OutputPath: *output, FixOverlappingSustains: *fixSustains,
		})
		if err != nil { fmt.Fprintln(stderr, err); return 1 }
		fmt.Fprintf(stdout, "Converted %s -> %s\n", *input, result.OutputPath)
		return 0
	}
	if *direction != "trk-to-chart" {
		fmt.Fprintf(stderr, "Error: unsupported conversion direction %q.\n", *direction)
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
	if err != nil { fmt.Fprintf(stderr, "resolve input path: %v\n", err); return 1 }
	if !packageMode {
		outputPath, pathErr := filepath.Abs(*output)
		if pathErr != nil { fmt.Fprintf(stderr, "resolve output path: %v\n", pathErr); return 1 }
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
		if pathErr != nil { fmt.Fprintf(stderr, "resolve audio path: %v\n", pathErr); return 1 }
		if inputPath == audioPath || sameExistingFile(inputPath, audioPath) {
			fmt.Fprintln(stderr, "Error: TRK input and audio source refer to the same file; choose separate files.")
			return 2
		}
	}

	result, err := application.ConvertTRKToChart(application.Request{
		InputPath: *input, OutputPath: *output, AudioPath: *audio, OutputDir: *outputDir,
		Metadata: application.Metadata{
			Name: *name, Artist: *artist, Charter: *charter, Album: *album, Genre: *genre,
			Year: *year, SongLength: *songLength, DiffGuitar: *diffGuitar,
			PreviewStartTime: *previewStart, Icon: *icon,
		},
		OffsetSeconds: *offset, AutoOffset: *autoOffset, FixOverlappingSustains: *fixSustains,
	})
	if err != nil { fmt.Fprintf(stderr, "%v\n", err); return 1 }
	if packageMode {
		fmt.Fprintf(stdout, "Exported %s -> %s\n", *input, result.OutputPath)
	} else {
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
