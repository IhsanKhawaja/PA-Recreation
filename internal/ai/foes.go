package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What the AI remembers of the enemy's fighting power (AI-2). Under fog of
// war a wave sees an army only when it is already in the fight, so waves used
// to walk into the same force one after another. The AI remembers each armed
// enemy unit for foeMemory after it was last in view, and each armed enemy
// structure for as long as its ghost (G8) lasts. A unit whose last position
// is in view again and empty is forgotten: it died or walked away.
const foeMemory = 45 * 20 // ticks

// foe is a remembered armed enemy unit.
type foe struct {
	contact
	seen uint64 // tick it was last in view
}

// rememberFoes merges this snapshot's armed enemy units into the memory
// (both sorted by ID) and forgets the stale ones.
func (p *Player) rememberFoes() {
	old := p.foes
	p.foes, p.foesBuf = p.foesBuf[:0], old
	for _, e := range p.enemies {
		if e.structure || e.dps <= 0 || e.def == defs.Commander {
			continue
		}
		for len(old) > 0 && old[0].id < e.id {
			p.keepFoe(old[0])
			old = old[1:]
		}
		if len(old) > 0 && old[0].id == e.id {
			old = old[1:]
		}
		p.foes = append(p.foes, foe{e, p.tick})
	}
	for _, f := range old {
		p.keepFoe(f)
	}
}

// keepFoe keeps f, which is not in this snapshot, unless it is too old or
// its last position is in view.
func (p *Player) keepFoe(f foe) {
	if p.tick < f.seen+foeMemory && !p.inView(f.pos) {
		p.foes = append(p.foes, f)
	}
}

// foesNear is the strength of the armed enemies the AI knows of within r of
// pos that a land wave has to fight: units seen lately, turrets seen now and
// turrets remembered as ghosts. The commander doesn't count, nor does
// anything that can't hit land units.
func (p *Player) foesNear(pos mathx.Vec3, r float64) strength {
	s := p.unitsNear(pos, r)
	p.addTurrets(&s, func(t contact) bool { return dist(t.pos, pos) <= r })
	return s
}

// unitsNear is foesNear without the turrets.
func (p *Player) unitsNear(pos mathx.Vec3, r float64) strength {
	var s strength
	for _, f := range p.foes {
		if canHit(f.def, protocol.LayerLand) && dist(f.pos, pos) <= r {
			s.add(f.hp, f.dps)
		}
	}
	return s
}

// addTurrets adds to s the enemy turrets that can hit land units, in view or
// remembered, for which keep is true.
func (p *Player) addTurrets(s *strength, keep func(contact) bool) {
	for _, e := range p.enemies {
		if e.structure && e.dps > 0 && canHit(e.def, protocol.LayerLand) && keep(e) {
			s.add(e.hp, e.dps)
		}
	}
	for _, g := range p.ghostArms {
		if keep(g) {
			s.add(g.hp, g.dps)
		}
	}
}

// rememberTurrets notes the enemy's armed structures that are out of view (G8).
func (p *Player) rememberTurrets(s protocol.Snapshot) {
	p.ghostArms = p.ghostArms[:0]
	for _, g := range s.Ghosts { // by ID
		d := defs.Get(g.Def)
		if g.Body != p.td.Body || d == nil || station(d) || g.Built < 1 || out(s, g.Owner) || !canHit(g.Def, protocol.LayerLand) || p.saw[g.ID] == byScout {
			continue
		}
		p.ghostArms = append(p.ghostArms, contact{g.ID, g.Def, g.Pos, d.Layer, true, d.MaxHealth, dpsOf(d), g.Owner})
	}
}
