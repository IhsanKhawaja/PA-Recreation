package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// groundTri is one of a body's triangles, seen from its center. A direction's
// dot products with w are to each other as its weights at the corners: all of
// them are above 0 inside, and one below 0 means that it lies past the side
// across from that corner, where next[i] is.
type groundTri struct {
	w    [3]mathx.Vec3
	next [3]int32
}

// groundTris prepares a body's triangles for a groundWalk.
func groundTris(td *protocol.TerrainData) []groundTri {
	out := make([]groundTri, len(td.Triangles)/3)
	type side struct{ a, b int32 }
	seen := make(map[side]int32, len(out)*3/2) // the first triangle at each side, as 3*triangle + corner across from it
	for t := range out {
		k := [3]int32(td.Triangles[3*t:])
		for i := range 3 {
			a, b := k[(i+1)%3], k[(i+2)%3]
			out[t].w[i] = td.Cells[a].Cross(td.Cells[b])
			s := side{min(a, b), max(a, b)}
			if o, ok := seen[s]; ok {
				out[t].next[i], out[o/3].next[o%3] = o/3, int32(t)
			} else {
				seen[s] = int32(3*t + i)
			}
		}
	}
	return out
}

// groundWalk finds points on a body's drawn ground, one near the other, as
// planetMesh.surfaceNear does. From the triangle of the last one it walks to
// the next one's, which is the same or a few steps away. Each goroutine needs
// its own.
type groundWalk struct {
	pm    *planetMesh
	hint  int32                      // for ground without groundTris
	tri   int32                      // the last one's triangle, -1 before the first
	turns [decalMaxPoints + 1][]turn // by number of points, those needed so far
}

// turn is a step around a circle.
type turn struct{ cos, sin float64 }

const (
	walkInside = 1e-9 // how far inside a triangle a direction has to be for rounding not to matter
	walkSteps  = 200  // before it gives up and searches
)

func (g *groundWalk) on(pm *planetMesh) { g.pm, g.hint, g.tri = pm, -1, -1 }

// at is a surfaceFunc for unit vectors.
func (g *groundWalk) at(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) {
	if g.pm.loc == nil || g.pm.tiles == nil || g.pm.tiles.fine == nil {
		return g.pm.surfaceNear(dir, &g.hint)
	}
	ts := g.pm.tiles
	t, w := g.walk(dir)
	if t < 0 {
		t, w = ts.loc.TriangleFrom(dir, -1)
	}
	g.tri = t
	p, n := ts.fine.At(t, dir, w)
	if p.Len() < ts.td.SeaLevel {
		return dir.Scale(ts.td.SeaLevel), dir, true
	}
	return p, n, true
}

// walk goes from the last triangle to the one that dir crosses, and returns it
// and dir's weights there. -1: it is on an edge, or too far away.
func (g *groundWalk) walk(dir mathx.Vec3) (int32, [3]float64) {
	t := g.tri
	for step := 0; t >= 0 && step < walkSteps; step++ {
		tri := &g.pm.tiles.tris[t]
		w := [3]float64{dir.Dot(tri.w[0]), dir.Dot(tri.w[1]), dir.Dot(tri.w[2])}
		sum := w[0] + w[1] + w[2]
		out := 0
		if w[1] < w[out] {
			out = 1
		}
		if w[2] < w[out] {
			out = 2
		}
		if w[out] > walkInside*sum {
			k := 1 / sum
			return t, [3]float64{w[0] * k, w[1] * k, w[2] * k}
		}
		if w[out] > -walkInside*math.Abs(sum) {
			break
		}
		t = tri.next[out]
	}
	return -1, [3]float64{}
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
