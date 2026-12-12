# Project Context — Chart and TRK Converter

Last updated: 2026-12-12

This file is the handoff document for continuing development in another chat or development session. Update it in every project commit that changes code, tests, build configuration, or project decisions. Keep it factual: distinguish implemented behavior, verified results, assumptions, and open questions.

## 1. Project goal

Create a standalone Windows x64 application that converts Chiptune Champion `.trk` song charts into Clone Hero `.chart` files.

The user wants to distribute a compiled executable to other people without requiring them to install Python, Go, or another language runtime. Go is the chosen implementation language because it can produce a native Windows executable with its runtime linked into the binary.

Initial delivery should be a command-line application. A graphical interface can be considered after the conversion pipeline is correct and tested.

Repository: https://github.com/matepore/Chart-and-TRK-Converter

## 2. User requirements and development preferences

- Deliver a compiled Windows x64 `.exe`; source compilation can remain optional for end users.
- Do not use Python for the distributed application.
- Prioritize correctness and automated tests over an early GUI.
- Keep project-specific format handling separate from generic timing/chart-writing code where practical.
- Do not guess at timing or offset behavior. Validate it against real songs and Clone Hero playback.
- Preserve source note data where possible; do not silently snap or discard data.
- Keep this file updated in every commit so a new chat can resume without relying on conversation history.

## 3. Current repository structure

```text
.
├── .github/workflows/ci.yml
├── docs/
│   └── TRK_FORMAT.md
├── internal/
│   ├── timing/
│   │   ├── tempo.go
│   │   └── tempo_test.go
│   └── trk/
│       ├── reader.go
│       └── reader_test.go
├── go.mod
├── README.md
└── Project_Context.md
```

Module: `github.com/matepore/Chart-and-TRK-Converter`

Go version declared in `go.mod`: 1.23.

## 4. Implemented components

### 4.1 TRK reader — `internal/trk`

The current reader parses the INI-style `[Track]` section and supports the observed serialization version 601.

It reads:
- `bpm`: tempo grid.
- `rookie`, `medium`, `expert`: difficulty note grids.
- `offset`: editor grid offset, retained as a numeric value and marked present/absent.

The reader validates:
- Hex payload and exact serialized payload length.
- Version 601.
- Grid dimensions and cell type tags.
- BPM values and strictly increasing BPM marker times.
- Note timestamps, lane values (0–4), nonnegative sustain durations, and strum values (-1, 0, 1).

The first note-grid column is a sentinel and is not returned as a playable note. Missing difficulty keys produce empty difficulty lists.

**Important correction from sample analysis:** note columns in the supplied real files are not guaranteed to be sorted by timestamp. The reader must preserve their serialized order and must not reject such files. A future chart-writing stage must sort a separate event collection by tick before writing the output.

Strum mapping confirmed from the game's GML:
| Stored value | Chiptune Champion option |
|---:|---|
| -1 | On |
| 0 | Auto |
| 1 | Off |

Do not assume these modes have direct equivalents in Clone Hero. Decide and document an explicit conversion policy later.

### 4.2 Timing foundation — `internal/timing`

A `TempoMap` integrates piecewise BPM segments and maps absolute source timestamps to ticks. Default resolution is 192 ticks per quarter note.

For a timestamp, ticks are calculated by integrating each tempo segment from the first BPM marker to the requested time. Sustains crossing a tempo change must map their start and end timestamps independently, then subtract the ticks.

The first BPM marker is currently treated as the provisional musical origin by `TempoMap`. This is not yet a validated audio-to-Clone-Hero playback alignment policy.

## 5. Confirmed TRK format observations

These findings come from inspection of Chiptune Champion GML source and three supplied sample `.trk` files. Full notes are in `docs/TRK_FORMAT.md`.

### 5.1 Container and serialized grids

The track is INI-style text with a `[Track]` section. Grid values are hex-encoded.

Observed version 601 grid payload:
- 12-byte header: three little-endian uint32 values: version, width, height.
- Then one 12-byte record per cell: uint32 cell-type tag followed by float64 value.
- All observed cell tags are 0.
- Cells are column-major; cell index is `x * height + y`.

Note grid:
- Height = 4; variable width.
- For each note column: time seconds, lane 0–4, sustain seconds, strum mode.
- Column 0 is the sentinel; playable notes start at column 1.

BPM grid:
- Width = 2; variable height.
- Column 0 = marker times in seconds.
- Column 1 = BPM values.
- Active tempo is the last marker at or before the queried timestamp.

### 5.2 Offset

