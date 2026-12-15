# Project Context — Chart and TRK Converter

Last updated: 2026-12-15

> Current status (2026-12-15): the CLI and Wails v2 Windows GUI support both TRK-to-CHART and CHART-to-TRK conversion on `main`. PR #3 (`feature/chart-to-trk-conversion`) was squash-merged as `6d50e2addc634f0f7197d719a9512097d584ec3e`. Post-merge CI run #197 passed on Ubuntu and Windows, including tests, static analysis, package builds, and Windows x64 CLI/GUI builds. The user manually tested the reverse conversion using a real Clone Hero chart. The first tagged release, `v1.0.0`, was published successfully; the release workflow built and packaged both Windows executables, generated SHA-256 checksums, and published all three assets. The experimental first-marker offset remains opt-in.

This file is the handoff document for continuing development in another chat or development session. Update it in every project commit that changes code, tests, build configuration, or project decisions. Keep it factual: distinguish implemented behavior, verified results, assumptions, and open questions.

## 1. Project goal

Create a standalone Windows x64 application that converts Chiptune Champion `.trk` song charts into Clone Hero `.chart` files.

The user wants to distribute a compiled executable to other people without requiring them to install Python, Go, or another language runtime. Go is the chosen implementation language because it can produce a native Windows executable with its runtime linked into the binary.

The application provides both a command-line interface and a graphical Windows desktop interface. Both share the same conversion service and core pipeline.

Repository: https://github.com/matepore/Chart-and-TRK-Converter

## 2. User requirements and development preferences

- Deliver a compiled Windows x64 `.exe`; source compilation can remain optional for end users.
- Do not use Python for the distributed application.
- Prioritize correctness and automated tests over an early GUI.
- The optional `-auto-offset` mode is experimental and uses the first stored BPM marker timestamp. The default output offset remains zero; never silently change it until in-game playback validates the mapping.
- Complete song-folder export creates `<Artist> - <Song Name> (<Charter>)/notes.chart`, `song.ini`, and `song.<original audio extension>`.
- `song.ini` contains `[song]`, `name`, `artist`, `charter`, and optional `album`, `genre`, `year`, `song_length`, `diff_guitar`, `preview_start_time`, and `icon` when provided. Empty optional fields are omitted. `song_length`, `diff_guitar`, `preview_start_time` are validated as non-negative integers.
- Audio is copied byte-for-byte without decoding or re-encoding. The user selects a format supported by Clone Hero.
- The CLI and Windows GUI use the same conversion service; the GUI uses Wails v2 and plain HTML/CSS/JavaScript.
- Keep project-specific format handling separate from generic timing/chart-writing code where practical.
- Do not guess at timing or offset behavior. Validate it against real songs and Clone Hero playback.
- Preserve source note data where possible; do not silently snap or discard data.
- Keep this file updated in every commit so a new chat can resume without relying on conversation history.

## 3. Current repository structure

