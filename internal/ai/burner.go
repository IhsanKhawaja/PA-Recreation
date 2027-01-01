package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Drone Burner: 9,000 metal that walk, with the health of two Maulers, and take everything around
// them along wherever they end, friends too. It never goes with a wave and defends nothing. The AI
// orders one only with metal to spare and a place in mind that is worth it, and sends it there alone,
// around what it knows would shoot it. Shot on the way it goes off all the same, so a trip is worth what
// stands around the place where it would end: the target, or where the known guns would have it
// dead. If that isn't enough, it stays where it can hurt nobody of its own.
//
// What the AI does about somebody else's, and about ground that radiates, is in fallout.go.
const (
	burnIncome = 130.0     // metal per second to spend before one: it takes the factory's 45
	burnAfter  = 12 * 1200 // and never before this tick (12 minutes)
	burnAgain  = 3 * 1200  // from one order to the next (ticks)
	burnFull   = 125.0     // what stands this close to where it goes off is gone
	burnOwn    = 175.0     // and this close nothing of its own should be
	burnWorth  = 13500.0   // metal a trip has to take: half as much again as it costs
	burnNow    = 10800.0   // and what sets it off before it is there
	burnPrize  = 40000.0   // an enemy commander seen lately
	burnStale  = 6000.0    // or where he was last seen
	burnThere  = 18.0      // it has arrived
	burnLook   = 15 * 20   // it thinks about its way again this often (ticks)
	burnFear   = 9.0       // ground that a known gun covers counts as this many times as long
	burnSlack  = 20.0      // and a gun as reaching this much farther than it does
	burnRoam   = 70.0      // ... a unit, which doesn't stand still, this much
	burnNerve  = 0.4       // it reckons with this share of its health: there is always somebody the AI doesn't know of
	burnBold   = 0.8       // ... once it is on its way: turning round is no safer
	burnStill  = 9000.0    // and then it goes on for what it cost
	burnMarks  = 24        // enemy units looked at as the middle of an army, at most
	burnLeg    = 90.0      // walk from one point of its way to the next
	burnStand  = 210.0     // it waits this far from everything of its own
)

// trip is what one of the AI's Drone Burners is doing.
type trip struct {
	id     protocol.EntityID
	pos    mathx.Vec3
	orders int
	hp     float64
	goal   mathx.Vec3 // where it is to go off, zero = it waits
	worth  float64    // what that should take
	lookAt uint64     // when it thinks about it again
}

// gun is something that shoots at what walks by, as far as the AI knows.
type gun struct {
	pos   mathx.Vec3
	reach float64
	dps   float64
}

// noteBurner takes in one of the AI's own, from observe's unit pass: it is no soldier.
func (p *Player) noteBurner(u *protocol.UnitState) {
	p.bombsMade++
	if u.Built < 1 {
		return
	}
	t := trip{id: u.ID}
	if i := slices.IndexFunc(p.oldTrips, func(t trip) bool { return t.id == u.ID }); i >= 0 {
		t = p.oldTrips[i]
	}
	t.pos, t.orders, t.hp = u.Pos, u.Orders, u.Health
	p.trips = append(p.trips, t)
}

// loot is everything around that a blast takes, for and against.
type loot struct {
	places    []mathx.Vec3 // worth going to
	theirs    []known
	rumors    []known // commanders out of sight, where they were last seen
	ours      []known
	commander []mathx.Vec3 // the AI's own, and those of its friends
}

