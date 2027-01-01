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

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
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

	earned, wasted float64 // metal income in all, and what was lost to full storage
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
	nanTicks int      // checks that found a NaN/Inf
	broken   []string // Worldbreakers and Planet Engines begun, and planets broken apart, with the minute
	rams     ramCount // rams.go
	idle     []string // idle.go: big armies that did nothing for long
	stuck    int      // distinct units ever flagged stuck
	panicked string
	hash     uint64
	attacks  []attack  // attacks.go: every attack's peak size
	even     uint64    // attacks.go: tick until which the armies stayed even
	peak     int       // attacks.go: most combat units alive at once
	died     []float64 // attacks.go: friends beside each land unit lost
	play     []play    // play.go: how each player played
	debug    []string  // -debugstuck lines, printed in seed order after all games finish
}

func runSweep(out io.Writer, seeds []uint64, ticks int, cfg sim.Config, aiList, beginnerList string) error {
	begin, err := playerList(beginnerList, cfg.Players)
	if err != nil {
		return err
	}
	if aiList == "" || aiList == "all" {
		aiList = allPlayers(cfg.Players, begin)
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
			if errs[i] = newSystem(&c); errs[i] != nil { // planets.go
				return
			}
			results[i], errs[i] = playGame(c, ticks, aiList, begin)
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

	fmt.Fprintf(out, "%5s %7s %6s |", "seed", "winner", "tick")
	for pi := range cfg.Players {
		fmt.Fprintf(out, " %-34s |", fmt.Sprintf("p%d spots water inc5 peak lost fac", pi+1))
	}
	fmt.Fprintln(out, " issues")
	wins, teamWins := map[protocol.PlayerID]int{}, map[uint8]int{}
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
			if r.winner != 0 && cfg.Teams != nil {
				teamWins[cfg.Teams[r.winner-1]]++
			}
			lengths = append(lengths, float64(r.tick)*sim.TickDT/60)
		}
		var issues []string
		if r.panicked != "" {
			issues = append(issues, "PANIC "+r.panicked)
		}
		if r.nanTicks > 0 {
			issues = append(issues, fmt.Sprintf("NaN x%d", r.nanTicks))
		}
		issues = append(issues, r.broken...)
		issues = append(issues, r.idle...)
		if r.stuck > 0 {
			issues = append(issues, fmt.Sprintf("stuck %d", r.stuck))
		}
		fmt.Fprintf(out, "%5d %7s %6d |", r.seed, win, r.tick)
		for _, p := range r.players {
			fmt.Fprintf(out, " %-34s |", fmt.Sprintf("%8d %5.0f%% %4.0f %4.0f %4d %5d", p.spots, 100*p.water, p.income5, p.maxInc, p.lost, p.firstFac))
		}
		fmt.Fprintf(out, " %s\n", strings.Join(issues, ", "))
	}
	fmt.Fprintf(out, "wins: %s, draws %d, unfinished %d (of %d)\n",
		perPlayer(cfg.Players, func(pi int) string { return strconv.Itoa(wins[protocol.PlayerID(pi+1)]) }), wins[0], unfinished, len(results))
	if cfg.Teams != nil {
		var parts []string
		for t := range uint8(sim.MaxPlayers + 1) {
			if t != 0 && slices.Contains(cfg.Teams, t) || teamWins[t] > 0 {
				parts = append(parts, fmt.Sprintf("team %d %d", t, teamWins[t]))
			}
		}
		fmt.Fprintf(out, "wins by team (0 = somebody alone): %s\n", strings.Join(parts, ", "))
	}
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
	for pi := range cfg.Players {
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
		if !r.over || r.winner == 0 || len(r.players) < 2 {
			continue
		}
		hi, tied := 0, false // the player with the highest income; tied if another has the same
		for pi := 1; pi < len(r.players); pi++ {
			switch a, b := r.players[pi].income5, r.players[hi].income5; {
			case a > b:
				hi, tied = pi, false
			case a == b:
				tied = true
			}
		}
		if tied {
			continue
		}
		decided++
		if r.winner == protocol.PlayerID(hi+1) {
			richer++
		}
	}
	if decided > 0 {
		fmt.Fprintf(out, "higher 5-min income won %d of %d decided games\n", richer, decided)
	}
	sum := make([]playerStats, cfg.Players)
	for _, r := range results {
		for pi, p := range r.players {
			sum[pi].kills += p.kills
			sum[pi].lost += p.lost
			sum[pi].energyLimited += p.energyLimited
			sum[pi].metalLimited += p.metalLimited
			sum[pi].ticks += p.ticks
			sum[pi].earned += p.earned
			sum[pi].wasted += p.wasted
		}
	}
	pct := func(n, d int) float64 { return 100 * float64(n) / float64(max(d, 1)) }
	fmt.Fprintf(out, "throttled ticks (energy eff < 1 / metal eff < 1): %s\n", perPlayer(cfg.Players, func(pi int) string {
		return fmt.Sprintf("%.1f%% / %.1f%%", pct(sum[pi].energyLimited, sum[pi].ticks), pct(sum[pi].metalLimited, sum[pi].ticks))
	}))
	fmt.Fprintf(out, "metal lost to full storage: %s\n", perPlayer(cfg.Players, func(pi int) string {
		return fmt.Sprintf("%.1f%% of %.0f/s", 100*sum[pi].wasted/max(sum[pi].earned, 1), sum[pi].earned/(float64(max(sum[pi].ticks, 1))*sim.TickDT))
	}))
	fmt.Fprintf(out, "kills (all games): %s (lost: %s; losses without a killer are units destroyed by elimination)\n",
		perPlayer(cfg.Players, func(pi int) string { return strconv.Itoa(sum[pi].kills) }),
		perPlayer(cfg.Players, func(pi int) string { return strconv.Itoa(sum[pi].lost) }))
	printAttacks(out, results)
	printPlay(out, results, cfg.Players)
	printRams(out, results)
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
		who := "both players"
		if cfg.Players != 2 {
			who = "all players"
		}
		factories := 0
		for _, d := range defs.All {
			if d.Kind == protocol.DefStructure && len(d.Builds) > 0 && d.ID != defs.OrbitalLauncher {
				factories += total[d.ID]
			}
		}
		fmt.Fprintf(out, "per game: %.1f energy plants, %.1f extractors, %.1f factories (%s)\n",
			float64(total[defs.EnergyPlant]+total[defs.AdvPlant])/float64(n), float64(total[defs.MetalExtractor])/float64(n),
			float64(factories)/float64(n), who)
	}
	return nil
}

