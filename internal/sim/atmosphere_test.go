package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// AT1: the home planet carries an atmosphere in its TerrainData; the moon is airless.
func TestAtmosphereHomeOnly(t *testing.T) {
	w := New(moonConfig(1))
	home, ok := w.Terrain(1)
	if !ok || !home.Atmosphere.HasAir() || home.Atmosphere != w.Body(1).Atmosphere {
		t.Fatalf("home atmosphere = %+v", home.Atmosphere)
	}
	moon, ok := w.Terrain(MoonID)
	if !ok || moon.Atmosphere.HasAir() {
		t.Fatalf("moon atmosphere = %+v, want none", moon.Atmosphere)
	}
}

// The height is 0.40 ± 0.05 R, varies with the seed, and is a pure function
// of (seed, body): it does not consume the world RNG.
func TestAtmosphereHeightPerSeed(t *testing.T) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for seed := uint64(1); seed <= 200; seed++ {
		h := atmoHeight(seed, 1)
		if h < AtmoHeightMean-AtmoHeightSpread || h > AtmoHeightMean+AtmoHeightSpread {
			t.Fatalf("seed %d: height %.4f outside 0.40 ± 0.05", seed, h)
		}
		if h != atmoHeight(seed, 1) {
			t.Fatal("not deterministic")
		}
		lo, hi = math.Min(lo, h), math.Max(hi, h)
	}
	if hi-lo < 0.08 {
		t.Errorf("heights span only %.3f..%.3f over 200 seeds", lo, hi)
	}
	a, b := New(moonConfig(7)), New(moonConfig(7))
	if a.Hash() != b.Hash() || a.Body(1).Atmosphere != b.Body(1).Atmosphere {
		t.Fatal("same seed gave different worlds")
	}
}

// Air cruises at 0.9 × the atmosphere height on a body with air and keeps
// the def's own CruiseAltitude on an airless body; the orbital altitude is
// 2.5 × the atmosphere height.
func TestLayerAltitudesFromAtmosphere(t *testing.T) {
	w := New(moonConfig(3))
	home, moon := w.Body(1), w.Body(MoonID)
	atmo := float64(home.Atmosphere.Height * home.Radius)
	fighter := defs.Get(defs.AirFighter)
	if got, want := cruiseAltitude(fighter, home), float64(0.405*atmo); math.Abs(got-want) > 1e-9 {
		t.Errorf("home cruise %.2f, want %.2f", got, want)
	}
	if got := cruiseAltitude(fighter, moon); got != fighter.CruiseAltitude {
		t.Errorf("moon cruise %.2f, want the def's %.2f", got, fighter.CruiseAltitude)
	}
	if got, want := OrbitAltitude(home), float64(1.125*atmo); math.Abs(got-want) > 1e-9 {
		t.Errorf("orbit altitude %.2f, want %.2f", got, want)
	}
	if OrbitAltitude(moon) != 0 || AirAltitude(moon) != 0 {
		t.Error("airless moon should report no atmosphere-derived altitudes")
	}
	// A spawned air unit on the home planet flies at the scaled altitude.
	u := w.SpawnUnit(fighter, 1, 1, w.Units[0].Pos)
	if u.Layer != protocol.LayerAir || math.Abs(u.Alt-float64(0.405*atmo)) > 1e-9 {
		t.Errorf("spawned fighter alt %.2f, want %.2f", u.Alt, float64(0.405*atmo))
	}
}

// AT2: layers are 45% of their AT1 heights; the camera reference altitudes
// (and so the tilt curve) keep the AT1 values; the system-view entry is fixed.
func TestAT2LowerLayersCameraRefsUnchanged(t *testing.T) {
	w := New(moonConfig(3))
	home, moon := w.Body(1), w.Body(MoonID)
	atmo := float64(home.Atmosphere.Height * home.Radius)
	td, _ := w.Terrain(1)
	if math.Abs(td.AirAltitude-float64(0.405*atmo)) > 1e-9 || math.Abs(td.OrbitAltitude-float64(1.125*atmo)) > 1e-9 {
		t.Errorf("layers %v/%v, want %v/%v", td.AirAltitude, td.OrbitAltitude, 0.405*atmo, 1.125*atmo)
	}
	if math.Abs(td.CamAirAltitude-float64(0.9*atmo)) > 1e-9 || math.Abs(td.CamOrbitAltitude-float64(2.5*atmo)) > 1e-9 {
		t.Errorf("camera refs %v/%v, want AT1 %v/%v", td.CamAirAltitude, td.CamOrbitAltitude, 0.9*atmo, 2.5*atmo)
	}
	mt, _ := w.Terrain(MoonID)
	if math.Abs(mt.AirAltitude-31.5) > 1e-9 || math.Abs(mt.OrbitAltitude-float64(0.135*moon.Radius)) > 1e-9 {
		t.Errorf("moon layers %v/%v", mt.AirAltitude, mt.OrbitAltitude)
	}
	if math.Abs(mt.CamAirAltitude-70) > 1e-9 || math.Abs(mt.CamOrbitAltitude-float64(0.3*moon.Radius)) > 1e-9 {
		t.Errorf("moon camera refs %v/%v", mt.CamAirAltitude, mt.CamOrbitAltitude)
	}
}
