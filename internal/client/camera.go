package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// OrbitCamera circles a target at a given distance. Its orientation is an
// orthonormal frame (Dir, Up), not clamped yaw/pitch (CAM3): Dir is the unit
// vector from the target to the camera, Up the screen-up direction. Rotations
// turn both vectors, so the camera can go over the poles and end up upside down.
type OrbitCamera struct {
	Target  rl.Vector3
	Dir     rl.Vector3 // unit, target -> camera
	Up      rl.Vector3 // unit, perpendicular to Dir
	Dist    float64
	MinDist float64
	MaxDist float64
	Radius  float64 // body radius: the tilt pivots on the surface point below the camera
	Tilt    float64 // radians off straight-down at max zoom-out (CAM2); zooming in tilts further (CAM5)
	TiltOff float64 // user tilt added to the automatic tilt, radians
	// TiltFar (AT1) is the camera distance where the tilt has eased all the
	// way to Tilt: halfway between the body's air and orbital layers
	// (tiltFarDist). 0 = MaxDist, as in CAM5.
	TiltFar float64
}

// Tilt (CAM2): at 0 the camera looks straight down at the ground under the
// screen center. A tilt swings the camera around that ground point, toward
// the horizon. CAM3 keeps the default but no longer has a drag to change it.
const (
	defaultTilt = 4.5 * math.Pi / 180 // far view: 95% top-down (5% of 90°), never fully straight down (AT1)
	minTilt     = defaultTilt
	maxTilt     = 85 * math.Pi / 180 // 5 degrees under the local horizon: the view at closest zoom (CAM6)
)

// clampTilt keeps a tilt within [minTilt, maxTilt].
func clampTilt(t float64) float64 { return math.Max(minTilt, math.Min(maxTilt, t)) }

// zoomTilt (CAM5, AT1) is the tilt for a camera at dist: maxTilt at minDist,
// easing (quadratic) to base at farDist and holding base beyond it, so most
// of the leaning happens near the surface. off is added, and the total stays
// within [minTilt, maxTilt]: never above the horizon, never fully top-down.
func zoomTilt(base, off, dist, minDist, farDist float64) float64 {
	z := 1.0
	if farDist > minDist {
		z = math.Max(0, math.Min(1, (farDist-dist)/(farDist-minDist)))
	}
	return clampTilt(base + (maxTilt-base)*z*z + off)
}

// EffectiveTilt is the tilt used for drawing and picking.
func (c *OrbitCamera) EffectiveTilt() float64 {
	if c.Radius <= 0 {
		return c.Tilt
	}
	far := c.MaxDist
	if c.TiltFar > c.MinDist {
		far = math.Min(c.TiltFar, c.MaxDist)
	}
	return zoomTilt(c.Tilt, c.TiltOff, c.Dist, c.MinDist, far)
}

// rotDragRate is radians of camera rotation per pixel of right/middle drag.
const rotDragRate = 0.005

// SetYawPitch sets the orientation from yaw/pitch radians. Unlike the old
// clamped camera, a pitch past +-pi/2 is allowed and gives an upside-down view.
func (c *OrbitCamera) SetYawPitch(yaw, pitch float64) {
	cp, sp, cy, sy := math.Cos(pitch), math.Sin(pitch), math.Cos(yaw), math.Sin(yaw)
	c.Dir = rl.NewVector3(float32(cp*cy), float32(sp), float32(cp*sy))
	c.Up = rl.NewVector3(float32(-sp*cy), float32(cp), float32(-sp*sy))
	c.orthonormalize()
}

// Right is the screen-right unit vector.
func (c *OrbitCamera) Right() rl.Vector3 { return rl.Vector3CrossProduct(c.Up, c.Dir) }

// Rotate turns the camera frame about a unit axis by ang radians (Rodrigues).
func (c *OrbitCamera) Rotate(axis rl.Vector3, ang float64) {
	if ang == 0 {
		return
	}
	c.Dir, c.Up = rotateAbout3(c.Dir, axis, ang), rotateAbout3(c.Up, axis, ang)
	c.orthonormalize()
}

func rotateAbout3(v, k rl.Vector3, ang float64) rl.Vector3 {
	cs, sn := float32(math.Cos(ang)), float32(math.Sin(ang))
	t := rl.Vector3Add(rl.Vector3Scale(v, cs), rl.Vector3Scale(rl.Vector3CrossProduct(k, v), sn))
	return rl.Vector3Add(t, rl.Vector3Scale(k, rl.Vector3DotProduct(k, v)*(1-cs)))
}

