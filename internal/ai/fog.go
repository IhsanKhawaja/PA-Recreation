package ai

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Fog of war (G7). The Driver hands each AI the snapshot its own team sees
// (ViewSource), so enemies outside its vision are simply absent and the AI
// only acts on what it can see. To still find the enemy it remembers:
//
//   - The enemy commander's last seen position. Waves, raids, the fleet and
//     satellites aim there while it is out of sight. Only a commander seen
//     in this snapshot is attacked directly by ID (CmdAttack); otherwise
//     units attack-move to the remembered spot.
//   - Before it has ever been seen, the enemy's start position stands in for
//     it. Start positions are known map information (StartSource): like
//     spawn points shown before a match, not a look through the fog.
//   - Once one of the AI's own units stands close enough to a remembered
//     spot that it would see the commander there (lookFrac of its vision)
//     and the commander is not in the snapshot, the memory is dropped. Waves
//     then go for the nearest visible enemy structure, or else search: they
//     attack-move to metal spots (where builders go), nearest to where the
//     commander was last known first, marking each as searched once it is in
//     view. A sighting resets the search.

// lookFrac: a remembered spot within this fraction of an own unit's vision
// radius is in view. Below 1 because the sim reveals by cell (a cell's
// center must be in range), and the planet's cells are ~17 units apart.
const lookFrac = 0.75

// StartSource is optionally implemented by a Sim (sim.World does): every
// player's start position, index = player ID - 1, planet-local on body 1
// (where every player starts). Driver hands it to the AIs (SetStarts).
type StartSource interface {
	StartPositions() []mathx.Vec3
}

// ViewSource is optionally implemented by a Sim (sim.World does): the
// snapshot as one player sees it under fog of war. Driver gives each AI its
// own view instead of the unfiltered Snapshot.
type ViewSource interface {
	SnapshotFor(viewer protocol.PlayerID) protocol.Snapshot
}

// SetStarts tells the AI every player's start position (see StartSource).
// Positions are planet-local on body 1; a zero position means unknown.
func (p *Player) SetStarts(starts []mathx.Vec3) { p.starts = slices.Clone(starts) }

// enemyStart is the start position the AI assumes the enemy began at: of the
// starts other than its own (the one closest to its commander at home), the
// one closest to home. ok is false without starts on the AI's body.
func (p *Player) enemyStart(home mathx.Vec3) (mathx.Vec3, bool) {
	if p.td.Body != 1 {
		return mathx.Vec3{}, false
	}
	own, ownD := -1, 0.0
	for i, s := range p.starts {
		if s == (mathx.Vec3{}) {
			continue
		}
		if d := dist(s, home); own < 0 || d < ownD {
			own, ownD = i, d
		}
	}
	best, bestD := -1, 0.0
	for i, s := range p.starts {
		if i == own || s == (mathx.Vec3{}) {
			continue
		}
		if d := dist(s, home); best < 0 || d < bestD {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return mathx.Vec3{}, false
	}
	return p.starts[best], true
}

// remember runs at the end of observe's unit pass (which set haveEnemy and
// enemyCmdr only for a commander in this snapshot). It updates the memory and
// turns haveEnemy/enemyCmdr into "where the AI believes the enemy commander
// is": seen now, last seen, or the enemy start, until that spot is looked at
// and found empty. commander is the AI's own (nil if it has none).
func (p *Player) remember(commander *protocol.UnitState) {
	p.seeCmdr = p.haveEnemy
	if p.seeCmdr {
		p.memCmdr, p.memOK, p.lastKnown = p.enemyCmdr, true, p.enemyCmdr.pos
		clear(p.searched)
		return
	}
	if !p.guessed && commander != nil {
		p.guessed = true
		if pos, ok := p.enemyStart(commander.Pos); ok {
			p.memCmdr = contact{def: defs.Commander, pos: pos, layer: protocol.LayerLand}
			p.memOK, p.lastKnown = true, pos
		}
	}
	if p.memOK && p.inView(p.memCmdr.pos) {
		p.memOK = false // looked there: it's gone
	}
	if p.memOK {
		p.enemyCmdr, p.haveEnemy = p.memCmdr, true
	}
	if len(p.searched) > 0 {
		for i, c := range p.td.MetalSpots {
			if !p.searched[i] && p.inView(p.td.Cells[c].Scale(p.td.Radius)) {
				p.searched[i] = true
			}
		}
	}
}

// eye is one of the AI's own units or structures: what stands within reach of
// it is in view.
type eye struct {
	pos   mathx.Vec3
	reach float64 // lookFrac of its vision
}

// openEyes lists the AI's units on its body, once per Think: the checks below
// run once per remembered enemy, which adds up with hordes on both sides.
func (p *Player) openEyes(s protocol.Snapshot) {
	p.eyes = p.eyes[:0]
	for i := range s.Units {
		u := &s.Units[i]
		if u.Owner != p.id || u.Body != p.td.Body {
			continue
		}
		if d := defs.Get(u.Def); d != nil {
			p.eyes = append(p.eyes, eye{u.Pos, float64(lookFrac * d.Vision())})
		}
	}
}

// inView reports whether one of the AI's own units on its body is close
// enough to pos to see what stands there (lookFrac of its vision).
func (p *Player) inView(pos mathx.Vec3) bool {
	for i := range p.eyes {
		if e := &p.eyes[i]; e.pos.Sub(pos).LenSq() <= float64(e.reach*e.reach) {
			return true
		}
	}
	return false
}

// searchTarget is where waves look for the enemy when they know of nothing
// to attack: the unsearched metal spot a land unit can walk to from the base
// that is closest to where the enemy commander was last known (ties: lower
// spot index). When every such spot has been searched, the search starts
// over. ok is false if there is no such spot.
func (p *Player) searchTarget() (mathx.Vec3, bool) {
	if len(p.searched) != len(p.td.MetalSpots) {
		p.searched = make([]bool, len(p.td.MetalSpots))
	}
	from := p.lastKnown
	if from == (mathx.Vec3{}) {
		from = p.base.Scale(-p.td.Radius) // nothing known: start on the far side of the planet
	}
	for range 2 {
		best, bestD := -1, 0.0
		for i, c := range p.td.MetalSpots {
			if p.searched[i] || int(c) >= len(p.walk) || math.IsInf(p.walk[c], 1) {
				continue
			}
			if d := dist(p.td.Cells[c].Scale(p.td.Radius), from); best < 0 || cmp.Less(d, bestD) {
				best, bestD = i, d
			}
		}
		if best >= 0 {
			return p.td.Cells[p.td.MetalSpots[best]].Scale(p.td.Radius), true
		}
		clear(p.searched) // all searched: go round again
	}
	return mathx.Vec3{}, false
}
