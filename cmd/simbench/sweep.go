package main

import (
	"fmt"
	"io"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Sweep: AI vs AI over a range of seeds, one line per game plus a summary.
// Each game also runs health checks every checkEvery ticks: NaN/Inf
// positions or health, mobile units on a move order that haven't moved for
// stuckTicks, and players whose metal income stops growing while they still
// have spots to take. Games run in parallel (each World is independent; the
// output is printed in seed order, so it is deterministic).

var debugStuck = false

const (
	checkEvery = 100
	stuckTicks = 600 // 30 s on a move/attack-move order without moving 2 units
	stuckMove  = 2.0
	startNear  = 300.0 // "near the start" radius for the spawn report
)

// parseSeeds parses "a-b" or "a,b,c" (or a mix: "1-4,9").
func parseSeeds(s string) ([]uint64, error) {
	var out []uint64
	for _, f := range strings.Split(s, ",") {
		f = strings.TrimSpace(f)
		lo, hi, isRange := strings.Cut(f, "-")
		a, err := strconv.ParseUint(lo, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("-seeds: bad seed %q", f)
		}
		b := a
		if isRange {
			if b, err = strconv.ParseUint(hi, 10, 64); err != nil || b < a {
				return nil, fmt.Errorf("-seeds: bad range %q", f)
			}
		}
		for x := a; x <= b; x++ {
			out = append(out, x)
		}
	}
	return out, nil
}

// playerStats is one player's numbers for one game.
type playerStats struct {
	spots    int     // metal spots within startNear of the start
	water    float64 // fraction of cells within startNear of the start that are water
	income5  float64 // metal income at 5 min (tick 6000)
	maxInc   float64 // peak metal income
	built    map[protocol.DefID]int
	lost     int
	kills    int    // enemy units and structures destroyed (T15 kill attribution)
	firstFac uint64 // tick the first factory finished (0 = never)

	// E1: ticks this player was alive, and of those, ticks where its energy
	// (or metal) efficiency was below 1, i.e. storage ran dry with demand
	// above income, so every build of that player was throttled.
	ticks, energyLimited, metalLimited int
}

// limited reports whether a's efficiency was below 1 this tick: after
// econ.Step, storage is empty and demand exceeds income exactly then.
func limited(a econ.Account) bool { return a.Stored <= 1e-9 && a.Demand > a.Income }

// gameResult is one seed's outcome.
type gameResult struct {
	seed     uint64
	over     bool
	winner   protocol.PlayerID
	tick     uint64
	players  []playerStats
	nanTicks int // checks that found a NaN/Inf
	stuck    int // distinct units ever flagged stuck
	panicked string
	hash     uint64
	debug    []string // -debugstuck lines, printed in seed order after all games finish
}

func runSweep(out io.Writer, seeds []uint64, ticks int, cfg sim.Config, aiList string) error {
	if aiList == "" {
		aiList = "1,2"
	}
	results := make([]gameResult, len(seeds))
	errs := make([]error, len(seeds))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, s := range seeds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			c := cfg
			c.Seed = s
			results[i], errs[i] = playGame(c, ticks, aiList)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	// Games run in parallel, so debug lines are buffered per game and
	// printed here in seed order (deterministic output).
	for _, r := range results {
		for _, line := range r.debug {
			fmt.Fprintln(out, line)
		}
	}

	fmt.Fprintf(out, "%5s %7s %6s | %-34s | %-34s | %s\n", "seed", "winner", "tick",
		"p1 spots water inc5 peak lost fac", "p2 spots water inc5 peak lost fac", "issues")
	wins := map[protocol.PlayerID]int{}
	var lengths []float64
	unfinished := 0
	for _, r := range results {
		win := "-"
		switch {
		case !r.over:
			win = "none"
			unfinished++
		case r.winner == 0:
			win = "draw"
		default:
			win = fmt.Sprintf("p%d", r.winner)
		}
		if r.over {
			wins[r.winner]++
			lengths = append(lengths, float64(r.tick)*sim.TickDT/60)
		}
		var ps [2]string
		for i := 0; i < 2 && i < len(r.players); i++ {
			p := r.players[i]
			ps[i] = fmt.Sprintf("%8d %5.0f%% %4.0f %4.0f %4d %5d", p.spots, 100*p.water, p.income5, p.maxInc, p.lost, p.firstFac)
		}
		var issues []string
		if r.panicked != "" {
			issues = append(issues, "PANIC "+r.panicked)
		}
		if r.nanTicks > 0 {
			issues = append(issues, fmt.Sprintf("NaN x%d", r.nanTicks))
		}
		if r.stuck > 0 {
			issues = append(issues, fmt.Sprintf("stuck %d", r.stuck))
		}
		fmt.Fprintf(out, "%5d %7s %6d | %-34s | %-34s | %s\n", r.seed, win, r.tick, ps[0], ps[1], strings.Join(issues, ", "))
	}
	fmt.Fprintf(out, "wins: p1 %d, p2 %d, draws %d, unfinished %d (of %d)\n", wins[1], wins[2], wins[0], unfinished, len(results))
	if len(lengths) > 0 {
		slices.Sort(lengths)
		mean, sd := meanSD(lengths)
		fmt.Fprintf(out, "length (min): mean %.1f, sd %.1f, min %.1f, median %.1f, max %.1f\n",
			mean, sd, lengths[0], lengths[len(lengths)/2], lengths[len(lengths)-1])
		var under8, to15, to20, over20 int
		for _, m := range lengths {
			switch {
			case m < 8:
				under8++
			case m < 15:
				to15++
			case m < 20:
				to20++
			default:
				over20++
			}
		}
		fmt.Fprintf(out, "length buckets: <8 min %d, 8-15 %d, 15-20 %d, 20+ %d, unfinished %d\n", under8, to15, to20, over20, unfinished)
	}
	for pi := 0; pi < 2; pi++ {
		var spots, water, inc float64
		for _, r := range results {
			if pi < len(r.players) {
				spots += float64(r.players[pi].spots)
				water += r.players[pi].water
				inc += r.players[pi].income5
			}
		}
		n := float64(len(results))
		fmt.Fprintf(out, "p%d start (mean): %.2f spots, %.0f%% water within %.0f; metal income %.1f/s at 5 min\n",
			pi+1, spots/n, 100*water/n, startNear, inc/n)
	}
	richer, decided := 0, 0
	for _, r := range results {
		if !r.over || r.winner == 0 || len(r.players) < 2 || r.players[0].income5 == r.players[1].income5 {
			continue
		}
		decided++
		hi := protocol.PlayerID(1)
		if r.players[1].income5 > r.players[0].income5 {
			hi = 2
		}
		if r.winner == hi {
			richer++
		}
	}
	if decided > 0 {
		fmt.Fprintf(out, "higher 5-min income won %d of %d decided games\n", richer, decided)
	}
	var kills, lost [2]int
	for _, r := range results {
		for pi := 0; pi < 2 && pi < len(r.players); pi++ {
			kills[pi] += r.players[pi].kills
			lost[pi] += r.players[pi].lost
		}
	}
	var eLim, mLim, alive [2]int
	for _, r := range results {
		for pi := 0; pi < 2 && pi < len(r.players); pi++ {
			eLim[pi] += r.players[pi].energyLimited
			mLim[pi] += r.players[pi].metalLimited
			alive[pi] += r.players[pi].ticks
		}
	}
	pct := func(n, d int) float64 { return 100 * float64(n) / float64(max(d, 1)) }
	fmt.Fprintf(out, "throttled ticks (energy eff < 1 / metal eff < 1): p1 %.1f%% / %.1f%%, p2 %.1f%% / %.1f%%\n",
		pct(eLim[0], alive[0]), pct(mLim[0], alive[0]), pct(eLim[1], alive[1]), pct(mLim[1], alive[1]))
	fmt.Fprintf(out, "kills (all games): p1 %d, p2 %d (lost: p1 %d, p2 %d; losses without a killer are units destroyed by elimination)\n",
		kills[0], kills[1], lost[0], lost[1])
	total := map[protocol.DefID]int{}
	for _, r := range results {
		for _, p := range r.players {
			for d, n := range p.built {
				total[d] += n
			}
		}
	}
	var parts []string
	for _, d := range defs.All { // table order, not map order
		if n := total[d.ID]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", d.ID, n))
		}
	}
	fmt.Fprintf(out, "built (all games): %s\n", strings.Join(parts, ", "))
	if n := len(results); n > 0 {
		fmt.Fprintf(out, "per game: %.1f energy plants, %.1f extractors, %.1f factories (both players)\n",
			float64(total[defs.EnergyPlant])/float64(n), float64(total[defs.MetalExtractor])/float64(n),
			float64(total[defs.BotFactory]+total[defs.VehicleFactory]+total[defs.AirFactory]+total[defs.NavalFactory])/float64(n))
	}
	return nil
}

