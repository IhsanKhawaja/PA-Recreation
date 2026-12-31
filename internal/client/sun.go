package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The sun (S1). The sim puts it at the system origin and, with Config.Sun,
// the home planet orbits it. It is not a body in the snapshot; the client
// draws it and lights everything from it. Pure logic, no raylib calls; the
// shader in shader.go mirrors sunLight.

const (
	sunRadiusFactor = 2.5   // drawn sun radius / home planet radius
	sunFallbackDist = 24.0  // home radii from the home planet when it sits at the origin (sim -sun=false)
	maxOccluders    = 4     // bodies that can cast shadows on the one that is drawn (shader array size)
	selfShadowSkip  = 1.2   // a body casts no shadow on points within this many of its radii (its own night side is Lambert's job)
	minPenumbra     = 0.03  // shadow edge half-width floor, in occluder radii
	penumbraScale   = 0.5   // the drawn sun is huge (6 degrees); half its angular size keeps eclipse shadows readable instead of a planet-wide dimming
	ambientTerrain  = 0.38  // night-side brightness of planets in the Classic look (0.164 before the moonlight)
	ambientUnits    = 0.56  // and of units and structures there, kept readable (was 0.241)
	ambientLook     = 0.241 // the night sky on Low and High; what lights the ground there is the moon:
	moonGround      = 1.3   // moonlight on the night side of planets (moonlight in lookshaders.go) ...
	moonPale        = 0.5   // ... in which the ground loses this much of its color ...
	moonUnits       = 2.0   // ... and on units and buildings, which have to stand out there
	ambientStudio   = 0.3   // icons, the lineup and the selection panel: the old flat look
	termLo, termHi  = -0.1, 0.3
	// lightExposure scales all lighting (L1): +5% everywhere. The ambient
	// floors above are on top of it.
	lightExposure = 1.05
	// sunPeakScale (L3) trims the sun-lit term by 5%; ambient is untouched.
	sunPeakScale = 0.95
)

// LookSunDir, if set, is the fixed direction of the sun from the home planet.
var LookSunDir *mathx.Vec3

// demoSunAngle is Config.DemoSunAngle (-demo-sun), -1 normally.
var demoSunAngle = -1.0

// studioSunDir is the fixed light direction for model previews (icons, the
// lineup) and, from the home planet, the sun's direction when the home
// planet does not orbit (it is then at the origin, where the sun would be).
var studioSunDir = mathx.V3(0.6, 0.5, 0.62).Norm()

// sunPosition returns where the sun is in system coordinates for snapshot
// s: the origin when the home planet orbits it, else a fixed point far
// from the (still) home planet along studioSunDir.
func sunPosition(s protocol.Snapshot) mathx.Vec3 {
	if len(s.Bodies) == 0 {
		return studioSunDir.Scale(1e6)
	}
	home := s.Bodies[0]
	if LookSunDir != nil { // staged look shots (lookstage.go)
		return home.Pos.Add(LookSunDir.Scale(sunFallbackDist * home.Radius))
	}
	if demoSunAngle >= 0 {
		for _, u := range s.Units {
			if u.Owner == 1 && u.Body == home.ID {
				up := u.Pos.Norm()
				a := demoSunAngle * math.Pi / 180
				dir := up.Scale(math.Cos(a)).Add(up.AnyPerp().Norm().Scale(math.Sin(a)))
				return home.Pos.Add(dir.Scale(sunFallbackDist * home.Radius))
			}
		}
	}
	if home.Pos.Len() > 3*home.Radius {
		return mathx.Vec3{}
	}
	return home.Pos.Add(studioSunDir.Scale(sunFallbackDist * home.Radius))
}

// A match begins in daylight for everybody. The starts are far apart, so the sun can't
// stand over all of them, and in every second match the player's own was in the dark.
// For the first minutes the night side is as bright as the day. Then night falls there.
// It goes by the tick, so all copies of a match show the same.
const (
	openingDay  = 3 * 60 // seconds until night begins to fall
	openingDusk = 3 * 60 // and how long that takes
)

func openingAt(seconds float64) float64 {
	return 1 - smoothstep(openingDay, openingDay+openingDusk, seconds)
}

// openingLight is how much daylight the night side has now, 0..1: none in the menus, in
// scenes with a sun of their own and in the view of the whole system.
func (a *App) openingLight() float64 {
	if a.menuOn() || LookSunDir != nil || demoSunAngle >= 0 {
		return 0
	}
	return openingAt(float64(a.curr.Tick)/float64(max(a.cfg.TickRate, 1))) * (1 - mathx.Clamp(a.sys.mix, 0, 1))
}