The `offset` key is an editor grid offset in pixels, not seconds. GML code shows a change in pixel offset is converted using 180 pixels per second and applied to note and BPM timestamps. The loader restores the serialized grids and the offset separately.

Therefore, use the note and BPM timestamps from the file as stored. Do not apply the pixel offset a second time. Its relationship to Clone Hero's `[Song]` `Offset` field remains unverified.

### 5.3 Sample files and measured data

The supplied sample files are stored in the user's Dropbox, not committed to this repository. Do not add the copyrighted sample tracks to the public repository without explicit permission.

All three samples use serialization version 601.

| Sample | BPM markers | Rookie notes | Medium notes | Expert notes | Offset |
|---|---:|---:|---:|---:|---:|
| Brave Dragon | 13 | 213 | 265 | 343 | 15 px |
| Pixelated Rainbow | 1 | 493 | 652 | 918 | 47 px |
| Tension | 1 | 321 | 454 | 632 | 15 px |

BPM observations:
- Brave Dragon starts at approximately 0.1 s and has multiple tempo changes; its Expert notes closely align with a sixteenth-note grid under the stored tempo map.
- Pixelated Rainbow has a BPM marker at approximately 0.3133333333 s with BPM 100; first notes occur at approximately 9.9158333333 s.
- Tension has a BPM marker at 0.1 s with BPM 177; its sustain durations include increments of approximately 0.0847457627 s.

Sample note columns contain out-of-order timestamps:
- Brave Dragon: 10 out-of-order transitions in Expert.
- Pixelated Rainbow: 27.
- Tension: 13.

These counts are sample observations, not universal format rules. They are the reason the parser preserves source order and leaves sorting to the export stage.

## 6. Clone Hero target and timing decisions

The initial target uses 192 ticks per quarter note. Clone Hero `.chart` tempo events are represented as BPM multiplied by 1000 (for example, 120 BPM is `B 120000`).

A sustain crossing a tempo change must be converted using its absolute start and end timestamps separately.

Open timing questions:
1. What is the correct chart tick origin relative to audio time zero when the first TRK BPM marker is after zero?
2. How should the first marker's timestamp be represented in Clone Hero `[SyncTrack]` and `[Song]`?
3. Should the output `Offset` be zero, or is a nonzero value needed for validated playback alignment?
4. How should BPM markers and notes be rounded to integer ticks without introducing cumulative drift?
5. How should a note sustain be handled if its start or endpoint falls across a tempo change?

Do not treat the editor pixel offset as Clone Hero's offset without proof.

## 7. CI and build status

GitHub Actions runs `go test ./...` on Ubuntu and Windows.

The most recent CI run before the next commit had:
- Ubuntu tests: passed.
- Windows tests: passed.
- Windows package-build step: failed because the workflow attempted `go build -o one.exe ./...`, which asks Go to place multiple packages into one output file. There is no application `main` package yet.

The workflow should compile packages with `go build ./...` for now. Do not claim a distributable executable exists until a `cmd` entry point is implemented and a single Windows executable is built successfully.

## 8. Recent commit history

Recent commits on `main`:
- `769a39a` — initialize Go module and add tempo map conversion.
- `e09bded` — add timing tests and initial CI workflow.
- `0007486` — correct tempo test expectations and adjust CI.
- `1787478` — implement the version 601 TRK reader and document the grid layout.
- `d8bf31d` — update README implementation status.

The latest commit above had the Windows CI build-step issue described in section 7. The next commit should correct that workflow, fix note-order assumptions found by real sample inspection, and add this context file.

## 9. Next development steps

1. Correct CI to compile all current packages without pretending there is an executable entry point.
2. Ensure the TRK reader accepts unsorted note columns and preserves source order.
3. Run all tests on Windows and Linux through GitHub Actions.
4. Add robust tests for the sample-specific structures without committing copyrighted sample songs.
5. Design the conversion model and Clone Hero `.chart` writer.
6. Validate tick origin, tempo changes, sustains, and playback synchronization in Clone Hero.
7. Add a CLI entry point under `cmd/`.
8. Produce and test a standalone Windows x64 executable.
9. Consider a GUI only after the CLI conversion is reliable.

## 10. How to resume in a new chat

Start by asking the assistant to read `Project_Context.md`, `README.md`, and `docs/TRK_FORMAT.md` from this repository. Then ask it to inspect the current GitHub branch and CI status before making changes.

The next expected task after the current work is to complete sample-backed validation of the TRK reader and then begin the `.chart` writer. Do not restart format research from scratch unless new evidence contradicts these notes.
