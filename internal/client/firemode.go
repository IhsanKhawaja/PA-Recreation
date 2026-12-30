package client

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Fire orders and the pace of a group, as in Planetary Annihilation.

// fireLabels are the button's words for each mode.
var fireLabels = [...]string{protocol.FireAtWill: "Fire at will", protocol.ReturnFire: "Return fire", protocol.HoldFire: "Hold fire"}

// shooters are the selected units and buildings that fire by themselves, and the
// factories, whose units take over their setting.
func shooters(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (ids selection, mode protocol.FireMode, mixed bool) {
	forSelected(sel, units, func(u *protocol.UnitState) {
		if d := catalog[u.Def]; d.WeaponRange <= 0 && (d.Kind != protocol.DefStructure || len(d.Builds) == 0 || d.Magazine > 0) {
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

// keepPace makes the moves and attack-moves of one gesture go at the speed of the slowest unit
// among them that comes along, so that a mixed army arrives as one. What walks,
// what sails, what flies and what orbits each has a pace of its own. A command for several of these becomes one for each.
func keepPace(cmds []protocol.Command, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.Command {
	class := func(id protocol.EntityID, body protocol.BodyID) (int, float64) {
		u := unitWith(units, id)
		if u == nil {
			return 0, 0
		}
		d := catalog[u.Def]
		k := 0
		switch d.Layer {
		case protocol.LayerNaval:
			k = 1
		case protocol.LayerAir:
			k = 2
		case protocol.LayerOrbital:
			k = 3
		}
		if u.Body == 0 || u.Built < 1 || k > 0 && u.Body != body { // on land it may come through a teleporter
			return k, 0
		}
		return k, d.Speed
	}
	var slowest [4]float64
	n := 0
	for _, c := range cmds {
		if c.Kind != protocol.CmdMove && c.Kind != protocol.CmdAttackMove {
			continue
		}
		for _, id := range c.Units {
			if k, v := class(id, c.Body); v > 0 && (slowest[k] == 0 || v < slowest[k]) {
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
		if c.Kind != protocol.CmdMove && c.Kind != protocol.CmdAttackMove {
			out = append(out, c)
			continue
		}
		var parts [4][]protocol.EntityID
		for _, id := range c.Units {
			k, _ := class(id, c.Body)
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