// orthonormalize removes float drift: Dir stays, Up is made perpendicular.
func (c *OrbitCamera) orthonormalize() {
	c.Dir = rl.Vector3Normalize(c.Dir)
	c.Up = rl.Vector3Normalize(rl.Vector3Subtract(c.Up, rl.Vector3Scale(c.Dir, rl.Vector3DotProduct(c.Up, c.Dir))))
}

// Orbit moves the camera over the sphere like grabbing the world: a mouse
// drag of (dx, dy) radians. No pole limit.
func (c *OrbitCamera) Orbit(dx, dy float64) {
	c.Rotate(c.Up, -dx)
	c.Rotate(c.Right(), -dy)
}

// poleMargin keeps the camera this far off the poles while north stays up:
// right over one, every direction is south.
const poleMargin = 0.5 * math.Pi / 180

// latLon is where on the globe the camera hangs, in radians, off the poles.
func (c *OrbitCamera) latLon() (lat, lon float64) {
	lat = math.Asin(math.Max(-1, math.Min(1, float64(c.Dir.Y))))
	return offPole(lat), math.Atan2(float64(c.Dir.Z), float64(c.Dir.X))
}

func offPole(lat float64) float64 {
	return math.Max(poleMargin-math.Pi/2, math.Min(math.Pi/2-poleMargin, lat))
}

// Turn is Orbit with north up: sideways it goes along a parallel, and up or
// down it stops at the poles, so the view never ends up upside down.
func (c *OrbitCamera) Turn(dx, dy float64) {
	roll := c.roll()
	lat, lon := c.latLon()
	lon += dx / math.Max(math.Cos(lat), 0.2) // the same speed over the ground, but no spinning at the poles
	c.SetYawPitch(lon, offPole(lat+dy))
	c.Rotate(c.Dir, roll) // what Level hasn't taken out yet
}

// roll is how far the view is turned about its own axis from north up, radians.
func (c *OrbitCamera) roll() float64 {
	level := *c
	lat, lon := c.latLon()
	level.SetYawPitch(lon, lat)
	d := c.Dir
	return math.Atan2(float64(rl.Vector3DotProduct(d, rl.Vector3CrossProduct(level.Up, c.Up))), float64(rl.Vector3DotProduct(level.Up, c.Up)))
}

// levelRate is how fast a crooked view rights itself, 1/s.
const levelRate = 10.0

// Level turns the view toward north up for dt seconds. Infinite dt does it at once.
func (c *OrbitCamera) Level(dt float64) {
	lat, lon := c.latLon()
	roll := c.roll() * math.Exp(-levelRate*dt)
	c.SetYawPitch(lon, lat)
	if math.Abs(roll) > 1e-3 {
		c.Rotate(c.Dir, roll)
	}
}

// Pan moves the target in the view plane by (dx, dy) world units (right, up).
func (c *OrbitCamera) Pan(dx, dy float64) {
	c.Target = rl.Vector3Add(c.Target, rl.Vector3Add(rl.Vector3Scale(c.Right(), float32(dx)), rl.Vector3Scale(c.Up, float32(dy))))
}

// Position is the camera's eye position (before any tilt).
func (c *OrbitCamera) Position() rl.Vector3 {
	return rl.Vector3Add(c.Target, rl.Vector3Scale(c.Dir, float32(c.Dist)))
}

// NewOrbitCamera frames a body of the given radius.
func NewOrbitCamera(radius float64) OrbitCamera {
	c := OrbitCamera{
		Dist:    radius * 3.2,
		MinDist: radius * 1.12,
		MaxDist: radius * planetMaxZoom,
		Tilt:    defaultTilt,
		Radius:  radius,
	}
	c.SetYawPitch(0.6, 0.35)
	return c
}

// Reframe switches the camera to a body of radius newR from one of radius
// oldR: the distance keeps its ratio to the radius, and the zoom limits follow.
func (c *OrbitCamera) Reframe(oldR, newR float64) {
	if oldR <= 0 || newR <= 0 {
		return
	}
	fresh := NewOrbitCamera(newR)
	c.MinDist, c.MaxDist, c.Radius = fresh.MinDist, fresh.MaxDist, newR
	c.Dist = math.Max(c.MinDist, math.Min(c.MaxDist, c.Dist/oldR*newR))
}

