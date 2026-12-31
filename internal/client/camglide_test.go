package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func glideCam(dist float64) OrbitCamera {
	c := NewOrbitCamera(500)
	c.Dist, c.TiltFar = dist*500, 1.4*500
	return c
}

// A notch is a short ride that ends where a jump would have, whatever the frame
// rate, and as many notches back lead back to the same height.
func TestZoomRides(t *testing.T) {
	for _, dt := range []float64{1.0 / 240, 1.0 / 60, 1.0 / 20} {
		var g camGlide
		c := glideCam(2)
		start, last, frames := c.Dist, c.Dist, 0
		run := func(wheel float64) {
			c.zoomBy(g.ride(wheel, dt), 500)
			for g.zoom != 0 {
				last = c.Dist
				c.zoomBy(g.ride(0, dt), 500)
				if (c.Dist-last)*wheel > 0 {
					t.Fatal("went the wrong way")
				}
				frames++
			}
		}
		run(1)
		if want := 500 + 500*math.Exp(-zoomNotch); math.Abs(c.Dist-want) > 0.01 {
			t.Errorf("one notch: %.2f, want %.2f", c.Dist, want)
		}
		if s := float64(frames) * dt; s < 0.1 || s > 0.5 {
			t.Errorf("one notch took %.2f s", s)
		}
		run(3)
		run(-4)
		if math.Abs(c.Dist-start) > 0.01 {
			t.Errorf("four in and four out: %.2f, want %.2f", c.Dist, start)
		}
	}
	// The other way at once, and a flung wheel ends soon.
	g := camGlide{}
	g.ride(100, 0.01)
	if g.zoom > zoomMost {
		t.Errorf("%.0f notches are waiting", g.zoom)
	}
	if now := g.ride(-1, 0.01); now >= 0 {
		t.Error("goes on in after turning back")
	}
}

// No spin of the wheel puts the camera on the ground in one frame.
func TestFastWheelIsNoLeap(t *testing.T) {
	c := glideCam(3)
	c.zoomBy(new(camGlide).ride(10, 1.0/60), 500)
	if h := c.Dist - 500; h < 600 {
		t.Errorf("from 1000 to %.0f in a frame", h)
	}
}

// The keys set the view going within a few frames and let it run out soon; without
// glide it stops at once. The way is the same at every frame rate.
func TestKeysGlide(t *testing.T) {
	ways := []float64{}
	for _, dt := range []float64{1.0 / 240, 1.0 / 60, 1.0 / 30} {
		for _, glide := range []float64{1, 0} {
			var g camGlide
			c := glideCam(1.6)
			ctl := camControls{right: true, rotate: 1, zoom: 1, glide: glide}
			start, full := mvec(c.Dir), panRate(0.6)
			for range int(math.Round(0.5 / dt)) {
				g.frame(&c, dt, 500, ctl, 0, 0, 0)
			}
			held := mvec(c.Dir)
			ctl.right = false
			for range int(math.Round(1 / dt)) {
				g.frame(&c, dt, 500, ctl, 0, 0, 0)
			}
			ran := held.AngleTo(mvec(c.Dir)) / full
			if g.x != 0 || g.y != 0 {
				t.Error("never stops")
			}
			if glide == 0 && (ran != 0 || math.Abs(start.AngleTo(held)/full-0.5) > 0.001) {
				t.Errorf("without glide it ran on for %.3f", ran)
			}
			if glide == 1 {
				if ran < 0.05 || ran > 0.12 {
					t.Errorf("ran on for %.3f s of its speed", ran)
				}
				ways = append(ways, start.AngleTo(mvec(c.Dir)))
			}
		}
	}
	for _, w := range ways {
		if math.Abs(w-ways[0]) > 0.003 {
			t.Errorf("depends on the frame rate: %v", ways)
		}
	}
}

// Far out the keys take about four seconds around the planet, not one, and near the
// ground they are as fast as they were. Two keys together are no faster than one.
func TestKeySpeed(t *testing.T) {
	if r := panRate(6); r < 1.4 || r > 1.6 {
		t.Errorf("%.2f radians a second from far out", r)
	}
	if r := panRate(0.2) / (keySpeed * 0.2); r < 0.98 {
		t.Errorf("near the ground at %.2f of the speed", r)
	}
	var g camGlide
	c := glideCam(1.5)
	was := mvec(c.Dir)
	g.frame(&c, 0.1, 500, camControls{right: true, up: true, rotate: 1}, 0, 0, 0)
	if w := was.AngleTo(mvec(c.Dir)); math.Abs(w-panRate(0.5)*0.1) > 1e-4 {
		t.Errorf("went %.4f, want %.4f", w, panRate(0.5)*0.1)
	}
}

// A planet that is let go of while it is pulled turns on the same way and stops by
// itself; one that was held still first stays put, and so does one without glide.
func TestThrow(t *testing.T) {
	const dt = 1.0 / 60
	throw := func(glide float64, wait int, step float64) (ran float64, sameWay bool) {
		h := newHand(500, 1.6, 1.4)
		var g camGlide
		g.grab()
		h.to(640, 400)
		var way mathx.Vec3
		for i := range 20 {
			was := h.c
			h.to(640-step*float64(i), 400)
			way = mvec(h.c.Dir).Sub(mvec(was.Dir))
			g.pulled(&was, &h.c, 500, dt)
		}
		for range wait {
			was := h.c
			h.to(h.p.X, h.p.Y)
			g.pulled(&was, &h.c, 500, dt)
		}
		g.release()
		from := mvec(h.c.Dir)
		for range 240 {
			g.frame(&h.c, dt, 500, camControls{rotate: 1, glide: glide}, 0, 0, 0)
		}
		if g.x != 0 || g.y != 0 {
			t.Error("never stops")
		}
		return from.AngleTo(mvec(h.c.Dir)), mvec(h.c.Dir).Sub(from).Dot(way) >= 0
	}
	if ran, ok := throw(1, 0, 12); ran < 0.05 || ran > 0.4 || !ok {
		t.Errorf("thrown: %.3f radians, the same way: %v", ran, ok)
	}
	if ran, _ := throw(1, 15, 12); ran != 0 {
		t.Errorf("held still and let go: %.3f", ran)
	}
	if ran, _ := throw(0, 0, 12); ran != 0 {
		t.Errorf("no glide: %.3f", ran)
	}
	if ran, _ := throw(1, 0, 300); ran > throwMost*panRate(0.6)*throwGlide*1.05 {
		t.Errorf("a jerk of the hand: %.3f", ran)
	}
}

