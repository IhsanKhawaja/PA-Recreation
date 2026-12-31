package main

import (
	"fmt"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Big armies that do nothing: a match somebody has won but doesn't end.

const (
	idleStep  = 60.0     // a unit that hasn't got this far ...
	idleAfter = 3 * 1200 // ... in this long, nor shot, does nothing (ticks)
	idleMetal = 15000.0  // and that much of an army counts
	idleLong  = 5 * 1200 // the sweep names those that go on this long (ticks)
)

// idleTracker watches the land armies and fleets of one match.
type idleTracker struct {
	at   map[protocol.EntityID]idleUnit // lookups only
	runs []idleRun                      // per player: the one going on
	bad  []string                       // the long ones, in the order they ended
}

type idleUnit struct {
	pos   mathx.Vec3
	since uint64
}

type idleRun struct {
	from uint64 // 0 = none
	most float64
}

func newIdleTracker(players int) *idleTracker {
	return &idleTracker{at: map[protocol.EntityID]idleUnit{}, runs: make([]idleRun, players)}
}

// check is called every checkEvery ticks.
func (t *idleTracker) check(w *sim.World) {
	metal := make([]float64, len(t.runs))
	for _, u := range w.Units {
		if u.Owner == 0 || u.Built < 1 || u.Def.Speed == 0 || u.Def.Layer != protocol.LayerLand && u.Def.Layer != protocol.LayerNaval || u.Def.ID == defs.Commander || u.Def.Weapon.Range <= 0 {
			continue
		}
		a, ok := t.at[u.ID]
		if !ok || u.WeaponTarget() != 0 || u.Pos.Sub(a.pos).Len() > idleStep {
			t.at[u.ID] = idleUnit{u.Pos, w.Tick()}
			continue
		}
		if w.Tick()-a.since >= idleAfter {
			metal[u.Owner-1] += u.Def.Cost.Metal
		}
	}
	for i, m := range metal {
		if m < idleMetal {
			t.end(w.Tick(), i)
			continue
		}
		r := &t.runs[i]
		if r.from == 0 {
			r.from = w.Tick()
		}
		r.most = max(r.most, m)
	}
}

// end closes player i+1's run.
func (t *idleTracker) end(tick uint64, i int) {
	if r := t.runs[i]; r.from > 0 && tick-r.from >= idleLong {
		t.bad = append(t.bad, fmt.Sprintf("p%d has %.0f metal of army idle %.1f-%.1f", i+1, r.most, float64(r.from)/1200, float64(tick)/1200))
	}
	t.runs[i] = idleRun{}
}

func (t *idleTracker) finish(tick uint64) []string {
	for i := range t.runs {
		t.end(tick, i)
	}
	return t.bad
}
