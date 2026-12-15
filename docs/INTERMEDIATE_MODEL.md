# Intermediate chart model and conversion

The source reader and destination writer should not depend directly on one another. The `internal/chart` package is the format-neutral representation between them.

## Current model

- Resolution: ticks per quarter note (currently 192).
- Tempo changes: absolute tick plus BPM.
- Notes: start tick, lane, sustain duration in ticks, and the original Chiptune Champion strum value as source metadata.
- Difficulties: Rookie, Medium, and Expert.

The model retains `SourceOriginSeconds` and `SourceAudioOffsetSeconds` as source metadata. The latter is only a candidate Clone Hero `[Song] Offset`; playback semantics are not validated, and the default writer/CLI offset remains zero.

## Conversion behavior

`internal/convert.Convert` currently:

1. Builds a piecewise tempo map from the stored BPM marker timestamps.
2. Anchors musical tick zero at the first BPM marker (provisional).
3. Converts every BPM marker timestamp to ticks.
4. Converts note start timestamps independently.
5. Converts sustain endpoints independently and subtracts start ticks. This correctly accounts for tempo changes during a sustain.
6. Sorts converted notes by tick using a stable sort. The original parsed TRK note slices remain unchanged.
7. Preserves the source strum mode as metadata; no Clone Hero gameplay mapping is implied.

The converter rejects notes before the first BPM marker and positive sustains that collapse to zero ticks at the current resolution rather than silently discarding their timing information.

## Validation and error reporting

The conversion layer rejects nil source tracks, missing tempo events, invalid note fields supplied by non-parser callers, non-finite sustain endpoints, notes before the first tempo marker, and positive sustains that collapse to zero ticks at the selected resolution. Errors include difficulty and note index, and include source timestamps when available.

`internal/timing` rejects invalid tempo maps and detects values that cannot be represented as signed 64-bit chart ticks rather than allowing float-to-integer overflow.

## Remaining open work

- Validate the musical origin and audio offset policy through controlled Clone Hero playback.
- Validate source strum modes before mapping them to Clone Hero note modifiers.
- Test generated charts against a broader range of real TRK files and Clone Hero versions.


## Reverse conversion

The `internal/chartreader` package maps Clone Hero ticks and BPM events into this model. `internal/timing.TickTempoMap` performs the inverse piecewise-tempo calculation from ticks to elapsed seconds. The TRK writer maps BPM marker ticks and note start/end ticks independently, preserving sustain duration across tempo changes.

The reverse reader maps Easy to Rookie, Medium to Medium, and Expert to Expert. Hard is ignored unless it is the only difficulty containing notes, in which case it is used as Expert. Empty difficulties and Easy/Medium note sets identical to Expert are omitted. Difficulty equality compares normalized `tick`, `lane`, and `sustainTicks` values, independent of source event order. All imported notes use Auto strum (0).

The Clone Hero `[Song] Offset` is retained as source metadata but is not applied to event timestamps or written as the TRK editor's pixel offset; the semantic mapping between these fields has not been validated.

## Optional sustain correction

`convert.FixOverlappingSustains` is shared by both conversion directions. When requested, it shortens a sustain so its endpoint is at least 80 ms before the next note in the same lane and difficulty. It does not move notes or tempo markers. If no positive sustain can remain while preserving the full gap, the note becomes a tap. The correction is opt-in and disabled by default.
