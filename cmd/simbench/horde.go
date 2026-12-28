package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

var (
	hordeKinds = flag.String("horde", "", `time battles between huge armies: "tiny", "large", "titans", or several with commas (internal/horde)`)
	hordeSide  = flag.Int("horde-n", 0, "with -horde: units in each army (0 = the kind's own)")
	hordeProf  = flag.String("cpuprofile", "", "with -horde: write a CPU profile here")
)

// runHordes times every tick of -ticks (at most a minute's worth) of each
// horde battle: the simulation, and the snapshot player 1's client gets.
func runHordes(out io.Writer, seed uint64, ticks int, aiPlayers string) error {
	if *hordeProf != "" {
		f, err := os.Create(*hordeProf)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			return err
		}
		defer pprof.StopCPUProfile()
	}
	fmt.Fprintf(out, "%-8s %6s %6s %6s | %-31s | %-15s | %9s %7s  %s\n", "horde", "units", "shots", "fresh", "ms per tick: mean  p50  p99  max", "snapshot mean/max", "KB/tick", "GCs", "hash")
	for _, name := range strings.Split(*hordeKinds, ",") {
		k, err := horde.Find(name)
		if err != nil {
			return err
		}
		cfg := sim.DefaultConfig()
		cfg.Seed, cfg.Moon, cfg.Sun, cfg.Cliffs = seed, true, true, true
		k.Adjust(&cfg)
		b, err := horde.Stage(sim.New(cfg), k, *hordeSide)
		if err != nil {
			return err
		}
		var game ai.Sim = b
		if aiPlayers != "" {
			if game, err = withAIOver(b, b.World, aiPlayers); err != nil {
				return err
			}
		}
		n := max(1, min(ticks, 60*sim.TickRate))
		step, snap := make([]float64, 0, n), make([]float64, 0, n)
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		shots := 0
		for range n {
			t0 := time.Now()
			game.Step(nil)
			t1 := time.Now()
			b.SnapshotFor(1)
			step = append(step, t1.Sub(t0).Seconds()*1000)
			snap = append(snap, time.Since(t1).Seconds()*1000)
			shots = max(shots, len(b.Projectiles))
		}
		runtime.ReadMemStats(&m1)
		mean, p50, p99, top := spread(step)
		sMean, _, _, sTop := spread(snap)
		fmt.Fprintf(out, "%-8s %6d %6d %6d | %17.2f %5.2f %5.2f %5.2f | %9.2f / %5.2f | %9d %7d  %016x\n", k.Name, len(b.Units), shots, b.Spawns,
			mean, p50, p99, top, sMean, sTop, (m1.TotalAlloc-m0.TotalAlloc)/uint64(n)/1024, m1.NumGC-m0.NumGC, b.Hash())
	}
	return nil
}

func spread(xs []float64) (mean, p50, p99, top float64) {
	s := slices.Clone(xs)
	slices.Sort(s)
	for _, x := range s {
		mean += x
	}
	at := func(q float64) float64 { return s[min(len(s)-1, int(q*float64(len(s))))] }
	return mean / float64(len(s)), at(0.5), at(0.99), s[len(s)-1]
}
