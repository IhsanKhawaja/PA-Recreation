package ai

import (
	"math"
	"slices"

	ways "github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Bodies that Planet Engines push into others (sim/ram.go), for a match that has some that can
// be moved. In any other nothing here does anything.
//
// Using them: late in a match, and with the metal for it, the AI looks for the cheapest body to
// throw at the planet of an enemy commander: one that nobody else is on, mostly an asteroid, which
// takes one engine. That and the Worldbreaker (breaker.go) are two ways to the same end, and it takes
// the one that costs less (goal). The crew is the same too, and gets there by the unit
// cannon. Once the engines are finished it sends the body off (launchRams), unless it would run into
// something else on the way (wayTo).
//
// Answering an enemy's: on its own planet and wherever it has troops they go for it before anything else, as
// for a Worldbreaker; satellites and missiles go there from home, and landers if it has nobody to fight there.
//
// Getting away (flee): what is about to be hit is closed (noteBodies): nobody is sent there, and who
// is there comes home if there is a teleporter. If that is its own planet the commander leaves, through
// a teleporter or, from Relentless on, in an Orbital Transport, both of which it gets ready from an enemy's
// first engine on. It makes its new home where it arrives (rehome).
const (
	enginesFrom   = 10 * 1200 // no engines before this tick, where its level says nothing else
	enginesIncome = 90.0      // metal per second to spend before the first
	enginesRarely = 150.0     // ... for a Normal one
	engineGuard   = 4         // those who guard the crew: nobody else is where it lands
	crewPrice     = 14800.0   // what a unit cannon, and a crew to throw, cost
	gatePrice     = 7600.0    // and a pair of teleporters with a crew that walks through
	herePrice     = 500.0     // a body where it has somebody already counts as this much cheaper
	crewWalks     = 3         // advanced fabricators that go that way
	crewAgain     = 60 * 20   // ticks until more are sent after them
	settleFrom    = 7 * 1200  // from this tick on it wants an outpost on a body that one engine moves before other ones
	engineAgain   = 5 * 1200  // where one was destroyed it builds no other for this long (ticks)
	engineWorth   = 90000.0   // what an enemy's engine is worth to a missile
	engineSats    = 2         // laser satellites that go for one together, at least
	wayStep       = 10        // ticks between two looks at where the bodies will be
	wayRoom       = 40.0      // it wants to pass everything else this far away
	fleeWalk      = 6.0       // what a commander walks in a second, with some to spare ...
	fleeGate      = 45.0      // ... and how many seconds before the hit he wants to be at the teleporter
	fleeShip      = 75.0      // and aboard a transport,
	fleeLast      = 25.0      // ... with which he goes too when there are only so many left and he hasn't got through
	lostFor       = 3 * 1200  // ticks after which it looks for a lost commander on the next planet
)

// goal is the work on the end of a planet: what its crew builds, and where. nil = there is none.
type goal struct {
	tick uint64         // it was worked out on, plus one
	at   *outpost       // where the crew is to go
	def  protocol.DefID // and what it builds there
}

// goal is what the crews of the AI are for right now.
func (p *Player) goal() (at *outpost, def protocol.DefID) {
	if !p.rams {
		return p.doomed(), defs.PlanetBreaker
	}
	if p.aim.tick != p.tick+1 {
		p.aim = goal{tick: p.tick + 1, at: p.engineSite(), def: defs.PlanetEngine}
		if p.aim.at == nil {
			p.aim.at, p.aim.def = p.doomed(), defs.PlanetBreaker
		} else {
			p.pushes = p.aim.at.td.Body
		}
	}
	return p.aim.at, p.aim.def
}

// body is body id as the AI sees it now, nil if nobody said anything about it.
func (p *Player) body(id protocol.BodyID) *protocol.BodyState {
	for i := range p.bodies {
		if p.bodies[i].ID == id {
			return &p.bodies[i]
		}
	}
	return nil
}

// noteBodies takes in which bodies there are, which are on their way, and what they are going to hit.
func (p *Player) noteBodies(s *protocol.Snapshot) {
	p.bodies = s.Bodies // shared and never written, like the wrecks
	p.dropGone(s)
	if !p.rams {
		return
	}
	p.moveOut(s)
	// An asteroid is no place to send anybody to before it has come out of the belt.
	for i := 0; i < len(p.others); {
		if b := p.body(p.others[i].td.Body); b != nil && b.Gone(p.tick) {
			p.later = append(p.later, p.others[i].td)
			p.others = slices.Delete(p.others, i, i+1)
			continue
		}
		i++
	}
	p.later = slices.DeleteFunc(p.later, func(td protocol.TerrainData) bool {
		b := p.body(td.Body)
		if b == nil || b.Ends != 0 {
			return true
		}
		if !b.Gone(p.tick) {
			p.AddTerrain(td)
			return true
		}
		return false
	})
	for i := range p.others {
		p.others[i].closed = p.closes(p.others[i].td.Body) != 0
	}
	p.hitAt = p.closes(p.td.Body)
	for i := range p.rivals {
		r := &p.rivals[i]
		if !r.alive || r.abroad == 0 {
			continue
		}
		if p.outpost(r.abroad) == nil || r.there == (mathx.Vec3{}) && p.tick >= r.thereAt+lostFor {
			p.trail(r)
		}
	}
}

// closes is when body id is going to be hit or to hit something, about, 0 if it isn't going to:
// until then nobody goes there.
func (p *Player) closes(id protocol.BodyID) uint64 {
	at := uint64(0)
	for i := range p.bodies {
		b := &p.bodies[i]
		if b.Broken(p.tick) || b.ID != id && b.Hit != id {
			continue
		}
		when := b.HitAt
		if b.Hit == 0 && b.ID == id && b.Moving() {
			when = b.Ram.End
		}
		if b.ID == id && b.Ends != 0 {
			when = b.Ends
		}
		if when != 0 && (at == 0 || when < at) {
			at = when
		}
	}
	return at
}

// trail is for rival r, whose commander isn't on the planet any more on which the AI believed him, or
// that planet is gone: he is where most of his buildings are, or on the next one.
func (p *Player) trail(r *rival) {
	was := r.abroad
	r.abroad, r.there, r.thereAt = 0, mathx.Vec3{}, p.tick
	most := 0
	for _, after := range []bool{true, false} {
		for i := range p.others {
			o := &p.others[i]
			if o.td.Body == was || after != (o.td.Body > was) {
				continue
			}
			n := 0
			for _, s := range o.structs {
				if s.owner == r.id {
					n++
				}
			}
			if r.abroad == 0 || n > most {
				r.abroad, most = o.td.Body, n
			}
		}
	}
	if r.abroad == 0 {
		r.known = false // he can only be here, and the army looks for him
	}
}

// noteEngine takes in Planet Engine u on o, after observeOther has.
func (p *Player) noteEngine(o *outpost, u *protocol.UnitState) {
	if p.foe(u.Owner) {
		return
	}
	o.doom.engines++
	if u.Owner == p.id {
		o.doom.own++
	}
	if u.Built >= 1 {
		o.doom.ready++
		if u.Owner == p.id {
			o.doom.push = append(o.doom.push, u.ID)
		}
	}
}

// noteLost notes where engines of the AI's were destroyed since the last look.
func (p *Player) noteLost() {
	for i := range p.others {
		if d := &p.others[i].doom; d.own < d.had {
			d.lostAt = p.tick
		}
	}
}

// engineOn is the first Planet Engine on o whose owner is one whose says it.
func (o *outpost) engineOn(whose func(protocol.PlayerID) bool) *structure {
	for i := range o.structs {
		if s := &o.structs[i]; s.def == defs.PlanetEngine && whose(s.owner) {
			return s
		}
	}
	return nil
}

// engineAbroad is the body where an enemy is at work on engines that can still be got at, nil if none.
func (p *Player) engineAbroad() *outpost {
	if !p.rams {
		return nil
	}
	for i := range p.others {
		if o := &p.others[i]; !o.closed && o.engineOn(p.foe) != nil {
			return o
		}
	}
	return nil
}

// foesOn reports whether an enemy is on o, or has something there.
func (p *Player) foesOn(o *outpost) bool {
	return p.ruled(o) || len(o.army.foes) > 0 || slices.ContainsFunc(o.structs, func(s structure) bool { return p.foe(s.owner) })
}

// worthHitting is what the AI gets for destroying the planet of o: an enemy commander is there, or the
// largest base that it knows of when it knows of no commander. 0 = it leaves it alone.
func (p *Player) worthHitting(o *outpost) float64 {
	if o.closed || o.doom.ally {
		return 0
	}
	worth := 0.0
	for _, s := range o.structs {
		if p.foe(s.owner) {
			worth += defs.Get(s.def).Cost.Metal
		}
	}
	switch {
	case p.ruled(o):
		return worth + nukePrize
	case p.haveEnemy || worth < breakWorth:
		return 0
	}
	return worth
}

// engineSite is the body that the AI is to build engines on, nil if none: the cheapest to move,
// while there is something to throw it at.
func (p *Player) engineSite() *outpost {
	if p.skill.stays || p.quiet() || p.barred(defs.PlanetEngine) {
		return nil
	}
	from, income := uint64(enginesFrom), enginesIncome
	if p.skill.enginesFrom > 0 {
		from, income = p.skill.enginesFrom, p.skill.enginesIncome
	}
	some := false
	for i := range p.others {
		o := &p.others[i]
		if !o.closed && o.breakerOn(p.own) != nil { // one that is begun is finished
			return nil
		}
		some = some || p.worthHitting(o) > 0
	}
	if !some {
		return nil
	}
	each := defs.Get(defs.PlanetEngine).Cost.Metal
	var best *outpost
	least := defs.Get(defs.PlanetBreaker).Cost.Metal + crewPrice // what the other way costs
	if p.barred(defs.PlanetBreaker) {
		least = math.Inf(1)
	}
	for i := range p.others {
		o := &p.others[(i+int(p.id))%len(p.others)] // or all of them would go for the same one
		if o.td.Engines <= 0 || o.closed || o.doom.king || o.doom.ready >= o.td.Engines || p.foesOn(o) && o.doom.engines == 0 {
			continue
		}
		if o.doom.engines == 0 && (p.tick < from || p.budget() < income || o.doom.lostAt > 0 && p.tick < o.doom.lostAt+engineAgain) {
			continue
		}
		price := float64(each * float64(o.td.Engines-o.doom.engines))
		if o.doom.crew == 0 {
			switch {
			case !p.thrown(o):
				price += gatePrice
			case p.barred(defs.UnitCannon):
				continue
			default:
				price += crewPrice
			}
		}
		if o.fabs+o.extractors > 0 {
			price -= herePrice
		}
		if o.td.Body == p.pushes { // not back and forth
			price -= herePrice
		}
		if price < least {
			best, least = o, price
		}
	}
	return best
}

// thrown reports whether a crew for engines on o has to come by the unit cannon: the AI has nobody there
// who could build a teleporter, and can send nobody either.
func (p *Player) thrown(o *outpost) bool {
	return p.barred(defs.Teleporter) || o.fabs == 0 && (p.mine[launcher] == 0 || p.landers == 0 && !p.settles(o))
}

// gated reports whether the AI needs a pair of teleporters for a crew that is to build engines on o.
func (p *Player) gated(o *outpost) bool {
	at, def := p.goal()
	return at == o && o != nil && def == defs.PlanetEngine && o.doom.crew < crewWalks && !p.thrown(o)
}

// stepping is the body that the AI settles before any other: one that an engine moves, if it has none yet.
func (p *Player) stepping() *outpost {
	if !p.rams || p.skill.stays || p.barred(defs.PlanetEngine) || p.tick < settleFrom {
		return nil
	}
	if at, def := p.goal(); at != nil && def == defs.PlanetEngine {
		if p.settles(at) {
			return at
		}
		return nil
	}
	var first *outpost
	for i := range p.others {
		o := &p.others[(i+int(p.id))%len(p.others)]
		if o.td.Engines != 1 || o.closed {
			continue
		}
		if o.fabs > 0 {
			return nil
		}
		if first == nil && !p.foesOn(o) && p.settles(o) {
			first = o
		}
	}
	return first
}

// wantCrew reports whether the advanced factories are to make another fabricator for engines.
func (p *Player) wantCrew() bool {
	if !p.rams {
		return false
	}
	o, _ := p.goal()
	return p.gated(o) && o.fabs > 0 && p.advFabs < advFabs+crewWalks-o.doom.crew
}

// sendCrew has advanced fabricators at home go through the teleporters to where engines are to be built.
func (p *Player) sendCrew(cmds []protocol.Command) []protocol.Command {
	if !p.rams {
		return cmds
	}
	o, _ := p.goal()
	if !p.gated(o) {
		return cmds
	}
	near, far, ok := p.pair(o)
	if !ok {
		return cmds
	}
	if p.crewAt > 0 && p.tick < p.crewAt+crewAgain {
		o.army.useAt = p.tick // some are on their way
		return cmds
	}
	c := protocol.Command{Player: p.id, Kind: protocol.CmdMove, Body: o.td.Body, Pos: o.musterAt(far, far.pos)}
	p.builders = slices.DeleteFunc(p.builders, func(b protocol.UnitState) bool {
		goes := len(c.Units)+o.doom.crew < crewWalks && b.ID != p.commander && b.Layer == protocol.LayerLand && buildsBreaker(defs.Get(b.Def))
		if goes {
			c.Units = append(c.Units, b.ID)
		}
		return goes
	})
	if len(c.Units) == 0 {
		return cmds
	}
	p.crewAt, o.army.useAt = p.tick, p.tick
	return append(append(cmds, p.link(near, far)...), c)
}

// pushing reports whether the AI's metal is for engines now, and not for a silo.
func (p *Player) pushing() bool {
	at, def := p.goal()
	return at != nil && def == defs.PlanetEngine
}

// launchRams sends off the bodies whose engines are finished, and calls off those that
// would run into a planet where its own side's commander is.
func (p *Player) launchRams(cmds []protocol.Command) []protocol.Command {
	if !p.rams || p.quiet() {
		return cmds
	}
	for i := range p.others {
		o := &p.others[i]
		if len(o.doom.push) == 0 {
			continue
		}
		b := p.body(o.td.Body)
		if b == nil {
			continue
		}
		if b.Moving() {
			if b.Ends == 0 && p.ownKing(b.Hit) {
				cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdStop, Units: o.doom.push})
			}
			continue
		}
		if b.Ends != 0 || o.doom.king || o.doom.ready < o.td.Engines {
			continue
		}
		var targets []*outpost
		for k := range p.others {
			if t := &p.others[k]; t != o && p.worthHitting(t) > 0 {
				targets = append(targets, t)
			}
		}
		slices.SortStableFunc(targets, func(a, b *outpost) int { return int(p.worthHitting(b) - p.worthHitting(a)) })
		for k := range p.others { // as in Titans: an asteroid that an enemy is about to throw himself
			if t := &p.others[k]; t != o && !t.closed && !t.doom.ally && p.worthHitting(t) == 0 && t.engineOn(p.foe) != nil {
				targets = append(targets, t)
			}
		}
		for _, t := range targets {
			at := p.hitPlace(t)
			if p.wayTo(o.td.Body, t.td.Body, at) != t.td.Body {
				continue // another one, or when the planets stand better
			}
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdRam, Units: slices.Clone(o.doom.push), Body: t.td.Body, Pos: at})
			o.closed, t.closed = true, true
			break
		}
	}
	return cmds
}

