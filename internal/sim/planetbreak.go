package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The end of a planet (Def.Breaks), after the Ragnarok of Planetary Annihilation:
// Titans. It is for a planet that nobody can take because it is dug in.
//
//   - The Worldbreaker is a building of 60,000 metal. Everybody sees it wherever they
//     are, from the moment its site is marked out (unitVisibleTo).
//   - Once it is finished it charges for Def.Breaks seconds. Destroying it, or its owner
//     deleting it, ends that. Another one starts from the beginning.
//   - Then the bomb goes down, and bombTicks later the planet breaks. Nothing stops that
//     any more, the building's end neither.
//
// With the planet goes everything on it, above it and in orbit around it, whoever it
// belongs to: commanders too, in the same tick, so that two that go together are a draw
// (gameover.go). There is no wreckage, and the metal under it is gone. Shots there vanish,
// and so do missiles and thrown units on their way to it. Ships on their way go to the
// planet it circles instead, or to the nearest one that is left.
//
// The body itself stays in World.Bodies, for its moons go on circling the place where it
// was, but World.Body no longer finds it, so nobody can do anything there.
//
// Whoever is in flight when the last planet breaks has nowhere to go. If that is one
// side alone it has won. If it is more than one, nobody can win any more, and it ends in a
// draw.

// bombTicks is how long the bomb takes from the surface to the core (Titans: 5 s).
const bombTicks = 5 * TickRate

// gone reports whether b has broken apart as of tick.
func (b *Body) gone(tick uint64) bool { return b.Ends != 0 && tick >= b.Ends }

// there reports whether b is a place at tick: it has come out of the belt and not broken apart.
func (b *Body) there(tick uint64) bool { return !b.broken && tick >= b.Comes }

// anyBody is Body, but finds those that are gone too: what circles them still does.
func (w *World) anyBody(id protocol.BodyID) *Body {
	for _, b := range w.Bodies {
		if b.ID == id {
			return b
		}
	}
	return nil
}

// breaksIn is how many ticks are left until u, a finished Worldbreaker, ends its planet: 0 for
// anything else.
func (w *World) breaksIn(u *Unit) int {
	if u.Def.Breaks <= 0 || u.Built < 1 {
		return 0
	}
	if b := w.Body(u.Body); b != nil && b.Ends != 0 {
		return int(b.Ends - min(b.Ends, w.tick))
	}
	return max(0, chargeTicks(u.Def)-int(u.charged)) + bombTicks
}

// bodiesLeft is how many bodies there are to go to.
func (w *World) bodiesLeft() int {
	n := 0
	for _, b := range w.Bodies {
		if b.there(w.tick) {
			n++
		}
	}
	return n
}

func chargeTicks(d *defs.Def) int { return int(math.Round(float64(d.Breaks * TickRate))) }

// updateBreakers charges the Worldbreakers, sends their bombs down, and breaks the planets
// whose time has come.
func (w *World) updateBreakers() {
	if !w.gameOver && w.bodiesLeft() == 0 {
		for _, u := range w.Units { // more than one side is left in space, for good
			u.Health = 0
		}
		return
	}
	for _, u := range w.Units {
		if u.Def.Breaks <= 0 || u.Built < 1 || u.Health <= 0 || w.gameOver {
			continue
		}
		b := w.Body(u.Body)
		if b == nil || b.Ends != 0 {
			continue
		}
		if u.charged++; int(u.charged) >= chargeTicks(u.Def) {
			b.Ends, b.endedBy = w.tick+1+bombTicks, u.Owner
		}
	}
	some := false
	for _, b := range w.Bodies {
		if !b.broken && b.gone(w.tick+1) {
			w.breakApart(b)
			some = some || b.loose
		}
	}
	if some {
		w.newWays()
	}
}

