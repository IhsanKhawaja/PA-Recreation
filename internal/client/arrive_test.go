package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// An asteroid doesn't show until shortly before it comes, and then drifts to its place without
// a jump at the end. Planets are where they are all the time.
func TestAsteroidDriftsIn(t *testing.T) {
	DemoComes = 100
	defer func() { DemoComes = 0 }()
	a := &App{}
	place := mathx.V3(0, 0, 21000)
	a.curr.Bodies = []protocol.BodyState{{ID: 1, Pos: mathx.V3(12000, 0, 0), Radius: 500}, {ID: 2, Pos: place, Radius: 150}}
	a.prev = a.curr
	was := 1e9
	for tick := uint64(0); tick <= 2100; tick += 5 {
		a.curr.Tick = tick
		if a.inBelt(1, 0) || a.bodyPos(1, 0) != a.curr.Bodies[0].Pos {
			t.Fatalf("tick %d: the planet moved", tick)
		}
		if hid := tick < 2000-arriveSeconds*20; a.inBelt(2, 0) != hid {
			t.Fatalf("tick %d: hidden %v, want %v", tick, !hid, hid)
		}
		off := a.bodyPos(2, 0).Dist(place)
		if off > was || tick >= 2000 && off != 0 || tick == 1995 && off > 1 {
			t.Fatalf("tick %d: %v from its place, before %v", tick, off, was)
		}
		was = off
	}
}
