package lookgen

import (
	"math"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The shards of a planet together have all of its ground, none of it twice, and rock
// under every bit of their borders.
func TestShatter(t *testing.T) {
	s, _ := testBody(t, 1, 2)
	area := func(pos []float32, idx []uint16) (sum float64) {
		at := func(i uint16) mathx.Vec3 {
			return V(float64(pos[3*i]), float64(pos[3*i+1]), float64(pos[3*i+2]))
		}
		for i := 0; i < len(idx); i += 3 {
			a, b, c := at(idx[i]), at(idx[i+1]), at(idx[i+2])
			n := b.Sub(a).Cross(c.Sub(a))
			if n.Dot(a) < -1e-3*n.Len()*a.Len() {
				t.Fatal("ground seen from below")
			}
			sum += n.Len() / 2
		}
		return sum
	}
	land, _ := s.Build()
	whole := 0.0
	for i := range land {
		whole += area(land[i].Pos, land[i].Idx)
	}
	for _, flat := range []bool{false, true} {
		start := time.Now()
		shards := s.Shatter(flat)
		t.Logf("%d shards in %v", len(shards), time.Since(start))
		if len(shards) < Shards*3/4 {
			t.Errorf("only %d shards", len(shards))
		}
		sum, rock := 0.0, 0
		for _, x := range shards {
			for i := range x.Top {
				sum += area(x.Top[i].Pos, x.Top[i].Idx)
			}
			for i := range x.Flat {
				sum += area(x.Flat[i].Pos, x.Flat[i].Idx)
			}
			for _, r := range x.Rock {
				rock += len(r.Idx) / 3
				for i, v := range r.Pos {
					if v != v || math.Abs(float64(r.Nrm[i])) > 1.001 {
						t.Fatal("a bad vertex")
					}
				}
			}
			if x.Size <= 0 || x.Size > 1.3*s.td.Radius {
				t.Errorf("a shard %.0f across on a planet of %.0f", x.Size, s.td.Radius)
			}
		}
		if math.Abs(sum/whole-1) > 0.06 { // cut coarser, so a little less
			t.Errorf("flat %v: the shards have %.3f of the ground", flat, sum/whole)
		}
		t.Logf("%d triangles of rock", rock)
	}
	start := time.Now()
	n := 0
	for _, r := range s.Cracks() {
		n += len(r.Idx) / 3
	}
	if t.Logf("%d triangles of cracks in %v", n, time.Since(start)); n == 0 {
		t.Error("no cracks")
	}
}
