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
// is flat after that goes. Where that eats into the outline, as it does with
// thin rings, struts and panels, the cells are finer, down to none at all.
func Ruin(m *Model) *Model {
	m = m.Spread(Fallen)
	whole := lump(m, 1e-4)
	for _, cell := range []float64{ruinCell, ruinCell / 2, ruinCell / 4} {
		if r := lump(m, cell); roof(r) > 0.6*roof(whole) && keepsOutline(whole, r) {
			return r
		}
	}
	return whole
}

// ruinLoss is how much of its outline a lump may lose, from any side.
const ruinLoss = 0.2

// keepsOutline reports whether r hides nearly all that whole does, seen from
// above and from two sides.
func keepsOutline(whole, r *Model) bool {
	for axis := range 3 {
		a, b := outline(&whole.Groups[Body], axis), outline(&r.Groups[Body], axis)
		all, gone := 0, 0
		for i, on := range a {
			if on {
				all++
				if !b[i] {
					gone++
				}
			}
		}
		if float64(gone) > ruinLoss*float64(all) {
			return false
		}
	}
	return true
}

// outline is a grid of outlineSide by outlineSide squares, each outlineStep
// wide, with those set whose middle b hides, seen along axis.
func outline(b *Mesh, axis int) []bool {
	out := make([]bool, outlineSide*outlineSide)
	flat := func(p mathx.Vec3) (float64, float64) {
		x, y := p.X, p.Y
		switch axis {
		case 0:
			x = p.Z
		case 1:
			y = p.Z
		}
		return x/outlineStep + outlineSide/2, y/outlineStep + outlineSide/2
	}
	clamp := func(v float64) int { return int(min(max(v, 0), outlineSide-1)) }
	for i := 0; i < len(b.I); i += 3 {
		ax, ay := flat(b.V[b.I[i]].P)
		bx, by := flat(b.V[b.I[i+1]].P)
		cx, cy := flat(b.V[b.I[i+2]].P)
		area := (bx-ax)*(cy-ay) - (cx-ax)*(by-ay)
		if math.Abs(area) < 1e-9 {
			continue
		}
		for y := clamp(min(ay, by, cy)); y <= clamp(max(ay, by, cy)); y++ {
			for x := clamp(min(ax, bx, cx)); x <= clamp(max(ax, bx, cx)); x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				u := ((bx-ax)*(py-ay) - (px-ax)*(by-ay)) / area
				v := ((px-ax)*(cy-ay) - (cx-ax)*(py-ay)) / area
				if u >= 0 && v >= 0 && u+v <= 1 {
					out[y*outlineSide+x] = true
				}
			}
		}
	}
	return out
}

const (
	outlineSide = 128
	outlineStep = 0.03
)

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