// breakApart ends b.
func (w *World) breakApart(b *Body) {
	b.broken = true
	w.collide(b)
	w.ahead = bodyForecast{} // ships no longer go around it
	there := func(id protocol.BodyID) bool { return id == b.ID }

	for _, u := range w.Units {
		switch {
		case there(u.Body):
			u.Health = -u.Def.MaxHealth
			if u.combat.killedBy == 0 {
				u.combat.killedBy = b.endedBy
			}
			continue
		case there(u.transit.to):
			w.divert(u, b)
		}
		u.transit.then = slices.DeleteFunc(u.transit.then, func(o Order) bool { return there(o.Body) })
		u.launch.then = slices.DeleteFunc(u.launch.then, func(o Order) bool { return there(o.Body) })
		if n := len(u.Orders); n > 0 {
			first := u.Orders[0]
			u.Orders = slices.DeleteFunc(u.Orders, func(o Order) bool { return there(o.Body) })
			if len(u.Orders) != n && (len(u.Orders) == 0 || u.Orders[0] != first) {
				u.move = moveState{}
			}
		}
		if there(u.rallyBody) {
			u.rallyBody, u.Rally = u.Body, mathx.Vec3{}
		}
	}
	w.Projectiles = slices.DeleteFunc(w.Projectiles, func(p Projectile) bool { return there(p.Body) || there(p.To) })
	w.waves = slices.DeleteFunc(w.waves, func(s shockwave) bool { return there(s.body) })
	w.fallouts = slices.DeleteFunc(w.fallouts, func(f fallout) bool { return there(f.body) })
	w.falls = slices.DeleteFunc(w.falls, func(f rocketFall) bool { return there(f.body) })
	w.thrown = slices.DeleteFunc(w.thrown, func(t thrown) bool { return there(t.body) })
	w.vis = slices.DeleteFunc(w.vis, func(v bodyVision) bool { return there(v.body) })
	for i := range w.ghosts {
		w.ghosts[i] = slices.DeleteFunc(w.ghosts[i], func(g ghost) bool { return there(g.st.Body) })
	}
	w.Wrecks = slices.DeleteFunc(w.Wrecks, func(k Wreck) bool { return there(k.Body) })
	for i := range w.wreckNews {
		w.wreckNews[i] = true
	}
}

// divert sends u, on its way to b that is gone, somewhere else: to the planet that b
// circles, or the nearest one left. What it was to do on b is off. One that has to land, and
// finds no ground anywhere, is lost.
func (w *World) divert(u *Unit, b *Body) {
	u.transit.then = nil
	var best *Body
	var at mathx.Vec3
	near := math.Inf(1)
	for _, to := range w.Bodies {
		if !to.there(w.tick) || to.Terrain == nil || to.ram != nil {
			continue
		}
		d := to.Pos.Sub(u.Pos).Len()
		if b.Orbit != nil && to.ID == b.Orbit.Parent {
			d = 0
		}
		if d >= near {
			continue
		}
		dir := u.Pos.Sub(to.Pos).Norm() // the side it comes from
		if dir == (mathx.Vec3{}) {
			dir = u.transit.dest
		}
		if dir, ok := w.placeFor(u, to, dir); ok {
			best, at, near = to, dir, d
		}
	}
	if best == nil {
		if u.Def.LandsAs != "" {
			u.Health = -u.Def.MaxHealth
		}
		return // it flies on; updateTransit leaves it alone
	}
	u.transit.to, u.transit.dest = best.ID, at
	u.transit.due = w.forecast(u)
}

// placeFor is the place nearest to dir where u can come out over to, or land.
func (w *World) placeFor(u *Unit, to *Body, dir mathx.Vec3) (mathx.Vec3, bool) {
	land := defs.Get(u.Def.LandsAs)
	ok := func(dir mathx.Vec3) bool {
		return (land == nil || landable(to, land, dir)) && (u.cargo == 0 || setDownAt(to, dir))
	}
	if ok(dir) {
		return dir, true
	}
	best, near := mathx.Vec3{}, math.Inf(-1)
	for _, c := range to.Terrain.Cells {
		if d := c.Dot(dir); d > near && ok(c) {
			best, near = c, d
		}
	}
	return best, !math.IsInf(near, -1)
}
