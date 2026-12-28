package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// High draws the scene twice from the sun: into a tight shadow map around
// what the camera looks at and a wide one around that. The shaders take the
// tight one's word where it reaches and the wide one's elsewhere, so nearly
// everything needs to be in only one of the two.

// sunMap is the square one shadow map covers, seen from the sun.
type sunMap struct {
	center mathx.Vec3 // world space
	half   float64
}

type sunMaps struct {
	to, x, y   mathx.Vec3 // toward the sun, and the maps' axes
	near, wide sunMap
}

const (
	// sunMapCore is the part of a map the shaders use by itself (tapShadow
	// fades it out from 0.88 of the way to the edge).
	sunMapCore = 0.88
	// sunMapReach is how many texels beside a point its shadow is looked up
	// at most: up to 4.2 along the ground's slope and 2.6 for soft edges.
	sunMapReach = 7
	// castReach is how far a model reaches from its middle at most, in
	// footprint radii.
	castReach = 2.3
)

func newSunMaps(sun, planet, focus mathx.Vec3, dist float64) sunMaps {
	x := mathx.V3(0, 1, 0).ProjectOnPlane(sun)
	if x.LenSq() < 1e-6 {
		x = sun.AnyPerp()
	}
	y := x.Norm()
	s := sunMaps{to: sun, x: y.Cross(sun), y: y}
	local := focus.Sub(planet)
	place := func(half float64) sunMap {
		m := sunMap{half: half}
		// Snap to whole shadow texels so edges do not crawl as the camera moves.
		snap := func(d mathx.Vec3) mathx.Vec3 { return d.Scale(math.Round(local.Dot(d)/m.texel()) * m.texel()) }
		m.center = planet.Add(snap(s.x)).Add(snap(s.y)).Add(sun.Scale(local.Dot(sun)))
		return m
	}
	s.near = place(mathx.Clamp(dist*0.95, 24, 420))
	s.wide = place(mathx.Clamp(dist*4.2, 110, 1100))
	return s
}

// texel is the size of one of the map's pixels in planet units.
func (m *sunMap) texel() float64 { return 2 * m.half / lookShadowSize }

// off is how far p lies from the middle of the map, along its worse axis.
func (m *sunMap) off(s *sunMaps, p mathx.Vec3) float64 {
	d := p.Sub(m.center)
	return max(math.Abs(d.Dot(s.x)), math.Abs(d.Dot(s.y)))
}

// holds reports whether something at p, r across each way, shows in m.
func (m *sunMap) holds(s *sunMaps, p mathx.Vec3, r float64) bool { return m.off(s, p)-r < m.half }

// castsFar reports whether it must be in the wide map: part of its shadow
// may fall where the tight map does not have the only word.
func (s *sunMaps) castsFar(p mathx.Vec3, r float64) bool {
	return s.wide.holds(s, p, r) && s.near.off(s, p)+r+sunMapReach*s.wide.texel() > sunMapCore*s.near.half
}
