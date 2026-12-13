# Chart and TRK Converter

A standalone Windows x64 tool to convert Chiptune Champion `.trk` files into Clone Hero songs.

## Project status

The Go CLI can:
- Convert a Chiptune Champion serialization version 601 `.trk` file into a Clone Hero `.chart`.
- Require song name, artist, and charter metadata.
- Export a complete song folder containing `notes.chart`, `song.ini`, and a byte-for-byte copy of the selected audio file named `song` with its original extension.

The output folder is named `Artist - Song Name`. The current exporter writes the minimum `[song]`, `name`, `artist`, and `charter` fields to `song.ini`. It preserves the audio extension and copies the audio without decoding or re-encoding it. The user is responsible for selecting a format supported by their Clone Hero installation.

The user has tested three generated charts in Clone Hero: Brave Dragon and Tension play correctly; Pixelated Rainbow is recognized but has a reported timing problem. Timing alignment is still under investigation. The CLI now offers an opt-in `-auto-offset` experiment that writes the first stored BPM marker time to `[Song] Offset`; the default remains zero until the user validates the result in Clone Hero.

## CLI usage

### Export a complete Clone Hero song folder

```powershell
chart-trk-converter.exe -in "Pixelated Rainbow.trk" -audio "Pixelated Rainbow.ogg" -out-dir "Clone Hero Songs" -name "Pixelated Rainbow" -artist "Artist" -charter "Your Name"
```

This creates:

```text
Clone Hero Songs/
└── Artist - Pixelated Rainbow/
    ├── notes.chart
    ├── song.ini
    └── song.ogg
```

The original audio file is not modified. If the target song folder already exists, export is refused rather than overwriting it.

### Export only a .chart file

```powershell
chart-trk-converter.exe -in "song.trk" -out "notes.chart" -name "Song" -artist "Artist" -charter "Your Name"
```

The chart-only mode remains available for compatibility.

### Options

- `-in`: source Chiptune Champion `.trk` file (required).
- `-audio`: source audio file; enables complete song-folder export.
- `-out-dir`: parent directory in which the `Artist - Song Name` folder is created.
- `-out`: destination `.chart` file for chart-only mode.
- `-name`: song name (required).
- `-artist`: song artist (required).
- `-charter`: chart author (required).
- `-offset`: explicit Clone Hero `[Song]` `Offset` in seconds (default `0`).\n- `-auto-offset`: experimental; uses the first stored BPM marker timestamp as `[Song] Offset`. It cannot be combined with `-offset`. The default remains zero because this mapping has not yet been validated in Clone Hero.

Use either `-audio` plus `-out-dir`, or `-out`; do not combine the two output modes. For timing experiments, append `-auto-offset` to either command, or use `-offset SECONDS` to provide a manually selected value.

## Development

The converter is written in Go. The GUI is a future goal; it should reuse the same conversion and export packages rather than contain its own conversion logic.

Run tests:

```sh
go test ./...
```

Compile all packages:

```sh
go build ./...
```

Build a standalone Windows x64 executable:

```sh
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o chart-trk-converter.exe ./cmd/chart-trk-converter
```

The distributed executable does not require Go to be installed. GitHub Actions also builds and uploads a Windows x64 workflow artifact.

## Documentation

- [Project context and handoff notes](Project_Context.md)
- [TRK format research](docs/TRK_FORMAT.md)
- [Intermediate chart model and conversion](docs/INTERMEDIATE_MODEL.md)
- [Clone Hero chart writer](docs/CHART_WRITER.md)

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.
