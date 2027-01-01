package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Leaving a planet that is about to end (Halleys, halley.go). When a body is on its way to the
// one that the AI's commander is on, he goes, before anybody else: through a pair of
// teleporters if it has one that leads away, or else in an orbital transport, which waits in
// orbit from the moment an enemy has an engine. Fabricators follow in landers, and the army
// where there are teleporters.
//
// The AI goes on thinking for its old home until that is gone. Then its home is the planet
// that its commander is on (moveHome), and it starts there as it did at the beginning of the
// match, with what it knows. If the body never comes, he goes back.
//
// An enemy commander whose planet is gone is somewhere: where the last of his transports flew
// to, where he has buildings, or on one of the bodies in turn (findKings).
const (
	leaveLast    = 3 * 1200  // he leaves this long before the crash when an enemy commander is on the only planet left
	escapeBefore = 10 * 1200 // teleporters that lead away are built this long before it
	allInBefore  = 7 * 1200  // so long before the crash that it can't leave, everything goes for the enemy commanders
	allInFocus   = 600.0     // and from this far on they shoot at nobody else
	gateTrust    = 45 * 20   // the way through the teleporters hasn't worked when he is still there after this long (ticks)
	seekEvery    = 180 * 20  // another planet is looked at for a lost enemy this often (ticks)
	lastPlace    = 1000.0    // what a refuge loses for an enemy commander on it
	fleeWith     = 3         // landers that are to follow him, at once
	fleeAgain    = 10 * 20   // the army is told to go this often (ticks)
	fledFresh    = 240 * 20  // a transport that left this long ago says where he went (ticks)
	trappedArmy  = 1500.0    // metal in the army is enough for a landing when there is no time to lose
	trappedGate  = 45.0      // metal per second for a teleporter then
	trappedFrom  = 32.0      // and for the launcher ...
	trappedSpots = 5         // ... with so many extractors
)

// king is one of the AI's commanders, on whatever body.
type king struct {
	id     protocol.EntityID
	on     protocol.BodyID // 0 = between two
	pos    mathx.Vec3
	orders int
	aboard *protocol.UnitState // the transport that carries him, if one does
}

// observeKings finds the AI's commanders and transports on all bodies, where a body can move.
func (p *Player) observeKings(s *protocol.Snapshot) {
	p.kings, p.transports, p.allyKings = p.kings[:0], p.transports[:0], p.allyKings[:0]
	if p.lasting() {
		return
	}
	for i := range s.Units {
		u := &s.Units[i]
		d := defs.Get(u.Def)
		switch {
		case d == nil:
		case u.Owner == p.id && u.Def == defs.Commander:
			p.kings = append(p.kings, king{id: u.ID, on: u.Body, pos: u.Pos, orders: u.Orders})
			if u.Aboard != 0 {
				if j, ok := slices.BinarySearchFunc(s.Units, u.Aboard, func(u protocol.UnitState, id protocol.EntityID) int { return int(u.ID) - int(id) }); ok {
					k := &p.kings[len(p.kings)-1]
					k.aboard, k.on = &s.Units[j], s.Units[j].Body
				}
			}
		case u.Owner == p.id && d.Carries > 0 && d.CanTransfer:
			p.transports = append(p.transports, *u)
		case u.Def == defs.Commander && u.Owner != 0 && !p.foe(u.Owner):
			p.allyKings = append(p.allyKings, u.Body)
		case u.Body == 0 && u.Bound != 0 && d.Carries > 0 && p.foe(u.Owner):
			r := p.rival(u.Owner)
			r.fled, r.fledAt = u.Bound, p.tick
		}
	}
}

// afield reports whether the AI has a commander, though none on its own planet.
func (p *Player) afield() bool { return len(p.kings) > 0 }

// ferryKings takes the commanders to where they are safe, and back home once they are safe
// there. It comes before build, and who is to go builds nothing.
func (p *Player) ferryKings(cmds []protocol.Command) []protocol.Command {
	p.ferrying = false
	if p.lasting() || p.skill.stays {
		return cmds
	}
	if p.wary() {
		cmds = p.orderTransport(cmds)
	}
	for i := range p.kings {
		k := &p.kings[i]
		to, ok := p.kingGoes(k)
		if !ok {
			continue
		}
		p.ferrying = true
		stays := func(b protocol.UnitState) bool { return b.ID == k.id }
		p.builders = slices.DeleteFunc(p.builders, stays)
		if o := p.outpost(k.on); o != nil {
			o.builders = slices.DeleteFunc(o.builders, stays)
		}
		cmds = p.carryKing(cmds, k, to)
	}
	if !p.ferrying {
		p.gateAt = 0
	}
	return cmds
}

