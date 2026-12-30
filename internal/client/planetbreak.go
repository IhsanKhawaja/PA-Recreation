package client

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Worldbreaker and the end of the planet it stands on (sim/planetbreak.go): the
// machine, and what the end does to the camera, the minimap and the saved cameras.
// planetchunks.go is how it looks.

// bombSeconds is how long the bomb takes from the surface to the core, and breakTicks how
// many of the sim's ticks are a second (sim.bombTicks, sim.TickRate; a test compares).
const (
	bombSeconds = 5
	breakTicks  = 20
)

// How fast a Worldbreaker's rings turn when it begins to charge and at the end, turns a second.
const (
	ringsSlow = 0.04
	ringsFast = 1.3
)

// charged is how far the Worldbreaker v is, 0..1 (1: its bomb is on its way down).
func (v *unitView) charged() float64 {
	if v.state.Breaks <= 0 || v.info.Breaks <= 0 {
		return 0
	}
	left := float64(v.state.Breaks)/breakTicks - bombSeconds
	return mathx.Clamp(1-left/v.info.Breaks, 0, 1)
}

// stepBreaker turns the rings, faster and faster, and lets the bomb fall.
func (a *unitAnim) stepBreaker(v *unitView, dt float64) {
	if v.state.Breaks <= 0 {
		return
	}
	k := v.charged()
	a.spin = math.Mod(a.spin+2*math.Pi*dt*(ringsSlow+(ringsFast-ringsSlow)*k*k), 12*math.Pi)
	if a.spin == 0 {
		a.spin = 1e-6
	}
	if k >= 1 {
		a.fall += dt
	}
}

// bombDrop is how far a Worldbreaker's bomb is down t seconds after it was let go.
func bombDrop(t float64) float64 { return math.Min(lookgen.BombDrop, 2.2*t*t) }
