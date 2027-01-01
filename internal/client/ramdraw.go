package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Sending a body into another one, after Titans: with enough Planet Engines selected the order
// opens the view of the system, where the pointer picks the other body and the place on it. The
// way there, how long it takes and what gets in the way show before the click. Zooming in on the
// other body first is how to pick the place exactly.

// ramAim is an order that is being aimed.
type ramAim struct {
	on   bool
	from protocol.BodyID

	to   protocol.BodyID // what the pointer is on, 0 = nothing
	dir  mathx.Vec3      // and where on it
	hits protocol.BodyID // what it would hit, and when
	in   float64
	tick uint64 // when that was worked out

	glide float64     // how far the camera is on its way out to the view of the system, 0..1
	start OrbitCamera // from here
	goal  OrbitCamera // to there
	last  OrbitCamera // where that put it: the player hasn't moved it since

	pts  []rl.Vector2
	seen []float32
}

const (
	ramGlide  = 1.1 // seconds
	ramPoints = 72  // of a way
)

var (
	ramGood = rl.NewColor(255, 196, 92, 255)  // a way that the player is aiming, or an ally's
	ramBad  = rl.NewColor(255, 84, 46, 255)   // an enemy's, or one that is in the way
	ramMeet = rl.NewColor(255, 130, 60, 255)  // planets that meet on their own
	ramOff  = rl.NewColor(200, 206, 214, 255) // nothing to aim at
)

// aimRam begins the order for the engines that are selected.
func (a *App) aimRam() {
	o := ramOrderOf(&a.curr, a.input.sel, localPlayer, a.catalog)
	if !o.ready() || a.homeOrbitRadius() <= 0 && len(a.curr.Bodies) < 2 {
		return
	}
	a.input.setMode(modeNone)
	a.input.placing = ""
	a.ram = ramAim{on: true, from: o.body, pts: a.ram.pts, seen: a.ram.seen}
	if a.sys.on || a.homeOrbitRadius() <= 0 {
		return
	}
	a.setSystemView(true)
	a.ram.start, a.ram.last, a.ram.goal = a.sys.cam, a.sys.cam, a.ramView(o.body)
	a.ram.glide = 1e-6
}

// ramView is a camera that has everything in view that body can be sent to: a moon and its planet, with
// the rest of the system behind them, or all of the system.
func (a *App) ramView(body protocol.BodyID) OrbitCamera {
	c := systemOrbitCam(a.homeOrbitRadius())
	b, _ := findBody(a.curr, body)
	if p, ok := findBody(a.curr, b.Parent); ok {
		c.Target = vec(p.Pos)
		c.Dist = mathx.Clamp(3.4*b.Pos.Dist(p.Pos), c.MinDist, c.MaxDist)
	}
	return c
}

// stepRam moves the camera out, and ends an order that can't be given any more. Once a frame,
// after the camera has read the mouse.
func (a *App) stepRam(frame float64) {
	r := &a.ram
	if !r.on && r.glide == 0 {
		return
	}
	if r.on {
		if o := ramOrderOf(&a.curr, a.input.sel, localPlayer, a.catalog); !o.ready() || o.body != r.from || spectating(a.curr, localPlayer) {
			r.on = false
		}
	}
	if r.glide == 0 {
		return
	}
	c := &a.sys.cam
	if !a.sys.on || c.Dist != r.last.Dist || c.Dir != r.last.Dir || c.Target != r.last.Target {
		r.glide = 0 // the player has taken it
		return
	}
	r.glide = math.Min(r.glide+frame/ramGlide, 1)
	k := ease(r.glide)
	*c = r.goal
	c.Dist = math.Exp(math.Log(r.start.Dist) + k*(math.Log(r.goal.Dist)-math.Log(r.start.Dist)))
	c.Target = rl.Vector3Lerp(r.start.Target, r.goal.Target, float32(k))
	c.Dir = vec(mvec(r.start.Dir).Slerp(mvec(r.goal.Dir), k))
	c.Up = vec(mvec(r.start.Up).Lerp(mvec(r.goal.Up), k))
	c.orthonormalize()
	if r.last = *c; r.glide >= 1 {
		r.glide = 0
	}
}

