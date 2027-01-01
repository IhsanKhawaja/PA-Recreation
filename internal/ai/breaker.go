package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The end of a planet (Worldbreaker). It costs 60,000 metal and three minutes
// in which everybody sees it, so the AI keeps it for a match that has no other
// end: late, with a big economy, and only for a planet where an enemy commander or
// his base is dug in while its own commander is somewhere else. A unit cannon at home
// throws a crew there, as far from the enemy as it gets: advanced fabricators,
// who build it where they land, and a few to guard them.
//
// The answer to an enemy's: everything that can shoot goes for it at once, and
// waits for nobody (waveTarget, launchWave, march, strikeCandidates, quarry).
const (
	breakAfter  = 20 * 1200 // never before this tick (20 minutes)
	breakIncome = 130.0     // metal per second to spend before it starts one
	breakLate   = 30 * 1200 // from this tick on less will do (30 minutes)
	breakLeast  = 80.0
	breakGoOn   = 60.0     // and to go on with one
	breakWorth  = 6000.0   // metal in enemy structures that is a base, where no commander was seen
	breakCrew   = 4        // advanced fabricators in a load
	breakGuard  = 8        // and those who guard them
	breakTrip   = 2 * 1200 // after this long a crew has landed (ticks)
	landAgain   = 4 * 1200 // one more lander to a planet this often (ticks)
)

// doom is what the AI knows about breaking the planet of an outpost.
type doom struct {
	ally   bool       // somebody of its own team is there: rebuilt by every observe
	crew   int        // its advanced fabricators there: likewise
	crewAt mathx.Vec3 // where one of them is
}

// landersFor is how many landers the AI sends to one body in all. In a long match it
// doesn't leave it at maxLanders, or a planet that shot those down would be the enemy's
// for good.
func (p *Player) landersFor() int {
	if p.tick < longMatch {
		return maxLanders
	}
	return maxLanders + 1 + int((p.tick-longMatch)/landAgain)
}

// clear is how far dir on o is from the closest enemy structure there, seen or remembered.
func (p *Player) clear(o *outpost, dir mathx.Vec3) float64 {
	least := math.Pi
	for _, s := range o.structs {
		if p.foe(s.owner) {
			least = min(least, s.dir.AngleTo(dir))
		}
	}
	return min(float64(least*o.td.Radius), p.kingClear(o, dir))
}

// noteDoom takes in unit u on another body, after observeOther has.
func (p *Player) noteDoom(o *outpost, u *protocol.UnitState, d *defs.Def) {
	switch {
	case u.Owner == p.id:
		if (buildsBreaker(d) || buildsEngines(d)) && u.Built >= 1 {
			o.doom.crew++
			o.doom.crewAt = u.Pos
		}
	case u.Owner != 0 && !p.foe(u.Owner):
		o.doom.ally = true
	case u.Def == defs.Commander:
		r := p.rival(u.Owner)
		r.known, r.abroad, r.there, r.thereAt, r.guess = false, o.td.Body, u.Pos, p.tick, false
	}
}

// dropGone forgets the bodies that have broken apart, or are about to: nothing goes there
// any more.
func (p *Player) dropGone(s *protocol.Snapshot) {
	p.others = slices.DeleteFunc(p.others, func(o outpost) bool {
		return slices.ContainsFunc(s.Bodies, func(b protocol.BodyState) bool { return b.ID == o.td.Body && b.Ends != 0 })
	})
}

// buildsBreaker reports whether d builds the Worldbreaker.
func buildsBreaker(d *defs.Def) bool {
	return d != nil && d.Speed > 0 && slices.Contains(d.Builds, defs.PlanetBreaker)
}

// breaker is the enemy Worldbreaker or engine on the AI's own body, finished or not, that its
// army has to stop. Everybody sees those.
func (p *Player) breaker() (contact, bool) {
	for _, e := range p.enemies {
		if deadly(e.def) {
			return e, true
		}
	}
	return contact{}, false
}

// mustStop reports whether there is one that can be reached on foot: then no wave waits.
func (p *Player) mustStop() bool {
	b, ok := p.breaker()
	return ok && p.onFoot(b.pos)
}

