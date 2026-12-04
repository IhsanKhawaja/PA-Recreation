package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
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
