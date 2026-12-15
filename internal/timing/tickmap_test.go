package timing

import (
	"math"
	"testing"
)

func TestTickTempoMapConvertsAcrossTempoChanges(t *testing.T) {
	m,err:=NewTickTempoMap([]TickTempoEvent{{Tick:0,BPM:120},{Tick:384,BPM:60}},192)
	if err!=nil{t.Fatal(err)}
	seconds,err:=m.SecondsAtTick(480)
	if err!=nil{t.Fatal(err)}
	if math.Abs(seconds-1.5)>1e-9{t.Fatalf("seconds = %v, want 1.5",seconds)}
	tick,err:=m.TickAtSeconds(seconds)
	if err!=nil{t.Fatal(err)}
	if tick!=480{t.Fatalf("tick = %d, want 480",tick)}
}

func TestTickTempoMapRejectsTempoWithoutTickZero(t *testing.T) {
	if _,err:=NewTickTempoMap([]TickTempoEvent{{Tick:1,BPM:120}},192);err==nil{t.Fatal("expected error")}
}
