# Chiptune Champion TRK format — research notes

This document records behavior confirmed by examining Chiptune Champion's GML scripts and sample `.trk` files. It distinguishes confirmed observations from details that still need validation. It is not yet a complete formal specification.

## Container

A track file is an INI-style text file with a `[Track]` section. The section can contain:

| Key | Meaning |
|---|---|
| `rookie` | Serialized note grid for Rookie difficulty |
| `medium` | Serialized note grid for Medium difficulty |
| `expert` | Serialized note grid for Expert difficulty |
| `bpm` | Serialized BPM grid |
| `offset` | Editor grid offset, stored separately |

The game serializes and restores these grids using GameMaker's `ds_grid_write` and `ds_grid_read`. The version 601 payload layout observed in the supplied samples is documented in [Serialized grid payload](#serialized-grid-payload-version-601). Other serialization versions have not been analyzed.

The game may omit a difficulty key when its grid contains only the initial column. The reader treats an omitted difficulty as an empty note list.

## Note grids

Each difficulty is a grid with four rows and a variable number of columns. The four values in each note column are:

| Row | Meaning | Observed representation |
|---:|---|---|
| 0 | Note time | Seconds |
| 1 | Lane | Integer from 0 through 4 |
| 2 | Sustain duration | Seconds |
| 3 | Strum mode | `-1`, `0`, or `1` |

The first column is a special sentinel, not a playable note. The editor initializes grids with all four values set to `-1`; sample files can contain a different third sentinel value. Note-processing functions generally start at column 1.

Confirmed strum mapping:

| Stored value | Editor option |
|---:|---|
| `-1` | On |
| `0` | Auto |
| `1` | Off |

The editor's insertion and sorting helpers generally keep notes ordered by time, and chord-related operations treat notes whose times differ by less than 0.01 seconds as simultaneous. The editor limits a chord to two notes at the same timestamp. However, direct inspection of the supplied Brave Dragon, Pixelated Rainbow, and Tension files found out-of-order note columns in all three samples. The reader must therefore preserve the serialized note columns without rejecting or silently reordering them. A future `.chart` writer should sort a separate event list by tick before serialization.

## BPM grid

The BPM grid has two columns and a variable number of rows:

| Column | Meaning |
|---:|---|
| 0 | BPM marker time, in seconds |
| 1 | BPM value |

The editor finds the active tempo by selecting the last marker whose time is less than or equal to the queried time. The beat duration at that marker is `60 / BPM` seconds.

When an existing BPM marker is edited, the editor adjusts subsequent marker times to preserve the number of beats between the edited marker and the next marker. This means the stored marker times are meaningful and must not be recalculated from a single global BPM.

New tracks initialize the BPM grid with a marker at 0 seconds and 120 BPM. Loaded tracks can contain different initial marker times and tempo values.

## Offset

The `offset` value is an editor grid offset measured in pixels. The editor converts a change in this value to a time shift using its default scale of 180 pixels per second, then applies that shift to note times and BPM marker times.

The track loader restores note and BPM grids as serialized and then restores `offset` separately. Therefore, a converter must use the stored note and BPM timestamps as-is and must **not** apply the offset a second time.

This editor offset should not automatically be treated as Clone Hero's chart offset. The correct mapping, if any, remains to be validated.

## Sustain behavior

Sustain durations are stored in seconds. The editor adjusts sustain endpoints using the active BPM and the configured grid subdivision. It also prevents sustains from extending beyond the song or overlapping the next note according to its internal timing tolerance.

The converter should preserve the stored duration and convert the note start and sustain endpoint through the tempo map. It should not convert every sustain using one constant BPM.

## Sample observations

The analyzed sample tracks are version 601. The following observations are useful regression references:

- **Brave Dragon:** multiple BPM markers; Expert notes closely align with a sixteenth-note grid under the stored tempo map.
- **Pixelated Rainbow:** one BPM marker at approximately 0.313333 seconds with a stored tempo of 100 BPM; the first Expert note occurs later in the track.
- **Tension:** one BPM marker at 0.1 seconds with a stored tempo of 177 BPM; sustain lengths occur in increments consistent with one quarter-beat at that tempo.

These are sample-specific observations, not universal format rules.

## Open questions

