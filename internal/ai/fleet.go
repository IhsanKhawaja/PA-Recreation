package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The fleet (T9b, AI-5). Ships can only shoot what is near water, and an
// enemy commander often isn't: a fleet that just sailed as close to it as it
// could ended up parked out of range of everything. Now it goes for the
// commander if water brings it within range, else for the closest enemy
// building that water does, one after the other along the coast.

const (
	farGuns    = 200.0 // ships whose guns reach this far sail apart from the others
	minReach   = 100.0
	fleetLook  = 300.0 // how far around it a squad counts friends and enemies
	turnAt     = 1.6   // and it turns back from this much more than its own strength (hit points times damage)
	harborNear = 150.0 // and it doesn't turn back this close to home
	shipSlack  = 15.0  // a fleet wants its target this far inside its shortest gun range: the ships don't all fit on one spot
	fleetReaim = 25.0  // re-issue an order when the place to sail to moved this far
)

// seaTarget returns the cell of water body sea closest to pos (ties go to the
// lower index), as a planet-local surface point. ok is false if sea has no
// cells.
func (p *Player) seaTarget(sea int32, pos mathx.Vec3) (mathx.Vec3, bool) {
	dir := pos.Norm()
	best, bestA := int32(-1), 0.0
	for c := range p.td.Cells {
		if p.sea[c] != sea {
			continue
		}
		if a := p.td.Cells[c].AngleTo(dir); best < 0 || a < bestA {
			best, bestA = int32(c), a
		}
	}
	if best < 0 {
		return mathx.Vec3{}, false
	}
	return p.td.Cells[best].Scale(p.td.Radius), true
}

// shore returns, per cell, the cell of water body sea that is the fewest
// steps away (the sea never changes, so it is made once).
func (p *Player) shore(sea int32) []int32 {
	if p.shores == nil {
		p.shores = make([][]int32, len(p.seaOK))
	}
	if p.shores[sea] != nil {
		return p.shores[sea]
	}
	near := make([]int32, len(p.td.Cells))
	var queue []int32
	for c := range near {
		near[c] = -1
		if p.sea[c] == sea {
			near[c] = int32(c)
			queue = append(queue, int32(c))
		}
	}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		for _, nb := range p.td.Neighbors[c] {
			if near[nb] < 0 {
				near[nb] = near[c]
				queue = append(queue, nb)
			}
		}
	}
	p.shores[sea] = near
	return near
}

// fleetTarget returns where in water body sea a fleet at center, whose
// shortest gun range is reach, should sail (to) and what it can shell from
// there (at): the water closest to goal if that is in range of it, else beside
// the enemy building nearest to the fleet that is, else the water closest to
// goal anyway (at is then out of range). ok is false if sea has no cells.
func (p *Player) fleetTarget(sea int32, center, goal mathx.Vec3, reach float64) (to, at mathx.Vec3, ok bool) {
	to, ok = p.seaTarget(sea, goal)
	if !ok || dist(to, goal) <= reach-shipSlack {
		return to, goal, ok
	}
	at, bestD := goal, -1.0
	try := func(pos mathx.Vec3) {
		d := dist(pos, center)
		if bestD >= 0 && d >= bestD {
			return
		}
		water := p.td.Cells[p.shore(sea)[p.loc.Nearest(pos.Norm())]].Scale(p.td.Radius)
		if dist(water, pos) <= reach-shipSlack {
			to, at, bestD = water, pos, d
		}
	}
	for _, e := range p.enemies { // by ID: ties go to the lower ID
		if e.structure {
			try(e.pos)
		}
	}
	for _, g := range p.ghosts {
		try(g.pos)
	}
	return to, at, true
}

// squad is the ships of one water body that sail together: those whose guns
// reach about as far. A Dreadnought that waits until a Sentinel is in range is
// no use.
type squad struct {
	sea    int32
	far    bool
	center mathx.Vec3 // sum of the ships' positions
	reach  float64    // the shortest gun range among them
	ships  []*soldier
}

