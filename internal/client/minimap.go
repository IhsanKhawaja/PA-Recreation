package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The minimap in the bottom right corner, after Planetary Annihilation: Titans'
// second camera there. It shows the whole solar system, and one planet after
// scrolling in on it. Pure logic; minimapdraw.go draws it and reads the mouse.
//
// It is a drawing of its own and not the battle a second time: every body is a
// small ball in the colors of its ground, and units are dots. A real solar system
// is nearly all empty, so on the map planets are far larger than they are and
// closer together. A moon is on the side of its planet that it is really on, but
// every ball is turned as the camera sees its planet: what is in the view is in the
// middle of it, and up is up. A second button turns them all around.

// miniBody is a body on the map. The map's space has the sun in the middle, or the
// first planet where there is no sun, and a usual planet has radius 1.
type miniBody struct {
	id protocol.BodyID // 0 = the sun
	at mathx.Vec3
	r  float64

	gone bool // it has broken apart

	belt *beltRing // not a body but the asteroid belt: r is as far as it reaches
}

const (
	mapSunR   = 0.5
	mapTilt   = 70 * math.Pi / 180 // how high the map's eye is above the orbits
	mapGap    = 1.08               // room between two neighbors, as seen from there
	mapUsualR = 500.0              // a planet of this radius is 1 on the map
	mapFill   = 0.94               // how much of the map the system takes
	mapGlobe  = 0.455              // a planet's radius when it has the map to itself, in map heights
	mapClose  = 4.0                // how far one can scroll in on it
	mapNotch  = 1.3                // ... by this much a notch
	mapSlack  = 5.0                // a click this many pixels beside a planet is still on it
	mapTurn   = 11.0               // how fast the map turns to a new view, 1/s
	mapMany   = 6                  // with more bodies than this the planets' orbits are only this far apart,
	mapStep   = 1.6                // so that none gets too small: one makes room for another where they pass
	mapBelt   = 0.5                // half of how wide an asteroid belt is
)

// mapLayout places s's bodies on the map. Seen from mapTilt none ever hides or
// touches another, wherever they are in their orbits. In a system of many bodies
// the planets' orbits are close together, and a planet is moved out a little while it
// passes one on an orbit inside its own. A belt is one orbit, with all of its asteroids on it.
func mapLayout(s *protocol.Snapshot, sun mathx.Vec3, hasSun bool, belts ...beltRing) []miniBody {
	size := func(r float64) float64 { return mathx.Clamp(math.Pow(r/mapUsualR, 0.6), 0.5, 1.3) }
	kids := func(of protocol.BodyID, at mathx.Vec3) (out []protocol.BodyState) {
		for _, b := range s.Bodies {
			if b.Parent == of && s.Tick >= b.Comes { // an asteroid that hasn't come yet is one of the belt's stones
				out = append(out, b)
			}
		}
		slices.SortStableFunc(out, func(a, b protocol.BodyState) int {
			return cmp.Compare(a.Pos.Dist(at), b.Pos.Dist(at))
		})
		return out
	}
	var out []miniBody
	tight := len(s.Bodies) > mapMany
	type family struct { // a planet and its moons
		dir      mathx.Vec3
		d, reach float64
	}
	var inner []family
	// place puts down what circles id, whose place on the map is not known yet:
	// around the origin, and moved there later. It returns how far all of it reaches.
	var place func(id protocol.BodyID, r float64, pos mathx.Vec3) (reach float64)
	place = func(id protocol.BodyID, r float64, pos mathx.Vec3) float64 {
		reach := r
		least := 0.0 // in a tight system: the outer edge of the last belt
		var ring struct {
			at, d float64 // where the last belt is, and where that is on the map
		}
		belts := belts
		if id != 0 {
			belts = nil
		}
		ring.at = math.Inf(-1)
		lay := func(upTo float64) { // the belts that are closer to the sun than that
			for len(belts) > 0 && belts[0].orbit-beltCatch < upTo {
				from := reach
				if tight {
					from = r
					for _, f := range inner {
						from = math.Max(from, f.d+f.reach)
					}
				}
				b := belts[0]
				ring.at, ring.d = b.orbit, (from+mapBelt)*mapGap/math.Sin(mapTilt)
				least = ring.d + mapBelt
				reach = math.Max(reach, least)
				out = append(out, miniBody{r: least, belt: &b})
				belts = belts[1:]
			}
		}
		for _, k := range kids(id, pos) {
			if id == 0 {
				far := k.Pos.Dist(pos)
				lay(far)
				if math.Abs(far-ring.at) < beltCatch && k.Radius <= beltLargest {
					dir := mathx.V3(k.Pos.X-pos.X, 0, k.Pos.Z-pos.Z).Norm()
					out = append(out, miniBody{id: k.ID, at: dir.Scale(ring.d), r: 0.8 * size(k.Radius), gone: k.Gone(s.Tick)})
					continue
				}
			}
			from := len(out)
			kr := size(k.Radius)
			out = append(out, miniBody{id: k.ID, r: kr, gone: k.Gone(s.Tick)})
			own := place(k.ID, kr, k.Pos)
			d := (reach + own) * mapGap / math.Sin(mapTilt)
			dir := k.Pos.Sub(pos)
			dir.Y = 0
			if dir = dir.Norm(); dir == (mathx.Vec3{}) {
				if reach == 0 { // no sun: the first planet is the middle
					reach = own
					continue
				}
				dir = mathx.V3(1, 0, 0)
			}
			if tight && id == 0 {
				d = (math.Max(r, least) + own) * mapGap / math.Sin(mapTilt)
				for _, f := range inner {
					d = math.Max(d, f.d+mapStep)
				}
				for _, f := range inner {
					d = math.Max(d, clearOf(f.d, f.dir.Dot(dir), (f.reach+own)*mapGap/math.Sin(mapTilt)))
				}
				inner = append(inner, family{dir, d, own})
			}
			for i := from; i < len(out); i++ {
				out[i].at = out[i].at.Add(dir.Scale(d))
			}
			reach = math.Max(reach, d+own)
		}
		lay(math.Inf(1))
		return reach
	}
	if hasSun {
		out = append(out, miniBody{r: mapSunR})
		place(0, mapSunR, sun)
	} else if roots := kids(0, mathx.Vec3{}); len(roots) > 0 {
		place(0, 0, roots[0].Pos)
	}
	return out
}

