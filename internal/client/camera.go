package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// OrbitCamera circles a target (a body's center) at a given distance.
// Yaw/pitch are radians; pitch is clamped short of the poles so the view never flips.
type OrbitCamera struct {
	Target  rl.Vector3
	Yaw     float64
	Pitch   float64
	Dist    float64
	MinDist float64
	MaxDist float64
}

const maxPitch = 1.45 // ~83°

// NewOrbitCamera frames a body of the given radius.
func NewOrbitCamera(radius float64) OrbitCamera {
	return OrbitCamera{
		Yaw:     0.6,
		Pitch:   0.35,
		Dist:    radius * 3.2,
		MinDist: radius * 1.12,
		MaxDist: radius * 6,
	}
}

// Reframe switches the camera to a body of radius newR from one of radius
// oldR: the distance keeps its ratio to the radius, and the zoom limits follow.
func (c *OrbitCamera) Reframe(oldR, newR float64) {
	if oldR <= 0 || newR <= 0 {
		return
	}
	fresh := NewOrbitCamera(newR)
	c.MinDist, c.MaxDist = fresh.MinDist, fresh.MaxDist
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
	rotate, zoom          float64 // speed multipliers (1 = default)
	invertZoom, edgePan   bool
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
// orbit speed slows when the camera is close to the surface.
func (c *OrbitCamera) Update(dt, radius float64, in camControls) {
	// Angular speed proportional to altitude: the ground moves at a similar screen speed at every zoom.
	alt := math.Max(c.Dist-radius, radius*0.05)
	speed := alt / radius * in.rotate

	left, right, up, down := in.left, in.right, in.up, in.down
	if in.mouse {
		if rl.IsMouseButtonDown(rl.MouseButtonMiddle) {
			d := rl.GetMouseDelta()
			c.Yaw += float64(d.X) * 0.005 * speed
			c.Pitch += float64(d.Y) * 0.005 * speed
		}
		if in.edgePan && rl.IsWindowFocused() {
			dx, dy := edgeDirs(mousePt(), float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()))
			left, right = left || dx < 0, right || dx > 0
			up, down = up || dy < 0, down || dy > 0
		}
	}
	key := 1.2 * speed * dt
	if left {
		c.Yaw += key
	}
	if right {
		c.Yaw -= key
	}
	if up {
		c.Pitch += key
	}
	if down {
		c.Pitch -= key
	}
	if wheel := float64(rl.GetMouseWheelMove()); in.mouse && wheel != 0 {
		if in.invertZoom {
			wheel = -wheel
		}
		// Zoom by a fraction of the altitude so it feels the same near and far.
		c.Dist -= wheel * alt * 0.12 * in.zoom
	}
	c.Pitch = math.Max(-maxPitch, math.Min(maxPitch, c.Pitch))
	c.Dist = math.Max(c.MinDist, math.Min(c.MaxDist, c.Dist))
	c.Yaw = math.Mod(c.Yaw, 2*math.Pi)
}

// Camera3D returns the raylib camera for the current orbit.
func (c *OrbitCamera) Camera3D() rl.Camera3D {
	cp, sp := math.Cos(c.Pitch), math.Sin(c.Pitch)
	off := rl.NewVector3(
		float32(c.Dist*cp*math.Cos(c.Yaw)),
		float32(c.Dist*sp),
		float32(c.Dist*cp*math.Sin(c.Yaw)),
	)
	return rl.Camera3D{
		Position:   rl.Vector3Add(c.Target, off),
		Target:     c.Target,
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       45,
		Projection: rl.CameraPerspective,
	}
}
