package vision

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

func TestCapIsTheDiscAroundTheUnit(t *testing.T) {
	ico := planet.NewIcosphere(5)
	const radius = 500.0
	st := NewStamper(ico.Verts, ico.Neighbors, radius)
	dir := mathx.V3(0.3, 0.8, -0.5).Norm()
	start := int32(0)
	for i, c := range ico.Verts {
		if c.Dot(dir) > ico.Verts[start].Dot(dir) {
			start = int32(i)
		}
	}
	for _, r := range []float64{60, 100, 260} {
		got := slices.Clone(st.Cap(start, dir, r))
		in := make([]bool, len(ico.Verts))
		for _, c := range got {
			if in[c] {
				t.Fatalf("r %v: cell %d twice", r, c)
			}
			in[c] = true
		}
		for c, v := range ico.Verts {
			d := v.Sub(dir).Len() * radius
			if d <= r-1 && !in[c] || d > r+1e-9 && in[c] && int32(c) != start {
				t.Errorf("r %v: cell %d at chord distance %.1f: in cap %v", r, c, d, in[c])
			}
		}
		if again := st.Cap(start, dir, r); !slices.Equal(got, again) {
			t.Errorf("r %v: second call differs", r)
		}
	}
	if c := st.Cap(start, dir, 0); len(c) != 1 || c[0] != start {
		t.Errorf("radius 0: want just the start cell, got %v", c)
	}
	if c := st.Cap(-1, dir, 100); len(c) != 0 {
		t.Errorf("invalid start: want nothing, got %d cells", len(c))
	}
}

// Union must give exactly the cells of all the caps, for spread-out units,
// packed armies and mixed radii, on every world size.
func TestUnionIsAllTheCaps(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 9))
	for _, freq := range []int{22, 45, 64, 80} {
		geod := planet.NewGeodesic(freq)
		loc := geo.NewLocator(geod.Verts, geod.Neighbors, nil)
		one, all := NewStamper(geod.Verts, geod.Neighbors, 500), NewStamper(geod.Verts, geod.Neighbors, 500)
		for round := range 60 {
			var eyes []Eye
			home := mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Norm()
			spread := []float64{0.02, 0.15, 0.5, 3}[round%4]
			for range 1 + rng.IntN(150) {
				d := home.Add(mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Scale(spread)).Norm()
				eyes = append(eyes, Eye{loc.Nearest(d), d, []float64{0, 5, 40, 98, 130, 260}[rng.IntN(6)]})
			}
			want := map[int32]bool{}
			for _, e := range eyes {
				for _, c := range one.Cap(e.Cell, e.Dir, e.R) {
					want[c] = true
				}
			}
			got := all.Union(eyes)
			seen := map[int32]bool{}
			for _, c := range got {
				if seen[c] || !want[c] {
					t.Fatalf("freq %d round %d: cell %d twice (%v) or not seen", freq, round, c, seen[c])
				}
				seen[c] = true
			}
			if len(seen) != len(want) {
				t.Fatalf("freq %d round %d: %d cells, want %d", freq, round, len(seen), len(want))
			}
		}
	}
	if got := NewStamper([]mathx.Vec3{{X: 1}}, [][]int32{nil}, 1).Union(nil); len(got) != 0 {
		t.Errorf("no eyes see %v", got)
	}
}
