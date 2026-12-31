package client

import (
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Reclaiming what still stands (sim/takeapart.go): with C pressed a click on an own
// unit or building, or an enemy's, has the builders take it apart. A drag, and a
// click beside it, are the circle of wreckage as before.

// takeable reports whether player's builders can take u apart.
func takeable(u *protocol.UnitState, player protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) bool {
	d := catalog[u.Def]
	return (u.Owner == player || hostile(u.Owner, player)) && u.Def != commanderDef && d.Cost.Metal > 0 && d.Layer != protocol.LayerAir && u.Body != 0
}

// takeCommand tells the selection's builders to take t apart; a builder that is t itself stays out.
func takeCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, t protocol.EntityID, appendIt bool) (protocol.Command, bool) {
	var ids []protocol.EntityID
	for _, id := range reclaimers(sel, units, catalog) {
		if id != t {
			ids = append(ids, id)
		}
	}
	return protocol.Command{Player: player, Kind: protocol.CmdReclaim, Units: ids, Target: t, Append: appendIt}, len(ids) > 0
}

// takeHint says what a click on u brings.
func takeHint(u *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) string {
	d := catalog[u.Def]
	left := 0.5 * d.Cost.Metal
	if d.MaxHealth > 0 {
		left *= min(1, max(0, u.Health/d.MaxHealth))
	}
	whose := "your"
	if hostile(u.Owner, localPlayer) {
		whose = "the enemy's"
	}
	return fmt.Sprintf("RECLAIM: take %s %s apart for %d metal", whose, d.Name, int(math.Round(left)))
}

// hoveredTakeable is what is under the cursor if it can be taken apart, or nil.
func (a *App) hoveredTakeable() *protocol.UnitState {
	if a.hoverUnit < 0 {
		return nil
	}
	if u := &a.units[a.hoverUnit].state; takeable(u, localPlayer, a.catalog) {
		return u
	}
	return nil
}

// dismantle gives the order for t.
func (a *App) dismantle(t protocol.EntityID, shift bool) {
	in := &a.input
	in.patrol = patrolDrag{}
	if cmd, ok := takeCommand(localPlayer, in.sel, a.curr.Units, a.catalog, t, shift); ok {
		a.pending = append(a.pending, cmd)
	}
	in.orderGiven(shift)
}

// apart adds what player's own builders are at work on taking apart to dst: that is
// no attack (alerts.go).
func apart(dst []protocol.EntityID, units []protocol.UnitState, player protocol.PlayerID) []protocol.EntityID {
	for i := range units {
		if u := &units[i]; u.Reclaiming != 0 && u.Owner == player {
			dst = append(dst, u.Reclaiming)
		}
	}
	return dst
}
