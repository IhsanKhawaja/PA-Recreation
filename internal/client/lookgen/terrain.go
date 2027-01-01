package lookgen

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Terrain is the drawn ground of the detailed look. The sim's ground is a
// coarse mesh whose cells also decide where units may go, so straight-sided
// coasts and stair-stepped cliffs come with it. This is a smooth surface
// through the same heights instead: every coast and cliff stays within about
// half a cell of where the sim has it, but bends freely. The client lifts
// everything it draws onto it (hextiles.go), so units still stand on it.
// Each vertex carries material weights and the climate; the shader mixes
// textures and tints from those.

// Patch is one chunk of terrain or water, small enough for 16-bit indexes.
// Every sim triangle has Per vertices of its own in it, in one run.
type Patch struct {
	Pos, Nrm []float32
	Mix      []uint8      // per vertex: dirt, stone, sand, snow (grass is the rest)
	Aux      []float32    // per vertex: terrain: open sky 0..1, visibility; water: depth, visibility
	Clime    []float32    // per vertex: temperature, moisture, ash, woods, each 0..1
	Tri      []int32      // per run of vertices: the sim triangle it lies in, for fog
	Bary     [][2]float32 // the same for every run: weights of the triangle's second and third corner
	Idx      []uint16
	Center   mathx.Vec3
	Radius   float64
}

// Spot is one clump of grass or a pebble.
type Spot struct {
	Pos, Up mathx.Vec3
	Turn    float64
	Size    float64
	Kind    int // SpotGrass or SpotRock
	Variant int
	Clime   Clime
}

// Spot kinds.
const (
	SpotGrass = iota
	SpotRock
)

// Ground weights: grass, dirt, stone, sand, snow.
type weights [5]float64

// to moves share k of the weights to material m.
func (w *weights) to(m int, k float64) {
	for i := range w {
		w[i] *= 1 - k
	}
	w[m] += k
}

// DeckSize is about how wide the square decks of a metal planet are, as the sim
// has them (sim/planet/shape.go).
const DeckSize = 70.0

const ringCells = 19 // a cell, its neighbors and theirs

// Surface is the refined ground of one body.
type Surface struct {
	td    protocol.TerrainData
	loc   *geo.Locator
	kind  protocol.PlanetKind
	k     int     // cuts per sim triangle edge
	gap   float64 // distance between cells
	top   float64 // highest ground
	off   mathx.Vec3
	warm  float64
	ring  [][ringCells]int32
	ao    []float64
	mid   []float64 // per cell beside a cliff: the height halfway up it
	edge  []float64 // 1 for those cells
	metal []bool
	per   int
	pts   []mathx.Vec3 // per sim triangle: its per drawn vertices
	nrm   []mathx.Vec3
	clim  []Clime
	mat   []weights
	open  []float64

	pits []pit // of an asteroid (asteroid.go)

	plated []bool // per sim triangle: a platform is over part of it (plates.go)
}

// NewSurface prepares td, cut k times along every edge. Platforms aren't in it
// until Raise.
func NewSurface(td protocol.TerrainData, loc *geo.Locator, k int) *Surface {
	td = natural(td)
	n := len(td.Cells)
	s := &Surface{td: td, loc: loc, kind: td.Look.Kind, k: k, ao: make([]float64, n), mid: make([]float64, n), edge: make([]float64, n), ring: make([][ringCells]int32, n), metal: make([]bool, n)}
	for _, c := range td.MetalSpots {
		s.metal[c] = true
	}
	s.gap = td.Radius * math.Sqrt(4*math.Pi/float64(n)*2/math.Sqrt(3))
	seed := 0.0
	for i, h := range td.Heights {
		s.top = math.Max(s.top, h)
		if i < 64 {
			seed += h * float64(i%7+1)
		}
	}
	x := int32(math.Float64bits(seed) >> 20)
	s.off = V(Hash3(x, 1, 2)*90, Hash3(x, 3, 4)*90, Hash3(x, 5, 6)*90)
	s.warm = (Hash3(x, 7, 8) - 0.5) * 0.16
	step := 0.014 * td.Radius // half a terrace (sim/planet/cliffs.go)
	for i := range td.Cells {
		c := int32(i)
		r := s.ring[i][:0]
		r = append(r, c)
		r = append(r, td.Neighbors[i]...)
		for _, nb := range td.Neighbors[i] {
			for _, q := range td.Neighbors[nb] {
				if len(r) < ringCells && !slices.Contains(r, q) {
					r = append(r, q)
				}
			}
		}
		for len(r) < ringCells { // by the 12 five-sided cells
			r = append(r, -1)
		}
		mean, mids, cnt := 0.0, 0.0, 0.0
		for _, nb := range td.Neighbors[i] {
			mean += td.Heights[nb]
			if d := td.Heights[nb] - td.Heights[i]; td.Cliff != nil && math.Abs(d) > step && !td.Water[i] && !td.Water[nb] && (d > 0 && td.Cliff[nb] || d < 0 && td.Cliff[i]) {
				mids += (td.Heights[nb] + td.Heights[i]) / 2
				cnt++
			}
		}
		if cnt > 0 {
			s.mid[i], s.edge[i] = mids/cnt, 1
		}
		mean /= math.Max(float64(len(td.Neighbors[i])), 1)
		s.ao[i] = math.Max(0.5, math.Min(1, 1-0.045*(mean-td.Heights[i])))
	}
	if IsAsteroid(&s.td) {
		s.pits = asteroidPits(x, td.Radius)
	}
	s.bake()
	return s
}

