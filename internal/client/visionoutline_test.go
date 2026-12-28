package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// cleanBoundary reports whether every corner is touched by an even number of
// edges (closed loops, no dangling ends).
func cleanBoundary(edges [][2]int32) bool {
	deg := map[int32]int{}
	for _, e := range edges {
		deg[e[0]]++
		deg[e[1]]++
	}
	for _, d := range deg {
		if d%2 != 0 {
			return false
		}
	}
	return true
}

func TestVisionOutline(t *testing.T) {
	ico := planet.NewIcosphere(4)
	loc := geo.NewLocator(ico.Verts, ico.Neighbors, ico.Triangles)
	dual := geo.NewDual(ico.Verts, ico.Triangles)
	st := vision.NewStamper(ico.Verts, ico.Neighbors, 500)
	covered := make([]bool, len(ico.Verts))

	a := mathx.V3(0, 0, 1)
	one := []sightSource{{a, 100}}
	visionCover(covered, st, loc, one)
	e1 := outlineEdges(nil, dual, covered)
	if len(e1) == 0 || !cleanBoundary(e1) {
		t.Fatalf("single disc: %d edges, clean %v", len(e1), cleanBoundary(e1))
	}

	// Ten units at the same spot: identical outline (no stacked rings).
	many := make([]sightSource, 10)
	for i := range many {
		many[i] = one[0]
	}
	visionCover(covered, st, loc, many)
	if e := outlineEdges(nil, dual, covered); len(e) != len(e1) {
		t.Errorf("10 stacked units: %d edges, want %d", len(e), len(e1))
	}

	// Two overlapping discs: one merged boundary, shorter than two separate ones.
	b := mathx.V3(0.12, 0, 1).Norm()
	visionCover(covered, st, loc, []sightSource{{b, 100}})
	e2 := outlineEdges(nil, dual, covered)
	visionCover(covered, st, loc, []sightSource{one[0], {b, 100}})
	eu := outlineEdges(nil, dual, covered)
	if !cleanBoundary(eu) || len(eu) >= len(e1)+len(e2) {
		t.Errorf("union: %d edges vs %d+%d separate", len(eu), len(e1), len(e2))
	}

	// Zero radius: nothing.
	visionCover(covered, st, loc, []sightSource{{a, 0}})
	if e := outlineEdges(nil, dual, covered); len(e) != 0 {
		t.Errorf("zero radius: %d edges", len(e))
	}
}

// An army's outline comes from the background and is the one a wait gives.
func TestVisionOutlineInBackground(t *testing.T) {
	pm := ruggedPlanet(4, 500, 12, 3)
	pm.terrain.Radius = 500
	pm.terrain.Water = make([]bool, len(pm.terrain.Cells))
	pm.tiles = newTileSurface(&pm.terrain, pm.loc, pm.surface)
	army := func(n int, y float64) (srcs []sightSource) {
		for i := range n {
			srcs = append(srcs, sightSource{mathx.V3(1, y+0.002*float64(i), 0.001*float64(i%9)).Norm(), 60})
		}
		return srcs
	}
	a := &visionOutline{done: make(chan [][2]mathx.Vec3, 1), trace: newVisionTrace(pm)}
	b := &visionOutline{done: make(chan [][2]mathx.Vec3, 1), trace: newVisionTrace(pm)}
	for key := range uint64(3) {
		srcs := army(fewSights+20, 0.1*float64(key))
		a.srcs, b.srcs = srcs, srcs
		b.update(pm, key, true)
		a.update(pm, key, false)
		if !a.busy || b.busy {
			t.Fatalf("busy %v and %v, want the first only", a.busy, b.busy)
		}
		a.srcs = a.srcs[:0] // reused by the next frame
		for a.busy {
			a.update(pm, key, false)
		}
		if len(a.segs) == 0 || !slices.Equal(a.segs, b.segs) {
			t.Fatalf("outline %d: %d segments, want the %d that waiting gives", key, len(a.segs), len(b.segs))
		}
	}
	// A few units' comes at once, even while an army's is under way.
	a.srcs = army(fewSights+20, 0.5)
	a.update(pm, 8, false)
	a.srcs, b.srcs = army(3, 0), army(3, 0)
	a.update(pm, 9, false)
	b.update(pm, 9, true)
	if a.busy || !slices.Equal(a.segs, b.segs) {
		t.Error("a few units' outline did not come at once")
	}
	// Another army never shows this one's; one that lost a unit does.
	ids := func(from, n int) (out []protocol.EntityID) {
		for i := range n {
			out = append(out, protocol.EntityID(from+i))
		}
		return out
	}
	a.srcs, a.ids = army(fewSights+20, 0.1), ids(1, fewSights+20)
	a.update(pm, 10, true)
	a.srcs, a.ids = a.srcs[1:], a.ids[1:]
	if a.update(pm, 11, false); len(a.segs) == 0 {
		t.Error("the outline went away with one lost unit")
	}
	a.srcs, a.ids = army(fewSights+20, 0.4), ids(1000, fewSights+20)
	if a.update(pm, 12, false); len(a.segs) != 0 && a.busy {
		t.Error("another selection shows the last one's outline")
	}
}
