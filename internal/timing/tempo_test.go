package timing

import (
	"errors"
	"math"
	"testing"
)

func TestConstantTempo(t *testing.T) {
	m, err := NewTempoMap([]TempoEvent{{Time: .1, BPM: 120}}, DefaultResolution)
	if err != nil { t.Fatal(err) }
	cases := []struct{ seconds float64; want int64 }{{.1,0},{.35,96},{.6,192},{1.1,384}}
	for _, tc := range cases {
		got, err := m.TickAt(tc.seconds)
		if err != nil { t.Fatal(err) }
		if got != tc.want { t.Errorf("TickAt(%v) = %d, want %d",tc.seconds,got,tc.want) }
	}
}

func TestTempoChangesAccumulateTicks(t *testing.T) {
	m, err := NewTempoMap([]TempoEvent{{.1,120},{2.1,60},{4.1,180}},192)
	if err != nil { t.Fatal(err) }
	want := []int64{0,768,1152}
	for i, got := range m.TempoTicks() {
		if got != want[i] { t.Errorf("tempo marker %d tick = %d, want %d",i,got,want[i]) }
	}
	// 2 seconds at 120 BPM = 4 beats; the next second at 60 BPM = 1 beat.
	got, err := m.TickAt(3.1)
	if err != nil { t.Fatal(err) }
	if got != 960 { t.Errorf("TickAt(3.1) = %d, want 960",got) }
}

func TestSustainAcrossTempoChange(t *testing.T) {
	m, err := NewTempoMap([]TempoEvent{{0,120},{1,60}},192)
	if err != nil { t.Fatal(err) }
	start, err := m.TickAt(.5); if err != nil { t.Fatal(err) }
	end, err := m.TickAt(1.5); if err != nil { t.Fatal(err) }
	if got := end-start; got != 288 { t.Errorf("sustain ticks = %d, want 288",got) }
}

func TestRejectTimeBeforeFirstTempo(t *testing.T) {
	m, err := NewTempoMap([]TempoEvent{{.1,100}},192)
	if err != nil { t.Fatal(err) }
	_, err = m.TickAt(.09)
	if !errors.Is(err,ErrTimeBeforeOrigin) { t.Fatalf("got %v, want ErrTimeBeforeOrigin",err) }
}

func TestRejectInvalidTempoMaps(t *testing.T) {
	cases := [][]TempoEvent{
		nil, {{0,0}}, {{0,100},{0,120}}, {{1,100},{0,120}},
		{{math.NaN(),100}}, {{0,math.Inf(1)}},
	}
	for i, events := range cases {
		if _, err := NewTempoMap(events,192); err == nil { t.Errorf("case %d: expected error",i) }
	}
}

func TestTickAtRejectsOverflowAndNilMap(t *testing.T) {
	if _, err := (*TempoMap)(nil).TickAt(1); !errors.Is(err, ErrNilTempoMap) {
		t.Fatalf("nil map error = %v, want ErrNilTempoMap", err)
	}
	m, err := NewTempoMap([]TempoEvent{{Time: 0, BPM: 1e300}}, DefaultResolution)
	if err != nil { t.Fatal(err) }
	if _, err := m.TickAt(1e300); !errors.Is(err, ErrTickOverflow) {
		t.Fatalf("overflow error = %v, want ErrTickOverflow", err)
	}
}
