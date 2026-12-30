package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// demoGraphs plays a whole match first, for a look at what comes after one.
var demoGraphs = flag.String("demo-graphs", "", `the computer plays every side to the end first (about ten seconds): "end" shows how it ended, "page" the graphs; use with -demo-players 2 to 4`)

// demoGraphsMaxTicks is when a match that doesn't end is given up.
const demoGraphsMaxTicks = 60 * 60 * sim.TickRate

// playedOut is w's match once it is over.
func playedOut(w *sim.World, terrain []protocol.TerrainData) client.Sim {
	g := bothAI(w, terrain)
	for range demoGraphsMaxTicks {
		if over, _, _ := w.GameOver(); over {
			return g
		}
		g.Step(nil)
	}
	fmt.Fprintln(os.Stderr, "demo-graphs: no end after an hour; try another -seed")
	return g
}
