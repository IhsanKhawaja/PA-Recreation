package sim

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
)

// BuildJob is one build in progress for one tick: a builder (commander,
// fabricator or factory) working on Target. updateConstruction (#7) produces
// the jobs via collectBuilds; updateEconomy grants each one a Factor; then
// updateConstruction advances Target.Built by Req.Progress × Factor × TickDT.
type BuildJob struct {
	Builder protocol.EntityID
	Target  protocol.EntityID
	Owner   protocol.PlayerID
	Req     econ.Request // full-speed request per second (econ.RequestFor)
	Factor  float64      // granted efficiency in [0, 1], set by updateEconomy
	Assist  bool         // T10: Target is a finished factory; progress goes to its current queue item
	Arm     bool         // Builder is a mobile launcher making its next missile (Def.ArmCost)
	Repair  bool         // Target is finished and damaged; progress goes to its health (repair.go)
}

// initEconomy starts every player with full storage, or with Config.StartMetal
// metal. Metal above the capacity can be spent but not refilled (econ.Account.Over).
func (w *World) initEconomy() {
	w.refreshIncome()
	for i := range w.Players {
		p := &w.Players[i]
		p.Metal.Stored = p.Metal.Capacity
		if w.cfg.StartMetal > 0 {
			p.Metal.Stored = float64(w.cfg.StartMetal * float64(w.cfg.commanders(i)))
			p.Metal.Over = max(0, p.Metal.Stored-p.Metal.Capacity)
		}
		p.Energy.Stored = p.Energy.Capacity
	}
}

// updateEconomy computes each player's income, capacity, demand, storage and
// efficiency for one tick, and grants a Factor to every build job.
// Players are processed in ID order, and each player's jobs in Builder order.
func (w *World) updateEconomy() {
	w.builds = w.collectBuilds()
	w.runEconomy()
}

// runEconomy settles w.builds against each player's accounts.
func (w *World) runEconomy() {
	w.refreshIncome()
	var reqs []econ.Request
	var idx []int
	var factors []float64
	for pi := range w.Players {
		p := &w.Players[pi]
		reqs, idx = reqs[:0], idx[:0]
		for j := range w.builds {
			if w.builds[j].Owner == p.ID {
				reqs = append(reqs, w.builds[j].Req)
				idx = append(idx, j)
			}
		}
		if p.upkeep > 0 {
			reqs = append(reqs, econ.Request{Energy: p.upkeep}) // radars (R5): throttled like a build
		}
		first := len(reqs)
		for _, j := range w.reclaims { // R6: reclaiming costs the energy building would
			if j.unit.Owner == p.ID {
				reqs = append(reqs, reclaimRequest(j.unit))
			}
		}
		p.fillUp() // sandbox.go
		p.Eff, factors = econ.Step(&p.Metal, &p.Energy, reqs, TickDT, factors)
		p.effSet = true
		for k, j := range idx {
			w.builds[j].Factor = factors[k]
		}
		// No more than the storage can take: what is free now, and what next
		// tick uses beyond the rest of the income.
		m, used, want := &p.Metal, 0.0, 0.0
		for k := range first {
			used += float64(reqs[k].Metal * factors[k])
		}
		p.reclaimRoom = max(m.Capacity-m.Stored, 0) + float64((used-(m.Income-p.reclaimed))*TickDT)
		// What still stands comes down all the same, and what doesn't fit is lost: it
		// was to go (takeapart.go). Only wrecks wait for room.
		stands, k := 0.0, first
		for _, j := range w.reclaims {
			if j.unit.Owner == p.ID {
				if m := float64(float64(reqs[k].Progress*factors[k]) * TickDT); j.stands {
					stands += m
				} else {
					want += m
				}
				k++
			}
		}
		part := 1.0
		if room := max(p.reclaimRoom-stands, 0); want > room {
			part = room / want
		}
		got := 0.0
		k = first
		for _, j := range w.reclaims {
			if j.unit.Owner == p.ID {
				share := part
				if j.stands {
					share = 1
				}
				got += w.takeMetal(j.wreck, float64(float64(reqs[k].Progress*factors[k])*float64(TickDT*share)), p.ID)
				k++
			}
		}
		p.reclaimed = float64(got * TickRate)
	}
}

// refreshIncome sets each player's Income and Capacity from their finished
// units' Production and Storage. Units under construction contribute nothing.
// Dead players' assets still count until they are removed.
func (w *World) refreshIncome() {
	for i := range w.Players {
		p := &w.Players[i]
		p.Metal.Income, p.Metal.Capacity = 0, 0
		p.Energy.Income, p.Energy.Capacity = 0, 0
		p.upkeep = 0
		p.Metal.Income = p.reclaimed
	}
	for _, u := range w.Units {
		if u.Built < 1 {
			continue
		}
		p := w.player(u.Owner)
		if p == nil {
			continue
		}
		p.Metal.Income += u.Def.Production.Metal
		p.Energy.Income += u.Def.Production.Energy
		p.Metal.Capacity += u.Def.Storage.Metal
		p.Energy.Capacity += u.Def.Storage.Energy
	}
	for i := range w.Players {
		p, times := &w.Players[i], 1.0
		if i < len(w.cfg.Income) {
			times = w.cfg.Income[i]
		} else if p.bounty == 0 {
			continue
		}
		times += p.bounty // rules.go
		p.Metal.Income = float64((p.Metal.Income-p.reclaimed)*times) + p.reclaimed
		p.Energy.Income = float64(p.Energy.Income * times)
	}
	for _, u := range w.Units {
		if p := w.player(u.Owner); p != nil && u.Built >= 1 && !u.launching() && !u.off && p.powers(u.Def) && (!u.Def.Teleporter || w.paired(u)) {
			p.upkeep += u.Def.EnergyUse
		}
	}
}

// powers reports whether p's income could run a structure of def d at all. One
// it can't stays off and takes nothing, instead of draining everything else.
func (p *Player) powers(d *defs.Def) bool {
	return float64(RadarSupply*d.EnergyUse) <= p.Energy.Income
}

// Player returns the player with id, or nil (screenshot stages and tools).
func (w *World) Player(id protocol.PlayerID) *Player { return w.player(id) }

// player returns the player with id, or nil.
func (w *World) player(id protocol.PlayerID) *Player {
	for i := range w.Players {
		if w.Players[i].ID == id {
			return &w.Players[i]
		}
	}
	return nil
}
