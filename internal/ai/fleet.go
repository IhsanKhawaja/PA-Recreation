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
	shipSlack  = 15.0 // a fleet wants its target this far inside its shortest gun range: the ships don't all fit on one spot
	fleetReaim = 25.0 // re-issue an order when the place to sail to moved this far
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

// sail runs the fleet (the naval combat units), every reaimEvery ticks.
// Once fleetSize of them are ready they sail, and from then on every naval
// unit attack-moves to its water body's fleetTarget and shells what is in
// range. A unit is re-ordered only when idle away from that cell (and without
// the target in range) or when the cell moved more than fleetReaim. When the last naval unit dies, the next
// fleet waits for fleetSize again. The fleet never retreats or defends: it
// is slow, and naval units can't reach land threats anyway.
func (p *Player) sail(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastFleet+reaimEvery {
		return cmds
	}
	p.lastFleet = p.tick
	type group struct {
		sea    int32
		center mathx.Vec3 // sum of the ships' positions
		reach  float64    // the shortest gun range among them
		ships  []*soldier
	}
	var groups []group // one per water body, in order of its first unit's ID
	n := 0
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleFleet {
			continue
		}
		n++
		sea := p.sea[p.loc.Nearest(s.pos.Norm())]
		if sea < 0 {
			continue // nearest cell is land (a ship at the shore): leave it be
		}
		gi := slices.IndexFunc(groups, func(g group) bool { return g.sea == sea })
		if gi < 0 {
			groups = append(groups, group{sea: sea, reach: defs.Get(s.def).Weapon.Range})
			gi = len(groups) - 1
		}
		g := &groups[gi]
		g.center = g.center.Add(s.pos)
		g.reach = min(g.reach, defs.Get(s.def).Weapon.Range)
		g.ships = append(g.ships, s)
	}
	if n == 0 {
		p.fleetOut = false
		return cmds
	}
	if n < fleetSize && !p.fleetOut {
		return cmds
	}
	goal, ok := p.waveTarget()
	if !ok {
		return cmds
	}
	p.fleetOut = true
	for _, g := range groups {
		to, at, ok := p.fleetTarget(g.sea, g.center.Norm().Scale(p.td.Radius), goal.pos, g.reach)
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
