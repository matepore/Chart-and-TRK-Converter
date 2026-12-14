# Clone Hero .chart writer

The writer serializes the intermediate chart model to the text-based Clone Hero .chart format.

## Current output

- `[Song]`: optional Name, Artist, and Charter metadata, plus Offset (seconds) and Resolution.
- `[SyncTrack]`: a 4/4 time-signature event at tick zero and all BPM markers.
- `[EasySingle]`, `[MediumSingle]`, `[ExpertSingle]`: five-lane guitar notes.
- Note lanes 0–4 map to green, red, yellow, blue, and orange.
- BPM is serialized as integer BPM × 1000 (three decimal places).
- A note is written as `tick = N lane sustainTicks`; zero sustain means a tap/strum note.
- Output is UTF-8 with CRLF line endings.

## Difficulty mapping

| Chiptune Champion | Clone Hero |
|---|---|
| Rookie | Easy |
| Medium | Medium |
| Expert | Expert |

There is no Hard source difficulty. This is a straightforward naming/ordering mapping, not a claim that the games' difficulty curves are equivalent.

## Offset policy

`chartwriter.Options.OffsetSeconds` controls `[Song] Offset`, measured in seconds. The writer does not infer it automatically. The CLI default is `0`. An experimental `-auto-offset` option uses the first stored TRK BPM marker timestamp as a candidate offset; it does not apply the editor pixel offset again because Chiptune Champion has already shifted stored note and BPM timestamps when that setting changes. This candidate mapping still requires validation in Clone Hero with the original audio.

## Time signature

The writer emits `0 = TS 4`, representing 4/4. Chiptune Champion's inspected TRK data and GML do not expose a time-signature field, so 4/4 is currently a display/default assumption; BPM and tick conversion do not depend on it.

## Strum modes

The writer intentionally does not emit source strum modes. Clone Hero has separate note modifiers for forced strum and tap, but Chiptune Champion Auto/On/Off has not been mapped to those semantics. Mapping them without gameplay validation could change the chart. The intermediate model continues to retain the original value.

## Validation

The writer rejects missing/invalid tempo data, negative event ticks, invalid note lanes/durations, invalid metadata line breaks, and multiple tempo changes that quantize to the same tick. It sorts copies of note and tempo slices, leaving the source model unchanged.

## Reverse conversion

The companion [Clone Hero chart reader](CHART_READER.md) parses `[Song]`, `[SyncTrack]`, and the five-lane guitar Single sections into the shared intermediate model. The reverse conversion writes version-601 TRK grids. See the reader documentation for difficulty filtering, Hard fallback, Auto strum, and offset limitations.
