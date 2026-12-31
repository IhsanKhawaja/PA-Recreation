package client

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func screenRight(c rl.Camera3D) rl.Vector3 {
	f := rl.Vector3Normalize(rl.Vector3Subtract(c.Target, c.Position))
	return rl.Vector3Normalize(rl.Vector3CrossProduct(f, c.Up))
}

// orientations sweeps yaw/pitch over the whole sphere, including past the poles.
func orientations(f func(c OrbitCamera)) {
	for y := -3.0; y <= 3; y += 0.5 {
		for p := -3.1; p <= 3.1; p += 0.35 {
			c := systemOrbitCam(1000)
			c.SetYawPitch(y, p)
			f(c)
		}
	}
}

func TestBlendedCameraUsesSystemUp(t *testing.T) {
	orientations(func(c OrbitCamera) {
		planet := NewOrbitCamera(100)
		blend := blendCamera(planet.Camera3D(), c.Camera3D(), 1)
		if d := rl.Vector3DotProduct(blend.Up, c.Up); d < 0.999 {
			t.Fatalf("blended up differs from system up: %v", d)
		}
	})
}

func TestRightDragRotatesConsistently(t *testing.T) {
	orientations(func(c OrbitCamera) {
		right, dir := c.Right(), c.Dir
		c.Orbit(20*rotDragRate, 0)
		// The camera moved toward screen-left, so the world turned right.
		if rl.Vector3DotProduct(rl.Vector3Subtract(c.Dir, dir), right) >= 0 {
			t.Fatalf("rotate right inverted at dir %+v", dir)
		}
		orthonormal(t, c)
	})
}

func TestRightGestureRouting(t *testing.T) {
	cases := []struct {
		sys, dragged bool
		want         camAction
	}{
		{false, false, rightOrder}, {false, true, rightNothing},
		{true, false, rightOrder}, {true, true, rightRotate},
	}
	for _, c := range cases {
		if got := rightGesture(c.sys, c.dragged); got != c.want {
			t.Fatalf("rightGesture(%v,%v) = %v, want %v", c.sys, c.dragged, got, c.want)
		}
	}
}

func TestEnterSystemCamKeepsEyeAndLook(t *testing.T) {
	planet := NewOrbitCamera(100)
	planet.Target = rl.NewVector3(5000, 0, 200)
	for _, tilt := range []float64{0, menuLean} {
		planet.Tilt = tilt
		orientations(func(o OrbitCamera) {
			planet.Dir, planet.Up = o.Dir, o.Up
			planet.Dist = 7 * 100
			pc := planet.Camera3D()
			sc := enterSystemCam(pc, planet.Target, 10000)
			sc3 := sc.Camera3D()
			if d := rl.Vector3Distance(sc3.Position, pc.Position); d > 0.05 {
				t.Fatalf("eye jumped by %v", d)
			}
			f1 := rl.Vector3Normalize(rl.Vector3Subtract(pc.Target, pc.Position))
			f2 := rl.Vector3Normalize(rl.Vector3Subtract(sc3.Target, sc3.Position))
			if rl.Vector3DotProduct(f1, f2) < 0.9999 {
				t.Fatal("look direction changed")
			}
			// raylib orthogonalizes up against the view, so compare screen-right.
			if rl.Vector3DotProduct(screenRight(pc), screenRight(sc3)) < 0.999 {
				t.Fatal("up changed")
			}
		})
	}
}

// At the closest zoom the eye stays above the sphere and looks below the horizon.
func TestClosestZoomStaysAboveGround(t *testing.T) {
	c := NewOrbitCamera(100)
	c.Dist = c.MinDist
	cam := c.Camera3D()
	if alt := rl.Vector3Length(cam.Position) - 100; alt < 1 {
		t.Fatalf("eye altitude %v at closest zoom", alt)
	}
	look := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	up := rl.Vector3Normalize(cam.Position)
	if rl.Vector3DotProduct(look, up) >= 0 {
		t.Fatal("looking above the horizon")
	}
}
