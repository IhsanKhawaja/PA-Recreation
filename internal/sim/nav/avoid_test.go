package nav

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// avoidCap marks every cell within angle r of c as avoided on the land layer.
func avoidCap(m *Mesh, c mathx.Vec3, r float64) {
	var cells []int32
	for i, v := range m.cells {
		if inCap(v, c, r) {
			cells = append(cells, int32(i))
		}
	}
	m.SetAvoid(land, cells)
}

// T18: a path goes around avoided cells (a structure) when it can, and the
// smoothed segments don't cut across them either.
func TestPathAvoidsCells(t *testing.T) {
	m := capMesh(5, func(mathx.Vec3) bool { return false })
	from, to := m.loc.Nearest(rotZ(-0.3)), m.loc.Nearest(rotZ(0.3))
	if p := m.FindPath(land, from, to); len(p.Waypoints) != 1 {
		t.Fatalf("test setup: open ground should be one straight segment, got %v", p.Waypoints)
	}
	block := mathx.V3(1, 0, 0)
	avoidCap(m, block, 0.1)
	p := m.FindPath(land, from, to)
	checkPath(t, m, land, from, p)
	prev := from
	for _, w := range p.Waypoints {
		a, b := m.cells[prev], m.cells[w]
		steps := int(a.AngleTo(b)/checkStep) + 1
		for s := 0; s <= steps; s++ {
			if c := m.loc.Nearest(a.Slerp(b, float64(s)/float64(steps))); m.land.avoids(c) {
				t.Fatalf("segment %d->%d crosses avoided cell %d", prev, w, c)
			}
		}
		prev = w
	}
	// Clearing restores the straight path.
	m.SetAvoid(land, nil)
	if p := m.FindPath(land, from, to); len(p.Waypoints) != 1 {
		t.Fatalf("after clearing: %v", p.Waypoints)
	}
}

// Avoidance is a cost, not a wall: a goal inside an avoided region, or one
// only reachable through it, still gets a path, and passability and
// components don't change.
func TestAvoidedCellsStillReachable(t *testing.T) {
	m := capMesh(5, func(mathx.Vec3) bool { return false })
	center := mathx.V3(1, 0, 0)
	avoidCap(m, center, 0.2)
	from, to := m.loc.Nearest(rotZ(1)), m.loc.Nearest(center)
	p := m.FindPath(land, from, to)
	if !p.Reached || p.Waypoints[len(p.Waypoints)-1] != to {
		t.Fatalf("goal inside the avoided cap: reached %v, waypoints %v", p.Reached, p.Waypoints)
	}
	checkPath(t, m, land, from, p)
	if m.NumComponents(land) != 1 || !m.Passable(land, to) {
		t.Fatal("avoidance changed passability or components")
	}
}