// clearOf is how far out something has to be to stay room away from something that is
// at distance d, with the cosine c between their directions: 0 if it is anyway.
func clearOf(d, c, room float64) float64 {
	h := room*room - d*d*(1-c*c)
	if h <= 0 {
		return 0
	}
	return math.Max(d*c+math.Sqrt(h), 0)
}

func findMiniBody(bs []miniBody, id protocol.BodyID) (miniBody, bool) {
	i := slices.IndexFunc(bs, func(b miniBody) bool { return b.id == id && id != 0 })
	if i < 0 {
		return miniBody{}, false
	}
	return bs[i], true
}

// mapWay is where something that flies between two planets is on the map, as far along between
// them as it is really, and where it gets to the other one. Those that come the other way have a
// lane of their own.
func mapWay(pos mathx.Vec3, left, bound protocol.BodyID, s *protocol.Snapshot, bs []miniBody) (at, end mathx.Vec3, ok bool) {
	from, ok1 := findMiniBody(bs, left)
	to, ok2 := findMiniBody(bs, bound)
	f, ok3 := findBody(*s, left)
	t, ok4 := findBody(*s, bound)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return at, end, false
	}
	gone, still := math.Max(pos.Dist(f.Pos)-f.Radius, 0), math.Max(pos.Dist(t.Pos)-t.Radius, 0)
	dir := to.at.Sub(from.at).Norm()
	lane := dir.Cross(mapFront).Norm().Scale(mapLane)
	start := from.at.Add(dir.Scale(from.r)).Add(lane)
	end = to.at.Sub(dir.Scale(to.r)).Add(lane)
	return start.Lerp(end, gone/math.Max(gone+still, 1e-9)), end, true
}

// mapLane is how far beside the straight line between two planets they fly on the map.
const mapLane = 0.13

// The map's space is seen from far away, so that nothing gets smaller with
// distance, and always from the same side.
var (
	mapFront = mathx.V3(0, -math.Sin(mapTilt), -math.Cos(mapTilt))
	mapUp    = mathx.V3(0, math.Cos(mapTilt), -math.Sin(mapTilt))
	mapRight = mapFront.Cross(mapUp)
)

