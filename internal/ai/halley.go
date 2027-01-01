package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Halleys, the engines that send a small body into a planet, which destroys both. Everything
// here is only for systems with a body that can move.
//
// Attack. Late in a match, with the metal for it, the AI chooses a body that moves with the
// engines it can pay for and where no enemy commander is (anvil), throws a crew there with a
// unit cannon, as it does for a Worldbreaker (breaker.go), who build the engines far from what
// the enemy has there, and guard them. Once all stand it launches at the planet with the most
// on it, enemy commanders first. Never at one that its own commander or an ally's is on, or
// where it would lose more than the enemy. An easy one never does.
//
// The last resort. A match that is still going on late with all the enemies on the AI's own
// planet is one that nobody wins there: then it does the same with that planet. Its commander
// leaves first (leave.go), and only when he is somewhere else does it launch.
//
// Defence. Everybody is told of an engine and where it is. On its own planet everything that
// can shoot goes for it at once, as for a Worldbreaker. On another one the AI lands a party and
// sends half its army after it, and laser satellites, and missiles find it by themselves (it is
// worth 40,000 metal). When that fails the commander leaves in time.
const (
	smashAfter   = 20 * 1200 // no engine before this tick, like the Worldbreaker ...
	smashQuick   = 15 * 1200 // ... and the best two levels from here on
	smashLate    = 30 * 1200 // from this tick on less metal will do, and the AI's own planet is a target
	smashIncome  = 110.0     // metal per second to spend before the first engine
	smashLeast   = 70.0      // ... late
	smashGoOn    = 50.0      // ... and to go on with one
	smashSoon    = 1000.0    // all engines have to be paid for in this many seconds ...
	smashMany    = 480.0     // ... and if it takes more than an asteroid does, or the match is over before they stand
	smashPatient = 1200.0    // ... late
	smashWorth   = 15000.0   // metal that a launch has to take from the enemies, beyond what it costs the AI
	smashOwn     = 1.5       // what it loses itself counts this many times
	smashCrew    = 3         // advanced fabricators in a load, for each engine ...
	smashMost    = 9         // ... but no more than that
	smashGuard   = 3         // and those who guard them
	smashAgain   = 5 * 1200  // where one of its engines was destroyed it builds no other for this long
	huntShare    = 0.5       // of the army at home goes for an engine on another planet
	huntSats     = 2         // laser satellites go for one from this many on
	leaveBefore  = 5 * 1200  // the commander leaves a planet that will run into another so long before, and nobody settles there any more
)

// engine is one Halley, whoever's.
type engine struct {
	id    protocol.EntityID
	body  protocol.BodyID
	owner protocol.PlayerID
	pos   mathx.Vec3
	built float64
}

// observeEngines takes in the bodies that can move and all engines.
func (p *Player) observeEngines(s *protocol.Snapshot) {
	p.bodies = s.Bodies // shared, and never written
	p.movers, p.engines, p.crashes = moversOf(s, p.movers[:0]), p.engines[:0], crashesOf(s, p.crashes[:0])
	if len(p.movers) == 0 {
		return
	}
	for i := range s.Units {
		if u := &s.Units[i]; u.Def == halley && !out(*s, u.Owner) {
			p.engines = append(p.engines, engine{u.ID, u.Body, u.Owner, u.Pos, u.Built})
		}
	}
	for _, e := range p.pushing {
		if !slices.ContainsFunc(p.engines, func(n engine) bool { return n.id == e.id }) {
			if i := slices.IndexFunc(p.lostOn, func(l lostEngine) bool { return l.body == e.body }); i >= 0 {
				p.lostOn[i].at = p.tick
			} else {
				p.lostOn = append(p.lostOn, lostEngine{e.body, p.tick})
			}
		}
	}
	p.pushing = p.pushing[:0]
	for _, e := range p.engines {
		if e.owner == p.id {
			p.pushing = append(p.pushing, e)
		}
	}
}

// lostEngine is when an engine of the AI's on a body was destroyed last.
type lostEngine struct {
	body protocol.BodyID
	at   uint64
}

