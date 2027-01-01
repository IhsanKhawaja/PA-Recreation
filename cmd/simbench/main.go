// Command simbench runs the simulation headless for N ticks and prints stats.
// Agents use it to self-verify: the final hash must be identical for the same
// seed and tick count on every run.
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func main() {
	ticks := flag.Int("ticks", 6000, "number of ticks to simulate")
	seed := flag.Uint64("seed", 1, "world seed")
	subdiv := flag.Int("subdiv", 0, "icosphere subdivision level instead of the default geodesic frequency (0 = default)")
	freq := flag.Int("freq", 0, "home planet geodesic frequency, 10·n²+2 cells (0 = default 45)")
	players := flag.Int("players", 2, "number of players, 1 to 8; add -ai to drive them")
	startMetal := flag.Float64("metal", 0, "metal each player starts with (0 = full storage, like the menu's Normal)")
	aiPlayers := flag.String("ai", "", `comma-separated player IDs driven by the computer opponent, e.g. "2" or "1,2", or "all"`)
	scenario := flag.String("scenario", "", `scripted scenario: "build" (commander builds an economy and a bot factory, prints the economy every 10 s)`)
	stopOnEnd := flag.Bool("stop", false, "stop as soon as the game is over (a commander died and at most one player is left)")
	teams := flag.String("teams", "", "the players' teams, a digit each, 0 = none: 1122 or 1,1,2,2 is two against two")
	commanders := flag.String("commanders", "", "how many commanders each player has, a digit each: 22 are two armies that two people share each")
	income := flag.String("income", "", "what the players make, times the usual, like 1,1.5")
	levels := flag.String("levels", "", "how good the computer players are, in ID order: easy, normal, hard, relentless or absurd, like absurd,easy")
	styles := flag.String("styles", "", "how the computer players play, in ID order, like rusher,balanced: "+strings.Join(styleNames, ", "))
	bounty := flag.Float64("bounty", 0, "what destroying a commander adds to the income for the rest of the match, as a share of the usual, like 0.25")
	limit := flag.Int("limit", 0, "what nobody can build, an index into defs.Limits: 1 no titans, 2 no missiles, 3 neither, 4 no orbit, 5 basic units, 6 land and sea")
	sudden := flag.Bool("sudden", false, "sudden death: a team of -teams is out with its first commander")
	quiet := flag.String("quiet", "", "the minutes before which each computer player doesn't attack, like 0,10")
	beginner := flag.String("beginner", "", "sweep: comma-separated player IDs that a beginner plays (beginner.go), instead of the computer")
	seeds := flag.String("seeds", "", `sweep: play AI vs AI (players from -ai, default all of them) on each seed, e.g. "1-16", up to -ticks each; prints one line per game, win counts, game lengths and health checks (NaN, stuck units, panics)`)
	moon := flag.Bool("moon", true, "add the second body (moon, body 2) like cmd/game does; -moon=false gives the one-planet world of the tests")
	bodies := flag.Int("bodies", 0, "planets and moons, 1 to 4 (MP-1); 0 = as -moon says")
	sun := flag.Bool("sun", true, "the home planet orbits the sun (S1) like cmd/game does")
	cliffs := flag.Bool("cliffs", true, "plateaus, ravines and cliffs (T2) like cmd/game does")
	planet := flag.String("planet", "", "play in the designed solar system saved in this file (PD-1, PD-3), or the premade one of this name, instead of the usual one")
	flag.BoolVar(&debugStuck, "debugstuck", false, "sweep: print every unit flagged as stuck")
	flag.Parse()
	if *tightFlag != "" {
		list := []uint64{*seed}
		var err error
		if *seeds != "" {
			list, err = parseSeeds(*seeds)
		}
		if err == nil {
			err = runTight(os.Stdout, list)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	cfg := sim.DefaultConfig()
	cfg.Seed = *seed
	if *players < 1 || *players > sim.MaxPlayers {
		fmt.Fprintf(os.Stderr, "-players: %d, want 1 to %d\n", *players, sim.MaxPlayers)
		os.Exit(2)
	}
	cfg.Players = *players
	for _, f := range strings.FieldsFunc(*income, func(r rune) bool { return r == ',' }) {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil || v <= 0 {
			fmt.Fprintf(os.Stderr, "-income: bad number %q\n", f)
			os.Exit(2)
		}
		cfg.Income = append(cfg.Income, v)
	}
	var err error
	if cfg.Styles, err = parseStyles(*styles); err == nil {
		cfg.FirstAttacks, err = parseQuiet(*quiet)
	}
	if err == nil {
		cfg.Levels, err = parseLevels(*levels)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, r := range strings.ReplaceAll(*teams, ",", "") {
		if r < '0' || r > '0'+sim.MaxPlayers {
			fmt.Fprintf(os.Stderr, "-teams %s: want a digit 0 to %d for each player\n", *teams, sim.MaxPlayers)
			os.Exit(2)
		}
		cfg.Teams = append(cfg.Teams, uint8(r-'0'))
	}
	if n := len(cfg.Teams); n > 0 && n != cfg.Players {
		fmt.Fprintf(os.Stderr, "-teams %s: %d players in teams, but there are %d\n", *teams, n, cfg.Players)
		os.Exit(2)
	}
	for _, r := range *commanders {
		if r < '1' || r > '9' {
			fmt.Fprintf(os.Stderr, "-commanders %s: want a digit 1 to 9 for each player\n", *commanders)
			os.Exit(2)
		}
		cfg.Commanders = append(cfg.Commanders, uint8(r-'0'))
	}
	cfg.StartMetal = *startMetal
	cfg.Bounty, cfg.SuddenDeath = *bounty, *sudden
	cfg.Without(cfg.Players, defs.Barred(*limit))
	cfg.Moon, cfg.Bodies = *moon, *bodies
	cfg.Sun = *sun
	cfg.Cliffs = *cliffs
	if *subdiv > 0 {
		cfg.Subdiv = *subdiv
		cfg.Freq = 0
	}
	if *freq > 0 {
		cfg.Freq = *freq
	}

	if err := newSystem(&cfg); err != nil { // planets.go
		fmt.Fprintf(os.Stderr, "-planets %d: %v\n", *newPlanets, err)
		os.Exit(2)
	}

	if *planet != "" {
		s, err := planetspec.Find(*planet)
		if err == nil {
			cfg.Planet, cfg.Moons = &s.Home, s.All()
			if *seeds == "" { // a sweep checks every seed (playGame)
				_, err = sim.Preview(cfg)
			}
		}
		if *hordeKinds != "" {
			err = errors.New("the horde battles have their own planet")
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "-planet %s: %v\n", *planet, err)
			os.Exit(2)
		}
	}

	stopProfile, err := startProfile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer stopProfile()

	if *antiAirFlag {
		runAntiAir(os.Stdout)
		return
	}

	if *hordeKinds != "" {
		if err := runHordes(os.Stdout, *seed, *ticks, *aiPlayers); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}

	if *seeds != "" {
		list, err := parseSeeds(*seeds)
		if err == nil && *matrixFlag != "" {
			err = runMatrix(os.Stdout, list, *ticks, cfg, *matrixFlag)
		} else if err == nil {
			err = runSweep(os.Stdout, list, *ticks, cfg, *aiPlayers, *beginner)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		return
	}

	start := time.Now()
	w := sim.New(cfg)
	setup := time.Since(start)

	var script *buildScenario
	switch *scenario {
	case "":
	case "build":
		script = &buildScenario{out: os.Stdout}
	default:
		fmt.Fprintf(os.Stderr, "unknown scenario %q\n", *scenario)
		os.Exit(2)
	}

	stepper, err := withAI(w, *aiPlayers)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	clock := newTickClock(w)
	start = time.Now()
	for i := 0; i < *ticks; i++ {
		if over, _, _ := w.GameOver(); over && *stopOnEnd {
			break
		}
		if script != nil {
			stepper.Step(script.commands(w))
			script.report(w)
		} else {
			clock.begin()
			stepper.Step(nil)
			clock.end(os.Stdout)
		}
	}
	run := time.Since(start)

	out := os.Stdout
	fmt.Fprintf(out, "seed            %d\n", cfg.Seed)
	fmt.Fprintf(out, "setup           %v\n", setup.Round(time.Microsecond))
	fmt.Fprintf(out, "ticks           %d (%.1f s of game time)\n", w.Tick(), float64(w.Tick())*sim.TickDT)
	fmt.Fprintf(out, "wall time       %v\n", run.Round(time.Microsecond))
	if run > 0 {
		fmt.Fprintf(out, "ticks/sec       %.0f\n", float64(w.Tick())/run.Seconds())
		fmt.Fprintf(out, "avg tick        %v\n", (run / time.Duration(max(w.Tick(), 1))).Round(time.Nanosecond))
	}
	if len(clock.ms) > 0 {
		clock.print(out)
	}
	for _, b := range w.Bodies {
		fmt.Fprintf(out, "body %d          radius %.0f, pos (%.0f, %.0f, %.0f)", b.ID, b.Radius, b.Pos.X, b.Pos.Y, b.Pos.Z)
		if t := b.Terrain; t != nil {
			fmt.Fprintf(out, ", %d cells, %.1f%% water, sea level %.2f, %d metal spots",
				len(t.Cells), 100*float64(t.WaterCount())/float64(len(t.Cells)), t.SeaLevel, len(t.MetalSpots))
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "players         %d\n", len(w.Players))
	fmt.Fprintf(out, "units           %d\n", len(w.Units))
	for _, p := range w.Players {
		if c := w.Unit(p.Commander); c != nil {
			d := c.Pos.Norm()
			fmt.Fprintf(out, "  commander p%d  unit %d, cell %d, dir (%.3f, %.3f, %.3f), camera -yaw %.2f -pitch %.2f\n",
				p.ID, c.ID, c.Cell, d.X, d.Y, d.Z, math.Atan2(d.Z, d.X), math.Asin(d.Y))
		}
	}
	for _, p := range w.Players {
		fmt.Fprintf(out, "  player %d      alive %v, units %d, lost %d, kills %d\n", p.ID, p.Alive, countUnits(w, p.ID), p.Lost, p.Kills)
	}
	for _, p := range w.Snapshot().Players {
		if p.Bounty > 0 {
			fmt.Fprintf(out, "  player %d      makes %.0f%% more from bounties\n", p.ID, p.Bounty*100)
		}
		if p.Fell > 0 {
			fmt.Fprintf(out, "  player %d      fell with player %d\n", p.ID, p.Fell)
		}
	}
	fmt.Fprintf(out, "projectiles     %d in flight\n", len(w.Projectiles))
	switch over, winner, tick := w.GameOver(); {
	case !over:
		fmt.Fprintf(out, "game over       no\n")
	case winner == 0:
		fmt.Fprintf(out, "game over       tick %d (%.1f s), draw\n", tick, float64(tick)*sim.TickDT)
	default:
		team := ""
		if t := w.Player(winner).Team; t != 0 {
			team = fmt.Sprintf(" of team %d", t)
		}
		fmt.Fprintf(out, "game over       tick %d (%.1f s), winner player %d%s\n", tick, float64(tick)*sim.TickDT, winner, team)
	}
	fmt.Fprintf(out, "state hash      %016x\n", w.Hash())
}

// countUnits is the number of units and structures owner has.
func countUnits(w *sim.World, owner protocol.PlayerID) int {
	n := 0
	for _, u := range w.Units {
		if u.Owner == owner {
			n++
		}
	}
	return n
}
