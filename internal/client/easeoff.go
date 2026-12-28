package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// High draws up to four scene pixels per window pixel for smooth edges. That
// is time well spent until a battle of a thousand titans fills the screen.
// easeOff draws fewer when frames come later than 60 a second, down to one
// for one, and goes back up when there is time again.
//
// Nothing tells it how busy the graphics card is, only how long frames take.
// So it tries: if fewer pixels do not help, the processor is what is slow and
// they come back, for longer each time that happens. With a frame rate cap a
// frame never says how much sooner it could have been done, and going up is a
// try as well, rarer after each miss.
type easeOff struct {
	scale  float64 // now; 0 = not set yet
	best   float64 // the scale with nothing in the way
	recent []float64
	settle int // frames to let pass after a change

	trying   bool    // just went up
	hold     float64 // seconds until the next try upward
	patience float64 // hold after the next miss
	went     bool    // the last try upward passed, and has yet to last
	good     float64 // seconds on time since the last change

	before   float64 // frame time when this descent began, 0 = none under way
	bottom   float64 // frame time at one for one, just before going back to best
	noHelp   float64 // seconds for which going down is known not to help
	helpless float64 // noHelp after the next time it does not
}

const (
	easeStep   = 0.25
	easeFrames = 24          // a judgement takes this many frames
	easeTrial  = 10          // fewer after a try upward, to be quickly back
	easeLimit  = 1000.0 / 58 // ms: 60 a second, with some room for jitter
	easeFirst  = 5.0         // seconds
	easeMost   = 120.0
	easeNoHelp = 20.0
	easeMostNo = 320.0
	easeGood   = 10.0
)

// next takes the last frame's time and returns the scale for the coming one.
// most is what the window size allows, capped whether something holds the
// frame rate down, and slowest the frame time in ms that comes from that
// (0 = none).
func (e *easeOff) next(ms, most float64, capped bool, slowest float64) float64 {
	if most != e.best || e.scale == 0 {
		*e = easeOff{scale: most, best: most, patience: easeFirst, helpless: easeNoHelp, recent: e.recent[:0]}
		return e.scale
	}
	if ms <= 0 || ms > 1000 { // a loading pause or a hidden window
		return e.scale
	}
	e.hold, e.noHelp = max(e.hold-ms/1000, 0), max(e.noHelp-ms/1000, 0)
	if e.settle > 0 {
		e.settle--
		return e.scale
	}
	e.recent = append(e.recent, ms)
	want := easeFrames
	if e.trying {
		want = easeTrial
	}
	if len(e.recent) < want {
		return e.scale
	}
	slices.Sort(e.recent)
	mid := e.recent[len(e.recent)/2] // the middle one: a slow frame now and then is not the pixels
	e.recent = e.recent[:0]

	if e.bottom > 0 { // back at best after a descent that did not seem to help
		helped := mid > e.bottom*1.07
		e.bottom = 0
		if helped { // it did, but the battle grew meanwhile
			e.before = mid
			e.set(1)
			return e.scale
		}
		e.noHelp, e.helpless = e.helpless, min(e.helpless*2, easeMostNo)
	}

	limit := max(easeLimit, slowest*1.04)
	if mid <= limit {
		e.onTime(mid, limit, float64(want)*mid/1000, capped)
		return e.scale
	}
	e.good = 0
	switch {
	case e.trying || e.went && e.noHelp == 0: // that was too much
		e.trying, e.went = false, false
		e.hold, e.patience = e.patience, min(e.patience*2, easeMost)
		e.set(e.scale - easeStep)
	case e.scale > 1 && e.noHelp == 0:
		if e.before == 0 {
			e.before = mid
		}
		// As if all the time went into pixels, and at least a step.
		e.set(min(e.scale-easeStep, math.Floor(e.scale*math.Sqrt(limit*0.95/mid)/easeStep)*easeStep))
	case e.scale == 1 && e.best > 1 && e.before > 0 && mid > e.before*0.93: // all the way down, and no faster for it
		e.bottom, e.before = mid, 0
		e.set(e.best)
	}
	return e.scale
}

// onTime sees to going back up.
func (e *easeOff) onTime(mid, limit, seconds float64, capped bool) {
	if e.before > 0 {
		e.before, e.hold = 0, max(e.hold, easeFirst)
	}
	if e.good += seconds; e.good >= easeGood {
		if e.went {
			e.went, e.patience = false, easeFirst
		}
		if e.scale == e.best {
			e.helpless = easeNoHelp
		}
	}
	if e.trying {
		e.trying, e.went, e.hold = false, true, max(e.hold, 1)
	}
	up := min(e.scale+easeStep, e.best)
	if e.scale < e.best && e.hold == 0 && (capped || mid*up*up/(e.scale*e.scale) < limit*0.92) {
		e.trying, e.good = true, 0
		e.set(up)
	}
}

func (e *easeOff) set(scale float64) {
	e.scale, e.settle = mathx.Clamp(scale, 1, e.best), 3
}
