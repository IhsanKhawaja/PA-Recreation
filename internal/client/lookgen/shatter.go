package lookgen

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What a planet comes apart into when a Worldbreaker has done its work: a few dozen
// shards, each a piece of the ground as it is drawn with the rock under it, that together
// fill the ball exactly. Their edges follow the ground's own triangles, so they are ragged.

// Shards is how many a planet breaks into, and cracks into how many smaller parts the
// ground splits first.
const (
	Shards = 30
	cracks = 110
)

// Rough is a plain colored mesh, small enough for 16-bit indexes. Heat is 0 at the
// surface and 1 at the core; for a crack it is how far a vertex is across it, 0..1.
// Wide is how wide a crack gets, 0..1.
type Rough struct {
	Pos, Nrm []float32
	Col      []uint8
	UV       []float32 // heat, wide
	Idx      []uint16
}

// Shard is one piece.
type Shard struct {
	Top  []Patch // its ground, for the ground shader
	Flat []Rough // the same in plain colors, for Classic
	Rock []Rough // its broken sides
	At   mathx.Vec3
	Size float64 // from At to its farthest corner
}

func (r *Rough) add(p, n mathx.Vec3, c [3]uint8, heat, wide float64) uint16 {
	r.Pos = append(r.Pos, float32(p.X), float32(p.Y), float32(p.Z))
	r.Nrm = append(r.Nrm, float32(n.X), float32(n.Y), float32(n.Z))
	r.Col = append(r.Col, c[0], c[1], c[2], 255)
	r.UV = append(r.UV, float32(heat), float32(wide))
	return uint16(len(r.Pos)/3 - 1)
}

// room is the last of list, or a new one if that can't take n more vertices.
func room(list *[]Rough, n int) *Rough {
	if k := len(*list); k == 0 || len((*list)[k-1].Pos)/3+n > 65000 {
		*list = append(*list, Rough{})
	}
	return &(*list)[len(*list)-1]
}

// face adds the flat polygon pts, a fan from its first point, seen from the side n points to.
func (r *Rough) face(n mathx.Vec3, col [3]uint8, pts []mathx.Vec3, heat []float64) {
	f := pts[1].Sub(pts[0]).Cross(pts[2].Sub(pts[0]))
	flip := f.Dot(n) < 0
	if flip {
		f = f.Scale(-1)
	}
	if f.LenSq() < 1e-12 {
		return
	}
	f = f.Norm()
	first := uint16(0)
	for i, p := range pts {
		if k := r.add(p, f, col, heat[i], 0); i == 0 {
			first = k
		}
	}
	for i := 1; i+1 < len(pts); i++ {
		a, b := first+uint16(i), first+uint16(i+1)
		if flip {
			a, b = b, a
		}
		r.Idx = append(r.Idx, first, a, b)
	}
}

// partition gives every sim triangle one of n parts, each around a point of its own.
// The points are spread evenly and then shaken, and the borders between them wander.
func (s *Surface) partition(n int, salt int32) []int {
	at := make([]mathx.Vec3, n)
	more := make([]float64, n)
	for i := range at {
		y := 1 - 2*(float64(i)+0.5)/float64(n)
		sn, cs := math.Sincos(float64(i) * math.Pi * (3 - math.Sqrt(5)))
		r := math.Sqrt(1 - y*y)
		h := func(k int32) float64 { return Hash3(int32(i), salt, k) - 0.5 }
		at[i] = V(r*cs, y, r*sn).Add(V(h(1), h(2), h(3)).Scale(2.2 / math.Sqrt(float64(n)))).Norm()
		more[i] = h(4) * 0.5 / float64(n)
	}
	out := make([]int, len(s.td.Triangles)/3)
	t := s.td.Triangles
	parallel(len(out), func(f int) {
		d := s.td.Cells[t[3*f]].Add(s.td.Cells[t[3*f+1]]).Add(s.td.Cells[t[3*f+2]]).Norm()
		q := d.Scale(4).Add(s.off)
		d = d.Add(V(Fbm(q, 3), Fbm(q.Add(V(31, 7, 3)), 3), Fbm(q.Add(V(5, 17, 47)), 3)).Scale(1.6 / math.Sqrt(float64(n)))).Norm()
		best, near := 0, math.Inf(1)
		for i, a := range at {
			if l := a.Sub(d).LenSq() + more[i]; l < near {
				best, near = i, l
			}
		}
		out[f] = best
	})
	return out
}

// rim is one straight piece of the border of a part, seen from inside.
type rim struct {
	f    int // the sim triangle on this side
	a, b mathx.Vec3
	out  mathx.Vec3 // away from f, along the ground
}

