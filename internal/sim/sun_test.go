package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func sunConfig(seed uint64) Config {
	cfg := moonConfig(seed)
	cfg.Sun = true
	return cfg
}

// S1: with Config.Sun the home planet circles the origin at a constant
// radius, comes back to its start after exactly one period, and the moon
// keeps its orbit around the home planet.
func TestHomeOrbitsSun(t *testing.T) {
	w := New(sunConfig(1))
	home, moon := w.Body(1), w.Body(MoonID)
	want := float64(w.cfg.PlanetRadius * HomeOrbitFactor)
	start := home.Pos
	if math.Abs(start.Len()-want) > 1e-6 {
		t.Fatalf("start distance from the sun %v, want %v", start.Len(), want)
	}
	moonR := float64(w.cfg.PlanetRadius * MoonOrbitFactor)
	for i := 1; i <= 200; i++ {
		w.Step(nil)
		if d := home.Pos.Len(); math.Abs(d-want) > 1e-6 {
			t.Fatalf("tick %d: home %v from the sun, want %v", i, d, want)
		}
		if d := moon.Pos.Sub(home.Pos).Len(); math.Abs(d-moonR) > 1e-6 {
			t.Fatalf("tick %d: moon %v from home, want %v", i, d, moonR)
		}
	}
	// Speed matches the period: 2πR per year.
	speed := home.Vel.Len()
	if wantV := 2 * math.Pi * want / (HomePeriodTicks * TickDT); math.Abs(speed-wantV) > 1e-6 {
		t.Fatalf("home speed %v, want %v", speed, wantV)
	}
	// The orbit formula is a pure function of the tick: one period later
	// (and at tick 0) it is exactly where it started.
	p0, _ := w.Body(1).Orbit.At(0)
	p1, _ := w.Body(1).Orbit.At(HomePeriodTicks)
	if p0 != p1 || p0 != start {
		t.Fatalf("after one period %v, at start %v (world start %v)", p1, p0, start)
	}
	half, _ := w.Body(1).Orbit.At(HomePeriodTicks / 2)
	if d := half.Add(start).Len(); d > 1e-6 {
		t.Fatalf("half a period: %v, want opposite %v", half, start)
	}
}

func TestSunOffKeepsHomeStill(t *testing.T) {
	w := New(moonConfig(1))
	for range 50 {
		w.Step(nil)
	}
	if h := w.Body(1); h.Pos != (mathx.Vec3{}) || h.Vel != (mathx.Vec3{}) || h.Orbit != nil {
		t.Fatalf("without Sun the home planet moved: pos %v vel %v", h.Pos, h.Vel)
	}
}

// The orbit is deterministic, part of the state hash, and leaves planet-local
// gameplay alone: the same commands with and without the sun give the same
// units, while the hashes differ.
func TestSunDeterministicAndHashed(t *testing.T) {
	run := func(cfg Config) (*World, uint64) {
		w := New(cfg)
		c := w.Unit(w.Players[0].Commander)
		dest := nearDir(w, c.Pos.Norm(), 120).Scale(w.Bodies[0].Radius)
		move(w, c, dest, false)
		for range 300 {
			w.Step(nil)
		}
		return w, w.Hash()
	}
	a, ha := run(sunConfig(3))
	_, hb := run(sunConfig(3))
	c, hc := run(moonConfig(3))
	if ha != hb {
		t.Fatalf("same seed, different hashes %x %x", ha, hb)
	}
	if ha == hc {
		t.Fatal("the home orbit is not in the hash")
	}
	if len(a.Units) != len(c.Units) {
		t.Fatalf("units %d with sun, %d without", len(a.Units), len(c.Units))
	}
	for i := range a.Units {
		if a.Units[i].Pos != c.Units[i].Pos {
			t.Fatalf("unit %d at %v with sun, %v without", a.Units[i].ID, a.Units[i].Pos, c.Units[i].Pos)
		}
	}
}

// A lander keeps its launch system's sun-orbit drift, so the moving home
// system does not leave it behind: the trip takes about as long as with a
// still home planet.
func TestLanderKeepsSunDrift(t *testing.T) {
	trip := func(cfg Config) int {
		w := New(cfg)
		allLand(w)
		rel := w.Body(MoonID).Pos.Sub(w.Body(1).Pos)
		lander := spawn(t, w, defs.OrbitalLander, 1, rel.Norm())
		transfer(w, lander, MoonID, moonSite(t, w, false))
		if !lander.InTransit() {
			t.Fatal("transfer rejected")
		}
		// The launch Step moved the planet one more tick along its orbit.
		if cfg.Sun && lander.transit.drift.Sub(w.Body(1).Vel).Len() > 0.1 {
			t.Fatalf("drift %v, want the home velocity %v", lander.transit.drift, w.Body(1).Vel)
		}
		ticks := 1
		for ; lander.InTransit() && ticks < 5000; ticks++ {
			w.Step(nil)
		}
		if lander.InTransit() || lander.Body != MoonID {
			t.Fatalf("sun %v: not landed after %d ticks", cfg.Sun, ticks)
		}
		return ticks
	}
	still, moving := trip(moonConfig(1)), trip(sunConfig(1))
	t.Logf("trip: %d ticks with a still home, %d orbiting the sun", still, moving)
	if math.Abs(float64(moving-still)) > 0.1*float64(still) {
		t.Fatalf("trip %d ticks orbiting the sun vs %d still: drift not inherited", moving, still)
	}
}
