# Chart and TRK Converter

A standalone Windows tool to convert Chiptune Champion `.trk` files into Clone Hero `.chart` files.

## Project status

**Core conversion foundation implemented.** The project has a Go-based reader for Chiptune Champion serialization version 601, a piecewise tempo map, and a format-neutral intermediate chart model with a TRK-to-tick converter. The Clone Hero `.chart` text writer is implemented. Final audio synchronization policy and in-game playback validation are still pending.

## Planned features

- Read Chiptune Champion `.trk` files.
- [x] Convert available difficulties (Rookie, Medium, Expert) into an intermediate tick-based chart model.
- [x] Serialize the intermediate model as Clone Hero `.chart` data (offset policy remains explicit/unvalidated).
- Preserve note lanes, chords, sustains, and tempo changes; determine a documented policy for source strum metadata.
- Produce a Windows x64 executable that does not require users to install Go.
- Begin with a command-line interface; consider a graphical interface later.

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

There is not yet an executable entry point under `cmd/`; the standalone application build will be added after the conversion pipeline is implemented.

## Documentation

- [Project context and handoff notes](Project_Context.md)
- [TRK format research](docs/TRK_FORMAT.md)
- [Intermediate chart model and conversion](docs/INTERMEDIATE_MODEL.md)
- [Clone Hero chart writer](docs/CHART_WRITER.md)

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.