// rims lists the borders of part, on both sides, cut as the drawn ground is.
func (s *Surface) rims(part []int, step int) []rim {
	t, k := s.td.Triangles, s.k
	type edge [2]int32
	key := func(a, b int32) edge { return edge{min(a, b), max(a, b)} }
	beside := make(map[edge][2]int32, len(t)/2)
	for f := range len(t) / 3 {
		for e := range 3 {
			x := key(t[3*f+e], t[3*f+(e+1)%3])
			if v, ok := beside[x]; ok {
				beside[x] = [2]int32{v[0], int32(f)}
			} else {
				beside[x] = [2]int32{int32(f), -1}
			}
		}
	}
	var out []rim
	for f := range len(t) / 3 {
		o := f * s.per
		for e := range 3 {
			v := beside[key(t[3*f+e], t[3*f+(e+1)%3])]
			g := v[0]
			if g == int32(f) {
				g = v[1]
			}
			if g < 0 || part[g] == part[f] {
				continue
			}
			far := s.pts[o+[3]int{s.at(0, k), s.at(0, 0), s.at(k, 0)}[e]] // the corner across
			on := func(x int) mathx.Vec3 {
				return s.pts[o+[3]int{s.at(x, 0), s.at(k-x, x), s.at(0, k-x)}[e]]
			}
			for x := 0; x < k; x += step {
				a, b := on(x), on(x+step)
				up := a.Norm()
				l := b.Sub(a).Norm()
				w := a.Sub(far).ProjectOnPlane(up)
				w = w.Sub(l.Scale(w.Dot(l))).Norm()
				out = append(out, rim{f, a, b, w})
			}
		}
	}
	return out
}

// stride is how many of the ground's cuts a shard takes at once: it is seen from further away.
func (s *Surface) stride() int {
	if s.k%2 == 0 {
		return s.k / 2
	}
	if s.k%3 == 0 {
		return s.k / 3
	}
	return 1
}

// Shatter breaks the ground into shards. Build must have run. flat asks for plain colors.
func (s *Surface) Shatter(flat bool) []Shard {
	part := s.partition(Shards, 77)
	step := s.stride()
	out := make([]Shard, Shards)
	lists := make([][]int, Shards)
	for f, p := range part {
		lists[p] = append(lists[p], f)
	}
	parallel(Shards, func(i int) { s.lid(&out[i], lists[i], step, flat) })
	edges := make([][]rim, Shards)
	for _, r := range s.rims(part, step) {
		edges[part[r.f]] = append(edges[part[r.f]], r)
	}
	parallel(Shards, func(i int) { s.sides(&out[i], edges[i]) })
	kept := out[:0]
	for _, x := range out {
		if len(x.Rock) > 0 {
			kept = append(kept, x)
		}
	}
	return kept
}

// lid fills in the ground of a shard made of the sim triangles in list.
func (s *Surface) lid(x *Shard, list []int, step int, flat bool) {
	m := s.k / step
	at := func(i, j int) int { return s.at(i*step, j*step) }
	var use []int
	id := map[int]uint16{}
	for i := 0; i <= m; i++ {
		for j := 0; i+j <= m; j++ {
			id[at(i, j)] = uint16(len(use))
			use = append(use, at(i, j))
		}
	}
	var small [][3]int
	for i := range m {
		for j := 0; i+j < m; j++ {
			small = append(small, [3]int{at(i, j), at(i+1, j), at(i, j+1)})
			if i+j+1 < m {
				small = append(small, [3]int{at(i+1, j), at(i+1, j+1), at(i, j+1)})
			}
		}
	}
	var mid mathx.Vec3
	for _, f := range list {
		o := f * s.per
		mid = mid.Add(s.pts[o])
		var p *Patch
		var r *Rough
		var base uint16
		if flat {
			r = room(&x.Flat, len(use))
			base = uint16(len(r.Pos) / 3)
		} else {
			if n := len(x.Top); n == 0 || len(x.Top[n-1].Pos)/3+len(use) > 65000 {
				x.Top = append(x.Top, Patch{})
			}
			p = &x.Top[len(x.Top)-1]
			base = uint16(len(p.Pos) / 3)
		}
		for _, u := range use {
			q, n, w, cl := s.pts[o+u], s.nrm[o+u], &s.mat[o+u], &s.clim[o+u]
			if flat {
				b, c := s.corner(u)
				col := s.MapColor(int32(f), [3]float64{1 - b - c, b, c})
				r.add(q, n, [3]uint8{uint8(col.X), uint8(col.Y), uint8(col.Z)}, 0, 0)
				continue
			}
			p.Pos = append(p.Pos, float32(q.X), float32(q.Y), float32(q.Z))
			p.Nrm = append(p.Nrm, float32(n.X), float32(n.Y), float32(n.Z))
			p.Mix = append(p.Mix, b8(w[1]), b8(w[2]), b8(w[3]), b8(w[4]))
			p.Aux = append(p.Aux, float32(s.open[o+u]), 1)
			p.Clime = append(p.Clime, float32(cl.Temp), float32(cl.Wet), float32(cl.Ash), float32(cl.Wood))
		}
		for _, q := range small {
			a, b, c := q[0], q[1], q[2]
			if s.pts[o+b].Sub(s.pts[o+a]).Cross(s.pts[o+c].Sub(s.pts[o+a])).Dot(s.pts[o+a]) < 0 {
				b, c = c, b
			}
			if flat {
				r.Idx = append(r.Idx, base+id[a], base+id[b], base+id[c])
			} else {
				p.Idx = append(p.Idx, base+id[a], base+id[b], base+id[c])
			}
		}
	}
	if len(list) > 0 {
		x.At = mid.Scale(1 / float64(len(list)))
	}
	for _, f := range list {
		x.Size = math.Max(x.Size, s.pts[f*s.per].Dist(x.At)+s.gap)
	}
}

