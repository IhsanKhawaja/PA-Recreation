package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Atmospheres (AT1). A body whose TerrainData.Atmosphere has air gets a
// translucent shell drawn after the opaque world. Only the shell's back faces
// are drawn, with the depth test on and depth writes off, so the planet and
// everything on it occlude the shell: the glow shows only where the view ray
// passes through air and then out into space (the limb from orbit, the sky
// near the horizon from close up). Units and decals are never covered.
//
// The shader (atmospheredraw.go) does the per-pixel math below; this file is
// the pure Go mirror that the tests check. Keep the two in step.

const (
	atmoNightFloor  = 0.12 // share of the glow left on the night side (a faint rim)
	atmoDayLo       = -0.25
	atmoDayHi       = 0.35  // sun-side weighting: n·L from night to full day
	atmoSunsetLo    = -0.10 // n·L where the reddish terminator band starts ...
	atmoSunsetHi    = 0.40  // ... and where it has turned fully blue
	atmoChordGain   = 2.2   // 1-exp(-gain·chord): a soft, saturating limb profile
	atmoSegments    = 64    // shell sphere rings and slices
	atmoNightFactor = 0.35  // night rim color = day color times this, bluer
)

// atmoSunset is the color of the air near the terminator.
var atmoSunset = mathx.V3(1.0, 0.42, 0.22)

// atmoShell returns the inner (sea level) and outer (shell) radius of td's
// atmosphere, and false if the body is airless.
func atmoShell(td protocol.TerrainData) (inner, outer float64, ok bool) {
	a := td.Atmosphere
	if !a.HasAir() {
		return 0, 0, false
	}
	inner = td.SeaLevel // the lowest surface the view can reach
	if inner <= 0 {
		inner = td.Radius
	}
	outer = float64(td.Radius * (1 + a.Height))
	if outer <= inner {
		return 0, 0, false
	}
	return inner, outer, true
}

// raySphere returns the ray parameters where origin+t·dir (dir unit) enters
// and leaves the sphere at center with radius r, and false on a miss.
func raySphere(origin, dir, center mathx.Vec3, r float64) (t0, t1 float64, ok bool) {
	oc := origin.Sub(center)
	b := oc.Dot(dir)
	c := oc.Dot(oc) - float64(r*r)
	disc := float64(b*b) - c
	if disc < 0 {
		return 0, 0, false
	}
	s := math.Sqrt(disc)
	return -b - s, -b + s, true
}

// atmoChord is the length of air the ray from origin along dir (unit)
// crosses before it leaves the shell or hits the ground, as a fraction of the
// longest such path (a ray grazing the surface from outside: 2·√(outer²−inner²)).
// It also returns the point halfway along that path, where the shader samples
// the sun angle. 0 for rays that miss the shell. It is continuous as the
// camera moves into the shell, so there is no pop.
func atmoChord(origin, dir, center mathx.Vec3, inner, outer float64) (frac float64, mid mathx.Vec3) {
	t0, t1, ok := raySphere(origin, dir, center, outer)
	if !ok || t1 <= 0 {
		return 0, origin
	}
	t0 = math.Max(t0, 0)
	if g0, _, hit := raySphere(origin, dir, center, inner); hit && g0 > t0 {
		t1 = math.Min(t1, g0)
	}
	maxLen := float64(2 * math.Sqrt(float64(outer*outer)-float64(inner*inner)))
	frac = mathx.Clamp((t1-t0)/maxLen, 0, 1)
	return frac, origin.Add(dir.Scale(float64((t0 + t1) * 0.5)))
}

// atmoLimb shapes the chord fraction into glow strength 0..1: strongest along
// the limb, fading smoothly to 0 at the shell's edge.
func atmoLimb(frac float64) float64 {
	return (1 - math.Exp(-float64(atmoChordGain*frac))) / (1 - math.Exp(-atmoChordGain))
}

// atmoSunWeight is the brightness factor where the air's up vector and the
// sun direction have dot product mu: 1 by day, atmoNightFloor at night.
func atmoSunWeight(mu float64) float64 {
	return atmoNightFloor + float64((1-atmoNightFloor)*smoothstep(atmoDayLo, atmoDayHi, mu))
}

// atmoColor is the scattering color at sun angle mu for day color day:
// reddish at the terminator, day blue in full sun, a dim blue at night.
func atmoColor(mu float64, day mathx.Vec3) mathx.Vec3 {
	t := smoothstep(atmoSunsetLo, atmoSunsetHi, mu)
	lit := atmoSunset.Lerp(day, t)
	night := day.Scale(atmoNightFactor)
	return night.Lerp(lit, smoothstep(atmoDayLo, 0.05, mu))
}

// atmoGlow is the full per-pixel result: additive color and strength for
// a ray from eye along dir through td's air at center, sun at sun.
func atmoGlow(eye, dir, center, sun mathx.Vec3, td protocol.TerrainData) (col mathx.Vec3, strength float64) {
	inner, outer, ok := atmoShell(td)
	if !ok {
		return mathx.Vec3{}, 0
	}
	frac, mid := atmoChord(eye, dir, center, inner, outer)
	if frac <= 0 {
		return mathx.Vec3{}, 0
	}
	mu := mid.Sub(center).Norm().Dot(sunDirAt(sun, mid))
	return atmoColor(mu, td.Atmosphere.Color), float64(td.Atmosphere.Density * atmoLimb(frac) * atmoSunWeight(mu))
}
