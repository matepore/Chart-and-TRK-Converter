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

The output folder is not overwritten if it already exists.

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

## Development

The converter is written in Go. The future GUI should reuse the same conversion and song-package export packages rather than implement separate conversion logic.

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
