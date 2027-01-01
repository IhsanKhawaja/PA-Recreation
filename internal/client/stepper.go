package client

import (
	"math"
	"slices"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// stepper runs the simulation's ticks. A small match's tick takes well under
// a millisecond and runs inside the frame that needs it. A battle of
// thousands takes long enough to make that frame late, so its next tick
// starts early, on another core, and is ready when its time comes: the
// screen always shows the way from one finished tick to the next, so the
// result is not needed until then.
//
// Nothing else may touch the Sim while a tick is under way (busy). Orders
// given after a tick has started go with the next one.
type stepper struct {
	busy bool
	done chan stepResult
	cost float64 // seconds a tick takes lately, leaning toward the slow ones
}

type stepResult struct {
	snap       protocol.Snapshot
	step, shot float64 // seconds World.Step and the snapshot took
}

const (
	// aheadCost is the tick time, in seconds, from which ticks run ahead.
	// Below it a tick is not worth the few milliseconds later that an order
	// would then arrive.
	aheadCost = 0.0015
	// aheadMargin is how many times the slowest recent tick is left for one.
	// More would only make orders wait longer.
	aheadMargin = 1.5
	// slowCost is the tick time, as a share of the time between ticks, from which the picture
	// doesn't wait for a tick any more.
	slowCost = 0.5
)

func runStep(sim Sim, cmds []protocol.Command) stepResult {
	t0 := time.Now()
	sim.Step(cmds)
	t1 := time.Now()
	r := stepResult{snap: sim.Snapshot(), step: t1.Sub(t0).Seconds()}
	r.shot = time.Since(t1).Seconds()
	return r
}

// next returns the next tick's result: the one started ahead, or one run now
// with cmds. used is false if cmds must wait for the tick after.
func (s *stepper) next(sim Sim, cmds []protocol.Command) (r stepResult, used bool) {
	if s.busy {
		r, s.busy = <-s.done, false
	} else {
		r, used = runStep(sim, cmds), true
	}
	// Up at once, down slowly: one slow tick in ten is what to be ready for.
	s.cost = math.Max(r.step+r.shot, s.cost*0.95)
	return r, used
}

// ahead starts the next tick on another core if ticks are slow enough and it
// is due within left seconds. frame is how long frames take: the tick must
// start in the last frame that still leaves it time. It reports whether it
// took cmds.
func (s *stepper) ahead(sim Sim, cmds []protocol.Command, left, frame float64) bool {
	if s.busy || s.cost < aheadCost || left > s.cost*aheadMargin+frame {
		return false
	}
	if s.done == nil {
		s.done = make(chan stepResult, 1)
	}
	s.busy = true
	mine := slices.Clone(cmds) // the caller reuses its slice
	go func() { s.done <- runStep(sim, mine) }()
	return true
}

// slows reports whether this frame goes on without another tick, though it is time for one:
// ticks take about as long as there is for them, and the next isn't ready. So the largest
// battles slow the game down and the picture stays smooth, as in Titans. taken is how many
// ticks the frame has had.
func (s *stepper) slows(dt float64, taken int) bool {
	return s.cost > slowCost*dt && (float64(taken)*s.cost > dt || s.busy && len(s.done) == 0)
}

// settle waits for a tick under way without taking it.
func (s *stepper) settle() {
	if s.busy {
		s.done <- <-s.done
	}
}

// drop waits for a tick under way and forgets it, before the Sim changes.
func (s *stepper) drop() {
	if s.busy {
		<-s.done
	}
	s.busy, s.cost = false, 0
}
