package ai

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Marching together (AI-2). Units in a wave have different speeds (a
// Scrapper walks twice as fast as a Bulwark) and planets are large, so a wave
// sent straight at the enemy arrived one unit at a time and died one unit at a
// time. A wave now walks its land route in legs: at the end of each leg it
// waits until most of it has caught up, and the last stop, the muster point,
// is just outside the enemy base. From there it attacks as one group.
const (
	legLength   = 350.0   // walk between two stops
	musterDist  = 400.0   // the last stop is this walk before the target
	stopRadius  = 80.0    // a unit this close to a stop has arrived ...
	stopPerUnit = 8.0     // ... plus this times the square root of the wave's unit count (a crowd needs room)
	stopShare   = 0.8     // the wave moves on once this share of its metal has arrived
	stopWait    = 25 * 20 // ... or this long after the first tenth arrived (ticks)
	stopFirst   = 0.1
	scoutRange  = 350.0 // enemies this close to a wave's stop or its next one are ahead of it
	maxWalks    = 4
	rerouteDist = 250.0 // the target moved this far from where the route leads: plan a new one

	// Strength checks. Strengths are health times damage (see strength), so a
	// ratio of 1.5 is about 22% more units.
	holdRatio   = 1.5      // a wave goes on only if it is this many times as strong as the enemies known ahead ...
	holdMax     = 180 * 20 // ... or after waiting this long at a stop for the next waves (ticks)
	brokenRatio = 0.4      // a wave below this share of the strength of the enemies around it is broken
	brokenRange = 250.0    // ... within this distance
	turretSlack = 30.0     // a turret reaches a wave whose center is this far outside its range: some units are closer. Less than siegeGap: a wave at its siege line isn't losing
)

// goalWalk is the land walk from every cell to a goal cell.
type goalWalk struct {
	goal int32
	walk []float64
}

// walkTo returns, per cell, the land walk to goal. It keeps the last few
// goals: every wave after the same target shares one search (about 4 ms).
func (p *Player) walkTo(goal int32) []float64 {
	for _, g := range p.walks {
		if g.goal == goal {
			return g.walk
		}
	}
	if len(p.walks) == maxWalks {
		p.walks = append(p.walks[:0], p.walks[1:]...)
	}
	p.walks = append(p.walks, goalWalk{goal, p.landDistances(goal)})
	return p.walks[len(p.walks)-1].walk
}

// route returns the stops of a wave that walks from the cell nearest from to
// goal: one every legLength along the land path, counted back from the last
// one, musterDist before goal, so waves after the same target stop at the
// same distances from it. It is empty when goal is closer than that or can't
// be walked to (the wave then goes straight there).
func (p *Player) route(from, goal mathx.Vec3) []mathx.Vec3 {
	c := p.loc.Nearest(from.Norm())
	walk := p.walkTo(p.loc.Nearest(goal.Norm()))
	if math.IsInf(walk[c], 1) || walk[c] <= musterDist {
		return nil
	}
	// The number of whole legs before the muster point. The first leg may be
	// up to half as long again: no stop right outside the base.
	legs := math.Floor(float64(walk[c]-musterDist)/legLength - 0.5)
	next := musterDist + float64(legLength*max(legs, 0))
	var stops []mathx.Vec3
	for next >= musterDist {
		best := c
		for _, n := range p.td.Neighbors[c] {
			if walk[n] < walk[best] {
				best = n
			}
		}
		if best == c {
			break // at the goal
		}
		c = best
		if walk[c] <= next {
			stops = append(stops, p.td.Cells[c].Scale(p.td.Radius))
			next -= legLength
		}
	}
	return stops
}

// heading is where wave w walks to now: its next stop, or its target t.
func (w *wave) heading(t mathx.Vec3) mathx.Vec3 {
	if w.stop < len(w.stops) {
		return w.stops[w.stop]
	}
	return t
}

// plotRoute gives wave w the stops of its way to goal.
func (p *Player) plotRoute(w *wave, from, goal mathx.Vec3) {
	w.stops, w.stop, w.stopAt, w.holdAt, w.goal, w.ferry = nil, 0, 0, 0, goal, false
	if p.exiled != 0 {
		if w.stops = p.ferryRoute(from, goal); w.stops != nil {
			w.ferry = true
			return
		}
	}
	if w.harass == 0 { // the others make no stops
		w.stops = p.route(from, goal)
	}
}

// stopReach is how close to a stop a unit of a wave of n units has arrived.
func stopReach(n int) float64 { return stopRadius + float64(stopPerUnit*math.Sqrt(float64(n))) }

// nearestMember is the position of the unit of wave n closest to center (the
// mean position itself can be over water). ok is false for an empty wave.
func (p *Player) nearestMember(n int, center mathx.Vec3) (pos mathx.Vec3, ok bool) {
	best := 0.0
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.wave == n {
			if d := dist(s.pos, center); !ok || d < best {
				pos, best, ok = s.pos, d, true
			}
		}
	}
	return pos, ok
}