// loot lists what the AI knows of on its planet.
func (p *Player) loot() (l loot) {
	l.theirs = slices.Clone(p.known)
	for _, r := range p.rivals {
		if r.alive && r.abroad == 0 && r.spot != (mathx.Vec3{}) {
			w := burnStale
			if r.seenAt > 0 && p.tick <= r.seenAt+nukeFresh {
				w = burnPrize
			}
			k := known{def: defs.Commander, pos: r.spot, worth: w}
			if r.seenAt == p.tick && p.tick > 0 {
				l.theirs = append(l.theirs, k)
			} else {
				l.rumors = append(l.rumors, k)
			}
		}
	}
	for _, list := range [][]known{l.theirs, l.rumors} {
		for _, k := range list {
			l.places = append(l.places, k.pos)
		}
	}
	n := len(l.theirs)
	for _, e := range p.enemies {
		if !e.structure && e.def != defs.Commander && e.layer != protocol.LayerOrbital && e.layer != protocol.LayerAir {
			l.theirs = append(l.theirs, known{def: e.def, pos: e.pos, worth: defs.Get(e.def).Cost.Metal})
		}
	}
	for i := n; i < len(l.theirs); i += 1 + (len(l.theirs)-n)/burnMarks { // an army is worth it too
		l.places = append(l.places, l.theirs[i].pos)
	}
	l.commander = append(l.commander, p.base.Scale(p.td.Radius), p.kingPos)
	for _, f := range p.friends {
		if f.def == defs.Commander {
			l.commander = append(l.commander, f.pos)
		} else {
			l.ours = append(l.ours, f)
		}
	}
	for _, s := range p.structs {
		if s.owner != 0 && !p.foe(s.owner) {
			l.ours = append(l.ours, known{def: s.def, pos: s.dir.Scale(p.td.Radius), worth: defs.Get(s.def).Cost.Metal})
		}
	}
	for i := range p.army {
		if s := &p.army[i]; s.layer != protocol.LayerOrbital {
			l.ours = append(l.ours, known{def: s.def, pos: s.pos, worth: defs.Get(s.def).Cost.Metal})
		}
	}
	for _, b := range p.builders {
		if b.Def != defs.Commander {
			l.ours = append(l.ours, known{def: b.Def, pos: b.Pos, worth: defs.Get(b.Def).Cost.Metal})
		}
	}
	return l
}

// at is what a blast at pos takes from the enemies, less twice what it takes from the AI's own
// side. With a commander of that side near it is nothing at all. sure leaves out what may not be there.
func (l *loot) at(pos mathx.Vec3, sure bool) float64 {
	sum := 0.0
	for _, k := range l.theirs {
		if dist(k.pos, pos) <= burnFull {
			sum += k.worth
		}
	}
	for _, k := range l.rumors {
		if !sure && dist(k.pos, pos) <= burnFull {
			sum += k.worth
		}
	}
	if sum == 0 {
		return 0
	}
	for _, c := range l.commander {
		if dist(c, pos) <= burnOwn {
			return math.Inf(-1)
		}
	}
	for _, k := range l.ours {
		if dist(k.pos, pos) <= burnOwn {
			sum -= float64(2 * k.worth)
		}
	}
	return sum
}

// knownGuns are the enemies that would shoot at it, seen or remembered.
func (p *Player) knownGuns() (out []gun) {
	add := func(c contact) {
		if d := defs.Get(c.def); c.dps > 0 && !d.Weapon.Stomp && d.Weapon.TargetLayers.Has(protocol.LayerLand) {
			more := burnSlack
			if !c.structure {
				more = burnRoam
			}
			out = append(out, gun{c.pos, d.Weapon.Range + more, c.dps})
		}
	}
	for _, e := range p.enemies {
		if e.structure {
			add(e)
		}
	}
	for _, g := range p.ghostArms {
		add(g)
	}
	for _, f := range p.foes {
		add(f.contact)
	}
	return out
}