// noteBodies keeps those bodies apart that aren't there yet: asteroids come out of the belt one
// after the other, and nobody can go to one before.
func (p *Player) noteBodies(s *protocol.Snapshot) {
	comes := func(b protocol.BodyID) bool {
		i := slices.IndexFunc(s.Bodies, func(c protocol.BodyState) bool { return c.ID == b })
		return i >= 0 && s.Tick < s.Bodies[i].Comes
	}
	for i := 0; i < len(p.later); i++ {
		if o := p.later[i]; !comes(o.td.Body) {
			p.later = slices.Delete(p.later, i, i+1)
			i--
			j, _ := slices.BinarySearchFunc(p.others, o.td.Body, func(o outpost, b protocol.BodyID) int { return int(o.td.Body) - int(b) })
			p.others = slices.Insert(p.others, j, o)
		}
	}
	p.others = slices.DeleteFunc(p.others, func(o outpost) bool {
		if comes(o.td.Body) {
			p.later = append(p.later, o)
			return true
		}
		return false
	})
}

// mover is the body b as one that can move, nil if it can't.
func (p *Player) mover(b protocol.BodyID) *mover {
	for i := range p.movers {
		if p.movers[i].body == b {
			return &p.movers[i]
		}
	}
	return nil
}

// flying reports whether b is on its way to another one.
func (p *Player) flying(b protocol.BodyID) bool {
	m := p.mover(b)
	return m != nil && m.to != 0
}

// ends reports whether b is about to be destroyed: it is under way, or something to it, or its
// orbit leads it into another planet before long.
func (p *Player) ends(b protocol.BodyID) bool {
	at := p.crashAt(b)
	return at != 0 && p.tick+leaveBefore >= at || slices.ContainsFunc(p.movers, func(m mover) bool { return m.to != 0 && (m.body == b || m.to == b) })
}

// lasting reports whether no body of this system can ever move out of its orbit or run into
// another: then there is nothing to do here.
func (p *Player) lasting() bool { return len(p.movers) == 0 && len(p.crashes) == 0 }

// crash is two planets on orbits that lead into each other. Everybody knows when from the start.
type crash struct {
	a, b protocol.BodyID
	at   uint64
}

// crashAt is the tick at which b runs into another planet, 0 = never.
func (p *Player) crashAt(b protocol.BodyID) uint64 {
	for _, c := range p.crashes {
		if c.a == b || c.b == b {
			return c.at
		}
	}
	return 0
}

// deadly reports whether def ends a planet.
func deadly(def protocol.DefID) bool { return def == defs.PlanetBreaker || def == halley }

// engineOn is an engine on b whose owner is one whose says it, nil if there is none.
func (p *Player) engineOn(b protocol.BodyID, whose func(protocol.PlayerID) bool) *engine {
	for i := range p.engines {
		if e := &p.engines[i]; e.body == b && whose(e.owner) {
			return e
		}
	}
	return nil
}

// ownEngines counts the AI's engines on b, and how many of them are finished.
func (p *Player) ownEngines(b protocol.BodyID) (all, ready int) {
	for _, e := range p.engines {
		if e.body == b && e.owner == p.id {
			all++
			if e.built >= 1 {
				ready++
			}
		}
	}
	return all, ready
}

// smashFrom is the tick from which the AI builds engines.
func (p *Player) smashFrom() uint64 {
	from := int64(smashAfter)
	if p.skill.looks < skills[Hard].looks {
		from = smashQuick
	}
	return uint64(from + p.how().smash)
}

// anvil is the body that the AI sends into another one, nil if it doesn't think of it: one
// where it has an engine already, or else the cheapest that fits.
func (p *Player) anvil() *outpost {
	if p.anvilAt == p.tick {
		return p.outpost(p.anvilOn)
	}
	p.anvilAt, p.anvilOn = p.tick, 0
	if o := p.findAnvil(); o != nil {
		p.anvilOn = o.td.Body
		return o
	}
	return nil
}

