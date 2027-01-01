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

// The beam is at its widest right at the start, gets thinner all the time, and ends with the circle.
func TestFalloutBeam(t *testing.T) {
	v := falloutView{radius: 150, opens: 1.25, lasts: 10}
	was := math.Inf(1)
	for v.t = 0.3; v.t < 11.25; v.t += 0.1 {
		wide, power := v.beam()
		if wide >= was || power <= 0 {
			t.Fatalf("at %.1f s it is %v wide, after %v, and has %v", v.t, wide, was, power)
		}
		was = wide
	}
	v.t = 11.25
	if _, power := v.beam(); power != 0 {
		t.Errorf("it is still there at the end: %v", power)
	}
}

// The line lies exactly where the sim's circle ends, over the ground, and the mesh follows hills.
func TestFalloutCircle(t *testing.T) {
	at, radius := mathx.V3(0.3, 0.8, 0.5).Norm().Scale(500), 150.0
	hills := func(n mathx.Vec3, hint *int32) (mathx.Vec3, mathx.Vec3, bool) {
		return n.Scale(500 + 12*math.Sin(9*n.X)), n, true
	}
	r := falloutCircle(hills, at, radius)
	if len(r.Pos)/3 > math.MaxUint16 || len(r.UV)/2 != len(r.Pos)/3 || len(r.Nrm) != len(r.Pos) {
		t.Fatalf("%d places, %d of them with a distance", len(r.Pos)/3, len(r.UV)/2)
	}
	veil := 0
	for i := range len(r.Pos) / 3 {
		p := at.Add(mathx.V3(float64(r.Pos[3*i]), float64(r.Pos[3*i+1]), float64(r.Pos[3*i+2])))
		if got, want := 500*p.AngleTo(at), float64(r.UV[2*i])*radius; math.Abs(got-want) > 0.01 {
			t.Fatalf("a place %v from the middle says %v", got, want)
		}
		ground, _, _ := hills(p.Norm(), nil)
		if r.Nrm[3*i] == 1 {
			veil++
			if h := p.Len() - ground.Len(); math.Abs(h-float64(r.Nrm[3*i+1])*falloutVeil) > 0.01 || r.UV[2*i] != 1 {
				t.Fatalf("the veil is %v high at %v", h, r.UV[2*i])
			}
		} else if p.Dist(ground) > 0.01 {
			t.Fatalf("%v off the ground", p.Dist(ground))
		}
	}
	if veil != 3*(falloutSides+1) {
		t.Errorf("%d places in the veil", veil)
	}
	for _, i := range r.Idx {
		if int(i) >= len(r.Pos)/3 {
			t.Fatal("a triangle of nothing")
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