// ownKing reports whether a commander of the AI's side is on body id.
func (p *Player) ownKing(id protocol.BodyID) bool {
	if id == p.td.Body {
		return true
	}
	o := p.outpost(id)
	return o != nil && o.doom.king
}

// hitPlace is where the AI has the body t hit: at the enemy commander, or what he has there.
func (p *Player) hitPlace(t *outpost) mathx.Vec3 {
	for r := range p.kingsOn(t) {
		if r.there != (mathx.Vec3{}) {
			return r.there
		}
	}
	if s := t.engineOn(p.foe); s != nil {
		return s.dir.Scale(t.td.Radius)
	}
	if at := t.enemyPlace(p); at != (mathx.Vec3{}) {
		return at
	}
	return t.td.Cells[0].Scale(t.td.Radius)
}

// wayTo is the body that one sent off now into another would hit first, as the sim will have it
// (sim.World.foresee): all of them go on along their orbits.
func (p *Player) wayTo(from, to protocol.BodyID, at mathx.Vec3) protocol.BodyID {
	a, b := p.body(from), p.body(to)
	if a == nil || b == nil {
		return 0
	}
	type mover struct {
		ways.Circle
		parent int
		pos    mathx.Vec3
	}
	sun, bodies := false, make([]mover, len(p.bodies))
	for i := range p.bodies {
		x := &p.bodies[i]
		m, pos, vel := &bodies[i], x.Pos, x.Vel
		m.parent = -1
		if x.Parent != 0 {
			m.parent = slices.IndexFunc(p.bodies, func(y protocol.BodyState) bool { return y.ID == x.Parent })
		}
		if m.parent >= 0 {
			pos, vel = pos.Sub(p.bodies[m.parent].Pos), vel.Sub(p.bodies[m.parent].Vel)
		} else if vel != (mathx.Vec3{}) {
			sun = true
		}
		m.Circle = ways.NewCircle(pos, vel)
	}
	var place func(i int, sec, own float64, deep int) mathx.Vec3
	place = func(i int, sec, own float64, deep int) mathx.Vec3 {
		pos, _ := bodies[i].In(own)
		if k := bodies[i].parent; k >= 0 && deep < len(bodies) {
			pos = pos.Add(place(k, sec, sec, deep+1))
		}
		return pos
	}
	ia := slices.IndexFunc(p.bodies, func(y protocol.BodyState) bool { return y.ID == from })
	ib := slices.IndexFunc(p.bodies, func(y protocol.BodyState) bool { return y.ID == to })
	r := ways.NewRam(p.tick+1, second, a.Pos, b.Pos, at, a.Radius+b.Radius, sun)
	for t := p.tick + 1; t <= r.End; t += wayStep {
		sec := float64(t-p.tick) / second
		own := sec
		if a.Parent != 0 {
			own = ways.Ease(sec)
		}
		pos := r.At(place(ia, sec, own, 0), place(ib, sec, sec, 0), r.Done(float64(t)))
		for i := range p.bodies {
			x := &p.bodies[i]
			if i != ia && i != ib && !x.Gone(t) && !x.Moving() && pos.Dist(place(i, sec, sec, 0)) < a.Radius+x.Radius+wayRoom {
				return x.ID
			}
		}
	}
	return to
}

