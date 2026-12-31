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
	Tilt    float64 // radians off straight down that the view leans at least; 0 in a match
	TiltOff float64 // and more than it would by its height (leanAt)

	head heading // camheading.go
}

// The lean, as in Titans: the camera looks straight down on a planet until it is
// close above the ground, and then only a little toward the horizon, which never
// comes into view. Measured in footage on planets of 450 and 733 units: it begins at
// the same height over both, so it goes by the height and not by the planet's size
// (ASKS.md). The camera swings about the ground in the middle of the screen.
const (
	leanFrom = 400.0              // height over the ground where it begins, world units
	leanMost = 43 * math.Pi / 180 // what it comes to on the ground
	leanBend = 1.3
	maxTilt  = 85 * math.Pi / 180 // with TiltOff
)

// clampTilt keeps a tilt between straight down and just under the horizon.
func clampTilt(t float64) float64 { return math.Max(0, math.Min(maxTilt, t)) }

// leanAt is the lean of a camera h over the ground.
func leanAt(h float64) float64 {
	return leanMost * math.Pow(math.Max(0, 1-math.Max(0, h)/leanFrom), leanBend)
}

// EffectiveTilt is the tilt used for drawing and picking.
func (c *OrbitCamera) EffectiveTilt() float64 {
	if c.Radius <= 0 {
		return c.Tilt
	}
	return clampTilt(math.Max(c.Tilt, leanAt(c.Dist-c.Radius)) + c.TiltOff)
}

// rotDragRate is radians of camera rotation per pixel of right-drag (system view).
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

// Upright turns the view so that north is up, without moving the camera.
func (c *OrbitCamera) Upright() {
	c.SetYawPitch(math.Atan2(float64(c.Dir.Z), float64(c.Dir.X)), math.Asin(math.Max(-1, math.Min(1, float64(c.Dir.Y)))))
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
// default; letters can't be bound to them), middle-drag (camdrag.go), the
// wheel and edge panning: letter keys are reserved for build/unit hotkeys.
type camControls struct {
	left, right, up, down bool
	mouse                 bool    // read middle-drag, wheel and edge panning (false while a menu is open)
	drag, rotate, zoom    float64 // speed multipliers (1 = default)
	friction              float64 // how soon the view stops (camglide.go)
	invertZoom, edgePan   bool
	turn                  bool // Ctrl or Cmd: left and right turn the view, up and down zoom
	roll                  bool // Alt: a middle-drag turns the view
}

// edgeMargin is how close, in pixels, the cursor must be to the window edge to edge-pan.
const edgeMargin = 6

// edgeDirs says which way edge panning moves the view for a cursor at mouse on
// a w x h window: dx -1 = left edge (like the left key), +1 = right; dy -1 =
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

// How fast the view moves, over ground as wide as the camera is high.
const (
	keySpeed  = 1.2  // a second with the keys
	keyMost   = 1.6  // radians a second at most, about (panRate): four seconds around the planet
	edgeShare = 0.5  // of the keys' speed at the window's edge, where the cursor also gets by accident
	edgeMost  = 0.5  // radians a second at most there
	edgeRamp  = 0.35 // seconds until it is that fast
)

// altitude is what speeds go by: the ground moves at a similar screen speed at
// every zoom.
func (c *OrbitCamera) altitude(radius float64) float64 { return math.Max(c.Dist-radius, radius*0.05) }

// move turns the view by so many radians toward what is on the right of the
// screen and toward what is at its top.
func (c *OrbitCamera) move(right, up float64) {
	ang := math.Hypot(right, up)
	if ang == 0 {
		return
	}
	axis := rl.Vector3Subtract(rl.Vector3Scale(c.Up, float32(right/ang)), rl.Vector3Scale(c.Right(), float32(up/ang)))
	c.steady(func() { c.Rotate(axis, ang) })
}

// zoomNotch is how much one notch of the wheel changes the camera's height: by a
// factor of 1.15, near and far, over a planet and between them, measured in Titans.
const zoomNotch = 0.14

// zoomBy zooms by a fraction of the altitude, so it feels the same near and far.
// Without a radius it is the distance to what the camera turns about.
func (c *OrbitCamera) zoomBy(wheel, radius float64) {
	h := c.Dist - radius
	if radius > 0 {
		h = c.altitude(radius)
	}
	c.Dist = math.Max(c.MinDist, math.Min(c.MaxDist, radius+h*math.Exp(-zoomNotch*wheel)))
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
