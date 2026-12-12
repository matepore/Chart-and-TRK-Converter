# Chart and TRK Converter

A standalone Windows tool to convert Chiptune Champion `.trk` files into Clone Hero `.chart` files.

## Project status

**Initial implementation.** The project has a Go-based reader for Chiptune Champion serialization version 601 and a tempo-map foundation. The next milestone is validation against the supplied sample tracks, followed by the Clone Hero `.chart` writer.

## Planned features

- Read Chiptune Champion `.trk` files.
- Convert available difficulties (Rookie, Medium, Expert) into Clone Hero chart data.
- Preserve note lanes, chords, sustains, strum modes where representable, and tempo changes.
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

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.
