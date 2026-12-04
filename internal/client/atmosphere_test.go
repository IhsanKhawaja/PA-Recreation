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
		Atmosphere: protocol.Atmosphere{Height: 0.4, Density: 0.85, Color: mathx.V3(0.35, 0.62, 1)},
	}
}

func TestAtmoShellOnlyWithAir(t *testing.T) {
	inner, outer, ok := atmoShell(airTerrain())
	if !ok || inner != 500 || math.Abs(outer-700) > 1e-9 {
		t.Fatalf("shell = %v %v %v, want 500 700 true", inner, outer, ok)
	}
	if _, _, ok := atmoShell(protocol.TerrainData{Radius: 250, SeaLevel: 250}); ok {
		t.Fatal("airless body (moon) got a shell")
	}
}

// Density is 1 at the surface, falls monotonically, and reaches 0 with zero
// slope at the top: no hard edge against space.
func TestAtmoDensitySoftTop(t *testing.T) {
	const top = 200.0
	if atmoDensity(0, top) != 1 || atmoDensity(top, top) != 0 || atmoDensity(top+5, top) != 0 {
		t.Fatal("density endpoints wrong")
	}
	for a := 0.0; a < top; a++ {
		if atmoDensity(a+1, top) > atmoDensity(a, top) {
			t.Fatalf("density rises at %v", a)
		}
	}
	if d := atmoDensity(top-1, top); d > 1e-4 {
		t.Errorf("density just below the top = %v, want ~0 (soft edge)", d)
	}
}

// The glow along a view ray from space grows smoothly from 0 at the shell
// top toward the limb: the step across the outer 10% of the shell is small
// (a gradient, not a line), and the glow is strongest near the surface.
func TestAtmoLimbGradient(t *testing.T) {
	td := airTerrain()
	inner, outer, _ := atmoShell(td)
	sun := mathx.V3(1e6, 0, 0)
	glow := func(b float64) float64 { // a ray parallel to -Z at impact parameter b, on the day side
		_, s := atmoGlow(mathx.V3(b, 0, 5000), mathx.V3(0, 0, -1), mathx.Vec3{}, sun, td)
		return s
	}
	if g := glow(outer + 1); g != 0 {
		t.Errorf("outside the shell: %v", g)
	}
	if g := glow(outer - 0.1*(outer-inner)); g > 0.02 {
		t.Errorf("outer 10%% of the shell glows %v: edge too sharp", g)
	}
	prev := 0.0
	for b := outer - 2; b > inner+2; b -= 4 {
		g := glow(b)
		if g+1e-9 < prev {
			t.Fatalf("glow not rising toward the limb at b=%v", b)
		}
		if g-prev > 0.1 {
			t.Fatalf("glow jumps by %v at b=%v", g-prev, b)
		}
		prev = g
	}
	if prev < 0.6 {
		t.Errorf("limb glow %v, want strong near the surface", prev)
	}
}

// From inside the shell, looking straight up is faint and looking at the
// horizon is strong; crossing the shell top gives no pop.
func TestAtmoInsideView(t *testing.T) {
	td := airTerrain()
	sun := mathx.V3(0, 1e6, 0)
	eye := mathx.V3(0, 560, 0)
	_, up := atmoGlow(eye, mathx.V3(0, 1, 0), mathx.Vec3{}, sun, td)
	_, horiz := atmoGlow(eye, mathx.V3(1, 0, 0), mathx.Vec3{}, sun, td)
	if !(up < 0.3 && horiz > 2*up) {
		t.Errorf("inside view: up %v, horizon %v", up, horiz)
	}
	dir := mathx.V3(1, 0, 0)
	_, out := atmoGlow(mathx.V3(0, 700.01, 0), dir, mathx.Vec3{}, sun, td)
	_, in := atmoGlow(mathx.V3(0, 699.99, 0), dir, mathx.Vec3{}, sun, td)
	if math.Abs(out-in) > 0.01 {
		t.Errorf("pop at the shell top: %v vs %v", out, in)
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
		t.Errorf("terminator color %v should be orange (R > B)", c)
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
	eye := mathx.V3(0, 0, -5000)
	dir := func(x float64) mathx.Vec3 { return mathx.V3(x, 0, 5000).Norm() }
	_, dayS := atmoGlow(eye, dir(520), mathx.Vec3{}, sun, td)
	_, nightS := atmoGlow(eye, dir(-520), mathx.Vec3{}, sun, td)
	if !(dayS > 3*nightS && nightS > 0) {
		t.Errorf("day limb %.3f vs night limb %.3f: want day >> night > 0", dayS, nightS)
	}
	td.Atmosphere = protocol.Atmosphere{}
	if _, s := atmoGlow(eye, dir(520), mathx.Vec3{}, sun, td); s != 0 {
		t.Errorf("airless glow %.3f", s)
	}
}

func TestAtmoShaderConstantsFilled(t *testing.T) {
	for _, k := range []string{"SAMPLES", "SCALE", "GAIN", "NIGHT_FLOOR", "NIGHT_FACTOR", "DAY_LO", "DAY_HI", "SUNSET"} {
		if strings.Contains(atmoFS, k) {
			t.Errorf("placeholder %s left in shader", k)
		}
	}
}
