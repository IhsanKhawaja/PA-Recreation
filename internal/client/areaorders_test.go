package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestPowerAndAreaAttackCommands(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	units := []protocol.UnitState{
		{ID: 1, Def: defs.VehicleTank, Owner: 1, Built: 1, Body: 1}, {ID: 2, Def: defs.Radar, Owner: 1, Built: 1, Body: 1},
		{ID: 3, Def: defs.VehicleFactory, Owner: 1, Built: 1, Body: 1, Off: true}, {ID: 4, Def: defs.VehicleTank, Owner: 1, Built: 0.5, Body: 1},
	}
	c, mixed, ok := powerCommand(1, selection{1, 2}, units, cat)
	if !ok || mixed || c.Count != 0 || len(c.Units) != 1 || c.Units[0] != 2 {
		t.Errorf("a tank and a radar: %+v", c)
	}
	if c, mixed, _ = powerCommand(1, selection{2, 3}, units, cat); !mixed || c.Count != 1 {
		t.Errorf("one off, one on: %+v", c)
	}
	if _, _, ok = powerCommand(1, selection{1}, units, cat); ok {
		t.Error("a tank has no switch")
	}
	c, ok = areaAttackCommand(1, selection{1, 2, 3, 4}, units, cat, 1, mathx.V3(0, 500, 0), 60, true)
	if !ok || len(c.Units) != 1 || c.Units[0] != 1 || c.Radius != 60 || !c.Append || c.Target != 0 {
		t.Errorf("area attack: %+v", c)
	}
	if _, ok = areaAttackCommand(1, selection{2}, units, cat, 1, mathx.V3(0, 500, 0), 60, false); ok {
		t.Error("a radar attacks")
	}
}