// sunRadius is the drawn (and penumbra-casting) radius of the sun.
func sunRadius(s protocol.Snapshot) float64 {
	if len(s.Bodies) == 0 {
		return 1
	}
	return sunRadiusFactor * s.Bodies[0].Radius
}

// sunDirAt is the unit direction from p toward the sun at sun.
func sunDirAt(sun, p mathx.Vec3) mathx.Vec3 { return sun.Sub(p).Norm() }

// occluder is a shadow-casting sphere in system coordinates.
type occluder struct {
	center mathx.Vec3
	radius float64
}

// terminator is the diffuse term for n·L = d: zero well into the night,
// a soft ramp across the terminator, Lambert-like on the day side.
func terminator(d float64) float64 {
	t := mathx.Clamp((d-termLo)/(termHi-termLo), 0, 1)
	return t * t * (3 - 2*t) * (0.4 + 0.6*math.Max(d, 0))
}

// shadowAt is how much sunlight reaches p past the occluders (1 = all,
// 0 = umbra). Each sphere between p and the sun darkens p when the ray to
// the sun passes within its radius; the edge is softened by the sun's
// angular size (penumbra grows with distance to the occluder).
func shadowAt(p, sun mathx.Vec3, sunR float64, occ []occluder) float64 {
	toSun := sun.Sub(p)
	dist := toSun.Len()
	if dist == 0 {
		return 1
	}
	l := toSun.Scale(1 / dist)
	ang := sunR / dist // the sun's angular radius from p
	lit := 1.0
	for _, o := range occ {
		c := o.center.Sub(p)
		t := c.Dot(l)
		if t <= 0 || c.Len() < selfShadowSkip*o.radius {
			continue
		}
		miss := c.Sub(l.Scale(t)).Len()
		w := math.Max(float64(t*ang)*penumbraScale, minPenumbra*o.radius)
		lit *= smoothstep(o.radius-w, o.radius+w, miss)
	}
	return lit
}

// sunLight is the brightness of a surface with normal n at p (the shader's
// lighting, without the tint and emissive mix).
func sunLight(n, p, sun mathx.Vec3, sunR, ambient float64, occ []occluder) float64 {
	d := n.Norm().Dot(sunDirAt(sun, p))
	return ambient + (1-ambient)*terminator(d)*shadowAt(p, sun, sunR, occ)
}

func smoothstep(e0, e1, x float64) float64 {
	t := mathx.Clamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

// sunPlacement is where to draw a sun of radius r at sun, seen from cam,
// so that it is inside the far clip plane: unchanged if it fits within
// maxDist, else moved along the view ray to maxDist and shrunk to keep its
// apparent size (a sky object, like a skybox).
func sunPlacement(cam, sun mathx.Vec3, r, maxDist float64) (mathx.Vec3, float64) {
	off := sun.Sub(cam)
	d := off.Len()
	if d+r <= maxDist || d == 0 {
		return sun, r
	}
	k := maxDist / (d + r)
	return cam.Add(off.Scale(k)), r * k
}

// orbitRing returns n+1 points (closed) of the circle through a body at
// rel (relative to center) moving with relative velocity vel: radius |rel|,
// in the plane of rel and vel. nil if the body does not move.
func orbitRing(center, rel, vel mathx.Vec3, n int) []mathx.Vec3 {
	normal := rel.Cross(vel)
	if normal.Len() == 0 || n < 3 {
		return nil
	}
	u := rel
	v := normal.Norm().Cross(rel)
	pts := make([]mathx.Vec3, 0, n+1)
	for i := 0; i <= n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		pts = append(pts, center.Add(u.Scale(math.Cos(a))).Add(v.Scale(math.Sin(a))))
	}
	return pts
}

// sceneOccluders lists the bodies of s at their interpolated positions
// (pos(id)) that can cast a shadow on focus or near it, at most maxOccluders: focus itself,
// then those closest to being between it and the sun.
func sceneOccluders(s protocol.Snapshot, focus protocol.BodyID, sun mathx.Vec3, pos func(protocol.BodyID) mathx.Vec3) []occluder {
	var occ []occluder
	var off []float64 // how far each is from that
	at := pos(focus)
	toSun := sunDirAt(sun, at)
	for _, b := range s.Bodies {
		if b.Gone(s.Tick) {
			continue
		}
		o := occluder{center: pos(b.ID), radius: b.Radius}
		rel := o.center.Sub(at)
		miss := -1.0
		if b.ID != focus {
			miss = rel.AngleTo(toSun)
			if rel.Dot(rel) > sun.Sub(at).LenSq() { // behind the sun
				miss = math.Pi
			}
		}
		i := len(occ)
		for i > 0 && off[i-1] > miss {
			i--
		}
		occ, off = slices.Insert(occ, i, o), slices.Insert(off, i, miss)
	}
	return occ[:min(len(occ), maxOccluders)]
}