// gather is wave w's unit count and metal, and the metal and strength of
// the units within r of pos (r = stopReach).
func (p *Player) gather(w *wave, at mathx.Vec3) (n int, all, here float64, power strength, r float64) {
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.wave == w.n {
			n++
			all += defs.Get(s.def).Cost.Metal
		}
	}
	r = stopReach(n)
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.wave == w.n && dist(s.pos, at) <= r {
			here += defs.Get(s.def).Cost.Metal
			power.add(s.hp, s.dps)
		}
	}
	return n, all, here, power, r
}

// march moves each wave on to its next stop once stopShare of its metal is at
// the current one, or stopWait after the first units got there. A wave that
// is weaker than the enemies known around it and its next stop waits for the
// waves behind it to join, for at most holdMax per stop.
func (p *Player) march(cmds []protocol.Command) []protocol.Command {
	for wi := range p.active {
		w := &p.active[wi]
		if w.stop >= len(w.stops) {
			continue
		}
		at := w.stops[w.stop]
		n, all, here, power, r := p.gather(w, at)
		if n == 0 {
			continue
		}
		if here < float64(stopFirst*all) {
			w.stopAt, w.holdAt = 0, 0
			continue
		}
		if w.stopAt == 0 {
			w.stopAt = p.tick
		}
		wait := uint64(stopWait)
		if w.ferry && w.stop == 0 {
			wait = ferryGather
		}
		if here < float64(stopShare*all) && p.tick < w.stopAt+wait {
			continue
		}
		if p.join(w, at, r) {
			continue
		}
		next := w.goal
		if w.stop+1 < len(w.stops) {
			next = w.stops[w.stop+1]
		}
		foes := p.foesNear(next, scoutRange)
		if near := p.foesNear(at, scoutRange); near.value() > foes.value() {
			foes = near
		}
		if power.value() < float64(p.how().hold*foes.value()) && !p.mustStop() {
			if w.holdAt == 0 {
				w.holdAt = p.tick
			}
			if p.tick < w.holdAt+holdMax {
				continue
			}
		}
		w.stop++
		w.stopAt, w.holdAt = 0, 0
		w.size = n      // the losses on the way there are behind it
		p.lastReaim = 0 // give the new orders in this Think's reaim
	}
	return cmds
}

// join merges wave w, gathered at its stop at, into another wave that waits
// for more within half a leg (plus r) of it; w's units then walk to that
// wave's stop. It reports whether it did.
func (p *Player) join(w *wave, at mathx.Vec3, r float64) bool {
	for i := range p.active {
		o := &p.active[i]
		if o.n == w.n || o.raid || w.raid || o.holdAt == 0 || o.stop >= len(o.stops) || dist(o.stops[o.stop], at) > legLength/2+r {
			continue
		}
		p.merge(w, o)
		p.lastReaim = 0
		return true
	}
	return false
}

// merge moves wave w's units into wave o.
func (p *Player) merge(w, o *wave) {
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.wave == w.n {
			s.wave = o.n
			o.size++
		}
	}
	w.size = 0
}

// fallBack sends what is left of the broken wave w to the nearest wave still
// marching behind it, which it joins. It reports whether there was one.
func (p *Player) fallBack(w wave, cmds *[]protocol.Command) bool {
	n, _, center := p.members(w.n)
	if n == 0 || w.raid {
		return false
	}
	base := p.base.Scale(p.td.Radius)
	best := -1
	bestD := dist(center, p.rally())
	for i := range p.active {
		o := &p.active[i]
		m, _, c := p.members(o.n)
		if o.n == w.n || o.raid || o.stop >= len(o.stops) || 2*m < o.size || dist(c, base) > dist(center, base) {
			continue
		}
		if d := dist(o.stops[o.stop], center); d < bestD {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return false
	}
	o := &p.active[best]
	to := o.stops[o.stop]
	var ids []protocol.EntityID
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.wave == w.n {
			s.order(roleWave, to, 0)
			s.wave = o.n
			o.size++
			ids = append(ids, s.id)
		}
	}
	*cmds = append(*cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: to})
	return true
}

// broken reports whether wave w is losing: badly outmatched by the enemies
// around it (brokenRatio), or weaker than them with less than half of the
// units left that it had at its last stop. A wave that is winning goes on,
// however few are left. Turrets count only when they can reach it: a wave with
// artillery can stand off and take them down (siege.go).
func (p *Player) broken(w wave) bool {
	n, power, center := p.members(w.n)
	if n == 0 || p.skill.careless {
		return false
	}
	foes := p.unitsNear(center, brokenRange)
	p.addTurrets(&foes, func(t contact) bool {
		return dist(t.pos, center) <= defs.Get(t.def).Weapon.Range+turretSlack
	})
	v := power.value()
	return v < float64(brokenRatio*foes.value()) || 2*n < w.size && v < foes.value()
}
