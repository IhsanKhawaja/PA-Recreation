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
	strikerFrom  = 4 * 1200  // the first airfield
	strikerRest  = 6         // looks (of a second) between two units of a factory on land while bombers gather
	strikeFirst  = 38        // bombers in the first strike
	strikeMore   = 10        // ... and more in the second
	strikesBomb  = 2         // after that many it plays like a Flyer
	strikeGiveUp = 70 * 20   // a strike that has not found its commander for this long is over
	strikeLeast  = 4         // ... and one that is down to this many
	strikeLate   = 16 * 1200 // from here on it waits for no strike any more
)

func strikerHabits() habits {
	h := styles[Balanced]
	h.turrets, h.turretsEarly = 3, true
	h.airfields = strikerFields
	h.picks = (*Player).strikerPick
	return h
}

// strikerFields: it begins like everybody, and builds its airfields once it can hold out.
func strikerFields(p *Player) int {
	switch n := p.extractors(); {
	case p.tick < strikerFrom:
		return 0
	case n < 8:
		return 3
	}
	return 4
}

// strikerPick: bombers from the airfields, and while they gather only half of what the
// other factories could make.
func (p *Player) strikerPick(f protocol.DefID, _ []protocol.DefID) (protocol.DefID, bool) {
	if p.tick < strikerFrom {
		return "", false
	}
	if f == defs.AirFactory {
		return defs.AirBomber, true
	}
	if p.gathers() && p.mine[defs.AirFactory] > 0 && !p.floating() && p.threats().atBase == 0 {
		if p.tick != p.landMade && p.tick < p.landMade+strikerRest*ThinkEvery {
			return "", true
		}
		p.landMade = p.tick
	}
	return "", false
}

// gathers reports whether p keeps its bombers for a strike.
func (p *Player) gathers() bool {
	return p.style == Striker && p.bombers.groups < strikesBomb && p.tick >= strikerFrom && p.tick < strikeLate
}

// flies reports whether p is one whose aircraft fight by themselves.
func (p *Player) flies() bool { return p.style == Flyer || p.style == Striker }

// saved reports whether s waits for a strike: such bombers leave the defence to others,
// unless the base itself is about to fall.
func (p *Player) saved(s *soldier, serious bool) bool {
	return !serious && p.gathers() && p.winged(s)
}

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
	// Where the commander was last, or else where there is something of the enemy's: from up
	// there the bombers see a whole base.
	goal, known := p.waveTarget()
	if b.out == 0 {
		if !known || p.tick < p.surprise() || len(group) < strikeFirst+strikeMore*b.groups {
			return cmds, true
		}
		b.out, b.found, b.run = len(group), p.tick, true
		b.groups++
	}
	if p.seeCmdr {
		b.found = p.tick
	}
	if len(group) <= strikeLeast || p.tick > b.found+strikeGiveUp || !known {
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
	target, at := protocol.EntityID(0), goal.pos
	if p.seeCmdr {
		target, at = p.enemyCmdr.id, p.enemyCmdr.pos
	}
	var ids []protocol.EntityID
	for _, s := range group {
		if s.role == roleWing && s.orders > 0 && s.aimID == target && (target != 0 || dist(s.aim, at) <= reaimDist) {
			continue
		}
		s.order(roleWing, at, target)
		ids = append(ids, s.id)
	}
	if len(ids) == 0 {
		return cmds, true
	}
	if target != 0 {
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Units: ids, Target: target}), true
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: at}), true
}
