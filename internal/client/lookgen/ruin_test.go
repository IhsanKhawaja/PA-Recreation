package lookgen

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestRuin(t *testing.T) {
	box := func(m *Model) (lo, hi mathx.Vec3, tris int, up float64) {
		lo, hi = mathx.V3(9, 9, 9), mathx.V3(-9, -9, -9)
		for g := range Belt + 1 {
			b := &m.Groups[g]
			tris += b.Tris()
			for i := 0; i < len(b.I); i += 3 {
				p, q, r := b.V[b.I[i]].P, b.V[b.I[i+1]].P, b.V[b.I[i+2]].P
				n := q.Sub(p).Cross(r.Sub(p))
				if n.Dot(b.V[b.I[i]].N) < -1e-9 {
					t.Fatal("a face looks away from its normal")
				}
				up += math.Max(0, n.Y) / 2
				for _, x := range []mathx.Vec3{p, q, r} {
					lo = mathx.V3(min(lo.X, x.X), min(lo.Y, x.Y), min(lo.Z, x.Z))
					hi = mathx.V3(max(hi.X, x.X), max(hi.Y, x.Y), max(hi.Z, x.Z))
				}
			}
		}
		return lo, hi, tris, up
	}
	for name, make := range All {
		m := make(LOD2)
		r := Ruin(m)
		lo, hi, tris, _ := box(m)
		rlo, rhi, few, up := box(r)
		if few < 12 || few > tris*3/4 {
			t.Errorf("%s: %d triangles of %d", name, few, tris)
		}
		if d := max(lo.Sub(rlo).Len(), hi.Sub(rhi).Len()); d > 1.5*ruinCell {
			t.Errorf("%s: the outline is off by %.2f", name, d)
		}
		if foot := (rhi.X - rlo.X) * (rhi.Z - rlo.Z); up < foot/5 {
			t.Errorf("%s: seen from above it is full of holes: %.2f of %.2f", name, up, foot)
		}
		if again := Ruin(m); len(again.Groups[Body].V) != len(r.Groups[Body].V) || again.Groups[Body].V[0] != r.Groups[Body].V[0] {
			t.Errorf("%s: another shape each time", name)
		}
	}
}
