package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Everything that can be on a map is on exactly one tab, and nothing else.
func TestSandboxTabs(t *testing.T) {
	_, _, cat := buildWorld(t, 1)
	tabs := sandboxKinds(cat)
	on := map[protocol.DefID]string{}
	for _, tab := range tabs {
		if len(tab.menu) > 30 {
			t.Errorf("%d on %s", len(tab.menu), tab.def.Name)
		}
		t.Log(tab.def.Name, len(tab.menu))
		for _, d := range tab.menu {
			if on[d.ID] != "" {
				t.Errorf("%s twice", d.ID)
			}
			on[d.ID] = tab.def.Name
		}
	}
	for id, want := range map[protocol.DefID]string{defs.BotRaider: "Bots", defs.VehicleTank: "Tanks", defs.AirBomber: "Air", defs.EnergyPlant: "Base",
		defs.OrbitalFighter: "Orbit", defs.Commander: ""} {
		if on[id] != want {
			t.Errorf("%s is on %q, not %q", id, on[id], want)
		}
	}
	for id, d := range cat {
		if on[id] == "" && id != defs.Commander && !d.Ammo && d.Lifetime == 0 && d.Becomes == "" {
			t.Errorf("%s is nowhere", id)
		}
	}
}

func TestClearSide(t *testing.T) {
	units := []protocol.UnitState{{ID: 1, Def: commanderDef, Owner: 2}, {ID: 2, Def: "raider", Owner: 2}, {ID: 3, Def: "raider", Owner: 1}}
	if c, ok := clearSide(units, 2); !ok || len(c.Units) != 1 || c.Units[0] != 2 {
		t.Errorf("%+v", c)
	}
	if _, ok := clearSide(units[:1], 2); ok {
		t.Error("nothing to clear")
	}
}
