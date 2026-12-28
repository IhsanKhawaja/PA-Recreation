package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Terrain is a finer, smoother version of the sim's ground mesh: every sim
// triangle is divided k x k, rounded off and roughened a little. It never
// strays more than about groundSlack from the sim's surface, so units still
// stand on it. Colors are gone; each vertex carries material weights and the
// shader mixes textures.

const groundSlack = 0.55

// Patch is one chunk of terrain or water, small enough for 16-bit indexes.
type Patch struct {
	Pos, Nrm []float32
	Mix      []uint8   // per vertex: dirt, stone, sand, snow (grass is the rest)
	Aux      []float32 // per vertex: terrain: open sky 0..1, visibility; water: depth, visibility
	Cell     []int32   // per vertex: the sim cell it belongs to, for fog
	Bary     []float32 // per vertex: the first two of its weights in the sim triangle, for the tile borders
	Idx      []uint16
	Center   mathx.Vec3
	Radius   float64
}

// Spot is one scattered rock or clump of grass.
type Spot struct {
	Pos, Up mathx.Vec3
	Turn    float64
	Size    float64
	Kind    int // SpotGrass or SpotRock
	Variant int
}

// Spot kinds.
const (
	SpotGrass = iota
	SpotRock
)

// Ground weights per cell.
type weights [5]float64 // grass, dirt, stone, sand, snow

// Surface is the refined ground of one body.
type Surface struct {
	td  protocol.TerrainData
	nrm []mathx.Vec3 // smooth normal per cell
	w   []weights
	ao  []float64
}

// NewSurface prepares td. The bands match the client's flat biome colors
// (hextiles.go): beach, grass, hills, rock, snow by height above the sea.
func NewSurface(td protocol.TerrainData) *Surface {
	s := &Surface{td: td, nrm: make([]mathx.Vec3, len(td.Cells)), w: make([]weights, len(td.Cells)), ao: make([]float64, len(td.Cells))}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, h := range td.Heights {
		lo, hi = math.Min(lo, h), math.Max(hi, h)
	}
	for f := 0; f < len(td.Triangles); f += 3 {
		a, b, c := td.Triangles[f], td.Triangles[f+1], td.Triangles[f+2]
		n := s.vert(b).Sub(s.vert(a)).Cross(s.vert(c).Sub(s.vert(a)))
		if n.Dot(td.Cells[a]) < 0 {
			n = n.Scale(-1)
		}
		s.nrm[a], s.nrm[b], s.nrm[c] = s.nrm[a].Add(n), s.nrm[b].Add(n), s.nrm[c].Add(n)
	}
	for i := range s.nrm {
		s.nrm[i] = s.nrm[i].Norm()
		h := td.Heights[i]
		t := (h - td.SeaLevel) / math.Max(hi-td.SeaLevel, 1e-9)
		var w weights
		switch {
		case td.Cliff != nil && td.Cliff[i]:
			w = weights{0.1, 0.2, 0.7}
		case td.Water[i] || t < 0.04:
			w = weights{3: 1}
		case t < 0.45:
			w = weights{0: 1}
		case t < 0.68:
			w = weights{0.35, 0.65}
		case t < 0.86:
			w = weights{1: 0.2, 2: 0.8}
		default:
			w = weights{2: 0.15, 4: 0.85}
		}
		s.w[i] = w
		mean := 0.0
		for _, nb := range td.Neighbors[i] {
			mean += td.Heights[nb]
		}
		mean /= math.Max(float64(len(td.Neighbors[i])), 1)
		s.ao[i] = math.Max(0.45, math.Min(1, 1-0.06*(mean-h)))
	}
	return s
}

func (s *Surface) vert(i int32) mathx.Vec3 { return s.td.Cells[i].Scale(s.td.Heights[i]) }

// point is the refined surface at barycentric (a, b, c) of triangle f.
func (s *Surface) point(f int, a, b, c float64) (mathx.Vec3, weights, float64) {
	t := s.td.Triangles
	i, j, k := t[f], t[f+1], t[f+2]
	p0, p1, p2 := s.vert(i), s.vert(j), s.vert(k)
	p := p0.Scale(a).Add(p1.Scale(b)).Add(p2.Scale(c))
	up := p.Norm()
	pull := func(v, n mathx.Vec3) mathx.Vec3 { return p.Sub(n.Scale(p.Sub(v).Dot(n))) }
	round := pull(p0, s.nrm[i]).Scale(a).Add(pull(p1, s.nrm[j]).Scale(b)).Add(pull(p2, s.nrm[k]).Scale(c))
	var w weights
	for m := range w {
		w[m] = s.w[i][m]*a + s.w[j][m]*b + s.w[k][m]*c
	}
	lift := math.Max(-0.35, math.Min(0.35, 0.65*round.Sub(p).Dot(up)))
	lift += 0.2 * Fbm(up.Scale(s.td.Radius*0.11), 3)
	if w[2] > 0.05 {
		lift += w[2] * 0.9 * Fbm(up.Scale(s.td.Radius*0.23), 4)
	}
	return p.Add(up.Scale(math.Max(-groundSlack-w[2], math.Min(groundSlack+w[2], lift)))), w, s.ao[i]*a + s.ao[j]*b + s.ao[k]*c
}

