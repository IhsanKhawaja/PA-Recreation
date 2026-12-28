package lookgen

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A thinned model is lighter, can still be lit, keeps its colors, has the
// same corners as the one it came from (only fewer), and comes out the same
// every time. (That faces keep their side is TestModels' rule too.)
func TestSimplify(t *testing.T) {
	for name, f := range All {
		m := f(LOD1)
		last := m.Tris()
		for _, tol := range []float64{0.006, 0.013} {
			s, again := Simplify(m, tol), Simplify(m, tol)
			t.Logf("%s: %d -> %d at %.3f", name, m.Tris(), s.Tris(), tol)
			if s.Tris() >= last {
				t.Errorf("%s: %d triangles at %.3f, no lighter than %d", name, s.Tris(), tol, last)
			}
			last = s.Tris()
			for g := range s.Groups {
				a, b := &m.Groups[g], &s.Groups[g]
				if !slices.Equal(b.I, again.Groups[g].I) || !slices.Equal(b.V, again.Groups[g].V) {
					t.Fatalf("%s: another try gave another model", name)
				}
				if (len(a.I) == 0) != (len(b.I) == 0) {
					t.Errorf("%s: part %d is gone", name, g)
				}
				places, paints := map[mathx.Vec3]bool{}, map[Mat]bool{}
				for _, v := range a.V {
					places[v.P], paints[v.Mat] = true, true
				}
				for _, v := range b.V {
					if !places[v.P] || !paints[v.Mat] || math.Abs(v.N.Len()-1) > 1e-3 || v.AO < 0 || v.AO > 1 {
						t.Fatalf("%s: bad vertex %+v", name, v)
					}
				}
				for i := 0; i < len(b.I); i += 3 {
					p, q, r := b.V[b.I[i]], b.V[b.I[i+1]], b.V[b.I[i+2]]
					if q.P.Sub(p.P).Cross(r.P.Sub(p.P)).Dot(p.N.Add(q.N).Add(r.N)) < 0 {
						t.Fatalf("%s: inside-out triangle", name)
					}
				}
				// Its outline stays: the box around every part.
				for _, d := range []mathx.Vec3{V(1, 0, 0), V(-1, 0, 0), V(0, 1, 0), V(0, -1, 0), V(0, 0, 1), V(0, 0, -1)} {
					far := func(m *Mesh) float64 {
						x := math.Inf(-1)
						for _, i := range m.I {
							x = max(x, m.V[i].P.Dot(d))
						}
						return x
					}
					if x, y := far(a), far(b); len(a.I) > 0 && x-y > 6*tol {
						t.Errorf("%s: part %d lost %.3f on one side at %.3f", name, g, x-y, tol)
					}
				}
			}
		}
	}
}
