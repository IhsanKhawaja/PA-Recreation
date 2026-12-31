package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The Striker (AI-12) keeps its bombers at home until there are enough of them to kill
// a commander in one pass, and sends them all at once. Turrets against aircraft
// around the commander are the answer. When two such strikes have failed its bombers
// go on like a Flyer's (wing.go).
const (
	strikeFirst  = 26        // bombers in the first strike
	strikeMore   = 10        // ... and more in the second
	strikesBomb  = 2         // after that many it plays like a Flyer
	strikeGiveUp = 70 * 20   // a strike that has not found its commander for this long is over
	strikeLeast  = 4         // ... and one that is down to this many
	strikeLate   = 16 * 1200 // from here on it waits for no strike any more
)

func strikerHabits() habits {
	h := styles[Flyer]
	h.airfields = strikerFields
	h.nextFactory = func(p *Player) protocol.DefID {
		if p.count(defs.AirFactory) < 3*(p.count(defs.BotFactory)+p.count(defs.VehicleFactory)) {
			return defs.AirFactory
		}
		return defs.VehicleFactory
	}
	h.picks = func(p *Player, f protocol.DefID, _ []protocol.DefID) (protocol.DefID, bool) {
		return defs.AirBomber, f == defs.AirFactory
	}
	h.turrets, h.landAt = 4, 5
	return h
}

func strikerFields(p *Player) int {
	if p.count(defs.BotFactory) == 0 || p.extractors() < rushExtractors {
		return 0
	}
	return min(4, 1+p.extractors()/3)
}

// flies reports whether p is one whose aircraft fight by themselves.
func (p *Player) flies() bool { return p.style == Flyer || p.style == Striker }

// bombRun runs a striker's bombers. ok is false when they are to go on like a flyer's.
func (p *Player) bombRun(cmds []protocol.Command) (_ []protocol.Command, ok bool) {
	b := &p.bombers
	if p.style != Striker || b.out == 0 && (b.groups >= strikesBomb || p.tick >= strikeLate) || b.out > 0 && !b.run {
		return cmds, false
	}
	var group []*soldier
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWing || b.out == 0 && s.role == roleHome && p.winged(s) {
			group = append(group, s)
		}
	}
	if b.out == 0 {
		if !p.haveEnemy || p.tick < p.surprise() || len(group) < strikeFirst+strikeMore*b.groups {
			return cmds, true
		}
		b.out, b.found, b.run = len(group), p.tick, true
		b.groups++
	}
	if p.seeCmdr {
		b.found = p.tick
	}
	if len(group) <= strikeLeast || p.tick > b.found+strikeGiveUp || !p.haveEnemy {
		var ids []protocol.EntityID
		for _, s := range group {
			s.order(roleRetreat, p.rally(), 0)
			ids = append(ids, s.id)
		}
		b.out, b.home, b.run = 0, p.tick, false
		if len(ids) == 0 {
			return cmds, true
		}
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: p.rally()}), true
	}
	// Together: they gather above their own base first, which is what being at home is.
	target := protocol.EntityID(0)
	if p.seeCmdr {
		target = p.enemyCmdr.id
	}
	var ids []protocol.EntityID
	for _, s := range group {
		if s.role == roleWing && s.orders > 0 && s.aimID == target && (target != 0 || dist(s.aim, p.enemyCmdr.pos) <= reaimDist) {
			continue
		}
		s.order(roleWing, p.enemyCmdr.pos, target)
		ids = append(ids, s.id)
	}
	if len(ids) == 0 {
		return cmds, true
	}
	if target != 0 {
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Units: ids, Target: target}), true
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: p.enemyCmdr.pos}), true
}
