package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// northUp runs a whole turn at 60 pictures a second and returns the largest step.
func northUp(t *testing.T, c *OrbitCamera) (most float64) {
	t.Helper()
	var n northTurn
	n.begin(c)
	for i := 0; n.on; i++ {
		if i > 60 {
			t.Fatal("it never ends")
		}
		was := *c
		n.frame(c, 1.0/60)
		orthonormal(t, *c)
		if d := mvec(was.Dir).AngleTo(mvec(c.Dir)); d > 1e-3 {
			t.Fatalf("the camera moved by %v", d)
		}
		most = math.Max(most, math.Abs(turned(was, *c)))
	}
	return most
}

// From anywhere and any way round, right beside a pole too, the view ends with north
// up over the same place, and gets there in small steps.
func TestNorthUp(t *testing.T) {
	for _, lat := range []float64{0, 0.5, -1.2, 1.5, -1.5, math.Pi/2 - 0.02, -math.Pi/2 + 0.02} {
		for _, roll := range []float64{0.1, -1, 2, 3.1, math.Pi, -2.5} {
			c := NewOrbitCamera(500)
			c.SetYawPitch(0.8, lat)
			want := c
			c.Rotate(c.Dir, roll)
			most := northUp(t, &c)
			if a := turned(want, c); math.Abs(a) > 0.3 {
				t.Errorf("lat %.2f, turned by %.1f: %.2f degrees off", lat, roll, a)
			}
			if most > 25 {
				t.Errorf("lat %.2f, turned by %.1f: a step of %.0f degrees", lat, roll, most)
			}
		}
	}
}

// Over a pole itself every way is up: nothing turns, and nothing breaks.
func TestNorthUpOverThePole(t *testing.T) {
	for _, y := range []float32{1, -1} {
		c := NewOrbitCamera(500)
		c.Dir, c.Up = rl.NewVector3(0, y, 0), rl.NewVector3(0.6, 0, 0.8)
		was := c
		if _, ok := c.toNorth(); ok {
			t.Error("there is a way north")
		}
		northUp(t, &c)
		if c != was {
			t.Error("it turned")
		}
	}
}

// It is one turn: afterwards the camera goes over the poles as before, upside down on
// the other side, and stays that way.
func TestNorthUpHoldsNothing(t *testing.T) {
	c := NewOrbitCamera(500)
	c.SetYawPitch(0.3, 0.9)
	c.Rotate(c.Dir, 2)
	northUp(t, &c)
	for range 90 {
		before := c.Dir
		c.steer(false, false, true, false, math.Pi/180)
		if step := float64(rl.Vector3Distance(before, c.Dir)); math.Abs(step-math.Pi/180) > 1e-3 {
			t.Fatalf("a step of %.4f", step)
		}
	}
	if ang, ok := c.toNorth(); !ok || math.Abs(ang) < 3 {
		t.Errorf("over the pole and on, the view should be upside down, not %.2f from north", ang)
	}
}

// The view can be moved while it turns, over a pole too, without a leap; a jump ends it.
func TestNorthUpWhileMoving(t *testing.T) {
	for lat := 1.3; lat < math.Pi/2; lat += 0.02 {
		c := NewOrbitCamera(500)
		c.SetYawPitch(0.3, lat)
		c.Rotate(c.Dir, 2)
		var n northTurn
		n.begin(&c)
		for i := 0; n.on; i++ {
			c.steer(false, false, true, false, 0.02)
			was := c
			if n.frame(&c, 1.0/60); math.Abs(turned(was, c)) > 40 {
				t.Fatalf("lat %.2f: a leap of %.0f degrees", lat, turned(was, c))
			}
			if i > 60 {
				t.Fatal("it never ends")
			}
		}
	}
	c := NewOrbitCamera(500)
	c.Rotate(c.Dir, 2)
	var n northTurn
	n.begin(&c)
	n.frame(&c, 1.0/60)
	c.SetYawPitch(2, 0.4)
	c.Rotate(c.Dir, -1)
	was := c
	if n.frame(&c, 1.0/60); n.on || c != was {
		t.Error("a saved view was turned on")
	}
}

// The key works in the view of the solar system too, on that camera.
func TestTurnNorthPicksTheCamera(t *testing.T) {
	a := &App{cam: NewOrbitCamera(500)}
	a.sys.cam = systemOrbitCam(3000)
	a.sys.cam.Rotate(a.sys.cam.Dir, 1)
	a.sys.on = true
	was := a.cam
	a.turnNorth()
	for a.north.on {
		a.north.frame(a.viewCam(), 1.0/60)
	}
	if ang, _ := a.sys.cam.toNorth(); math.Abs(ang) > 0.01 || a.cam != was {
		t.Errorf("%.2f off", ang)
	}
	if a.sys.cam.Dir = rl.NewVector3(0, 1, 0); a.sys.cam.Up != (rl.Vector3{}) {
		a.sys.cam.Up = rl.NewVector3(1, 0, 0)
	}
	if a.turnNorth(); a.marks.note != "You are over the north pole" || a.north.on {
		t.Errorf("%q", a.marks.note)
	}
}