// mapEye is what part of the map's space shows, and how the balls are turned.
type mapEye struct {
	mid       mathx.Vec3 // what is in the middle of the picture
	scale     float64    // pixels per unit
	alone     float64    // 1 = one planet has the map to itself, 0 = everything shows
	front, up mathx.Vec3 // of the balls: a planet's ground at -front is in its middle
}

func (e *mapEye) right() mathx.Vec3 { return e.front.Cross(e.up) }

// project is where p is, in pixels from the middle, x right and y down.
func (e *mapEye) project(p mathx.Vec3) screenPt {
	d := p.Sub(e.mid)
	return screenPt{d.Dot(mapRight) * e.scale, -d.Dot(mapUp) * e.scale}
}

// spot is where the ground of b in direction n is in the map's space. ok is false
// on the side that is turned away.
func (e *mapEye) spot(b miniBody, n mathx.Vec3) (p mathx.Vec3, ok bool) {
	p = b.at.Add(e.turned(n).Scale(b.r))
	return p, n.Dot(e.front) < 0.02
}

// turned is a planet's direction n in the map's space, as its ball is turned.
func (e *mapEye) turned(n mathx.Vec3) mathx.Vec3 {
	return mapRight.Scale(n.Dot(e.right())).Add(mapUp.Scale(n.Dot(e.up))).Add(mapFront.Scale(n.Dot(e.front)))
}

// ground is the other way around: the direction from a planet's center that is v on
// the map.
func (e *mapEye) ground(v mathx.Vec3) mathx.Vec3 {
	return e.right().Scale(v.Dot(mapRight)).Add(e.up.Scale(v.Dot(mapUp))).Add(e.front.Scale(v.Dot(mapFront)))
}

// onGlobe is the place of b under pixel p, as a direction from its center. Beside
// it, ok is false and the place is the nearest one at the rim.
func (e *mapEye) onGlobe(b miniBody, p screenPt) (dir mathx.Vec3, ok bool) {
	c := e.project(b.at)
	k := math.Max(b.r*e.scale, 1e-9)
	x, y := (p.X-c.X)/k, (c.Y-p.Y)/k
	d := math.Hypot(x, y)
	if ok = d <= 1; d > 0.995 {
		x, y, d = x/d*0.995, y/d*0.995, 0.995
	}
	return e.right().Scale(x).Add(e.up.Scale(y)).Sub(e.front.Scale(math.Sqrt(1 - d*d))).Norm(), ok
}

// pick is the body under pixel p, or just beside it.
func (e *mapEye) pick(bs []miniBody, p screenPt) (hit miniBody, ok bool) {
	best := mapSlack
	for _, b := range bs {
		if b.id == 0 || b.gone {
			continue
		}
		if gap := e.project(b.at).dist(p) - b.r*e.scale; gap < best {
			best, hit, ok = gap, b, true
		}
	}
	return hit, ok
}

// systemEye shows all of bs on a round map that is size pixels wide.
func systemEye(bs []miniBody, size float64) mapEye {
	e := mapEye{scale: 1}
	lo, hi := screenPt{math.Inf(1), math.Inf(1)}, screenPt{math.Inf(-1), math.Inf(-1)}
	for _, b := range bs {
		p := e.project(b.at)
		lo = screenPt{math.Min(lo.X, p.X-b.r), math.Min(lo.Y, p.Y-b.r)}
		hi = screenPt{math.Max(hi.X, p.X+b.r), math.Max(hi.Y, p.Y+b.r)}
	}
	if len(bs) == 0 {
		return e
	}
	e.mid = mapRight.Scale((lo.X + hi.X) / 2).Sub(mapUp.Scale((lo.Y + hi.Y) / 2))
	reach := 0.0
	for _, b := range bs {
		p := e.project(b.at)
		reach = math.Max(reach, math.Hypot(p.X, p.Y)+b.r)
	}
	e.scale = mapFill * size / 2 / reach
	return e
}

// globeEye shows b alone.
func globeEye(b miniBody, zoom, h float64) mapEye {
	return mapEye{mid: b.at, scale: mapGlobe * h * zoom / b.r, alone: 1}
}

