package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func sweep(w *World, pos mathx.Vec3, r float64, units ...*Unit) {
	var ids []protocol.EntityID
	for _, u := range units {
		ids = append(ids, u.ID)
	}
	w.Step([]protocol.Command{{Player: units[0].Owner, Kind: protocol.CmdAttack, Units: ids, Body: 1, Pos: pos, Radius: r}})
}

// An army told to clear a circle destroys all of it, and nothing else, and the
// order behind it comes next.
func TestAreaAttack(t *testing.T) {
	w, base := combatWorld()
	var army, in []*Unit
	for i := range 8 {
		army = append(army, spawn(t, w, defs.VehicleTank, 1, at(w, base, -200, float64(i)*14-50)))
	}
	spot := at(w, base, 100, 0)
	for i := range 5 {
		in = append(in, spawn(t, w, defs.MetalExtractor, 2, at(w, base, 80+float64(i)*10, float64(i%2)*30-15)))
	}
	out := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 100, 330))
	sweep(w, spot, 60, army...)
	home := at(w, base, -200, 0)
	give(w, army[0], protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: home, Append: true})
	if s := w.SnapshotFor(1); s.Units[0].OrderQueue[0].Radius != 60 || s.Units[0].OrderQueue[0].Kind != protocol.OrderAttack {
		t.Errorf("shown as %+v", s.Units[0].OrderQueue)
	}
	for range 120 * TickRate {
		w.Step(nil)
	}
	for _, u := range in {
		if u.Health > 0 {
			t.Errorf("%d in the circle has %.0f left", u.ID, u.Health)
		}
	}
	if out.Health < out.Def.MaxHealth {
		t.Error("they attack what is outside")
	}
	for i, u := range army {
		if len(u.Orders) != 0 {
			t.Errorf("tank %d: %+v", i, u.Orders)
		}
	}
	if surfaceDist(w.Body(1), army[0].Pos, home) > 20 {
		t.Error("the move behind it was dropped")
	}
}

// Nothing in sight there: they go and look, and stop. What can't fight or can't
// reach takes no part.
func TestAreaAttackEmpty(t *testing.T) {
	w, base := combatWorld()
	tank, fab, tower := spawn(t, w, defs.VehicleTank, 1, base), spawn(t, w, defs.VehicleFabricator, 1, at(w, base, 0, 40)), spawn(t, w, defs.DefenseTurret, 1, at(w, base, 0, -40))
	far := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 400, 0))
	sweep(w, at(w, base, 400, 0), 50, tank, fab, tower)
	if len(fab.Orders) != 0 {
		t.Error("a fabricator attacks")
	}
	for range 120 * TickRate {
		w.Step(nil)
	}
	if far.Health > 0 || len(tank.Orders) != 0 || len(tower.Orders) != 0 {
		t.Errorf("%.0f left, tank %+v, tower %+v", far.Health, tank.Orders, tower.Orders)
	}
	sweep(w, at(w, base, 0, 300), 50, tank)
	for range 120 * TickRate {
		w.Step(nil)
	}
	if d := surfaceDist(w.Body(1), tank.Pos, at(w, base, 0, 300)); d > 20 || len(tank.Orders) != 0 {
		t.Errorf("looked %.0f away, %+v", d, tank.Orders)
	}
}

// What is switched off makes nothing and costs nothing.
func TestPower(t *testing.T) {
	w, rigger, base := repairWorld(t)
	radar := spawn(t, w, defs.AdvRadar, 1, at(w, base, 0, 200))
	spawn(t, w, defs.AdvPlant, 1, at(w, base, 0, 260))
	f := spawn(t, w, defs.VehicleFactory, 1, at(w, base, 0, 100))
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 30, 0))
	tank.Health = 50
	set := func(on int, units ...*Unit) {
		var ids []protocol.EntityID
		for _, u := range units {
			ids = append(ids, u.ID)
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdPower, Units: ids, Count: on}})
	}
	set(0, rigger, radar, f, tank)
	if tank.off {
		t.Error("a tank has no switch")
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.VehicleTank, Count: 1},
		{Player: 1, Kind: protocol.CmdRepair, Units: []protocol.EntityID{rigger.ID}, Target: tank.ID}})
	eyes, h := len(w.radarEyes(1, nil)), w.Hash()
	for range 5 * TickRate {
		w.Step(nil)
	}
	p := w.Player(1)
	if eyes != 0 || f.build.progress > 0 || tank.Health > 50 || p.upkeep != 0 {
		t.Errorf("switched off: %d radars, factory at %.2f, tank at %.0f, upkeep %.0f", eyes, f.build.progress, tank.Health, p.upkeep)
	}
	if s := w.SnapshotFor(2); len(s.Units) > 0 && s.Units[0].Off {
		t.Error("the enemy sees the switch")
	}
	set(1, rigger, radar, f)
	if w.Hash() == h {
		t.Error("not in the hash")
	}
	for range 5 * TickRate {
		w.Step(nil)
	}
	if len(w.radarEyes(1, nil)) != 1 || f.build.progress == 0 && len(f.Queue) > 0 || tank.Health <= 50 || p.upkeep != radar.Def.EnergyUse {
		t.Errorf("back on: %d radars, factory at %.2f, tank at %.0f, upkeep %.0f", len(w.radarEyes(1, nil)), f.build.progress, tank.Health, p.upkeep)
	}
}
