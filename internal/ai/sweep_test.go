package ai

import (
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// TestOrbitSweep measures the AI's orbital play over many AI-vs-AI games,
// the numbers cmd/simbench's sweep doesn't print (T19): per player, the
// satellites and orbital fighters built, how long a counter-launcher (one
// started after the enemy had a finished satellite) took to build, how often
// two satellites shot the same structure, and whether the side that had
// satellites won. It is skipped unless ORBITFALL_AI_SWEEP is set, e.g.
//
//	ORBITFALL_AI_SWEEP=1-200 ORBITFALL_AI_TICKS=40000 go test -run TestOrbitSweep -v ./internal/ai
//
// Games use the moon (like cmd/game and simbench) and run in parallel.
func TestOrbitSweep(t *testing.T) {
	spec := os.Getenv("ORBITFALL_AI_SWEEP")
	if spec == "" {
		t.Skip("set ORBITFALL_AI_SWEEP=first-last to run")
	}
	lo, hi := 1, 200
	if a, b, ok := strings.Cut(spec, "-"); ok {
		lo, _ = strconv.Atoi(a)
		hi, _ = strconv.Atoi(b)
	}
	ticks := 40000
	if s := os.Getenv("ORBITFALL_AI_TICKS"); s != "" {
		ticks, _ = strconv.Atoi(s)
	}
	results := make([]orbitGame, hi-lo+1)
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = playOrbitGame(uint64(lo+i), ticks)
		}()
	}
	wg.Wait()

	var wins [3]int
	var unfinished, oneSide, oneSideWon, bothSides int
	var lasers, lasersLost, fighters, launchers, landUnits int
	var landMetal, playerMinutes float64
	var counters, counterDone int
	var counterTicks float64
	var pileSamples, satSamples int
	var holdThinks int
	var lengths []float64
	for i, g := range results {
		t.Logf("seed %d: over %v, winner p%d, tick %d, players %+v", lo+i, g.over, g.winner, g.tick, g.players)
		if !g.over {
			unfinished++
		} else {
			wins[g.winner]++
			lengths = append(lengths, float64(g.tick)/float64(sim.TickRate*60))
		}
		had := [3]bool{}
		for pi, p := range g.players {
			lasers += p.lasers
			lasersLost += p.lasersLost
			fighters += p.fighters
			launchers += p.launchers
			landUnits += p.landUnits
			landMetal += p.landMetal
			playerMinutes += float64(g.tick) / float64(sim.TickRate*60)
			pileSamples += p.pileSamples
			satSamples += p.satSamples
			holdThinks += p.holdThinks
			if p.counterStart >= 0 {
				counters++
				if p.counterDone >= 0 {
					counterDone++
					counterTicks += float64(p.counterDone - p.counterStart)
				}
			}
			had[pi+1] = p.lasers > 0
		}
		switch {
		case had[1] && had[2]:
			bothSides++
		case had[1] != had[2] && g.over:
			oneSide++
			if had[1] && g.winner == 1 || had[2] && g.winner == 2 {
				oneSideWon++
			}
		}
	}
	var mean, sd, maxLen float64
	for _, l := range lengths {
		mean += l
		maxLen = math.Max(maxLen, l)
	}
	if len(lengths) > 0 {
		mean /= float64(len(lengths))
		for _, l := range lengths {
			sd += (l - mean) * (l - mean)
		}
		sd = math.Sqrt(sd / float64(len(lengths)))
	}
	t.Logf("seeds %d-%d, %d ticks", lo, hi, ticks)
	t.Logf("wins p1 %d, p2 %d, draws %d, unfinished %d; length mean %.1f, sd %.1f, max %.1f min",
		wins[1], wins[2], wins[0], unfinished, mean, sd, maxLen)
	t.Logf("built: launchers %d, lasers %d (%d destroyed before the game ended), orbital fighters %d; land combat units %d (%.1f metal per player-minute)",
		launchers, lasers, lasersLost, fighters, landUnits, landMetal/playerMinutes)
	t.Logf("only one side had satellites: %d games, that side won %d; both sides %d", oneSide, oneSideWon, bothSides)
	if counterDone > 0 {
		t.Logf("counter-launchers: %d started, %d finished, mean build %.1f s", counters, counterDone, counterTicks/float64(counterDone)/sim.TickRate)
	} else {
		t.Logf("counter-launchers: %d started, 0 finished", counters)
	}
	t.Logf("satellite pile-on: %d of %d samples with 2+ satellites on structures had two on the same one", pileSamples, satSamples)
	t.Logf("thinks with factory production held for an urgent build: %d", holdThinks)
}

