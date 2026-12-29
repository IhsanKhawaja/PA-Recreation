package sim

import (
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// A Welder heals what is damaged within reach by itself, one after the other,
// standing or walking, and goes nowhere for it. A Rigger does nothing unasked.
func TestWelderTends(t *testing.T) {
	w, rigger, base := repairWorld(t)
	welder := spawn(t, w, defs.BotMender, 1, at(w, base, 0, 12))
	near := spawn(t, w, defs.VehicleTank, 1, at(w, base, 30, 0))
	other := spawn(t, w, defs.VehicleTank, 1, at(w, base, -30, 0))
	far := spawn(t, w, defs.VehicleTank, 1, at(w, base, 200, 0))
	for _, u := range []*Unit{near, other, far} {
		u.Health = u.Def.MaxHealth / 2
	}
	from := welder.Pos
	for range 20 * TickRate {
		w.Step(nil)
	}
	if near.Health < near.Def.MaxHealth || other.Health < other.Def.MaxHealth {
		t.Errorf("still damaged: %.0f and %.0f", near.Health, other.Health)
	}
	if far.Health > far.Def.MaxHealth/2 || welder.Pos.Sub(from).Len() > 1 {
		t.Error("it left its place")
	}
	if rigger.mending != 0 {
		t.Error("the Rigger heals unasked")
	}

	near.Health = near.Def.MaxHealth / 2
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{welder.ID}, Body: 1, Pos: at(w, base, 60, 0)}})
	walked := false
	for range 6 * TickRate {
		w.Step(nil)
		walked = walked || welder.mending == near.ID && len(welder.Orders) > 0 && welder.moving()
	}
	if !walked || near.Health < near.Def.MaxHealth {
		t.Errorf("healing on the way: %v, %.0f", walked, near.Health)
	}
}

// Its build orders come first.
func TestWelderBuildsFirst(t *testing.T) {
	w, _, base := repairWorld(t)
	welder := spawn(t, w, defs.BotMender, 1, at(w, base, 0, 12))
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 30, 0))
	tank.Health = 1
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{welder.ID}, Def: defs.Teleporter, Body: 1, Pos: at(w, base, 0, 50)}})
	for range 2 * TickRate {
		w.Step(nil)
	}
	if tank.Health != 1 || welder.building == 0 {
		t.Errorf("health %.0f, building %d", tank.Health, welder.building)
	}
}

// A gas rig goes over a gas giant and nowhere else, makes metal and energy, and
// takes what is near it in orbit along when it dies, but nothing below.
func TestGasRig(t *testing.T) {
	w, base := flatWorld()
	rig := defs.Get(defs.GasRig)
	if w.CanPlace(1, rig, 1, base) {
		t.Error("a gas rig over solid ground")
	}
	w.Bodies[0].Terrain = planet.Generate(rand.New(rand.NewPCG(1, 1)), planet.Params{Radius: 500, Subdiv: 4, Kind: protocol.KindGas})
	if !w.CanPlace(1, rig, 1, base) {
		t.Fatal("no gas rig over a gas giant")
	}
	if w.CanPlace(1, defs.Get(defs.EnergyPlant), 1, base) {
		t.Error("an energy plant on a gas giant")
	}
	r := spawn(t, w, defs.GasRig, 1, base)
	near, plane := spawn(t, w, defs.OrbitalFab, 1, at(w, base, 40, 0)), spawn(t, w, defs.AirFighter, 1, base)
	w.Step(nil)
	if i := w.Players[0].Metal.Income; i < 30 {
		t.Errorf("metal income %v", i)
	}
	r.Health = 0
	w.Step(nil)
	if near.Health > 0 || plane.Health <= 0 {
		t.Errorf("the explosion left %v in orbit and %v below", near.Health, plane.Health)
	}
}
