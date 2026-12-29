package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// However near the camera is, an aircraft over the middle of the screen shows
// well inside the picture and over the units below it; from afar it flies at its
// real height, and no zoom makes it jump.
func TestAircraftStayInView(t *testing.T) {
	const real, radius = 81.0, 500.0
	c := NewOrbitCamera(radius)
	c.TiltFar = radius + 180 + 450
	last := 0.0
	for c.Dist = c.MinDist; c.Dist < 5*radius; c.Dist *= 1.01 {
		cam := c.Camera3D()
		eye, at := mvec(cam.Position), mvec(cam.Target)
		look := at.Sub(eye)
		tilt := at.Norm().AngleTo(look.Scale(-1).Norm())
		h := airShown(real, look.Len(), tilt)
		if h < airLeast || h > real {
			t.Fatalf("dist %.0f: drawn at %.1f", c.Dist, h)
		}
		if last > 0 && math.Abs(h-last) > 6 {
			t.Errorf("dist %.0f: jumps from %.1f to %.1f", c.Dist, last, h)
		}
		last = h
		top := math.Tan(float64(cam.Fovy) / 2 * rl.Deg2rad)
		p := at.Add(at.Norm().Scale(h)).Sub(eye)
		up := p.Dot(mvec(c.Up).ProjectOnPlane(look.Norm()).Norm()) / p.Dot(look.Norm())
		if up > 0.62*top {
			t.Errorf("dist %.0f, tilt %.0f: %.0f%% of the way to the top", c.Dist, tilt*180/math.Pi, 100*up/top)
		}
	}
	if last != real {
		t.Errorf("from afar aircraft are drawn at %.1f, not at their %.0f", last, real)
	}
}

func TestLowAirHeight(t *testing.T) {
	l := lowAir{real: 81, shown: 20}
	last := -1.0
	for h := 0.0; h < 200; h += 0.5 {
		y := l.height(h)
		if y <= last || y > h {
			t.Fatalf("%.1f is drawn at %.2f after %.2f", h, y, last)
		}
		last = y
	}
	if l.height(3) != 3 || math.Abs(l.height(81)-20) > 1e-9 {
		t.Errorf("a muzzle at 3 is drawn at %.1f, an aircraft at 81 at %.1f", l.height(3), l.height(81))
	}
	if y := (lowAir{}).height(81); y != 81 {
		t.Errorf("without a camera near the ground 81 is drawn at %.1f", y)
	}
}
