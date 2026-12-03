package geo_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

func randDir(r *rand.Rand) mathx.Vec3 {
	for {
		v := mathx.V3(r.Float64()*2-1, r.Float64()*2-1, r.Float64()*2-1)
		if l := v.Len(); l > 0.1 && l <= 1 {
			return v.Norm()
		}
	}
}

func bruteNearest(cells []mathx.Vec3, dir mathx.Vec3) int32 {
	best, bestDot := int32(0), math.Inf(-1)
	for i, c := range cells {
		if d := c.Dot(dir); d > bestDot {
			best, bestDot = int32(i), d
		}
	}
	return best
}

func locatorFor(level int) (*geo.Locator, *planet.Icosphere) {
	ico := planet.NewIcosphere(level)
	return geo.NewLocator(ico.Verts, ico.Neighbors, ico.Triangles), ico
}

// The greedy walk must find the true nearest cell from a cold start and from any hint.
func TestNearestMatchesBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for level := 0; level <= 6; level++ {
		loc, ico := locatorFor(level)
		samples := 3000
		for i := 0; i < samples; i++ {
			dir := randDir(r)
			want := bruteNearest(ico.Verts, dir)
			wantDot := ico.Verts[want].Dot(dir)
			check := func(got int32, how string) {
				// Equal-distance ties may resolve to a different cell; accept equal distance.
				if got != want && math.Abs(ico.Verts[got].Dot(dir)-wantDot) > 1e-12 {
					t.Fatalf("level %d %s: dir %v got cell %d want %d", level, how, dir, got, want)
				}
			}
			check(loc.Nearest(dir), "cold")
			check(loc.NearestFrom(dir, int32(r.IntN(len(ico.Verts)))), "random hint")
			check(loc.NearestFrom(dir.Scale(37), want), "exact hint, unnormalized dir")
		}
	}
}

func TestCellCentersMapToThemselves(t *testing.T) {
	loc, ico := locatorFor(5)
	for i, c := range ico.Verts {
		if got := loc.Nearest(c); got != int32(i) {
			t.Fatalf("cell %d center maps to %d", i, got)
		}
	}
}

func TestTriangleContainsDir(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for _, level := range []int{0, 3, 5, 6} {
		loc, ico := locatorFor(level)
		for i := 0; i < 3000; i++ {
			dir := randDir(r)
			tri, w := loc.Triangle(dir)
			if tri < 0 {
				t.Fatalf("level %d: no triangle for %v", level, dir)
			}
			for k, wk := range w {
				if wk < -1e-9 {
					t.Fatalf("level %d: dir %v outside triangle %d (w[%d]=%g)", level, dir, tri, k, wk)
				}
			}
			if s := w[0] + w[1] + w[2]; math.Abs(s-1) > 1e-9 {
				t.Fatalf("weights sum to %v", s)
			}
			// Reconstructed point is parallel to dir.
			p := ico.Verts[ico.Triangles[3*tri]].Scale(w[0]).
				Add(ico.Verts[ico.Triangles[3*tri+1]].Scale(w[1])).
				Add(ico.Verts[ico.Triangles[3*tri+2]].Scale(w[2]))
			if p.Norm().Dot(dir) < 1-1e-9 {
				t.Fatalf("barycentric point %v not along %v", p.Norm(), dir)
			}
		}
	}
}

func TestInterpolate(t *testing.T) {
	loc, ico := locatorFor(4)
	// At a cell center, interpolation returns that cell's value exactly.
	vals := make([]float64, len(ico.Verts))
	for i := range vals {
		vals[i] = float64(i % 17)
	}
	for i, c := range ico.Verts {
		if got := loc.Interpolate(c, vals); math.Abs(got-vals[i]) > 1e-9 {
			t.Fatalf("cell %d: got %v want %v", i, got, vals[i])
		}
	}
	// A linear field in xyz is reproduced (approximately: triangles are flat chords).
	lin := make([]float64, len(ico.Verts))
	for i, c := range ico.Verts {
		lin[i] = 3*c.X - c.Y + 2*c.Z
	}
	r := rand.New(rand.NewPCG(5, 6))
	for i := 0; i < 500; i++ {
		d := randDir(r)
		got, want := loc.Interpolate(d, lin), 3*d.X-d.Y+2*d.Z
		if math.Abs(got-want) > 0.05 {
			t.Fatalf("linear field at %v: got %v want %v", d, got, want)
		}
	}
	// Hinted and unhinted agree.
	d := randDir(r)
	if a, b := loc.Interpolate(d, lin), loc.InterpolateFrom(d, lin, 7); a != b {
		t.Fatalf("hinted %v != unhinted %v", b, a)
	}
}

func TestRaySphere(t *testing.T) {
	c := mathx.V3(10, 0, 0)
	tests := []struct {
		name        string
		origin, dir mathx.Vec3
		wantT       float64
		wantOK      bool
	}{
		{"hit front", mathx.V3(10, 0, 100), mathx.V3(0, 0, -1), 95, true},
		{"miss", mathx.V3(10, 20, 100), mathx.V3(0, 0, -1), 0, false},
		{"behind", mathx.V3(10, 0, 100), mathx.V3(0, 0, 1), 0, false},
		{"inside", mathx.V3(10, 0, 0), mathx.V3(1, 0, 0), 5, true},
		{"scaled dir", mathx.V3(10, 0, 100), mathx.V3(0, 0, -5), 19, true},
		{"zero dir", mathx.V3(10, 0, 100), mathx.Vec3{}, 0, false},
	}
	for _, tt := range tests {
		got, ok := geo.RaySphere(tt.origin, tt.dir, c, 5)
		if ok != tt.wantOK || math.Abs(got-tt.wantT) > 1e-9 {
			t.Errorf("%s: got (%v,%v) want (%v,%v)", tt.name, got, ok, tt.wantT, tt.wantOK)
		}
	}
}

