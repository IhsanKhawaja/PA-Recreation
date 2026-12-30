package client

import "github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

// groundWalk finds points on a body's drawn ground, one near the other, as
// planetMesh.surfaceNear does. It remembers the triangle of the last one: the
// next mostly lies in it too, and then there is nothing to search. Each
// goroutine needs its own.
type groundWalk struct {
	pm      *planetMesh
	hint    int32
	tri     int32      // -1: none yet
	a, b, c mathx.Vec3 // a direction's dot products with these are its weights in tri
}

func (g *groundWalk) on(pm *planetMesh) { *g = groundWalk{pm: pm, hint: -1, tri: -1} }

// walkInside is how far inside a triangle a direction has to be for rounding
// not to matter.
const walkInside = 1e-9

// at is a surfaceFunc.
func (g *groundWalk) at(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) {
	if g.pm.loc == nil || g.pm.tiles == nil || g.pm.tiles.fine == nil {
		return g.pm.surfaceNear(dir, &g.hint)
	}
	ts := g.pm.tiles
	dir = dir.Norm()
	var w [3]float64
	if g.tri >= 0 {
		w = [3]float64{dir.Dot(g.a), dir.Dot(g.b), dir.Dot(g.c)}
	}
	if sum := w[0] + w[1] + w[2]; g.tri >= 0 && min(w[0], w[1], w[2]) > walkInside {
		w = [3]float64{w[0] / sum, w[1] / sum, w[2] / sum}
	} else {
		g.hint = ts.loc.NearestFrom(dir, g.hint)
		g.tri, w = ts.loc.TriangleFrom(dir, g.hint)
		k := ts.td.Triangles[3*g.tri:]
		a, b, c := ts.td.Cells[k[0]], ts.td.Cells[k[1]], ts.td.Cells[k[2]]
		bc := b.Cross(c)
		s := 1 / a.Dot(bc)
		g.a, g.b, g.c = bc.Scale(s), c.Cross(a).Scale(s), a.Cross(b).Scale(s)
	}
	p, n := ts.fine.At(g.tri, dir, w)
	if p.Len() < ts.td.SeaLevel {
		return dir.Scale(ts.td.SeaLevel), dir, true
	}
	return p, n, true
}

// circles appends n points of two circles around the planet-local point
// center, as projectCircleInto does for each. Taken together they are found
// faster.
func (g *groundWalk) circles(in, out []mathx.Vec3, center mathx.Vec3, r0, r1 float64, n int) ([]mathx.Vec3, []mathx.Vec3) {
	e1, e2 := tangentBasis(center.Norm())
	at := func(r, cos, sin float64) mathx.Vec3 {
		return projectPoint(g.at, center.Add(e1.Scale(r*cos)).Add(e2.Scale(r*sin)))
	}
	for i := range n {
		cos, sin := circleStep(i, n)
		in, out = append(in, at(r0, cos, sin)), append(out, at(r1, cos, sin))
	}
	return in, out
}
