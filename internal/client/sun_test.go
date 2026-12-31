package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestSunPosition(t *testing.T) {
	orbiting := protocol.Snapshot{Bodies: []protocol.BodyState{{ID: 1, Pos: mathx.V3(12000, 0, 0), Radius: 500}}}
	if got := sunPosition(orbiting); got != (mathx.Vec3{}) {
		t.Fatalf("orbiting home: sun at %v, want the origin", got)
	}
	still := protocol.Snapshot{Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
	got := sunPosition(still)
	if math.Abs(got.Len()-sunFallbackDist*500) > 1e-9 || got.Norm().Dist(studioSunDir) > 1e-12 {
		t.Fatalf("still home: sun at %v, want %v home radii along the studio direction", got, sunFallbackDist)
	}
	if r := sunRadius(still); r != sunRadiusFactor*500 {
		t.Fatalf("sun radius %v", r)
	}
}

// The light direction is taken from the sun's position relative to each
// point, so it differs per body and turns as the planet orbits.
func TestSunDirAt(t *testing.T) {
	sun := mathx.Vec3{}
	home := mathx.V3(12000, 0, 0)
	if d := sunDirAt(sun, home); d.Dist(mathx.V3(-1, 0, 0)) > 1e-12 {
		t.Fatalf("dir at home %v, want -X", d)
	}
	later := mathx.V3(0, 0, 12000) // a quarter orbit later
	if d := sunDirAt(sun, later); d.Dist(mathx.V3(0, 0, -1)) > 1e-12 {
		t.Fatalf("dir a quarter orbit later %v, want -Z", d)
	}
}

// Day side bright, night side at the ambient floor, and a soft (not
// stepped) ramp across the terminator.
func TestNightSideAndTerminator(t *testing.T) {
	sun := mathx.V3(-12000, 0, 0)
	day := sunLight(mathx.V3(-1, 0, 0), mathx.V3(-500, 0, 0), sun, 1250, ambientTerrain, nil)
	night := sunLight(mathx.V3(1, 0, 0), mathx.V3(500, 0, 0), sun, 1250, ambientTerrain, nil)
	if day < 0.99 || math.Abs(night-ambientTerrain) > 1e-12 {
		t.Fatalf("day %v night %v (ambient %v)", day, night, ambientTerrain)
	}
	prev := terminator(-1)
	for d := -1.0; d <= 1.0001; d += 0.01 {
		v := terminator(d)
		if v < prev-1e-12 {
			t.Fatalf("terminator not monotonic at %v", d)
		}
		if v-prev > 0.05 {
			t.Fatalf("terminator jumps %v at d=%v: not soft", v-prev, d)
		}
		prev = v
	}
	if terminator(termLo) != 0 || terminator(0) <= 0 || terminator(0) >= 0.2 {
		t.Fatalf("terminator(lo)=%v terminator(0)=%v", terminator(termLo), terminator(0))
	}
}

// A moon between the planet and the sun shades the point behind it, with a
// soft edge; its own surface and points beside the shadow stay lit.
func TestMoonEclipse(t *testing.T) {
	sun := mathx.V3(-12000, 0, 0)
	moon := occluder{center: mathx.V3(-2000, 0, 0), radius: 250}
	occ := []occluder{moon, {radius: 500}} // the home planet at the origin
	p := mathx.V3(-500, 0, 0)              // sub-solar point on the home planet
	if s := shadowAt(p, sun, 1250, occ); s > 0.3 {
		t.Fatalf("behind the moon: light %v, want shadow", s)
	}
	if s := shadowAt(mathx.V3(0, 500, 0), sun, 1250, occ); s < 0.999 {
		t.Fatalf("outside the shadow: light %v", s)
	}
	if s := shadowAt(mathx.V3(-2250, 0, 0), sun, 1250, occ); s != 1 {
		t.Fatalf("the moon's own day side: light %v", s)
	}
	// Penumbra: light rises smoothly with distance from the shadow axis.
	prev := -1.0
	for y := 0.0; y <= 500; y += 10 {
		s := shadowAt(mathx.V3(-math.Sqrt(500*500-y*y), y, 0), sun, 1250, occ)
		if s < prev-1e-9 {
			t.Fatalf("shadow not monotonic at y=%v", y)
		}
		prev = s
	}
	// A unit in orbit on the night side is in the planet's shadow.
	if s := shadowAt(mathx.V3(650, 0, 0), sun, 1250, occ); s > 0.01 {
		t.Fatalf("night-side orbit: light %v", s)
	}
}

func TestSunPlacement(t *testing.T) {
	cam := mathx.V3(0, 0, 0)
	near, r := sunPlacement(cam, mathx.V3(1000, 0, 0), 100, 4000)
	if near != mathx.V3(1000, 0, 0) || r != 100 {
		t.Fatalf("a near sun moved: %v r %v", near, r)
	}
	far, r := sunPlacement(cam, mathx.V3(12000, 0, 0), 1250, 3200)
	if far.Len()+r > 3200+1e-9 {
		t.Fatalf("placed sun reaches %v, past the limit", far.Len()+r)
	}
	if math.Abs(r/far.Len()-1250.0/12000) > 1e-12 || far.Norm().Dist(mathx.V3(1, 0, 0)) > 1e-12 {
		t.Fatalf("apparent size or direction changed: %v r %v", far, r)
	}
}

func TestOrbitRing(t *testing.T) {
	center := mathx.V3(10, 0, 0)
	rel, vel := mathx.V3(0, 0, 100), mathx.V3(5, 0, 0)
	pts := orbitRing(center, rel, vel, 64)
	if len(pts) != 65 || pts[0].Dist(center.Add(rel)) > 1e-9 || pts[64].Dist(pts[0]) > 1e-9 {
		t.Fatalf("ring: %d points, first %v last %v", len(pts), pts[0], pts[len(pts)-1])
	}
	for _, p := range pts {
		if math.Abs(p.Dist(center)-100) > 1e-9 || math.Abs(p.Y) > 1e-9 {
			t.Fatalf("point %v not on the orbit circle", p)
		}
	}
	// It turns the way the body moves.
	if d := pts[1].Sub(pts[0]); d.Dot(vel) <= 0 {
		t.Fatalf("ring runs against the velocity")
	}
	if orbitRing(center, rel, mathx.Vec3{}, 64) != nil {
		t.Fatal("a still body got a ring")
	}
}

// Of many bodies, those that can throw a shadow on the planet in view are the ones that do:
// its moon before the sun, not a planet on the other side of the system.
func TestShadowsOfManyBodies(t *testing.T) {
	sys := planetspec.Generate(3, planetspec.MaxBodies, 1, 2)
	s := bodiesOf(&sys, 0, 0)
	at := func(id protocol.BodyID) mathx.Vec3 { return s.Bodies[id-1].Pos }
	for focus := protocol.BodyID(1); int(focus) <= len(s.Bodies); focus++ {
		for id := protocol.BodyID(1); int(id) <= len(s.Bodies); id++ {
			if id == focus {
				continue
			}
			was := s.Bodies[id-1].Pos
			s.Bodies[id-1].Pos = at(focus).Scale(0.8) // right in front of the sun
			occ := sceneOccluders(s, focus, mathx.Vec3{}, at)
			if len(occ) != maxOccluders || occ[0].center != at(focus) || occ[1].center != at(id) {
				t.Errorf("body %d before the sun of body %d: %+v", id, focus, occ)
			}
			s.Bodies[id-1].Pos = was
		}
	}
	s.Bodies = s.Bodies[:2]
	if occ := sceneOccluders(s, 2, mathx.Vec3{}, at); len(occ) != 2 {
		t.Errorf("two bodies: %+v", occ)
	}
}

// A match begins in daylight on the night side too, and night falls there minutes later.
// The menus and scenes with a sun of their own keep their light.
func TestOpeningLight(t *testing.T) {
	a := &App{cfg: Config{TickRate: 20}}
	at := func(minutes float64) float64 {
		a.curr.Tick = uint64(minutes * 60 * 20)
		return a.openingLight()
	}
	for _, m := range []float64{0, 0.5, 3} {
		if got := at(m); got != 1 {
			t.Errorf("minute %v: %v", m, got)
		}
	}
	last := 1.0
	for m := 3.0; m < 7; m += 0.05 {
		got := at(m)
		if got > last || last-got > 0.03 {
			t.Fatalf("minute %v: from %v to %v at once", m, last, got)
		}
		last = got
	}
	if at(6) != 0 || at(200) != 0 {
		t.Error("no night after minute 6")
	}
	a.curr.Tick = 0
	if a.sys.mix = 1; a.openingLight() != 0 {
		t.Error("the whole system shows where the sun is")
	}
	a.sys.mix = 0
	sun := mathx.V3(0, 1, 0)
	LookSunDir = &sun
	defer func() { LookSunDir = nil }()
	if a.openingLight() != 0 {
		t.Error("a staged scene has its own light")
	}
}
