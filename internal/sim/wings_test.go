package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The Stork picks a tank up and sets it down across its own planet, and goes
// to no other.
func TestStork(t *testing.T) {
	w, base, moon := transportWorld(t)
	st, tank := spawn(t, w, defs.AirTransport, 1, base), spawn(t, w, defs.VehicleTank, 1, at(w, base, 60, 0))
	give(w, st, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
	if !stepUntil(w, 20*TickRate, func() bool { return st.cargo == tank.ID }) {
		t.Fatalf("not loaded: %+v", st.Orders)
	}
	if transfer(w, st, MoonID, moon); st.Body != 1 || st.InTransit() || len(st.Orders) != 0 {
		t.Fatal("it leaves the planet")
	}
	to := at(w, base, -300, 100)
	give(w, st, protocol.Command{Kind: protocol.CmdUnload, Body: 1, Pos: to})
	if !stepUntil(w, 30*TickRate, func() bool { return st.cargo == 0 }) {
		t.Fatal("not set down")
	}
	if b := w.Body(1); tank.Body != 1 || tank.aboard != 0 || surfaceDist(b, tank.Pos, to) > 15 || tank.Pos.Len() > b.Radius*1.1 {
		t.Errorf("the tank is on %d, %.0f from the point", tank.Body, surfaceDist(b, tank.Pos, to))
	}
	// Shot down with a load, both are gone.
	give(w, st, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
	stepUntil(w, 20*TickRate, func() bool { return st.cargo == tank.ID })
	st.Health = 0
	w.Step(nil)
	w.Step(nil)
	if w.Unit(tank.ID) != nil {
		t.Error("the load outlives the Stork")
	}
}

// Sunwings make energy, a Guardian heals an army from above, and the two that
// shoot hit what they are meant for.
func TestWings(t *testing.T) {
	w, base := combatWorld()
	before := defs.Get(defs.AirSolar).Production.Energy
	if before != 175 {
		t.Errorf("a Sunwing makes %.0f energy", before)
	}
	spawn(t, w, defs.AirMender, 1, base)
	tank := spawn(t, w, defs.VehicleAssault, 1, at(w, base, 90, 0))
	plane := spawn(t, w, defs.AirGunship, 1, at(w, base, -90, 0))
	tank.Health, plane.Health = 100, 50
	spawn(t, w, defs.MetalStorage, 1, at(w, base, 0, 400))
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, 60, 400))
	w.Step(nil)
	w.Player(1).Metal.Stored, w.Player(1).Energy.Stored = 9000, 90000
	for range 10 * TickRate {
		w.Step(nil)
	}
	if tank.Health <= 200 || plane.Health <= 100 {
		t.Errorf("healed to %.0f and %.0f", tank.Health, plane.Health)
	}
	far := at(w, base, 900, 0)
	kite, ant := spawn(t, w, defs.AirFighter, 2, at(w, far, 60, 0)), spawn(t, w, defs.VehicleTank, 2, at(w, far, 0, 60))
	kite.Def, ant.Def = harmless(kite.Def), harmless(ant.Def)
	spawn(t, w, defs.AirStrafer, 1, far)
	for range 5 * TickRate {
		w.Step(nil)
	}
	if kite.Health > 0 || ant.Health > 0 {
		t.Errorf("after a Shrike: %.0f and %.0f", kite.Health, ant.Health)
	}
	farther := at(w, base, -900, 0)
	tower := spawn(t, w, defs.DefenseTurret, 2, at(w, farther, 185, 0))
	j := spawn(t, w, defs.AirMissile, 1, farther)
	spawn(t, w, defs.AirScout, 1, at(w, farther, 60, 0))
	for range 12 * TickRate {
		w.Step(nil)
	}
	if tower.Health > 0 || j.Health < j.Def.MaxHealth {
		t.Errorf("after a Harrier: %.0f, and it has %.0f left", tower.Health, j.Health)
	}
}

func harmless(d *defs.Def) *defs.Def {
	c := *d
	c.Weapon = defs.Weapon{}
	return &c
}
