# Chart and TRK Converter

A Windows x64 application suite for converting between Chiptune Champion version 601 `.trk` files and Clone Hero `.chart` files, with both a command-line interface and a graphical desktop application.

## Current capabilities

- Convert a Chiptune Champion `.trk` file into a Clone Hero `.chart`.
- Convert a Clone Hero `.chart` file into a Chiptune Champion version-601 `.trk` file.
- Optionally fix overlapping sustains in either direction, leaving at least 80 ms before the next note in the same lane.
- Export a complete song folder containing `notes.chart`, `song.ini`, and the selected audio copied byte-for-byte as `song.<original extension>`.
- Name the output folder `Artist - Song Name (Charter)`, with the charter credit in parentheses at the end.
- Require song name, artist, and charter for TRK-to-CHART export; reverse conversion does not require song metadata.
- Accept optional Clone Hero song metadata: album, genre, year, song length, guitar difficulty, preview start time, and icon.
- Preserve the original audio format and extension; the tool does not transcode audio.

The user has tested four songs: three converted successfully without reported timing issues; Pixelated Rainbow was reported as having inconsistent timing. This is currently treated as a possible source-chart mapping issue, not a confirmed general converter defect. No automatic tempo correction is applied.

The CLI includes an experimental `-auto-offset` option, which uses the first stored BPM marker timestamp as a candidate `[Song] Offset`. It remains opt-in and is not recommended as a default until validated in Clone Hero.

The Windows GUI is part of the application suite. It uses Wails v2, shares the same Go conversion pipeline as the CLI, and has an entirely English interface.

## Finding .trk files from the Chiptune Champion Steam Workshop

Steam Workshop downloads for Chiptune Champion are usually stored in:

```text
C:\Program Files (x86)\Steam\steamapps\workshop\content\372690
```

Each subscribed Workshop item is stored in its own subfolder, named with that item's numeric Workshop ID. Open the relevant subfolder to find the files belonging to that item, including its `.trk` file when provided. If Steam is installed in a different library location, look for the same `steamapps\workshop\content\372690` path inside that Steam library instead.

## Export a complete Clone Hero song folder

```powershell
chart-trk-converter.exe -in "song.trk" -audio "song.ogg" -out-dir "Clone Hero Songs" -name "Song Name" -artist "Artist" -charter "Charter"
```

This creates:

```text
Clone Hero Songs/
└── Artist - Song Name (Charter)/
    ├── notes.chart
    ├── song.ini
    └── song.ogg
```

The output folder is not overwritten if it already exists. Files are first written to a temporary staging folder and published only after the chart, metadata, and audio copy are complete.

**Charter credit:** We strongly recommend entering the original charter in the charter field. If you do not know whom to credit for the original Chiptune Champion songs, please credit **Blake Garner**.

### Optional song.ini metadata

```powershell
chart-trk-converter.exe -in "song.trk" -audio "song.ogg" -out-dir "Clone Hero Songs" -name "Song Name" -artist "Artist" -charter "Charter" -album "Album" -genre "Rock" -year "2026" -song-length 350206 -diff-guitar 2 -preview-start-time 154450 -icon "iconname"
```

Optional flags:
- `-album`: album name.
- `-genre`: genre.
- `-year`: release year, preserved as text.
- `-song-length`: song duration in milliseconds.
- `-diff-guitar`: Clone Hero guitar difficulty value.
- `-preview-start-time`: preview start in milliseconds.
- `-icon`: song icon identifier.

Optional fields are omitted when not supplied. Numeric fields (`song-length`, `diff-guitar`, `preview-start-time`) must be non-negative integers. The converter does not infer these values from audio or chart data.

## Export only a .chart file

```powershell
chart-trk-converter.exe -in "song.trk" -out "notes.chart" -name "Song Name" -artist "Artist" -charter "Charter"
```

## Convert a .chart file to .trk

```powershell
chart-trk-converter.exe -direction chart-to-trk -in "notes.chart" -out "song.trk"
```

The reverse converter reads guitar Single sections and the SyncTrack tempo map. It converts chart ticks to elapsed seconds across tempo changes and writes a version-601 TRK file. Clone Hero open notes are mapped to the green fret; forced-strum and tap modifier markers are ignored because imported notes use Auto strum. The Clone Hero `[Song] Offset` is not applied to note or BPM timestamps because its mapping to Chiptune Champion's editor offset has not been validated. The reverse direction does not create an audio file or song package.

In the Windows GUI, reverse conversions are saved automatically to the current user's Chiptune Champion custom-track folder:

```text
%LOCALAPPDATA%\ChiptuneChampion\custom_tracks\Track_Name\Track_Name.trk
```

