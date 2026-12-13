package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chartwriter"
	"github.com/matepore/Chart-and-TRK-Converter/internal/convert"
	"github.com/matepore/Chart-and-TRK-Converter/internal/trk"\n\t"github.com/matepore/Chart-and-TRK-Converter/internal/songpackage"
	"github.com/matepore/Chart-and-TRK-Converter/internal/songpackage"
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
	offset := flags.Float64("offset", 0, "Clone Hero [Song] Offset in seconds (default: 0)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Convert a Chiptune Champion .trk file to a Clone Hero chart or complete song folder.")
		fmt.Fprintln(stderr, "\nUsage:")
		fmt.Fprintln(stderr, "  Chart only: chart-trk-converter -in input.trk -out output.chart -name NAME -artist ARTIST -charter CHARTER [options]")
		fmt.Fprintln(stderr, "  Song folder: chart-trk-converter -in input.trk -audio song.ogg -out-dir OUTPUT -name NAME -artist ARTIST -charter CHARTER [options]")
		fmt.Fprintln(stderr, "\nOptions:")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp { return 0 }
		return 2
	}
\tif *input == "" {
\t\tflags.Usage()
\t\tfmt.Fprintln(stderr, "\\nError: -in is required.")
\t\treturn 2
\t}
\tpackageMode := *audio != ""
\tif packageMode && (*outputDir == "" || *output != "") {
\t\tflags.Usage()
\t\tfmt.Fprintln(stderr, "\\nError: package mode requires -audio and -out-dir, and cannot be combined with -out.")
\t\treturn 2
\t}
\tif !packageMode && (*output == "" || *outputDir != "") {
\t\tflags.Usage()
\t\tfmt.Fprintln(stderr, "\\nError: chart-only mode requires -out and cannot use -out-dir.")
\t\treturn 2
\t}

	if *name == "" || *artist == "" || *charter == "" {
		flags.Usage()
		fmt.Fprintln(stderr, "\nError: -name, -artist, and -charter are required.")
		return 2
	}

	inputPath, err := filepath.Abs(*input)
	if err != nil { fmt.Fprintf(stderr, "resolve input path: %v\n", err); return 1 }
\tvar outputPath string
\tif !packageMode {
\t\toutputPath, err = filepath.Abs(*output)
\t\tif err != nil { fmt.Fprintf(stderr, "resolve output path: %v\\n", err); return 1 }
\t\tif inputPath == outputPath {
\t\t\tfmt.Fprintln(stderr, "Error: input and output paths must be different.")
\t\t\treturn 2
\t\t}
\t} else {
\t\taudioPath, pathErr := filepath.Abs(*audio)
\t\tif pathErr != nil { fmt.Fprintf(stderr, "resolve audio path: %v\\n", pathErr); return 1 }
\t\tif inputPath == audioPath {
\t\t\tfmt.Fprintln(stderr, "Error: TRK input and audio source must be different files.")
\t\t\treturn 2
\t\t}
\t}

	inputFile, err := os.Open(inputPath)
	if err != nil { fmt.Fprintf(stderr, "open input: %v\n", err); return 1 }
	track, parseErr := trk.Parse(inputFile)
	closeErr := inputFile.Close()
	if parseErr != nil { fmt.Fprintf(stderr, "parse TRK: %v\n", parseErr); return 1 }
	if closeErr != nil { fmt.Fprintf(stderr, "close input: %v\n", closeErr); return 1 }

	converted, err := convert.Convert(track)
	if err != nil { fmt.Fprintf(stderr, "convert track: %v\n", err); return 1 }

	var chartData bytes.Buffer
	if err := chartwriter.Write(&chartData, converted, chartwriter.Options{
		Name: *name, Artist: *artist, Charter: *charter, OffsetSeconds: *offset,
	}); err != nil {
		fmt.Fprintf(stderr, "write chart: %v\n", err)
		return 1
	}
\tif packageMode {
\t\tdir, exportErr := songpackage.Export(chartData.Bytes(), *audio, *outputDir, songpackage.Metadata{
\t\t\tName: *name, Artist: *artist, Charter: *charter,
\t\t})
\t\tif exportErr != nil {
\t\t\tfmt.Fprintf(stderr, "export song folder: %v\\n", exportErr)
\t\t\treturn 1
\t\t}
\t\tfmt.Fprintf(stdout, "Exported %s -> %s\\n", *input, dir)
\t} else {
\t\tif err := os.WriteFile(outputPath, chartData.Bytes(), 0644); err != nil {
\t\t\tfmt.Fprintf(stderr, "write output: %v\\n", err)
\t\t\treturn 1
\t\t}
\t\tfmt.Fprintf(stdout, "Converted %s -> %s\\n", *input, *output)
\t}

	return 0
}
