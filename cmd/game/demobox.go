package main

import (
	"fmt"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoBox scripts the G10 screenshot: five tanks and two bot fabricators
// stand in a group by the commander, as if a box had been dragged over them.
// The client then selects them with or without the combat/support filter
// (Config.DemoBox "before" or "after"). Returns the direction to aim the
// camera.
func demoBox(world *sim.World, _ client.Sim, structures bool) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	mix := []protocol.DefID{
		defs.VehicleTank, defs.VehicleTank, defs.VehicleTank, defs.VehicleTank, defs.VehicleTank,
		defs.BotFabricator, defs.BotFabricator,
	}
	if structures { // U7: a building inside the drag box, which must get no ring
		mix = append(mix, defs.BotFactory)
	}
	for i, def := range mix {
		pos, ok := demoLandPoint(world, c.Body, c.Pos, 22+float64(i%4)*9, 0.4+0.35*float64(i/4)+0.12*float64(i%4))
		if !ok || world.SpawnUnit(defs.Get(def), p.ID, c.Body, pos) == nil {
			fmt.Fprintf(os.Stderr, "demo-box: could not spawn %s\n", def)
			return mathx.Vec3{}, false
		}
	}
	return c.Pos.Norm(), true
}
