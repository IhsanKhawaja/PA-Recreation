package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/warmatch"
)

// The galactic war (-galaxy): whole runs, with the computer in the player's place in
// every battle and a simple mind between them.

var (
	runs    = flag.String("galaxy", "", "play whole galactic wars instead, with these seeds")
	size    = flag.Int("size", 0, "-galaxy: 0 small to 4 uber")
	loadout = flag.String("loadout", "armor", "-galaxy: what the war begins with")
	again   = flag.Bool("again", false, "-galaxy: a lost battle can be fought again, at most three times")
)

// liking is what the mind between battles takes first.
var liking = []string{"bots2", "vehicles2", "bots", "vehicles", "ally", "drills", "titans", "bank", "orbit", "crash", "hands", "aircraft2", "aircraft", "plants", "guns", "stores", "vanguard"}

func galaxyRuns(levels, looks []int, out float64, most uint64, jobs int) {
	slots := make(chan struct{}, jobs)
	var wg sync.WaitGroup
	for _, l := range levels {
		for _, look := range looks {
			for _, seed := range numbers(*runs) {
				wg.Add(1)
				go func() {
					defer wg.Done()
					slots <- struct{}{}
					defer func() { <-slots }()
					fmt.Print(galaxyRun(uint64(seed), l, uint64(max(look, 1)), out, most))
				}()
			}
		}
	}
	wg.Wait()
}

func galaxyRun(seed uint64, level int, look uint64, out float64, most uint64) string {
	var s strings.Builder
	w := galaxy.Begin(galaxy.Plan{Seed: seed, Size: *size, Level: level, Side: int8(seed % 4), Loadout: *loadout, Again: *again}, []string{"armor"}, time.Unix(1_800_000_000, 0))
	g := rand.New(rand.NewPCG(seed, 9))
	name := fmt.Sprintf("seed %d %s look %d", seed, galaxy.Levels[level].Name, look)
	for w.State == galaxy.Going && w.Lost < 4 {
		if len(w.Offer) > 0 {
			choose(w)
			continue
		}
		i := next(w, g)
		b, held := w.Battle(i)
		if !held {
			w.Go(i)
			continue
		}
		won, tick := fight(b, look, out, most)
		star := w.Stars[i]
		w.End(b, won, tick)
		fmt.Fprintf(&s, "%s: far %d boss %-5v foes %d (%.2f, style %d) %d planets: won %-5v %2d min  %s\n", name, star.Far, star.Boss, len(b.Foes), b.Foes[0].Income, b.Foes[0].Style, b.World.Bodies(), won, tick/1200, strings.Join(b.Techs, " "))
	}
	fmt.Fprintf(&s, "%s: %s after %d battles won, %d lost, %d min\n", name, [...]string{"GIVEN UP", "WON", "LOST"}[w.State], w.Battles, w.Lost, w.Ticks/1200)
	return s.String()
}

// fight plays b and reports whether the player won, and when.
func fight(b galaxy.Battle, look uint64, out float64, most uint64) (bool, uint64) {
	g, d, err := warmatch.NewBattle(b)
	if err != nil {
		fmt.Println(err)
		return false, 0
	}
	step := g.Stand(d, look, out).Step
	for over := false; !over && g.Tick() < most; over, _, _ = g.GameOver() {
		step()
	}
	over, winner, tick := g.GameOver()
	return over && winner != 0 && g.Player(winner).Team == g.Player(1).Team, tick
}

// choose takes what the mind likes best, and gives up what it likes least.
func choose(w *galaxy.War) {
	rank := func(id string) int {
		if i := slices.Index(liking, id); i >= 0 {
			return i
		}
		return len(liking)
	}
	best := slices.MinFunc(w.Offer, func(a, b string) int { return rank(a) - rank(b) })
	drop := 0
	for i, id := range w.Techs {
		if rank(id) >= rank(w.Techs[drop]) {
			drop = i
		}
	}
	if w.Full(best) && rank(best) >= rank(w.Techs[drop]) {
		w.Leave()
		return
	}
	w.Take(best, drop)
}

// next is where it goes: to what is free, then to the weakest. A leader is last, until
// there are five technologies.
func next(w *galaxy.War, g *rand.Rand) int {
	best, least := -1, 0.0
	for i, s := range w.Stars {
		if s.Seen || !w.Open(i) {
			continue
		}
		v := g.Float64() * 0.1
		for _, f := range s.Foes {
			v += f.Income
		}
		if s.Boss && len(w.Techs) < 5 {
			v += 10
		} else if s.Boss {
			v -= 1
		}
		if best < 0 || v < least {
			best, least = i, v
		}
	}
	return best
}
