package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// How each player played, for telling styles and levels apart: when it first attacked,
// what it had at some points of the match and what it made.

// playMarks are the minutes at which the sweep looks at everybody.
var playMarks = [...]uint64{5, 10, 15, 20}

// play is one player in one game.
type play struct {
	first   uint64 // the first tick at which more than attackMin of its units were at something of an enemy's (0 = never)
	size    int    // ... and how many
	early   int    // checks before tick earlyUntil at which that was so
	marks   [len(playMarks)]mark
	marked  int
	air     float64 // metal of the aircraft it made that fight
	ground  float64 // and of the rest of what fights
	counted map[protocol.EntityID]bool
}

// mark is what a player has at one moment.
type mark struct {
	extractors, turrets, factories int
	army                           float64 // metal
}

// playNear is how close a unit is to an enemy's building or commander to be at it, and
// earlyUntil the tick up to which that counts as early pressure.
const (
	playNear   = 150.0
	earlyUntil = 8 * 60 * sim.TickRate
)

func (m *matchTracker) notePlay(w *sim.World, army []float64) {
	at := make([]int, len(m.play))
	for _, u := range w.Units {
		if !fighter(u) || u.Body != 1 || u.Layer == protocol.LayerOrbital {
			continue
		}
		for _, o := range w.Units {
			if o.Owner != 0 && o.Owner != u.Owner && o.Body == 1 && (o.Def.Kind == protocol.DefStructure || o.Def.ID == defs.Commander) && o.Pos.Sub(u.Pos).LenSq() <= playNear*playNear {
				at[u.Owner-1]++
				break
			}
		}
	}
	for pi, n := range at {
		if p := &m.play[pi]; n > attackMin {
			if p.first == 0 {
				p.first, p.size = w.Tick(), n
			}
			if w.Tick() < earlyUntil {
				p.early++
			}
		}
	}
	for pi := range m.play {
		p := &m.play[pi]
		if p.counted == nil {
			p.counted = map[protocol.EntityID]bool{}
		}
		if p.marked < len(playMarks) && w.Tick() >= playMarks[p.marked]*60*sim.TickRate {
			p.marks[p.marked].army = army[pi]
		}
	}
	for _, u := range w.Units {
		if u.Owner == 0 {
			continue
		}
		p := &m.play[u.Owner-1]
		if fighter(u) && !p.counted[u.ID] {
			p.counted[u.ID] = true
			if u.Layer == protocol.LayerAir {
				p.air += u.Def.Cost.Metal
			} else {
				p.ground += u.Def.Cost.Metal
			}
		}
		if p.marked == len(playMarks) || w.Tick() < playMarks[p.marked]*60*sim.TickRate || u.Def.Kind != protocol.DefStructure || u.Built < 1 {
			continue
		}
		k := &p.marks[p.marked]
		switch {
		case u.Def.ID == defs.MetalExtractor || u.Def.ID == defs.AdvExtractor:
			k.extractors++
		case u.Def.Weapon.Range > 0:
			k.turrets++
		case len(u.Def.Builds) > 0:
			k.factories++
		}
	}
	for pi := range m.play {
		if p := &m.play[pi]; p.marked < len(playMarks) && w.Tick() >= playMarks[p.marked]*60*sim.TickRate {
			p.marked++
		}
	}
}

// printPlay prints a line for each player: medians over the games.
func printPlay(out io.Writer, results []gameResult, players int) {
	mid := func(xs []float64) float64 {
		if len(xs) == 0 {
			return 0
		}
		slices.Sort(xs)
		return xs[len(xs)/2]
	}
	for pi := range players {
		var first, size, share, early []float64
		var at [len(playMarks)][4][]float64
		for _, r := range results {
			if pi >= len(r.play) {
				continue
			}
			p := &r.play[pi]
			if p.first > 0 {
				first, size = append(first, float64(p.first)*sim.TickDT/60), append(size, float64(p.size))
			}
			early = append(early, 100*float64(p.early)*checkEvery/earlyUntil)
			if all := p.air + p.ground; all > 0 {
				share = append(share, 100*p.air/all)
			}
			for i := range p.marked {
				k := p.marks[i]
				for j, v := range []float64{float64(k.extractors), float64(k.factories), float64(k.turrets), k.army} {
					at[i][j] = append(at[i][j], v)
				}
			}
		}
		earliest := 0.0
		if len(first) > 0 {
			earliest = slices.Min(first)
		}
		var parts []string
		for i, m := range playMarks {
			if len(at[i][0]) > 0 {
				parts = append(parts, fmt.Sprintf("%d min: %.0f ext %.0f fac %.0f tur, army %.0f", m, mid(at[i][0]), mid(at[i][1]), mid(at[i][2]), mid(at[i][3])))
			}
		}
		fmt.Fprintf(out, "p%d play: first attack %.1f min (earliest %.1f), %.0f units, in %d of %d games, at the enemy %.0f%% of the first 8 min; %.0f%% of its fighters fly; %s\n",
			pi+1, mid(first), earliest, mid(size), len(first), len(results), mid(early), mid(share), strings.Join(parts, "; "))
	}
}