```text
.
├── .github/workflows/ci.yml
├── cmd/
│   └── chart-trk-converter/
│       ├── main.go
│       └── main_test.go
├── docs/
│   └── TRK_FORMAT.md
├── internal/
│   ├── chart/
│   │   └── model.go
│   ├── chartwriter/
│   │   ├── writer.go
│   │   └── writer_test.go
│   ├── convert/
│   │   ├── convert.go
│   │   └── convert_test.go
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

Go version declared in `go.mod`: 1.25.0 (required by Wails v2.17.0).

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

### 4.2 Intermediate chart model — `internal/chart`

The format-neutral model contains tempo changes and notes in ticks, per-difficulty note lists, the tick resolution, original TRK strum metadata, `SourceOriginSeconds`, and `SourceAudioOffsetSeconds`. The latter currently retains the first stored BPM marker timestamp as a candidate Clone Hero `[Song] Offset`; it is experimental and not the default.

### 4.3 TRK-to-model conversion — `internal/convert`

`Convert` maps the parsed TRK track to the intermediate model using the tempo map. It converts note starts and sustain endpoints independently, preserving correct elapsed musical ticks across BPM changes. Converted note lists are stable-sorted by tick; parsed source note slices are not modified. The original strum value is retained as metadata, not treated as a Clone Hero feature. It stores the first BPM marker time in `SourceAudioOffsetSeconds` as a candidate offset; no editor pixel offset is applied again because GML `grid_set_offset_2` already adds the pixel-derived time shift to all note and BPM timestamps.

The converter currently uses the first BPM marker as provisional tick zero. It rejects notes before that origin and positive sustains that round to zero ticks at the current 192-TPQ resolution. The editor pixel offset is not applied again.

### 4.4 Clone Hero writer — `internal/chartwriter`

`Write` serializes the intermediate model as UTF-8 `.chart` text with CRLF endings. It writes `[Song]`, `[SyncTrack]`, an empty `[Events]` section, and Easy/Medium/Expert Single guitar sections. Rookie maps to Easy; lanes 0–4 map directly to the five guitar frets. BPM values are rounded to integer thousandths. Notes and tempo events are sorted on copies, not in the source model.

The writer takes `Options.OffsetSeconds` explicitly and writes it as `[Song] Offset`; its zero value is zero seconds. The CLI has an experimental opt-in `-auto-offset` mode using the first stored BPM marker timestamp, but it is not the default. It emits 4/4 at tick zero because no time-signature data has been found in the source format; this is a display/default assumption. Source strum modes are not serialized because no safe semantic mapping to Clone Hero modifiers has been validated.

The writer rejects invalid charts, negative ticks, invalid lanes/sustains, invalid metadata line breaks, and tempo changes that collapse to the same integer tick.

### 4.5 Timing foundation — `internal/timing`

A `TempoMap` integrates piecewise BPM segments and maps absolute source timestamps to ticks. Default resolution is 192 ticks per quarter note. The first BPM marker time is retained separately as the candidate chart audio offset; this is not yet validated as the exact Clone Hero `[Song] Offset` behavior.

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

### 6.1 Experimental automatic offset

The source GML `grid_set_offset_2` computes `diff = (new_grid_xoffset - prev_xoffset) / global.pps_default` (180 px/s) and adds `diff` to every BPM marker time and every playable note time. The saved TRK therefore already contains this shift in both grids. Do not apply `offset/180` a second time.

The current optional CLI `-auto-offset` writes the first stored BPM marker timestamp to `[Song] Offset`, while default remains `0`. This candidate has not yet been verified by the user in Clone Hero. Explicit `-offset SECONDS` remains available, and `-auto-offset` cannot be combined with `-offset`.

For Pixelated Rainbow, the stored first BPM marker is `0.31333333333333335` s, BPM 100, with editor offset 47 px. The reconstructed pre-editor marker time (`0.31333333333333335 - 47/180 = 0.0522222222` s) is an analytical estimate of the pre-shift timeline, but must not be used as the output chart offset while note and BPM timestamps are still taken from the shifted file. Using it would subtract the editor shift from only the playback origin and would misalign chart-relative notes. The option intentionally uses the stored marker time as the candidate.

Audio onset/beat analysis of the supplied OGG suggests a tempo near 100 BPM, but automatic onset detection is not authoritative for the exact chart phase. No global tempo correction or note snapping has been applied.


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

GitHub Actions runs `go test ./...` on Ubuntu and Windows. The latest completed run for commit `b7b2696` passed on both operating systems. The Windows job also completed `go build ./...` successfully. The initial chart-writer commit `d65f835` failed on a metadata-escaping test expectation; the follow-up commit corrects the test and must be verified by CI.

The CLI entry point is `cmd/chart-trk-converter`. CI runs tests and builds all packages on Ubuntu and Windows; the Windows job also builds `chart-trk-converter.exe` and uploads it as the `chart-trk-converter-windows-x64` workflow artifact. This is a CI artifact, not yet a tagged GitHub Release.

## 8. Recent commit history

Recent commits on `main`:
- `769a39a` — initialize Go module and add tempo map conversion.
- `e09bded` — add timing tests and initial CI workflow.
- `0007486` — correct tempo test expectations and adjust CI.
- `1787478` — implement the version 601 TRK reader and document the grid layout.
- `d8bf31d` — update README implementation status.
- `c6780cc` — preserve unsorted TRK note columns, correct grid documentation, fix the CI package build, and add this context file.
- `b7b2696` — add the intermediate chart model and TRK-to-tick conversion; introduce a regression test for a sustain spanning a tempo change.
- `d65f835` — add the Clone Hero `.chart` writer, its tests, and writer documentation.
- Pending follow-up — correct the metadata-escaping test expectation and add the empty `[Events]` section.

## 9. Next development steps

1. Validate the reader and intermediate conversion against the supplied real sample tracks without committing copyrighted samples.
2. Resolve the musical origin and audio-offset policy, including the first BPM marker when it occurs after audio time zero.
3. Decide how source strum modes are handled and documented; currently they are retained in the intermediate model but not emitted.
4. Add end-to-end tests that parse sample `.trk` tracks and serialize `.chart` files without committing copyrighted samples.
5. Validate generated files and audio synchronization in Clone Hero.
6. Verify the Windows x64 executable workflow artifact and optionally publish tagged releases.
7. Validate generated charts in Clone Hero using the original audio.
8. Consider a GUI only after the CLI conversion is reliable.

## 10. How to resume in a new chat

Start by asking the assistant to read `Project_Context.md`, `README.md`, and `docs/TRK_FORMAT.md` from this repository. Then ask it to inspect the current GitHub branch and CI status before making changes.

The next expected task is to validate conversion with the user's real sample tracks and in Clone Hero, especially the first BPM marker origin versus audio time zero. Do not claim audio sync is correct until tested in-game. Do not restart format research from scratch unless new evidence contradicts these notes.


## 11. Intermediate model and converter details

See [docs/INTERMEDIATE_MODEL.md](docs/INTERMEDIATE_MODEL.md).

The model currently uses 192 ticks per quarter note. The converter maps BPM markers and notes through the piecewise tempo map, calculates sustains by converting their absolute endpoints, stable-sorts converted notes by tick, and preserves source strum values as metadata. It does not apply the editor pixel offset or write a Clone Hero audio offset.

A regression test covers a sustain crossing a tempo change: at 120 BPM followed by 60 BPM, a sustain starting halfway through the first second and ending halfway through the second segment spans 288 ticks.


## 12. Clone Hero writer details

See [docs/CHART_WRITER.md](docs/CHART_WRITER.md). The writer emits 4/4 time signature at tick zero, BPM events in `[SyncTrack]`, an empty `[Events]` section, and `[EasySingle]`, `[MediumSingle]`, `[ExpertSingle]` note tracks. It maps TRK Rookie to Clone Hero Easy, writes BPM × 1000, sorts copies of event slices, and preserves the input model. `OffsetSeconds` is caller-supplied and defaults to zero; no claim is made that zero is the final sync value. The source Auto/On/Off strum setting is not emitted until its semantics can be mapped safely.


## 13. CLI

`cmd/chart-trk-converter` implements the command-line interface. It supports mutually exclusive chart-only (`-out`) and complete song-folder (`-audio`, `-out-dir`) modes. Required song metadata is `-name`, `-artist`, and `-charter`; optional metadata flags are `-album`, `-genre`, `-year`, `-song-length`, `-diff-guitar`, `-preview-start-time`, and `-icon`. `-offset` specifies seconds, while `-auto-offset` is an experimental alternative based on the first stored BPM marker. The default `[Song] Offset` is zero. The CLI parses and converts the complete input before writing output, validates input/output collisions, and returns nonzero on errors.


## 14. CLI end-to-end test

`cmd/chart-trk-converter/main_test.go` builds a synthetic version-601 TRK payload in memory, runs the CLI, and checks the generated chart. At 120 BPM, a note at 1.0 s from a tick-zero origin maps to tick 384 at 192 TPQ; a 0.5 s sustain maps to 192 ticks. The fixture includes a 47-pixel editor offset and verifies that the default Clone Hero `[Song] Offset` remains zero. Expected note tick is 384 and sustain length is 192 at 120 BPM and 192 TPQ. No copyrighted sample files are included.


## 15. Complete song-folder export — 2026-12-13

New package `internal/songpackage`:
- `Export(chartData, audioPath, outputRoot, metadata)` creates `<Artist> - <Song Name> (<Charter>)`.
- Output files are `notes.chart`, `song.ini`, and `song<original extension>`.
- `song.ini` currently writes a lower-case `[song]` section and `name`, `artist`, and `charter` keys, following the style of the user's supplied example.
- Audio is copied byte-for-byte, with no decoding or re-encoding.
- Folder names replace Windows-invalid path characters and prefix reserved Windows device names.
- Existing destination folders are not overwritten. Files are staged in a temporary sibling folder and published by rename only after all three files have been written.
- Optional `song.ini` fields are supported: `album`, `genre`, `year`, `song_length`, `diff_guitar`, `preview_start_time`, and `icon`. Empty values are omitted; numeric values are validated as non-negative integers. The `count` field is intentionally not part of the metadata model or output.

CLI now supports two mutually exclusive modes:
```powershell
# Complete song folder
chart-trk-converter.exe -in "song.trk" -audio "song.ogg" -out-dir "Clone Hero Songs" -name "Song" -artist "Artist" -charter "Charter"