// ground is the shape of the land: its radius along d, how much sky it sees,
// how far inland it is (0 at the shore, 1 half a cell in; negative at sea),
// and how much it is levelled for a metal deposit, 0..1.
// near is a cell close to d.
func (s *Surface) ground(d mathx.Vec3, near int32) (h, sky, inland, pad float64) {
	R := s.td.Radius
	// Look a little to the side of d, by smooth noise: straight runs wander.
	q := d.Scale(R / 46).Add(s.off)
	w := V(Fbm(q, 3), Fbm(q.Add(V(31.4, 7.7, 2.9)), 3), Fbm(q.Add(V(-11.3, 19.1, 43.7)), 3))
	if s.kind == protocol.KindMetal { // built straight
		w = mathx.Vec3{}
	}
	p := d.Add(w.ProjectOnPlane(d).Scale(0.42 * s.gap / R)).Norm()
	c := s.loc.NearestFrom(p, near)
	reach := 1.7 * s.gap / R
	var sum, all, land, mid, edge float64
	var ws, hs [ringCells]float64
	for i, x := range s.ring[c] {
		if x < 0 {
			break
		}
		t := 1 - s.td.Cells[x].Sub(p).LenSq()/(reach*reach)
		if t <= 0 {
			continue
		}
		t *= t
		ws[i], hs[i] = t, s.td.Heights[x]
		sum += t
		all += t * hs[i]
		sky += t * s.ao[x]
		if !s.td.Water[x] {
			land += t
		}
		if s.edge[x] > 0 {
			mid += t * s.mid[x]
			edge += t
		}
	}
	h = all / sum
	sky /= sum
	if edge > 0 { // by a cliff: a flat top, a flat foot and a steep face between
		mid /= edge
		var up, upW, lo, loW float64
		for i, t := range ws {
			if t == 0 {
				continue
			}
			m := sstep(mid-2.5, mid+2.5, hs[i])
			up += t * m * hs[i]
			upW += t * m
			lo += t * (1 - m) * hs[i]
			loW += t * (1 - m)
		}
		if upW > 1e-9 && loW > 1e-9 {
			f := upW / (upW + loW)
			if s.kind != protocol.KindMetal {
				f += 0.16 * Fbm(d.Scale(R/9).Add(s.off), 3)
			}
			// The face stands on the cliff's own cells, where nothing on land
			// goes, not on the ground at its foot.
			g := lo/loW + (up/upW-lo/loW)*sstep(0.46, 0.76, f)
			h += (g - h) * math.Min(1, 3*edge/sum) * s.sheer(s.ring[c], ws, hs, mid)
		}
	}
	// The shore runs where land and sea cells weigh the same.
	inland = 2*land/sum - 1
	for _, x := range s.ring[s.loc.NearestFrom(d, near)] { // level ground under a metal deposit, for an extractor
		if x >= 0 && s.metal[x] {
			far := math.Min(15, 1.1*s.gap) // no further than ring reaches from anywhere
			k := sstep(far, far*0.5, s.td.Cells[x].Dist(d)*R)
			h += (s.td.Heights[x] - h) * k
			pad = math.Max(pad, k)
		}
	}
	sea := s.td.SeaLevel
	if a := math.Abs(inland); a < 1 {
		by := sea + inland*4.5
		h = by + (h-by)*sstep(0.25, 1, a)
	}
	if inland > 0 {
		h = math.Max(h, sea+0.9*math.Min(inland, 0.5))
	} else {
		h = math.Min(h, sea+0.9*math.Max(inland, -0.5))
	}
	return h, sky, inland, pad
}