On a typical Windows installation, `%LOCALAPPDATA%\ChiptuneChampion\custom_tracks` resolves to `C:\Users\<WindowsUser>\AppData\Local\ChiptuneChampion\custom_tracks`. Enter only the track name in the GUI; the application replaces spaces with underscores, adds the `.trk` extension when omitted, creates a subfolder with that normalized name, and saves the `.trk` file inside it using the same name. After a successful GUI conversion, Windows Explorer opens the newly created song folder. Existing files are never overwritten. The CLI continues to use the explicit `-out` path.

## Optional sustain correction

Both conversion directions support `-fix-overlapping-sustains`. It shortens a sustain when necessary so that it ends at least 80 ms before the next note in the same lane and difficulty. Notes in other lanes are unaffected. The option is disabled by default; without it, sustain durations are preserved.

## Timing options

- `-offset SECONDS`: explicit Clone Hero `[Song]` Offset; defaults to zero.
- `-auto-offset`: experimental candidate based on the first stored TRK BPM marker. Cannot be combined with `-offset`.

Pixelated Rainbow's timing issue is not considered solved. If another unrelated TRK shows similar behavior, compare the files before changing the conversion policy.

## Validation and error messages

The converter validates the TRK container and version-601 grid payload before conversion. It checks BPM marker ordering and values, note timestamps, lanes, sustain durations, and source strum values. Error messages identify the affected grid, BPM marker, note column, difficulty, or file path where possible. Notes are not required to be serialized in timestamp order; the reader preserves their original order and the conversion stage sorts a separate copy.

The chart writer checks tempo range and tick collisions, note lane/tick/sustain ranges, duplicate notes in the same lane at the same tick, and metadata line breaks. The song exporter validates required metadata, numeric `song.ini` fields, audio-file type, and Windows-safe output folder names. Existing song folders are never overwritten.

CLI argument/configuration errors return exit code 2; file, parsing, conversion, and export failures return exit code 1. The tool validates and converts the complete TRK before writing a chart or publishing a song folder.

## Graphical application

The Windows desktop GUI is built with Wails v2.17.0 and plain HTML, CSS, and JavaScript. It does not require Node.js or a frontend framework. The GUI and CLI call the same Go application service.

### Build prerequisites

- Go 1.25.0 or newer (required by Wails v2.17.0).
- Wails CLI v2.17.0.
- MinGW-w64 GCC (64-bit).
- Microsoft Edge WebView2 Runtime.

The `-webview2 embed` build option bundles Wails' WebView2 loader/bootstrapper support, not the full WebView2 Runtime. The target Windows system must have the WebView2 Runtime installed.

Install the matching Wails CLI:

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
```

From the GUI project directory, run the development application:

```powershell
cd cmd/chart-trk-converter-gui
wails dev
```

Build the Windows x64 GUI executable:

```powershell
wails build -platform windows/amd64 -webview2 embed -clean
```

The executable is written to `cmd/chart-trk-converter-gui/build/bin/Chart-and-TRK-Converter-GUI.exe`.

The GUI supports both TRK-to-CHART and CHART-to-TRK conversion, with a shared optional sustain-correction toggle.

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

GitHub Actions tests and analyzes the project on Ubuntu and Windows. The Windows job uploads the CLI and GUI executables as two separate artifacts. The latest verified CI run is [run #197](https://github.com/matepore/Chart-and-TRK-Converter/actions/runs/49462863713), which passed on Ubuntu and Windows for the merged reverse-conversion commit `6d50e2addc634f0f7197d719a9512097d584ec3e`. A tagged release publishes two separate ZIP downloads, one containing only the CLI executable and one containing only the GUI executable, with SHA-256 checksums.

## Downloading a release

A Git tag beginning with `v` (for example, `v1.0.0`) triggers the release workflow. It runs the tests, builds the CLI and GUI executables, packages them separately as `Chart-and-TRK-Converter-CLI-windows-x64.zip` and `Chart-and-TRK-Converter-GUI-windows-x64.zip`, calculates `SHA256SUMS.txt`, and publishes the two ZIP downloads and checksums in a GitHub Release. The first tagged release, `v1.0.0`, was successfully published by this workflow. It contains separate CLI and GUI ZIP downloads plus `SHA256SUMS.txt`. The tagged build, packaging, checksum generation, and GitHub Release publication steps all completed successfully.

## Documentation

- [Project context and handoff notes](Project_Context.md)
- [TRK format research](docs/TRK_FORMAT.md)
- [Intermediate chart model and conversion](docs/INTERMEDIATE_MODEL.md)
- [Clone Hero chart reader](docs/CHART_READER.md)
- [Clone Hero chart writer](docs/CHART_WRITER.md)

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.
