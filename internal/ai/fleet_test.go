package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A fleet that can't get the enemy commander into range goes for buildings
// it can shell, one after the other, instead of parking out of range (AI-5).
func TestAIFleetShellsTheCoast(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	cells := waterCells(t, p, fleetSize)
	sea := p.sea[cells[0]]
	pos := func(c int32) mathx.Vec3 { return sc.td.Cells[c].Scale(sc.td.Radius) }
	reach := defs.Get(defs.NavalFrigate).Weapon.Range
	// Land by the fleet's sea, and the land farthest from it.
	var coast []int32
	inland, inlandD := int32(-1), 0.0
	for c := range sc.td.Cells {
		if sc.td.Water[c] {
			continue
		}
		d := dist(pos(int32(c)), pos(p.shore(sea)[c]))
		if d > inlandD {
			inland, inlandD = int32(c), d
		}
		if d > 20 && d < reach/2 {
			coast = append(coast, int32(c))
		}
	}
	if inlandD <= reach || len(coast) == 0 {
		t.Fatalf("no inland or no coast on this map: %.0f from the sea, %d cells", inlandD, len(coast))
	}
	sc.unit(1).Pos = pos(inland)
	// Two buildings on the coast, the first the closest to the fleet that
	// it can't shell from where it is, the second far from it, and one inland.
	first, second := int32(-1), int32(-1)
	for _, c := range coast {
		d := dist(pos(c), pos(cells[0]))
		if d > 1.5*reach && (first < 0 || d < dist(pos(first), pos(cells[0]))) {
			first = c
		}
		if second < 0 || d > dist(pos(second), pos(cells[0])) {
			second = c
		}
	}
	sc.add(1, 50, defs.MetalExtractor, pos(second), 0)
	sc.add(1, 51, defs.MetalExtractor, pos(first), 0)
	sc.add(1, 52, defs.MetalExtractor, pos(inland), 0)
	var fleet []protocol.EntityID
	for i, c := range cells {
		id := protocol.EntityID(10 + i)
		fleet = append(fleet, id)
		sc.add(2, id, defs.NavalFrigate, pos(c), 0)
	}
	tick := uint64(0)
	sails := func(building protocol.EntityID, target int32) {
		t.Helper()
		tick += reaimEvery
		var to mathx.Vec3
		for _, c := range army(p.Think(sc.snap(tick))) {
			to = c.Pos
		}
		if to == (mathx.Vec3{}) {
			t.Fatalf("the fleet got no order, want one to building %d", building)
		}
		if got := p.sea[p.loc.Nearest(to.Norm())]; got != sea || dist(to, pos(target)) > reach {
			t.Fatalf("the fleet sails to %v (sea %d), %.0f from building %d, want water within %.0f", to, got, dist(to, pos(target)), building, reach)
		}
		for i, id := range fleet { // they arrive
			sc.unit(id).Pos = to.Add(mathx.V3(float64(i), 0, 0))
		}
		tick += reaimEvery
		if got := army(p.Think(sc.snap(tick))); len(got) != 0 {
			t.Fatalf("re-ordered a fleet that has its target in range: %+v", got)
		}
	}
	sails(51, first)
	sc.remove(51)
	sails(50, second)
}
