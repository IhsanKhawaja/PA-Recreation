// Package geo answers spatial queries on an icosphere-cell planet: which cell a
// direction falls in, which triangle contains it, and interpolated per-cell values.
//
// It works on plain slices (cells, neighbors, triangles), so both the sim
// (planet.Planet) and the client (protocol.TerrainData) use the same code
// without the client importing the sim. Pure, deterministic Go; imports only mathx.
package geo

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Locator finds cells and triangles on a unit-sphere icosphere.
// Build it once per body; queries do not allocate and are safe to call
// concurrently (the Locator is read-only after construction).
type Locator struct {
	cells     []mathx.Vec3 // unit vectors
	neighbors [][]int32
	tris      []int32   // index triples
	vertTris  [][]int32 // per cell: indices of triangles (tris[3*t]) touching it
	seeds     []int32   // starting cells for cold queries
}

// NewLocator indexes an icosphere. cells must be unit vectors; neighbors and
// tris must describe the same mesh (as planet.Planet / protocol.TerrainData do).
func NewLocator(cells []mathx.Vec3, neighbors [][]int32, tris []int32) *Locator {
	l := &Locator{cells: cells, neighbors: neighbors, tris: tris}
	l.vertTris = make([][]int32, len(cells))
	for t := 0; t < len(tris)/3; t++ {
		for k := 0; k < 3; k++ {
			v := tris[3*t+k]
			l.vertTris[v] = append(l.vertTris[v], int32(t))
		}
	}
	// Cold-start seeds: the 12 original icosahedron vertices (always the first
	// 12 cells of an icosphere) are spread evenly, so a greedy walk from the best
	// one is short. For non-icosphere input fall back to sampling.
	n := min(12, len(cells))
	for i := 0; i < n; i++ {
		l.seeds = append(l.seeds, int32(i))
	}
	return l
}

// NumCells returns the number of cells.
func (l *Locator) NumCells() int { return len(l.cells) }

// Cell returns the unit direction of cell i.
func (l *Locator) Cell(i int32) mathx.Vec3 { return l.cells[i] }

// Nearest returns the cell whose center is closest to dir (dir need not be
// normalized; it must be non-zero). Cost: O(√cells) neighbor checks.
func (l *Locator) Nearest(dir mathx.Vec3) int32 {
	best, bestDot := int32(0), math.Inf(-1)
	for _, s := range l.seeds {
		if d := l.cells[s].Dot(dir); d > bestDot {
			best, bestDot = s, d
		}
	}
	return l.walk(dir, best)
}

// NearestFrom is Nearest with a starting hint, typically the cell a unit was in
// last tick. With a good hint it costs O(1). Any valid hint gives the same answer.
func (l *Locator) NearestFrom(dir mathx.Vec3, hint int32) int32 {
	if hint < 0 || int(hint) >= len(l.cells) {
		return l.Nearest(dir)
	}
	return l.walk(dir, hint)
}

// walk greedily moves to whichever neighbor is closer to dir until none is.
// On a Delaunay-like triangulation of the sphere (an icosphere is one) this
// reaches the global nearest cell. Ties break toward the lower index for determinism.
func (l *Locator) walk(dir mathx.Vec3, cur int32) int32 {
	curDot := l.cells[cur].Dot(dir)
	for {
		next, nextDot := cur, curDot
		for _, n := range l.neighbors[cur] {
			d := l.cells[n].Dot(dir)
			if d > nextDot || (d == nextDot && n < next) {
				next, nextDot = n, d
			}
		}
		if next == cur {
			return cur
		}
		cur, curDot = next, nextDot
	}
}

// Triangle returns the triangle the ray from the sphere's center along dir
// passes through, and the barycentric weights (summing to 1) of its three
// corners tris[3*t], tris[3*t+1], tris[3*t+2].
func (l *Locator) Triangle(dir mathx.Vec3) (t int32, w [3]float64) {
	return l.TriangleFrom(dir, -1)
}

// TriangleFrom is Triangle with a nearest-cell hint (see NearestFrom).
func (l *Locator) TriangleFrom(dir mathx.Vec3, hint int32) (t int32, w [3]float64) {
	c := l.NearestFrom(dir, hint)
	// The containing triangle almost always touches the nearest cell; if
	// float error says otherwise, try triangles of its neighbors, then take
	// the least-negative candidate.
	bestT, bestW, bestMin := int32(-1), [3]float64{}, math.Inf(-1)
	try := func(cell int32) bool {
		for _, tri := range l.vertTris[cell] {
			ww := l.bary(tri, dir)
			m := min(ww[0], ww[1], ww[2])
			if m > bestMin || (m == bestMin && tri < bestT) {
				bestT, bestW, bestMin = tri, ww, m
			}
		}
		return bestMin >= -1e-12
	}
	if try(c) {
		return bestT, bestW
	}
	for _, n := range l.neighbors[c] {
		if try(n) {
			return bestT, bestW
		}
	}
	return bestT, bestW
}

// bary returns the weights (a, b, c) with dir ∥ a·A + b·B + c·C, normalized to sum to 1.
func (l *Locator) bary(t int32, dir mathx.Vec3) [3]float64 {
	A, B, C := l.cells[l.tris[3*t]], l.cells[l.tris[3*t+1]], l.cells[l.tris[3*t+2]]
	det := A.Dot(B.Cross(C))
	a := dir.Dot(B.Cross(C)) / det
	b := A.Dot(dir.Cross(C)) / det
	c := A.Dot(B.Cross(dir)) / det
	s := a + b + c
	return [3]float64{a / s, b / s, c / s}
}

// Wedge is a triangle seen from the center, for asking about many directions
// near each other: a direction's dot products with A, B and C are to each
// other as its weights at the triangle's corners.
type Wedge struct {
	Tri     int32
	A, B, C mathx.Vec3
}

