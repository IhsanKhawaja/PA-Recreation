package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A jammer hides what is its owner's from enemy radar while it has energy, and
// from nobody's eyes.
func TestJammer(t *testing.T) {
	w, _, enemy := radarWorld(t)
	enemy(300, 0, defs.BotFabricator)
	enemy(0, 400, defs.BotFabricator)
	near := enemy(60, 0, defs.BotFabricator)
	see(w)
	if b := w.SnapshotFor(1).Blips; len(b) != 2 {
		t.Fatalf("setup: %d blips", len(b))
	}
	j := enemy(320, 0, defs.VehicleJammer)
	for range 2 {
		enemy(320, 40, defs.EnergyPlant)
	}
	see(w)
	if b := w.SnapshotFor(1).Blips; len(b) != 1 {
		t.Errorf("%d blips, want only the one far from the jammer", len(b))
	}
	gun := spawn(t, w, defs.AdvArtillery, 1, j.Pos)
	gun.Built = 0.5
	if w.spotted(gun, j) && !w.unitVisibleTo(1, j) {
		t.Error("the jammer itself is found")
	}
	gun.Health = 0
	if !w.unitVisibleTo(1, near) {
		t.Error("jamming hides nothing from sight")
	}
	for _, u := range w.Units {
		if u.Def.ID == defs.EnergyPlant && u.Owner == 2 {
			u.Health = 0
		}
	}
	w.Players[1].Energy.Stored = 0
	if d := commander(w, 1); d != nil {
		d.Health = d.Def.MaxHealth
	}
	w.Players[1].Energy.Income = 0
	see(w)
	if w.Players[1].Energy.Income < j.Def.EnergyUse*RadarSupply && len(w.SnapshotFor(1).Blips) < 3 {
		t.Error("without energy it still hides them")
	}
}

// Walls are shot at last, but not spared.
func TestWallsLast(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	wall := spawn(t, w, defs.Wall, 2, at(w, base, 30, 0))
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 0, 80))
	for range 30 {
		w.Step(nil)
	}
	if tank.combat.target != plant.ID {
		t.Errorf("it aims at %d, want the plant %d behind the wall %d", tank.combat.target, plant.ID, wall.ID)
	}
	plant.Health = 0
	for range 40 {
		w.Step(nil)
	}
	if tank.combat.target != wall.ID {
		t.Error("with nothing else there it leaves the wall alone")
	}
}

// The Reckoner drives up to what it is told to attack and takes it, itself and
// its friends along. Shot, it goes off where it is.
func TestReckoner(t *testing.T) {
	w, base := combatWorld()
	bomb := spawn(t, w, defs.VehicleNuke, 1, base)
	tower := spawn(t, w, defs.AdvTurret, 2, at(w, base, 90, 0))
	friend := spawn(t, w, defs.VehicleTank, 1, at(w, base, 20, 30))
	attack(w, bomb, tower, false)
	for range 20 * TickRate {
		w.Step(nil)
	}
	if w.Unit(bomb.ID) != nil || w.Unit(tower.ID) != nil || w.Unit(friend.ID) != nil {
		t.Error("somebody is still there")
	}
	shot := spawn(t, w, defs.VehicleNuke, 1, base)
	near := spawn(t, w, defs.BotRaider, 1, at(w, base, 100, 0))
	shot.Health = 0
	w.Step(nil)
	w.Step(nil)
	if w.Unit(near.ID) != nil {
		t.Error("shot, it doesn't go off")
	}
}

// The Adjutant builds and fights, and stays where it is put.
func TestAdjutant(t *testing.T) {
	w, _, base := repairWorld(t)
	a := spawn(t, w, defs.BotAdjutant, 1, at(w, base, 0, 12))
	foe := spawn(t, w, defs.VehicleTank, 2, at(w, base, 80, 0))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{a.ID}, Def: defs.EnergyPlant, Body: 1, Pos: at(w, base, 0, 40)}})
	from := a.Pos
	for range 8 * TickRate {
		w.Step(nil)
	}
	if w.Unit(foe.ID) != nil {
		t.Error("it leaves the tank alone")
	}
	if built(w, defs.EnergyPlant, 1) == nil {
		t.Error("no plant")
	}
	if a.Pos.Sub(from).Len() > 60 {
		t.Error("it ran off")
	}
}

// A closed ring of walls holds an army up until it has shot its way through.
func TestArmyBreaksWalls(t *testing.T) {
	w, base := combatWorld()
	const n = 38 // side by side at a radius of 50
	for i := range n {
		a := float64(i) * 2 * math.Pi / n
		spawn(t, w, defs.Wall, 2, at(w, base, 50*math.Cos(a), 50*math.Sin(a)))
	}
	plant := spawn(t, w, defs.EnergyPlant, 2, base)
	var ids []protocol.EntityID
	for i := range 40 {
		ids = append(ids, spawn(t, w, defs.VehicleTank, 1, at(w, base, -220-float64(i/8)*13, float64(i%8)*13-45)).ID)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: base}})
	for range 60 * TickRate {
		w.Step(nil)
	}
	if plant.Health > 0 {
		t.Errorf("the plant has %.0f left", plant.Health)
	}
	for range 60 * TickRate {
		w.Step(nil)
	}
	in := 0
	for _, id := range ids {
		if u := w.Unit(id); u != nil && u.Pos.Sub(plant.Pos).Len() < 60 {
			in++
		}
	}
	if in < 5 {
		t.Errorf("only %d tanks got in", in)
	}
}
