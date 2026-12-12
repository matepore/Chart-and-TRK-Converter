# Chart and TRK Converter

A standalone Windows tool to convert Chiptune Champion `.trk` files into Clone Hero `.chart` files.

## Project status

**CLI conversion is implemented.** The tool reads Chiptune Champion serialization version 601 `.trk` files and writes Clone Hero `.chart` files. The first BPM marker anchors chart tick zero and is retained as `SourceOriginSeconds`; `[Song] Offset` defaults to zero and can be explicitly overridden. Real-game audio synchronization remains unvalidated.

## Planned features

- Read Chiptune Champion `.trk` files.
- [x] Convert available difficulties (Rookie, Medium, Expert) into an intermediate tick-based chart model.
- [x] Serialize the intermediate model as Clone Hero `.chart` data (offset policy remains explicit/unvalidated).
- Preserve note lanes, chords, sustains, and tempo changes; determine a documented policy for source strum metadata.
- [x] Provide a command-line interface.
- Produce a standalone Windows x64 executable that does not require users to install Go.
- Consider a graphical interface only after timing validation.

## Development

The converter is written in Go. The initial implementation prioritizes a well-tested format reader and timing conversion before adding a user interface.

Run the tests:

```sh
go test ./...
```

Compile all packages on Windows:

```sh
go build ./...
```

Build and run locally:

```sh
go run ./cmd/chart-trk-converter -in input.trk -out output.chart
```

Build a Windows x64 executable from any platform with Go installed:

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o chart-trk-converter.exe ./cmd/chart-trk-converter
```

The distributed Windows executable does not require Go to be installed. See the CLI usage section below for optional metadata and offset flags.

## CLI usage

```text
chart-trk-converter -in input.trk -out output.chart [options]
```

Required:
- `-in`: source `.trk` file.
- `-out`: destination `.chart` file.

Optional:
- `-name`: song name.
- `-artist`: song artist.
- `-charter`: chart author.
- `-offset`: explicit Clone Hero `[Song] Offset` in seconds (default `0`). This is not inferred from the TRK editor pixel offset or the first BPM marker.

Example:

```sh
chart-trk-converter -in "Brave Dragon.trk" -out "Brave Dragon.chart" -name "Brave Dragon" -artist "Artist"
```

The CLI does not alter or rename the input. It reports parse, conversion, and write errors to stderr and returns a non-zero exit code on failure.

## Documentation

- [Project context and handoff notes](Project_Context.md)
- [TRK format research](docs/TRK_FORMAT.md)
- [Intermediate chart model and conversion](docs/INTERMEDIATE_MODEL.md)
- [Clone Hero chart writer](docs/CHART_WRITER.md)

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.