// toward moves e the share t of the way to goal.
func (e *mapEye) toward(goal mapEye, t float64) {
	turn := func(v, a, b, half mathx.Vec3, share float64) mathx.Vec3 { // v by the turn that brings a to b, about half if they are opposite
		axis := a.Cross(b)
		ang := a.AngleTo(b)
		if axis.Len() < 1e-6 {
			if ang < 1 {
				return v
			}
			axis = half
		}
		return rotateAbout(mathx.Vec3{}, axis.Norm(), ang*share).applyDir(v)
	}
	front, up := turn(e.front, e.front, goal.front, e.up, t), turn(e.up, e.front, goal.front, e.up, t)
	up = turn(up, up, goal.up.ProjectOnPlane(front).Norm(), front, t)
	e.front, e.up = front.Norm(), up.ProjectOnPlane(front).Norm()
	e.mid = e.mid.Lerp(goal.mid, t)
	e.scale *= math.Pow(goal.scale/e.scale, t)
	e.alone += (goal.alone - e.alone) * t
}

// miniMap is the minimap's state.
type miniMap struct {
	globe bool            // one planet, else the whole system
	body  protocol.BodyID // which
	far   bool            // from behind
	zoom  float64         // of the planet, 1 to mapClose
	focus protocol.BodyID // the body in view when it last looked
	eye   mapEye          // as it is drawn, on its way to where it should be
	ready bool            // eye has been set

	shown   bool
	box     screenRect    // the map itself
	buttons [3]screenRect // back to the commander, whole system or planet, far side
	compass screenRect    // north.go
	bodies  []miniBody    // this frame's

	over   bool            // the mouse is on it, and not in the middle of something else
	inside bool            // the mouse buttons that are down went down on it
	held   bool            // the left button moves the camera
	on     protocol.BodyID // ... over this body
	last   screenPt        // where it moved it to last
}

// goal is where the map's eye should be for a camera over dir with up above.
func (m *miniMap) goal(dir, up mathx.Vec3) mapEye {
	size := m.box.Max.X - m.box.Min.X
	e := systemEye(m.bodies, size)
	if b, ok := findMiniBody(m.bodies, m.body); ok && m.globe {
		e = globeEye(b, m.zoom, size)
	}
	if e.front, e.up = dir.Neg(), up; m.far {
		e.front = dir
	}
	return e
}

// follow brings the eye dt seconds nearer to where it should be. While the button
// is held the planet stands still, or it would run away under the mouse.
func (m *miniMap) follow(dir, up mathx.Vec3, dt float64) {
	g := m.goal(dir, up)
	switch {
	case !m.ready:
		m.eye, m.ready = g, true
	case m.held:
	default:
		m.eye.toward(g, 1-math.Exp(-mapTurn*dt))
	}
}

// look keeps to the planet that the camera is on.
func (m *miniMap) look(focus protocol.BodyID) {
	if m.focus != focus {
		m.focus, m.body = focus, focus
	}
	if m.zoom < 1 {
		m.zoom = 1
	}
}

// scroll is the wheel over pixel p: in on the planet there, or closer to the one
// there is, and out again to the whole system.
func (m *miniMap) scroll(wheel float64, p screenPt) {
	goal := 0.0
	if m.globe {
		goal = 1
	}
	switch {
	case math.Abs(m.eye.alone-goal) > 0.1: // still on the way: the rest of the same turn of the wheel
	case wheel > 0 && !m.globe:
		b, ok := m.eye.pick(m.bodies, p)
		if !ok {
			b, ok = findMiniBody(m.bodies, m.focus)
		}
		if ok {
			m.globe, m.body, m.zoom = true, b.id, 1
		}
	case wheel > 0:
		m.zoom = math.Min(m.zoom*math.Pow(mapNotch, wheel), mapClose)
	case wheel < 0 && m.globe && m.zoom > 1.01:
		m.zoom = math.Max(m.zoom*math.Pow(mapNotch, wheel), 1)
	case wheel < 0:
		m.globe = false
	}
}

// holds reports whether p is on the map, which is round.
func (m *miniMap) holds(p screenPt) bool {
	q := m.middle(p)
	return m.box != (screenRect{}) && math.Hypot(q.X, q.Y) <= (m.box.Max.X-m.box.Min.X)/2
}