// kingGoes is the body that k has to go to, ok = false if he stays where he is.
func (p *Player) kingGoes(k *king) (to protocol.BodyID, ok bool) {
	home := p.td.Body
	switch {
	case k.on == 0: // there is no turning back
	case p.ends(k.on) || k.on == home && p.lastResort():
		if k.on != home && !p.homeGone && !p.ends(home) && !p.lastResort() {
			return home, true
		}
		if o := p.refuge(k.on); o != nil && !(p.ruled(o) && p.crashAt(k.on) > p.tick+leaveLast) {
			return o.td.Body, true
		}
	case k.on != home && !p.homeGone && !p.ends(home) && !p.lastResort():
		return home, true
	case k.aboard != nil: // it has brought him, and puts him down by itself
	}
	return 0, false
}

// refuge is where the AI's commander goes from body: to a planet that nothing is about to
// happen to, rather one that the AI has buildings on and no enemy is on, nil if there is none.
// It stays with the one it has chosen.
func (p *Player) refuge(from protocol.BodyID) *outpost {
	var best *outpost
	most := 0.0
	for i := range p.others {
		o := &p.others[i]
		if o.td.Body == from || p.ends(o.td.Body) || p.engineOn(o.td.Body, p.own) != nil {
			continue
		}
		if _, ok := p.refugeSite(o); !ok {
			continue
		}
		v := float64(20*o.extractors) + float64(2*o.landSpots()) + float64(5*o.fabs)
		for _, s := range o.structs {
			if p.foe(s.owner) {
				v -= 20
			}
		}
		if p.ruled(o) {
			v -= lastPlace
		}
		if o.td.Body == p.fledTo {
			v += 50
		}
		if p.crashAt(o.td.Body) != 0 {
			v -= 100
		}
		if best == nil || v > most {
			best, most = o, v
		}
	}
	if best != nil {
		p.fledTo = best.td.Body
	}
	return best
}

// refugeSite is where he is put down on o: beside the metal, or as far from the enemy as it gets.
func (p *Player) refugeSite(o *outpost) (mathx.Vec3, bool) {
	if o.extractors > 0 && !p.ruled(o) { // where its own people are
		at := o.anchor.Norm()
		best, near := int32(-1), 0.0
		for i, c := range o.td.Cells {
			if o.td.Water[i] || o.td.Cliff != nil && o.td.Cliff[i] {
				continue
			}
			if d := c.Dot(at); best < 0 || d > near {
				best, near = int32(i), d
			}
		}
		if best >= 0 && !p.guarded(o, o.td.Cells[best], true) {
			return o.td.Cells[best], true
		}
	}
	if site, ok := p.landingSite(o); ok && !p.ruled(o) {
		return site, true
	}
	return p.beachSite(o)
}

// carryKing is the next step of k's way to body to.
func (p *Player) carryKing(cmds []protocol.Command, k *king, to protocol.BodyID) []protocol.Command {
	site, ok := p.base, true
	if o := p.outpost(to); o != nil {
		site, ok = p.refugeSite(o)
	}
	if !ok {
		return cmds
	}
	cmd := protocol.Command{Player: p.id, Body: to}
	if t := k.aboard; t != nil {
		if t.Body != to {
			cmd.Kind, cmd.Units, cmd.Pos = protocol.CmdTransfer, []protocol.EntityID{t.ID}, site.Scale(p.radiusOf(to))
			cmds = append(cmds, cmd)
		}
		return cmds
	}
	if near, far, ok := p.gatesTo(k.on, to); ok && !p.energyStalled() && (p.gateAt == 0 || p.tick < p.gateAt+gateTrust) {
		if p.gateAt == 0 {
			p.gateAt = p.tick
		} else if k.orders > 0 {
			return append(cmds, p.link(near, far)...)
		}
		cmd.Kind, cmd.Units, cmd.Pos = protocol.CmdMove, []protocol.EntityID{k.id}, far.pos
		return append(append(cmds, p.link(near, far)...), cmd)
	}
	for i := range p.transports {
		t := &p.transports[i]
		if t.Body != k.on || t.Built < 1 || t.Cargo != 0 || t.Body == 0 {
			continue
		}
		if k.orders > 0 {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdStop, Units: []protocol.EntityID{k.id}})
		}
		if len(t.OrderQueue) == 0 || t.OrderQueue[0].Kind != protocol.OrderLoad {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdLoad, Units: []protocol.EntityID{t.ID}, Target: k.id})
		}
		return cmds
	}
	if k.on != p.td.Body {
		return cmds // it stays in orbit after it has brought him, unless somebody shot it
	}
	return p.orderTransport(cmds)
}

