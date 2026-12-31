package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/tight"
)

// Crowded bases and narrow gaps to look at (internal/tight), for pictures and clips of
// how units find their way.
var (
	tightFlag = flag.String("tight", "", "stage units in a tight place: film, "+strings.Join(tight.Names, ", "))
	tightDist = flag.Float64("tight-dist", 1.7, "with -tight: how far out the camera is, in planet radii")
)

var tightStage *tight.Stage

// tightConfig changes the world setup for -tight film: the units that walk are an ally's.
func tightConfig(cfg *sim.Config) {
	if *tightFlag == "film" {
		cfg.Teams = []uint8{1, 1}
	}
}

// stageTight puts the stage on w and the camera over it.
func stageTight(w *sim.World, terrain []protocol.TerrainData, fog bool) client.Sim {
	s, err := tight.Over(*tightFlag, w, w.Config().Seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	tightStage = s
	for i := range terrain { // the stage has made it flat
		if td, ok := w.Terrain(terrain[i].Body); ok {
			terrain[i] = td
		}
	}
	return playerView(s, fog)
}

// lookAtTight hangs the camera over the stage.
func lookAtTight(cfg *client.Config) {
	if tightStage != nil {
		cfg.Perf = &client.PerfConfig{Look: tightStage.Center, Tilt: tightStage.Center.Cross(tightStage.Along), Dist: *tightDist}
	}
}
