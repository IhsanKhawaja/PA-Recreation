package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestShadowOffsetAwayFromSun(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	sun := mathx.V3(1, 1, 0).Norm()
	sb := shadowFor(protocol.DefInfo{Radius: 4}, up, sun)
	if sb.away.X >= -0.99 || math.Abs(sb.away.Y) > 1e-9 {
		t.Fatalf("away = %v, want -X (sun is toward +X)", sb.away)
	}
	if sb.offset <= 0 || sb.offset > shadowOffsetK*sb.radius {
		t.Fatalf("offset %v out of (0, %v]", sb.offset, shadowOffsetK*sb.radius)
	}
	// Sun overhead: no shift. Low sun: a bigger shift.
	if o := shadowFor(protocol.DefInfo{Radius: 4}, up, up).offset; o != 0 {
		t.Fatalf("overhead sun offset = %v, want 0", o)
	}
	low := shadowFor(protocol.DefInfo{Radius: 4}, up, mathx.V3(1, 0.3, 0).Norm())
	if low.offset <= sb.offset {
		t.Fatalf("low sun offset %v not larger than %v", low.offset, sb.offset)
	}
}

func TestShadowSizeAndFade(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	day := shadowFor(protocol.DefInfo{Radius: 4}, up, up)
	if day.radius != 4*shadowRadiusUnit || math.Abs(day.alpha-shadowAlpha) > 1e-9 {
		t.Fatalf("day blob %+v", day)
	}
	st := shadowFor(protocol.DefInfo{Radius: 4, Kind: protocol.DefStructure}, up, up)
	if st.radius != 4*shadowRadiusStruct {
		t.Fatalf("structure radius %v", st.radius)
	}
	air := shadowFor(protocol.DefInfo{Radius: 4, Layer: protocol.LayerAir}, up, up)
	if air.radius >= day.radius || air.alpha >= day.alpha || air.alpha <= 0 {
		t.Fatalf("air blob %+v should be smaller and fainter than %+v", air, day)
	}
	// Night side: gone. Terminator: partial.
	if n := shadowFor(protocol.DefInfo{Radius: 4}, up, mathx.V3(0, -1, 0)); n.alpha != 0 {
		t.Fatalf("night alpha %v, want 0", n.alpha)
	}
	mid := shadowFor(protocol.DefInfo{Radius: 4}, up, mathx.V3(1, 0.12, 0).Norm())
	if mid.alpha <= 0 || mid.alpha >= day.alpha {
		t.Fatalf("terminator alpha %v not between 0 and %v", mid.alpha, day.alpha)
	}
	if z := shadowFor(protocol.DefInfo{}, up, up); z.radius <= 0 {
		t.Fatalf("zero-radius def gets radius %v", z.radius)
	}
}

// L1: the brightness knobs stay at the agreed proportions of the old values. The
// night is bright enough to play in since the recorded match, and still a night.
func TestBrightnessConstants(t *testing.T) {
	const oldFog, oldTerrain, oldUnits = 0.45, 0.15, 0.22
	if lightExposure < 1.03 || lightExposure > 1.07 {
		t.Fatalf("lightExposure %v, want ~1.05", lightExposure)
	}
	for _, c := range []struct {
		name     string
		now, old float64
	}{{"terrain night", ambientTerrain, oldTerrain}, {"unit night", ambientUnits, oldUnits}} {
		if r := c.now * lightExposure / c.old; r < 2.4 || r > 3 {
			t.Errorf("%s is %.3fx its first brightness, want ~2.7x", c.name, r)
		}
		if c.now >= 0.6 {
			t.Errorf("%s ambient %v is no longer a night floor", c.name, c.now)
		}
	}
	// Fog darkening (the fraction lost) is ~35% weaker.
	if r := (1 - fogLight*lightExposure) / (1 - oldFog); r < 0.62 || r > 0.68 {
		t.Errorf("fog loss is %.3fx the old one, want ~0.65x", r)
	}
	if fogLight >= 1 || fogLight <= oldFog {
		t.Errorf("fogLight %v out of range", fogLight)
	}
}

// S3: planar shadow projection.

