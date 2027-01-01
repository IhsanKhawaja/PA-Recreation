package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The bombers of a flyer (AI-11). They don't walk with the waves: once there are enough
// of them they fly together at what is worth the most and guarded the least against
// aircraft, one thing after the other, and go home for more of them when too many are
// down. The bigger the group, the more it dares; one that is big enough goes for the
// commander. Like the waves it knows only what its own side has seen.
const (
	wingFirst  = 3       // bombers in the first group
	wingMore   = 1       // ... more in each further one
	wingMost   = 10      // ... at most
	wingRest   = 15 * 20 // ticks at home before the next one
	wingKeep   = 0.5     // a group goes home when it is down to this share of its size
	wingOver   = 8.0     // seconds it is under fire over a target, about
	wingRisk   = 0.45    // the most of its health that may cost
	wingSlack  = 40.0    // anti-air reaches a group this far outside its range: it comes and goes
	wingKill   = 60.0    // seconds a group may take to kill a commander
	wingSearch = 90 * 20 // it goes home if it has found nothing for this long
	wingFar    = 700.0   // a target this far off counts for half
)

// bombers is what a flyer's group is doing.
type bombers struct {
	out    int               // how many flew off, 0 = none are out
	groups int               // so far
	home   uint64            // since when they are at home
	found  uint64            // when it last had something in sight
	target protocol.EntityID // what it is told to bomb, 0 = a place
	next   uint64            // the next look at it
	run    bool              // a striker's: all at the commander (striker.go)
}

// winged reports whether s is one of a flyer's bombers, which keep out of the waves, or one
// that is kept for a Skylance (skylance.go).
func (p *Player) winged(s *soldier) bool {
	return (p.flies() || p.opening) && s.layer == protocol.LayerAir && canHit(s.def, protocol.LayerLand)
}

// wing runs a flyer's bombers.
func (p *Player) wing(cmds []protocol.Command) []protocol.Command {
	if !p.flies() || p.quiet() {
		return cmds
	}
	if cmds, ok := p.bombRun(cmds); ok {
		return cmds
	}
	b := &p.bombers
	var group []*soldier
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWing || b.out == 0 && s.role == roleHome && p.winged(s) {
			group = append(group, s)
		}
	}
	if b.out == 0 {
		if len(group) < min(wingFirst+wingMore*b.groups, wingMost) || p.tick < b.home+wingRest && b.groups > 0 {
			return cmds
		}
	} else if p.tick < b.next {
		return cmds
	}
	b.next = p.tick + reaimEvery/2
	var hp, blow float64 // health, and damage to a building per second
	center := mathx.Vec3{}
	for _, s := range group {
		hp += s.hp
		blow += s.dps
		center = center.Add(s.pos)
	}
	if len(group) > 0 {
		center = center.Scale(1 / float64(len(group)))
	}
	// With more of them than a group takes, waiting for a better chance is no use: it dares more.
	dare := float64(wingRisk * max(1, float64(len(group))/wingMost))
	t, ok := p.bombTarget(center, float64(dare*hp), blow)
	if b.out == 0 {
		if !ok {
			return cmds // too well guarded: when there are more of them
		}
		b.out, b.found = len(group), p.tick
		b.groups++
	} else if len(group) == 0 {
		b.out, b.home = 0, p.tick
		return cmds
	}
	if t.id != 0 {
		b.found = p.tick
	}
	if !ok || float64(len(group)) <= float64(wingKeep*float64(b.out)) || p.tick > b.found+wingSearch {
		var ids []protocol.EntityID
		for _, s := range group {
			s.order(roleRetreat, p.rally(), 0)
			ids = append(ids, s.id)
		}
		b.out, b.home = 0, p.tick
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: p.rally()})
	}
	var ids []protocol.EntityID
	for _, s := range group {
		if s.role == roleWing && s.orders > 0 && s.aimID == t.id && (t.id != 0 || dist(s.aim, t.pos) <= reaimDist) {
			continue
		}
		s.order(roleWing, t.pos, t.id)
		ids = append(ids, s.id)
	}
	if len(ids) == 0 {
		return cmds
	}
	if t.id != 0 {
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Units: ids, Target: t.id})
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: ids, Body: p.td.Body, Pos: t.pos})
}

// bombTarget is where a group at from goes that may lose so much health and does so much damage per second:
// something in sight (by its ID), or a place where something is or should be. ok is
// false if everything is too well guarded.
func (p *Player) bombTarget(from mathx.Vec3, stake, blow float64) (best contact, ok bool) {
	most := 0.0
	keep := p.bombers.target
	try := func(c contact, worth float64) {
		if c.id != 0 && c.id == keep {
			worth = float64(1.5 * worth) // not back and forth
		}
		if d := dist(c.pos, from); worth > 0 {
			worth /= 1 + d/wingFar
		}
		if worth > most && float64(p.flak(c.pos)*wingOver) <= stake {
			best, most, ok = c, worth, true
		}
	}
	worthOf := func(def protocol.DefID, structure bool) float64 {
		d := defs.Get(def)
		switch {
		case d == nil:
			return 0
		case def == defs.Commander:
			if d.MaxHealth <= float64(blow*wingKill) {
				return 3000
			}
			return 0
		case len(d.Builds) > 0 && !structure:
			return 900 // a fabricator: a few bombs, and nothing gets built
		case !structure:
			return 0
		case def == defs.PlanetEngine:
			return 5000
		case isExtractor(def):
			return 700
		case p.myStrike > 0 && p.tick >= strikeCommanderAfter && canHit(def, protocol.LayerOrbital):
			return 2000 // skylance.go: it opens the way for the satellites
		case d.Production.Energy > 0:
			return 500
		case len(d.Builds) > 0:
			return 450
		}
		return min(400, d.Cost.Metal)
	}
	for _, list := range [][]contact{p.enemies, p.scouted} {
		for _, e := range list { // by ID: ties go to the lower ID
			if e.layer == protocol.LayerLand || e.layer == protocol.LayerNaval {
				try(e, worthOf(e.def, e.structure))
			}
		}
	}
	for _, k := range p.known {
		if k.def != "" && !p.inView(k.pos) {
			try(contact{pos: k.pos, layer: protocol.LayerLand}, float64(worthOf(k.def, true)*0.7))
		}
	}
	if !ok { // go and look where they came down
		for i := range p.rivals {
			if r := &p.rivals[i]; r.alive && r.spot != (mathx.Vec3{}) && !p.inView(r.spot) {
				try(contact{pos: r.spot, layer: protocol.LayerLand}, 100)
			}
		}
	}
	p.bombers.target = best.id
	return best, ok
}

// flak is the damage per second that the anti-air p knows of does to a group over pos.
func (p *Player) flak(pos mathx.Vec3) float64 {
	sum := 0.0
	add := func(def protocol.DefID, at mathx.Vec3) {
		if d := defs.Get(def); d != nil && canHit(def, protocol.LayerAir) && dist(at, pos) <= d.Weapon.Range+wingSlack {
			sum += dpsOf(d)
		}
	}
	for _, list := range [][]contact{p.enemies, p.scouted} {
		for _, e := range list {
			if !e.structure {
				add(e.def, e.pos)
			}
		}
	}
	for _, k := range p.known {
		add(k.def, k.pos) // "" = a blip
	}
	return sum
}