func (p *Player) findAnvil() *outpost {
	if p.skill.stays || p.simple() || len(p.movers) == 0 || p.barred(halley) || p.homeGone {
		return nil
	}
	for i := range p.others { // what is begun is finished
		if o := &p.others[i]; p.engineOn(o.td.Body, p.own) != nil && !p.flying(o.td.Body) {
			return o
		}
	}
	need, patience := smashIncome, smashSoon
	if p.tick >= smashLate {
		need, patience = smashLeast, smashPatient
	}
	if p.barred(defs.UnitCannon) || p.tick < p.smashFrom() || p.budget() < need || p.threats().atBase > 0 || p.ends(p.td.Body) {
		return nil
	}
	var best *outpost
	least := 0.0
	for _, m := range p.movers {
		o := p.outpost(m.body)
		if o == nil || m.to != 0 || p.ends(m.body) || p.ruled(o) || o.doom.ally || p.enemyEngine(m.body) != nil || len(o.army.foes) > 0 && o.doom.crew == 0 ||
			slices.ContainsFunc(p.lostOn, func(l lostEngine) bool { return l.body == m.body && p.tick < l.at+smashAgain }) {
			continue
		}
		cost := float64(float64(m.needs) * defs.Get(halley).Cost.Metal)
		soon := patience
		if m.needs > planetspec.AsteroidEngines && p.tick < smashLate {
			soon = smashMany
		}
		if cost > float64(soon*p.budget()) {
			continue
		}
		for _, s := range o.structs {
			if p.foe(s.owner) {
				cost += float64(2 * defs.Get(s.def).Cost.Metal)
			}
		}
		if _, ok := p.aimFrom(m.body); ok && (best == nil || cost < least) {
			best, least = o, cost
		}
	}
	return best
}

// aimFrom is the best planet to send body from into, if there is one that is worth it.
func (p *Player) aimFrom(from protocol.BodyID) (protocol.BodyID, bool) {
	best, most := protocol.BodyID(0), smashWorth
	for i := range p.others {
		o := &p.others[i]
		if o.td.Body == from || p.ends(o.td.Body) || o.doom.ally || slices.Contains(p.allyKings, o.td.Body) {
			continue
		}
		v := 0.0
		for _, s := range o.structs {
			if w := defs.Get(s.def).Cost.Metal; p.foe(s.owner) {
				v += w
			} else {
				v -= float64(smashOwn * w)
			}
		}
		for range p.kingsOn(o) {
			v += nukePrize
		}
		if v > most {
			best, most = o.td.Body, v
		}
	}
	if best == 0 && p.stalemate() && !p.ends(p.td.Body) && p.refuge(p.td.Body) != nil {
		best = p.td.Body
	}
	return best, best != 0
}

// stalemate reports whether it is late and every enemy that is left is on the AI's own planet,
// and no friend: then that planet may go too.
func (p *Player) stalemate() bool {
	if p.tick < smashLate || p.homeGone || slices.Contains(p.allyKings, p.td.Body) {
		return false
	}
	some := false
	for i := range p.rivals {
		if r := &p.rivals[i]; r.alive {
			if r.abroad != 0 {
				return false
			}
			some = true
		}
	}
	return some
}

// lastResort reports whether the AI's engines are ready and its own planet is what they are
// for: its commander has to leave.
func (p *Player) lastResort() bool {
	o := p.anvil()
	if o == nil {
		return false
	}
	_, ready := p.ownEngines(o.td.Body)
	if ready < p.mover(o.td.Body).needs {
		return false
	}
	to, ok := p.aimFrom(o.td.Body)
	return ok && to == p.td.Body
}

// smash launches the body whose engines are ready, once nobody of the AI's side who matters is
// where it happens.
func (p *Player) smash(cmds []protocol.Command) []protocol.Command {
	for _, m := range p.movers { // something got in its way: not with somebody who matters there
		if m.by == p.id && p.kingOf(m.to) {
			c := protocol.Command{Player: p.id, Kind: protocol.CmdStop}
			for _, e := range p.engines {
				if e.body == m.body && e.owner == p.id {
					c.Units = append(c.Units, e.id)
				}
			}
			cmds = append(cmds, c)
		}
	}
	o := p.anvil()
	if o == nil {
		return cmds
	}
	all, ready := p.ownEngines(o.td.Body)
	if m := p.mover(o.td.Body); ready < m.needs || all == 0 || slices.Contains(p.allyKings, o.td.Body) {
		return cmds
	}
	to, ok := p.aimFrom(o.td.Body)
	if !ok || p.kingOf(to) || p.kingOf(o.td.Body) {
		return cmds
	}
	if c, ok := p.launchBody(o.td.Body, to); ok {
		return append(cmds, c)
	}
	return cmds // when the planets stand better
}

// kingOf reports whether a commander of the AI's side is on b.
func (p *Player) kingOf(b protocol.BodyID) bool {
	return slices.Contains(p.allyKings, b) || slices.ContainsFunc(p.kings, func(k king) bool { return k.on == b })
}

