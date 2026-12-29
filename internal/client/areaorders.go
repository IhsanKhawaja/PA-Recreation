package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// powerCommand switches the selected builders, factories, radars, jammers and
// teleporters off, so that they use no metal or energy, or on again if any of
// them is off (mixed: not all of them are). ok is false without any.
func powerCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (cmd protocol.Command, mixed, ok bool) {
	cmd = protocol.Command{Player: player, Kind: protocol.CmdPower}
	off := 0
	forSelected(sel, units, func(u *protocol.UnitState) {
		if d := catalog[u.Def]; d.BuildRate > 0 || d.EnergyUse > 0 {
			cmd.Units = append(cmd.Units, u.ID)
			if u.Off {
				off++
			}
		}
	})
	if off > 0 {
		cmd.Count = 1
	}
	return cmd, off > 0 && off < len(cmd.Units), len(cmd.Units) > 0
}

// areaAttackCommand has the armed units of the selection destroy what is in the
// circle (center, radius) on body.
func areaAttackCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool) (protocol.Command, bool) {
	cmd := protocol.Command{Player: player, Kind: protocol.CmdAttack, Body: body, Pos: center, Radius: radius, Append: appendIt}
	forSelected(sel, units, func(u *protocol.UnitState) {
		if catalog[u.Def].WeaponRange > 0 && u.Built >= 1 {
			cmd.Units = append(cmd.Units, u.ID)
		}
	})
	return cmd, len(cmd.Units) > 0 && body != 0 && radius > 0 && center != (mathx.Vec3{})
}
