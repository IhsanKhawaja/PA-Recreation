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

// The belt is where the asteroids of the match come from, also when all have come and one has been
// sent off. Before they come they aren't on the small map, and a match without any has no belt.
func TestBeltOfTheMatch(t *testing.T) {
	a := &App{}
	a.curr.Bodies = []protocol.BodyState{{ID: 1, Pos: mathx.V3(12000, 0, 0), Radius: 500}}
	if a.findBelt(); a.beltRings() != nil {
		t.Fatal("a belt without asteroids")
	}
	a.curr.Bodies = append(a.curr.Bodies, protocol.BodyState{ID: 2, Pos: mathx.V3(0, 0, 18000), Radius: 150, Comes: 100}, protocol.BodyState{ID: 3, Pos: mathx.V3(0, 0, -18000), Radius: 150, Comes: 200})
	for _, tick := range []uint64{0, 150, 250} {
		if a.curr.Tick = tick; tick == 250 {
			a.curr.Bodies[1].Pos, a.curr.Bodies[1].Ram.To = mathx.V3(13000, 0, 0), 1
		}
		a.findBelt()
		if r := a.beltRings(); len(r) != 1 || r[0].orbit != 18000 {
			t.Fatalf("tick %d: belt %+v", tick, r)
		}
		n := 0
		for _, b := range mapLayout(&a.curr, mathx.Vec3{}, true, a.beltRings()...) {
			if b.id > 1 {
				n++
			}
		}
		if want := int(tick / 100); n != want {
			t.Errorf("tick %d: %d asteroids on the map, want %d", tick, n, want)
		}
	}
}
