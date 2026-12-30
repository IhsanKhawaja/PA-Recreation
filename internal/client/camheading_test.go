package client

import (
	"math"
	"math/rand/v2"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// turned is how far b's view is turned about its middle against a's, both over the same place, in degrees.
func turned(a, b OrbitCamera) float64 {
	d := mvec(b.Dir)
	return math.Atan2(mvec(a.Up).Cross(mvec(b.Up)).Dot(d), mvec(a.Up).Dot(mvec(b.Up))) * 180 / math.Pi
}

// pullTo pulls the ground until the camera is over at, letting go and taking hold
// again as a player does.
func (h *hand) pullTo(t *testing.T, at mathx.Vec3) {
	t.Helper()
	for range 4000 {
		h.g = planetGrab{}
		h.p = screenPt{640, 430}
		h.to(640, 430)
		if !h.g.on {
			t.Fatal("nothing to hold")
		}
		for range 8 {
			d := mvec(h.c.Dir)
			way := at.Sub(d).ProjectOnPlane(d)
			if at.AngleTo(d) < 0.004 {
				return
			}
			step := math.Min(9, 600*at.AngleTo(d))
			x, y := way.Norm().Dot(mvec(h.c.Right())), way.Norm().Dot(mvec(h.c.Up))
			h.to(h.p.X-x*step, h.p.Y+y*step)
			if h.g.on && h.off() > 0.05 {
				t.Fatalf("the ground is %.2f pixels off the cursor", h.off())
			}
		}
	}
	t.Fatalf("never got there: %.3f away", at.AngleTo(mvec(h.c.Dir)))
}

// Pulled around a loop and back, over the poles too, the view is turned as before.
func TestDragKeepsTheHeading(t *testing.T) {
	for _, dist := range []float64{1.2, 1.85, 3.2} {
		for _, from := range [][2]float64{{0.6, 0.35}, {2, 1.5}, {1, -1.3}, {0.3, 2.6}} {
			h := newHand(500, dist, 2.4)
			h.c.SetYawPitch(from[0], from[1])
			start := h.c
			d, r, u := mvec(start.Dir), mvec(start.Right()), mvec(start.Up)
			for range 2 {
				for _, k := range [][2]float64{{0.45, 0}, {0.45, 0.45}, {-0.3, 0.45}, {-0.3, -0.2}, {0, 0}} {
					h.pullTo(t, d.Add(r.Scale(k[0])).Add(u.Scale(k[1])).Norm())
				}
			}
			if a := turned(start, h.c); math.Abs(a) > 1 {
				t.Errorf("zoom %.2f from %v: the view turned by %.1f degrees", dist, from, a)
			}
		}
	}
}

// The same with the keys, and from any place back to it by any way that stays
// within reach.
func TestSteeringKeepsTheHeading(t *testing.T) {
	rnd := rand.New(rand.NewPCG(7, 8))
	for range 50 {
		c := NewOrbitCamera(500)
		c.SetYawPitch(rnd.Float64()*6, rnd.Float64()*6)
		start := c
		for range 60 {
			if d := mvec(c.Dir); d.AngleTo(mvec(start.Dir)) < 0.6 {
				for range 6 {
					c.steer(rnd.IntN(3) == 0, rnd.IntN(3) == 0, rnd.IntN(3) == 0, rnd.IntN(3) == 0, 0.02)
				}
			}
		}
		orthonormal(t, c)
		c.steady(func() { // straight home
			if axis := mvec(c.Dir).Cross(mvec(start.Dir)); axis.Len() > 1e-6 {
				c.Rotate(vec(axis.Norm()), mvec(c.Dir).AngleTo(mvec(start.Dir)))
			}
		})
		if a := turned(start, c); math.Abs(a) > 0.2 {
			t.Fatalf("turned by %.2f degrees", a)
		}
	}
}

// Nothing holds the camera at a pole: one key goes around the whole planet, over
// both, and ends where it began.
func TestNoLimitAtThePoles(t *testing.T) {
	for _, yaw := range []float64{0, 0.7, 2} {
		c := NewOrbitCamera(500)
		c.SetYawPitch(yaw, 0.1)
		start, top, low := c, 0.0, 0.0
		for range 360 {
			before := c.Dir
			c.steer(false, false, true, false, math.Pi/180)
			if step := float64(rl.Vector3Distance(before, c.Dir)); math.Abs(step-math.Pi/180) > 1e-3 {
				t.Fatalf("yaw %.1f: a step of %.4f", yaw, step)
			}
			top, low = math.Max(top, float64(c.Dir.Y)), math.Min(low, float64(c.Dir.Y))
		}
		if top < 0.999 || low > -0.999 {
			t.Errorf("yaw %.1f: only from %.3f to %.3f", yaw, low, top)
		}
		if rl.Vector3Distance(start.Dir, c.Dir) > 0.01 || math.Abs(turned(start, c)) > 0.5 {
			t.Errorf("yaw %.1f: once around isn't back where it was", yaw)
		}
	}
}

// A jump, a reset or a saved spot is a new start.
func TestHeadingBeginsAnewAfterAJump(t *testing.T) {
	c := NewOrbitCamera(500)
	c.steer(true, false, false, false, 0.3)
	c.SetYawPitch(2, 1)
	c.Rotate(c.Dir, 1)
	want := c
	c.steer(true, false, false, false, 0.01)
	c.steer(false, true, false, false, 0.01)
	if a := turned(want, c); math.Abs(a) > 0.05 {
		t.Errorf("turned by %.2f degrees", a)
	}
}

// At the window's edge it goes slower than with the keys, starts gently, and
// never whirls the planet past.
func TestEdgePanIsSlow(t *testing.T) {
	for _, dist := range []float64{1.12, 1.4, 1.9, 3.2, 5} {
		c := NewOrbitCamera(500)
		c.Dist = dist * 500
		speed := keySpeed * c.altitude(500) / 500
		start, first := c.Dir, 0.0
		for i := range 120 {
			c.edgePan(1, 0, speed, 1, 1.0/60)
			if i == 5 {
				first = mvec(start).AngleTo(mvec(c.Dir))
			}
		}
		went := mvec(start).AngleTo(mvec(c.Dir))
		if went > 2*edgeMost || went > speed*2*0.5 || first > went/40 {
			t.Errorf("zoom %.2f: %.2f radians in 2 s, %.4f in the first tenth", dist, went, first)
		}
		if went < 0.7*math.Min(2*edgeMost, speed) {
			t.Errorf("zoom %.2f: only %.2f radians in 2 s", dist, went)
		}
		if c.edgePan(0, 0, speed, 1, 1.0/60); c.edge != 0 {
			t.Error("away from the edge it starts over")
		}
	}
}
