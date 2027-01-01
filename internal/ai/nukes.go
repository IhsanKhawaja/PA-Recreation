package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Nuclear missiles (AI-8). A silo and its missile cost 44,400 metal, so they
// come last, once the economy is the advanced one. The silo makes an ICBM, or an
// IPBM when the best target is on another planet. The AI launches at an enemy
// commander it has seen lately, or else at the most metal it knows of in one
// blast, never where its own would suffer much, nor where the missile would fly
// past a battery it knows of. Before a launch it sends a scout for a fresh look.
//
// The defence: once it knows of an enemy silo, or a missile has been launched
// at anybody but by itself, it builds an Aegis Battery at the base, and an
// advanced factory for that sooner than it would have.
const (
	siloIncome  = 180.0     // metal per second to spend before a silo
	siloAfter   = 10 * 1200 // and never before this tick, however rich the start (10 minutes)
	nukeFull    = 132.0     // what stands this close to where it lands is gone
	nukeFriend  = 187.0     // and own things this close count as lost
	nukeOwn     = 242.0     // the AI's commander has to be this far away
	nukeWorth   = 9000.0    // metal a launch has to take
	nukePrize   = 60000.0   // an enemy commander, in sight or seen within nukeFresh
	nukeStale   = 12000.0   // ... or where it was last seen
	nukeAbroad  = 30000.0   // ... on another planet, where his death may end the match
	nukeFresh   = 15 * 20   // ticks
	nukeWait    = 60 * 20   // a ready missile waits this long for a fresh look at a commander (ticks)
	batteryArc  = 300.0     // how far a battery reaches (defs: Intercept)
	alarmIncome = 60.0      // metal per second for an advanced factory when there is a silo to defend against
	moreShots   = 150.0     // ... and for the second and third interceptor
)

// watchSky notes enemy silos and missiles, after observe's unit pass.
func (p *Player) watchSky(s *protocol.Snapshot) {
	p.batteries = p.batteries[:0]
	for _, k := range p.known {
		switch k.def {
		case defs.NukeLauncher:
			p.alarm = true
		case defs.AntiNuke:
			p.batteries = append(p.batteries, k.pos)
		}
	}
	for i := range s.Projectiles {
		if q := &s.Projectiles[i]; q.Special && q.From == defs.NukeLauncher && p.foe(q.Owner) {
			p.alarm = true
		}
	}
	p.launchers = p.launchers[:0]
	for i := range p.factories {
		if f := &p.factories[i]; defs.Get(f.Def).Magazine > 0 {
			p.launchers = append(p.launchers, *f)
		}
	}
	p.factories = slices.DeleteFunc(p.factories, func(f protocol.UnitState) bool { return defs.Get(f.Def).Magazine > 0 })
	if !slices.ContainsFunc(p.launchers, func(l protocol.UnitState) bool { return l.Def == defs.NukeLauncher && l.Ammo > 0 }) {
		p.readyAt = 0
	} else if p.readyAt == 0 {
		p.readyAt = p.tick
	}
}

// arsenal is what an advanced builder adds for missiles, "" if nothing.
func (p *Player) arsenal() protocol.DefID {
	switch {
	case p.alarm && p.count(defs.AntiNuke) < 1:
		return defs.AntiNuke
	case p.wantThrower(): // breaker.go
		return defs.UnitCannon
	case p.count(defs.NukeLauncher) < 1 && p.tick >= siloAfter && p.threats().atBase == 0 && p.budget() >= p.siloFrom() && !p.pushing():
		return defs.NukeLauncher
	}
	return ""
}

// strikeSpot is a place to launch at.
type strikeSpot struct {
	body  protocol.BodyID
	pos   mathx.Vec3
	worth float64
	fresh bool // an enemy commander seen just now stands there
}