func patchKey(c mathx.Vec3) int {
	ax, ay, az := math.Abs(c.X), math.Abs(c.Y), math.Abs(c.Z)
	face, u, v := 0, 0.0, 0.0
	switch {
	case ax >= ay && ax >= az:
		face, u, v = 0, c.Y/ax, c.Z/ax
		if c.X < 0 {
			face = 1
		}
	case ay >= az:
		face, u, v = 2, c.X/ay, c.Z/ay
		if c.Y < 0 {
			face = 3
		}
	default:
		face, u, v = 4, c.X/az, c.Y/az
		if c.Z < 0 {
			face = 5
		}
	}
	q := func(x float64) int { return max(0, min(3, int((x+1)*2))) }
	return face*16 + q(u)*4 + q(v)
}

// Build returns the ground patches (each sim triangle cut k x k) and the
// water patches.
func (s *Surface) Build(k int) (land, water []Patch) {
	t := s.td.Triangles
	nf := len(t) / 3
	type vert struct {
		p, n  mathx.Vec3
		w     weights
		ao    float64
		cell  int32
		depth float64
	}
	per := (k + 1) * (k + 2) / 2
	vs := make([]vert, nf*per)
	parallel(nf, func(f int) {
		o := f * per
		for i := 0; i <= k; i++ {
			for j := 0; i+j <= k; j++ {
				b, c := float64(i)/float64(k), float64(j)/float64(k)
				a := 1 - b - c
				p, w, ao := s.point(3*f, a, b, c)
				cell := t[3*f]
				if b > a && b >= c {
					cell = t[3*f+1]
				} else if c > a {
					cell = t[3*f+2]
				}
				vs[o] = vert{p: p, w: w, ao: ao, cell: cell, depth: s.td.SeaLevel - p.Len()}
				o++
			}
		}
	})
	at := func(i, j int) int { return i*(k+1) - i*(i-1)/2 + j } // row i, column j of the grid above
	var small [][3]int
	for i := range k {
		for j := 0; i+j < k; j++ {
			small = append(small, [3]int{at(i, j), at(i+1, j), at(i, j+1)})
			if i+j+1 < k {
				small = append(small, [3]int{at(i+1, j), at(i+1, j+1), at(i, j+1)})
			}
		}
	}
	// Join the triangles' shared edges so normals run smoothly across them.
	type key [3]int32
	ids := make(map[key]int32, nf*k*k/2+2)
	id := make([]int32, len(vs))
	var sum []mathx.Vec3
	for i := range vs {
		d := vs[i].p
		kk := key{int32(math.Round(d.X * 200)), int32(math.Round(d.Y * 200)), int32(math.Round(d.Z * 200))}
		x, ok := ids[kk]
		if !ok {
			x = int32(len(sum))
			ids[kk] = x
			sum = append(sum, mathx.Vec3{})
		}
		id[i] = x
	}
	for f := range nf {
		o := f * per
		for _, q := range small {
			a, b, c := vs[o+q[0]].p, vs[o+q[1]].p, vs[o+q[2]].p
			n := b.Sub(a).Cross(c.Sub(a))
			if n.Dot(a) < 0 {
				n = n.Scale(-1)
			}
			for _, x := range q {
				sum[id[o+x]] = sum[id[o+x]].Add(n)
			}
		}
	}
	for i := range vs {
		vs[i].n = sum[id[i]].Norm()
	}

	type part struct{ p *Patch }
	// Neighboring triangles do not share vertices: each needs its own weights
	// for the tile borders to be drawn from.
	bary := make([][2]float32, 0, per)
	for i := 0; i <= k; i++ {
		for j := 0; i+j <= k; j++ {
			bary = append(bary, [2]float32{float32(i) / float32(k), float32(j) / float32(k)})
		}
	}
	local := make([]int32, per)
	emit := func(parts map[int]*part, out *[]*Patch, f int, sea bool) {
		var mid mathx.Vec3
		for q := range 3 {
			mid = mid.Add(s.td.Cells[t[3*f+q]])
		}
		pk := patchKey(mid)
		pt := parts[pk]
		if pt == nil || len(pt.p.Cell)+per > 65000 {
			pt = &part{p: &Patch{}}
			parts[pk] = pt
			*out = append(*out, pt.p)
		}
		p := pt.p
		o := f * per
		clear(local)
		add := func(x int) uint16 {
			v := &vs[o+x]
			if local[x] > 0 {
				return uint16(local[x] - 1)
			}
			i := uint16(len(p.Cell))
			local[x] = int32(i) + 1
			pos, nrm, aux := v.p, v.n, float32(v.ao)
			if sea {
				nrm = v.p.Norm()
				pos, aux = nrm.Scale(s.td.SeaLevel), float32(v.depth)
			}
			p.Pos = append(p.Pos, float32(pos.X), float32(pos.Y), float32(pos.Z))
			p.Nrm = append(p.Nrm, float32(nrm.X), float32(nrm.Y), float32(nrm.Z))
			p.Mix = append(p.Mix, b8(v.w[1]), b8(v.w[2]), b8(v.w[3]), b8(v.w[4]))
			p.Aux = append(p.Aux, aux, 1)
			p.Cell = append(p.Cell, v.cell)
			p.Bary = append(p.Bary, bary[x][0], bary[x][1])
			return i
		}
		for _, q := range small {
			a, b, c := add(q[0]), add(q[1]), add(q[2])
			pa, pb, pc := vs[o+q[0]].p, vs[o+q[1]].p, vs[o+q[2]].p
			if pb.Sub(pa).Cross(pc.Sub(pa)).Dot(pa) < 0 {
				b, c = c, b
			}
			p.Idx = append(p.Idx, a, b, c)
		}
	}
	lp, wp := map[int]*part{}, map[int]*part{}
	var lo, wo []*Patch
	for f := range nf {
		emit(lp, &lo, f, false)
		for x := range per {
			if vs[f*per+x].depth > 0 {
				emit(wp, &wo, f, true)
				break
			}
		}
	}
	bound := func(in []*Patch) []Patch {
		var out []Patch
		for _, p := range in {
			var c mathx.Vec3
			n := len(p.Cell)
			for i := range n {
				c = c.Add(V(float64(p.Pos[3*i]), float64(p.Pos[3*i+1]), float64(p.Pos[3*i+2])))
			}
			p.Center = c.Scale(1 / float64(n))
			for i := range n {
				p.Radius = math.Max(p.Radius, V(float64(p.Pos[3*i]), float64(p.Pos[3*i+1]), float64(p.Pos[3*i+2])).Dist(p.Center))
			}
			out = append(out, *p)
		}
		return out
	}
	return bound(lo), bound(wo)
}

