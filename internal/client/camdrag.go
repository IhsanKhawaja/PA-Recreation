package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Dragging with the middle button pulls the world: the ground that was under
// the cursor stays under it, at every zoom. Over a planet the camera is turned
// about its center until that is so again; in the system view the camera slides,
// and what was under the cursor comes along.

// lens turns points on the screen into directions, for the camera cam on a
// w x h screen. Pure, and in float64: raylib's own rays need a window, and are
// too coarse to hold on to a spot from far away.
type lens struct {
	eye, front, right, up mathx.Vec3
	w, h                  float64
	px                    float64 // how far one pixel reaches to the side at distance 1
}

func lensOf(cam rl.Camera3D, w, h float64) lens {
	l := lens{eye: mvec(cam.Position), w: w, h: h, px: math.Tan(float64(cam.Fovy)*math.Pi/360) / (h / 2)}
	l.front = mvec(cam.Target).Sub(l.eye).Norm()
	l.right = l.front.Cross(mvec(cam.Up)).Norm()
	l.up = l.right.Cross(l.front)
	return l
}

// ray is the direction from the eye through p.
func (l lens) ray(p screenPt) mathx.Vec3 {
	return l.front.Add(l.right.Scale((p.X - l.w/2) * l.px)).Add(l.up.Scale((l.h/2 - p.Y) * l.px)).Norm()
}

// onBall is where the ray from eye along dir meets a ball of radius r around the
// origin, as a unit vector, and how much ground a pixel up or down is there, for
// a camera whose pixels are 1 wide at distance 1: the farther and the flatter, the
// more.
func onBall(eye, dir mathx.Vec3, r float64) (at mathx.Vec3, reach float64, ok bool) {
	b := eye.Dot(dir)
	q := b*b - (eye.Dot(eye) - r*r)
	if q < 0 || b > 0 {
		return mathx.Vec3{}, 0, false
	}
	s := math.Sqrt(q)
	if -b-s < 0 {
		return mathx.Vec3{}, 0, false // the eye is inside
	}
	return eye.Add(dir.Scale(-b - s)).Norm(), (-b - s) / math.Max(s/r, 1e-9), true
}

// planetGrab is the spot of ground a middle-drag holds on to.
type planetGrab struct {
	on   bool
	at   mathx.Vec3 // unit, planet-local
	r    float64    // and its distance from the planet's center
	lift float64    // how far a hill lifted the camera (camground.go) when it was last held
}

const (
	// grabReach: the cursor holds ground of which a pixel is up to this many times
	// as much as in the middle of the screen. Toward the planet's rim and the
	// horizon it gets more and more, and the camera would leap.
	grabReach = 2.5
	// grabNoRoll: up to this (cosine of the) angle from the middle of the view
	// the planet only slides past; toward grabRoll it also rolls, as a ball does
	// that is pulled at its rim. Without that it would spin there.
	grabNoRoll, grabRoll = 0.65, 0.35
	// zoomTurn is how far zooming in turns the planet at most, radians a notch: what is
	// at its rim comes in a little later than it should instead of whipping around.
	zoomTurn = 0.3
	// zoomNear: while the height halves, the way to that spot shrinks by a sixth at least.
	zoomNear = 0.25
	// grabFlat is the least steepness that sideways speeds are divided by when
	// the cursor drags the sky.
	grabFlat = 0.25
)

