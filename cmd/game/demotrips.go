package main

import (
	"flag"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

var (
	tripsFlag = flag.Int("demo-trips", 0, "with -ai=false: this many of player 1's ships fly to the moon, and a third as many of the enemy's come from there")
	tripsSide = flag.Float64("demo-trips-side", 1.1, "with -demo-trips: how far around the planet from the moon they start, radians")
	tripsWait = flag.Float64("demo-trips-wait", 2, "with -demo-trips: seconds until they leave")
	tripsOver = flag.Bool("demo-trips-over", false, "with -demo-trips: the camera begins over the ships that leave")
	tripsBody = flag.Int("demo-trips-to", int(sim.MoonID), "with -demo-trips: the body they fly to")
)

// trips gives the orders of -demo-trips when it is time.
type trips struct {
	client.Sim
	tick   int
	orders []protocol.Command
}

func (t *trips) Step(cmds []protocol.Command) {
	if t.tick++; t.tick == int(*tripsWait*sim.TickRate) {
		cmds = append(cmds, t.orders...)
	}
	t.Sim.Step(cmds)
}

// stageTrips puts the ships into orbit. dir is where the camera sees them leave and the
// moon behind.
func stageTrips(w *sim.World, game client.Sim) (g client.Sim, dir mathx.Vec3) {
	there := protocol.BodyID(*tripsBody)
	home, moon := w.Body(1), w.Body(there)
	if moon == nil {
		return game, dir
	}
	to := moon.Pos.Sub(home.Pos).Norm()
	side := mathx.V3(0, 1, 0).Cross(to).Norm()
	kinds := []protocol.DefID{defs.OrbitalFighter, defs.OrbitalFighter, defs.OrbitalTransport, defs.AdvAirFighter, defs.OrbitalLaser}
	put := func(owner protocol.PlayerID, on *sim.Body, over mathx.Vec3, n int) (ids []protocol.EntityID) {
		x := over.AnyPerp().Norm()
		y := over.Cross(x)
		for i := range n {
			r, a := 24*math.Sqrt(float64(i))/on.Radius, 2.399963*float64(i)
			at := over.Add(x.Scale(r * math.Cos(a))).Add(y.Scale(r * math.Sin(a))).Norm()
			ids = append(ids, w.SpawnUnit(defs.Get(kinds[i%len(kinds)]), owner, on.ID, at).ID)
		}
		return ids
	}
	start := to.Scale(math.Cos(*tripsSide)).Add(side.Scale(math.Sin(*tripsSide))).Norm()
	mine := put(1, home, start, *tripsFlag)
	theirs := put(2, moon, to.Neg().Add(side.Scale(-0.8)).Norm(), *tripsFlag/3+1)
	t := &trips{Sim: game, orders: []protocol.Command{
		{Player: 1, Kind: protocol.CmdTransfer, Units: mine, Body: there, Pos: to.Neg().Add(side.Scale(0.7)).Norm()},
		{Player: 2, Kind: protocol.CmdTransfer, Units: theirs, Body: 1, Pos: to.Add(side.Scale(-0.5)).Norm()},
	}}
	game.Step(nil)
	if *tripsOver {
		return t, start
	}
	return t, side.Scale(0.75).Add(mathx.V3(0, 0.55, 0)).Sub(to.Scale(0.35)).Norm()
}
