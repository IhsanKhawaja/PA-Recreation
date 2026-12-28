package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Attack sizes and how long games stay even, for the sweep. Both are read
// from the world every checkEvery ticks, so they work for any AI.
const (
	attackNear = 250.0 // a combat unit this close to an enemy structure or commander is attacking
	attackGap  = 600   // an attack is over once nobody attacked for this many ticks (30 s)
	attackMin  = 2     // attacks that never had more units than this at once are single raiders, not attacks
	evenRatio  = 1.5   // two sides are even while neither has more than this times the other's army
)

// attack is one attack: the most units, and their metal, that were near the
// enemy at the same time.
type attack struct {
	units int
	metal float64
}

// matchTracker measures one game.
type matchTracker struct {
	cur     []attack // per player: the attack going on (its peak so far)
	last    []uint64 // ... and the last check that saw an attacker
	attacks []attack // finished attacks, any player
	even    uint64   // the last tick at which no player's army led every other's by evenRatio
	peak    int      // most combat units alive at once, all players
}

func newMatchTracker(players int) *matchTracker {
	return &matchTracker{cur: make([]attack, players), last: make([]uint64, players)}
}

// fighter reports whether u is a finished mobile combat unit.
func fighter(u *sim.Unit) bool {
	return u.Def.Kind == protocol.DefUnit && u.Def.Weapon.Range > 0 && u.Def.ID != defs.Commander && u.Built >= 1
}

// check looks at the world once.
func (m *matchTracker) check(w *sim.World) {
	n := len(w.Players)
	army := make([]float64, n)
	now := make([]attack, n)
	targets := make([][]mathx.Vec3, n) // per owner: structures and commander on body 1
	total := 0
	for _, u := range w.Units {
		if u.Body == 1 && (u.Def.Kind == protocol.DefStructure || u.Def.ID == defs.Commander) {
			targets[u.Owner-1] = append(targets[u.Owner-1], u.Pos)
		}
	}
	for _, u := range w.Units {
		if !fighter(u) {
			continue
		}
		total++
		army[u.Owner-1] += u.Def.Cost.Metal
		if u.Body != 1 || u.Layer == protocol.LayerOrbital {
			continue
		}
		if slices.ContainsFunc(targets[u.Owner-1], func(p mathx.Vec3) bool { return p.Sub(u.Pos).Len() <= attackNear }) {
			continue // at home (or beside one of its own extractors): defending, not attacking
		}
	enemies:
		for o := range targets {
			if o == int(u.Owner)-1 {
				continue
			}
			for _, p := range targets[o] {
				if p.Sub(u.Pos).Len() <= attackNear {
					now[u.Owner-1].units++
					now[u.Owner-1].metal += u.Def.Cost.Metal
					break enemies
				}
			}
		}
	}
	m.peak = max(m.peak, total)
	t := w.Tick()
	for pi, a := range now {
		if a.units > 0 {
			m.last[pi] = t
			if a.metal > m.cur[pi].metal {
				m.cur[pi] = a
			}
		} else if m.cur[pi].units > 0 && t >= m.last[pi]+attackGap {
			m.close(pi)
		}
	}
	slices.Sort(army)
	if n < 2 || army[n-1] <= float64(evenRatio*army[n-2]) {
		m.even = t
	}
}

// close ends player pi's attack.
func (m *matchTracker) close(pi int) {
	if m.cur[pi].units > attackMin {
		m.attacks = append(m.attacks, m.cur[pi])
	}
	m.cur[pi] = attack{}
}

// finish closes the attacks still going on when the game ends.
func (m *matchTracker) finish() {
	for pi := range m.cur {
		m.close(pi)
	}
}

// printAttacks prints the sweep's lines on attacks and even games.
func printAttacks(out io.Writer, results []gameResult) {
	var units, metal, share, evenMin, peak []float64
	for _, r := range results {
		for _, a := range r.attacks {
			units = append(units, float64(a.units))
			metal = append(metal, a.metal)
		}
		peak = append(peak, float64(r.peak))
		if r.tick > 0 {
			evenMin = append(evenMin, float64(r.even)*sim.TickDT/60)
			share = append(share, 100*float64(r.even)/float64(r.tick))
		}
	}
	if len(results) == 0 {
		return
	}
	line := func(xs []float64) string {
		if len(xs) == 0 {
			return "none"
		}
		slices.Sort(xs)
		mean, _ := meanSD(xs)
		return fmt.Sprintf("mean %.1f, median %.1f, p90 %.1f, max %.0f", mean, xs[len(xs)/2], xs[len(xs)*9/10], xs[len(xs)-1])
	}
	fmt.Fprintf(out, "attacks: %.1f per game; units at once: %s\n", float64(len(units))/float64(len(results)), line(units))
	fmt.Fprintf(out, "attack metal: %s\n", line(metal))
	fmt.Fprintf(out, "even until (min): %s; mean %.0f%% of the game\n", line(evenMin), mean(share))
	fmt.Fprintf(out, "combat units alive at once, all players: %s\n", line(peak))
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	m, _ := meanSD(xs)
	return m
}