// sneak is a way for one from from to goal: along the ground, and around the guns where that isn't much
// longer. It ends at goal; nil if nobody can walk there.
func (p *Player) sneak(from, goal mathx.Vec3, guns []gun) []mathx.Vec3 {
	price := make([]float64, len(p.td.Cells))
	for i := range price {
		price[i] = 1
	}
	for _, g := range guns {
		dir, least := g.pos.Norm(), 1-float64(g.reach*g.reach)/float64(2*float64(p.td.Radius*p.td.Radius))
		for i, c := range p.td.Cells {
			if c.Dot(dir) >= least {
				price[i] = burnFear
			}
		}
	}
	a, b := p.loc.Nearest(from.Norm()), p.loc.Nearest(goal.Norm())
	prev := p.paths.cheapest(a, b, price)
	if prev == nil {
		return nil
	}
	way := []mathx.Vec3{goal}
	walked := 0.0
	for c := b; c != a; c = prev[c] {
		if walked += float64(p.td.Cells[c].AngleTo(p.td.Cells[prev[c]]) * p.td.Radius); walked >= burnLeg && prev[c] != a {
			way, walked = append(way, p.td.Cells[prev[c]].Scale(p.td.Radius)), 0
		}
	}
	slices.Reverse(way)
	return way
}

// endOf is where a walk along way would end for one with hp left: at its end, or where the
// known guns have shot it.
func (p *Player) endOf(from mathx.Vec3, way []mathx.Vec3, hp float64, guns []gun) mathx.Vec3 {
	const step = 10.0
	sec := step / defs.Get(defs.BotBurner).Speed
	at := from
	for _, to := range way {
		n := math.Ceil(dist(at, to) / step)
		for k := 1.0; k <= n; k++ {
			q := at.Lerp(to, k/n).Norm().Scale(p.td.Radius)
			for _, g := range guns {
				if dist(g.pos, q) <= g.reach {
					hp -= float64(g.dps * sec)
				}
			}
			if hp <= 0 {
				return q
			}
		}
		at = to
	}
	return at
}

// bestBurn is the trip from from that takes most for one with hp left, and the way there; ok is false if
// none takes least.
func (p *Player) bestBurn(l *loot, guns []gun, from mathx.Vec3, hp, least float64) (goal mathx.Vec3, way []mathx.Vec3, worth float64, ok bool) {
	type place struct {
		pos   mathx.Vec3
		worth float64
	}
	var best []place // the three that hold most, far enough apart to be different ones
	for _, q := range l.places {
		w := l.at(q, false)
		if w < least || !p.onFoot(q) {
			continue
		}
		if i := slices.IndexFunc(best, func(b place) bool { return dist(b.pos, q) < burnFull }); i >= 0 {
			if w > best[i].worth {
				best[i] = place{q, w}
			}
			continue
		}
		best = append(best, place{q, w})
	}
	slices.SortStableFunc(best, func(a, b place) int {
		switch {
		case a.worth > b.worth:
			return -1
		case a.worth < b.worth:
			return 1
		}
		return 0
	})
	for _, b := range best[:min(3, len(best))] {
		if b.worth <= worth {
			break
		}
		w := p.sneak(from, b.pos, guns)
		if w == nil {
			continue
		}
		if end := l.at(p.endOf(from, w, hp, guns), false); end >= least && end > worth {
			goal, way, worth, ok = b.pos, w, end, true
		}
	}
	return goal, way, worth, ok
}

// wantBurner reports whether advanced factory f makes one now.
func (p *Player) wantBurner(f *protocol.UnitState) bool {
	if p.skill.stays || p.simple() || p.quiet() || p.barred(defs.BotBurner) || p.bombsMade > 0 || p.hold || p.energyStalled() ||
		p.tick < burnAfter || p.burnAt > 0 && p.tick < p.burnAt+burnAgain || p.budget() < burnIncome || p.threats().atBase > 0 ||
		!slices.Contains(defs.Get(f.Def).Builds, defs.BotBurner) {
		return false
	}
	if p.tick < p.burnLooks { // it is a few searches over the whole planet
		return false
	}
	p.burnLooks = p.tick + burnLook
	l, guns := p.loot(), p.knownGuns()
	_, _, _, ok := p.bestBurn(&l, guns, f.Pos, float64(burnNerve*defs.Get(defs.BotBurner).MaxHealth), burnWorth)
	return ok
}

