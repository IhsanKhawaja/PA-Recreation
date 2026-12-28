package ai

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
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
	d := defs.Get(defs.Commander)
	wp := &d.Special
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
