package client

import (
	"fmt"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Bombs that go off on orders (DefInfo.Trigger, sim/fallout.go): the button, its keys, the circle
// they would clear, and the warnings of the radiation they leave. Pure (no raylib calls).
//
// As with Titans' own self-destruct nobody is asked twice. The keys are the special weapon's, when nobody
// selected has one or builds something with that letter, and that for deleting, when no building is selected. In any other selection
// only the button does it: no key may mean two things, and least of all this.

// detonators are the selected bombs that can go off, in ID order.
func detonators(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) selection {
	var out selection
	forSelected(sel, units, func(u *protocol.UnitState) {
		if catalog[u.Def].Trigger && u.Built >= 1 && u.Body != 0 && (u.Owner == localPlayer || u.Owner == 0) {
			out = append(out, u.ID)
		}
	})
	return out
}

// detonateKey is the key that sets the selected bombs off, ActNone for none.
func detonateKey(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) Action {
	special, building := false, false
	forSelected(sel, units, func(u *protocol.UnitState) {
		d := catalog[u.Def]
		// Also one that isn't ready: who presses it then doesn't mean the bombs. And a builder's D builds.
		special = special || d.SpecialRange > 0 || d.Engine || len(d.Builds) > 0
		building = building || d.Kind == protocol.DefStructure
	})
	switch {
	case !special:
		return ActSpecial
	case !building:
		return ActDelete
	}
	return ActNone
}

// detonateCommand sets the selected bombs off.
func detonateCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (protocol.Command, bool) {
	c := protocol.Command{Player: player, Kind: protocol.CmdDetonate, Units: detonators(sel, units, catalog)}
	return c, len(c.Units) > 0
}

// detonate gives that order. What goes off by order isn't lost.
func (a *App) detonate() bool {
	c, ok := detonateCommand(localPlayer, a.input.sel, a.curr.Units, a.catalog)
	if ok {
		a.pending = append(a.pending, c)
		a.alerts.noteDeleted(c.Units)
	}
	return ok
}

// blastInHand is how far the selected bombs reach, 0 without any.
func blastInHand(units []unitView, picked []bool) (r float64) {
	for i := range units {
		if i < len(picked) && picked[i] && units[i].info.Trigger {
			r = max(r, units[i].info.BlastRadius)
		}
	}
	return r
}

// irradiated reports whether u stands in radiation that hurts already.
func irradiated(s *protocol.Snapshot, u *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	return slices.ContainsFunc(s.Fallouts, func(f protocol.FalloutState) bool {
		return f.Body == u.Body && f.Age > f.Opens && overGround(f.Pos, u.Pos) <= f.Radius+catalog[u.Def].Radius
	})
}

// overGround is the way from a to b over the ground, both planet-local.
func overGround(a, b mathx.Vec3) float64 { return a.Len() * a.AngleTo(b) }

// falloutNear is how many times its radius away from me's own a blast is told of: whoever is that
// close may walk into what it leaves.
const falloutNear = 1.5

// falloutNews tells of somebody else's bomb that has just gone off near something of me's.
func falloutNews(prev, curr *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	last := protocol.WaveID(0) // by ID, and IDs only grow
	if n := len(prev.Fallouts); n > 0 {
		last = prev.Fallouts[n-1].ID
	}
	for i := range curr.Fallouts {
		f := &curr.Fallouts[i]
		if f.ID <= last || f.Owner == me || f.Age > f.Opens {
			continue
		}
		for j := range curr.Units {
			if u := &curr.Units[j]; u.Owner == me && u.Body == f.Body && u.Layer != protocol.LayerOrbital && overGround(f.Pos, u.Pos) < falloutNear*f.Radius {
				what := "%s went off near you"
				if hostile(f.Owner, me) {
					what = "Enemy " + what
				}
				raise(alertNuke, fmt.Sprintf(what, catalog[f.From].Name), protocol.UnitState{Body: f.Body, Pos: f.Pos})
				break
			}
		}
	}
}