// allPlayers is the -ai list with every player in it but some: "1,2" for two.
func allPlayers(players int, but []protocol.PlayerID) string {
	var ids []string
	for i := range players {
		if !slices.Contains(but, protocol.PlayerID(i+1)) {
			ids = append(ids, strconv.Itoa(i+1))
		}
	}
	return strings.Join(ids, ",")
}

// perPlayer formats one value per player: "p1 20, p2 20".
func perPlayer(players int, value func(pi int) string) string {
	parts := make([]string, players)
	for pi := range parts {
		parts[pi] = fmt.Sprintf("p%d %s", pi+1, value(pi))
	}
	return strings.Join(parts, ", ")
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
func playGame(cfg sim.Config, ticks int, aiList string, begin []protocol.PlayerID) (r gameResult, err error) {
	r.seed = cfg.Seed
	w := sim.New(cfg)
	if cfg.Planet != nil {
		if err := w.CheckHome(); err != nil { // depends on the seed
			return r, fmt.Errorf("seed %d: %w", cfg.Seed, err)
		}
	}
	if *apartFlag && *fortFlag {
		buildFort(w)
	}
	game := ai.Sim(w)
	var isle *islander
	if *islandFlag > 0 {
		isle = newIslander(w)
		game = isle
	}
	if cfg.StartOn != nil {
		r.idle = append(r.idle, fmt.Sprint("starts ", w.StartBodies()))
	}
	stepper, err := withAIOver(game, w, aiList)
	if err != nil {
		return r, err
	}
	stepper = withBeginners(stepper, w, begin)
	r.players = make([]playerStats, len(w.Players))
	for i, p := range w.Players {
		r.players[i].built = map[protocol.DefID]int{}
		if c := w.Unit(p.Commander); c != nil {
			r.players[i].spots, r.players[i].water = startArea(w.Body(c.Body), c.Pos.Norm())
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
	match := newMatchTracker(len(w.Players))
	idle := newIdleTracker(len(w.Players))
	flagged := map[protocol.EntityID]bool{}
	seen, begun := map[protocol.EntityID]bool{}, map[protocol.EntityID]bool{}
	watch := newRamWatch(len(w.Bodies), &r)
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
				r.players[pi].earned += float64(p.Metal.Income * sim.TickDT)
				if m := p.Metal; m.Stored >= m.Capacity && m.Income > m.Demand {
					r.players[pi].wasted += float64((m.Income - m.Demand) * sim.TickDT)
				}
			}
			r.players[pi].kills = p.Kills
		}
		watch.look(w)
		for _, b := range w.Bodies {
			if b.Ends != 0 && t == b.Ends {
				r.broken = append(r.broken, fmt.Sprintf("body %d broke apart at %.1f", b.ID, float64(t)/1200))
			}
		}
		for _, u := range w.Units {
			if u.Def.ID == defs.PlanetBreaker && !begun[u.ID] {
				begun[u.ID] = true
				r.broken = append(r.broken, fmt.Sprintf("p%d begins a Worldbreaker on body %d at %.1f", u.Owner, u.Body, float64(t)/1200))
			}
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
		match.check(w)
		idle.check(w)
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
	match.finish()
	r.idle = append(r.idle, idle.finish(w.Tick())...)
	if isle != nil {
		r.idle = append(r.idle, isle.report())
	}
	r.attacks, r.even, r.peak, r.died, r.play = match.attacks, match.even, match.peak, match.died, match.play
	r.over, r.winner, r.tick = w.GameOver()
	watch.finish(&r)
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

// startArea counts metal spots and the water fraction within startNear of dir on b.
func startArea(b *sim.Body, dir mathx.Vec3) (spots int, water float64) {
	t := b.Terrain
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
