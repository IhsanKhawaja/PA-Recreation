// Command warbench plays the matches of the war for one player (internal/war)
// with the computer in the player's place, to see how hard they are. It has slow
// hands (warmatch.Stand), the usual income, and what the player would have won by
// then.
package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
	"github.com/IhsanKhawaja/PA-Recreation/internal/warmatch"
)

// run is one match to play.
type run struct {
	plan war.Plan
	look uint64
	out  int
}

func main() {
	which := flag.String("match", "1,2,3,4,5,6,7", "the matches")
	levels := flag.String("level", "1", "the war's levels: 0 calm, 1 normal, 2 hard")
	picks := flag.String("picks", "0,1", "which of the two upgrades is always chosen")
	looks := flag.String("look", "15", "the seconds between two looks of the player at the base: 30 is a beginner, 1 as fast as the enemies")
	outs := flag.String("out", "8", "minutes that the player stays at home")
	ticks := flag.Uint64("ticks", 36000, "at most this many ticks each")
	idle := flag.Bool("idle", false, "nobody plays for the player: the matches should be lost")
	at := flag.Int("jobs", 3, "matches at the same time")
	short := flag.Bool("short", false, "only how many of its games each match was won")
	flag.Parse()
	if *runs != "" {
		galaxyRuns(numbers(*levels), numbers(*looks), float64(numbers(*outs)[0]), *ticks, *at)
		return
	}
	slots := make(chan struct{}, *at)
	var wg sync.WaitGroup
	for _, n := range numbers(*which) {
		for _, l := range numbers(*levels) {
			for _, k := range numbers(*picks) {
				p := war.Plan{Mission: n - 1, Level: l}
				for i := range n - 1 {
					p.Picks = append(p.Picks, war.Missions[i].Picks[k])
				}
				var games sync.WaitGroup
				var mu sync.Mutex
				won, all, each := 0, 0, ""
				for _, look := range numbers(*looks) {
					for _, out := range numbers(*outs) {
						games.Add(1)
						go func() {
							defer games.Done()
							slots <- struct{}{}
							line, result, mins := play(run{p, uint64(max(look, 1)), out}, *idle, *ticks)
							<-slots
							mu.Lock()
							defer mu.Unlock()
							if all++; result == "won" {
								won++
							}
							each += fmt.Sprintf("  %s %d", result, mins)
							if !*short {
								fmt.Println(line) // as they end
							}
						}()
					}
				}
				wg.Add(1)
				go func() {
					defer wg.Done()
					games.Wait()
					if *short {
						fmt.Printf("%d %-9s level %d upgrades %d: won %d of %d %s\n", n, p.Match().ID, l, k, won, all, each)
					}
				}()
			}
		}
	}
	wg.Wait()
}

func play(r run, idle bool, most uint64) (line, result string, mins uint64) {
	p := r.plan
	g, d, err := warmatch.New(p)
	if err != nil {
		return err.Error(), "", 0
	}
	step := func() { d.Step(nil) }
	if !idle {
		step = g.Stand(d, r.look, float64(r.out)).Step
	}
	for over := false; !over && g.Tick() < most; over, _, _ = g.GameOver() {
		step()
	}
	over, winner, tick := g.GameOver()
	result = "undecided"
	if over {
		result = "lost"
		if winner != 0 && g.Player(winner).Team == g.Player(1).Team {
			result = "won"
		}
	}
	line = fmt.Sprintf("%-9s level %d look %d out %d %v: %s %2d:%02d  targets left %d  kills %d, lost %d  state %016x", p.Match().ID, p.Level, r.look, r.out, p.Picks, result,
		tick/1200, tick/20%60, g.Left(), g.Player(1).Kills, g.Player(1).Lost, g.Hash())
	return line, result, tick / 1200
}

func numbers(s string) (out []int) {
	for _, f := range strings.Split(s, ",") {
		if n, err := strconv.Atoi(f); err == nil {
			out = append(out, n)
		}
	}
	return out
}
