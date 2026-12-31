package ai

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Wreckage (R6): an idle builder with wrecks near it takes their metal while
// the AI is short of it, or when there is nothing to build. One order covers a
// small circle, after which the builder is idle again; it also breaks off when
// metal is plentiful again or an enemy turns up.
const (
	salvageReach  = 160.0 // from the builder to the wreck it starts at; about as far as it sees, so it knows which are gone
	salvageLeash  = 90.0  // the same for the commander, which stays home
	salvageCircle = 30.0  // the circle around that wreck
	salvageWorth  = 40.0  // least metal in the circle worth stopping to build for
	salvageDanger = 150.0 // no enemy may be this close to the circle
	salvageShort  = 0.25  // share of the metal storage below which metal is short
	salvageFull   = 0.8   // and above which wrecks can wait
	salvageAgain  = 1200  // ticks before a wreck is tried again: some can't be got at
)

// salvage is the reclaim order for idle builder b, if one is worth it. spare
// means it has nothing to build.
func (p *Player) salvage(b *protocol.UnitState, spare bool) (protocol.Command, bool) {
	if p.metal.Capacity <= 0 || b.Layer != protocol.LayerLand {
		return protocol.Command{}, false
	}
	stored := p.metal.Stored / p.metal.Capacity
	if stored > salvageFull || !spare && (stored > salvageShort || p.fabsReady == 0 || b.ID == p.commander) {
		return protocol.Command{}, false
	}
	best, leash := salvageReach, math.Inf(1)
	if b.ID == p.commander {
		best, leash = salvageLeash, commanderLeash // or it would go from wreck to wreck, out to the front
	}
	var first *protocol.WreckState
	for i := range p.wrecks {
		k := &p.wrecks[i]
		if k.Body != p.td.Body {
			continue
		}
		if d := k.Pos.Dist(b.Pos); d < best && p.tick >= p.salvaged[k.ID] && p.walk[p.loc.Nearest(k.Pos.Norm())] < leash {
			first, best = k, d
		}
	}
	if first == nil || p.endangered(first.Pos) {
		return protocol.Command{}, false
	}
	worth := 0.0
	for i := range p.wrecks {
		if k := &p.wrecks[i]; k.Body == p.td.Body && k.Pos.Dist(first.Pos) < salvageCircle {
			worth += k.Metal
		}
	}
	if !spare && worth < salvageWorth {
		return protocol.Command{}, false
	}
	p.salvaged[first.ID] = p.tick + salvageAgain
	p.salvaging[b.ID] = true
	return protocol.Command{Player: p.id, Kind: protocol.CmdReclaim, Units: []protocol.EntityID{b.ID},
		Body: p.td.Body, Pos: first.Pos, Radius: salvageCircle}, true
}

// endangered reports whether an armed enemy is near pos.
func (p *Player) endangered(pos mathx.Vec3) bool {
	for i := range p.enemies {
		if e := &p.enemies[i]; e.dps > 0 && e.pos.Dist(pos) < salvageDanger {
			return true
		}
	}
	return false
}

// breakOffSalvage makes the builders at work on wrecks idle again when metal
// is plentiful or an enemy is near them.
func (p *Player) breakOffSalvage() {
	full := p.metal.Stored > salvageFull*p.metal.Capacity
	for i := range p.salvagers {
		if b := &p.salvagers[i]; full || p.endangered(b.Pos) {
			delete(p.salvaging, b.ID)
			p.builders = append(p.builders, *b)
		}
	}
}

// sortBuilder files the AI's builder u: idle, at work on wrecks, or busy.
func (p *Player) sortBuilder(u *protocol.UnitState) {
	switch {
	case u.Built < 1:
	case u.Orders == 0:
		delete(p.salvaging, u.ID)
		delete(p.helping, u.ID)
		p.builders = append(p.builders, *u)
	default:
		p.working = append(p.working, work{u.ID, u.Building})
		if o := u.OrderQueue; len(o) > 0 && o[0].Kind == protocol.OrderRepair && o[0].Target == p.commander {
			p.menders = append(p.menders, *u)
		}
		if o := u.OrderQueue; len(o) > 0 && o[0].Kind == protocol.OrderAssist {
			p.assisting = append(p.assisting, *u)
		}
		if p.salvaging[u.ID] {
			p.salvagers = append(p.salvagers, *u)
		}
	}
}

// work is a busy builder and the structure it is building, if any.
type work struct{ id, on protocol.EntityID }
