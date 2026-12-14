package chartreader

import (
	"strings"
	"testing"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
)

func TestParseMapsDifficultiesAndSetsAutoStrum(t *testing.T) {
	input := `[Song]
{
  Resolution = 192
  Offset = 0
}
[SyncTrack]
{
  0 = TS 4
  0 = B 120000
  384 = B 90000
}
[EasySingle]
{
  192 = N 0 0
}
[MediumSingle]
{
  192 = N 1 48
}
[ExpertSingle]
{
  192 = N 2 96
}
[HardSingle]
{
  192 = N 3 0
}
`
	got, err := Parse(strings.NewReader(input))
	if err != nil { t.Fatal(err) }
	if len(got.Tempos) != 2 || got.Tempos[1].Tick != 384 || got.Tempos[1].BPM != 90 { t.Fatalf("tempos = %#v", got.Tempos) }
	for _, d := range []chart.Difficulty{chart.Rookie, chart.Medium, chart.Expert} {
		if len(got.Difficulties[d]) != 1 { t.Fatalf("%s notes = %#v", d, got.Difficulties[d]) }
		if got.Difficulties[d][0].SourceStrumMode != 0 { t.Errorf("%s strum = %d, want Auto (0)", d, got.Difficulties[d][0].SourceStrumMode) }
	}
}

func TestParseIgnoresHardAndEmptyDifficulties(t *testing.T) {
	input := `[Song]
{
Resolution = 192
}
[SyncTrack]
{
0 = B 120000
}
[EasySingle]
{
}
[MediumSingle]
{
192 = N 1 0
}
[HardSingle]
{
192 = N 3 0
}
`
	got, err := Parse(strings.NewReader(input))
	if err != nil { t.Fatal(err) }
	if len(got.Difficulties[chart.Rookie]) != 0 || len(got.Difficulties[chart.Medium]) != 1 || len(got.Difficulties[chart.Expert]) != 0 {
		t.Fatalf("unexpected difficulties: %#v", got.Difficulties)
	}
}

func TestParseUsesHardAsExpertWhenItIsTheOnlyDifficulty(t *testing.T) {
	input := `[Song]
{
Resolution = 192
}
[SyncTrack]
{
0 = B 120000
}
[HardSingle]
{
192 = N 3 0
}
`
	got, err := Parse(strings.NewReader(input))
	if err != nil { t.Fatal(err) }
	if len(got.Difficulties[chart.Expert]) != 1 || got.Difficulties[chart.Expert][0].Lane != 3 {
		t.Fatalf("Hard fallback was not mapped to Expert: %#v", got.Difficulties)
	}
}

func TestParseDropsEasyAndMediumCopiesOfExpertRegardlessOfEventOrder(t *testing.T) {
	input := `[Song]
{
Resolution = 192
}
[SyncTrack]
{
0 = B 120000
}
[EasySingle]
{
384 = N 2 48
192 = N 1 0
}
[MediumSingle]
{
192 = N 1 0
384 = N 2 48
}
[ExpertSingle]
{
192 = N 1 0
384 = N 2 48
}
`
	got, err := Parse(strings.NewReader(input))
	if err != nil { t.Fatal(err) }
	if len(got.Difficulties[chart.Rookie]) != 0 || len(got.Difficulties[chart.Medium]) != 0 || len(got.Difficulties[chart.Expert]) != 2 {
		t.Fatalf("duplicate difficulty filtering failed: %#v", got.Difficulties)
	}
}

func TestParseRejectsMissingTickZeroTempo(t *testing.T) {
	input := `[Song]
{
Resolution = 192
}
[SyncTrack]
{
192 = B 120000
}
`
	if _, err := Parse(strings.NewReader(input)); err != ErrMissingTempo { t.Fatalf("got %v, want ErrMissingTempo", err) }
}

func TestParseMapsOpenNotesToGreenAndIgnoresStrumModifiers(t *testing.T) {
	input := `[Song]
{
Resolution = 192
}
[SyncTrack]
{
0 = B 120000
}
[ExpertSingle]
{
192 = N 5 0
192 = N 6 0
384 = N 7 48
576 = N 2 0
}
`
	got, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	notes := got.Difficulties[chart.Expert]
	if len(notes) != 2 {
		t.Fatalf("Expert notes = %#v, want open note and regular note only", notes)
	}
	if notes[0].Tick != 384 || notes[0].Lane != 0 || notes[0].SustainTicks != 48 {
		t.Fatalf("open note was not mapped to green lane: %#v", notes[0])
	}
	if notes[1].Tick != 576 || notes[1].Lane != 2 {
		t.Fatalf("regular note changed unexpectedly: %#v", notes[1])
	}
	for _, note := range notes {
		if note.SourceStrumMode != 0 {
			t.Errorf("strum = %d, want Auto (0)", note.SourceStrumMode)
		}
	}
}