// Scatter lists the rocks and grass within reach of the planet-local point
// at, the same ones every time. density scales the amount of grass. keep
// reports whether a spot is free (no building on it).
func (s *Surface) Scatter(at mathx.Vec3, reach, density float64, keep func(p mathx.Vec3) bool) []Spot {
	var out []Spot
	t := s.td.Triangles
	for f := 0; f < len(t); f += 3 {
		c := s.vert(t[f])
		d := c.Dist(at)
		if d > reach+12 {
			continue
		}
		area := s.vert(t[f+1]).Sub(c).Cross(s.vert(t[f+2]).Sub(c)).Len() / 2
		n := int(area * 1.5 * density)
		for i := range n + 2 {
			h := func(k int) float64 { return Hash3(int32(f), int32(i), int32(k)) }
			b, e := h(1), h(2)
			if b+e > 1 {
				b, e = 1-b, 1-e
			}
			p, w, _ := s.point(f, 1-b-e, b, e)
			if p.Len() < s.td.SeaLevel+0.35 {
				continue
			}
			sp := Spot{Pos: p, Up: p.Norm(), Turn: h(3) * 2 * math.Pi, Variant: int(h(4) * 97)}
			if i >= n { // a couple of tries per triangle for a rock
				if h(5) > 0.10+0.5*w[1]+0.45*w[2] {
					continue
				}
				sp.Kind = SpotRock
				q := h(6)
				sp.Size = 0.25 + 0.5*q + 1.7*math.Pow(q, 9)*(0.4+w[2]+w[1])
			} else {
				dist := p.Dist(at)
				if dist > reach {
					continue
				}
				// Grass gathers in drifts and thins out at the edge of its reach.
				clump := 0.5 + 0.5*Fbm(p.Scale(0.045), 3)
				g := w[0] + 0.25*w[1]
				if g*(0.25+1.3*clump)*(1-math.Pow(dist/reach, 3)) < h(7) {
					continue
				}
				sp.Size = (0.4 + 0.6*h(6)) * (0.5 + 0.9*clump)
			}
			if keep == nil || keep(p) {
				out = append(out, sp)
			}
		}
	}
	return out
}