// ---------------------------------------------------------------- getting away

// atRisk reports whether the AI gets ready to leave its planet: an enemy is at work on engines
// somewhere, or something is coming. An easy one stays where it is.
func (p *Player) atRisk() bool {
	return p.rams && !p.skill.stays && (p.hitAt != 0 || p.enemyEngines > 0)
}

// refuge is the planet to go to, nil if there is none: where it has most, and the enemy least.
func (p *Player) refuge() *outpost {
	var best *outpost
	most := 0
	for i := range p.others {
		o := &p.others[i]
		if o.closed || len(o.td.Cells) == 0 || o.engineOn(p.foe) != nil || o.doom.engines > 0 {
			continue
		}
		score := min(o.landSpots(), 10) + 20*min(o.fabs, 2)
		for _, s := range o.structs {
			if p.foe(s.owner) {
				score -= 20
			} else if s.def == defs.Teleporter && s.owner == p.id {
				score += 100
			} else {
				score += 5
			}
		}
		if p.ruled(o) {
			score -= 5000
		}
		if best == nil || score > most {
			best, most = o, score
		}
	}
	return best
}

// wantTransport reports whether the launcher is to make one for the commander.
func (p *Player) wantTransport() bool {
	return p.atRisk() && !p.skill.walks && p.mine[defs.OrbitalTransport] == 0 && p.refuge() != nil
}

