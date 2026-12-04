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
// above the horizon from close up). Units and decals are never covered.
//
// The air thins with altitude (atmoDensity): exponential, and pulled to
// exactly 0 at the shell top, so the edge against space is a soft gradient
// like the sun's glow, not a line. Per pixel the shader sums the density
// along the view ray in atmoSamples steps (optical depth), weighting each
// step by its own sun angle: blue by day, orange at the terminator, a faint
// rim at night.
//
// The shader (atmospheredraw.go) does the per-pixel math below; this file is
// the pure Go mirror that the tests check. Keep the two in step.

const (
	atmoNightFloor  = 0.10 // share of the glow left on the night side (a faint rim)
	atmoDayLo       = -0.25
	atmoDayHi       = 0.35  // sun-side weighting: n·L from night to full day
	atmoSunsetLo    = -0.10 // n·L where the orange terminator band starts ...
	atmoSunsetHi    = 0.40  // ... and where it has turned fully blue
	atmoScale       = 5.0   // density falls as exp(-atmoScale · altitude/top)
	atmoGain        = 2.5   // strength = 1 - exp(-gain · depth/grazing depth)
	atmoSamples     = 16    // integration steps per pixel
	atmoSegments    = 64    // shell sphere rings and slices
	atmoNightFactor = 0.35  // night rim color = day color times this
)

// atmoSunset is the color of the air near the terminator.
var atmoSunset = mathx.V3(1.0, 0.45, 0.2)

// atmoShell returns the inner (sea level) and outer (shell top) radius of
// td's atmosphere, and false if the body is airless.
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

// atmoDensity is the air density at height alt above the inner radius, for
// a shell top at top above it: 1 at the surface, falling exponentially, and
// smoothly to exactly 0 (zero slope too) at the top.
func atmoDensity(alt, top float64) float64 {
	if alt >= top {
		return 0
	}
	x := math.Max(alt, 0) / top
	fade := 1 - x
	return float64(math.Exp(-float64(atmoScale*x)) * fade * fade)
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

// atmoSample is the result of integrating one view ray through the air.
type atmoSample struct {
	depth float64    // optical depth: ∫ density ds
	lit   float64    // ∫ density · sun weight ds
	color mathx.Vec3 // ∫ density · sun weight · color ds
}

// atmoIntegrate sums the air along the ray from origin along dir (unit)
// until it leaves the shell or hits the ground, in atmoSamples midpoint
// steps. sun is the sun position and day the day-side color; with
// day = zero only depth is meaningful.
func atmoIntegrate(origin, dir, center, sun mathx.Vec3, inner, outer float64, day mathx.Vec3) atmoSample {
	var s atmoSample
	t0, t1, ok := raySphere(origin, dir, center, outer)
	if !ok || t1 <= 0 {
		return s
	}
	t0 = math.Max(t0, 0)
	if g0, _, hit := raySphere(origin, dir, center, inner); hit && g0 > t0 {
		t1 = math.Min(t1, g0)
	}
	if t1 <= t0 {
		return s
	}
	top := outer - inner
	ds := (t1 - t0) / atmoSamples
	for i := range atmoSamples {
		p := origin.Add(dir.Scale(t0 + float64(ds*(float64(i)+0.5))))
		rel := p.Sub(center)
		r := rel.Len()
		rho := float64(atmoDensity(r-inner, top) * ds)
		mu := rel.Scale(1 / r).Dot(sunDirAt(sun, p))
		w := float64(rho * atmoSunWeight(mu))
		s.depth += rho
		s.lit += w
		s.color = s.color.Add(atmoColor(mu, day).Scale(w))
	}
	return s
}

// atmoGrazingDepth is the optical depth of a ray from far outside that just
// grazes the inner sphere: the deepest view through the air from space. It
// normalises the glow so the limb reaches nearly full strength.
func atmoGrazingDepth(inner, outer float64) float64 {
	half := math.Sqrt(float64(outer*outer) - float64(inner*inner))
	origin := mathx.V3(inner, 0, -2*half)
	s := atmoIntegrate(origin, mathx.V3(0, 0, 1), mathx.Vec3{}, mathx.Vec3{}, inner, outer, mathx.Vec3{})
	return s.depth
}

// atmoStrength shapes a ray's optical depth (relative to the grazing depth)
// into glow strength 0..1, saturating softly.
func atmoStrength(rel float64) float64 {
	return (1 - math.Exp(-float64(atmoGain*rel))) / (1 - math.Exp(-atmoGain))
}

// tiltFarDist is the camera distance (from the body center) where the
// zoom tilt reaches its far value: twice the altitude halfway between the air
// and orbital layers (CAM6). 0 if the terrain carries no layer altitudes.
func tiltFarDist(td protocol.TerrainData, radius float64) float64 {
	if td.CamAirAltitude <= 0 || td.CamOrbitAltitude <= 0 {
		return 0
	}
	return radius + float64(td.CamAirAltitude+td.CamOrbitAltitude) // CAM6: 2 x the halfway altitude
}

// atmoSunWeight is the brightness factor where the air's up vector and the
// sun direction have dot product mu: 1 by day, atmoNightFloor at night.
func atmoSunWeight(mu float64) float64 {
	return atmoNightFloor + float64((1-atmoNightFloor)*smoothstep(atmoDayLo, atmoDayHi, mu))
}

// atmoColor is the scattering color at sun angle mu for day color day:
// orange at the terminator, day blue in full sun, a dim blue at night.
func atmoColor(mu float64, day mathx.Vec3) mathx.Vec3 {
	t := smoothstep(atmoSunsetLo, atmoSunsetHi, mu)
	lit := atmoSunset.Lerp(day, t)
	night := day.Scale(atmoNightFactor)
	return night.Lerp(lit, smoothstep(atmoDayLo, 0.05, mu))
}

// atmoGlow is the full per-pixel result: additive color and strength (alpha)
// for a ray from eye along dir through td's air at center, sun at sun.
func atmoGlow(eye, dir, center, sun mathx.Vec3, td protocol.TerrainData) (col mathx.Vec3, strength float64) {
	inner, outer, ok := atmoShell(td)
	if !ok {
		return mathx.Vec3{}, 0
	}
	s := atmoIntegrate(eye, dir, center, sun, inner, outer, td.Atmosphere.Color)
	if s.depth <= 0 || s.lit <= 0 {
		return mathx.Vec3{}, 0
	}
	rel := s.depth / atmoGrazingDepth(inner, outer)
	strength = float64(td.Atmosphere.Density*atmoStrength(rel)) * (s.lit / s.depth)
	return s.color.Scale(1 / s.lit), mathx.Clamp(strength, 0, 1)
}
