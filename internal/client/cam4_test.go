package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"math"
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

func TestMiddleDragNeverInverts(t *testing.T) {
	orientations(func(c OrbitCamera) {
		planet := NewOrbitCamera(100)
		cam := blendCamera(planet.Camera3D(), c.Camera3D(), 1)
		right := screenRight(cam)
		before := c.Target
		dragCamera(&c, 10, 0, 1, true)
		// Dragging right grabs the world: the target moves left of the view.
		if rl.Vector3DotProduct(rl.Vector3Subtract(c.Target, before), right) >= 0 {
			t.Fatalf("pan right inverted at dir %+v", c.Dir)
		}
		before = c.Target
		dragCamera(&c, 0, 10, 1, true)
		if rl.Vector3DotProduct(rl.Vector3Subtract(c.Target, before), cam.Up) <= 0 {
			t.Fatalf("pan down inverted at dir %+v", c.Dir)
		}
	})
}

func TestRightDragRotatesConsistently(t *testing.T) {
	orientations(func(c OrbitCamera) {
		right, dir := c.Right(), c.Dir
		dragCamera(&c, 20, 0, 0.005, false)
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
	for _, tilt := range []float64{0, defaultTilt} {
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

func TestZoomTilt(t *testing.T) {
	const lo, hi = 112.0, 800.0
	if got := zoomTilt(defaultTilt, 0, hi, lo, hi); math.Abs(got-defaultTilt) > 1e-9 {
		t.Fatalf("far tilt = %v", got)
	}
	if got := zoomTilt(defaultTilt, 0, lo, lo, hi); math.Abs(got*180/math.Pi-85) > 1e-9 {
		t.Fatalf("closest tilt = %v deg, want 85", got*180/math.Pi)
	}
	prev := -1.0
	for d := hi; d >= lo; d -= 5 {
		got := zoomTilt(defaultTilt, 0, d, lo, hi)
		if got < prev {
			t.Fatalf("tilt not monotonic at %v", d)
		}
		prev = got
	}
	// Ease-in: halfway through the zoom range is less than halfway in tilt.
	if mid := zoomTilt(defaultTilt, 0, (lo+hi)/2, lo, hi); mid >= (defaultTilt+maxTilt)/2 {
		t.Fatalf("not eased in: %v", mid)
	}
}

func TestZoomTiltOffsetClamped(t *testing.T) {
	const lo, hi = 112.0, 800.0
	if got := zoomTilt(defaultTilt, 0.2, hi, lo, hi); math.Abs(got-(defaultTilt+0.2)) > 1e-9 {
		t.Fatalf("offset not added: %v", got)
	}
	if got := zoomTilt(defaultTilt, 0.5, lo, lo, hi); got != maxTilt {
		t.Fatalf("closest + offset = %v, want clamp %v", got, maxTilt)
	}
	if got := zoomTilt(defaultTilt, -3, hi, lo, hi); got != minTilt {
		t.Fatalf("negative total = %v, want the 4.5° floor %v", got, minTilt)
	}
}

// AT1: 4.5° (95% top-down) at the halfway altitude between the air and
// orbital layers and at every higher altitude; 85° at the closest zoom.
func TestZoomTiltHalfwayLayers(t *testing.T) {
	td := airTerrain()
	td.CamAirAltitude, td.CamOrbitAltitude = 180, 500
	c := NewOrbitCamera(500)
	c.TiltFar = tiltFarDist(td, 500)
	if c.TiltFar != 500+680 {
		t.Fatalf("far dist %v, want 1180", c.TiltFar)
	}
	deg := func(d float64) float64 { c.Dist = d; return c.EffectiveTilt() * 180 / math.Pi }
	if got := deg(c.MinDist); math.Abs(got-85) > 1e-9 {
		t.Errorf("closest %v°, want 85", got)
	}
	for _, d := range []float64{c.TiltFar, c.TiltFar + 50, c.MaxDist} {
		if got := deg(d); math.Abs(got-4.5) > 1e-9 {
			t.Errorf("dist %v: %v°, want 4.5", d, got)
		}
	}
	if got := deg((c.MinDist + c.TiltFar) / 2); got <= 4.5 || got >= 85 {
		t.Errorf("between: %v°", got)
	}
	if tiltFarDist(protocol.TerrainData{}, 500) != 0 {
		t.Error("no layer altitudes should fall back to MaxDist")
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
