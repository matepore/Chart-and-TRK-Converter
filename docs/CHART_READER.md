# Clone Hero .chart reader

The reader converts text-based Clone Hero guitar charts into the format-neutral `internal/chart` model. The corresponding TRK writer is documented in [TRK format research](TRK_FORMAT.md).

## Supported input

- `[Song]`: `Resolution` and optional `Offset`.
- `[SyncTrack]`: BPM events (`tick = B bpmTimes1000`). Time-signature events are ignored.
- `[EasySingle]`, `[MediumSingle]`, `[ExpertSingle]`, and `[HardSingle]`: five-lane guitar notes (`tick = N lane sustainTicks`).
- Other sections, including events and non-guitar instruments, are ignored.

The chart must contain a positive resolution and a BPM event at tick zero. BPM events are sorted by tick and duplicate BPM ticks are rejected. Note events must use lanes 0–4 and non-negative ticks and sustain lengths. Identical duplicate note events are removed.

## Difficulty policy

The intermediate model exposes Rookie, Medium, and Expert:

| Clone Hero source | Chiptune Champion destination |
|---|---|
| EasySingle | Rookie |
| MediumSingle | Medium |
| ExpertSingle | Expert |
| HardSingle | Ignored, except when it is the only difficulty with notes; then it becomes Expert |

A difficulty with no notes is omitted. Easy or Medium is also omitted when its normalized note list is identical to Expert. Equality is determined by the complete set of `tick`, `lane`, and `sustainTicks` values, after sorting; event order in the input file does not affect the result.

Every imported note uses Chiptune Champion Auto strum mode (`0`). Clone Hero forced-strum/tap modifiers are not mapped to Chiptune Champion's On/Auto/Off behavior.

## Timing and offset

The reader preserves the chart resolution and BPM events. The TRK writer integrates each tempo segment to convert ticks to elapsed seconds. Sustain start and end ticks are converted independently, so a sustain crossing a tempo change retains its elapsed duration.

The Clone Hero `[Song] Offset` is parsed as source metadata but is not added to BPM or note timestamps and is not written to the TRK editor's pixel `offset` field. A validated mapping between these two offset systems is not available. Time-signature events are not represented in the TRK format currently understood by the converter.

## Optional sustain correction

Both conversion directions can run the shared intermediate-model correction. When enabled, a sustain is shortened if it would end less than 80 ms before the next note in the same lane and difficulty. The next note's position is never changed; other lanes are independent. If the 80 ms gap would leave no positive sustain duration, the sustain becomes a tap note. The option is disabled by default.
