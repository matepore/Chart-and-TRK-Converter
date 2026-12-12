# Chart and TRK Converter

A standalone Windows tool to convert Chiptune Champion `.trk` files into Clone Hero `.chart` files.

## Project status

**Research and format analysis.** The project is currently documenting the Chiptune Champion track format and validating the timing conversion before implementation.

## Planned features

- Read Chiptune Champion `.trk` files.
- Convert available difficulties (Rookie, Medium, Expert) into Clone Hero chart data.
- Preserve note lanes, chords, sustains, strum modes where representable, and tempo changes.
- Produce a Windows x64 executable that does not require users to install Go.
- Begin with a command-line interface; consider a graphical interface later.

## Development

The converter is planned in Go. The initial implementation will prioritize a well-tested format reader and timing conversion before adding a user interface.

## Documentation

- [TRK format research](docs/TRK_FORMAT.md)

## Disclaimer

Chiptune Champion and Clone Hero are trademarks of their respective owners. This is an independent conversion utility and is not affiliated with or endorsed by them.


## Current implementation

- [x] Version 601 `.trk` grid reader (INI container, note grids, BPM grid, and editor offset).
- [x] Tempo map to Clone Hero tick conversion foundation.
- [ ] Clone Hero `.chart` writer.
- [ ] End-to-end timing and offset validation in Clone Hero.

The reader currently accepts serialization version 601 and validates grid dimensions, cell types, note fields, and BPM marker ordering. Other serialization versions are intentionally rejected until their layouts are understood.
