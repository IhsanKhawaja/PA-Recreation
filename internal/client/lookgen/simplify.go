package lookgen

import (
	"container/heap"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Simplify returns a lighter copy of m: corners are pulled onto neighboring
// corners, cheapest first, as long as the surface moves no more than tol
// (model units). Colors, wear, blocked sky and hard edges come along, and the
// lines where one paint meets another stay in place as the surface does.
//
// Garland and Heckbert's quadrics give the order. They average, and a big face
// drowns out the thin wall beside it, so the limit goes by the planes
// themselves: a corner carries those of every corner it has taken in, and may
// not leave any of them by more than tol. Nor may a piece change its shape's
// kind: a thin ring stays a ring and a rod a rod. Only pieces smaller than
// three times tol go altogether, if they do not glow.
func Simplify(m *Model, tol float64) *Model {
	out := *m
	for g := range m.Groups {
		out.Groups[g] = simplifyMesh(&m.Groups[g], tol)
	}
	return &out
}

// quadric sums squared distances to planes: p'Ap + 2b'p + c.
type quadric struct{ xx, xy, xz, yy, yz, zz, bx, by, bz, c, w float64 }

func (q *quadric) plane(n mathx.Vec3, d, w float64) {
	q.xx += w * n.X * n.X
	q.xy += w * n.X * n.Y
	q.xz += w * n.X * n.Z
	q.yy += w * n.Y * n.Y
	q.yz += w * n.Y * n.Z
	q.zz += w * n.Z * n.Z
	q.bx += w * n.X * d
	q.by += w * n.Y * d
	q.bz += w * n.Z * d
	q.c += w * d * d
	q.w += w
}

func (q *quadric) add(o *quadric) {
	q.xx += o.xx
	q.xy += o.xy
	q.xz += o.xz
	q.yy += o.yy
	q.yz += o.yz
	q.zz += o.zz
	q.bx += o.bx
	q.by += o.by
	q.bz += o.bz
	q.c += o.c
	q.w += o.w
}

// at is the mean squared distance of p from the planes.
func (q *quadric) at(p mathx.Vec3) float64 {
	if q.w <= 0 {
		return 0
	}
	s := q.xx*p.X*p.X + q.yy*p.Y*p.Y + q.zz*p.Z*p.Z + 2*(q.xy*p.X*p.Y+q.xz*p.X*p.Z+q.yz*p.Y*p.Z) +
		2*(q.bx*p.X+q.by*p.Y+q.bz*p.Z) + q.c
	return max(s/q.w, 0)
}

// plane is a face's: n.p + d = 0.
type plane struct {
	n mathx.Vec3
	d float64
}

// within reports whether p is no more than tol from every plane.
func within(ps []plane, p mathx.Vec3, tol float64) bool {
	for i := range ps {
		if d := ps[i].n.Dot(p) + ps[i].d; d > tol || d < -tol {
			return false
		}
	}
	return true
}

// join adds b's planes to a, leaving out what a has already.
func join(a, b []plane) []plane {
next:
	for _, p := range b {
		for i := range a {
			if a[i].n.Dot(p.n) > 0.99999 && math.Abs(a[i].d-p.d) < 1e-4 {
				continue next
			}
		}
		a = append(a, p)
	}
	return a
}

type collapse struct {
	cost     float64
	from, to int32
	age      int32 // of from and to together when this was worked out
}

type collapses []collapse

func (h collapses) Len() int { return len(h) }
func (h collapses) Less(i, j int) bool {
	a, b := &h[i], &h[j]
	if a.cost != b.cost {
		return a.cost < b.cost
	}
	if a.from != b.from {
		return a.from < b.from
	}
	return a.to < b.to
}
func (h collapses) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *collapses) Push(x any)   { *h = append(*h, x.(collapse)) }
func (h *collapses) Pop() any     { x := (*h)[len(*h)-1]; *h = (*h)[:len(*h)-1]; return x }