type orbitPlayer struct {
	lasers, lasersLost        int
	fighters, launchers       int
	landUnits                 int
	landMetal                 float64
	counterStart, counterDone int // ticks; -1 if none
	pileSamples, satSamples   int
	holdThinks                int
}

type orbitGame struct {
	over    bool
	winner  protocol.PlayerID
	tick    uint64
	players [2]orbitPlayer
}

func playOrbitGame(seed uint64, ticks int) orbitGame {
	cfg := sim.DefaultConfig()
	cfg.Seed = seed
	cfg.Moon = true
	cfg.Sun = true
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	d := NewDriver(w, New(1, td), New(2, td))
	var g orbitGame
	for i := range g.players {
		g.players[i].counterStart, g.players[i].counterDone = -1, -1
	}
	seen := map[protocol.EntityID]bool{} // lookups only
	var lasers []*sim.Unit               // finished lasers still alive, by ID
	for i := 0; i < ticks; i++ {
		if over, _, _ := w.GameOver(); over {
			break
		}
		think := make([]bool, len(d.ais))
		for pi := range d.ais {
			think[pi] = d.thinks(pi)
		}
		d.Step(nil)
		tick := int(w.Tick())
		for pi, p := range d.ais {
			if think[pi] && p.hold {
				g.players[pi].holdThinks++
			}
		}
		var laserUp [3]bool
		for _, u := range w.Units {
			if isStrike(u.Def.ID) && u.Built >= 1 && u.Body == 1 {
				laserUp[u.Owner] = true
			}
		}
		for _, u := range w.Units {
			p := &g.players[u.Owner-1]
			if u.Def.ID == launcher && p.counterStart < 0 && laserUp[3-u.Owner] && !seen[u.ID] {
				p.counterStart = tick
			}
			if u.Def.ID == launcher && p.counterStart >= 0 && p.counterDone < 0 && u.Built >= 1 {
				p.counterDone = tick
			}
			if u.Built < 1 || seen[u.ID] {
				continue
			}
			seen[u.ID] = true
			switch {
			case u.Def.ID == launcher:
				p.launchers++
			case isStrike(u.Def.ID):
				p.lasers++
				lasers = append(lasers, u)
			case u.Def.Layer == protocol.LayerOrbital && canHit(u.Def.ID, protocol.LayerOrbital):
				p.fighters++
			case u.Def.Kind == protocol.DefUnit && u.Def.Layer == protocol.LayerLand && u.Def.Weapon.Range > 0 && len(u.Def.Builds) == 0:
				p.landUnits++
				p.landMetal += u.Def.Cost.Metal
			}
		}
		if over, _, _ := w.GameOver(); !over {
			lasers = slices.DeleteFunc(lasers, func(u *sim.Unit) bool {
				if w.Unit(u.ID) == nil {
					g.players[u.Owner-1].lasersLost++
					return true
				}
				return false
			})
		}
		if tick%100 != 0 {
			continue
		}
		for pi := range g.players {
			owner := protocol.PlayerID(pi + 1)
			var targets []protocol.EntityID
			for _, u := range w.Units {
				// An attack, or the chase move the sim puts in front of one.
				if u.Owner != owner || !isStrike(u.Def.ID) || len(u.Orders) == 0 ||
					u.Orders[0].Kind != sim.OrderAttack && (u.Orders[0].Kind != sim.OrderMove || u.Orders[0].Target == 0) {
					continue
				}
				if tgt := w.Unit(u.Orders[0].Target); tgt != nil && tgt.Def.Kind == protocol.DefStructure {
					targets = append(targets, tgt.ID)
				}
			}
			if len(targets) < 2 {
				continue
			}
			g.players[pi].satSamples++
		pile:
			for a := range targets {
				for b := a + 1; b < len(targets); b++ {
					if targets[a] == targets[b] {
						g.players[pi].pileSamples++
						break pile
					}
				}
			}
		}
	}
	g.over, g.winner, g.tick = w.GameOver()
	if !g.over {
		g.tick = w.Tick()
	}
	return g
}
