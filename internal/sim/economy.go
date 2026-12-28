package sim

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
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
}

// initEconomy starts every player with full storage, or with Config.StartMetal
// metal. Metal above the capacity can be spent but not refilled (econ.Account.Over).
func (w *World) initEconomy() {
	w.refreshIncome()
	for i := range w.Players {
		p := &w.Players[i]
		p.Metal.Stored = p.Metal.Capacity
		if w.cfg.StartMetal > 0 {
			p.Metal.Stored = w.cfg.StartMetal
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
		p.Eff, factors = econ.Step(&p.Metal, &p.Energy, reqs, TickDT, factors)
		p.effSet = true
		for k, j := range idx {
			w.builds[j].Factor = factors[k]
		}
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
		p.upkeep += u.Def.EnergyUse
		p.Metal.Capacity += u.Def.Storage.Metal
		p.Energy.Capacity += u.Def.Storage.Energy
	}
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