// bestStrike is the best target for a missile from the silo at from: across for
// one on another body. ok is false if nothing is worth a missile.
func (p *Player) bestStrike(from mathx.Vec3, across bool) (best strikeSpot, ok bool) {
	try := func(body protocol.BodyID, marks []known, places int, own []known) { // the first places marks are places to aim at
		for _, c := range marks[:places] {
			t := strikeSpot{body: body, pos: c.pos}
			for _, m := range marks {
				if dist(m.pos, c.pos) <= nukeFull {
					t.worth += m.worth
					t.fresh = t.fresh || m.worth == nukePrize
				}
			}
			if t.worth < nukeWorth || t.worth <= best.worth {
				continue
			}
			loss := 0.0
			for _, m := range own {
				if m.def == defs.Commander && dist(m.pos, c.pos) <= nukeOwn {
					loss += nukePrize
				} else if dist(m.pos, c.pos) <= nukeFriend {
					loss += m.worth
				}
			}
			if t.worth -= float64(2 * loss); t.worth >= nukeWorth && t.worth > best.worth && (across || !p.guardedSky(from, c.pos)) {
				best, ok = t, true
			}
		}
	}
	if across {
		for i := range p.others {
			o := &p.others[i]
			if o.closed { // no missile can be sent to a body that moves, and the others go without one
				continue
			}
			var marks, own []known
			for _, s := range o.structs {
				k := known{def: s.def, pos: s.dir.Scale(o.td.Radius), worth: defs.Get(s.def).Cost.Metal}
				if p.foe(s.owner) {
					if s.def == defs.PlanetEngine { // before it is the end of one of its own planets
						k.worth = engineWorth
					}
					marks = append(marks, k)
				} else if s.owner != 0 {
					own = append(own, k)
				}
			}
			for _, f := range o.army.foes {
				w := defs.Get(f.def).Cost.Metal
				if f.def == defs.Commander {
					w = nukePrize
				}
				marks = append(marks, known{def: f.def, pos: f.pos, worth: w})
			}
			for r := range p.kingsOn(o) {
				if r.there != (mathx.Vec3{}) && !slices.ContainsFunc(o.army.foes, func(f contact) bool { return f.def == defs.Commander && f.owner == r.id }) {
					marks = append(marks, known{def: defs.Commander, pos: r.there, worth: nukeAbroad})
				}
			}
			for _, s := range o.army.troops {
				own = append(own, known{def: s.def, pos: s.pos, worth: defs.Get(s.def).Cost.Metal})
			}
			for _, b := range o.builders {
				own = append(own, known{def: b.Def, pos: b.Pos, worth: defs.Get(b.Def).Cost.Metal})
			}
			try(o.td.Body, marks, len(marks), own)
		}
		return best, ok
	}
	marks := slices.Clone(p.known)
	for _, r := range p.rivals {
		if r.alive && r.spot != (mathx.Vec3{}) {
			w := nukeStale
			if r.seenAt > 0 && p.tick <= r.seenAt+nukeFresh {
				w = nukePrize
			}
			marks = append(marks, known{def: defs.Commander, pos: r.spot, worth: w})
		}
	}
	places := len(marks)
	for _, e := range p.enemies { // units in sight count, but nobody launches at them alone
		if !e.structure && e.def != defs.Commander && e.layer != protocol.LayerOrbital && e.layer != protocol.LayerAir {
			marks = append(marks, known{def: e.def, pos: e.pos, worth: defs.Get(e.def).Cost.Metal / 2})
		}
	}
	own := []known{{def: defs.Commander, pos: p.base.Scale(p.td.Radius)}}
	own = append(own, p.friends...)
	for _, s := range p.structs {
		if s.owner != 0 && !p.foe(s.owner) {
			own = append(own, known{def: s.def, pos: s.dir.Scale(p.td.Radius), worth: defs.Get(s.def).Cost.Metal})
		}
	}
	for i := range p.army {
		if s := &p.army[i]; s.layer != protocol.LayerOrbital {
			own = append(own, known{def: s.def, pos: s.pos, worth: defs.Get(s.def).Cost.Metal})
		}
	}
	own = append(own, known{def: defs.Commander, pos: p.kingPos})
	try(p.td.Body, marks, places, own)
	return best, ok
}

// guardedSky reports whether a missile from one place to the other passes a
// battery the AI knows of.
func (p *Player) guardedSky(from, to mathx.Vec3) bool {
	return slices.ContainsFunc(p.batteries, func(b mathx.Vec3) bool {
		return float64(arcDistance(b.Norm(), from.Norm(), to.Norm())*p.td.Radius) <= batteryArc
	})
}

// missiles keeps the launchers loaded and launches.
func (p *Player) missiles(cmds []protocol.Command) []protocol.Command {
	for i := range p.launchers {
		l := &p.launchers[i]
		d := defs.Get(l.Def)
		if d.Special.Range > 0 && l.Ammo > 0 {
			across := defs.Get(l.Loaded) != nil && defs.Get(l.Loaded).Interplanetary
			if t, ok := p.bestStrike(l.Pos, across); ok && !p.quiet() && l.Orders == 0 && (across || t.fresh || p.tick >= p.readyAt+nukeWait) {
				cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{l.ID}, Body: t.body, Pos: t.pos})
			}
			continue
		}
		if len(l.Queue) > 0 || l.Ammo >= d.Magazine || p.hold {
			continue
		}
		item := d.Builds[0]
		if d.Special.Range > 0 {
			here, _ := p.bestStrike(l.Pos, false)
			if there, ok := p.bestStrike(l.Pos, true); ok && there.worth > here.worth {
				item = defs.NukeAcross
			}
		} else if l.Ammo > 0 && p.budget() < moreShots {
			continue
		}
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{l.ID}, Def: item, Count: 1, Append: true})
	}
	return cmds
}

// needsLook reports whether a missile is ready and waits for a look at an enemy
// commander.
func (p *Player) needsLook() bool { return p.readyAt > 0 }
