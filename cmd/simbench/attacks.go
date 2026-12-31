package main

import (
	"cmp"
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
	attackNear = 300.0 // a combat unit this close to an enemy commander or factory is attacking the base
	friendNear = 200.0 // friendly combat units this close to a dying one were fighting beside it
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

	play []play // play.go

	company []companion // the combat units alive at the last check, by ID
	died    []float64   // per combat unit lost: how many friends it had around it
}

// companion is a surface combat unit and its friends within friendNear.
type companion struct {
	id      protocol.EntityID
	owner   protocol.PlayerID
	pos     mathx.Vec3
	friends int
}

func newMatchTracker(players int) *matchTracker {
	return &matchTracker{cur: make([]attack, players), last: make([]uint64, players), play: make([]play, players)}
}

// fighter reports whether u is a finished mobile combat unit.
func fighter(u *sim.Unit) bool {
	return u.Def.Kind == protocol.DefUnit && u.Def.Weapon.Range > 0 && u.Def.ID != defs.Commander && u.Built >= 1
}

// enemies reports whether a and b are on different sides.
func enemies(w *sim.World, a, b protocol.PlayerID) bool {
	if a == 0 || b == 0 || a == b {
		return false
	}
	t := w.Players[a-1].Team
	return t == 0 || t != w.Players[b-1].Team
}

// check looks at the world once.
func (m *matchTracker) check(w *sim.World) {
	n := len(w.Players)
	army := make([]float64, n)
	now := make([]attack, n)
	targets := make([][]mathx.Vec3, n) // per owner: factories and commander on body 1
	var alive []companion
	total := 0
	for _, u := range w.Units {
		if u.Body == 1 && (u.Def.Kind == protocol.DefStructure && len(u.Def.Builds) > 0 || u.Def.ID == defs.Commander) {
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
		if u.Layer == protocol.LayerLand {
			alive = append(alive, companion{id: u.ID, owner: u.Owner, pos: u.Pos})
		}
	bases:
		for o := range targets {
			if !enemies(w, u.Owner, protocol.PlayerID(o+1)) {
				continue
			}
			for _, p := range targets[o] {
				if p.Sub(u.Pos).Len() <= attackNear {
					now[u.Owner-1].units++
					now[u.Owner-1].metal += u.Def.Cost.Metal
					break bases
				}
			}
		}
	}
	m.peak = max(m.peak, total)
	m.notePlay(w, army)
	for i := range alive {
		for j := range i {
			if a, b := &alive[i], &alive[j]; a.owner == b.owner && a.pos.Sub(b.pos).LenSq() <= friendNear*friendNear {
				a.friends++
				b.friends++
			}
		}
	}
	if over, _, _ := w.GameOver(); !over { // elimination removes a whole army at once
		for _, c := range m.company {
			if _, ok := slices.BinarySearchFunc(alive, c.id, func(a companion, id protocol.EntityID) int { return cmp.Compare(a.id, id) }); !ok {
				m.died = append(m.died, float64(c.friends))
			}
		}
	}
	m.company = alive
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
	var units, metal, share, evenMin, peak, died []float64
	for _, r := range results {
		for _, a := range r.attacks {
			units = append(units, float64(a.units))
			metal = append(metal, a.metal)
		}
		died = append(died, r.died...)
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
	fmt.Fprintf(out, "attacks on a base: %.1f per game; units at once: %s\n", float64(len(units))/float64(len(results)), line(units))
	fmt.Fprintf(out, "attack metal: %s\n", line(metal))
	alone := 0
	for _, f := range died {
		if f < 3 {
			alone++
		}
	}
	fmt.Fprintf(out, "land units lost: %.1f per game, with friends beside them: %s; %.0f%% had fewer than 3\n", float64(len(died))/float64(len(results)), line(died), 100*float64(alone)/float64(max(len(died), 1)))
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