// middle is p in pixels from the middle of the map.
func (m *miniMap) middle(p screenPt) screenPt {
	return screenPt{p.X - (m.box.Min.X+m.box.Max.X)/2, p.Y - (m.box.Min.Y+m.box.Max.Y)/2}
}

// ground is the place of a planet under the mouse at p.
func (m *miniMap) ground(p screenPt) (protocol.BodyID, mathx.Vec3, bool) {
	q := m.middle(p)
	b, ok := m.pickable(q)
	if !ok {
		return 0, mathx.Vec3{}, false
	}
	dir, _ := m.eye.onGlobe(b, q)
	return b.id, dir, true
}

// pickable is the body under q of those that show.
func (m *miniMap) pickable(q screenPt) (miniBody, bool) {
	if m.globe {
		b, ok := findMiniBody(m.bodies, m.body)
		if !ok {
			return b, false
		}
		return m.eye.pick([]miniBody{b}, q)
	}
	return m.eye.pick(m.bodies, q)
}

// dragged is the place for a held button at p: of the planet it went down on, at
// the rim when the mouse has left it.
func (m *miniMap) dragged(p screenPt) (mathx.Vec3, bool) {
	b, ok := findMiniBody(m.bodies, m.on)
	if !ok {
		return mathx.Vec3{}, false
	}
	dir, _ := m.eye.onGlobe(b, m.middle(p))
	return dir, true
}

// viewOutline is the edge of what a camera sees of a ball of radius r around the
// origin, as directions from there: where the rays through the edge of the screen
// meet it, or the horizon below them.
func viewOutline(dst []mathx.Vec3, l lens, r float64, n int) []mathx.Vec3 {
	over := l.eye.Norm()
	c0 := math.Min(r/math.Max(l.eye.Len(), 1e-9), 1) // the horizon is this (cosine) far from under the eye
	s0 := math.Sqrt(1 - c0*c0)
	at := func(p screenPt) mathx.Vec3 {
		dir := l.ray(p)
		if q, ok := onBall(l.eye, dir, r); ok {
			return q
		}
		return over.Scale(c0).Add(dir.ProjectOnPlane(over).Norm().Scale(s0))
	}
	c := [5]screenPt{{0, 0}, {l.w, 0}, {l.w, l.h}, {0, l.h}, {0, 0}}
	for k := range 4 {
		for i := range n {
			f := float64(i) / float64(n)
			dst = append(dst, at(screenPt{c[k].X + (c[k+1].X-c[k].X)*f, c[k].Y + (c[k+1].Y-c[k].Y)*f}))
		}
	}
	return append(dst, dst[len(dst)-4*n])
}

// ---------------------------------------------------------------- the corner

// The corner's sizes, in design pixels: the map, and the orders at the edge of the
// screen.
const (
	mapW, mapH = 262.0, 262.0 // it is round
	mapHead    = 34.0         // the line over the map
	mapPad     = 10.0
	orderSize  = 49.0
	orderGap   = 4.25
	orderCols  = 2
	orderRows  = 5
)

func orderStrip() float64 { return orderCols*px(orderSize) + (orderCols-1)*px(orderGap) }

// cornerPlate is the part of the screen that the map and the orders take.
func cornerPlate(sw, sh float64) screenRect {
	w := px(mapPad) + px(mapW) + px(mapPad) + orderStrip() + px(mapPad)
	return screenRect{Min: screenPt{sw - w, sh - px(mapPad) - px(mapH) - px(mapHead)}, Max: screenPt{sw + px(10), sh + px(12)}}
}

// mapRect is the map on that plate.
func mapRect(sw, sh float64) screenRect {
	return boxAt(sw-px(mapPad)-orderStrip()-px(mapPad)-px(mapW), sh-px(mapPad)-px(mapH), px(mapW), px(mapH))
}

// mapButtons are the buttons on the line over the map.
func mapButtons(m screenRect) (out [3]screenRect) {
	w, h := px(38), px(23)
	for i := range out {
		out[i] = boxAt(m.Max.X-float64(len(out)-i)*w-float64(len(out)-1-i)*px(4), m.Min.Y-h-px(3), w, h)
	}
	return out
}
