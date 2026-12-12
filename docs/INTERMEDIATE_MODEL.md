# Intermediate chart model and conversion

The source reader and destination writer should not depend directly on one another. The `internal/chart` package is the format-neutral representation between them.

## Current model

- Resolution: ticks per quarter note (currently 192).
- Tempo changes: absolute tick plus BPM.
- Notes: start tick, lane, sustain duration in ticks, and the original Chiptune Champion strum value as source metadata.
- Difficulties: Rookie, Medium, and Expert.

The model intentionally does not contain a song/audio offset. That decision is not validated yet and should not be guessed by the parser or converter.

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

## Not yet implemented

- Clone Hero `.chart` text serialization.
- Final audio offset / first-beat policy.
- A policy for source strum modes, which have no direct Clone Hero equivalent.
- End-to-end playback validation in Clone Hero.
