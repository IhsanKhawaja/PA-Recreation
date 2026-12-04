package client

import (
	"math"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func airTerrain() protocol.TerrainData {
	return protocol.TerrainData{
		Radius:     500,
		SeaLevel:   500,
		Atmosphere: protocol.Atmosphere{Height: 0.06, Density: 0.8, Color: mathx.V3(0.35, 0.6, 1)},
	}
}

func TestAtmoShellOnlyWithAir(t *testing.T) {
	inner, outer, ok := atmoShell(airTerrain())
	if !ok || inner != 500 || math.Abs(outer-530) > 1e-9 {
		t.Fatalf("shell = %v %v %v, want 500 530 true", inner, outer, ok)
	}
	if _, _, ok := atmoShell(protocol.TerrainData{Radius: 250, SeaLevel: 250}); ok {
		t.Fatal("airless body (moon) got a shell")
	}
}

// The limb factor peaks for rays grazing the surface, falls to 0 at the
// shell's edge, and is continuous as the camera enters the shell.
func TestAtmoChordLimbProfile(t *testing.T) {
	const inner, outer = 500.0, 530.0
	eye := mathx.V3(0, 0, -5000)
	frac := func(b float64) float64 { // ray parallel to +Z at impact parameter b
		f, _ := atmoChord(eye.Add(mathx.V3(b, 0, 0)), mathx.V3(0, 0, 1), mathx.Vec3{}, inner, outer)
		return f
	}
	if f := frac(inner + 0.01); f < 0.99 {
		t.Errorf("grazing ray frac = %.3f, want ~1", f)
	}
	if f := frac(outer - 0.01); f > 0.05 {
		t.Errorf("edge ray frac = %.3f, want ~0", f)
	}
	if f := frac(outer + 1); f != 0 {
		t.Errorf("miss frac = %.3f, want 0", f)
	}
	if f := frac(0); f > 0.2 {
		t.Errorf("straight-down ray frac = %.3f, want only the thin column", f)
	}
	for b := inner + 1; b < outer-1; b += 1 {
		if frac(b) < frac(b+1) {
			t.Fatalf("limb not monotone at b=%v", b)
		}
	}
	// Entering the shell: a camera just outside and just inside see nearly the same.
	dir := mathx.V3(1, 0, 0)
	out, _ := atmoChord(mathx.V3(0, 0, -outer-0.001), dir, mathx.Vec3{}, inner, outer)
	in, _ := atmoChord(mathx.V3(0, 0, -outer+0.001), dir, mathx.Vec3{}, inner, outer)
	if math.Abs(out-in) > 0.01 {
		t.Errorf("pop at shell boundary: %.4f vs %.4f", out, in)
	}
	if atmoLimb(0) != 0 || math.Abs(atmoLimb(1)-1) > 1e-12 || atmoLimb(0.3) <= 0.3 {
		t.Errorf("atmoLimb shape off: %v %v %v", atmoLimb(0), atmoLimb(1), atmoLimb(0.3))
	}
}

func TestAtmoSunWeighting(t *testing.T) {
	day, night, term := atmoSunWeight(1), atmoSunWeight(-1), atmoSunWeight(0)
	if day != 1 || night != atmoNightFloor || !(night < term && term < day) {
		t.Errorf("sun weight day %.2f term %.2f night %.2f", day, term, night)
	}
	blue := mathx.V3(0.35, 0.6, 1)
	if c := atmoColor(1, blue); c.Dist(blue) > 1e-9 {
		t.Errorf("full day color %v, want %v", c, blue)
	}
	if c := atmoColor(0.05, blue); c.X <= c.Z {
		t.Errorf("terminator color %v should be reddish (R > B)", c)
	}
	if c := atmoColor(-1, blue); c.Len() >= blue.Len()*0.5 || c.Z <= c.X {
		t.Errorf("night color %v should be dim blue", c)
	}
}

// End to end: the sun-side limb glows more than the night-side limb, and an
// airless body never glows.
func TestAtmoGlowSunSide(t *testing.T) {
	td := airTerrain()
	sun := mathx.V3(1e5, 0, 0)
	eye := mathx.V3(0, 0, -3000)
	dir := func(x float64) mathx.Vec3 { return mathx.V3(x, 0, 3000).Norm() }
	_, dayS := atmoGlow(eye, dir(510), mathx.Vec3{}, sun, td)
	_, nightS := atmoGlow(eye, dir(-510), mathx.Vec3{}, sun, td)
	if !(dayS > 3*nightS && nightS > 0) {
		t.Errorf("day limb %.3f vs night limb %.3f: want day >> night > 0", dayS, nightS)
	}
	td.Atmosphere = protocol.Atmosphere{}
	if _, s := atmoGlow(eye, dir(510), mathx.Vec3{}, sun, td); s != 0 {
		t.Errorf("airless glow %.3f", s)
	}
}

func TestAtmoShaderConstantsFilled(t *testing.T) {
	for _, k := range []string{"CHORD_GAIN", "NIGHT_FLOOR", "NIGHT_FACTOR", "DAY_LO", "DAY_HI", "SUNSET"} {
		if strings.Contains(atmoFS, k) {
			t.Errorf("placeholder %s left in shader", k)
		}
	}
}