// corner is where vertex u of a sim triangle is in it: its second and third weight.
func (s *Surface) corner(u int) (b, c float64) {
	for i := 0; i <= s.k; i++ {
		if j := u - s.at(i, 0); j >= 0 && i+j <= s.k {
			return float64(i) / float64(s.k), float64(j) / float64(s.k)
		}
	}
	return 0, 0
}

// strata are the rock's layers from the soil down, for each kind of planet.
func strata(k protocol.PlanetKind) [][3]uint8 {
	switch k {
	case protocol.KindMoon:
		return [][3]uint8{{112, 110, 108}, {92, 90, 90}, {74, 72, 74}, {58, 56, 58}, {44, 40, 42}}
	case protocol.KindMetal:
		return [][3]uint8{{96, 104, 112}, {54, 60, 68}, {84, 90, 98}, {46, 50, 58}, {40, 40, 46}}
	case protocol.KindVolcano:
		return [][3]uint8{{62, 54, 52}, {48, 42, 42}, {56, 44, 40}, {42, 34, 32}, {36, 28, 26}}
	}
	return [][3]uint8{{104, 78, 54}, {128, 104, 78}, {96, 80, 66}, {74, 62, 56}, {52, 42, 40}}
}

// sides hangs the rock under a shard: walls down from its border that lean in to a blunt
// point near the core.
func (s *Surface) sides(x *Shard, edges []rim) {
	if len(edges) == 0 {
		return
	}
	R := s.td.Radius
	axis := x.At.Norm()
	depth := [...]float64{1, 0.965, 0.89, 0.77, 0.6}
	lean := [...]float64{0, 0.02, 0.09, 0.24, 0.5}
	const tip = 0.4
	col := strata(s.kind)
	// Shared corners of two edges are the same point, so they get the same place at every depth.
	at := func(p mathx.Vec3, l int) mathx.Vec3 {
		if l == 0 {
			return p
		}
		r := p.Len() - (1-depth[l])*R
		d := p.Norm()
		q := d.Lerp(axis, lean[l]).Norm()
		n := d.Scale(9).Add(s.off).Add(V(float64(l)*3.7, 0, float64(l)))
		return q.Scale(r).Add(V(Noise(n), Noise(n.Add(V(19, 3, 5))), Noise(n.Add(V(7, 23, 11)))).Scale(R * (0.016 + 0.022*float64(l))))
	}
	heat := func(l int) float64 { return (1 - depth[l]) / (1 - tip) }
	end := axis.Scale(tip * R)
	for i, e := range edges {
		for l := range len(depth) - 1 {
			r := room(&x.Rock, 8)
			r.face(e.out, col[l], []mathx.Vec3{at(e.a, l), at(e.b, l), at(e.b, l+1), at(e.a, l+1)}, []float64{heat(l), heat(l), heat(l + 1), heat(l + 1)})
		}
		l := len(depth) - 1
		k := 0.8 + 0.4*Hash3(int32(i), 3, 9)
		c := col[l]
		for j := range c {
			c[j] = uint8(math.Min(255, float64(c[j])*k))
		}
		r := room(&x.Rock, 4)
		r.face(e.out.Sub(axis.Scale(0.6)), c, []mathx.Vec3{at(e.a, l), at(e.b, l), end}, []float64{heat(l), heat(l), 1})
	}
}

// Cracks are the lines along which the ground splits before it goes: wide ones between the
// shards, and finer ones inside them. A vertex's normal is the way it moves as they open.
func (s *Surface) Cracks() []Rough {
	step := s.stride()
	var out []Rough
	add := func(part []int, wide float64) {
		for _, e := range s.rims(part, step) {
			r := room(&out, 4)
			on := func(p mathx.Vec3) mathx.Vec3 { return p.Norm().Scale(math.Max(p.Len(), s.td.SeaLevel) + 0.9) }
			a, b, in := on(e.a), on(e.b), e.out.Scale(-1)
			white := [3]uint8{255, 255, 255}
			i := r.add(a, mathx.Vec3{}, white, 0, wide)
			r.add(b, mathx.Vec3{}, white, 0, wide)
			r.add(b, in, white, 1, wide)
			r.add(a, in, white, 1, wide)
			if b.Sub(a).Cross(in).Dot(a) > 0 {
				r.Idx = append(r.Idx, i, i+1, i+2, i, i+2, i+3)
			} else {
				r.Idx = append(r.Idx, i, i+2, i+1, i, i+3, i+2)
			}
		}
	}
	add(s.partition(Shards, 77), 1)
	add(s.partition(cracks, 5), 0.3)
	return out
}