// breakerOn is the Worldbreaker on o whose owner is one whose says it.
func (o *outpost) breakerOn(whose func(protocol.PlayerID) bool) *structure {
	for i := range o.structs {
		if s := &o.structs[i]; s.def == defs.PlanetBreaker && whose(s.owner) {
			return s
		}
	}
	return nil
}

func (p *Player) own(id protocol.PlayerID) bool { return id == p.id }

// doomed is the outpost whose planet the AI wants to break apart, nil if none: an enemy
// commander was seen there, or a base stands there, and the AI has no idea of a
// commander to walk to at home.
func (p *Player) doomed() *outpost {
	for i := range p.others { // one that is begun is finished
		if o := &p.others[i]; o.breakerOn(p.own) != nil {
			return o
		}
	}
	if p.anvil() != nil { // one way is enough, and this one takes no landing on his planet
		return nil
	}
	need := breakIncome
	if p.tick >= breakLate {
		need = breakLeast
	}
	if p.skill.stays || p.barred(defs.PlanetBreaker) || p.barred(defs.UnitCannon) || p.tick < breakAfter || p.haveEnemy || p.budget() < need { // an easy one leaves the planet to its enemy
		return nil
	}
	var best *outpost
	most := 0.0
	for i := range p.others {
		o := &p.others[i]
		if o.doom.ally {
			continue
		}
		worth := 0.0
		for _, s := range o.structs {
			if p.foe(s.owner) {
				worth += defs.Get(s.def).Cost.Metal
			}
		}
		if p.ruled(o) { // and he was seen nowhere else since (noteDoom)
			worth += nukePrize
		}
		if worth >= breakWorth && worth > most {
			best, most = o, worth
		}
	}
	return best
}

// wantThrower reports whether the AI needs a unit cannon for a crew.
func (p *Player) wantThrower() bool {
	o := p.crewFor()
	return o != nil && o.doom.crew == 0 && o.breakerOn(p.own) == nil && p.count(defs.UnitCannon) < 1 && p.threats().atBase == 0
}

// breakWorld loads the unit cannon with a crew and throws it once it is complete. It comes
// before build and produce, for which a unit cannon is no factory.
func (p *Player) breakWorld(cmds []protocol.Command) []protocol.Command {
	p.throwers = p.throwers[:0]
	p.factories = slices.DeleteFunc(p.factories, func(f protocol.UnitState) bool {
		is := defs.Get(f.Def).Holds > 0
		if is {
			p.throwers = append(p.throwers, f)
		}
		return is
	})
	if len(p.throwers) == 0 {
		return cmds
	}
	c := &p.throwers[0]
	order := protocol.Command{Player: p.id, Units: []protocol.EntityID{c.ID}, Body: p.td.Body}
	o := p.crewFor()
	crew, guard := breakCrew, breakGuard
	if o != nil && p.anvil() == o { // nobody is there: fewer will do, and sooner
		crew, guard = min(smashCrew*p.mover(o.td.Body).needs, smashMost), smashGuard
	}
	switch aimed := c.Rally != (mathx.Vec3{}); {
	case aimed && c.Held == 0: // that was the last of them
		order.Kind, p.thrownAt = protocol.CmdSetRally, p.tick
		return append(cmds, order)
	case aimed || o == nil:
	case c.Held >= crew+guard:
		if at, ok := p.dropSite(o); ok {
			order.Kind, order.Body, order.Pos = protocol.CmdSetRally, o.td.Body, at
			cmds = append(cmds, order)
		}
	case c.Held == 0 && len(c.Queue) == 0 && o.doom.crew == 0 && !p.energyStalled() && (p.thrownAt == 0 || p.tick >= p.thrownAt+breakTrip):
		order.Kind, order.Append = protocol.CmdQueueUnit, true
		order.Def, order.Count = defs.BotAssault, guard
		cmds = append(cmds, order)
		order.Def, order.Count = defs.AdvBotFabricator, crew
		cmds = append(cmds, order)
	}
	return cmds
}

