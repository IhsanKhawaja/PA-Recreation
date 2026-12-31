package sim

import (
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A spot is free exactly if no taken one is too close, however many are looked through.
func TestSpotsFree(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	const body = 500.0
	around := func(far float64) mathx.Vec3 {
		return mathx.V3(1, far*(rnd.Float64()-0.5), far*(rnd.Float64()-0.5)).Norm()
	}
	for _, n := range []int{0, 10, fewSpots + 1, 3000} {
		taken := make([]spotTaken, n)
		for i := range taken {
			taken[i] = spotTaken{around(0.6), []float64{1.7, 2.5, 4, 30}[min(rnd.IntN(40), 3)^3]}
			if i%50 == 0 {
				taken[i].r = 30
			}
		}
		for _, r := range []float64{1.7, 2.5, 9} {
			s, open := newSpots(taken, r, body), 0
			for range 3000 {
				dir, want := around(0.8), true
				for _, o := range taken {
					want = want && dir.Dot(o.at) <= mathx.Cos((o.r+r)/body)
				}
				if s.free(dir) != want {
					t.Fatalf("%d taken, radius %v: free is %v", n, r, !want)
				}
				if want {
					open++
				}
			}
			if open == 0 || open == 3000 && n > 0 {
				t.Errorf("%d taken, radius %v: %d of 3000 are free", n, r, open)
			}
		}
	}
}
