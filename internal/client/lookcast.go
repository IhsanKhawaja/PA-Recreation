package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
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
	castReach = 2.5
)

func newSunMaps(sun, planet, focus mathx.Vec3, dist float64) sunMaps {
	x := mathx.V3(0, 1, 0).ProjectOnPlane(sun)
	if x.LenSq() < 1e-6 {
		x = sun.AnyPerp()
	}
	y := x.Norm()
	s := sunMaps{to: sun, x: y.Cross(sun), y: y}
	s.near = s.place(planet, focus, mathx.Clamp(dist*0.95, 24, 420))
	s.wide = s.place(planet, focus, mathx.Clamp(dist*4.2, 110, 1100))
	return s
}

// lowSunMap is newSunMaps for Low, whose one map (near) covers what lies between
// High's two. Only units are in it: the ground and the sea take their shadows
// from there, so those lie on every slope and over every edge.
func lowSunMap(sun, planet, focus mathx.Vec3, dist float64) sunMaps {
	s := newSunMaps(sun, planet, focus, dist)
	s.near = s.place(planet, focus, mathx.Clamp(dist*2.4, 60, 620))
	return s
}

// place is a map around focus.
func (s *sunMaps) place(planet, focus mathx.Vec3, half float64) sunMap {
	m, local := sunMap{half: half}, focus.Sub(planet)
	// Snap to whole shadow texels so edges do not crawl as the camera moves.
	snap := func(d mathx.Vec3) mathx.Vec3 { return d.Scale(math.Round(local.Dot(d)/m.texel()) * m.texel()) }
	m.center = planet.Add(snap(s.x)).Add(snap(s.y)).Add(s.to.Scale(local.Dot(s.to)))
	return m
}

// texel is the size of one of the map's pixels in planet units.
func (m *sunMap) texel() float64 { return 2 * m.half / shadowTexels }

// off is how far p lies from the middle of the map, along its worse axis.
func (m *sunMap) off(s *sunMaps, p mathx.Vec3) float64 {
	d := p.Sub(m.center)
	return max(math.Abs(d.Dot(s.x)), math.Abs(d.Dot(s.y)))
}

// holds reports whether something at p, r across each way, shows in m.
func (m *sunMap) holds(s *sunMaps, p mathx.Vec3, r float64) bool { return m.off(s, p)-r < m.half }

// castsFar reports whether it must be in the wide map: part of its shadow
// may fall where the tight map does not have the only word, now or in the next
// frame, when the camera has moved a little and the map is used again.
func (s *sunMaps) castsFar(p mathx.Vec3, r float64) bool {
	return s.wide.holds(s, p, r) && s.near.off(s, p)+r+sunMapReach*s.wide.texel() > sunMapCore*s.near.half-2*farMoved*s.wide.half
}

// farShadows is the wide shadow map as it was last drawn. Its shadows lie far
// from what the player looks at, and nothing there moves far in a
// frame, so it is drawn every second frame only while the camera is calm.
type farShadows struct {
	drawn  bool // there is one, and it is from the frame before
	kept   bool // this frame uses it again
	casts  sunMaps
	body   protocol.BodyID
	planet mathx.Vec3 // where that was
	vp     rl.Matrix
}

const (
	farMoved = 0.004    // the camera's focus may be this far from the map's, in half widths
	farSized = 0.02     // and the map this much larger or smaller than it should be
	farSun   = 1 - 1e-7 // cosine of how far the sun may have turned
)

// keep reports whether the map does for now's frame too, with the planet at
// planet, and puts it in now if so.
func (f *farShadows) keep(now *sunMaps, body protocol.BodyID, planet mathx.Vec3) bool {
	f.kept = false
	if !f.drawn || f.body != body {
		return false
	}
	f.drawn = false // the next frame draws it again
	by := planet.Sub(f.planet)
	was := f.casts.wide
	was.center = was.center.Add(by)
	if f.casts.to.Dot(now.to) < farSun || math.Abs(was.half/now.wide.half-1) > farSized || was.center.Dist(now.wide.center) > farMoved*was.half {
		return false
	}
	now.wide, f.kept = was, true
	f.vp = rl.MatrixMultiply(rl.MatrixTranslate(float32(-by.X), float32(-by.Y), float32(-by.Z)), f.vp) // it goes with its planet
	f.planet = planet
	return true
}

// took notes that the map was drawn for casts, with the sun's view vp.
func (f *farShadows) took(casts sunMaps, body protocol.BodyID, planet mathx.Vec3, vp rl.Matrix) {
	*f = farShadows{drawn: true, casts: casts, body: body, planet: planet, vp: vp}
}