func meanSD(xs []float64) (float64, float64) {
	var s float64
	for _, x := range xs {
		s += x
	}
	m := s / float64(len(xs))
	var v float64
	for _, x := range xs {
		v += (x - m) * (x - m)
	}
	return m, math.Sqrt(v / float64(len(xs)))
}

// playGame plays one AI game to the end or to ticks, with health checks.
func playGame(cfg sim.Config, ticks int, aiList string) (r gameResult, err error) {
	r.seed = cfg.Seed
	w := sim.New(cfg)
	stepper, err := withAI(w, aiList)
	if err != nil {
		return r, err
	}
	r.players = make([]playerStats, len(w.Players))
	for i, p := range w.Players {
		r.players[i].built = map[protocol.DefID]int{}
		if c := w.Unit(p.Commander); c != nil {
			r.players[i].spots, r.players[i].water = startArea(w, c.Pos.Norm())
		}
	}
	defer func() {
		if v := recover(); v != nil {
			r.panicked = fmt.Sprintf("tick %d: %v", w.Tick(), v)
		}
	}()

	type track struct {
		pos   mathx.Vec3
		since uint64
	}
	tracks := map[protocol.EntityID]track{} // lookups only, never ranged over for results
	flagged := map[protocol.EntityID]bool{}
	seen := map[protocol.EntityID]bool{}
	for i := 0; i < ticks; i++ {
		if over, _, _ := w.GameOver(); over {
			break
		}
		stepper.Step(nil)
		t := w.Tick()
		for pi := range w.Players {
			p := &w.Players[pi]
			r.players[pi].maxInc = max(r.players[pi].maxInc, p.Metal.Income)
			if t == 6000 {
				r.players[pi].income5 = p.Metal.Income
			}
			r.players[pi].lost = p.Lost
			if p.Alive {
				r.players[pi].ticks++
				if limited(p.Energy) {
					r.players[pi].energyLimited++
				}
				if limited(p.Metal) {
					r.players[pi].metalLimited++
				}
			}
			r.players[pi].kills = p.Kills
		}
		for _, u := range w.Units {
			if u.Built >= 1 && !seen[u.ID] {
				seen[u.ID] = true
				if u.Def.ID != defs.Commander {
					r.players[u.Owner-1].built[u.Def.ID]++
				}
				if len(u.Def.Builds) > 0 && u.Def.Kind == protocol.DefStructure && r.players[u.Owner-1].firstFac == 0 {
					r.players[u.Owner-1].firstFac = t
				}
			}
		}
		if t%checkEvery != 0 {
			continue
		}
		nan := false
		for _, u := range w.Units {
			if !finite(u.Pos) || math.IsNaN(u.Health) || math.IsInf(u.Health, 0) {
				nan = true
			}
			moving := len(u.Orders) > 0 && (u.Orders[0].Kind == sim.OrderMove || u.Orders[0].Kind == sim.OrderAttackMove || u.Orders[0].Kind == sim.OrderEngage)
			if u.Def.Speed == 0 || !moving || u.WeaponTarget() != 0 {
				delete(tracks, u.ID)
				continue
			}
			tr, ok := tracks[u.ID]
			if !ok || u.Pos.Sub(tr.pos).Len() > stuckMove {
				tracks[u.ID] = track{u.Pos, t}
				continue
			}
			if t-tr.since >= stuckTicks && !flagged[u.ID] {
				flagged[u.ID] = true
				r.stuck++
				if debugStuck {
					o := u.Orders[0]
					cur := u.Pos.Norm()
					r.debug = append(r.debug, fmt.Sprintf("seed %d tick %d stuck unit %d %s p%d order %d dist %.1f water %v orders %d group %d",
						cfg.Seed, t, u.ID, u.Def.ID, u.Owner, o.Kind, cur.AngleTo(o.Pos.Norm())*u.Pos.Len(),
						w.Body(u.Body).Terrain.Water[u.Cell], len(u.Orders), o.Group))
				}
			}
		}
		if nan {
			r.nanTicks++
		}
	}
	r.over, r.winner, r.tick = w.GameOver()
	if !r.over {
		r.tick = w.Tick()
	}
	r.hash = w.Hash()
	return r, nil
}

func finite(v mathx.Vec3) bool {
	for _, x := range []float64{v.X, v.Y, v.Z} {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// startArea counts metal spots and the water fraction within startNear of dir.
func startArea(w *sim.World, dir mathx.Vec3) (spots int, water float64) {
	t := w.Body(1).Terrain // players start on body 1
	for _, s := range t.MetalSpots {
		if t.Cells[s].AngleTo(dir)*t.Radius <= startNear {
			spots++
		}
	}
	n, wet := 0, 0
	for i, c := range t.Cells {
		if c.AngleTo(dir)*t.Radius <= startNear {
			n++
			if t.Water[i] {
				wet++
			}
		}
	}
	return spots, float64(wet) / float64(max(n, 1))
}
