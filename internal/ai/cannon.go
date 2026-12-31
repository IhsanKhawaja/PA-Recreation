package ai

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The commander's Uber Cannon (R3). It never fires by itself, so the AI orders
// a shot when enough enemy health stands within reach of one, and enough
// energy stays behind to keep building.
const (
	cannonWorth = 250   // enemy health one shot must be able to take: a Bulwark, or a pack of Scrappers
	cannonSpare = 10000 // energy left in storage after the shot
)

// cannon orders a special shot from the commander if one is worth it.
func (p *Player) cannon(cmds []protocol.Command, s *protocol.Snapshot) []protocol.Command {
	if p.skill.careless {
		return cmds
	}
	d := defs.Get(defs.Commander)
	wp := &d.Special
	if o := waitingShot(s, p.id); o != nil && o.Pos.Dist(o.from) > wp.Range*1.1 {
		// The target got away. The order would walk the commander after it,
		// out of the base: drop it, and the builder gets new work.
		return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdStop, Units: []protocol.EntityID{o.unit}})
	}
	if p.tick < p.cannonAt || p.enrg.Stored < wp.EnergyPerShot+cannonSpare || len(p.enemies) == 0 {
		return cmds
	}
	var me *protocol.UnitState
	for i := range s.Units {
		if u := &s.Units[i]; u.Def == defs.Commander && u.Owner == p.id && u.Body == p.td.Body {
			me = u
			break
		}
	}
	if me == nil || len(me.OrderQueue) > 0 && me.OrderQueue[0].Kind == protocol.OrderSpecial {
		return cmds
	}
	best, bestWorth := protocol.EntityID(0), 0.0
	for _, e := range p.enemies {
		if !wp.TargetLayers.Has(e.layer) || e.pos.Dist(me.Pos) > 0.95*wp.Range {
			continue
		}
		worth := 0.0
		for _, o := range p.enemies {
			if wp.TargetLayers.Has(o.layer) && o.pos.Dist(e.pos) < 0.5*wp.SplashRadius {
				worth += math.Min(o.hp, wp.Damage)
			}
		}
		if e.def == defs.Commander {
			worth += wp.Damage
		}
		if worth > bestWorth { // enemies are in ID order: ties go to the lowest ID
			best, bestWorth = e.id, worth
		}
	}
	if bestWorth < cannonWorth {
		return cmds
	}
	p.cannonAt = p.tick + uint64(math.Round(float64(wp.Reload*20)))
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{me.ID}, Target: best})
}

// shotOrder is a cannon shot the commander has yet to fire.
type shotOrder struct {
	protocol.OrderState
	unit protocol.EntityID
	from mathx.Vec3
}

// waitingShot is the special order at the front of player id's commander, or nil.
func waitingShot(s *protocol.Snapshot, id protocol.PlayerID) *shotOrder {
	for i := range s.Units {
		u := &s.Units[i]
		if u.Def == defs.Commander && u.Owner == id && len(u.OrderQueue) > 0 && u.OrderQueue[0].Kind == protocol.OrderSpecial {
			return &shotOrder{u.OrderQueue[0], u.ID, u.Pos}
		}
	}
	return nil
}
