package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Escorts (T16). A unit with no threat to answer (a home unit after defend)
// escorts the AI's units out on an attack that enemies on their own layer
// could hit: orbital fighters escort the laser satellites, air fighters a
// wave's bombers. It is data-driven: a charge is a strike unit or an air or
// orbital wave unit, and an escort is a home unit on the charge's layer whose
// weapon can hit that layer (so it can fight what would hunt the charge).
// Ground units are never charges: the land army travels together anyway.

// escort, every reaimEvery ticks, sends each home or escorting unit that has
// a charge to attack-move to it: escorts are dealt out over their charges in
// ID order (escort i follows the i-th charge, wrapping). A unit already
// heading for its charge (its order's target within reaimDist), or idle next
// to it, is not re-ordered. An escort whose charges are all gone walks back to the rally
// point (roleRetreat), so it joins home again. defend runs first: an escort
// with a threat it can hit at home goes back to defend. Guards
// (guard.go) don't escort: they go home and stay there.
func (p *Player) escort(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastEscort+reaimEvery {
		return cmds
	}
	p.lastEscort = p.tick
	type group struct {
		charge *soldier
		ids    []protocol.EntityID
	}
	var charges []*soldier // by ID
	for i := range p.army {
		s := &p.army[i]
		if s.role == roleStrike || s.role == roleWing || s.role == roleWave && (s.layer == protocol.LayerAir || s.layer == protocol.LayerOrbital) {
			charges = append(charges, s)
		}
	}
	var groups []group // in order of their first escort's ID
	var home []protocol.EntityID
	var dealt [protocol.LayerOrbital + 1]int // escorts dealt so far, per layer
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleHome && s.role != roleEscort {
			continue
		}
		if s.guard {
			if s.role == roleEscort || s.orders == 0 && p.fromBase(s.pos) > homeRadius {
				s.order(roleRetreat, p.rally(), 0)
				home = append(home, s.id)
			}
			continue
		}
		var mine []*soldier
		for _, c := range charges {
			if c.layer == s.layer && canHit(s.def, c.layer) {
				mine = append(mine, c)
			}
		}
		if len(mine) == 0 {
			if s.role == roleEscort {
				s.order(roleRetreat, p.rally(), 0)
				home = append(home, s.id)
			}
			continue
		}
		c := mine[dealt[s.layer]%len(mine)]
		dealt[s.layer]++
		if s.role == roleEscort && dist(s.aim, c.pos) <= reaimDist && (s.orders > 0 || dist(s.pos, c.pos) <= reaimDist) {
			continue
		}
		s.order(roleEscort, c.pos, 0)
		gi := slices.IndexFunc(groups, func(g group) bool { return g.charge == c })
		if gi < 0 {
			groups = append(groups, group{charge: c})
			gi = len(groups) - 1
		}
		groups[gi].ids = append(groups[gi].ids, s.id)
	}
	for _, g := range groups {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
			Units: g.ids, Body: p.td.Body, Pos: g.charge.pos})
	}
	if len(home) > 0 {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove,
			Units: home, Body: p.td.Body, Pos: p.rally()})
	}
	return cmds
}