// engineJob is what idle builder b on o does for engines there, if anything.
func (p *Player) engineJob(o *outpost, b *protocol.UnitState) (protocol.Command, bool) {
	cmd := protocol.Command{Player: p.id, Units: []protocol.EntityID{b.ID}, Body: o.td.Body}
	if p.anvil() != o {
		return cmd, false
	}
	all, _ := p.ownEngines(o.td.Body)
	for _, e := range p.engines {
		if e.body == o.td.Body && e.owner == p.id && e.built < 1 {
			cmd.Kind, cmd.Target = protocol.CmdAssist, e.id
			return cmd, p.budget() >= smashGoOn
		}
	}
	if !buildsEngines(defs.Get(b.Def)) || all >= p.mover(o.td.Body).needs ||
		slices.ContainsFunc(o.reserved, func(r reservation) bool { return r.def == halley }) {
		return cmd, false
	}
	v := p.view(o, b.Pos.Norm())
	v.near = slices.DeleteFunc(v.cellsNear(b.Pos.Norm(), gateSpread), func(c int32) bool {
		return math.IsInf(v.walk[c], 1) || p.guarded(o, o.td.Cells[c], true)
	})
	dir, ok := v.baseSite(halley)
	if !ok {
		return cmd, false
	}
	o.reserved = append(o.reserved, reservation{halley, dir, p.tick + reserveTicks})
	cmd.Kind, cmd.Pos, cmd.Def = protocol.CmdBuild, dir.Scale(o.td.Radius), halley
	return cmd, true
}

// buildsEngines reports whether d builds Halleys.
func buildsEngines(d *defs.Def) bool {
	return d != nil && d.Speed > 0 && slices.Contains(d.Builds, halley)
}

// recallLoaders takes an advanced fabricator off a silo or its missile, when the crew for an
// engine needs one: those keep it busy for minutes.
func (p *Player) recallLoaders(s *protocol.Snapshot) {
	o := p.anvil()
	if o == nil || o.doom.crew > 0 || !p.wantThrower() && !slices.ContainsFunc(p.throwers, func(t protocol.UnitState) bool { return len(t.Queue) > 0 && p.workers(t.ID) == 0 }) ||
		slices.ContainsFunc(p.builders, func(b protocol.UnitState) bool { return buildsEngines(defs.Get(b.Def)) }) {
		return
	}
	for i := range s.Units {
		u := &s.Units[i]
		if at := u.Building; u.Owner == p.id && u.Body == p.td.Body && at != 0 && buildsEngines(defs.Get(u.Def)) &&
			slices.ContainsFunc(p.structs, func(s structure) bool { return s.id == at && s.def == defs.NukeLauncher }) {
			delete(p.helping, u.ID)
			p.builders = append(p.builders, *u)
			return
		}
	}
}

// crewFor is the outpost that the unit cannon's next crew goes to.
func (p *Player) crewFor() *outpost {
	if o := p.anvil(); o != nil {
		if all, ready := p.ownEngines(o.td.Body); all >= p.mover(o.td.Body).needs && ready == all {
			return nil
		}
		return o
	}
	return p.doomed()
}

// enemyEngine is an enemy's engine on b.
func (p *Player) enemyEngine(b protocol.BodyID) *engine { return p.engineOn(b, p.foe) }

// hunted is the body with an enemy's engine on it that the AI sends somebody to: one that isn't
// its own planet and that isn't under way, the one with the most engines.
func (p *Player) hunted() *outpost {
	if p.skill.stays {
		return nil
	}
	var best *outpost
	most := 0.0
	for i := range p.others {
		o := &p.others[i]
		if p.flying(o.td.Body) {
			continue
		}
		v := 0.0
		for _, e := range p.engines {
			if e.body == o.td.Body && p.foe(e.owner) {
				v += 0.1 + e.built
			}
		}
		if v > most {
			best, most = o, v
		}
	}
	return best
}

// huntSky sends the laser satellites at home at an enemy's engine on another planet.
func (p *Player) huntSky(cmds []protocol.Command) []protocol.Command {
	o := p.hunted()
	if o == nil || p.enemyEngine(p.td.Body) != nil {
		return cmds
	}
	var ids []protocol.EntityID
	for i := range p.army {
		if s := &p.army[i]; s.role == roleStrike && defs.Get(s.def).CanTransfer {
			ids = append(ids, s.id)
		}
	}
	if len(ids) < huntSats {
		return cmds
	}
	at := p.enemyEngine(o.td.Body).pos
	for i := range p.army {
		if s := &p.army[i]; slices.Contains(ids, s.id) {
			s.orders = 1
		}
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdTransfer, Units: ids, Body: o.td.Body, Pos: at.Norm().Scale(o.td.Radius)})
}
