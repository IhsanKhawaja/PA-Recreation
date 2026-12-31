package lookgen

import (
	"math"
	"testing"
)

// launched is what goes up on a rocket.
var launched = []string{"orbital_fighter", "orbital_laser", "orbital_lander", "orbital_transport", "orbital_probe", "orbital_radar", "fab_orbital"}

// A kit unfolds to the model it was made from, is much smaller packed, and moves without jumps.
func TestKitsUnfold(t *testing.T) {
	for _, id := range launched {
		for _, lod := range []int{LOD1, LOD2} {
			m, k := All[id](lod), Packed(All[id], lod)
			if len(k.Pieces) < 4 {
				t.Errorf("%s: %d pieces", id, len(k.Pieces))
			}
			tris := 0
			wide := func(share float64) (r float64) {
				for i, at := range k.Pose(nil, share) {
					for _, v := range k.Pieces[i].Mesh.V {
						p := at.at(v.P)
						r = math.Max(r, math.Hypot(p.X, p.Z))
					}
				}
				return r
			}
			for i := range k.Pieces {
				tris += k.Pieces[i].Mesh.Tris()
			}
			if tris < m.Tris() || tris > m.Tris()*2 {
				t.Errorf("%s: %d triangles in pieces, %d in the model", id, tris, m.Tris())
			}
			full := 0.0
			for g := range m.Groups {
				for _, v := range m.Groups[g].V {
					full = math.Max(full, math.Hypot(v.P.X, v.P.Z))
				}
			}
			if got := wide(1); math.Abs(got-full) > 0.02 {
				t.Errorf("%s: %.2f wide unfolded, the model %.2f", id, got, full)
			}
			t.Logf("%s lod %d: %d pieces, packed %.2f wide %.2f tall, model %.2f", id, lod, len(k.Pieces), k.Wide, k.Tall, full)
			if k.Wide > 0.85 {
				t.Errorf("%s: packed %.2f wide", id, k.Wide)
			}
			var last []Xf
			for s := range 201 {
				now := k.Pose(nil, float64(s)/200)
				for i := range last {
					for _, v := range k.Pieces[i].Mesh.V[:min(1, len(k.Pieces[i].Mesh.V))] {
						if d := now[i].at(v.P).Dist(last[i].at(v.P)); d > 0.12 {
							t.Fatalf("%s: piece %d jumps %.2f at %d", id, i, d, s)
						}
					}
				}
				last = now
			}
		}
	}
}