// pullPlanet is one frame of a middle-drag over a planet with the camera c. The
// cursor is at p and came from p-moved. lift is how far the ground lifts the
// camera where it is now, and pick finds the ground under a ray, relative to the
// planet's center. Beside the planet and at its rim there is nothing to hold on
// to: there the planet turns by what the cursor moved, as fast as in the middle
// of the screen, until it is over ground again.
func (g *planetGrab) pullPlanet(c *OrbitCamera, p, moved screenPt, w, h float64, lift func() float64, pick func(eye, dir mathx.Vec3) (mathx.Vec3, bool)) {
	most := grabReach * c.altitude(c.Radius) / math.Cos(c.EffectiveTilt())
	view := func(lift float64) lens { return c.lensOver(lift, w, h) }
	if !g.on {
		by := lift()
		l := view(by)
		if at, ok := pick(l.eye, l.ray(p)); ok {
			// The same place, but for a slope beyond a valley: where the ray goes
			// down to that height is nearer, and pulling from there doesn't leap.
			if near, reach, ok := onBall(l.eye, l.ray(p), at.Len()); ok && reach <= most {
				*g = planetGrab{on: true, at: near, r: at.Len(), lift: by}
				return
			}
		}
		g.push(c, moved, l.px)
		return
	}
	// Turning the camera moves the spot under the cursor by the same turn. The
	// other rounds are for the heading, which depends on where the camera ends up,
	// and for what float32 leaves over.
	if !g.hold(c, p, most, view) {
		g.on = false
		g.push(c, moved, view(g.lift).px)
		return
	}
	// A hill lifts the camera, or lets it down again: that moves the view over the
	// ground by itself. Making up for it would take leaps, so hold on to what is
	// under the cursor then.
	if by := lift(); math.Abs(by-g.lift) > 1e-4 {
		g.lift = by
		l := view(by)
		if g.at, _, g.on = onBall(l.eye, l.ray(p), g.r); !g.on {
			*g = planetGrab{}
		}
	}
}

// hold turns c until the held spot is under p again. It fails where a pixel there
// is more than most of ground.
func (g *planetGrab) hold(c *OrbitCamera, p screenPt, most float64, view func(lift float64) lens) bool {
	c.head.begin(c)
	free := false
	for range 4 {
		l := view(g.lift)
		q, reach, ok := onBall(l.eye, l.ray(p), g.r)
		if !ok || reach > most {
			return false
		}
		turn := mathx.Vec3{}
		if axis := q.Cross(g.at); axis.Len() >= 1e-7 {
			turn = axis.Norm().Scale(q.AngleTo(g.at))
		}
		// Any turn about the spot itself keeps it there too: take the one that
		// leaves the view turned about its middle as it was (camheading.go).
		d := mvec(c.Dir)
		if mid := g.at.Dot(d); mid > grabRoll {
			turn = turn.Add(g.at.Scale(smoothstep(grabRoll, grabNoRoll, mid) * (c.head.off(c) - turn.Dot(d)) / mid))
			free = free || mid < grabNoRoll
		} else {
			free = true
		}
		if turn.Len() < 1e-7 {
			break
		}
		c.Rotate(vec(turn.Norm()), turn.Len())
	}
	c.head.end(c, free)
	return true
}

// lensOver is the lens of c over its planet, lifted off the ground by lift, with the
// planet's center at the origin.
func (c *OrbitCamera) lensOver(lift, w, h float64) lens {
	cam := c.Camera3D()
	cam.Position, cam.Target = rl.Vector3Subtract(cam.Position, c.Target), rl.Vector3Subtract(cam.Target, c.Target)
	l := lensOf(cam, w, h)
	l.eye = l.eye.Add(l.eye.Norm().Scale(lift))
	return l
}

