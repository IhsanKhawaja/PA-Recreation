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

// demoAirMaxTicks bounds how long demoAir waits for its units.
const demoAirMaxTicks = 20 * 60 * sim.TickRate

// demoAirTilt is how far (radians) the demo camera direction is from the
// rally point.
const demoAirTilt = 1.0

// demoAir scripts an air-altitude screenshot (G4) before the window opens:
// player 1's commander builds a bot factory and an air factory, both rally
// to the same point, the bot factory makes raiders and the air factory
// fighters and bombers, and the game runs until they have gathered there and
// the air units have climbed to cruise altitude. Commands only, through
// game.Step. It returns a camera direction tilted demoAirTilt off the rally
// point, which puts it near the limb at the default zoom so the height
// difference shows in profile.
func demoAir(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	bots, ok := demoBuildFactory(world, game, c, defs.BotFactory)
	if !ok {
		return mathx.Vec3{}, false
	}
	planes, ok := demoBuildFactory(world, game, c, defs.AirFactory)
	if !ok {
		return mathx.Vec3{}, false
	}
	rally := demoRallyPoint(world, bots)
	game.Step([]protocol.Command{
		{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{bots.ID}, Def: defs.BotRaider, Count: 4, Append: true},
		{Player: p.ID, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{bots.ID}, Body: bots.Body, Pos: rally},
		{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{planes.ID}, Def: defs.AirFighter, Count: 2, Append: true},
		{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{planes.ID}, Def: defs.AirBomber, Count: 2, Append: true},
		{Player: p.ID, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{planes.ID}, Body: planes.Body, Pos: rally},
	})
	for range demoAirMaxTicks {
		nBots, nAir := 0, 0
		for _, u := range game.Snapshot().Units {
			if u.Owner != p.ID {
				continue
			}
			switch u.Def {
			case defs.BotRaider:
				nBots++
			case defs.AirFighter, defs.AirBomber:
				nAir++
			}
		}
		if nBots >= 4 && nAir >= 4 {
			for range 8 * sim.TickRate { // the last one reaches the rally point and cruise altitude
				game.Step(nil)
			}
			up := rally.Norm()
			side := planes.Pos.Norm().ProjectOnPlane(up).Norm()
			if side == (mathx.Vec3{}) {
				side = up.AnyPerp()
			}
			return up.Scale(math.Cos(demoAirTilt)).Add(side.Scale(math.Sin(demoAirTilt))).Norm(), true
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-air: units not built after %d ticks\n", demoAirMaxTicks)
	return mathx.Vec3{}, false
}
