# Chart and TRK Converter

A standalone Windows x64 command-line tool to convert Chiptune Champion version 601 `.trk` files into Clone Hero songs.

## Current capabilities

- Convert a TRK file into a Clone Hero `.chart`.
- Export a complete song folder containing `notes.chart`, `song.ini`, and the selected audio copied byte-for-byte as `song.<original extension>`.
- Name the output folder `Artist - Song Name`.
- Require song name, artist, and charter.
- Accept optional Clone Hero song metadata: album, genre, year, song length, guitar difficulty, preview start time, icon, and count.
- Preserve the original audio format and extension; the tool does not transcode audio.

The user has tested four songs: three converted successfully without reported timing issues; Pixelated Rainbow was reported as having inconsistent timing. This is currently treated as a possible source-chart mapping issue, not a confirmed general converter defect. No automatic tempo correction is applied.

The CLI includes an experimental `-auto-offset` option, which uses the first stored BPM marker timestamp as a candidate `[Song] Offset`. It remains opt-in and is not recommended as a default until validated in Clone Hero.

A Wails v2 graphical application is being developed alongside the CLI. The GUI uses the same Go conversion pipeline and its entire interface is in English.

## Export a complete Clone Hero song folder

```powershell
chart-trk-converter.exe -in "song.trk" -audio "song.ogg" -out-dir "Clone Hero Songs" -name "Song Name" -artist "Artist" -charter "Charter"
```

This creates:

```text
Clone Hero Songs/
└── Artist - Song Name/
    ├── notes.chart
    ├── song.ini
    └── song.ogg
```

The output folder is not overwritten if it already exists. Files are first written to a temporary staging folder and published only after the chart, metadata, and audio copy are complete.

**Charter credit:** We strongly recommend entering the original charter in the charter field. If you do not know whom to credit for the original Chiptune Champion songs, please credit **Blake Garner**.

### Optional song.ini metadata

```powershell
chart-trk-converter.exe -in "song.trk" -audio "song.ogg" -out-dir "Clone Hero Songs" -name "Song Name" -artist "Artist" -charter "Charter" -album "Album" -genre "Rock" -year "2026" -song-length 350206 -diff-guitar 2 -preview-start-time 154450 -icon "iconname" -count 0
```

Optional flags:
- `-album`: album name.
- `-genre`: genre.
- `-year`: release year, preserved as text.
- `-song-length`: song duration in milliseconds.
- `-diff-guitar`: Clone Hero guitar difficulty value.
- `-preview-start-time`: preview start in milliseconds.
- `-icon`: song icon identifier.
- `-count`: song.ini count value.

Optional fields are omitted when not supplied. Numeric fields (`song-length`, `diff-guitar`, `preview-start-time`, `count`) must be non-negative integers. The converter does not infer these values from audio or chart data.

## Export only a .chart file

```powershell
chart-trk-converter.exe -in "song.trk" -out "notes.chart" -name "Song Name" -artist "Artist" -charter "Charter"
```

## Timing options

- `-offset SECONDS`: explicit Clone Hero `[Song]` Offset; defaults to zero.
- `-auto-offset`: experimental candidate based on the first stored TRK BPM marker. Cannot be combined with `-offset`.

Pixelated Rainbow's timing issue is not considered solved. If another unrelated TRK shows similar behavior, compare the files before changing the conversion policy.

## Validation and error messages

The converter validates the TRK container and version-601 grid payload before conversion. It checks BPM marker ordering and values, note timestamps, lanes, sustain durations, and source strum values. Error messages identify the affected grid, BPM marker, note column, difficulty, or file path where possible. Notes are not required to be serialized in timestamp order; the reader preserves their original order and the conversion stage sorts a separate copy.

The chart writer checks tempo range and tick collisions, note lane/tick/sustain ranges, duplicate notes in the same lane at the same tick, and metadata line breaks. The song exporter validates required metadata, numeric `song.ini` fields, audio-file type, and Windows-safe output folder names. Existing song folders are never overwritten.

CLI argument/configuration errors return exit code 2; file, parsing, conversion, and export failures return exit code 1. The tool validates and converts the complete TRK before writing a chart or publishing a song folder.

## Graphical application

The Windows GUI is built with Wails v2.17.0 and uses plain HTML, CSS, and JavaScript (no frontend framework). It shares the same Go conversion service as the CLI.

Development prerequisites: Go 1.23+, the Wails v2 CLI, and the Microsoft Edge WebView2 Runtime. From the GUI project directory, run:

```powershell
cd cmd/chart-trk-converter-gui
wails dev
```

To build the GUI executable:

```powershell
wails build -platform windows/amd64
```

The GUI currently supports TRK-to-CHART conversion. Reverse .chart-to-.trk conversion is a planned future direction and is not implemented yet.

## Development

The converter is written in Go. Format readers and writers should remain separate from the shared intermediate chart model so additional conversion directions can be added without duplicating conversion logic.

Run tests:

```sh
go test ./...
```

Build all packages:

```sh
go build ./...
```

Build a standalone Windows x64 executable:

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o chart-trk-converter.exe ./cmd/chart-trk-converter
```

GitHub Actions tests on Ubuntu and Windows and uploads a Windows x64 executable artifact. A tagged-release workflow also builds the standalone executable and publishes it with a SHA-256 checksum.

## Downloading a release

When a version is ready for distribution, a Git tag beginning with `v` (for example, `v0.1.0`) triggers the release workflow. It runs the tests, builds `chart-trk-converter-windows-x64.exe`, calculates `SHA256SUMS.txt`, and publishes both files in a GitHub Release. No release has been published by this workflow yet.

## Documentation

- [Project context and handoff notes](Project_Context.md)
- [TRK format research](docs/TRK_FORMAT.md)
- [Intermediate chart model and conversion](docs/INTERMEDIATE_MODEL.md)
- [Clone Hero chart writer](docs/CHART_WRITER.md)

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.
