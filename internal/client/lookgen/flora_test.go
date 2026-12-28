package lookgen

import (
	"math"
	"testing"
)

// Every plant stands on the ground, is about a unit tall, has sound normals
// and gets lighter with distance.
func TestFlora(t *testing.T) {
	for sp := range NumSpecies {
		for v := range FloraVariants {
			last := math.MaxInt
			for lod := range NumLODs {
				m := Flora(sp, v, lod)
				lo, hi := math.Inf(1), math.Inf(-1)
				for _, x := range m.V {
					if math.IsNaN(x.P.X+x.P.Y+x.P.Z) || math.Abs(x.N.Len()-1) > 1e-3 || x.AO < 0 || x.AO > 1 {
						t.Fatalf("species %d.%d LOD%d: bad vertex %+v", sp, v, lod, x)
					}
					lo, hi = math.Min(lo, x.P.Y), math.Max(hi, x.P.Y)
				}
				t.Logf("species %d.%d LOD%d: %d triangles, %.2f to %.2f", sp, v, lod, m.Tris(), lo, hi)
				if hi < 0.35 || hi > 1.45 || lo > 0.35 {
					t.Errorf("species %d.%d LOD%d stands from %.2f to %.2f", sp, v, lod, lo, hi)
				}
				if m.Tris() >= last {
					t.Errorf("species %d.%d LOD%d is not lighter", sp, v, lod)
				}
				last = m.Tris()
			}
		}
	}
}