// ramInput is the mouse while an order is aimed. It reports whether it is, and then nothing else reads it.
func (a *App) ramInput(alpha float64) bool {
	r, in := &a.ram, &a.input
	if !r.on {
		return false
	}
	in.dragging, in.placeShown, in.landingShown, in.line, in.build = false, false, false, formationDrag{}, buildDrag{}
	a.pressed = a.pressed[:0]
	mouse := mousePt()
	over := in.onButton(mouse) && !a.mini.over
	to, dir := protocol.BodyID(0), mathx.Vec3{}
	if !over {
		to, dir = a.ramPick(mouse, alpha)
	}
	f := a.foresight()
	b, t := f.find(r.from), f.find(to)
	if b == nil {
		r.on = false
		return true
	}
	if t == nil || t.ID == b.ID || t.Ram.To != 0 || t.Gone(a.curr.Tick) {
		r.hits = 0
	} else if to != r.to || dir.Dot(r.dir) < 0.9999 || a.curr.Tick-min(r.tick, a.curr.Tick) > ramRate/2 || r.hits == 0 {
		r.hits, r.in = f.meets(b, t, f.plan(b, t, dir))
		r.tick, r.dir = a.curr.Tick, dir
	}
	r.to = to
	switch {
	case in.rightClick && !over:
		r.on = false
	case rl.IsMouseButtonPressed(rl.MouseButtonLeft) && !over && r.hits != 0:
		if o := ramOrderOf(&a.curr, in.sel, localPlayer, a.catalog); o.ready() {
			a.pending = append(a.pending, protocol.Command{Player: localPlayer, Kind: protocol.CmdRam, Units: slices.Clone(o.ids), Body: to, Pos: dir})
		}
		r.on = false
	}
	return true
}

// ramPick is the body under the pointer, and where on it that is.
func (a *App) ramPick(mouse screenPt, alpha float64) (protocol.BodyID, mathx.Vec3) {
	if h := a.hover; h.ok {
		return h.planet.body, h.local.Norm()
	}
	if a.mini.over {
		return 0, mathx.Vec3{}
	}
	l := a.lens()
	bodies := a.zoomBodies(alpha)
	id, on, _ := pickZoomBody(l, mouse, bodies)
	if !on {
		return 0, mathx.Vec3{}
	}
	i := slices.IndexFunc(bodies, func(b zoomBody) bool { return b.ID == id })
	return id, rayOnBall(l.eye, l.ray(mouse), bodies[i].Pos, bodies[i].Radius)
}

// rayOnBall is where a ray from eye meets a ball, as a direction from its middle; beside it the nearest place
// on its edge.
func rayOnBall(eye, ray, at mathx.Vec3, r float64) mathx.Vec3 {
	to := at.Sub(eye)
	along := to.Dot(ray)
	off := ray.Scale(along).Sub(to) // from the middle to where the ray is closest
	if d := off.Len(); d < r {
		return off.Sub(ray.Scale(math.Sqrt(r*r - d*d))).Norm()
	}
	return off.Norm()
}

// drawRams draws the ways of the bodies that are on one, where they will hit, and the one that
// is being aimed (2D pass).
func (a *App) drawRams(alpha float64) {
	f := a.foresight()
	show := float32(0.45 + 0.55*a.sys.mix)
	for i := range a.curr.Bodies {
		b := &a.curr.Bodies[i]
		if b.Gone(a.curr.Tick) {
			continue
		}
		switch {
		case b.Ram.To != 0:
			to := f.find(b.Ram.To)
			if to == nil {
				continue
			}
			w := f.under(b)
			col := ramGood
			if hostile(b.Ram.By, localPlayer) || b.Ram.By == 0 {
				col = ramBad
			}
			sec := w.left()
			if b.Hit != 0 {
				sec = float64(b.HitAt-min(b.HitAt, a.curr.Tick)) / ramRate
			}
			a.drawRamWay(w, sec, b.Radius, to, f.find(b.Hit), col, show, alpha)
		case b.Crossing && b.ID < b.Hit && a.sys.mix > 0.3: // both come to one place
			o := f.find(b.Hit)
			if o == nil {
				continue
			}
			sec := float64(b.HitAt-min(b.HitAt, a.curr.Tick)) / ramRate
			for _, x := range [2]*protocol.BodyState{b, o} {
				way := make([]mathx.Vec3, 0, ramPoints+1)
				for k := range ramPoints + 1 {
					way = append(way, f.orbit(x, sec*float64(k)/ramPoints))
				}
				a.spaceLine(way, float32(px(1.5)), ramMeet, func(i int) float32 { return 0.25 + 0.6*float32(i)/ramPoints })
			}
			a.ringAround(f.orbit(b, sec).Lerp(f.orbit(o, sec), b.Radius/(b.Radius+o.Radius)), b.Radius, rl.Fade(ramMeet, 0.75))
		}
	}
	r := &a.ram
	if !r.on {
		return
	}
	col, text, ok := ramOff, "", false
	if text, ok = ramHint(&a.curr, r.from, r.to, r.hits, r.in, localPlayer); ok {
		b, to := f.find(r.from), f.find(r.to)
		if b == nil || to == nil {
			return
		}
		if col = ramGood; r.hits != r.to {
			col = ramBad
		}
		a.drawRamWay(f.plan(b, to, r.dir), r.in, b.Radius, to, f.find(r.hits), col, 1, alpha)
	}
	if b, there := findBody(a.curr, r.from); there { // who moves
		a.ringAround(a.bodyPos(b.ID, alpha), 1.25*b.Radius, rl.Fade(ramGood, 0.8))
	}
	if p := mousePt(); !a.input.onButton(p) {
		a.cursorText(text, p, col)
	}
}