// flee has the commander leave a planet that is about to be destroyed, when it is time. The army
// goes after him once he is there (crossings).
func (p *Player) flee(cmds []protocol.Command) []protocol.Command {
	if !p.atRisk() || p.hitAt == 0 {
		return cmds
	}
	o := p.refuge()
	if o == nil {
		return cmds
	}
	left := float64(max(p.hitAt, p.tick)-p.tick) / second
	goes := func(c ...protocol.Command) []protocol.Command {
		p.builders = slices.DeleteFunc(p.builders, func(u protocol.UnitState) bool { return u.ID == p.commander })
		p.leaving = true
		return append(cmds, c...)
	}
	near, far, ok := p.pair(o)
	if ok && !p.energyStalled() && (p.ferryman == 0 || left > fleeLast) {
		if walk := float64(1.5*dist(p.kingPos, near.pos)) / fleeWalk; left > fleeGate+walk {
			return cmds
		}
		o.army.useAt = p.tick
		return goes(append(p.link(near, far), protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: []protocol.EntityID{p.commander},
			Body: o.td.Body, Pos: o.musterAt(far, far.pos)})...)
	}
	if left > fleeShip || p.ferryman == 0 {
		return cmds
	}
	at, ok := p.beachSite(o)
	if !ok {
		return cmds
	}
	ship := []protocol.EntityID{p.ferryman}
	return goes(protocol.Command{Player: p.id, Kind: protocol.CmdLoad, Units: ship, Target: p.commander},
		protocol.Command{Player: p.id, Kind: protocol.CmdTransfer, Units: ship, Body: o.td.Body, Pos: at.Scale(o.td.Radius), Append: true})
}

