package client

import (
	"math"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The picture of the trips between planets (trips.go), over the finished scene: lines,
// icons and a word on each, from near a planet as from the system view. All of it is one or two
// draw calls, however many ships there are.

const (
	tripIcon      = 19.0 // design pixels
	tripIconCrowd = 12.0 // when there are many
	tripCrowd     = 40   // ships that are many
	tripLine      = 1.5  // design pixels, of its line
	tripApart     = 12.0 // design pixels, between two ships that get a line each
	tripStreak    = 0.45 // seconds of its flight that a ship's tail is long, from far away
)

// spheres is what ships fly around, as it is drawn: the orbits of the planets, and the sun
// (sim/transfer.go).
func (a *App) spheres(alpha float64) []flight.Sphere {
	if a.trips.frame == a.frameNo && a.trips.frame != 0 {
		return a.trips.around
	}
	out := a.trips.around[:0]
	for i := range a.curr.Bodies {
		if a.curr.Bodies[i].Gone(a.curr.Tick) {
			continue
		}
		out = append(out, a.orbitOf(a.curr.Bodies[i].ID, alpha))
	}
	if a.homeOrbitRadius() > 0 {
		out = append(out, flight.Sphere{At: sunPosition(a.curr), R: 2.8 * a.curr.Bodies[0].Radius})
	}
	a.trips.around, a.trips.frame = out, a.frameNo
	return out
}

// orbitOf is the sphere on which ships circle a planet.
func (a *App) orbitOf(id protocol.BodyID, alpha float64) flight.Sphere {
	r := a.bodyRadius(id)
	if td, ok := a.terrainOf(id); ok && td.OrbitAltitude > 0 {
		r += td.OrbitAltitude
	}
	return flight.Sphere{At: a.systemPos(id, alpha), R: r}
}

// tripPaint is what drawTrips keeps from frame to frame.
type tripPaint struct {
	mu     sync.Mutex // interpolate turns several ships at once
	around []flight.Sphere
	frame  int // when that was found
	way    []mathx.Vec3
	pts    []rl.Vector2
	seen   []float32
	turns  map[protocol.EntityID]shipTurn // how the ships are drawn
}

// tripInk is the color of a player's trips: their own, light enough for space.
func tripInk(owner protocol.PlayerID) rl.Color { return mixColor(iconTint(owner), rl.White, 0.3) }

// drawTrips draws what is on its way between two planets (2D pass).
func (a *App) drawTrips(alpha float64) {
	all := tripsOf(a.curr.Units)
	if len(all) == 0 {
		clear(a.trips.turns)
	}
	if len(all) == 0 && !a.missilesOut() || len(a.units) != len(a.curr.Units) {
		return
	}
	cam, camera := a.camView(), a.camera3D()
	around := a.spheres(alpha)
	planets := a.zoomBodies(alpha)
	// spot is where p is on the screen, and how well it shows: not at all behind a planet or
	// the camera.
	spot := func(p mathx.Vec3) (rl.Vector2, float32) {
		if iconBehind(cam, p) {
			return rl.Vector2{}, 0
		}
		for _, b := range planets {
			if hiddenByBody(cam.Pos, p, b.Pos, b.Radius) {
				return rl.GetWorldToScreen(vec(p), camera), 0
			}
		}
		return rl.GetWorldToScreen(vec(p), camera), 1
	}
	line := func(way []mathx.Vec3, wide float32, col rl.Color, fade func(i int) float32) {
		pts, seen := a.trips.pts[:0], a.trips.seen[:0]
		flush := func() { // a line has a break where it goes behind the camera
			if len(pts) > 1 {
				softLine(pts, wide, col, func(i int) float32 { return seen[i] })
			}
			pts, seen = pts[:0], seen[:0]
		}
		for i, p := range way {
			if iconBehind(cam, p) {
				flush()
				continue
			}
			at, k := spot(p)
			pts, seen = append(pts, at), append(seen, k*fade(i))
		}
		flush()
		a.trips.pts, a.trips.seen = pts, seen
	}
	// ahead draws the way from pos on, and an arrow where it ends.
	ahead := func(pos, dir, at mathx.Vec3, to protocol.BodyID, col rl.Color, strong float32) {
		goal := a.orbitOf(to, alpha)
		way := wayAhead(a.trips.way[:0], pos, dir, at, goal, around)
		a.trips.way = way
		n := float32(len(way) - 1)
		line(way, float32(px(tripLine*100)/100), col, func(i int) float32 { return strong * (0.95 - 0.45*float32(i)/n) })
		end := way[len(way)-1]
		p, ok := spot(end)
		q, ok2 := spot(end.Lerp(way[max(len(way)-3, 0)], 1))
		if d := rl.Vector2Subtract(p, q); ok > 0 && ok2 > 0 && rl.Vector2Length(d) > 2 {
			d = rl.Vector2Scale(rl.Vector2Normalize(d), float32(px(6)))
			side := rl.Vector2{X: -d.Y, Y: d.X}
			back := rl.Vector2Subtract(p, d)
			softLine([]rl.Vector2{rl.Vector2Add(back, side), p, rl.Vector2Subtract(back, side)}, float32(px(tripLine*100)/100), rl.Fade(col, 0.8*strong), nil)
		}
	}

	far := a.sys.mix >= 0.3 // models aren't drawn
	for i := range all {
		t := &all[i]
		col := tripInk(t.owner)
		// One line where they are one spot on the screen, more for those that are apart.
		most, strong := tripLines, float32(1)
		mid, _ := spot(a.home.out(a.units[t.ships[0]].center))
		apart := 0.0
		for k := 0; k < len(t.ships); k += max(1, len(t.ships)/tripProbe) {
			p, _ := spot(a.home.out(a.units[t.ships[k]].center))
			apart = math.Max(apart, float64(rl.Vector2Distance(p, mid)))
		}
		if most = min(most, 1+int(apart/px(tripApart))); len(t.ships) > most {
			strong = 0.75
		}
		for k, j := range t.ships {
			v := &a.units[j]
			if lined(k, len(t.ships), most) {
				ahead(a.home.out(v.center), v.state.Forward, v.state.BoundAt, t.to, col, strong)
			}
		}
	}
	for i := range a.curr.Projectiles { // missiles, too
		if p := &a.curr.Projectiles[i]; p.To != 0 && p.Body == 0 && i < len(a.combat.shots) && isNuke(p, a.catalog) {
			s := a.combat.shots[i]
			dir := s.dir
			if dir == (mathx.Vec3{}) {
				dir = a.bodyPos(p.To, alpha).Sub(s.local).Norm()
			}
			ahead(s.local, dir, p.Dest.Norm(), p.To, nukeColor, 1)
		}
	}

	b := &a.overlay
	b.reset()
	icon := func(def protocol.DefID, owner protocol.PlayerID, at mathx.Vec3, size float32, ring bool) {
		p, ok := spot(at)
		if ok == 0 {
			return
		}
		u := overlayUnit{X: p.X, Y: p.Y, Tint: iconTint(owner)}
		if k, has := a.stratIcons.cell(def); has {
			u.Size, u.Cell = size, float32(k)
		}
		if ring {
			u.Ring = max(size*0.62, 7)
		}
		b.add(u)
	}
	drawn := map[[2]int32]bool{} // places that have an icon
	tall := float64(rl.GetScreenHeight())
	for i := range all {
		t := &all[i]
		size := float32(px(tripIcon))
		if len(t.ships) > tripCrowd {
			size = float32(px(tripIconCrowd))
		}
		clear(drawn)
		for _, j := range t.ships {
			v := &a.units[j]
			hover := j == a.hoverUnit
			if !far && (!v.iconic() && !modelTooSmall(modelPx(v.radius, a.home.out(v.center).Dist(cam.Pos), tall, float64(camera.Fovy)), float64(size))) && !hover {
				continue
			}
			if p, _ := spot(a.home.out(v.center)); !hover { // one of those that would cover each other
				at := [2]int32{int32(math.Floor(float64(p.X / size * 1.6))), int32(math.Floor(float64(p.Y / size * 1.6)))}
				if drawn[at] {
					continue
				}
				drawn[at] = true
			}
			if far { // near by, its engines are drawn (voyage)
				tail := v.speed * tripStreak
				line([]mathx.Vec3{a.home.out(v.center), a.home.out(v.center).Sub(v.state.Forward.Scale(tail / 2)), a.home.out(v.center).Sub(v.state.Forward.Scale(tail))}, float32(px(3)), rl.White,
					func(i int) float32 { return 0.6 * (1 - float32(i)/2) })
			}
			icon(v.state.Def, t.owner, a.home.out(v.center), size, hover || (far || v.iconic()) && a.selected(v.state.ID))
		}
	}
	for i := range a.curr.Projectiles {
		if p := &a.curr.Projectiles[i]; p.To != 0 && p.Body == 0 && i < len(a.combat.shots) && isNuke(p, a.catalog) {
			icon(missileOf(p.From, true, a.catalog), p.Owner, a.combat.shots[i].local, float32(px(tripIcon)), false)
		}
	}
	b.draw(a.stratIcons.rt.Texture)
	a.drawTripTexts(all, alpha, spot)
}

// missilesOut reports whether a missile is between two planets.
func (a *App) missilesOut() bool {
	for i := range a.curr.Projectiles {
		if p := &a.curr.Projectiles[i]; p.To != 0 && p.Body == 0 {
			return true
		}
	}
	return false
}

// selected reports whether id is in the selection, which is sorted.
func (a *App) selected(id protocol.EntityID) bool {
	sel := a.input.sel
	lo, hi := 0, len(sel)
	for lo < hi {
		if m := (lo + hi) / 2; sel[m] < id {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo < len(sel) && sel[lo] == id
}

// drawTripTexts writes beside each trip what it is and when it is there, the largest first; one
// for which there is no room is left out.
func (a *App) drawTripTexts(all []trip, alpha float64, spot func(mathx.Vec3) (rl.Vector2, float32)) {
	size := lineSize(16)
	var taken []screenRect
	for want := range 3 { // own, then enemies, then allies
		for i := range all {
			t := &all[i]
			rank := 2
			if t.owner == localPlayer {
				rank = 0
			} else if hostile(t.owner, localPlayer) {
				rank = 1
			}
			if rank != want {
				continue
			}
			lead, near := t.ships[0], math.Inf(1) // beside the ship in the middle
			for _, j := range t.ships {
				if d := a.curr.Units[j].Pos.Dist(t.mid); d < near {
					lead, near = j, d
				}
			}
			p, ok := spot(a.home.out(a.units[lead].center))
			if ok == 0 {
				continue
			}
			text := tripText(t, &a.curr, a.catalog, a.cfg.TickRate)
			wide := float64(measureText(text, size))
			lo, hi := p, p // of the ships close to that one, whose lines run beside each other
			for k := 0; k < len(t.ships); k += max(1, len(t.ships)/tripProbe) {
				if q, ok := spot(a.home.out(a.units[t.ships[k]].center)); ok > 0 && float64(rl.Vector2Distance(p, q)) < px(60) {
					lo = rl.Vector2{X: min(lo.X, q.X), Y: min(lo.Y, q.Y)}
					hi = rl.Vector2{X: max(hi.X, q.X), Y: max(hi.Y, q.Y)}
				}
			}
			x, y := float64(p.X)-wide/2, float64(hi.Y)+px(14)
			goal := a.bodyPos(t.to, alpha)
			if iconBehind(a.camView(), goal) {
				goal = a.home.out(a.units[lead].center).Add(a.units[lead].state.Forward.Scale(20))
			}
			switch q, _ := spot(goal); { // off its line
			case math.Abs(float64(q.Y-p.Y)) > math.Abs(float64(q.X-p.X)):
				x, y = float64(hi.X)+px(18), float64(p.Y)-float64(size)/2
			case q.Y > p.Y:
				y = float64(lo.Y) - px(14) - float64(size)
			}
			box := screenRect{Min: screenPt{x - 4, y - 2}, Max: screenPt{x + wide + 4, y + float64(size) + 2}}
			free := true
			for _, o := range taken {
				free = free && (box.Max.X < o.Min.X || box.Min.X > o.Max.X || box.Max.Y < o.Min.Y || box.Min.Y > o.Max.Y)
			}
			if !free {
				continue
			}
			taken = append(taken, box)
			shadowText(faceBody, text, int32(x), int32(y), size, tripInk(t.owner))
		}
	}
}

// voyage is the engines of a ship between two planets, at full power.
func (f *lookFX) voyage(r *lookRenderer, v *unitView) {
	u := r.unitOf(v.state.Def, v.info.Chassis)
	if u == nil || !effects.on(effEngines) {
		return
	}
	R := max(v.info.Radius, 1)
	pace := mathx.Clamp(v.speed/150, 0.3, 1.5)
	back := v.xform.Z.Norm().Neg()
	at := []mathx.Vec3{v.center.Add(back.Scale(R * 0.8))}
	if len(u.exhausts) > 0 {
		at = at[:0]
		for _, m := range u.exhausts {
			at = append(at, lookMark(v, m))
		}
	}
	for _, p := range at {
		l := R * (0.5 + 1.3*pace) * (0.9 + 0.2*f.rnd())
		f.now(fxShot, p.Add(back.Scale(l)), back.Scale(-l), R*0.11, colIon, 0.9, 0, 0)
		f.now(fxGlow, p, v.up, R*0.4, colIon, 0.6, 0, 0)
	}
}

// shipTurn is the way a ship is drawn, which follows the way it flies.
type shipTurn struct {
	dir mathx.Vec3
	at  float64 // seconds into the match
}

// shipTurnRate is how fast it follows, radians a second: a ship sets off in another
// direction than the one it stood in.
const shipTurnRate = 2.6

// turnTo is the way ship id is drawn at a time, when it flies towards fwd and stood facing was
// before it left.
func (p *tripPaint) turnTo(id protocol.EntityID, was, fwd mathx.Vec3, now float64) mathx.Vec3 {
	if p.turns == nil {
		p.turns = map[protocol.EntityID]shipTurn{}
	}
	t, ok := p.turns[id]
	if !ok || now < t.at || now > t.at+1 {
		t = shipTurn{was, now}
	}
	if most, ang := shipTurnRate*(now-t.at), t.dir.AngleTo(fwd); ang <= most || !(ang > 0) {
		t.dir = fwd
	} else {
		t.dir = t.dir.Slerp(fwd, most/ang).Norm()
	}
	t.at = now
	p.turns[id] = t
	return t.dir
}

// lowOut is how far above an orbit aircraft are at their real height again (lowair.go).
const lowOut = 160.0

// loweredOut is where an aircraft between two planets is drawn, at in system coordinates:
// near the planet in view as much lower as the others there.
func (a *App) loweredOut(at mathx.Vec3, alpha float64) mathx.Vec3 {
	b, ok := findBody(a.curr, a.low.body)
	if !ok || a.low.shown >= a.low.real {
		return at
	}
	orbit := a.orbitOf(b.ID, alpha)
	off := at.Sub(orbit.At)
	k := mathx.Clamp(1-(off.Len()-orbit.R)/lowOut, 0, 1)
	return at.Sub(off.Norm().Scale(k * (a.low.real - a.low.shown)))
}
