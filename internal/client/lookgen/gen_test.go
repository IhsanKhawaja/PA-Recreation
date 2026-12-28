package lookgen

import (
	"math"
	"testing"
	"time"
)

// Every model must be closed enough to light: unit normals, no NaN, faces
// wound outward, and each detail level lighter than the one before.
func TestModels(t *testing.T) {
	for name, f := range All {
		last := math.MaxInt
		for lod := range NumLODs {
			start := time.Now()
			m := f(lod)
			took := time.Since(start)
			nv := 0
			for g := range m.Groups {
				ms := &m.Groups[g]
				nv += len(ms.V)
				for _, v := range ms.V {
					if math.Abs(v.N.Len()-1) > 1e-3 || math.IsNaN(v.P.X+v.P.Y+v.P.Z) || v.AO < 0 || v.AO > 1 {
						t.Fatalf("%s LOD%d: bad vertex %+v", name, lod, v)
					}
				}
				for i := 0; i < len(ms.I); i += 3 {
					a, b, c := ms.V[ms.I[i]], ms.V[ms.I[i+1]], ms.V[ms.I[i+2]]
					if b.P.Sub(a.P).Cross(c.P.Sub(a.P)).Dot(a.N.Add(b.N).Add(c.N)) < 0 {
						t.Fatalf("%s LOD%d: inside-out triangle", name, lod)
					}
				}
			}
			t.Logf("%s LOD%d: %d triangles, %d vertices, %v", name, lod, m.Tris(), nv, took)
			if m.Tris() >= last {
				t.Errorf("%s LOD%d is not lighter than LOD%d", name, lod, lod-1)
			}
			last = m.Tris()
		}
	}
}

// The textures must tile: the step across the seam is no bigger than steps
// inside the texture.
func TestTexturesTile(t *testing.T) {
	const n = 256
	start := time.Now()
	g := NewGround(n)
	all := map[string][]byte{"detail": Detail(n), "waves": Waves(n), "grass": g.Albedo[Grass], "dirt": g.Albedo[Dirt], "stone": g.Albedo[Stone], "sand": g.Albedo[Sand]}
	t.Logf("%d px textures in %v", n, time.Since(start))
	for name, px := range all {
		step := func(x int) (s float64) {
			for y := range n {
				for c := range 3 {
					s += math.Abs(float64(px[4*(y*n+x)+c]) - float64(px[4*(y*n+(x+1)%n)+c]))
				}
			}
			return s
		}
		inside := 0.0
		for x := 0; x < n-1; x++ {
			inside = math.Max(inside, step(x))
		}
		if seam := step(n - 1); seam > inside*1.2 {
			t.Errorf("%s: seam step %.0f, largest inside %.0f", name, seam, inside)
		}
	}
}

// A tank (0.4 across its radius, in the gate's units) goes through the
// teleporter without touching it.
func TestTeleporterIsOpen(t *testing.T) {
	for lod := range NumLODs {
		for _, v := range Teleporter(lod).Groups[Body].V {
			if math.Abs(v.P.X) < 0.5 && v.P.Y > 0.08 && v.P.Y < 0.6 {
				t.Fatalf("LOD%d: something in the way at %v", lod, v.P)
			}
		}
	}
}