// moveOut makes the planet where the AI's commander is now its home, if he has left the old one.
func (p *Player) moveOut(s *protocol.Snapshot) {
	if !p.started {
		return
	}
	on := protocol.BodyID(0)
	for i := range s.Units {
		u := &s.Units[i]
		if u.Def != defs.Commander || u.Owner != p.id {
			continue
		}
		if u.Body == p.td.Body {
			return
		}
		if on == 0 && p.outpost(u.Body) != nil {
			on = u.Body
		}
	}
	if on != 0 {
		p.rehome(on)
	}
}

// rehome makes body b the AI's home. What it knew of the planets and its enemies stays; all
// that it had planned at its old home doesn't, and that is another planet now.
func (p *Player) rehome(b protocol.BodyID) {
	q := New(p.id, p.outpost(b).td)
	q.policy, q.style, q.skill, q.locked, q.firstAttack = p.policy, p.style, p.skill, p.locked, p.firstAttack
	q.tick, q.looksAt, q.rests, q.bodies, q.later = p.tick, p.looksAt, p.rests, p.bodies, p.later
	q.starts, q.startsOn, q.guessed = p.starts, p.startsOn, true
	q.teams, q.alarm, q.raided, q.pushes = p.teams, p.alarm, p.raided, p.pushes
	for _, o := range p.others {
		if o.td.Body != b {
			q.others = append(q.others, o)
		}
	}
	q.rams = true
	if old := p.body(p.td.Body); old == nil || old.Ends == 0 {
		q.AddTerrain(p.td)
	}
	for _, r := range p.rivals {
		n := rival{id: r.id, alive: r.alive, abroad: r.abroad, there: r.there, thereAt: r.thereAt}
		switch {
		case r.abroad == b:
			n.abroad, n.there, n.thereAt = 0, mathx.Vec3{}, 0
			if r.there != (mathx.Vec3{}) {
				n.cmdr, n.known, n.spot = contact{def: defs.Commander, pos: r.there, layer: protocol.LayerLand, owner: r.id}, true, r.there
			}
		case r.abroad == 0:
			n.abroad, n.there, n.thereAt = p.td.Body, r.spot, p.tick
		}
		q.rivals = append(q.rivals, n)
	}
	*p = *q
}
