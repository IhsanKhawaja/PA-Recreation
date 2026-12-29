package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Repair orders: a circle from the Repair button, or a right click on a damaged
// building with builders selected. Units heal beside a builder that follows them.

// damaged reports whether u is finished and has lost health.
func damaged(u *protocol.UnitState) bool { return u.Built >= 1 && u.Health < u.MaxHealth }

// heals reports whether a right click on own unit h by builders heals it: a
// damaged building, unless it is a teleporter they could go through.
func heals(h *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	d := catalog[h.Def]
	return damaged(h) && d.Kind == protocol.DefStructure && (!d.Teleporter || h.Link == 0)
}

// repairCommand tells the selection's builders to heal everything damaged in
// the circle (center, radius) on body.
func repairCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool) (protocol.Command, bool) {
	c, ok := reclaimCommand(player, sel, units, catalog, body, center, radius, appendIt) // the same builders and circle
	c.Kind = protocol.CmdRepair
	return c, ok
}

// repairStructure is a right click on own building h by builders: they heal it,
// and then help it if it is a factory.
func repairStructure(player protocol.PlayerID, builders []protocol.EntityID, h *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, appendIt bool) []protocol.Command {
	cmds := []protocol.Command{{Player: player, Kind: protocol.CmdRepair, Units: builders, Target: h.ID, Append: appendIt}}
	if assistable(*h, catalog) {
		cmds = append(cmds, protocol.Command{Player: player, Kind: protocol.CmdAssist, Units: builders, Target: h.ID, Append: true})
	}
	return cmds
}
