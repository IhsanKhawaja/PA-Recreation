package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/pprof"
	"slices"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// How long the ticks take, with everything the computer players do in them. A
// tick has 50 ms at the game's normal speed, for the simulation and the drawing.

var (
	timesFlag = flag.Bool("times", false, "one match: a line every 5 minutes with the armies and how long the ticks took")
	profFlag  = flag.String("cpuprofile", "", "write a CPU profile here")
	profFrom  = flag.Uint64("cpuprofile-from", 0, "with -cpuprofile and one match: begin at this tick")
)

// timesEvery is how many ticks a line of -times sums up.
const timesEvery = 5 * 60 * sim.TickRate

// tickClock times the ticks of one match.
type tickClock struct {
	w    *sim.World
	ms   []float64
	from time.Time
	peak int // most units and buildings at once
}

func newTickClock(w *sim.World) *tickClock { return &tickClock{w: w} }

func (c *tickClock) begin() {
	if *profFrom != 0 && c.w.Tick() == *profFrom {
		if err := beginProfile(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	c.from = time.Now()
}

func (c *tickClock) end(out io.Writer) {
	c.ms = append(c.ms, time.Since(c.from).Seconds()*1000)
	c.peak = max(c.peak, len(c.w.Units))
	if !*timesFlag || c.w.Tick()%timesEvery != 0 {
		return
	}
	alive, fighters := 0, 0
	for _, p := range c.w.Players {
		if p.Alive {
			alive++
		}
	}
	for _, u := range c.w.Units {
		if fighter(u) {
			fighters++
		}
	}
	mean, _, p99, top := spread(c.ms[len(c.ms)-timesEvery:])
	fmt.Fprintf(out, "%3d min: %d players, %5d units, %5d of them fight; ms per tick: mean %5.1f, p99 %5.1f, max %6.1f\n",
		c.w.Tick()/(60*sim.TickRate), alive, len(c.w.Units), fighters, mean, p99, top)
}

// print is the summary of the whole match.
func (c *tickClock) print(out io.Writer) {
	mean, p50, p99, top := spread(c.ms)
	fmt.Fprintf(out, "ms per tick     mean %.2f, p50 %.2f, p99 %.2f, max %.2f (tick %d); most units %d\n",
		mean, p50, p99, top, slices.Index(c.ms, top)+1, c.peak)
}

// startProfile begins the profile that -cpuprofile asks for, unless it is to
// begin later, and returns what ends it.
func startProfile() (stop func(), err error) {
	if *profFlag != "" && *profFrom == 0 {
		err = beginProfile()
	}
	return pprof.StopCPUProfile, err
}

func beginProfile() error {
	f, err := os.Create(*profFlag)
	if err != nil {
		return err
	}
	return pprof.StartCPUProfile(f)
}
