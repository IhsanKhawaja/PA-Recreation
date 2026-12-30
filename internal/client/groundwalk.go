package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// groundWalk finds points on a body's drawn ground, one near the other, as
// planetMesh.surfaceNear does. It remembers the triangle of the last one: the
// next mostly lies in it too, and then there is nothing to search. Each
// goroutine needs its own.
type groundWalk struct {
	pm    *planetMesh
	hint  int32 // a cell nearby, -1 before the first point
	in    geo.Wedge
	turns [decalMaxPoints + 1][]turn // by number of points, those needed so far
}

// turn is a step around a circle.
type turn struct{ cos, sin float64 }

func (g *groundWalk) on(pm *planetMesh) { g.pm, g.hint = pm, -1 }

// at is a surfaceFunc for unit vectors.
func (g *groundWalk) at(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) {
	if g.pm.loc == nil || g.pm.tiles == nil || g.pm.tiles.fine == nil {
		return g.pm.surfaceNear(dir, &g.hint)
	}
	ts := g.pm.tiles
	var w [3]float64
	least := 0.0
	if g.hint >= 0 {
		w, least = g.in.Weights(dir)
	}
	if least <= geo.WedgeInside {
		g.hint = ts.loc.NearestFrom(dir, g.hint)
		g.in, w = ts.loc.WedgeAt(dir, g.hint)
	}
	p, n := ts.fine.At(g.in.Tri, dir, w)
	if p.Len() < ts.td.SeaLevel {
		return dir.Scale(ts.td.SeaLevel), dir, true
	}
	return p, n, true
}

// circle is n steps around a circle.
func (g *groundWalk) circle(n int) []turn {
	if g.turns[n] == nil {
		for i := range n {
			cos, sin := circleStep(i, n)
			g.turns[n] = append(g.turns[n], turn{cos, sin})
		}
	}
	return g.turns[n]
}

// rings appends n points of two circles around the planet-local point center,
// as projectCircleInto does for each. Taken together they are found faster.
func (g *groundWalk) rings(in, out []mathx.Vec3, center mathx.Vec3, r0, r1 float64, n int) ([]mathx.Vec3, []mathx.Vec3) {
	e1, e2 := tangentBasis(center.Norm())
	for _, t := range g.circle(n) {
		in = append(in, projectPoint(g.at, center.Add(e1.Scale(r0*t.cos)).Add(e2.Scale(r0*t.sin))))
		out = append(out, projectPoint(g.at, center.Add(e1.Scale(r1*t.cos)).Add(e2.Scale(r1*t.sin))))
	}
	return in, out
}

// ring is rings for one circle.
func (g *groundWalk) ring(dst []mathx.Vec3, center mathx.Vec3, r float64, n int) []mathx.Vec3 {
	e1, e2 := tangentBasis(center.Norm())
	for _, t := range g.circle(n) {
		dst = append(dst, projectPoint(g.at, center.Add(e1.Scale(r*t.cos)).Add(e2.Scale(r*t.sin))))
	}
	return dst
}