// zoomIn brings c wheel notches closer with the cursor at p, and what was under the
// cursor when that began stays under it. While the view tilts on the way down, that
// alone would take the camera away again from what is above the middle, so it also
// gets nearer to the spot by some of what it loses in height (zoomNear). Beside
// the planet there is nothing to hold, and it goes straight down, as in Titans.
func (g *planetGrab) zoomIn(c *OrbitCamera, wheel float64, p screenPt, w, h float64, lift func() float64, pick func(eye, dir mathx.Vec3) (mathx.Vec3, bool)) {
	if !g.on {
		by := lift()
		l := c.lensOver(by, w, h)
		at, ok := pick(l.eye, l.ray(p))
		*g = planetGrab{on: ok, at: at.Norm(), r: at.Len(), lift: by}
	}
	high := c.Dist - c.Radius
	c.zoomBy(wheel, c.Radius)
	low := c.Dist - c.Radius
	if !g.on || low >= high {
		return
	}
	far := mvec(c.Dir).AngleTo(g.at)
	most := far * math.Pow(low/high, zoomNear)
	g.lift = lift()
	by := far - most
	try := *c
	if g.hold(&try, p, math.Inf(1), func(by float64) lens { return try.lensOver(by, w, h) }) && mvec(try.Dir).AngleTo(g.at) <= most {
		if by = mvec(c.Dir).AngleTo(mvec(try.Dir)); by <= zoomTurn*wheel {
			*c = try
			return
		}
	}
	if axis := mvec(c.Dir).Cross(g.at); axis.Len() > 1e-7 {
		c.steady(func() { c.Rotate(vec(axis.Norm()), math.Min(by, zoomTurn*wheel)) })
	}
}

// push turns the planet by a drag of moved pixels.
func (g *planetGrab) push(c *OrbitCamera, moved screenPt, px float64) {
	k := px * c.altitude(c.Radius) / c.Radius
	c.steady(func() { c.Orbit(moved.X*k, moved.Y*k/math.Max(math.Cos(c.EffectiveTilt()), grabFlat)) })
}

// middleDrag runs the middle button for one frame, after the wheel, so that the
// ground stays under the cursor while zooming too. read is false while a menu is open.
// With Alt it turns the view about its middle instead, as in Titans.
func (a *App) middleDrag(frame, alpha float64, read, turn bool) {
	if !read || !middleDown() {
		a.pull, a.slide = planetGrab{}, 0
		if a.glide.held {
			a.glide.release()
		}
		return
	}
	if !a.glide.held {
		a.glide.grab()
	}
	d := mouseMoved()
	p, moved := mousePt(), screenPt{float64(d.X), float64(d.Y)}
	if middlePressed() {
		moved = screenPt{}
	}
	w, h := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	if turn {
		c := a.viewCam()
		c.Rotate(c.Dir, moved.X*rollDrag)
		a.pull, a.slide, a.glide.x, a.glide.y = planetGrab{}, 0, 0, 0
		return
	}
	if a.sys.on {
		a.pull = planetGrab{}
		l := lensOf(a.sys.cam.Camera3D(), w, h)
		if a.slide == 0 {
			a.slide = slideDepth(l, p, a.zoomBodies(alpha), a.sys.cam.Dist)
		}
		a.sys.cam.Pan(-moved.X*l.px*a.slide, moved.Y*l.px*a.slide)
		return
	}
	a.slide = 0
	was := a.cam
	a.pull.pullPlanet(&a.cam, p, moved, w, h, a.camLifted, a.pickGround)
	a.glide.pulled(&was, &a.cam, a.cam.Radius, frame)
}

// camLifted is how far the ground lifts the planet camera (camground.go).
func (a *App) camLifted() float64 {
	c := a.cam.Camera3D()
	return float64(rl.Vector3Distance(a.overGround(c).Position, c.Position))
}

// pickGround is the ground of the planet in view under a ray, all relative to its center.
func (a *App) pickGround(eye, dir mathx.Vec3) (mathx.Vec3, bool) {
	pm := a.meshOf(a.focus)
	if pm == nil {
		return mathx.Vec3{}, false
	}
	at, _, ok := pm.pick(eye, dir, mathx.Vec3{})
	return at, ok
}

// slideDepth is how far ahead of the camera the thing under the cursor is: a
// body, or else the point the camera turns about.
func slideDepth(l lens, p screenPt, bodies []zoomBody, pivot float64) float64 {
	if id, on, ok := pickZoomBody(l, p, bodies); ok && on {
		for _, b := range bodies {
			if b.ID == id {
				return math.Max(b.Pos.Sub(l.eye).Dot(l.front), pivot*0.01)
			}
		}
	}
	return pivot
}
