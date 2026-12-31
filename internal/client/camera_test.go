package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func orthonormal(t *testing.T, c OrbitCamera) {
	t.Helper()
	d, u := c.Dir, c.Up
	if l := rl.Vector3Length(d); math.Abs(float64(l)-1) > 1e-4 {
		t.Fatalf("|Dir| = %v", l)
	}
	if l := rl.Vector3Length(u); math.Abs(float64(l)-1) > 1e-4 {
		t.Fatalf("|Up| = %v", l)
	}
	if dot := rl.Vector3DotProduct(d, u); math.Abs(float64(dot)) > 1e-4 {
		t.Fatalf("Dir.Up = %v", dot)
	}
}

func TestFrameStaysOrthonormalOverPoles(t *testing.T) {
	c := NewOrbitCamera(100)
	for i := 0; i < 20000; i++ {
		c.Orbit(0.013, 0.021)
		c.Rotate(c.Dir, 0.007)
		c.Rotate(c.Right(), -0.011)
	}
	orthonormal(t, c)
}

func TestNoPoleClamp(t *testing.T) {
	c := NewOrbitCamera(100)
	c.SetYawPitch(0, 0)
	// 180 degrees of elevation: the camera passes over the pole to the far side.
	for i := 0; i < 100; i++ {
		c.Orbit(0, math.Pi/100)
	}
	if math.Abs(float64(c.Dir.X)+1) > 1e-3 {
		t.Fatalf("camera did not reach the opposite side: %+v", c.Dir)
	}
	// SetYawPitch past the pole is upside down.
	c.SetYawPitch(0.3, 2.6)
	if c.Up.Y >= 0 {
		t.Fatalf("pitch 2.6 should be upside down, Up = %+v", c.Up)
	}
	c.Dist = c.MaxDist // far out the tilt is small
	cam := c.Camera3D()
	if cam.Up != c.Up {
		t.Fatal("raylib camera does not use the frame's up")
	}
	look := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	if math.Abs(float64(rl.Vector3DotProduct(look, cam.Up))) > 0.2 {
		t.Fatalf("up not roughly perpendicular to the view: %v", rl.Vector3DotProduct(look, cam.Up))
	}
}

func TestDefaultViewUnchanged(t *testing.T) {
	c := NewOrbitCamera(100)
	want := rl.NewVector3(float32(math.Cos(0.35)*math.Cos(0.6)), float32(math.Sin(0.35)), float32(math.Cos(0.35)*math.Sin(0.6)))
	if rl.Vector3Length(rl.Vector3Subtract(c.Dir, want)) > 1e-5 || c.Up.Y <= 0 {
		t.Fatalf("default frame %+v", c)
	}
}

func TestPanMovesTargetInViewPlane(t *testing.T) {
	c := systemOrbitCam(1000)
	before := c.Target
	c.Pan(10, 0)
	moved := rl.Vector3Subtract(c.Target, before)
	if math.Abs(float64(rl.Vector3DotProduct(moved, c.Right()))-10) > 1e-3 || math.Abs(float64(rl.Vector3DotProduct(moved, c.Dir))) > 1e-3 {
		t.Fatalf("pan moved %+v", moved)
	}
	c.Pan(0, 5)
	if rl.Vector3DotProduct(rl.Vector3Subtract(c.Target, before), c.Up) < 4.9 {
		t.Fatal("vertical pan did not move along Up")
	}
}

func TestRightHoldClickVersusDrag(t *testing.T) {
	var h rightHold
	h.press(screenPt{100, 100}, false, rightDragPx)
	if h.moved(screenPt{103, 102}) || !h.release() {
		t.Fatal("a small wobble should be a click")
	}
	h.press(screenPt{100, 100}, false, rightDragPx)
	if !h.moved(screenPt{100 + rightDragPx + 1, 100}) {
		t.Fatal("a long move should be a drag")
	}
	if !h.moved(screenPt{100, 100}) { // once dragged, always a drag
		t.Fatal("drag was forgotten")
	}
	if h.release() {
		t.Fatal("a drag must not give orders")
	}
	h.press(screenPt{1, 1}, true, rightDragPx) // over UI
	if h.moved(screenPt{200, 200}) || h.release() {
		t.Fatal("a press over UI must not rotate or order")
	}
}

// Right shows what is on the right, up what is at the top, whichever way the
// camera is turned and also over the poles; the screen's edges do the same.
func TestKeysMoveTheViewTheirWay(t *testing.T) {
	orientations(func(o OrbitCamera) {
		for _, k := range []struct {
			key  string
			ctl  camControls
			x, y float32
		}{{"left", camControls{left: true}, -1, 0}, {"right", camControls{right: true}, 1, 0}, {"up", camControls{up: true}, 0, 1}, {"down", camControls{down: true}, 0, -1}} {
			c := o
			k.ctl.rotate, k.ctl.friction = 1, frictionFull
			new(camGlide).frame(&c, 0.01/panRate(1), o.Dist/2, k.ctl, 0, 0, 0)
			went := rl.Vector3Subtract(c.Dir, o.Dir)
			if x, y := rl.Vector3DotProduct(went, o.Right()), rl.Vector3DotProduct(went, o.Up); math.Abs(float64(x-0.01*k.x)) > 1e-4 || math.Abs(float64(y-0.01*k.y)) > 1e-4 {
				t.Fatalf("%s at %v: went %.4f right and %.4f up", k.key, o.Dir, x, y)
			}
		}
	})
	if dx, dy := edgeDirs(screenPt{1279, 2}, 1280, 800); dx != 1 || dy != -1 {
		t.Errorf("at the top right corner: %d, %d, want what right and up do", dx, dy)
	}
}
