package lookgen

import (
	"container/heap"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Simplify returns a lighter copy of m: corners are pulled onto neighboring
// corners, cheapest first, as long as the surface moves no more than tol
// (model units). Colors, wear, blocked sky and hard edges come along. It is
// Garland and Heckbert's quadric method, with corners only ever moving onto
// existing ones.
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
		c    [3]int32 // corners now
		v    [3]Vert  // what they look like
		n    mathx.Vec3
		dead bool
	}
	tris := make([]tri, 0, len(m.I)/3)
	uses := make([][]int32, len(at)) // corner -> triangles
	q := make([]quadric, len(at))
	normal := func(t *tri) mathx.Vec3 { return at[t.c[1]].Sub(at[t.c[0]]).Cross(at[t.c[2]].Sub(at[t.c[0]])) }
	type edge struct{ a, b int32 }
	sides := map[edge]int{}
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
			q[t.c[k]].plane(t.n, -t.n.Dot(at[t.c[0]]), area)
			sides[edge{t.c[k], t.c[(k+1)%3]}]++
		}
	}
	// An open edge must stay where it is: planes through it, square to its face.
	for i := range tris {
		t := &tris[i]
		for k := range 3 {
			a, b := t.c[k], t.c[(k+1)%3]
			if sides[edge{b, a}] == 0 {
				d := at[b].Sub(at[a])
				n := d.Cross(t.n).Norm()
				for _, c := range [2]int32{a, b} {
					q[c].plane(n, -n.Dot(at[a]), d.LenSq()*4)
				}
			}
		}
	}

	ages := make([]int32, len(at))
	var h collapses
	limit := tol * tol
	offer := func(a, b int32) {
		sum := q[a]
		sum.add(&q[b])
		if cost := sum.at(at[b]); cost <= limit {
			// Between equals the short way first, which keeps triangles round.
			h = append(h, collapse{cost + 1e-7*at[a].Sub(at[b]).LenSq(), a, b, ages[a] + ages[b]})
		}
	}
	for e := range sides {
		if e.a < e.b || sides[edge{e.b, e.a}] == 0 {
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
		// No face may turn over or away.
		ok := true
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
			if l := n.Len(); l < 1e-14 || n.Dot(t.n) < 0.7*l {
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
			if n := normal(t); n.Len() > 0 {
				t.n = n.Norm()
			}
			uses[b] = append(uses[b], i)
		}
		uses[a] = nil
		uses[b] = slices.DeleteFunc(uses[b], func(i int32) bool { return tris[i].dead })
		q[b].add(&q[a])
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
			if v.N.Dot(t.n) < 0.5 {
				v.N = t.n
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