// burn sends them, and sets them off.
func (p *Player) burn(cmds []protocol.Command) []protocol.Command {
	if len(p.trips) == 0 {
		return cmds
	}
	l, guns := p.loot(), p.knownGuns()
	for i := range p.trips {
		t := &p.trips[i]
		order := protocol.Command{Player: p.id, Units: []protocol.EntityID{t.id}, Body: p.td.Body}
		if now := l.at(t.pos, true); now >= burnNow && (now >= float64(0.8*t.worth) || dist(t.pos, t.goal) <= burnFull) {
			order.Kind = protocol.CmdDetonate
			cmds = append(cmds, order)
			continue
		}
		there := t.goal != (mathx.Vec3{}) && (dist(t.pos, t.goal) <= burnThere || t.orders == 0)
		if p.tick < t.lookAt && !there {
			continue
		}
		t.lookAt = p.tick + burnLook
		nerve, least := burnNerve, burnWorth
		if t.goal != (mathx.Vec3{}) {
			nerve, least = burnBold, burnStill
		}
		goal, way, worth, ok := p.bestBurn(&l, guns, t.pos, float64(nerve*t.hp), least)
		if !ok || p.quiet() {
			if t.goal, t.worth = (mathx.Vec3{}), 0; t.orders > 0 || l.nearOwn(t.pos) {
				if at, found := p.standFor(&l, t.pos); found {
					order.Kind, order.Pos = protocol.CmdMove, at
					cmds = append(cmds, order)
				}
			}
			continue
		}
		if t.orders > 0 && t.goal != (mathx.Vec3{}) && dist(goal, t.goal) <= burnThere && p.endOf(t.pos, []mathx.Vec3{goal}, float64(nerve*t.hp), guns) == goal {
			t.worth = worth
			continue // it is on its way, and nothing stands in it
		}
		t.goal, t.worth = goal, worth
		for k, at := range way {
			order.Kind, order.Pos, order.Append = protocol.CmdAttackMove, at, k > 0 // not for the first who comes along (sim/fallout.go)
			cmds = append(cmds, order)
		}
	}
	return cmds
}

// nearOwn reports whether something of the AI's side would go with one that was shot at pos.
func (l *loot) nearOwn(pos mathx.Vec3) bool {
	near := func(q mathx.Vec3) bool { return dist(q, pos) <= burnOwn }
	return slices.ContainsFunc(l.commander, near) ||
		slices.ContainsFunc(l.ours, func(k known) bool {
			return defs.Get(k.def) != nil && defs.Get(k.def).Kind == protocol.DefStructure && near(k.pos)
		})
}

// standFor is the closest place to from where one can wait and hurt nobody of the AI's side, behind
// the base as the enemy sees it if there is one.
func (p *Player) standFor(l *loot, from mathx.Vec3) (mathx.Vec3, bool) {
	clear := func(q mathx.Vec3) bool {
		near := func(o mathx.Vec3) bool { return dist(o, q) <= burnStand }
		return !slices.ContainsFunc(l.commander, near) && !slices.ContainsFunc(l.ours, func(k known) bool {
			return defs.Get(k.def).Kind == protocol.DefStructure && near(k.pos)
		}) && !slices.ContainsFunc(l.theirs, func(k known) bool { return dist(k.pos, q) <= 2*burnStand })
	}
	safe := 0.0
	if p.haveEnemy {
		safe = dist(p.enemyCmdr.pos, p.base.Scale(p.td.Radius))
	}
	best, least, way := -1, math.Inf(1), math.Inf(1)
	for i, c := range p.td.Cells {
		if math.IsInf(p.walk[i], 1) {
			continue
		}
		q := c.Scale(p.td.Radius)
		cost := dist(q, from)
		if p.haveEnemy && dist(q, p.enemyCmdr.pos) < safe {
			cost += 2000
		}
		if cost < least && clear(q) {
			best, least, way = i, cost, dist(q, from)
		}
	}
	if best < 0 || way < burnThere {
		return mathx.Vec3{}, false
	}
	return p.td.Cells[best].Scale(p.td.Radius), true
}