func TestShadowProjectionNoonStraightDown(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	g := mathx.V3(3, 10, -4)
	m := shadowProjection(g, up, up)
	p := m.apply(g.Add(up.Scale(8)))
	if math.Hypot(p.X-g.X, p.Z-g.Z) > 1e-9 {
		t.Fatalf("noon shadow of a point overhead = %v, want straight under it at %v", p, g)
	}
	if h := p.Y - g.Y; h < 0 || h > shadowLift+shadowFlatten*8+1e-9 {
		t.Fatalf("shadow height above ground %v, want flat", h)
	}
}

func shadowLen(sunElevDeg float64) float64 {
	up := mathx.V3(0, 1, 0)
	e := sunElevDeg * math.Pi / 180
	sun := mathx.V3(math.Cos(e), math.Sin(e), 0)
	p := shadowProjection(mathx.Vec3{}, up, sun).apply(mathx.V3(0, 10, 0))
	if p.X > 1e-9 { // must fall away from the sun (-X)
		return -1
	}
	return -p.X
}

func TestShadowLengthGrowsAndClamps(t *testing.T) {
	l60, l30, l10 := shadowLen(60), shadowLen(30), shadowLen(10)
	if !(l60 > 0 && l30 > l60 && l10 > l30) {
		t.Fatalf("lengths 60/30/10 deg = %v %v %v, want increasing", l60, l30, l10)
	}
	if math.Abs(l30-10/math.Tan(30*math.Pi/180)) > 1e-6 {
		t.Fatalf("30 deg length %v, want height/tan", l30)
	}
	maxLen := 10 / shadowMinCos
	for _, e := range []float64{5, 1, 0, -10} {
		if l := shadowLen(e); l > maxLen+1e-9 {
			t.Fatalf("elevation %v: length %v exceeds clamp %v", e, l, maxLen)
		}
	}
}

func TestShadowTerminatorFade(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	at := func(elevDeg float64) float64 {
		e := elevDeg * math.Pi / 180
		return shadowFor(protocol.DefInfo{Radius: 4}, up, mathx.V3(math.Cos(e), math.Sin(e), 0)).alpha
	}
	if a := at(60); math.Abs(a-shadowAlpha) > 1e-9 {
		t.Fatalf("day alpha %v, want %v", a, shadowAlpha)
	}
	if a := at(0); a != 0 {
		t.Fatalf("terminator alpha %v, want 0", a)
	}
	if a, b := at(5), at(10); !(a > 0 && b > a) {
		t.Fatalf("fade not monotonic: %v %v", a, b)
	}
	if shadowLevel(0) != 0 || shadowLevel(1) != shadowLevels {
		t.Fatal("shadowLevel endpoints")
	}
}

// An aircraft's shadow lies on the ground, where the sun puts it, and not on a
// plane under its belly.
func TestAircraftShadowOnTheGround(t *testing.T) {
	info := *defInfo(defs.AirTitan)
	for _, deg := range []float64{0, 30, 50} {
		a := deg * math.Pi / 180
		sun := mathx.V3(math.Sin(a), math.Cos(a), 0)
		at := mathx.V3(0, 545, 0)
		v := makeView(protocol.UnitState{ID: 1, Def: info.ID, Built: 1}, info, at, at, mathx.V3(0, 0, 1))
		g, up, ok := shadowGround(&v, sun, func(mathx.Vec3) (float64, bool) { return 500, true })
		if !ok || math.Abs(g.Len()-500) > 0.5 || math.Abs(up.Len()-1) > 1e-9 {
			t.Errorf("sun %v off the zenith: shadow at height %v", deg, g.Len()-500)
		}
		if off := v.local.Sub(g).Cross(sun).Len(); off > 1 {
			t.Errorf("sun %v off the zenith: %v off the light's way", deg, off)
		}
	}
	at := mathx.V3(0, 600, 0)
	v := makeView(protocol.UnitState{ID: 1, Def: info.ID, Built: 1}, info, at, at, mathx.V3(0, 0, 1))
	if _, _, ok := shadowGround(&v, mathx.V3(0.9, 0.436, 0), func(mathx.Vec3) (float64, bool) { return 500, true }); ok {
		t.Error("a shadow although the light passes the planet by")
	}
}
