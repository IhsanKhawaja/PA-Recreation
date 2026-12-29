package client

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Fire orders and the pace of a group, as in Planetary Annihilation.

// fireLabels are the button's words for each mode.
var fireLabels = [...]string{protocol.FireAtWill: "Fire at will", protocol.ReturnFire: "Return fire", protocol.HoldFire: "Hold fire"}

// shooters are the selected units and buildings that fire by themselves.
func shooters(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (ids selection, mode protocol.FireMode, mixed bool) {
	forSelected(sel, units, func(u *protocol.UnitState) {
		if catalog[u.Def].WeaponRange <= 0 {
			return
		}
		mixed = mixed || len(ids) > 0 && u.Fire != mode
		ids, mode = append(ids, u.ID), u.Fire
	})
	return ids, mode, mixed
}

// fireCommand moves the selection on to the next fire mode; a mixed one starts
// over with firing at will.
func fireCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (protocol.Command, bool) {
	ids, mode, mixed := shooters(sel, units, catalog)
	next := mode + 1
	if mixed || !next.Valid() {
		next = protocol.FireAtWill
	}
	return protocol.Command{Player: player, Kind: protocol.CmdFire, Units: ids, Count: int(next)}, len(ids) > 0
}

// keepPace makes the moves of one gesture go at the speed of the slowest unit
// among them, so that a mixed army arrives as one. What walks, what sails and
// what flies each has a pace of its own. A command for several of these becomes one for each.
func keepPace(cmds []protocol.Command, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.Command {
	class := func(id protocol.EntityID) (int, float64) {
		u := unitWith(units, id)
		if u == nil {
			return 0, 0
		}
		d := catalog[u.Def]
		switch d.Layer {
		case protocol.LayerLand:
			return 0, d.Speed
		case protocol.LayerNaval:
			return 1, d.Speed
		}
		return 2, d.Speed
	}
	var slowest [3]float64
	n := 0
	for _, c := range cmds {
		if c.Kind != protocol.CmdMove {
			continue
		}
		for _, id := range c.Units {
			if k, v := class(id); v > 0 && (slowest[k] == 0 || v < slowest[k]) {
				slowest[k] = v
			}
			n++
		}
	}
	if n < 2 {
		return cmds
	}
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind != protocol.CmdMove {
			out = append(out, c)
			continue
		}
		var parts [3][]protocol.EntityID
		for _, id := range c.Units {
			k, _ := class(id)
			parts[k] = append(parts[k], id)
		}
		for k, ids := range parts {
			if len(ids) > 0 {
				p := c
				p.Units, p.Pace = slices.Clone(ids), slowest[k]
				out = append(out, p)
			}
		}
	}
	return out
}

// paced is keepPace, unless Control is held: then everybody goes as fast as they can.
func (a *App) paced(cmds []protocol.Command) []protocol.Command {
	if ctrlDown() {
		return cmds
	}
	return keepPace(cmds, a.curr.Units, a.catalog)
}

// ctrlDown is Control, or Command, which Macs may leave as the only one of the two.
func ctrlDown() bool {
	return eitherDown(rl.KeyLeftControl, rl.KeyRightControl, rl.KeyLeftSuper, rl.KeyRightSuper)
}
