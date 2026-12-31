package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// How a match went, for the graphs after it: every few seconds a point per player.
// Nothing in the simulation reads it, so it is no part of Hash, and copies of a
// match on several computers each keep their own. A saved match that goes on is
// played again from its start, so it has all of its points too.

// HistoryEvery is how many ticks there are between two points.
const HistoryEvery = 5 * TickRate

// tally is what a player's next point is made of.
type tally struct {
	metal, energy float64 // income since the last point, added up tick by tick
	ticks         int     // how many of them
	lost          int
	lostMetal     float64
}

// noteIncome adds this tick's income, right after the economy has run.
func (w *World) noteIncome() {
	for i := range w.Players {
		p := &w.Players[i]
		p.tally.metal += p.Metal.Income
		p.tally.energy += p.Energy.Income
		p.tally.ticks++
	}
}

// noteLost counts u, which has just been destroyed. What its owner deletes, and what
// blows up because its owner is out, was not lost in a fight.
func (w *World) noteLost(u *Unit) {
	if w.deleting || w.collapsing || u.taken && u.combat.killedBy == 0 || u.Def.Lifetime > 0 {
		return
	}
	if p := w.player(u.Owner); p != nil {
		p.tally.lost++
		p.tally.lostMetal += float64(u.Def.Cost.Metal * min(u.Built, 1))
	}
}

// fights reports whether d counts as part of an army: what F2 selects.
func fights(d *defs.Def) bool {
	return d.Kind == protocol.DefUnit && d.BuildRate == 0 && d.Lifetime == 0 && !d.Ammo && (d.Weapon.Range > 0 || d.Special.Range > 0)
}

// noteHistory adds a point for each player at the end of the tick under way, if one
// is due or now is set.
func (w *World) noteHistory(now bool) {
	tick := uint32(w.tick + 1)
	if w.gameOver || !now && len(w.history) > 0 && tick%HistoryEvery != 0 {
		return
	}
	if len(w.history) == 0 {
		w.history = make([]protocol.PlayerHistory, len(w.Players))
		for i := range w.history {
			w.history[i].Player = w.Players[i].ID
		}
	} else if pts := w.history[0].Points; pts[len(pts)-1].Tick == tick {
		return
	}
	army := make([]protocol.HistoryPoint, len(w.Players))
	for _, u := range w.Units {
		if i := int(u.Owner) - 1; i >= 0 && i < len(army) && u.Built >= 1 && u.Health > 0 && fights(u.Def) {
			army[i].Units++
			army[i].Army += float32(u.Def.Cost.Metal)
		}
	}
	w.history = slices.Clone(w.history) // snapshots have the old list; its points are only added to
	for i := range w.Players {
		p := &w.Players[i]
		t, pt := &p.tally, army[i]
		pt.Tick, pt.Kills, pt.Lost, pt.LostMetal = tick, int32(p.Kills), int32(t.lost), float32(t.lostMetal)
		if t.ticks > 0 {
			pt.Metal, pt.Energy = float32(t.metal/float64(t.ticks)), float32(t.energy/float64(t.ticks))
		}
		t.metal, t.energy, t.ticks = 0, 0, 0
		w.history[i].Points = append(w.history[i].Points, pt)
	}
}
