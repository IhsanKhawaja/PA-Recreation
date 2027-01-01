package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoPlayers is the number of players when the game starts without the setup
// screen (MN-2), e.g. -demo-players 4 -demo-battle.
var demoPlayers = flag.Int("demo-players", 0, "players without the setup screen, 2 to 32 (0 = 2), for screenshots")

// demoColors shows every player's color in one picture.
var demoColors = flag.Bool("demo-colors", false, "with -screenshot: AI plays every side until units of all players are near one spot, camera aimed at it (MN-2; use with -demo-players 4 -fog=false). With more than 4 players, a row of units of each instead")

const (
	demoColorsMaxTicks = 20 * 60 * sim.TickRate
	demoColorsMin      = 3  // units and structures wanted from every player
	demoColorsAngle    = 40 // degrees around the spot
)

// runDemoColors plays every side of w with the AI until demoColorsMin units of
// every player are within demoColorsAngle of one spot on the home planet. It
// returns the game and the direction of the spot.
func runDemoColors(w *sim.World, terrain []protocol.TerrainData) (client.Sim, mathx.Vec3, bool) {
	if len(w.Players) > 4 { // never that many near one spot
		dir := lineUpColors(w)
		return w, dir, true
	}
	g := bothAI(w, terrain)
	near := math.Cos(demoColorsAngle * math.Pi / 180)
	for tick := 1; tick <= demoColorsMaxTicks; tick++ {
		g.Step(nil)
		if over, _, _ := w.GameOver(); over {
			break
		}
		if tick%200 != 0 {
			continue
		}
		var best mathx.Vec3
		bestN := 0
		for _, c := range w.Units {
			if c.Body != 1 {
				continue
			}
			dir := c.Pos.Norm()
			n := make([]int, len(w.Players)+1)
			for _, u := range w.Units {
				if u.Body == 1 && u.Pos.Norm().Dot(dir) >= near {
					n[u.Owner]++
				}
			}
			least := n[1]
			for _, v := range n[2:] {
				least = min(least, v)
			}
			if least > bestN {
				best, bestN = dir, least
			}
		}
		if bestN >= demoColorsMin {
			return g, best, true
		}
	}
	fmt.Fprintln(os.Stderr, "demo-colors: the players never got close enough together; try another -seed")
	return g, mathx.Vec3{}, false
}

// lineUpColors puts a row of units and a tower of every player on open ground, that don't
// shoot, and returns the middle.
func lineUpColors(w *sim.World) mathx.Vec3 {
	b := w.Bodies[0]
	const between, apart = 13.0, 15.0
	row := []protocol.DefID{defs.DefenseTurret, defs.VehicleTank, defs.BotHeavy, defs.BotRaider, defs.VehicleTank, defs.BotFabricator}
	place := func(at mathx.Vec3, x, z float64) mathx.Vec3 {
		north := mathx.V3(0, 1, 0).ProjectOnPlane(at).Norm()
		return at.Add(north.Cross(at).Scale(x / b.Radius)).Add(north.Scale(z / b.Radius)).Norm()
	}
	t, least, best := b.Terrain, math.Inf(1), mathx.Vec3{}
	for i := 0; i < len(t.Cells); i += 5 { // the flattest place
		if math.Abs(t.Cells[i].Y) > 0.8 {
			continue
		}
		lo, hi := math.Inf(1), 0.0
		for x := -70.0; x <= 70; x += 20 {
			for z := -50.0; z <= 50; z += 20 {
				c := t.CellAtFrom(place(t.Cells[i], x, z), int32(i))
				if !t.Walkable(c) {
					hi = math.Inf(1)
				}
				lo, hi = math.Min(lo, t.Heights[c]), math.Max(hi, t.Heights[c])
			}
		}
		if hi-lo < least {
			best, least = t.Cells[i], hi-lo
		}
	}
	var hold []protocol.Command
	for i, p := range w.Players {
		var ids []protocol.EntityID
		for k, id := range row {
			at := place(best, (float64(i)-float64(len(w.Players)-1)/2)*apart, (float64(k)-float64(len(row)-1)/2)*between)
			ids = append(ids, w.SpawnUnit(defs.Get(id), p.ID, 1, at).ID)
		}
		hold = append(hold, protocol.Command{Player: p.ID, Kind: protocol.CmdFire, Units: ids, Count: int(protocol.HoldFire)})
	}
	w.Step(hold)
	return best
}