# Chart only (legacy mode)
chart-trk-converter.exe -in "song.trk" -out "notes.chart" -name "Song" -artist "Artist" -charter "Charter"
```
`-offset` remains available in both modes and is written to the chart's `[Song]` section. The complete-folder mode currently ignores the audio extension's compatibility; it preserves the extension and does not validate codecs. User must select a Clone Hero-compatible file.

Tests cover package structure, required and optional metadata, byte-identical audio, no-overwrite behavior, sanitization, invalid metadata/audio, and CLI package-mode end-to-end behavior.

CI run `49061136857` for commit `e637f898a3ee8d7b807da881773812c94be64ceb` completed successfully on Ubuntu and Windows; Windows x64 artifact `chart-trk-converter-windows-x64` uploaded (artifact ID `16653972542`). This validates the exporter and CLI test/build at that commit.

## 16. User-supplied Clone Hero files and Pixelated Rainbow timing — 2026-12-13

Dropbox user files:
- `/notes.chart`: Pixelated Rainbow chart generated by the converter.
- `/song.ini`: a typical Clone Hero example.

The supplied `song.ini` uses:
```ini
[song]
name = ...
artist = ...
album = ...
genre = ...
year = ...
charter = ...
song_length = ...
diff_guitar = ...
preview_start_time = ...
icon = ...
```
Required fields are generated, and optional fields are emitted only when supplied through CLI flags. Empty optional values are omitted.

The supplied Pixelated Rainbow `notes.chart` has `Offset = 0`, `Resolution = 192`, and a single `B 100000` tempo event at tick zero. First Expert note is tick 3073. The source TRK has one BPM marker at 100 BPM at 0.3133333333 s and first Expert note at 9.9158333333 s. At 100 BPM and 192 TPQ, tick 3073 represents 9.603125 s, about 0.312708 s earlier than the source note timestamp. This is consistent with the current converter subtracting the first BPM marker time when anchoring chart tick zero. It does not by itself prove the exact in-game correction or explain every reported ahead/behind note. Do not change the default offset without a controlled Clone Hero test comparing explicit offset variants.

The source timestamps are not perfectly quantized to a single grid; some notes deviate locally. Do not snap notes to a grid or change tempo globally without evidence.

The user reports that Brave Dragon and Tension play correctly with Name, Artist, and Charter supplied, while Pixelated Rainbow's timing is sometimes ahead and sometimes behind. Keep the timing problem open.


## 17. Experimental first-marker offset option — 2026-12-13

The source GML file `gml_Script_grid_set_offset_2.gml` confirms:
- `global.pps_default` is initialized to 180 pixels/second.
- On editor offset change, the time delta is `(new_offset - previous_offset) / global.pps_default`.
- The game adds that delta to every BPM marker time and every note time in Rookie, Medium, and Expert grids.
- `track_save.gml` serializes the shifted grids and the editor offset separately.
- Therefore, stored note/BPM times already include the editor offset. Never add or subtract `offset/180` from note/BPM timestamps a second time when converting a saved TRK.

The intermediate chart model exposes `SourceAudioOffsetSeconds`, currently set to the first stored BPM marker time. The CLI offers `-auto-offset` to write that candidate to Clone Hero `[Song] Offset`. Default remains zero; explicit `-offset` and `-auto-offset` are mutually exclusive. This is an experiment only: the sign and exact Clone Hero interpretation must be confirmed in-game.

For Pixelated Rainbow, the stored marker is 0.31333333333333335 s at 100 BPM, and TRK editor offset is 47 px. Subtracting 47/180 gives a theoretical pre-editor marker time of about 0.0522222222 s, but it must not be applied as output offset while chart notes remain mapped relative to the already-shifted first marker. The user should compare a generated chart with offset zero and one with `-auto-offset` in Clone Hero.

The supplied Pixelated Rainbow OGG is Vorbis, 44.1 kHz, duration approximately 258.168 s. A rough automated beat estimate is near 100 BPM. This is supporting analysis only, not a replacement for gameplay synchronization tests.

The current conversion retains source note-to-note timing accurately at 192 TPQ for Pixelated Rainbow; comparing 918 Expert source timestamps to corresponding chart ticks showed residuals around ±0.00125 s relative to the source tempo model. No tempo scaling or note snapping is justified by current evidence.

CI must be checked for the new `-auto-offset` commits before publishing a new executable.


## 18. Optional song.ini metadata and current priorities — 2026-12-13

The user asked to prioritize the rest of the application rather than spend more time on the single Pixelated Rainbow timing anomaly. The user reports that three of four tested songs converted without timing problems and suspects the source Pixelated Rainbow chart may have been mapped incorrectly. Treat timing as a watch item; revisit only if the user supplies another problematic TRK or new evidence.

The song-package exporter now supports optional Clone Hero `song.ini` fields:
- `album`, `genre`, `year`, `icon` are text.
- `song_length`, `diff_guitar`, `preview_start_time` are non-negative integer strings.
- Empty optional fields are omitted.
- Required `name`, `artist`, and `charter` remain required.
- Field order follows the user's supplied example.
- CLI flags are `-album`, `-genre`, `-year`, `-song-length`, `-diff-guitar`, `-preview-start-time`, and `-icon`.
- `song-length` and `preview-start-time` are in milliseconds.
- Values are supplied explicitly; the converter does not infer album/year/genre/icon or derive duration/preview/difficulty automatically.

The CLI end-to-end test supplies all optional metadata and checks that the resulting INI contains each field. The package tests check field ordering and rejection of invalid numeric metadata.

CI run 75 for commit `472e60ce7911806e96954af44ee9f10f5bd03604` includes the corrected CLI fixture, optional metadata tests, and Windows/Linux builds. It was in progress at the time of this context update; check its final result before calling this change validated. The README documents the optional fields and current timing status.

Suggested next development work after CI passes:
1. Add richer validation and clearer diagnostics for invalid or unsupported TRK files.
2. Review output-folder and metadata edge cases, including Unicode and reserved Windows names.
3. Add a proper release workflow/versioning so users can download the Windows executable without navigating workflow artifacts.
4. Once CLI behavior is stable, begin GUI planning around selecting a TRK, selecting audio, entering metadata, choosing output folder, and showing conversion errors.


## 19. Validation and diagnostics hardening — feature/validation-and-diagnostics

Merged into `main` through PR #1 using squash merge. Merge commit: `bac5731094dfc23adab3ee23587a8d0c70429a6d`. The PR head was `3928da4aae6449c091722825aca34d3b01bb1be4`.

Implemented in this branch:
- `internal/trk`: duplicate Track keys now report both the duplicate line and original declaration line. BPM marker validation reports marker index, timestamp, and prior marker timestamp. Note validation reports timestamp, grid column, lane, and the invalid field. Existing behavior preserving serialized note column order is unchanged.
- `internal/timing`: nil tempo-map receivers are handled explicitly; non-finite accumulated beat/tick values and signed 64-bit tick overflow are rejected rather than converted silently. Tick overflow is checked again after rounding.
- `internal/convert`: validates source note fields even when callers construct `trk.Track` directly rather than using the parser; reports difficulty, note index, timestamp, and sustain endpoint context. Detects sustain endpoint overflow before tempo conversion.
- `internal/chartwriter`: reports invalid tempo marker indices and values, validates BPM integer representability, rejects duplicate notes in the same lane at the same tick, validates sustain tick addition overflow, and reports writer I/O errors with context. A nil writer has a dedicated error.
- `internal/songpackage`: reports the exact invalid metadata field, rejects blank required metadata and line breaks, checks audio source regular-file status, uses explicit errors for empty chart/missing output root/unsafe folder name, and validates generated Windows folder components against the 255 UTF-16 code-unit limit. This does not claim to validate the full destination path or long-path configuration. Existing staging-and-rename publication and no-overwrite behavior remain.
- CLI: trims whitespace for required input/name/artist/charter checks, detects existing-file aliases (including hard links/symlinks) for input/output collisions, rejects an output directory in chart-only mode, and adds more contextual filesystem diagnostics.
- README and intermediate-model documentation updated to describe implemented validation and remaining playback/strum questions.
- Added writer and timing tests for duplicate notes, nil writer, nil tempo map, and tick overflow.

Final PR head `3928da4aae6449c091722825aca34d3b01bb1be4` passed GitHub Actions run #87 on Ubuntu and Windows. Both jobs passed `go test ./...`, `go vet ./...`, and `go build ./...`; Linux also passed `go test -race ./...`; Windows successfully built and uploaded the x64 executable. The PR was squash-merged into `main` as `bac5731094dfc23adab3ee23587a8d0c70429a6d`.

Potential follow-up review points:
1. Confirm that rejecting duplicate same-lane/same-tick notes matches the source format and Clone Hero's intended chord representation; relax only if real source files demonstrate otherwise.
2. Windows filename components are checked against the 255 UTF-16 code-unit limit. Full destination path length and Windows long-path configuration remain environment-dependent and are not claimed to be validated.
3. Consider changing the INI scanner's 32 MiB maximum into a named/documented limit and a more explicit oversized-line diagnostic.
4. Improve CLI diagnostics consistently for open/close/parse/convert/write/export failures and test them.
5. Add/retain Windows-specific tests for reserved names, trailing dots/spaces, Unicode, and file alias detection; run these on the Windows CI job.
6. `docs/TRK_FORMAT.md` now documents the reader's current validation rules; update it alongside future parser behavior changes.
7. Validate malformed and edge-case fixtures without committing copyrighted sample songs.


## 12. GUI implementation — Wails v2

Development branch: feature/wails-gui, created from main commit a6758087863877935cc0370b107fe606563b7d26.

### Decisions
- Use Wails v2.17.0, Go 1.25.0, and plain HTML/CSS/JavaScript without a frontend framework.
- The complete GUI is English-only: window title, labels, controls, dialogs, status messages, and errors.
- Keep the existing CLI and its behavior. The GUI is a separate Windows executable.
- Use Wails native file dialogs for TRK, audio, chart output, and output directory selection.
- Reuse the same application conversion service from both CLI and GUI. The service coordinates the existing TRK parser, intermediate chart conversion, Clone Hero writer, and song-folder exporter.
- Keep the intermediate chart model format-neutral. Future .chart-to-.trk support should be added as a separate source/destination path.

### Current GUI scope
- Select a Chiptune Champion .trk source.
- Export either a standalone Clone Hero .chart file or a complete song folder with original audio.
- Enter required song name, artist, and charter metadata.
- Enter optional Clone Hero metadata.
- Choose default zero offset, a manual offset, or the experimental first-BPM-marker offset.
- The interface is written entirely in English.

### Future work
- Implement a Clone Hero .chart reader and a Chiptune Champion .trk writer, then add reverse conversion.
- Perform the first tagged release run and verify both ZIP contents and `SHA256SUMS.txt`.
- Continue Windows runtime testing on supported Windows versions with WebView2 Runtime.

### Attribution guidance
The README strongly recommends crediting the original charter in the Clone Hero charter field. When the original charter of a Chiptune Champion song is unknown, the README asks users to credit Blake Garner. This is user-provided attribution guidance, not a claim independently verified by the project.

## 20. Wails GUI integration and build pipeline — 2026-12-13

The `feature/wails-gui` branch contains the first Windows GUI implementation and a shared `internal/application` conversion service.

### Architecture and interface contract
- The CLI and Wails GUI both call `application.ConvertTRKToChart`; conversion logic is not duplicated in the GUI.
- The application request/result and metadata structs use explicit lower-camel-case JSON tags. This matches the JavaScript request object and the frontend's `result.outputPath` lookup.
- The Wails GUI is Windows-only. `main_nonwindows.go` provides a small non-Windows entry point so `go test ./...`, `go vet ./...`, and `go build ./...` can still enumerate/build all packages on Linux.
- The GUI output name is `Chart-and-TRK-Converter-GUI.exe`, distinct from the CLI executable.
- The frontend is plain HTML/CSS/JavaScript. No Node.js package manager or frontend framework is used.
- The future reverse conversion remains unimplemented. Keep format readers/writers separate around the neutral chart model.

### Windows build requirements
- Go 1.25.0 or newer and Wails CLI v2.17.0.
- MinGW-w64 GCC for the Windows Wails build.
- Microsoft Edge WebView2 Runtime on the target machine.
- `wails build -platform windows/amd64 -webview2 embed -clean` is the documented GUI build command. Embedding the WebView2 loader/bootstrapper does not bundle the full WebView2 Runtime.

### CI and release behavior
- CI runs on Ubuntu and Windows for pushes to `main` and `feature/**` branches, and for pull requests targeting `main`.
- The Windows job installs MinGW-w64 through the MSYS2 UCRT64 environment and the matching Wails CLI, then builds both the CLI and GUI executables. The GUI build uses the Wails CLI, not a plain `go build -o` command.
- The tagged release workflow builds both Windows x64 executables and includes both in `SHA256SUMS.txt`.
- Workflow correctness and output paths must be confirmed by actual GitHub Actions runs. Do not describe the GUI as release-ready until those builds pass and it has been tested on Windows with WebView2 Runtime.

### Verification status
- The initial GUI commit on this branch was `c6cc9a637c018302bfb3179ad6e7d70327960659`, based on `a6758087863877935cc0370b107fe606563b7d26`.
- This consolidated integration update adds explicit JSON serialization tags, a non-Windows package stub, Wails-specific Windows build steps in CI/release workflows, distinct GUI naming, and corresponding documentation.
- The final feature-branch head and GitHub Actions run #96 were checked; both Ubuntu and Windows jobs passed. The user also manually tested the GUI successfully.


## 21. User-requested export and distribution refinements

- Clone Hero song folders are named `<Artist> - <Song Name> (<Charter>)`; the charter is appended in parentheses after the song name.
- The `count` field has been removed from the GUI, application metadata, CLI flags, exporter, tests, and documentation. It is not written to `song.ini`.
- CI uploads the CLI and GUI executables as separate Windows x64 artifacts. Tagged releases package them into two separate ZIP downloads; the GUI ZIP contains only the GUI executable and the CLI ZIP contains only the CLI executable. SHA-256 checksums cover both ZIPs.


## 22. Final GUI integration and current release readiness — 2026-12-14

- `feature/wails-gui` was merged into `main` after the final documentation refresh. See the merge commit recorded in the repository history.
- The final feature head passed CI run #96: Ubuntu and Windows jobs succeeded; Windows built both x64 executables and uploaded separate artifacts.
- The user manually tested the GUI successfully.
- Song-folder names follow `<Artist> - <Song Name> (<Charter>)`. The `count` metadata field is not supported or written.
- CI artifacts and release downloads are intentionally separate for CLI and GUI. The release workflow is configured to publish `Chart-and-TRK-Converter-CLI-windows-x64.zip`, `Chart-and-TRK-Converter-GUI-windows-x64.zip`, and `SHA256SUMS.txt`.
- No tagged GitHub Release has yet been published; verify the ZIP contents and checksums during the first tagged release.
- The experimental `-auto-offset` behavior remains opt-in. The Pixelated Rainbow timing concern remains a watch item and must not trigger a global timing-policy change without further evidence.


## 22. Final GUI integration and current release readiness — 2026-12-14

- `feature/wails-gui` is merged into `main` after the final documentation refresh.
- The final feature head passed CI run #96: Ubuntu and Windows jobs succeeded; Windows built both x64 executables and uploaded separate artifacts. Ubuntu additionally passed the race detector.
- The user manually tested the GUI successfully.
- Song-folder names follow `<Artist> - <Song Name> (<Charter>)`. The `count` metadata field is not supported or written.
- CI artifacts and release downloads are intentionally separate for CLI and GUI. The release workflow is configured to publish `Chart-and-TRK-Converter-CLI-windows-x64.zip`, `Chart-and-TRK-Converter-GUI-windows-x64.zip`, and `SHA256SUMS.txt`.
- No tagged GitHub Release has yet been published; verify ZIP contents and checksums during the first tagged release.
- The experimental `-auto-offset` behavior remains opt-in. The Pixelated Rainbow timing concern remains a watch item and must not trigger a global timing-policy change without further evidence.


## 23. Bidirectional conversion and optional sustain correction — 2026-12-14

Implemented on `feature/chart-to-trk-conversion`, based on `main` at `b8660d295363986e987161f8f887ef0a19cf344f`, and merged into `main` through PR #3. The squash merge commit is `6d50e2addc634f0f7197d719a9512097d584ec3e`.

### Reverse conversion

- Added `internal/chartreader` for Clone Hero `.chart` parsing.
- Added `internal/trk/writer.go` for Chiptune Champion serialization version 601.
- Added `internal/timing.TickTempoMap` to map chart ticks to elapsed seconds across tempo changes.
- Added `application.ConvertChartToTRK` as a separate service. It does not reuse the forward converter's song metadata/audio package flow.
- Added CLI direction `-direction chart-to-trk`; default remains `trk-to-chart`.
- Added GUI direction selection and file dialogs for .chart input and .trk output.

Difficulty policy:
- Easy -> Rookie; Medium -> Medium; Expert -> Expert.
- Ignore Hard if any supported difficulty has notes; use Hard as Expert only if it is the sole difficulty with notes.
- Omit empty difficulties.
- Omit Easy/Medium if their normalized note sets equal Expert by tick, lane, and sustain, independent of source event order.
- Imported notes use Auto strum (0).
- Only five-lane guitar Single sections are read. Other instruments/sections are ignored.
- Clone Hero [Song] Offset is parsed but is not applied to TRK event timestamps or mapped to the TRK pixel offset; this relationship remains unvalidated.

### Optional overlapping-sustain correction

- Shared helper: `internal/convert.FixOverlappingSustains`.
- Opt-in flag in CLI and GUI: `-fix-overlapping-sustains` / `Fix Overlapping Sustains`.
- Default disabled.
- Leaves at least 80 ms between a sustain endpoint and the next note in the same lane and difficulty.
- Converts the target time back through the piecewise tempo map and rounds conservatively so the full 80 ms gap is retained.
- Does not move notes or tempos. If a positive sustain cannot remain, it becomes a tap.

### Tests added

- Chart reader difficulty filtering, Hard-only fallback, event-order-independent duplicate filtering, and Auto strum.
- TRK writer round-trip through the existing reader.
- Tick/seconds conversion across tempo changes.
- Sustain correction lane isolation and minimum gap.
- CLI end-to-end tests for reverse conversion and sustain correction in both conversion directions.

### Verification

- PR #3 passed GitHub Actions run #196 on Ubuntu and Windows. The Windows job passed tests, static analysis, package compilation, and both x64 executable builds.
- After merge, CI run #197 passed on Ubuntu and Windows for commit `6d50e2addc634f0f7197d719a9512097d584ec3e`.
- The user tested the conversion against a real Clone Hero chart and confirmed it worked.
- Clone Hero `[Song] Offset` is intentionally not mapped to TRK timestamps or editor offset; this relationship remains unvalidated.


## 24. Clone Hero open-note and modifier mapping — 2026-12-14

The user confirmed that Clone Hero open notes should map to green notes, matching the convention used by early Guitar Hero games. In `internal/chartreader`, lane 7 is therefore converted to TRK lane 0. Clone Hero lanes 5 (forced-strum marker) and 6 (tap modifier) are ignored because all imported notes use Auto strum (0). The reader validates their tick and sustain fields before ignoring them. Tests cover open-note mapping and modifier filtering; `docs/CHART_READER.md` and README document the behavior.

This parser behavior was included in PR #3, which was squash-merged into `main` as `6d50e2addc634f0f7197d719a9512097d584ec3e`. PR CI run #196 and post-merge CI run #197 both passed. The user confirmed that conversion of the real chart succeeded.


## 25. Save reverse conversions directly to Chiptune Champion custom tracks — 2026-12-15

The Windows GUI saves Clone Hero-to-TRK conversions under the current user's `%LOCALAPPDATA%\ChiptuneChampion\custom_tracks` directory. The user enters only a track name; the application replaces spaces with underscores, appends `.trk` when missing, creates a subfolder named after the normalized track name, and saves the file inside it with the same name (for example, `custom_tracks\My_Song\My_Song.trk`). After a successful GUI conversion, Windows Explorer opens the newly created song folder. Existing files are never overwritten. The GUI displays the resolved root destination folder. The CLI continues to require an explicit `-out` path.

The helper resolves the path from the `LOCALAPPDATA` environment variable, not a hard-coded username. Tests cover root path resolution, missing environment variable, normalized matching folder/file names, invalid names, and overwrite protection.
