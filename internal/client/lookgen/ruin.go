package lookgen

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// ruinCell is a cell's width in model units; a model is about 2.2 across. Much
// wider ones lose gun barrels.
const ruinCell = 0.18

// Ruin returns m at rest as one lump with few triangles, for a wreck seen
// from far away: thousands of those can lie on one battlefield, black with
// soot. All corners in one cell of a grid become one, their middle, and what
// is flat after that goes. A model that would fall apart, being mostly thin
// rings and struts, only becomes one part.
func Ruin(m *Model) *Model {
	m = m.Spread(Fallen)
	whole := lump(m, 1e-4)
	if r := lump(m, ruinCell); roof(r) > 0.6*roof(whole) {
		return r
	}
	return whole
}

// roof is the area of m that faces up, seen from above.
func roof(m *Model) float64 {
	sum := 0.0
	b := &m.Groups[Body]
	for i := 0; i < len(b.I); i += 3 {
		p := b.V[b.I[i]].P
		sum += math.Max(0, b.V[b.I[i+1]].P.Sub(p).Cross(b.V[b.I[i+2]].P.Sub(p)).Y) / 2
	}
	return sum
}

func lump(m *Model, cell float64) *Model {
	type spot [3]int32
	id := map[spot]int{}
	var sum []mathx.Vec3
	var n []float64
	corner := func(p mathx.Vec3) int {
		k := spot{int32(math.Floor(p.X / cell)), int32(math.Floor(p.Y / cell)), int32(math.Floor(p.Z / cell))}
		i, ok := id[k]
		if !ok {
			i = len(sum)
			id[k] = i
			sum, n = append(sum, mathx.Vec3{}), append(n, 0)
		}
		return i
	}
	type face struct {
		c [3]int
		v [3]*Vert
	}
	var faces []face
	for g := range m.Groups {
		if Group(g) > Belt { // the tracks' other positions
			break
		}
		b := &m.Groups[g]
		for i := range b.V {
			c := corner(b.V[i].P)
			sum[c] = sum[c].Add(b.V[i].P)
			n[c]++
		}
		for i := 0; i < len(b.I); i += 3 {
			var f face
			for k := range 3 {
				f.v[k] = &b.V[b.I[i+k]]
				f.c[k] = corner(f.v[k].P)
			}
			faces = append(faces, f)
		}
	}
	var out Model
	o := &out.Groups[Body]
	seen := map[[3]int]bool{}
	for _, f := range faces {
		if f.c[0] == f.c[1] || f.c[1] == f.c[2] || f.c[2] == f.c[0] {
			continue
		}
		k := f.c // the same face starts at any of its corners
		for k[0] != slices.Min(k[:]) {
			k = [3]int{k[1], k[2], k[0]}
		}
		if seen[k] {
			continue
		}
		seen[k] = true
		var p [3]mathx.Vec3
		for i, c := range f.c {
			p[i] = sum[c].Scale(1 / n[c])
		}
		up := p[1].Sub(p[0]).Cross(p[2].Sub(p[0]))
		if up.Len() < 1e-9 {
			continue
		}
		up = up.Norm()
		for i := range p {
			o.I = append(o.I, uint32(len(o.V)))
			o.V = append(o.V, Vert{P: p[i], N: up, Mat: f.v[i].Mat, AO: f.v[i].AO})
		}
	}
	return &out
}