func BenchmarkNearestCold(b *testing.B) {
	loc, _ := locatorFor(5)
	r := rand.New(rand.NewPCG(1, 1))
	dirs := make([]mathx.Vec3, 1024)
	for i := range dirs {
		dirs[i] = randDir(r)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		loc.Nearest(dirs[i&1023])
	}
}

func BenchmarkNearestHinted(b *testing.B) {
	loc, _ := locatorFor(5)
	r := rand.New(rand.NewPCG(1, 1))
	dir := randDir(r)
	hint := loc.Nearest(dir)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		loc.NearestFrom(dir, hint)
	}
}

func BenchmarkInterpolate(b *testing.B) {
	loc, ico := locatorFor(5)
	vals := make([]float64, len(ico.Verts))
	r := rand.New(rand.NewPCG(1, 1))
	dirs := make([]mathx.Vec3, 1024)
	for i := range dirs {
		dirs[i] = randDir(r)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		loc.Interpolate(dirs[i&1023], vals)
	}
}

// Picking from a camera hits the terrain surface itself, not the bounding sphere.
func TestRaySurfaceOnPlanet(t *testing.T) {
	pl := planet.Generate(rand.New(rand.NewPCG(9, 9)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35, MetalSpots: 0})
	loc := geo.NewLocator(pl.Cells, pl.Neighbors, pl.Triangles)
	surface := make([]float64, len(pl.Heights))
	for i, h := range pl.Heights {
		surface[i] = max(h, pl.SeaLevel)
	}
	center := mathx.V3(100, -50, 30)
	r := rand.New(rand.NewPCG(7, 7))
	hits := 0
	for i := 0; i < 2000; i++ {
		// Camera 1500 units out, aiming roughly at the planet (some rays miss).
		cam := center.Add(randDir(r).Scale(1500))
		aim := center.Add(randDir(r).Scale(450))
		dir := aim.Sub(cam)
		p, cell, ok := loc.RaySurface(cam, dir, center, surface)
		if !ok {
			continue
		}
		hits++
		want := loc.Interpolate(p, surface)
		// Skip near-grazing rays, where refinement is documented as approximate.
		if math.Abs(dir.Norm().Dot(p.Norm())) < 0.2 {
			continue
		}
		if math.Abs(p.Len()-want) > 1e-3 {
			t.Fatalf("hit %v at radius %.3f, surface there is %.3f", p, p.Len(), want)
		}
		if cell != loc.Nearest(p) {
			t.Fatalf("cell %d is not nearest to hit (%d)", cell, loc.Nearest(p))
		}
	}
	if hits < 1000 {
		t.Fatalf("only %d of 2000 rays hit", hits)
	}
	if _, _, ok := loc.RaySurface(mathx.V3(0, 2000, 0), mathx.V3(1, 0, 0), center, surface); ok {
		t.Fatal("ray pointing away should miss")
	}
}

// A ray straight at the center always hits, including over water, where the
// visible surface is the sea level = the inner search sphere (T7a: the hover
// readout flickered off when the camera aimed at a sea cell on a moon far
// from the origin).
func TestRaySurfaceAtCenterOverWaterHits(t *testing.T) {
	pl := planet.Generate(rand.New(rand.NewPCG(5, 5)), planet.Params{Radius: 250, Subdiv: 4, WaterFraction: 0.5, MetalSpots: 0})
	loc := geo.NewLocator(pl.Cells, pl.Neighbors, pl.Triangles)
	surface := make([]float64, len(pl.Heights))
	for i, h := range pl.Heights {
		surface[i] = max(h, pl.SeaLevel)
	}
	center := mathx.V3(1508.2, -388.17, -1254.85)
	r := rand.New(rand.NewPCG(3, 3))
	water := 0
	for i := 0; i < 2000; i++ {
		cam := center.Add(randDir(r).Scale(800))
		p, cell, ok := loc.RaySurface(cam, center.Sub(cam).Norm(), center, surface)
		if !ok {
			t.Fatalf("ray %d at the center missed", i)
		}
		if pl.Water[cell] {
			water++
		}
		if math.Abs(p.Len()-loc.Interpolate(p, surface)) > 1e-3 {
			t.Fatalf("hit at radius %.4f, surface %.4f", p.Len(), loc.Interpolate(p, surface))
		}
	}
	if water < 500 {
		t.Fatalf("only %d rays hit water; the test needs sea hits", water)
	}
}

func BenchmarkRaySurface(b *testing.B) {
	pl := planet.Generate(rand.New(rand.NewPCG(9, 9)), planet.Params{Radius: 500, Subdiv: 5, WaterFraction: 0.35})
	loc := geo.NewLocator(pl.Cells, pl.Neighbors, pl.Triangles)
	cam := mathx.V3(0, 400, 1400)
	for i := 0; i < b.N; i++ {
		loc.RaySurface(cam, mathx.V3(0, -400, -1400), mathx.Vec3{}, pl.Heights)
	}
}