// camControls is one frame's camera input. The keys come from the action
// map (actionmap.go), the speeds and toggles from Settings > General (U1).
// Camera controls are deliberately limited to the orbit actions (arrows by
// default; letters can't be bound to them), middle-drag, the wheel and edge
// panning: letter keys are reserved for build/unit hotkeys.
type camControls struct {
	left, right, up, down bool
	mouse                 bool    // read middle-drag, wheel and edge panning (false while a menu is open)
	pan                   bool    // middle-drag pans the target in the view plane (system view) instead of orbiting
	rotate, zoom          float64 // speed multipliers (1 = default)
	invertZoom, edgePan   bool
	northUp               bool // north stays up, and the poles are as far as it goes (Turn)
}

// edgeMargin is how close, in pixels, the cursor must be to the window edge to edge-pan.
const edgeMargin = 6

// edgeDirs says which way edge panning orbits for a cursor at mouse on a
// w x h window: dx -1 = left edge (like the left key), +1 = right; dy -1 =
// top (like up), +1 = bottom. A cursor outside the window doesn't pan.
func edgeDirs(mouse screenPt, w, h float64) (dx, dy int) {
	if mouse.X < 0 || mouse.Y < 0 || mouse.X > w || mouse.Y > h {
		return 0, 0
	}
	switch {
	case mouse.X <= edgeMargin:
		dx = -1
	case mouse.X >= w-edgeMargin:
		dx = 1
	}
	switch {
	case mouse.Y <= edgeMargin:
		dy = -1
	case mouse.Y >= h-edgeMargin:
		dy = 1
	}
	return dx, dy
}

// Update applies input for one frame. radius is the body's radius, so that
// orbit speed slows when the camera is close to the surface. It returns the
// wheel movement it applied (after invert), so callers can react to zoom.
func (c *OrbitCamera) Update(dt, radius float64, in camControls) (wheel float64) {
	// Angular speed proportional to altitude: the ground moves at a similar screen speed at every zoom.
	alt := math.Max(c.Dist-radius, radius*0.05)
	speed := alt / radius * in.rotate

	turn := c.Orbit
	if in.northUp {
		turn = c.Turn
	}
	left, right, up, down := in.left, in.right, in.up, in.down
	if in.mouse {
		if rl.IsMouseButtonDown(rl.MouseButtonMiddle) {
			d := rl.GetMouseDelta()
			if in.pan { // CAM3: ~1 world unit per pixel at the target depth
				k := c.Dist * 2 * math.Tan(22.5*math.Pi/180) / float64(rl.GetScreenHeight())
				dragCamera(c, float64(d.X), float64(d.Y), k, true)
			} else {
				turn(float64(d.X)*rotDragRate*speed, float64(d.Y)*rotDragRate*speed)
			}
		}
		if in.edgePan && rl.IsWindowFocused() {
			dx, dy := edgeDirs(mousePt(), float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
			left, right = left || dx < 0, right || dx > 0
			up, down = up || dy < 0, down || dy > 0
		}
	}
	key := 1.2 * speed * dt
	if left {
		turn(-key, 0)
	}
	if right {
		turn(key, 0)
	}
	if up {
		turn(0, -key)
	}
	if down {
		turn(0, key)
	}
	if w := float64(rl.GetMouseWheelMove()); in.mouse && w != 0 {
		if in.invertZoom {
			w = -w
		}
		wheel = w
		// Zoom by a fraction of the altitude so it feels the same near and far.
		c.Dist -= w * alt * 0.12 * in.zoom
	}
	c.Dist = math.Max(c.MinDist, math.Min(c.MaxDist, c.Dist))
	return wheel
}

// Camera3D returns the raylib camera for the current orbit.
func (c *OrbitCamera) Camera3D() rl.Camera3D {
	pos := c.Position()
	target := c.Target
	if tilt := c.EffectiveTilt(); tilt != 0 && c.Radius > 0 {
		// Pivot around the surface point under the camera: the camera swings
		// toward the screen-down side, still looking at that point.
		n, u := c.Dir, c.Up
		surf := rl.Vector3Add(c.Target, rl.Vector3Scale(n, float32(c.Radius)))
		h := float32(math.Max(c.Dist-c.Radius, 0))
		dir := rl.Vector3Subtract(rl.Vector3Scale(n, float32(math.Cos(tilt))), rl.Vector3Scale(u, float32(math.Sin(tilt))))
		pos, target = rl.Vector3Add(surf, rl.Vector3Scale(dir, h)), surf
	}
	return rl.Camera3D{
		Position:   pos,
		Target:     target,
		Up:         c.Up,
		Fovy:       45,
		Projection: rl.CameraPerspective,
	}
}
