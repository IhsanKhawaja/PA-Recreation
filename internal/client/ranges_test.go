package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Selected turrets get a circle each, and one in hand gets its own and those of the
// neighbors it would overlap with, never an enemy's.
func TestReachRings(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	turret, none := cat[defs.DefenseTurret], protocol.DefInfo{}
	r := turret.WeaponRange
	at := func(def protocol.DefID, x float64, owner protocol.PlayerID) unitView {
		return unitView{info: cat[def], state: protocol.UnitState{Def: def, Owner: owner, Body: 1, Pos: mathx.Vec3{X: x, Y: 500}}}
	}
	units := []unitView{at(defs.DefenseTurret, 0, localPlayer), at(defs.MetalExtractor, 10, localPlayer), at(defs.DefenseTurret, 0.5*r, localPlayer),
		at(defs.DefenseTurret, 0.6*r, localPlayer+1), at(defs.DefenseTurret, 9*r, localPlayer), at(defs.VehicleTank, 20, localPlayer)}
	got := reachRings(nil, units, []bool{true, true, false, false, false, true}, &none, nil, 0)
	if len(got) != 1 || got[0].at.X != 0 || got[0].r != r || got[0].faint {
		t.Errorf("selected: %+v", got)
	}
	got = reachRings(nil, units, nil, &turret, []mathx.Vec3{{X: 0.4 * r, Y: 500}}, 1)
	if len(got) != 3 || got[0].faint || !got[1].faint || !got[2].faint || got[1].at.X != 0.5*r || got[2].at.X != 0 {
		t.Errorf("placing: %+v", got)
	}
	many := make([]mathx.Vec3, 100)
	for i := range many {
		many[i] = mathx.Vec3{X: float64(i), Y: 500}
	}
	if got = reachRings(nil, units, nil, &turret, many, 1); len(got) > maxReaches {
		t.Errorf("%d circles for a line", len(got))
	}
	for id, some := range map[protocol.DefID]bool{defs.AATurret: true, defs.AntiNuke: true, defs.AdvArtillery: true, defs.MetalExtractor: false, defs.NukeLauncher: false, defs.UnitCannon: false, defs.VehicleTank: false, defs.Commander: false} {
		if d := cat[id]; (reachOf(&d) > 0) != some {
			t.Errorf("%s reaches %v", id, reachOf(&d))
		}
	}
}
