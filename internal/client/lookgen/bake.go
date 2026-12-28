package lookgen

import (
	"math"
	"runtime"
	"sort"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Ambient occlusion baking: for every vertex, how much of the sky above it is
// blocked by the rest of the model or by the ground. A small bounding volume
// hierarchy keeps it to a fraction of a second per model.

type tri3 struct{ a, e1, e2, c mathx.Vec3 }

type bvhNode struct {
	lo, hi      mathx.Vec3
	left, right int32
	from, n     int32
}

type bvh struct {
	t     []tri3
	nodes []bvhNode
}

func vmin(a, b mathx.Vec3) mathx.Vec3 {
	return V(math.Min(a.X, b.X), math.Min(a.Y, b.Y), math.Min(a.Z, b.Z))
}
func vmax(a, b mathx.Vec3) mathx.Vec3 {
	return V(math.Max(a.X, b.X), math.Max(a.Y, b.Y), math.Max(a.Z, b.Z))
}

func newBVH(meshes []*Mesh) *bvh {
	h := &bvh{}
	for _, m := range meshes {
		for i := 0; i+2 < len(m.I); i += 3 {
			a, b, c := m.V[m.I[i]].P, m.V[m.I[i+1]].P, m.V[m.I[i+2]].P
			h.t = append(h.t, tri3{a, b.Sub(a), c.Sub(a), a.Add(b).Add(c).Scale(1.0 / 3)})
		}
	}
	h.build(0, int32(len(h.t)))
	return h
}

func (h *bvh) build(from, n int32) int32 {
	lo, hi := V(math.Inf(1), math.Inf(1), math.Inf(1)), V(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	clo, chi := lo, hi
	for _, t := range h.t[from : from+n] {
		b, c := t.a.Add(t.e1), t.a.Add(t.e2)
		lo, hi = vmin(lo, vmin(t.a, vmin(b, c))), vmax(hi, vmax(t.a, vmax(b, c)))
		clo, chi = vmin(clo, t.c), vmax(chi, t.c)
	}
	id := int32(len(h.nodes))
	h.nodes = append(h.nodes, bvhNode{lo: lo, hi: hi, from: from, n: n})
	if n <= 4 {
		return id
	}
	d := chi.Sub(clo)
	key := func(v mathx.Vec3) float64 { return v.X }
	if d.Y > d.X && d.Y >= d.Z {
		key = func(v mathx.Vec3) float64 { return v.Y }
	} else if d.Z > d.X {
		key = func(v mathx.Vec3) float64 { return v.Z }
	}
	s := h.t[from : from+n]
	sort.Slice(s, func(i, j int) bool { return key(s[i].c) < key(s[j].c) })
	half := n / 2
	l := h.build(from, half)
	r := h.build(from+half, n-half)
	h.nodes[id].left, h.nodes[id].right, h.nodes[id].n = l, r, 0
	return id
}

// hit is the distance to the nearest triangle along d within maxT, or maxT.
func (h *bvh) hit(o, d mathx.Vec3, maxT float64) float64 {
	inv := V(1/d.X, 1/d.Y, 1/d.Z)
	var stack [64]int32
	sp := 1
	for sp > 0 {
		sp--
		n := &h.nodes[stack[sp]]
		t0, t1 := 0.0, maxT
		slab := func(lo, hi, o, i float64) {
			a, b := (lo-o)*i, (hi-o)*i
			if a > b {
				a, b = b, a
			}
			if a > t0 {
				t0 = a
			}
			if b < t1 {
				t1 = b
			}
		}
		slab(n.lo.X, n.hi.X, o.X, inv.X)
		slab(n.lo.Y, n.hi.Y, o.Y, inv.Y)
		slab(n.lo.Z, n.hi.Z, o.Z, inv.Z)
		if t0 > t1 {
			continue
		}
		if n.n == 0 {
			stack[sp], stack[sp+1] = n.left, n.right
			sp += 2
			continue
		}
		for i := n.from; i < n.from+n.n; i++ {
			t := &h.t[i]
			p := d.Cross(t.e2)
			det := t.e1.Dot(p)
			if math.Abs(det) < 1e-14 {
				continue
			}
			f := 1 / det
			s := o.Sub(t.a)
			u := f * s.Dot(p)
			if u < 0 || u > 1 {
				continue
			}
			q := s.Cross(t.e1)
			w := f * d.Dot(q)
			if w < 0 || u+w > 1 {
				continue
			}
			if x := f * t.e2.Dot(q); x > 1e-6 && x < maxT {
				maxT = x
			}
		}
	}
	return maxT
}

// parallel runs f(i) for i in [0, n) on every core.
func parallel(n int, f func(i int)) {
	w := runtime.NumCPU()
	var wg sync.WaitGroup
	for k := range w {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := k; i < n; i += w {
				f(i)
			}
		}()
	}
	wg.Wait()
}

// bakeAO fills the AO of every vertex of meshes, with occluders blocking, out
// to reach (model units). ground adds a floor at y = 0.
func bakeAO(meshes, occluders []*Mesh, rays int, reach float64, ground bool) {
	h := newBVH(occluders)
	golden := math.Pi * (3 - math.Sqrt(5))
	for _, m := range meshes {
		parallel(len(m.V), func(i int) {
			v := &m.V[i]
			n := v.N
			e1 := n.AnyPerp().Norm()
			e2 := n.Cross(e1)
			o := v.P.Add(n.Scale(0.004))
			spin := float64(i%16) * 0.39
			open := 0.0
			for k := range rays {
				// Cosine-weighted directions on a spiral.
				u := (float64(k) + 0.5) / float64(rays)
				r, a := math.Sqrt(u), golden*float64(k)+spin
				d := e1.Scale(r * math.Cos(a)).Add(e2.Scale(r * math.Sin(a))).Add(n.Scale(math.Sqrt(1 - u)))
				far := reach
				if ground && d.Y < -1e-6 {
					if t := math.Max(o.Y, 0) / -d.Y; t < far {
						far = t
					}
				}
				t := h.hit(o, d, far) / reach
				open += math.Min(1, t)
			}
			v.AO = float32(open / float64(rays))
		})
	}
}
