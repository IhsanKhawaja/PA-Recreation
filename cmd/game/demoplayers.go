package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoPlayers is the number of players when the game starts without the setup
// screen (MN-2), e.g. -demo-players 4 -demo-battle.
var demoPlayers = flag.Int("demo-players", 0, "players without the setup screen, 2 to 4 (0 = 2), for screenshots")

// demoColors shows every player's color in one picture.
var demoColors = flag.Bool("demo-colors", false, "with -screenshot: AI plays every side until units of all players are near one spot, camera aimed at it (MN-2; use with -demo-players 4 -fog=false)")

const (
	demoColorsMaxTicks = 20 * 60 * sim.TickRate
	demoColorsMin      = 3  // units and structures wanted from every player
	demoColorsAngle    = 40 // degrees around the spot
)

// runDemoColors plays every side of w with the AI until demoColorsMin units of
// every player are within demoColorsAngle of one spot on the home planet. It
// returns the game and the direction of the spot.
func runDemoColors(w *sim.World, terrain []protocol.TerrainData) (client.Sim, mathx.Vec3, bool) {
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
