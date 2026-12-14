package convert

import (
	"testing"

	"github.com/matepore/Chart-and-TRK-Converter/internal/chart"
	"github.com/matepore/Chart-and-TRK-Converter/internal/timing"
)

func TestFixOverlappingSustainsLeavesEightyMillisecondGapPerLane(t *testing.T) {
	source := &chart.Chart{
		Resolution:192,
		Tempos:[]chart.TempoChange{{Tick:0,BPM:120}},
		Difficulties:map[chart.Difficulty][]chart.Note{
			chart.Expert:{
				{Tick:0,Lane:0,SustainTicks:384},
				{Tick:192,Lane:0},
				{Tick:0,Lane:1,SustainTicks:384},
				{Tick:192,Lane:2},
			},
		},
	}
	if err:=FixOverlappingSustains(source,OverlappingSustainGapSeconds);err!=nil{t.Fatal(err)}
	notes:=source.Difficulties[chart.Expert]
	if notes[0].SustainTicks!=161 { t.Fatalf("lane 0 sustain = %d ticks, want 161 (80 ms gap rounded to ticks)",notes[0].SustainTicks) }
	if notes[1].SustainTicks!=384 { t.Fatalf("sustain on lane 1 should not be shortened by lane 2 note: %d",notes[1].SustainTicks) }
	if notes[2].SustainTicks!=0 { t.Fatalf("same-lane following tap should remain a tap: %d",notes[2].SustainTicks) }
}

func TestFixOverlappingSustainsDoesNotChangeNotesWithoutConflict(t *testing.T) {
	source:=&chart.Chart{Resolution:192,Tempos:[]chart.TempoChange{{Tick:0,BPM:120}},Difficulties:map[chart.Difficulty][]chart.Note{chart.Expert:{{Tick:0,Lane:0,SustainTicks:48},{Tick:384,Lane:0}}}}
	if err:=FixOverlappingSustains(source,OverlappingSustainGapSeconds);err!=nil{t.Fatal(err)}
	if got:=source.Difficulties[chart.Expert][0].SustainTicks;got!=48{t.Fatalf("sustain changed to %d",got)}
}


func TestFixOverlappingSustainsKeepsGapAcrossTempoChange(t *testing.T) {
	source := &chart.Chart{
		Resolution: 192,
		Tempos: []chart.TempoChange{{Tick:0,BPM:120},{Tick:192,BPM:60}},
		Difficulties: map[chart.Difficulty][]chart.Note{
			chart.Expert: {{Tick:0,Lane:1,SustainTicks:300},{Tick:240,Lane:1}},
		},
	}
	if err := FixOverlappingSustains(source, OverlappingSustainGapSeconds); err != nil { t.Fatal(err) }
	notes := source.Difficulties[chart.Expert]
	if notes[0].SustainTicks >= 300 { t.Fatalf("sustain was not shortened: %#v", notes[0]) }
	tempoMap, err := timing.NewTickTempoMap([]timing.TickTempoEvent{{Tick:0,BPM:120},{Tick:192,BPM:60}},192)
	if err != nil { t.Fatal(err) }
	end, err := tempoMap.SecondsAtTick(notes[0].Tick+notes[0].SustainTicks)
	if err != nil { t.Fatal(err) }
	next, err := tempoMap.SecondsAtTick(notes[1].Tick)
	if err != nil { t.Fatal(err) }
	if gap := next-end; gap < OverlappingSustainGapSeconds-1e-9 {
		t.Fatalf("gap across tempo change = %.9f seconds, want at least %.3f", gap, OverlappingSustainGapSeconds)
	}
}