func simplifyMesh(m *Mesh, tol float64) Mesh {
	if len(m.I) == 0 {
		return Mesh{}
	}
	// Corners: vertices at one place, whatever their normals and colors.
	spot := map[[3]float32]int32{}
	var at []mathx.Vec3
	corner := make([]int32, len(m.V))
	for i, v := range m.V {
		k := [3]float32{float32(v.P.X), float32(v.P.Y), float32(v.P.Z)}
		id, ok := spot[k]
		if !ok {
			id = int32(len(at))
			spot[k] = id
			at = append(at, v.P)
		}
		corner[i] = id
	}
	type tri struct {
		c    [3]int32   // corners now
		v    [3]Vert    // what they look like
		n    mathx.Vec3 // as it was made
		dead bool
	}
	tris := make([]tri, 0, len(m.I)/3)
	uses := make([][]int32, len(at)) // corner -> triangles
	q := make([]quadric, len(at))
	planes := make([][]plane, len(at))
	border := make([]bool, len(at)) // on an open edge or where paints meet
	hold := func(c int32, n, on mathx.Vec3, w float64) {
		d := -n.Dot(on)
		q[c].plane(n, d, w)
		planes[c] = join(planes[c], []plane{{n, d}})
	}
	normal := func(t *tri) mathx.Vec3 { return at[t.c[1]].Sub(at[t.c[0]]).Cross(at[t.c[2]].Sub(at[t.c[0]])) }
	type edge struct{ a, b int32 }
	sides := map[edge]Mat{} // the paint of the face on that side
	for i := 0; i < len(m.I); i += 3 {
		var t tri
		for k := range 3 {
			t.c[k], t.v[k] = corner[m.I[i+k]], m.V[m.I[i+k]]
		}
		if t.c[0] == t.c[1] || t.c[1] == t.c[2] || t.c[2] == t.c[0] {
			continue
		}
		n := normal(&t)
		area := n.Len()
		if area < 1e-14 {
			continue
		}
		t.n = n.Scale(1 / area)
		id := int32(len(tris))
		tris = append(tris, t)
		for k := range 3 {
			uses[t.c[k]] = append(uses[t.c[k]], id)
			hold(t.c[k], t.n, at[t.c[0]], area)
			sides[edge{t.c[k], t.c[(k+1)%3]}] = t.v[0].Mat
		}
	}
	// Pieces smaller than a pixel or so go, except lights: rows and rings of
	// little ones make up most of those.
	root := make([]int32, len(at))
	for i := range root {
		root[i] = int32(i)
	}
	var find func(i int32) int32
	find = func(i int32) int32 {
		if root[i] != i {
			root[i] = find(root[i])
		}
		return root[i]
	}
	for i := range tris {
		root[find(tris[i].c[1])] = find(tris[i].c[0])
		root[find(tris[i].c[2])] = find(tris[i].c[0])
	}
	lo, hi := slices.Clone(at), slices.Clone(at)
	for i, p := range at {
		r := find(int32(i))
		lo[r] = mathx.V3(min(lo[r].X, p.X), min(lo[r].Y, p.Y), min(lo[r].Z, p.Z))
		hi[r] = mathx.V3(max(hi[r].X, p.X), max(hi[r].Y, p.Y), max(hi[r].Z, p.Z))
	}
	for i := range tris {
		if r := find(tris[i].c[0]); hi[r].Sub(lo[r]).Len() < 3*tol && tris[i].v[0].Mat.Emit == 0 {
			tris[i].dead = true
		}
	}
	// Panels and rings lie a little proud of what they are on, and must not
	// sink into it: a piece's own limit is a third of its thickness, which is
	// twice its volume over its surface (for a slab; a rod gives its radius).
	// Lights are the easiest to miss, so they hardly change at all.
	volume, surface, lit := make([]float64, len(at)), make([]float64, len(at)), make([]bool, len(at))
	for i := range tris {
		t := &tris[i]
		r := find(t.c[0])
		n := normal(t)
		lit[r] = lit[r] || t.v[0].Mat.Emit > 0
		surface[r] += n.Len() / 2
		volume[r] += at[t.c[0]].Sub(lo[r]).Dot(n) / 6
	}
	limit := make([]float64, len(at))
	for i := range at {
		r := find(int32(i))
		limit[i] = tol
		if surface[r] > 0 {
			limit[i] = min(tol, 2*math.Abs(volume[r])/surface[r]/3)
		}
		if lit[r] {
			limit[i] = min(limit[i], 0.1*tol)
		}
	}
	// An open edge must stay where it is, and one where the paint changes:
	// planes through it, square to its face.
	for i := range tris {
		t := &tris[i]
		for k := range 3 {
			a, b := t.c[k], t.c[(k+1)%3]
			if other, ok := sides[edge{b, a}]; !ok || other != t.v[0].Mat {
				d := at[b].Sub(at[a])
				n := d.Cross(t.n).Norm()
				hold(a, n, at[a], d.LenSq()*4)
				hold(b, n, at[a], d.LenSq()*4)
				border[a], border[b] = true, true
			}
		}
	}

	ages := make([]int32, len(at))
	var h collapses
	offer := func(a, b int32) {
		sum := q[a]
		sum.add(&q[b])
		if cost := sum.at(at[b]); within(planes[a], at[b], limit[a]) {
			// Between equals the short way first, which keeps triangles round.
			h = append(h, collapse{cost + 1e-7*at[a].Sub(at[b]).LenSq(), a, b, ages[a] + ages[b]})
		}
	}
	for e := range sides {
		if _, both := sides[edge{e.b, e.a}]; e.a < e.b || !both {
			offer(e.a, e.b)
			offer(e.b, e.a)
		}
	}
	heap.Init(&h)
	var near []int32
	for h.Len() > 0 {
		c := heap.Pop(&h).(collapse)
		a, b := c.from, c.to
		if uses[a] == nil || uses[b] == nil || ages[a]+ages[b] != c.age {
			continue
		}
		// The two may only share the neighbors across the faces between them.
		// Another one means a hole or a tube closes here.
		var between, across [8]int32
		nb, na := 0, 0
		ok, line := true, false
		var paint Mat
		for _, i := range uses[a] {
			t := &tris[i]
			if t.dead {
				continue
			}
			if slices.Contains(t.c[:], b) {
				if nb == len(between) {
					ok = false
					break
				}
				for _, o := range t.c {
					if o != a && o != b {
						between[nb] = o
					}
				}
				line = nb > 0 && t.v[0].Mat != paint
				paint = t.v[0].Mat
				nb++
			}
		}
		for _, i := range uses[a] {
			for _, o := range tris[i].c {
				if !ok || tris[i].dead || o == a || o == b || slices.Contains(across[:na], o) {
					continue
				}
				if slices.ContainsFunc(uses[b], func(j int32) bool { return !tris[j].dead && slices.Contains(tris[j].c[:], o) }) {
					if ok = slices.Contains(between[:nb], o) && na < len(across); ok {
						across[na] = o
						na++
					}
				}
			}
		}
		if !ok || na != nb {
			continue
		}
		// A border's corners only move along it, or a stripe could close up.
		if border[a] && !line && nb != 1 {
			continue
		}
		// No face may turn over or away.
		for _, i := range uses[a] {
			t := &tris[i]
			if t.dead || slices.Contains(t.c[:], b) {
				continue
			}
			moved := *t
			for k := range 3 {
				if moved.c[k] == a {
					moved.c[k] = b
				}
			}
			n := normal(&moved)
			if l := n.Len(); l < 1e-14 || n.Dot(t.n) < 0.6*l {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		for _, i := range uses[a] {
			t := &tris[i]
			if t.dead {
				continue
			}
			if slices.Contains(t.c[:], b) {
				t.dead = true
				continue
			}
			for k := range 3 {
				if t.c[k] != a {
					continue
				}
				t.c[k] = b
				// Look like what is at b, where that has the same paint and
				// faces about the same way.
				best := 0.8
				old := t.v[k]
				for _, j := range uses[b] {
					o := &tris[j]
					for l := range 3 {
						if o.c[l] == b && o.v[l].Mat == old.Mat {
							if d := o.v[l].N.Dot(old.N); d > best {
								best, t.v[k] = d, o.v[l]
							}
						}
					}
				}
				t.v[k].P = at[b]
			}
			uses[b] = append(uses[b], i)
		}
		uses[a] = nil
		uses[b] = slices.DeleteFunc(uses[b], func(i int32) bool { return tris[i].dead })
		q[b].add(&q[a])
		planes[b], planes[a] = join(planes[b], planes[a]), nil
		ages[b]++
		near = near[:0]
		for _, i := range uses[b] {
			for _, o := range tris[i].c {
				if o != b && !slices.Contains(near, o) {
					near = append(near, o)
				}
			}
		}
		if len(near) == 0 {
			uses[b] = nil
		}
		from := len(h)
		for _, o := range near {
			offer(o, b)
			offer(b, o)
		}
		added := slices.Clone(h[from:])
		h = h[:from]
		for _, c := range added {
			heap.Push(&h, c)
		}
	}

	var out Mesh
	seen := map[Vert]uint32{}
	for i := range tris {
		t := &tris[i]
		if t.dead {
			continue
		}
		for k := range 3 {
			v := t.v[k]
			v.P = at[t.c[k]]
			// A face that ended up at an angle to its corner's normal would
			// shade wrong: take the face's own.
			if n := normal(t).Norm(); v.N.Dot(n) < 0.5 {
				v.N = n
			}
			id, ok := seen[v]
			if !ok {
				id = uint32(len(out.V))
				seen[v] = id
				out.V = append(out.V, v)
			}
			out.I = append(out.I, id)
		}
	}
	return out
}
