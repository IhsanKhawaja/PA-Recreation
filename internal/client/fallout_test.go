package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A circle opens with the wave, counts down from the moment it is open, and is gone when the sim ends it.
func TestFalloutViews(t *testing.T) {
	s := &protocol.Snapshot{Fallouts: []protocol.FalloutState{
		{ID: 1, Body: 1, Pos: mathx.V3(0, 500, 0), Radius: 150, Age: 11, Opens: 25, Ends: 225},
		{ID: 2, Body: 1, Pos: mathx.V3(0, 500, 0), Radius: 150, Age: 126, Opens: 25, Ends: 225},
		{ID: 3, Body: 1, Pos: mathx.V3(0, 500, 0), Radius: 150, Age: 225, Opens: 25, Ends: 225},
	}}
	on := falloutViews(s, 0.5, 0.05, nil)
	if len(on) != 2 {
		t.Fatalf("%d of them, want 2: the third is over", len(on))
	}
	if v := on[0]; math.Abs(v.t-0.525) > 1e-9 || math.Abs(v.front()-0.42) > 1e-9 || v.left() != 10 {
		t.Errorf("after half a second: %+v, %v open, %v left", v, v.front(), v.left())
	}
	if v := on[1]; v.front() != 1 || math.Abs(v.left()-4.975) > 1e-9 || math.Abs(v.share()-0.4975) > 1e-9 {
		t.Errorf("half way: %v open, %v left", v.front(), v.left())
	}
}

// The beam is at its widest when the sphere is open, gets thinner from then on, and ends with the circle.
func TestFalloutBeam(t *testing.T) {
	v := falloutView{radius: 150, opens: 0.45, lasts: 10}
	was := math.Inf(1)
	for v.t = v.opens; v.t < 10.45; v.t += 0.1 {
		wide, power := v.beam()
		if wide >= was || power <= 0 {
			t.Fatalf("at %.1f s it is %v wide, after %v, and has %v", v.t, wide, was, power)
		}
		was = wide
	}
	v.t = 10.45
	if _, power := v.beam(); power != 0 {
		t.Errorf("it is still there at the end: %v", power)
	}
}

// The sun is there at once, shines the same all the time, and goes out without a jump.
func TestFalloutShine(t *testing.T) {
	v := falloutView{radius: 150, opens: 0.45, lasts: 10}
	was := 0.0
	for v.t = 0; v.t <= 10.45; v.t += 0.02 {
		now := v.shine()
		if (v.t > 0.12 && math.Abs(now-was) > 0.15) || (v.t > 0.12 && v.t < 9.4 && now != 1) {
			t.Fatalf("at %.2f s it shines with %v, after %v", v.t, now, was)
		}
		was = now
	}
	if was > 1e-3 {
		t.Errorf("it is still there at the end: %v", was)
	}
}

// The line lies exactly where the sim's sphere ends, over hills too, and the mesh is on the ground.
func TestFalloutCircle(t *testing.T) {
	at, radius := mathx.V3(0.3, 0.8, 0.5).Norm().Scale(500), 150.0
	hills := func(n mathx.Vec3, hint *int32) (mathx.Vec3, mathx.Vec3, bool) {
		return n.Scale(500 + 12*math.Sin(9*n.X)), n, true
	}
	r := falloutCircle(hills, at, radius)
	if len(r.Pos)/3 > math.MaxUint16 || len(r.UV)/2 != len(r.Pos)/3 || len(r.Nrm) != len(r.Pos) {
		t.Fatalf("%d places, %d of them with a distance", len(r.Pos)/3, len(r.UV)/2)
	}
	for j := range falloutSides + 1 {
		low, high := math.Inf(1), 0.0
		for k := range falloutRows + 1 {
			i := j*(falloutRows+1) + k
			p := at.Add(mathx.V3(float64(r.Pos[3*i]), float64(r.Pos[3*i+1]), float64(r.Pos[3*i+2])))
			got := float64(r.UV[2*i]) * radius
			if want := p.Dist(at); math.Abs(got-want) > 0.01 {
				t.Fatalf("a place %v from the middle says %v", want, got)
			}
			if ground, _, _ := hills(p.Norm(), nil); p.Dist(ground) > 0.01 {
				t.Fatalf("%v off the ground", p.Dist(ground))
			}
			low, high = min(low, got), max(high, got)
		}
		if low > radius-5 || high < radius+2 {
			t.Fatalf("the band goes from %v to %v there", low, high)
		}
	}
	for _, i := range r.Idx {
		if int(i) >= len(r.Pos)/3 {
			t.Fatal("a triangle of nothing")
		}
	}
}

// A round ball of radius 1 fits into the mesh that is drawn for it, which faces outward.
func TestFalloutBall(t *testing.T) {
	r := falloutBall(24, 48)
	v := func(i uint16) mathx.Vec3 {
		return mathx.V3(float64(r.Pos[3*i]), float64(r.Pos[3*i+1]), float64(r.Pos[3*i+2]))
	}
	for i := 0; i < len(r.Idx); i += 3 {
		a, b, c := v(r.Idx[i]), v(r.Idx[i+1]), v(r.Idx[i+2])
		n := b.Sub(a).Cross(c.Sub(a))
		if n.Len() < 1e-7 { // at the poles
			continue
		}
		if d := n.Norm().Dot(a); d < 0.9999 || d > 1.02 {
			t.Fatalf("a side %v from the middle", d)
		}
	}
}

// What leaves fallout burns blue, its wave too; a commander's doesn't.
func TestColdBlast(t *testing.T) {
	a := &App{catalog: fullCatalog()}
	waves := []waveView{{from: defs.BotBurner}, {from: defs.Commander}, {from: defs.VehicleNuke}}
	a.tintWaves(waves)
	if !waves[0].cold || waves[1].cold || waves[2].cold {
		t.Errorf("blue: %v, %v, %v", waves[0].cold, waves[1].cold, waves[2].cold)
	}
	f := newLookFX(QualityHigh)
	f.cold = true
	f.blast(1, fxSpot, 150, 500, fxSpot.Norm())
	n := 0
	for _, p := range f.puffs {
		if p.kind == fxFire || p.kind == fxSpark || p.kind == fxGlow || p.kind == fxFlash {
			if n++; p.col[2] <= 1.5*p.col[0] {
				t.Fatalf("a puff of kind %d in %v", p.kind, p.col)
			}
		}
	}
	if n == 0 {
		t.Error("no fire at all")
	}
}

// How long it takes to lay a circle on the ground, once for each explosion.
func BenchmarkFalloutCircle(b *testing.B) {
	w := sim.New(sim.DefaultConfig())
	pm := &planetMesh{}
	td, _ := w.Terrain(1)
	pm.terrain, pm.surface, pm.loc = td, td.Heights, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)
	for b.Loop() {
		falloutCircle(pm.surfaceNear, td.Cells[100].Scale(500), 150)
	}
}