// radiusOf is the radius of a body that the AI knows.
func (p *Player) radiusOf(b protocol.BodyID) float64 {
	if o := p.outpost(b); o != nil {
		return o.td.Radius
	}
	return p.td.Radius
}

// gatesTo are the AI's teleporters that lead from one body to the other, one of them its home.
func (p *Player) gatesTo(from, to protocol.BodyID) (near, far gate, ok bool) {
	if from == p.td.Body {
		if o := p.outpost(to); o != nil {
			return p.pair(o)
		}
	} else if o := p.outpost(from); o != nil && to == p.td.Body {
		far, near, ok = p.pair(o)
	}
	return near, far, ok
}

// orderTransport has a launcher at home make an orbital transport next, if none is on its way.
func (p *Player) orderTransport(cmds []protocol.Command) []protocol.Command {
	if slices.ContainsFunc(p.transports, func(t protocol.UnitState) bool { return t.Body == p.td.Body && t.Cargo == 0 }) {
		return cmds
	}
	best := -1
	for i := range p.factories {
		f := &p.factories[i]
		if f.Def != launcher {
			continue
		}
		if slices.Contains(f.Queue, defs.OrbitalTransport) {
			return cmds
		}
		if best < 0 || len(f.Queue) < len(p.factories[best].Queue) {
			best = i
		}
	}
	if best < 0 || p.barred(defs.OrbitalTransport) {
		return cmds
	}
	f := &p.factories[best]
	f.Queue = append(f.Queue, defs.OrbitalTransport) // produce leaves it alone
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdQueueFirst, Units: []protocol.EntityID{f.ID}, Def: defs.OrbitalTransport, Count: 1})
}

// escape is the planet that a teleporter should lead to, because the AI's own will run into another
// one: what goes through it is more than what fits into a few rockets. nil if there is no need.
func (p *Player) escape() *outpost {
	if at := p.crashAt(p.td.Body); at == 0 || p.tick+escapeBefore < at || p.skill.stays || p.homeGone {
		return nil
	}
	if o := p.refuge(p.td.Body); o != nil && !p.ruled(o) {
		return o
	}
	return nil
}

// trapped reports whether the AI's planet will run into another one and there is none to go to, or
// only an enemy's: who hasn't won by then gets a tie at best. It knows that from the start.
func (p *Player) trapped() bool {
	if p.skill.stays || p.homeGone || p.crashAt(p.td.Body) == 0 {
		return false
	}
	o := p.refuge(p.td.Body)
	return o == nil || p.ruled(o)
}

// desperate reports whether so little time is left before that crash that everything goes for
// the enemy commanders, whoever guards them.
func (p *Player) desperate() bool { return p.trapped() && p.tick+allInBefore >= p.crashAt(p.td.Body) }

// wary reports whether the AI gets ready to leave: an enemy has an engine, or something is on
// its way already.
func (p *Player) wary() bool {
	return !p.skill.stays && !p.lasting() && (p.ends(p.td.Body) || p.lastResort() || slices.ContainsFunc(p.engines, func(e engine) bool {
		return p.foe(e.owner)
	}))
}

// flees reports whether the AI's home is about to end, and there is a planet to go to.
func (p *Player) flees() *outpost {
	if p.skill.stays || p.homeGone || !p.ends(p.td.Body) {
		return nil
	}
	return p.refuge(p.td.Body)
}

// exodus sends the army after the commander, where teleporters lead there.
func (p *Player) exodus(cmds []protocol.Command) []protocol.Command {
	o := p.flees()
	if o == nil || p.tick < p.fleeAt+fleeAgain || len(p.kings) > 0 && slices.ContainsFunc(p.kings, func(k king) bool { return k.on == p.td.Body && p.gateAt == 0 }) {
		return cmds
	}
	near, far, ok := p.pair(o)
	if !ok || p.energyStalled() {
		return cmds
	}
	p.fleeAt = p.tick
	cmd := protocol.Command{Player: p.id, Kind: protocol.CmdMove, Body: o.td.Body, Pos: o.musterAt(far, far.pos)}
	for i := range p.army {
		if s := &p.army[i]; s.layer == protocol.LayerLand && (s.role != roleAway || s.orders == 0) {
			s.order(roleAway, cmd.Pos, 0)
			s.wave, s.to = 0, o.td.Body
			cmd.Units = append(cmd.Units, s.id)
		}
	}
	o.army.useAt, o.army.sentAt, o.army.wait = p.tick, p.tick, sortieGather
	for _, b := range p.builders {
		if b.ID != p.commander {
			cmd.Units = append(cmd.Units, b.ID)
		}
	}
	p.builders = p.builders[:0]
	if len(cmd.Units) == 0 {
		return cmds
	}
	return append(append(cmds, p.link(near, far)...), cmd)
}