// sheer is how much of the way up past height mid around a point is cliff,
// 0..1: a ramp climbs in small steps and must stay one.
func (s *Surface) sheer(ring [ringCells]int32, ws, hs [ringCells]float64, mid float64) float64 {
	cliff, all := 0.0, 0.0
	for i, x := range ring {
		if x < 0 || ws[i] == 0 {
			continue
		}
		for j := i + 1; j < ringCells; j++ {
			y := ring[j]
			if y < 0 || ws[j] == 0 || (hs[i]-mid)*(hs[j]-mid) > 0 || !slices.Contains(s.td.Neighbors[x], y) {
				continue
			}
			w := ws[i] * ws[j]
			all += w
			if hi := max(hs[i], hs[j]); hi-min(hs[i], hs[j]) > 0.014*s.td.Radius && (s.td.Cliff[x] && hs[i] == hi || s.td.Cliff[y] && hs[j] == hi) {
				cliff += w
			}
		}
	}
	if all == 0 {
		return 1
	}
	return sstep(0.35, 0.9, cliff/all)
}

// relief is the small-scale shape added on top of ground.
func (s *Surface) relief(d mathx.Vec3, h, inland float64, cl Clime, w *weights) float64 {
	R := s.td.Radius
	calm := sstep(0.15, 0.9, math.Abs(inland))
	if s.kind == protocol.KindMetal {
		return 0
	}
	r := 0.55 * Fbm(d.Scale(R/24).Add(s.off), 3)
	if w[2] > 0.05 {
		r += w[2] * 0.9 * Fbm(d.Scale(R/5), 3)
	}
	if dune := w[3] * cl.desert(); dune > 0.05 && inland > 0 {
		x := d.Scale(R / 30).Add(s.off)
		v := x.X*1.7 + x.Z*0.8 + 1.4*Noise(x.Scale(0.8))
		v -= math.Floor(v) // long gentle backs, short steep fronts
		r += dune * 1.5 * (sstep(0, 0.72, v) - sstep(0.72, 1, v) - 0.4)
	}
	return r * calm
}

// bake shapes every drawn vertex.
func (s *Surface) bake() {
	k, t := s.k, s.td.Triangles
	nf := len(t) / 3
	s.per = (k + 1) * (k + 2) / 2
	n := nf * s.per
	s.pts, s.nrm, s.clim, s.mat, s.open = make([]mathx.Vec3, n), make([]mathx.Vec3, n), make([]Clime, n), make([]weights, n), make([]float64, n)
	parallel(nf, func(f int) {
		o := f * s.per
		c := s.td.Cells
		for i := 0; i <= k; i++ {
			for j := 0; i+j <= k; j++ {
				b, g := float64(i)/float64(k), float64(j)/float64(k)
				d := c[t[3*f]].Scale(1 - b - g).Add(c[t[3*f+1]].Scale(b)).Add(c[t[3*f+2]].Scale(g)).Norm()
				h, sky, inland, pad := s.ground(d, t[3*f])
				cl := s.climate(d, h, inland)
				w := s.cover(d, h, inland, cl)
				h += s.relief(d, h, inland, cl, &w) * (1 - pad)
				if s.pits != nil {
					deep, _, _ := s.pitted(d)
					h += deep * (1 - pad)
				}
				s.pts[o], s.clim[o], s.mat[o], s.open[o] = d.Scale(h), cl, w, sky
				o++
			}
		}
	})
}

// At is the drawn ground in sim triangle f at weights (a, b, c) of its
// corners: a point on the small flat triangle there, and that triangle's normal.
func (s *Surface) At(f int32, dir mathx.Vec3, w [3]float64) (p, n mathx.Vec3) {
	k := float64(s.k)
	b, c := mathx.Clamp(w[1], 0, 1)*k, mathx.Clamp(w[2], 0, 1)*k
	i, j := min(int(b), s.k-1), min(int(c), s.k-1)
	if i+j >= s.k { // on the far edge
		if i > 0 {
			i--
		} else {
			j--
		}
	}
	o := int(f) * s.per
	x, y, z := s.at(i, j), s.at(i+1, j), s.at(i, j+1)
	if b-float64(i)+c-float64(j) > 1 && i+j+2 <= s.k {
		x, y, z = s.at(i+1, j), s.at(i+1, j+1), s.at(i, j+1)
	}
	pa := s.pts[o+x]
	n = s.pts[o+y].Sub(pa).Cross(s.pts[o+z].Sub(pa)).Norm()
	if n.Dot(pa) < 0 {
		n = n.Scale(-1)
	}
	return dir.Scale(n.Dot(pa) / math.Max(n.Dot(dir), 0.05)), n
}

