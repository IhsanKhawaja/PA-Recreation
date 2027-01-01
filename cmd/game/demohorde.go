package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"runtime/pprof"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// The horde speed test (docs/measure/MEASURE.md): two armies of the size the
// game is meant for, marching and fighting, timed frame by frame.
var (
	hordeKind   = flag.String("horde", "", "speed test: stage a battle between two huge armies, 'tiny' (500 small units a side), 'bombs' (3,000 Firecrackers a side, blowing up), 'large' (100 a side) or 'titans' (1,000 titan-size units in all)")
	hordeSide   = flag.Int("horde-n", 0, "with -horde: units in each army (0 = the kind's own)")
	hordeOwners = flag.Int("horde-owners", 2, "with -horde: how many players the units belong to, 2 to 32, half of them on each side")
	hordeCam    = flag.String("horde-cam", "army", "with -horde: 'army' (both armies in view), 'front' (over the front line) 'close' (in the thick of it) or 'film' (from one to the other, for clips)")
	hordeDist   = flag.Float64("horde-dist", 0, "with -horde: the camera this many planet radii from the planet's middle instead")
	hordeWarm   = flag.Float64("horde-warm", 0, "with -horde: fight this many seconds before the window opens")
	hordeAI     = flag.Bool("horde-ai", false, "with -horde: the computer opponent commands the enemy army too")
	hordeSelect = flag.Bool("horde-select", false, "with -horde: keep the whole own army selected")
	perfTime    = flag.Float64("perf", 0, "time every frame for this many seconds, print where the time went and quit")
	perfOut     = flag.String("perf-out", "", "with -perf: write the report here too")
	perfSkip    = flag.String("perf-skip", "", "with -perf: leave these out of the picture, to find what they cost (comma-separated: shadows, wide, ground, water, plants, units, wrecks, effects, glow)")
	cpuProfile  = flag.String("cpuprofile", "", "write a CPU profile of the run here")
)

// theHorde is the kind that -horde asks for.
func theHorde() (horde.Kind, error) {
	k, err := horde.Find(*hordeKind)
	k.Owners = min(*hordeOwners, sim.MaxPlayers)
	return k, err
}

// hordeConfig changes the world setup for -horde.
func hordeConfig(cfg *sim.Config) {
	if k, err := theHorde(); err == nil {
		k.Adjust(cfg)
	}
}

// stageHorde puts the armies on w and returns the game that commands them.
func stageHorde(w *sim.World, terrain []protocol.TerrainData, fog bool) client.Sim {
	k, err := theHorde()
	if err == nil {
		staged, err = horde.Stage(w, k, *hordeSide)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	var g client.Sim = staged
	if *hordeAI {
		g = hordeEnemyAI(staged, terrain)
	}
	if *hordeLine {
		g = newHordeLines(g)
	}
	sun := staged.Center.Scale(0.75).Add(staged.Along.Scale(0.35)).Add(staged.Center.Cross(staged.Along).Scale(0.55)).Norm()
	client.LookSunDir = &sun
	for range int(*hordeWarm * sim.TickRate) {
		g.Step(nil)
	}
	stageHordeNuke(staged, g.Step) // demohordenuke.go
	if *hordeBurn > 0 {            // demoburner.go
		g = &hordeBurners{Sim: g, b: staged}
	}
	return playerView(g, fog)
}

// hordeEnemyAI has the computer opponent think for player 2 as well.
func hordeEnemyAI(b *horde.Battle, terrain []protocol.TerrainData) client.Sim {
	home, ok := homeTerrain(terrain)
	if !ok {
		return b
	}
	return ai.NewDriver(b, ai.New(b.Players[1].ID, home))
}

// hordeCatalog adds the test's stand-in units to the client's catalog.
func hordeCatalog(c []protocol.DefInfo) []protocol.DefInfo {
	if staged == nil {
		return c
	}
	return append(c, horde.Infos()...)
}

var staged *horde.Battle

// setupPerf fills cfg for -perf and -horde, and starts the profile. The
// returned function ends it.
func setupPerf(cfg *client.Config) func() {
	if staged != nil || *perfTime > 0 {
		for _, s := range strings.Split(*perfSkip, ",") {
			if s != "" && s != "none" && !slices.Contains(client.PerfParts, s) {
				fmt.Fprintf(os.Stderr, "-perf-skip: no part %q, only %s\n", s, strings.Join(client.PerfParts, ", "))
				os.Exit(2)
			}
		}
		p := &client.PerfConfig{Path: *perfOut, Seconds: *perfTime, Label: *hordeKind + " " + *hordeCam, Select: *hordeSelect, Skip: strings.Split(*perfSkip, ",")}
		if staged != nil {
			p.Look, p.Tilt = staged.Center, staged.Along
			army := math.Min(staged.Angle, 1.25) // far enough for the whole battlefield, over the horizon at most
			far := math.Max(1.5, math.Cos(army)+math.Sin(army)/math.Tan(20*math.Pi/180))
			near := map[string][2]float64{"tiny": {1.14, 1.3}, "bombs": {1.14, 1.3}, "large": {1.2, 1.35}, "titans": {1.24, 1.6}}[*hordeKind]
			switch *hordeCam {
			case "close":
				p.Dist = near[0]
			case "front":
				p.Dist = near[1]
			case "film":
				p.Film = []float64{far, far, near[1], near[0], near[0], near[1], far}
			default:
				p.Dist = far
			}
			if *hordeDist > 0 {
				p.Dist, p.Film = *hordeDist, nil
			}
		}
		cfg.Perf = p
	}
	if *cpuProfile == "" {
		return func() {}
	}
	f, err := os.Create(*cpuProfile)
	if err == nil {
		err = pprof.StartCPUProfile(f)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return func() {}
	}
	return func() { pprof.StopCPUProfile(); f.Close() }
}