// moveHome makes the planet that the AI's commander is on its home once the old one is gone.
func (p *Player) moveHome(s *protocol.Snapshot) {
	if p.homeGone = slices.ContainsFunc(s.Bodies, func(b protocol.BodyState) bool { return b.ID == p.td.Body && b.Gone(s.Tick) }); !p.homeGone {
		return
	}
	for i := range s.Units {
		if u := &s.Units[i]; u.Owner == p.id && u.Def == defs.Commander && u.Body != 0 {
			if o := p.outpost(u.Body); o != nil {
				p.settleOn(o)
			}
			return
		}
	}
}

// settleOn starts anew on o.
func (p *Player) settleOn(o *outpost) {
	n := New(p.id, o.td)
	n.skill, n.style, n.policy, n.firstAttack, n.locked = p.skill, p.style, p.policy, p.firstAttack, p.locked
	n.rests = map[protocol.EntityID]uint64{}
	n.teams, n.starts, n.startsOn, n.guessed = p.teams, p.starts, p.startsOn, true
	n.hadFab, n.produced, n.expandedAt, n.raided, n.alarm = p.hadFab, p.produced, p.expandedAt, p.raided, p.alarm
	n.tick, n.looksAt, n.prey = p.tick, p.looksAt, p.prey
	n.movers, n.engines = p.movers, p.engines
	n.rivals = p.rivals
	for i := range n.rivals {
		switch r := &n.rivals[i]; {
		case r.abroad == o.td.Body: // on the new home
			r.abroad, r.known = 0, r.there != (mathx.Vec3{})
			r.cmdr = contact{def: defs.Commander, pos: r.there, layer: protocol.LayerLand, owner: r.id}
			r.spot, r.seenAt, r.seen, r.was = r.there, 0, false, 0
		case r.abroad == 0: // he was on the old one
			r.known, r.spot, r.cmdr, r.seenAt, r.seen, r.was = false, mathx.Vec3{}, contact{}, 0, false, 0
			r.abroad, r.there = p.td.Body, mathx.Vec3{} // gone: findKings looks for him
		}
	}
	for i := range p.others {
		if p.others[i].td.Body != o.td.Body {
			n.others = append(n.others, p.others[i])
		}
	}
	n.later, n.crashes, n.lostOn = p.later, p.crashes, p.lostOn
	*p = *n
}

// findKings says where the enemies are whose planet is gone, or who have left one that is
// about to be. It runs after observe's unit pass.
func (p *Player) findKings() {
	if p.lasting() {
		return
	}
	for i := range p.rivals {
		r := &p.rivals[i]
		if !r.alive {
			continue
		}
		at := r.abroad
		if at == 0 {
			at = p.td.Body
		}
		fled := r.fled != 0 && r.fled != at && !r.seen && p.tick < r.fledAt+fledFresh && !p.goneBody(r.fled)
		switch {
		case p.ends(at) && fled: // he has gone in time
			p.believe(r, r.fled)
		case at != p.td.Body && p.outpost(at) == nil || at == p.td.Body && p.homeGone:
			p.believe(r, p.hidingPlace(r))
			r.guess = true
		case r.guess && r.there == (mathx.Vec3{}) && !r.known && p.tick >= r.guessAt+seekEvery:
			p.believe(r, p.hidingPlace(r))
			r.guess = true
		}
	}
}

// believe notes that rival r is on body b.
func (p *Player) believe(r *rival, b protocol.BodyID) {
	r.guess, r.guessAt, r.known, r.there = false, p.tick, false, mathx.Vec3{}
	if r.abroad = b; b == p.td.Body {
		r.abroad = 0
	}
}

// goneBody reports whether the AI can't get to b any more.
func (p *Player) goneBody(b protocol.BodyID) bool { return b != p.td.Body && p.outpost(b) == nil }

// hidingPlace is where rival r may be, when nobody has seen where he went: where most of his
// buildings are, or else one body after the other.
func (p *Player) hidingPlace(r *rival) protocol.BodyID {
	if r.fled != 0 && !p.goneBody(r.fled) && p.tick < r.fledAt+fledFresh {
		return r.fled
	}
	best, most := p.td.Body, 0
	for i := range p.others {
		n := 0
		for _, s := range p.others[i].structs {
			if s.owner == r.id {
				n++
			}
		}
		if n > most {
			best, most = p.others[i].td.Body, n
		}
	}
	if n := len(p.others); most == 0 && n > 0 {
		if i := int(p.tick/seekEvery+uint64(r.id)) % (n + 1); i < n {
			best = p.others[i].td.Body
		}
	}
	return best
}
