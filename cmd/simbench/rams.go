package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Bodies that engines push into others (sim/ram.go), in a sweep: whether the computers
// build engines, whether anybody gets to use them, and whether that is how matches end.

// ramCount is what one match had of them.
type ramCount struct {
	begun, built int // engines
	sent         int // bodies sent off
	stopped      int // and those that went into an orbit again before they hit anything
	smashed      int // that hit something
	drifted      int // that ran into another one without having been sent anywhere
	moved        int // commanders that left the planet they were on
	ended        int // 1 = the match was over within a second of one
}

func (a *ramCount) add(b ramCount) {
	a.begun, a.built, a.sent, a.stopped = a.begun+b.begun, a.built+b.built, a.sent+b.sent, a.stopped+b.stopped
	a.smashed, a.drifted, a.moved, a.ended = a.smashed+b.smashed, a.drifted+b.drifted, a.moved+b.moved, a.ended+b.ended
}

// ramWatch looks for them every tick.
type ramWatch struct {
	r      *gameResult
	moving []protocol.BodyID // by place in World.Bodies: where it is on its way to
	met    []protocol.BodyID // and what it is going to hit, as last known
	hit    []bool
	cross  bool                                  // two of them meet on their own orbits
	last   uint64                                // tick of the last smash
	state  map[protocol.EntityID]int             // engine: 1 begun, 2 finished (lookup only)
	on     map[protocol.EntityID]protocol.BodyID // commander: where it was last (lookup only)
}

func newRamWatch(bodies int, r *gameResult) *ramWatch {
	return &ramWatch{r: r, moving: make([]protocol.BodyID, bodies), met: make([]protocol.BodyID, bodies), hit: make([]bool, bodies),
		state: map[protocol.EntityID]int{}, on: map[protocol.EntityID]protocol.BodyID{}}
}

func (x *ramWatch) look(w *sim.World) {
	t, c := w.Tick(), &x.r.rams
	note := func(f string, a ...any) {
		x.r.broken = append(x.r.broken, fmt.Sprintf(f, a...)+fmt.Sprintf(" at %.1f", float64(t)/1200))
	}
	for _, u := range w.Units {
		switch {
		case u.Def.ID == defs.PlanetEngine:
			if x.state[u.ID] == 0 {
				x.state[u.ID] = 1
				c.begun++
				note("p%d begins an engine on body %d", u.Owner, u.Body)
			}
			if u.Built >= 1 && x.state[u.ID] == 1 {
				x.state[u.ID] = 2
				c.built++
			}
		case u.Def.ID == defs.Commander && u.Body != 0:
			if was := x.on[u.ID]; was != 0 && was != u.Body {
				c.moved++
				note("p%d's commander goes from body %d to %d", u.Owner, was, u.Body)
			}
			x.on[u.ID] = u.Body
		}
	}
	if t > 1 && c.begun == 0 && !x.cross {
		return
	}
	s := w.Snapshot()
	x.cross = x.cross || slices.ContainsFunc(s.Bodies, func(b protocol.BodyState) bool { return b.Crossing })
	for i := range s.Bodies {
		b := &s.Bodies[i]
		to := b.Ram.To
		if x.hit[i] {
			continue
		}
		switch {
		case b.Broken(t) && x.moving[i] != 0:
			x.hit[i], x.last = true, t
			c.smashed++
			note("body %d hits %d", b.ID, x.met[i])
		case x.moving[i] == 0 && to != 0 && b.Ram.By == 0: // it has lost what it circled, or they meet on their own orbits
			x.hit[i], x.last = true, t
			c.drifted++
			note("body %d drifts into %d", b.ID, to)
		case x.moving[i] == 0 && to != 0:
			c.sent++
			note("p%d sends body %d into %d", b.Ram.By, b.ID, to)
		case x.moving[i] != 0 && to == 0:
			c.stopped++
			note("body %d is stopped", b.ID)
		}
		if x.moving[i] = to; b.Hit != 0 {
			x.met[i] = b.Hit
		}
	}
}

func (x *ramWatch) finish(r *gameResult) {
	if r.over && x.last != 0 && r.tick <= x.last+sim.TickRate {
		r.rams.ended = 1
	}
}

// printRams prints the line for all of them, if there was an engine in any match.
func printRams(out io.Writer, results []gameResult) {
	var sum, in ramCount
	for _, r := range results {
		sum.add(r.rams)
		one := ramCount{begun: min(r.rams.begun, 1), sent: min(r.rams.sent, 1), smashed: min(r.rams.smashed, 1)}
		in.add(one)
	}
	if sum.begun+sum.drifted == 0 {
		return
	}
	fmt.Fprintf(out, "planet engines: %d begun in %d matches, %d finished; %d bodies sent off in %d matches, %d stopped, %d hit in %d matches, %d drifted into another; %d matches ended by one; %d commanders got away\n",
		sum.begun, in.begun, sum.built, sum.sent, in.sent, sum.stopped, sum.smashed, in.smashed, sum.drifted, sum.ended, sum.moved)
}
