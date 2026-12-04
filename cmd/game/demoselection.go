package main

import (
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoSelectionMix is what -demo-selection spawns besides the combat units:
// two bot fabricators, an air fabricator and a bot factory, so the
// selection panel (U4) shows a builder group, a group of one and a structure.
var demoSelectionMix = []protocol.DefID{defs.BotFabricator, defs.BotFabricator, defs.AirFabricator, defs.BotFactory}

// demoSelectionCombat are the combat units -demo-selection cycles through.
var demoSelectionCombat = []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.VehicleTank, defs.BotHeavy, defs.VehicleScout}

// demoSelection scripts a selection-panel screenshot (U4) before the window
// opens: next to player 1's commander it spawns (world.SpawnUnit, a
// screenshot-only shortcut like demoOrders) demoSelectionMix plus combat
// units combat units, then runs a few ticks. The client selects every own
// unit (demoSetup's default), commander included. It returns a camera
// direction over the scene.
func demoSelection(world *sim.World, game client.Sim, combat int) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	body, home := c.Body, c.Pos
	spawn := func(def protocol.DefID, dist, bearing float64) bool {
		pos, ok := demoLandPoint(world, body, home, dist, bearing)
		if !ok {
			return false
		}
		if world.SpawnUnit(defs.Get(def), p.ID, body, pos) == nil {
			fmt.Fprintf(os.Stderr, "demo-selection: could not spawn %s\n", def)
			return false
		}
		return true
	}
	for i, def := range demoSelectionMix {
		dist := 30.0
		if def == defs.BotFactory {
			dist = 70
		}
		if !spawn(def, dist, 2.4+float64(i)*0.5) {
			return mathx.Vec3{}, false
		}
	}
	// Combat units in a block on the other side of the commander.
	for i := range combat {
		x := 45 + float64(i%8)*9
		y := float64(i/8-combat/16) * 9
		if !spawn(demoSelectionCombat[i%len(demoSelectionCombat)], math.Hypot(x, y), math.Atan2(y, x)-0.8) {
			return mathx.Vec3{}, false
		}
	}
	for range sim.TickRate / 4 {
		game.Step(nil)
	}
	return home.Norm(), true
}
