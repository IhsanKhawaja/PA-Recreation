package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// What walks into a teleporter linked to a Corona comes out on the ground below
// it, on whatever planet that is over; nobody goes back that way.
func TestCorona(t *testing.T) {
	w, base, moon := transportWorld(t)
	g := spawn(t, w, defs.Teleporter, 1, at(w, base, 60, 0))
	for i := range 3 {
		spawn(t, w, defs.AdvPlant, 1, at(w, base, 0, 200+60*float64(i)))
	}
	h := spawn(t, w, defs.OrbitalTitan, 1, base)
	second := spawn(t, w, defs.OrbitalTitan, 1, at(w, base, 0, -200))
	give(w, h, protocol.Command{Kind: protocol.CmdLink, Target: second.ID})
	if h.gate.link != 0 {
		t.Fatal("two in orbit are linked")
	}
	give(w, h, protocol.Command{Kind: protocol.CmdLink, Target: g.ID})
	transfer(w, h, MoonID, moon)
	w.Step(nil)
	if h.InTransit() && g.gate.open {
		t.Error("open while it is between the planets")
	}
	if !stepUntil(w, 90*TickRate, func() bool { return h.Body == MoonID && g.gate.open }) {
		t.Fatalf("on %d, open %v", h.Body, g.gate.open)
	}
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 100, 0))
	// A plain move to the moon finds the way by itself.
	to := at(w, h.Pos.Norm(), 40, 0)
	give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: to})
	if !stepUntil(w, 40*TickRate, func() bool { return tank.Body == MoonID }) {
		t.Fatalf("not there: %+v", tank.Orders)
	}
	if b := w.Body(MoonID); tank.Pos.Len() > b.Radius*1.15 || surfaceDist(b, tank.Pos, h.Pos) > 25 {
		t.Errorf("came out at %.0f, %.0f from below it", tank.Pos.Len(), surfaceDist(b, tank.Pos, h.Pos))
	}
	give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: base})
	for range 5 * TickRate {
		w.Step(nil)
	}
	if tank.Body != MoonID {
		t.Error("it went back through the Corona")
	}
}

// An orbital fabricator builds one, and it fights.
func TestCoronaBuilt(t *testing.T) {
	w, base := combatWorld()
	fab := spawn(t, w, defs.OrbitalFab, 1, base)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{fab.ID}, Def: defs.OrbitalTitanFrame, Body: 1, Pos: at(w, base, 40, 0)}})
	var f *Unit
	if !stepUntil(w, 10*TickRate, func() bool {
		for _, u := range w.Units {
			if u.Def.ID == defs.OrbitalTitanFrame {
				f = u
			}
		}
		return f != nil
	}) {
		t.Fatal("not begun")
	}
	spawn(t, w, defs.MetalStorage, 1, at(w, base, 0, 300))
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, 60, 300))
	w.Step(nil)
	w.Player(1).Metal.Stored, w.Player(1).Energy.Stored = 1500, 45000
	f.Built, f.Health = 0.9995, f.Def.MaxHealth
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 60, 30))
	for range 20 * TickRate {
		w.Step(nil)
	}
	if f.Def.ID != defs.OrbitalTitan || plant.Health >= plant.Def.MaxHealth {
		t.Errorf("it is a %s, the plant has %.0f", f.Def.ID, plant.Health)
	}
}
