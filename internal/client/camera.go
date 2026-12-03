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

// Update applies input for one frame. Camera controls are deliberately limited
// to arrow keys, middle-drag and the wheel: letter keys are reserved for
// build/unit hotkeys (B, S, A, P, ...). radius is the body's radius, so that
// orbit speed slows when the camera is close to the surface.
func (c *OrbitCamera) Update(dt, radius float64) {
	// Angular speed proportional to altitude: the ground moves at a similar screen speed at every zoom.
	alt := math.Max(c.Dist-radius, radius*0.05)
	speed := alt / radius

	if rl.IsMouseButtonDown(rl.MouseButtonMiddle) {
		d := rl.GetMouseDelta()
		c.Yaw += float64(d.X) * 0.005 * speed
		c.Pitch += float64(d.Y) * 0.005 * speed
	}
	key := 1.2 * speed * dt
	if rl.IsKeyDown(rl.KeyLeft) {
		c.Yaw += key
	}
	if rl.IsKeyDown(rl.KeyRight) {
		c.Yaw -= key
	}
	if rl.IsKeyDown(rl.KeyUp) {
		c.Pitch += key
	}
	if rl.IsKeyDown(rl.KeyDown) {
		c.Pitch -= key
	}
	if wheel := rl.GetMouseWheelMove(); wheel != 0 {
		// Zoom by a fraction of the altitude so it feels the same near and far.
		c.Dist -= float64(wheel) * alt * 0.12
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