- Complete grammar and validation rules for the serialized `ds_grid_write` representation.
- Exact treatment of the first musical beat and the time origin when converting to Clone Hero ticks.
- Conversion of tempo changes into Clone Hero `SyncTrack` events.
- Whether and how the editor's pixel offset maps to Clone Hero's `Offset` field.
- Representation or loss policy for Chiptune Champion strum modes that have no direct Clone Hero equivalent.
- Compatibility behavior for other `.trk` versions and malformed/incomplete files.



## Validation currently enforced by the reader

The implementation currently accepts only version-601 grids. It rejects malformed hexadecimal payloads, payloads shorter or longer than the dimensions imply, zero-sized grids, more than 1,000,000 cells, and cell type tags other than zero. The BPM grid must be two columns wide and contain at least one marker; each note grid must have four rows. A note grid's first column is skipped as the editor sentinel.

BPM marker timestamps must be finite and strictly increasing in serialized row order. BPM values must be finite and greater than zero. Note timestamps and sustain durations must be finite, sustain durations must be non-negative, lanes must be integer values from 0 through 4, and strum values must be exactly -1, 0, or 1. Note columns are deliberately not required to be time-sorted: their serialized order is preserved.

Within the `[Track]` section, keys are case-insensitive and duplicate keys are rejected with both declaration line numbers. Quoted values are parsed using Go's quoted-string syntax. A present offset must parse as a finite floating-point value; the offset key may be absent. Missing difficulty grids are treated as empty. The current INI scanner has a 32 MiB maximum line size; files exceeding that scanner limit are rejected.

These are implementation validation rules, not a complete formal specification of every file Chiptune Champion may produce. The reader does not currently enforce a maximum note timestamp, reject duplicate note lanes, or require the sentinel column's values to match one fixed pattern.

## Clone Hero timing target (reference)

The initial export target uses `Resolution = 192`, meaning 192 ticks per quarter note. Clone Hero `.chart` tempo events use `BPM * 1000` as an integer value (for example, 120 BPM is `B 120000`). Note starts and sustain endpoints are stored as tick positions, not seconds.

The tempo conversion must integrate each interval using the BPM active during that interval. A sustain crossing a tempo change must be converted by mapping its absolute start and end times independently, then subtracting the resulting ticks.

The `.chart` `Offset` field is a legacy timing parameter. The format reference recommends leaving it at zero and accounting for timing in the chart itself. However, Chiptune Champion's first BPM marker can occur after audio time zero (for example, the analyzed Pixelated Rainbow file). We have not yet established the correct end-to-end mapping between that source marker, Clone Hero's chart time origin, and playback. The converter must not silently assume that the first marker time can simply be copied into `Offset`.

Reference used for the target format: [Chart File Format Specifications](https://docs.google.com/document/d/1v2v0U-9HQ5qHeccpExDOLJ5CMPZZ3QytPmAG5WF0Kzs/mobilebasic), sections `[Song]`, Tick System, and `[SyncTrack]`.


## Serialized grid payload (version 601)

The three 32-bit little-endian header fields are:

1. Serialization version (`601` in the analyzed files).
2. Grid width.
3. Grid height.

The header is followed by one 12-byte record per cell. Each record contains a 32-bit cell type tag followed by an IEEE-754 64-bit floating-point value. All cells inspected in the version 601 track samples use type tag `0`.

Cells are serialized column by column: all rows for column 0, then all rows for column 1, and so on. The value at grid coordinate `(x, y)` is therefore at cell index `x * height + y`.

This layout explains the two grid shapes used by the editor:

- Note grids have height 4 and variable width. Each column after column 0 contains one note's time, lane, sustain duration, and strum mode.
- The BPM grid has width 2 and variable height. Its first column contains all marker times; its second column contains the corresponding BPM values.

The reader currently targets version 601 and rejects unknown cell tags, dimensions that do not match the expected grid shape, and truncated or trailing payload bytes. Other serialization versions require separate investigation before support is added.


## Version-601 writer

The reverse converter writes the same version-601 layout described above:
- BPM grid: width 2, height equal to the number of tempo markers. Column 0 stores elapsed seconds; column 1 stores BPM.
- Note grids: height 4, width equal to the number of notes plus the sentinel column. Column 0 is initialized to `[-1, -1, -1, -1]`; subsequent columns store note time, lane, sustain seconds, and strum mode.
- Empty difficulty grids are omitted from the INI section.
- Imported Clone Hero notes are written with strum mode `0` (Auto).
- The writer does not emit the editor pixel `offset` key because Clone Hero's `[Song] Offset` has no validated mapping to that field.