// breaking reports whether the AI is at work on a Worldbreaker or its crew, and nobody is at
// its base: the armies at home have nothing to do meanwhile, so the metal goes there first
// (updateHold).
func (p *Player) breaking() bool {
	at := len(p.throwers) > 0 && len(p.throwers[0].Queue) > 0
	for i := range p.others {
		b := p.others[i].breakerOn(p.own)
		at = at || b != nil && b.built < 1
	}
	at = at || slices.ContainsFunc(p.engines, func(e engine) bool { return e.owner == p.id && e.built < 1 })
	return at && p.threats().atBase == 0
}

// dropSite is where the crew lands on o: on open ground, as far from what the enemy has
// there as it gets.
func (p *Player) dropSite(o *outpost) (mathx.Vec3, bool) {
	best, most := -1, 0.0
	bad := func(c int32) bool { return o.td.Water[c] || o.td.Cliff != nil && o.td.Cliff[c] }
	for i, c := range o.td.Cells {
		if bad(int32(i)) || slices.ContainsFunc(o.td.Neighbors[i], bad) {
			continue
		}
		if d := p.clear(o, c); d > most {
			best, most = i, d
		}
	}
	if best < 0 {
		return mathx.Vec3{}, false
	}
	return o.td.Cells[best].Scale(o.td.Radius), true
}

// breakGuardAt is where the AI's troops on o stand guard: at the titan, or with the crew
// that is to build it. When more than those who came with it are there, they attack as
// always.
func (p *Player) breakGuardAt(o *outpost) (mathx.Vec3, bool) {
	if len(o.army.troops) > 2*breakGuard {
		return mathx.Vec3{}, false
	}
	if b := o.breakerOn(p.own); b != nil {
		return b.dir.Scale(o.td.Radius), true
	}
	if e := p.engineOn(o.td.Body, p.own); e != nil {
		return e.pos, true
	}
	return o.doom.crewAt, o.doom.crew > 0 && p.crewFor() == o
}

// breakerJob is what idle builder b on o does for a Worldbreaker there, if anything.
func (p *Player) breakerJob(o *outpost, b *protocol.UnitState) (protocol.Command, bool) {
	cmd := protocol.Command{Player: p.id, Units: []protocol.EntityID{b.ID}, Body: o.td.Body}
	if s := o.breakerOn(p.own); s != nil {
		cmd.Kind, cmd.Target = protocol.CmdAssist, s.id
		return cmd, s.built < 1 && p.budget() >= breakGoOn
	}
	if p.doomed() == o && p.homeClear() { // the way for the army first: a crew alone doesn't last
		for _, g := range p.gates {
			if g.body == o.td.Body && !g.built {
				cmd.Kind, cmd.Target = protocol.CmdAssist, g.id
				return cmd, true
			}
		}
		if buildsGates(b.Def) && p.wantGate(o) {
			return cmd, false // expand has it built
		}
	}
	if !buildsBreaker(defs.Get(b.Def)) || p.doomed() != o ||
		slices.ContainsFunc(o.reserved, func(r reservation) bool { return r.def == defs.PlanetBreaker }) {
		return cmd, false
	}
	v := p.view(o, b.Pos.Norm())
	v.near = slices.DeleteFunc(v.cellsNear(b.Pos.Norm(), gateSpread), func(c int32) bool {
		return math.IsInf(v.walk[c], 1) || p.guarded(o, o.td.Cells[c], true)
	})
	dir, ok := v.baseSite(defs.PlanetBreaker)
	if !ok {
		return cmd, false
	}
	o.reserved = append(o.reserved, reservation{defs.PlanetBreaker, dir, p.tick + reserveTicks})
	cmd.Kind, cmd.Pos, cmd.Def = protocol.CmdBuild, dir.Scale(o.td.Radius), defs.PlanetBreaker
	return cmd, true
}

// enemyBreaker is where the enemy's Worldbreaker on o stands, or an engine of his.
func (p *Player) enemyBreaker(o *outpost) (mathx.Vec3, bool) {
	if s := o.breakerOn(p.foe); s != nil {
		return s.dir.Scale(o.td.Radius), true
	}
	if e := p.enemyEngine(o.td.Body); e != nil {
		return e.pos, true
	}
	return mathx.Vec3{}, false
}
