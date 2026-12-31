package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The camera has some weight, as in Planetary Annihilation: Titans, whose settings
// have a "camera friction" for it. A notch of the wheel is a short ride instead of
// a jump, the arrow keys set the view going and let it run out, and a planet that
// is let go of while it is being pulled turns on for a moment.
//
// Settings > General > Camera glide says for how long it runs on; at 0 it stops
// dead. Whatever puts the camera somewhere else ends all of it (App.stopCamera).

const (
	zoomSoft   = 0.075 // seconds after which two thirds of a turn of the wheel are done
	zoomMost   = 12.0  // notches that can be waiting, so a spun wheel or a flung trackpad ends soon
	zoomKeys   = 8.0   // notches a second, with the keys
	panSoft    = 0.05  // seconds until the keys have the view going, about
	panGlide   = 0.09  // and until it has run out after they are let go
	throwGlide = 0.25  // the same for a planet that was pulled
	throwMost  = 5.0   // it goes on this many times as fast as with the keys at most
	throwLeast = 0.12  // and not at all when it was slower than this
	throwSense = 0.035 // seconds over which the speed of the hand is taken
	rollKeys   = 1.4   // radians a second that the view turns with the keys
	rollDrag   = 0.005 // and radians a pixel with the mouse
)

// camGlide is what the camera has yet to do. Speeds are in those of the keys, which
// go by the height, so a glide looks the same while zooming.
type camGlide struct {
	zoom   float64 // notches, + = in
	x, y   float64 // speed to the right and up on the screen
	roll   float64
	thrown bool
	held   bool    // the middle button has the planet
	edge   float64 // for how long the cursor has been at the window's edge, seconds
}

// panRate is how fast the keys move the view, in radians a second, for a camera h
// planet radii up: over ground as wide as the camera is high, but slower from far
// out, where the whole planet would whirl past.
func panRate(h float64) float64 {
	r := keySpeed * h
	return r / math.Sqrt(1+r*r/(keyMost*keyMost))
}

// runOut moves v toward want, two thirds of the way in soft seconds, and returns how
// far that goes in dt. Many short frames and few long ones end at the same place.
func runOut(v *float64, want, soft, dt float64) float64 {
	if soft <= 0 {
		*v = want
		return want * dt
	}
	k := 1 - math.Exp(-dt/soft)
	went := want*dt + (*v-want)*soft*k
	*v += (want - *v) * k
	return went
}

// frame moves c on for dt seconds. wheel is how far the wheel turned, in notches,
// and dx, dy at which edges of the window the cursor is (edgeDirs). It returns how
// far to zoom in this frame.
func (g *camGlide) frame(c *OrbitCamera, dt, radius float64, in camControls, wheel float64, dx, dy int) float64 {
	b := func(on bool) float64 {
		if on {
			return 1
		}
		return 0
	}
	x, y, roll := b(in.right)-b(in.left), b(in.up)-b(in.down), 0.0
	if in.turn {
		wheel += y * zoomKeys * dt
		x, y, roll = 0, 0, x
	} else if x != 0 && y != 0 {
		x, y = x*math.Sqrt2/2, y*math.Sqrt2/2
	}
	keys := x != 0 || y != 0
	rate := panRate(c.altitude(radius) / radius)
	if dx == 0 && dy == 0 {
		g.edge = 0
	} else {
		g.edge += dt
		e := math.Min(edgeShare, edgeMost/rate) * math.Min(1, g.edge/edgeRamp)
		x, y = x+e*float64(dx), y-e*float64(dy)
	}
	x, y = x*in.rotate, y*in.rotate

	if !g.held {
		soft := panGlide * in.glide
		if g.thrown {
			soft = throwGlide * in.glide
		}
		if x != 0 || y != 0 {
			soft, g.thrown = 0, false
			if keys && in.glide > 0 {
				soft = panSoft
			}
		} else if math.Hypot(g.x, g.y) < 0.01 {
			g.x, g.y = 0, 0
		}
		right, up := runOut(&g.x, x, soft, dt), runOut(&g.y, y, soft, dt)
		c.move(right*rate, up*rate)
	}
	soft := 0.0
	if in.glide > 0 {
		soft = panSoft
	}
	if roll == 0 && math.Abs(g.roll) < 0.01 {
		g.roll = 0
	}
	c.Rotate(c.Dir, -runOut(&g.roll, roll*in.rotate, soft, dt)*rollKeys)

	if in.invertZoom {
		wheel = -wheel
	}
	return g.ride(wheel*in.zoom, dt)
}

// ride takes in notches of the wheel and gives out what is to be done of them now.
func (g *camGlide) ride(wheel, dt float64) float64 {
	if wheel*g.zoom < 0 {
		g.zoom = 0 // the other way at once
	}
	g.zoom = mathx.Clamp(g.zoom+wheel, -zoomMost, zoomMost)
	now := g.zoom * (1 - math.Exp(-dt/zoomSoft))
	if math.Abs(g.zoom-now) < 0.01 {
		now = g.zoom
	}
	g.zoom -= now
	return now
}

// grab is the middle button going down: what is still moving stops.
func (g *camGlide) grab() { *g = camGlide{zoom: g.zoom, held: true} }

// pulled notes how fast the view was pulled from was to where c is now, dt seconds later.
func (g *camGlide) pulled(was, c *OrbitCamera, radius, dt float64) {
	if dt <= 0 {
		return
	}
	went := rl.Vector3Subtract(c.Dir, was.Dir)
	per := panRate(c.altitude(radius)/radius) * dt
	k := 1 - math.Exp(-dt/throwSense)
	g.x += (float64(rl.Vector3DotProduct(went, was.Right()))/per - g.x) * k
	g.y += (float64(rl.Vector3DotProduct(went, was.Up))/per - g.y) * k
}

