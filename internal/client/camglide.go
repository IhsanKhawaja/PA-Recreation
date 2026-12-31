package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The camera has some weight, the same as in Planetary Annihilation: Titans, where it
// was measured (ASKS.md): what the wheel or a pull at the planet asks for is not done
// at once, but two thirds of it every camLag seconds. That is quick enough to follow
// the hand and slow enough to see the ground go by.
//
// Settings > General > Camera friction is Titans' own setting: at 25 a planet that is
// let go of comes to rest as fast as it follows the hand, with less friction it spins
// on, and at 50 the view stops dead. Whatever puts the camera somewhere else ends all
// of it (App.stopCamera).

const (
	camLag       = 0.055 // seconds until two thirds are done
	zoomMost     = 12.0  // notches that can be waiting, so a spun wheel or a flung trackpad ends soon
	zoomKeys     = 8.0   // notches a second, with the keys
	dragPace     = 1.3   // the ground goes this many times as far as the mouse that pulls it
	rollKeys     = 1.4   // radians a second that the view turns with the keys
	rollDrag     = 0.005 // and radians a pixel with the mouse
	frictionUsed = 25.0  // Titans' default
	frictionFull = 50.0  // no running on at all
)

// spinOn is for how long the view runs on with a friction: two thirds are over after that many seconds.
func spinOn(friction float64) float64 {
	f := mathx.Clamp(friction, 1, frictionFull)
	return camLag * (frictionFull - f) / f
}

// camGlide is what the camera has yet to do. Speeds are in those of the keys, which
// go by the height, so a glide looks the same while zooming.
type camGlide struct {
	zoom float64  // notches, + = in
	drag screenPt // pixels that the planet still has to go after the mouse
	x, y float64  // speed to the right and up on the screen, with the keys
	roll float64
	held bool    // the middle button has the planet
	edge float64 // for how long the cursor has been at the window's edge, seconds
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

	rest := spinOn(in.friction)
	set := math.Min(rest, camLag) // to get going
	if !g.held {
		soft := rest
		if x != 0 || y != 0 {
			g.drag = screenPt{} // any key stops a planet that spins
			if soft = 0; keys {
				soft = set
			}
		} else if math.Hypot(g.x, g.y) < 0.01 {
			g.x, g.y = 0, 0
		}
		right, up := runOut(&g.x, x, soft, dt), runOut(&g.y, y, soft, dt)
		c.move(right*rate, up*rate)
	}
	if roll == 0 && math.Abs(g.roll) < 0.01 {
		g.roll = 0
	}
	c.Rotate(c.Dir, -runOut(&g.roll, roll*in.rotate, set, dt)*rollKeys)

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
	now := g.zoom * (1 - math.Exp(-dt/camLag))
	if math.Abs(g.zoom-now) < 0.01 {
		now = g.zoom
	}
	g.zoom -= now
	return now
}

// grab is the middle button going down: what is still moving stops.
func (g *camGlide) grab() { *g = camGlide{zoom: g.zoom, held: true} }

// pull moves the planet after a mouse that went by moved pixels while it had it, for
// dt seconds, and gives out by how many pixels that is now.
func (g *camGlide) pull(moved screenPt, friction, dt float64) screenPt {
	soft := spinOn(friction)
	if g.held {
		soft = math.Min(soft, camLag)
	}
	g.drag.X, g.drag.Y = g.drag.X+moved.X*dragPace, g.drag.Y+moved.Y*dragPace
	k := 1.0
	if soft > 0 && math.Hypot(g.drag.X, g.drag.Y) > 0.2 {
		k = 1 - math.Exp(-dt/soft)
	}
	now := screenPt{g.drag.X * k, g.drag.Y * k}
	g.drag.X, g.drag.Y = g.drag.X-now.X, g.drag.Y-now.Y
	return now
}

// release lets the planet go: it turns on as fast as it was going and runs out with
// the friction.
func (g *camGlide) release(friction float64) {
	k := spinOn(friction)
	if k > 0 {
		k /= math.Min(k, camLag)
	}
	g.held, g.drag.X, g.drag.Y = false, g.drag.X*k, g.drag.Y*k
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
	touchShare = 0.33 // of a notch for ten pixels: two fingers over a third of the pad come three times closer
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
// enough in the mind to be seen on the way: a fight on the planet in view, as in
// Titans. Whoever takes hold of the camera meanwhile is there at once.
type camFlight struct {
	on       bool
	quick    bool // most of the way at once, as the wheel does it, instead of a slow start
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
	f.start(from, c, flightTime)
	f.quick = true
}

// flightTime is how long a flight to a fight takes, seconds. In Titans the way from the
// solar system to a planet, the one flight that could be measured, takes 0.55 to 0.85.
const flightTime = 0.5

// way is how much of the flight is done, 0 to 1.
func (f *camFlight) way() float64 {
	t := math.Min(1, f.t/f.dur)
	if f.quick {
		const lags = 6
		return (1 - math.Exp(-lags*t)) / (1 - math.Exp(-lags))
	}
	return ease(t)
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
	at := a.Slerp(b, f.way()).Norm()
	c.Dir, c.Up, c.Dist = vec(at), vec(carry(mvec(f.from.Up), a, at)), f.dist()
	c.TiltOff = f.from.TiltOff + (f.to.TiltOff-f.from.TiltOff)*f.way()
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
	return f.from.Dist + (f.to.Dist-f.from.Dist)*f.way()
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
