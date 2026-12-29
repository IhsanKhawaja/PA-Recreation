package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A wave moves smoothly between snapshots, starts where the sim starts it and
// runs to its end after the last one that has it.
func TestInterpolateWaves(t *testing.T) {
	at := func(id protocol.WaveID, front, force float64) protocol.WaveState {
		return protocol.WaveState{ID: id, Body: 1, Pos: mathx.V3(0, 500, 0), Reach: 100, Front: front, Force: force}
	}
	prev := []protocol.WaveState{at(1, 96, 0.4), at(2, 30, 1)}
	curr := []protocol.WaveState{at(2, 36, 0.9), at(3, 0, 1)}
	out := interpolateWaves(prev, curr, 0.5, nil)
	want := []struct {
		id           protocol.WaveID
		front, force float64
	}{{1, 98, 0.2}, {2, 33, 0.95}, {3, 0, 1}}
	if len(out) != len(want) {
		t.Fatalf("%d waves, want %d", len(out), len(want))
	}
	for i, w := range want {
		if v := out[i]; v.id != w.id || math.Abs(v.front-w.front) > 1e-9 || math.Abs(v.force-w.force) > 1e-9 {
			t.Errorf("wave %d at %v with %v, want %+v", v.id, v.front, v.force, w)
		}
	}
	if out[0].shown() >= out[1].shown() || out[1].shown() >= out[2].shown() {
		t.Errorf("they show with %v, %v and %v: the farther, the weaker", out[0].shown(), out[1].shown(), out[2].shown())
	}
}