// Range is the lowest and highest drawn ground.
func (s *Surface) Range() (lo, hi float64) {
	lo = math.Inf(1)
	for _, p := range s.pts {
		l := p.Len()
		lo, hi = math.Min(lo, l), math.Max(hi, l)
	}
	return lo, hi
}

// at is the index of row i, column j of a triangle's vertices.
func (s *Surface) at(i, j int) int { return i*(s.k+1) - i*(i-1)/2 + j }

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

// Build returns the ground patches and the water patches.
func (s *Surface) Build() (land, water []Patch) {
	t, k := s.td.Triangles, s.k
	nf := len(t) / 3
	per := s.per
	var small [][3]int
	for i := range k {
		for j := 0; i+j < k; j++ {
			small = append(small, [3]int{s.at(i, j), s.at(i+1, j), s.at(i, j+1)})
			if i+j+1 < k {
				small = append(small, [3]int{s.at(i+1, j), s.at(i+1, j+1), s.at(i, j+1)})
			}
		}
	}
	// Join the triangles' shared edges so normals run smoothly across them.
	type key [3]int32
	ids := make(map[key]int32, nf*k*k/2+2)
	id := make([]int32, len(s.pts))
	var sum []mathx.Vec3
	for i, d := range s.pts {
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
			a, b, c := s.pts[o+q[0]], s.pts[o+q[1]], s.pts[o+q[2]]
			n := b.Sub(a).Cross(c.Sub(a))
			if n.Dot(a) < 0 {
				n = n.Scale(-1)
			}
			for _, x := range q {
				sum[id[o+x]] = sum[id[o+x]].Add(n)
			}
		}
	}
	for i := range id {
		s.nrm[i] = sum[id[i]].Norm()
	}

	type part struct{ p *Patch }
	bary := make([][2]float32, 0, per)
	for i := 0; i <= k; i++ {
		for j := 0; i+j <= k; j++ {
			bary = append(bary, [2]float32{float32(i) / float32(k), float32(j) / float32(k)})
		}
	}
	emit := func(parts map[int]*part, out *[]*Patch, f int, sea bool) {
		var mid mathx.Vec3
		for q := range 3 {
			mid = mid.Add(s.td.Cells[t[3*f+q]])
		}
		pk := patchKey(mid)
		pt := parts[pk]
		if pt == nil || len(pt.p.Pos)/3+per > 65000 {
			pt = &part{p: &Patch{Bary: bary}}
			parts[pk] = pt
			*out = append(*out, pt.p)
		}
		p := pt.p
		o := f * per
		base := uint16(len(p.Pos) / 3)
		p.Tri = append(p.Tri, int32(f))
		for x := o; x < o+per; x++ {
			pos, nrm, aux, w, cl := s.pts[x], s.nrm[x], float32(s.open[x]), &s.mat[x], &s.clim[x]
			if sea {
				nrm = pos.Norm()
				aux = float32(s.td.SeaLevel - pos.Len())
				pos = nrm.Scale(s.td.SeaLevel)
			}
			p.Pos = append(p.Pos, float32(pos.X), float32(pos.Y), float32(pos.Z))
			p.Nrm = append(p.Nrm, float32(nrm.X), float32(nrm.Y), float32(nrm.Z))
			p.Mix = append(p.Mix, b8(w[1]), b8(w[2]), b8(w[3]), b8(w[4]))
			p.Aux = append(p.Aux, aux, 1)
			p.Clime = append(p.Clime, float32(cl.Temp), float32(cl.Wet), float32(cl.Ash), float32(cl.Wood))
		}
		for _, q := range small {
			a, b, c := q[0], q[1], q[2]
			pa, pb, pc := s.pts[o+a], s.pts[o+b], s.pts[o+c]
			if pb.Sub(pa).Cross(pc.Sub(pa)).Dot(pa) < 0 {
				b, c = c, b
			}
			p.Idx = append(p.Idx, base+uint16(a), base+uint16(b), base+uint16(c))
		}
	}
	lp, wp := map[int]*part{}, map[int]*part{}
	var lo, wo []*Patch
	for f := range nf {
		emit(lp, &lo, f, false)
		for x := range per {
			if s.pts[f*per+x].Len() < s.td.SeaLevel {
				emit(wp, &wo, f, true)
				break
			}
		}
	}
	bound := func(in []*Patch) []Patch {
		var out []Patch
		for _, p := range in {
			var c mathx.Vec3
			n := len(p.Pos) / 3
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

// spot is a point of sim triangle f at weights (a, b, c), with the material
// and climate there.
func (s *Surface) spot(f int, a, b, c float64) (mathx.Vec3, mathx.Vec3, weights, Clime) {
	t, d := s.td.Triangles, s.td.Cells
	dir := d[t[3*f]].Scale(a).Add(d[t[3*f+1]].Scale(b)).Add(d[t[3*f+2]].Scale(c)).Norm()
	p, n := s.At(int32(f), dir, [3]float64{a, b, c})
	x := f*s.per + s.at(int(b*float64(s.k)), int(c*float64(s.k))) // the nearest vertex does for the rest
	return p, n, s.mat[x], s.clim[x]
}

// spotAt is spot at the i-th random point of f.
func (s *Surface) spotAt(f, i int) (mathx.Vec3, mathx.Vec3, weights, Clime) {
	a, b, c := inTri(f, i)
	return s.spot(f, a, b, c)
}

// inTri is the i-th random point of triangle f, as weights.
func inTri(f, i int) (float64, float64, float64) {
	b, c := Hash3(int32(f), int32(i), 1), Hash3(int32(f), int32(i), 2)
	if b+c > 1 {
		b, c = 1-b, 1-c
	}
	return 1 - b - c, b, c
}

// Under is the three cells around p and how near p is to each, adding up to 1.
func (s *Surface) Under(p mathx.Vec3) (cells [3]int32, w [3]float64) {
	t, w := s.loc.Triangle(p.Norm())
	return [3]int32(s.td.Triangles[3*t : 3*t+3]), w
}

// Scatter lists the grass and pebbles within reach of the planet-local point
// at, the same ones every time. density scales the amount of grass. keep
// reports whether a spot is free (no building on it).
func (s *Surface) Scatter(at mathx.Vec3, reach, density float64, keep func(p mathx.Vec3) bool) []Spot {
	var out []Spot
	t := s.td.Triangles
	for f := range len(t) / 3 {
		if s.plated != nil && s.plated[f] {
			continue
		}
		c := s.pts[f*s.per]
		d := c.Dist(at)
		if d > reach+s.gap {
			continue
		}
		area := s.gap * s.gap * 0.433
		n := int(area * 1.5 * density)
		for i := range n + 2 {
			h := func(k int) float64 { return Hash3(int32(f), int32(i), int32(k)) }
			p, _, w, cl := s.spotAt(f, i)
			if p.Len() < s.td.SeaLevel+0.35 {
				continue
			}
			sp := Spot{Pos: p, Up: p.Norm(), Turn: h(3) * 2 * math.Pi, Variant: int(h(4) * 97), Clime: cl}
			if i >= n { // a couple of tries per triangle for a pebble
				if h(5) > 0.06+0.4*w[1]+0.4*w[2]+0.12*w[3] {
					continue
				}
				sp.Kind = SpotRock
				sp.Size = 0.22 + 0.5*h(6)
			} else {
				dist := p.Dist(at)
				if dist > reach {
					continue
				}
				// Grass gathers in drifts and thins out at the edge of its reach.
				clump := 0.5 + 0.5*Fbm(p.Scale(0.045), 3)
				g := math.Max(0, w[0]+0.25*w[1]-0.2)/0.8 + 0.015*w[3]*cl.desert()
				if g*(1-cl.Ash)*(1-w[4])*(0.25+1.3*clump)*(1-math.Pow(dist/reach, 3)) < h(7) {
					continue
				}
				sp.Size = (0.4 + 0.6*h(6)) * (0.5 + 0.9*clump) * cl.grassHeight()
			}
			if keep == nil || keep(p) {
				out = append(out, sp)
			}
		}
	}
	return out
}
