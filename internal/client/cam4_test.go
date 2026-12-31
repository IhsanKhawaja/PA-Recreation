package client

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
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

// From the planet into the solar system and back is one zoom: the eye goes as far as the
// wheel says from the first frame on, and nothing waits or jumps where one camera takes
// over from the other.
func TestOneZoomIntoTheSystem(t *testing.T) {
	a := markApp()
	a.curr.Bodies[0].Pos = mathx.V3(12000, 0, 0)
	a.cam.Target = vec(a.curr.Bodies[0].Pos)
	a.lookAt(mathx.V3(300, 200, 100))
	a.cam.Dist = planetEnterZoom * a.cam.Radius
	eye := func() mathx.Vec3 { return mvec(a.camera3D().Position) }
	far := func() float64 { return eye().Dist(a.curr.Bodies[0].Pos) / a.cam.Radius }

	was := eye()
	a.setSystemView(true)
	if d := eye().Dist(was); d > 1 {
		t.Errorf("going out it jumps by %.1f", d)
	}
	a.sys.mix = 0.05
	a.sys.cam.zoomBy(-1, 0)
	if want := planetEnterZoom * 1.15; math.Abs(far()-want) > 0.02 {
		t.Errorf("a notch out: %.2f radii away, want %.2f", far(), want)
	}
	a.sys.cam.zoomBy(3, 0)
	was = eye()
	a.focusFromSystem(1, 0)
	if d := eye().Dist(was); d > 1 {
		t.Errorf("coming in it jumps by %.1f", d)
	}
	at := far()
	a.sys.mix = 0.9
	a.cam.zoomBy(1, a.cam.Radius)
	if want := 1 + (at-1)/1.15; math.Abs(far()-want) > 0.02 {
		t.Errorf("a notch in: %.2f radii away, want %.2f", far(), want)
	}
}

// After two presses of a group's number the camera goes along with what can move of it
// on the planet in view, and stays for a group that can't.
func TestTrack(t *testing.T) {
	a := markApp()
	for _, u := range a.curr.Units {
		a.units = append(a.units, unitView{state: u})
	}
	if a.track(selection{4}); a.follow.on() {
		t.Error("follows a factory")
	}
	a.track(selection{2, 3, 4})
	if !slices.Equal(a.follow.ids, []protocol.EntityID{2, 3}) || a.follow.at.AngleTo(mathx.V3(1, 0, 1)) > 1e-6 {
		t.Errorf("follows %v at %v", a.follow.ids, a.follow.at)
	}
}