// Weights are dir's weights at the corners, and the smallest of them: above 0
// inside the triangle.
func (w *Wedge) Weights(dir mathx.Vec3) (at [3]float64, least float64) {
	a, b, c := dir.Dot(w.A), dir.Dot(w.B), dir.Dot(w.C)
	k := 1 / (a + b + c)
	at = [3]float64{a * k, b * k, c * k}
	return at, min(at[0], at[1], at[2])
}

// WedgeInside is how far inside a triangle a direction has to be for rounding
// not to matter.
const WedgeInside = 1e-9

// WedgeAt finds the triangle that dir crosses, as TriangleFrom does, given the
// cell nearest to dir.
func (l *Locator) WedgeAt(dir mathx.Vec3, nearest int32) (Wedge, [3]float64) {
	for _, t := range l.vertTris[nearest] {
		w := l.wedge(t)
		if at, least := w.Weights(dir); least > WedgeInside { // no other one can hold it too
			return w, at
		}
	}
	t, at := l.TriangleFrom(dir, nearest) // on an edge, or beside the cell
	return l.wedge(t), at
}

func (l *Locator) wedge(t int32) Wedge {
	a, b, c := l.cells[l.tris[3*t]], l.cells[l.tris[3*t+1]], l.cells[l.tris[3*t+2]]
	return Wedge{t, b.Cross(c), c.Cross(a), a.Cross(b)}
}

// Interpolate returns the per-cell values interpolated at dir across the
// containing triangle (e.g. terrain height). len(values) must equal NumCells.
func (l *Locator) Interpolate(dir mathx.Vec3, values []float64) float64 {
	return l.InterpolateFrom(dir, values, -1)
}

// InterpolateFrom is Interpolate with a nearest-cell hint.
func (l *Locator) InterpolateFrom(dir mathx.Vec3, values []float64, hint int32) float64 {
	t, w := l.TriangleFrom(dir, hint)
	return float64(w[0]*values[l.tris[3*t]]) + float64(w[1]*values[l.tris[3*t+1]]) + float64(w[2]*values[l.tris[3*t+2]])
}

// RaySphere intersects a ray (origin, direction dir) with a sphere and returns
// the distance along dir (in units of |dir|) to the nearest hit in front of the
// origin. ok is false on a miss. Used for ground picking.
func RaySphere(origin, dir, center mathx.Vec3, radius float64) (t float64, ok bool) {
	oc := origin.Sub(center)
	a := dir.Dot(dir)
	b := oc.Dot(dir)
	c := oc.Dot(oc) - float64(radius*radius)
	disc := float64(b*b) - float64(a*c)
	if a == 0 || disc < 0 {
		return 0, false
	}
	sq := math.Sqrt(disc)
	if t = (-b - sq) / a; t >= 0 {
		return t, true
	}
	if t = (-b + sq) / a; t >= 0 {
		return t, true // origin inside the sphere
	}
	return 0, false
}

// RaySurface intersects a ray with the planet's terrain surface, where
// surface[i] is the absolute radius of cell i (the client passes
// max(height, seaLevel) to pick the visible surface; the sim passes ground heights).
// center is the body's position in the ray's frame.
//
// It marches the segment of the ray inside the relief shell (between the
// highest and lowest surface radius) in fixed steps to find the first point
// below the surface, then bisects to sub-millimetre precision. Features thinner
// than one step (1/64 of the segment) can be missed by grazing rays.
//
// It returns the planet-local hit point and its nearest cell; ok is false on a miss.
func (l *Locator) RaySurface(origin, dir, center mathx.Vec3, surface []float64) (local mathx.Vec3, cell int32, ok bool) {
	minR, maxR := math.Inf(1), 0.0
	for _, r := range surface {
		minR, maxR = min(minR, r), max(maxR, r)
	}
	t0, hit := RaySphere(origin, dir, center, maxR)
	if !hit {
		return mathx.Vec3{}, -1, false
	}
	// End of the search segment: the inner sphere (always below ground),
	// or the far side of the outer sphere for rays that skim past it.
	// The inner sphere is pulled in a little: where the surface is at minR
	// (a flat sea is the minimum of max(height, sea)), the hit sits exactly
	// at t1 and rounding could leave it a hair above, so the march missed.
	t1, hit := RaySphere(origin, dir, center, minR-float64(1e-6*maxR)-1e-9)
	if !hit {
		oc := origin.Sub(center)
		a, b := dir.Dot(dir), oc.Dot(dir)
		t1 = (-b + math.Sqrt(max(float64(b*b)-float64(a*(oc.Dot(oc)-float64(maxR*maxR))), 0))) / a
	}
	cell = -1
	at := func(t float64) mathx.Vec3 { return origin.Add(dir.Scale(t)).Sub(center) }
	// above returns how far the point at t is above the surface (negative = below).
	above := func(t float64) float64 {
		p := at(t)
		cell = l.NearestFrom(p, cell)
		return p.Len() - l.InterpolateFrom(p, surface, cell)
	}

	const steps = 64
	lo, hi := t0, t0
	found := above(t0) <= 0
	for i := 1; i <= steps && !found; i++ {
		t := t0 + (t1-t0)*float64(i)/steps
		if above(t) <= 0 {
			hi, found = t, true
		} else {
			lo = t
		}
	}
	if !found {
		return mathx.Vec3{}, -1, false
	}
	tol := 1e-5 / dir.Len() // 1e-5 world units, whatever |dir| is
	for i := 0; i < 60 && hi-lo > tol; i++ {
		mid := (lo + hi) / 2
		if above(mid) <= 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	p := at(hi)
	return p, l.NearestFrom(p, cell), true
}
