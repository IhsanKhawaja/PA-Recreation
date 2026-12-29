package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestFireButtonAndPace(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	units := []protocol.UnitState{{ID: 1, Def: defs.VehicleTank, Owner: 1, Body: 1, Built: 1}, {ID: 2, Def: defs.BotBomb, Owner: 1, Body: 1, Built: 1},
		{ID: 3, Def: defs.AirFighter, Owner: 1, Body: 1, Built: 1}, {ID: 4, Def: defs.BotFabricator, Owner: 1, Body: 1, Built: 1}, {ID: 5, Def: defs.DefenseTurret, Owner: 1, Body: 1, Built: 1}}
	all := selection{1, 2, 3, 4, 5}
	c, ok := fireCommand(1, all, units, cat)
	if !ok || len(c.Units) != 4 || c.Count != int(protocol.ReturnFire) {
		t.Errorf("first press: %+v %v", c, ok)
	}
	units[0].Fire = protocol.HoldFire
	if c, _ = fireCommand(1, selection{1}, units, cat); c.Count != int(protocol.FireAtWill) {
		t.Errorf("after hold fire: %+v", c)
	}
	if c, _ = fireCommand(1, all, units, cat); c.Count != int(protocol.FireAtWill) {
		t.Errorf("a mixed selection: %+v", c)
	}
	if _, ok = fireCommand(1, selection{4}, units, cat); ok {
		t.Error("a fabricator has nothing to fire")
	}

	move := protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{1, 2, 3}, Body: 1}
	got := keepPace([]protocol.Command{move}, units, cat)
	if len(got) != 2 || len(got[0].Units) != 2 || got[0].Pace != cat[defs.VehicleTank].Speed || len(got[1].Units) != 1 || got[1].Pace != cat[defs.AirFighter].Speed {
		t.Errorf("one move: %+v", got)
	}
	line := []protocol.Command{{Kind: protocol.CmdMove, Units: []protocol.EntityID{1}}, {Kind: protocol.CmdMove, Units: []protocol.EntityID{2}}}
	if got = keepPace(line, units, cat); len(got) != 2 || got[1].Pace != cat[defs.VehicleTank].Speed {
		t.Errorf("a line: %+v", got)
	}
	one := protocol.Command{Kind: protocol.CmdMove, Units: []protocol.EntityID{2}}
	if got = keepPace([]protocol.Command{one}, units, cat); got[0].Pace != 0 {
		t.Errorf("one unit alone: %+v", got)
	}
	am := protocol.Command{Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{1, 2}}
	if got = keepPace([]protocol.Command{am}, units, cat); got[0].Pace != 0 {
		t.Errorf("an attack-move: %+v", got)
	}
}