// drawRamWay draws way w up to sec seconds from now, of a body of radius size that was sent to to and will hit
// hits: a line that flows along it, and a ring on the ground that it is to hit, or around what gets in the
// way. All the planets move meanwhile, so the way is drawn as to sees it: it ends where to is now.
func (a *App) drawRamWay(w ramWay, sec, size float64, to, hits *protocol.BodyState, col rl.Color, show float32, alpha float64) {
	if sec <= 0 {
		return
	}
	now := a.bodyPos(to.ID, alpha)
	way := make([]mathx.Vec3, 0, ramPoints+1)
	for k := range ramPoints + 1 {
		t := sec * float64(k) / ramPoints
		way = append(way, w.at(t).Sub(w.to(t)).Add(now))
	}
	run := math.Mod(rl.GetTime()*0.35, 1)
	a.spaceLine(way, float32(px(2)), col, func(i int) float32 {
		x := float64(i) / ramPoints
		d := math.Abs(x - run)
		return show * float32(0.5+0.5*math.Exp(-d*d*220))
	})
	if hits != nil && hits.ID != to.ID {
		a.ringAround(a.bodyPos(hits.ID, alpha), 1.2*hits.Radius, rl.Fade(col, 0.9*show))
		return
	}
	center := now
	side := w.r.Dir.AnyPerp().Norm()
	up := w.r.Dir.Cross(side)
	wide := mathx.Clamp(size/to.Radius, 0.2, 0.8) // radians, what it covers
	for _, k := range [2]float64{1, 0.35} {
		ring := make([]mathx.Vec3, 0, 41)
		s, c := math.Sincos(wide * k)
		for i := range 41 {
			y, x := math.Sincos(float64(i) * math.Pi / 20)
			ring = append(ring, center.Add(w.r.Dir.Scale(c).Add(side.Scale(x*s)).Add(up.Scale(y*s)).Scale(1.02*to.Radius)))
		}
		a.spaceLine(ring, float32(px(2)), col, func(int) float32 { return show * float32(0.65+0.35*math.Sin(rl.GetTime()*5)) })
	}
}

// ringAround draws a ring on the screen around a ball in space.
func (a *App) ringAround(at mathx.Vec3, size float64, col rl.Color) {
	cam := a.camView()
	if iconBehind(cam, at) {
		return
	}
	l := a.lens()
	p := l.toScreen(at)
	r := math.Max(size/math.Max(at.Dist(l.eye), 1e-6)/l.px, px(6))
	if r < l.w {
		softRing(rl.NewVector2(float32(p.X), float32(p.Y)), float32(r), float32(px(1.5)), col)
	}
}

// spaceLine is a line through space on the screen, without what bodies hide of it. fade is how strong it is at
// each point.
func (a *App) spaceLine(way []mathx.Vec3, wide float32, col rl.Color, fade func(i int) float32) {
	cam, l := a.camView(), a.lens()
	pts, seen := a.ram.pts[:0], a.ram.seen[:0]
	flush := func() {
		if len(pts) > 1 {
			softLine(pts, wide, col, func(i int) float32 { return seen[i] })
		}
		pts, seen = pts[:0], seen[:0]
	}
	bodies := a.zoomBodies(1)
	for i, p := range way {
		if iconBehind(cam, p) {
			flush()
			continue
		}
		k := fade(i)
		for _, b := range bodies {
			if hiddenByBody(l.eye, p, b.Pos, b.Radius) {
				k = 0
				break
			}
		}
		s := l.toScreen(p)
		pts, seen = append(pts, rl.NewVector2(float32(s.X), float32(s.Y))), append(seen, k)
	}
	flush()
	a.ram.pts, a.ram.seen = pts, seen
}