// sail runs the fleet (the naval combat units), every reaimEvery ticks. New
// ships wait where they were built until fleetSize of them are there, and sail
// together: one after the other they would only meet the enemy's fleet one after
// the other. From then on they attack-move to their squad's fleetTarget and
// shell what is in range. A unit is re-ordered only when idle away from that
// cell (and without the target in range) or when the cell moved more than
// fleetReaim. A squad that meets more ships than it can take turns back and
// waits for the next ones.
func (p *Player) sail(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastFleet+reaimEvery || p.quiet() {
		return cmds
	}
	p.lastFleet = p.tick
	var squads []squad // in order of their first unit's ID
	waiting := make([]int, len(p.seaOK))
	seaOf := func(s *soldier) int32 { return p.sea[p.loc.Nearest(s.pos.Norm())] }
	for i := range p.army {
		if s := &p.army[i]; s.role == roleFleet && s.wave == 0 && seaOf(s) >= 0 {
			waiting[seaOf(s)]++
			if defs.Get(s.def).Advanced {
				waiting[seaOf(s)] += fleetSize - 1 // worth a fleet by itself
			}
		}
	}
	goal, ok := p.waveTarget()
	if !ok {
		return cmds
	}
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleFleet {
			continue
		}
		sea := seaOf(s)
		if sea < 0 {
			continue // nearest cell is land (a ship at the shore): leave it be
		}
		if s.wave == 0 {
			if waiting[sea] < fleetSize {
				continue
			}
			s.wave = 1
		}
		d := defs.Get(s.def)
		far := d.Weapon.Range >= farGuns
		gi := slices.IndexFunc(squads, func(g squad) bool { return g.sea == sea && g.far == far })
		if gi < 0 {
			squads = append(squads, squad{sea: sea, far: far})
			gi = len(squads) - 1
		}
		g := &squads[gi]
		g.center = g.center.Add(s.pos)
		if canHit(s.def, protocol.LayerLand) && (g.reach == 0 || d.Weapon.Range < g.reach) {
			g.reach = d.Weapon.Range
		}
		g.ships = append(g.ships, s)
	}
	for _, g := range squads {
		center := g.center.Norm().Scale(p.td.Radius)
		if home, ok := p.harbor(g.sea); ok && p.outgunned(center) && dist(center, home) > harborNear {
			var ids []protocol.EntityID
			for _, s := range g.ships {
				s.order(roleFleet, home, 0)
				s.wave = 0
				ids = append(ids, s.id)
			}
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: home})
			continue
		}
		to, at, ok := p.fleetTarget(g.sea, center, goal.pos, max(g.reach, minReach))
		if !ok {
			continue
		}
		slack := fleetReaim
		if dist(to, at) > g.reach {
			slack = reaimDist // nothing to shell there: no need to crowd
		}
		var ids []protocol.EntityID
		for _, s := range g.ships {
			if s.orders > 0 && dist(s.aim, to) <= slack ||
				s.orders == 0 && (dist(s.pos, to) <= slack || dist(s.pos, at) <= defs.Get(s.def).Weapon.Range) {
				continue
			}
			s.order(roleFleet, to, 0)
			ids = append(ids, s.id)
		}
		if len(ids) > 0 {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
				Units: ids, Body: p.td.Body, Pos: to})
		}
	}
	return cmds
}

// harbor is where a fleet in water body sea turns back to: the water at the
// AI's first naval factory there.
func (p *Player) harbor(sea int32) (mathx.Vec3, bool) {
	for _, s := range p.structs { // by ID
		if s.owner == p.id && s.built >= 1 && (s.def == defs.NavalFactory || s.def == defs.AdvNavalFactory) && p.sea[p.loc.Nearest(s.dir)] == sea {
			return s.dir.Scale(p.td.Radius), true
		}
	}
	return mathx.Vec3{}, false
}

// outgunned reports whether the enemy's ships, and what else there can hit
// ships, around center are more than the AI's own ships there can take.
func (p *Player) outgunned(center mathx.Vec3) bool {
	var own, foe, hunters, subs strength
	for i := range p.army {
		if s := &p.army[i]; s.role == roleFleet && dist(s.pos, center) <= fleetLook {
			own.add(s.hp, s.dps)
			if defs.Get(s.def).HitsSub() {
				hunters.add(s.hp, s.dps)
			}
		}
	}
	ships := false
	for _, e := range p.enemies {
		if e.dps > 0 && canHit(e.def, protocol.LayerNaval) && dist(e.pos, center) <= fleetLook && e.layer != protocol.LayerAir {
			if foe.add(e.hp, e.dps); defs.Get(e.def).Sub {
				subs.add(e.hp, e.dps)
			}
			ships = ships || e.layer == protocol.LayerNaval && !e.structure
		}
	}
	return ships && (foe.value() > float64(turnAt*own.value()) || subs.value() > float64(turnAt*hunters.value()))
}
