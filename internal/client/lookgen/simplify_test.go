package lookgen

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// spots is a grid over places, to ask how far the nearest is.
type spots struct {
	cell float64
	in   map[[3]int][]mathx.Vec3
}

func (s *spots) key(p mathx.Vec3) [3]int {
	return [3]int{int(math.Floor(p.X / s.cell)), int(math.Floor(p.Y / s.cell)), int(math.Floor(p.Z / s.cell))}
}

func (s *spots) near(p mathx.Vec3, r float64) bool {
	k := s.key(p)
	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			for z := -1; z <= 1; z++ {
				for _, q := range s.in[[3]int{k[0] + x, k[1] + y, k[2] + z}] {
					if q.Dist(p) <= r {
						return true
					}
				}
			}
		}
	}
	return false
}

// covered scatters points of paint mat over m's faces, no further than step
// apart.
func covered(m *Mesh, step float64) map[Mat]*spots {
	out := map[Mat]*spots{}
	for i := 0; i < len(m.I); i += 3 {
		a, b, c := m.V[m.I[i]], m.V[m.I[i+1]], m.V[m.I[i+2]]
		s := out[a.Mat]
		if s == nil {
			s = &spots{cell: 4 * step, in: map[[3]int][]mathx.Vec3{}}
			out[a.Mat] = s
		}
		n := int(math.Ceil(max(a.P.Dist(b.P), b.P.Dist(c.P), c.P.Dist(a.P)) / step))
		for u := 0; u <= n; u++ {
			for v := 0; u+v <= n; v++ {
				p := a.P.Add(b.P.Sub(a.P).Scale(float64(u) / float64(n))).Add(c.P.Sub(a.P).Scale(float64(v) / float64(n)))
				s.in[s.key(p)] = append(s.in[s.key(p)], p)
			}
		}
	}
	return out
}

// A thinned model is lighter, can still be lit, and comes out the same every
// time; every corner of the full one still has the same paint close by, so no
// part, stripe or outline has gone or moved.
func TestSimplify(t *testing.T) {
	names := make([]string, 0, len(All))
	for name := range All {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := All[name](LOD1)
			last := m.Tris()
			for _, tol := range []float64{0.010, 0.016} {
				s, again := Simplify(m, tol), Simplify(m, tol)
				if s.Tris() > last || s.Tris() > m.Tris()*3/4 {
					t.Errorf("%d triangles at %.3f, hardly lighter than %d", s.Tris(), tol, last)
				}
				last = s.Tris()
				off, corners := 0, 0
				for g := range s.Groups {
					a, b := &m.Groups[g], &s.Groups[g]
					if !slices.Equal(b.I, again.Groups[g].I) || !slices.Equal(b.V, again.Groups[g].V) {
						t.Fatal("another try gave another model")
					}
					for _, v := range b.V {
						if math.Abs(v.N.Len()-1) > 1e-3 || v.AO < 0 || v.AO > 1 {
							t.Fatalf("bad vertex %+v", v)
						}
					}
					has := covered(b, tol)
					for _, v := range a.V {
						corners++
						if h := has[v.Mat]; h == nil || !h.near(v.P, 3*tol) {
							off++
						}
					}
				}
				t.Logf("%d -> %d at %.3f, %d of %d corners off", m.Tris(), s.Tris(), tol, off, corners)
				if off*500 > corners {
					t.Errorf("%d of %d corners have lost their paint at %.3f", off, corners, tol)
				}
			}
		})
	}
}