// release lets the planet go: it turns on as fast as it was pulled.
func (g *camGlide) release() {
	g.held, g.thrown = false, true
	switch fast := math.Hypot(g.x, g.y); {
	case fast < throwLeast:
		g.x, g.y = 0, 0
	case fast > throwMost:
		g.x, g.y = g.x*throwMost/fast, g.y*throwMost/fast
	}
}

// ---------------------------------------------------------------- the wheel

// wheelSense makes notches out of what the wheel or the trackpad says.
//
// A Mac speaks two languages. A mouse wheel gives lines, sped up by the system: a
// slow notch is a tenth of a line and a quick one ten, so a camera that takes them
// as they are creeps and then leaps. A trackpad or a Magic Mouse gives pixels, many
// times a second and for a while after the fingers are gone; raylib divides them by
// ten. Lines come in steps of 1/65536 and tenths of pixels don't, which is how the
// two are told apart: raylib doesn't pass on what macOS knows about it.
type wheelSense struct {
	touch float64 // for how much longer it counts as a trackpad, seconds
}

const (
	touchShare = 0.25 // of a notch for ten pixels: two fingers over a third of the pad come three times closer
	touchHold  = 0.3
)

func (s *wheelSense) notches(v rl.Vector2, dt float64, mac bool) float64 {
	x, y := float64(v.X), float64(v.Y)
	if x == 0 && y == 0 {
		s.touch = math.Max(0, s.touch-dt)
		return 0
	}
	if mac {
		lines := func(v float64) bool { return v*65536 == math.Trunc(v*65536) }
		if s.touch > 0 || !lines(x) || !lines(y) {
			s.touch = touchHold
			return y * touchShare // sideways is not zooming
		}
	}
	if math.Abs(x) > math.Abs(y) {
		y = x // Shift turns a Mac's wheel sideways
	}
	if mac {
		return math.Copysign(1+math.Log(math.Max(1, math.Abs(y))), y)
	}
	return y
}

// ---------------------------------------------------------------- flights

// camFlight takes the camera over the planet to another place, for what is close
// enough in the mind to be seen on the way: an alert on the planet in view, as in
// Titans. Whoever takes hold of the camera meanwhile is there at once.
type camFlight struct {
	on       bool
	t, dur   float64
	from, to OrbitCamera
	last     rl.Vector3 // where it left the camera: moved by anything else, it ends
}

// fly starts one for c, which is at its goal already, from where it was.
func (f *camFlight) fly(from OrbitCamera, c *OrbitCamera) {
	a, b := mvec(from.Dir).Norm(), mvec(c.Dir).Norm()
	ang := a.AngleTo(b)
	if ang < 1e-4 || ang > math.Pi-0.01 {
		*f = camFlight{}
		return
	}
	f.start(from, c, 0.2+0.25*ang/math.Pi)
}

// glide is fly in secs, also for one that only comes closer or goes farther out.
func (f *camFlight) glide(from OrbitCamera, c *OrbitCamera, secs float64) {
	if mvec(from.Dir).Dot(mvec(c.Dir)) < -0.999 {
		*f = camFlight{}
		return
	}
	f.start(from, c, secs)
}

func (f *camFlight) start(from OrbitCamera, c *OrbitCamera, secs float64) {
	c.Up = vec(carry(mvec(from.Up), mvec(from.Dir).Norm(), mvec(c.Dir).Norm())) // straight there, without a turn
	c.orthonormalize()
	*f = camFlight{on: true, dur: secs, from: from, to: *c}
	*c = from
	f.last = c.Dir
}

func (f *camFlight) frame(c *OrbitCamera, dt float64) {
	if !f.on {
		return
	}
	if c.Dir != f.last || c.Radius != f.to.Radius {
		f.on = false
		return
	}
	if f.t += dt; f.t >= f.dur {
		c.Dir, c.Up, c.Dist, c.TiltOff, c.head = f.to.Dir, f.to.Up, f.to.Dist, f.to.TiltOff, heading{}
		f.on = false
		return
	}
	a, b := mvec(f.from.Dir).Norm(), mvec(f.to.Dir).Norm()
	at := a.Slerp(b, ease(f.t/f.dur)).Norm()
	c.Dir, c.Up, c.Dist = vec(at), vec(carry(mvec(f.from.Up), a, at)), f.dist()
	c.TiltOff = f.from.TiltOff + (f.to.TiltOff-f.from.TiltOff)*ease(math.Min(1, f.t/f.dur))
	c.orthonormalize()
	f.last = c.Dir
}

// land ends it at its goal: whoever takes hold of the camera on the way goes on from there.
func (f *camFlight) land(c *OrbitCamera) {
	if f.on && c.Dir == f.last {
		f.t = f.dur
		f.frame(c, 0)
	}
	f.on = false
}

func (f *camFlight) dist() float64 {
	k := ease(math.Min(1, f.t/f.dur))
	return f.from.Dist + (f.to.Dist-f.from.Dist)*k
}

// stopCamera ends whatever the camera was still doing: it is about to be put
// somewhere else.
func (a *App) stopCamera() {
	a.glide = camGlide{held: a.glide.held}
	a.flight, a.zoomOn = camFlight{}, planetGrab{}
}

// flyTo is jumpTo, but on the planet in view it flies there.
func (a *App) flyTo(body protocol.BodyID, pos mathx.Vec3) {
	was, near := a.cam, body == a.focus && !a.sys.on && a.sys.mix == 0
	a.jumpTo(body, pos)
	if near {
		a.flight.fly(was, &a.cam)
	}
}