// Taking hold of the planet stops it.
func TestGrabStops(t *testing.T) {
	g := camGlide{x: 2, y: 1, roll: 1}
	g.grab()
	c := glideCam(1.6)
	was := c.Dir
	g.frame(&c, 0.1, 500, camControls{rotate: 1, glide: 1}, 0, 0, 0)
	if c.Dir != was {
		t.Error("it moves in the hand")
	}
}

// With Alt the keys turn the view about its middle and zoom, and don't travel.
func TestTurnAndZoomKeys(t *testing.T) {
	var g camGlide
	c := glideCam(1.6)
	was := c
	ctl := camControls{right: true, up: true, turn: true, rotate: 1, zoom: 1, glide: 1}
	in := 0.0
	for range 30 {
		in += g.frame(&c, 1.0/60, 500, ctl, 0, 0, 0)
	}
	if rl.Vector3Distance(was.Dir, c.Dir) > 1e-5 {
		t.Error("travelled")
	}
	if a := turned(was, c); a > -20 || a < -45 {
		t.Errorf("turned by %.0f degrees", a)
	}
	if in < 2 || in > 4 {
		t.Errorf("zoomed by %.1f notches in half a second", in)
	}
	orthonormal(t, c)
}

// What macOS says of a mouse wheel and of a trackpad, and what comes of it.
func TestWheelSense(t *testing.T) {
	var s wheelSense
	line := func(y float64) rl.Vector2 { return rl.Vector2{Y: float32(math.Round(y*65536) / 65536)} } // as macOS has it
	pixels := func(x, y float64) rl.Vector2 { return rl.Vector2{X: float32(x * 0.1), Y: float32(y * 0.1)} }
	if n := s.notches(line(0.1), 0.016, true); n != 1 {
		t.Errorf("a slow notch of the mouse is %.2f", n)
	}
	if n := s.notches(line(-12), 0.016, true); n > -2 || n < -5 {
		t.Errorf("a quick one is %.2f", n)
	}
	if n := s.notches(rl.Vector2{X: 1}, 0.016, true); n != 1 {
		t.Errorf("with Shift it is %.2f", n)
	}
	sum := 0.0
	for _, y := range []float64{1, 3, 7, 10, 20, 30, 40, 40, 30, 20, 10, 5, 4, 3, 2, 1} { // 226 pixels
		sum += s.notches(pixels(0, y), 0.016, true)
	}
	if sum < 4 || sum > 7 {
		t.Errorf("a swipe is %.1f notches", sum)
	}
	if n := s.notches(pixels(60, 1), 0.016, true); n > 0.1 {
		t.Errorf("sideways it zooms by %.2f", n)
	}
	for range 60 {
		s.notches(rl.Vector2{}, 0.016, true)
	}
	if n := s.notches(line(1), 0.016, true); n != 1 {
		t.Errorf("back at the mouse: %.2f", n)
	}
	if n := s.notches(rl.Vector2{Y: -2}, 0.016, false); n != -2 {
		t.Errorf("elsewhere two notches are %.2f", n)
	}
}

// An alert on the planet in view flies there without turning the view and ends where
// a jump would; elsewhere it is a jump. Whoever takes the camera meanwhile is there.
func TestFlight(t *testing.T) {
	a := markApp()
	a.lookAt(mathx.V3(0, 0, 500))
	a.cam.Dist = 900
	from := a.cam
	goal := mathx.V3(300, 400, 0)
	a.flyTo(1, goal)
	if !a.flight.on || a.cam.Dir != from.Dir {
		t.Fatal("no flight")
	}
	last, n := goal.AngleTo(mvec(a.cam.Dir)), 0
	for ; a.flight.on; n++ {
		a.flight.frame(&a.cam, 1.0/60)
		now := goal.AngleTo(mvec(a.cam.Dir))
		if now > last+1e-4 || last-now > 0.2 {
			t.Fatalf("frame %d: from %.3f to %.3f away", n, last, now)
		}
		last = now
	}
	if last > 1e-4 || n < 10 || n > 30 || math.Abs(a.cam.Dist-900) > 1 {
		t.Errorf("%.4f away after %d frames, at %.1f", last, n, a.cam.Dist)
	}
	orthonormal(t, a.cam)

	a.flyTo(1, mathx.V3(0, 0, 500))
	a.flight.frame(&a.cam, 1.0/60)
	a.flight.land(&a.cam)
	if a.flight.on || a.cam.Dir.Z < 0.9999 {
		t.Errorf("landed at %v", a.cam.Dir)
	}

	a.flyTo(1, goal)
	a.flight.frame(&a.cam, 1.0/60)
	a.resetView()
	at := a.cam
	a.flight.frame(&a.cam, 1.0/60)
	if a.cam != at {
		t.Error("a flight goes on after F1")
	}
	if a.flyTo(2, mathx.V3(0, 150, 0)); a.flight.on || a.focus != 2 {
		t.Error("to the moon it jumps")
	}
}
