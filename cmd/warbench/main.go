// Command warbench plays the matches of the war for one player (internal/war)
// with the computer in the player's place, to see how hard they are: it plays with
// the usual income, and with what the player would have by then.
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

func main() {
	which := flag.String("match", "1,2,3,4,5,6,7", "the matches")
	levels := flag.String("level", "1", "the war's levels: 0 calm, 1 normal, 2 hard")
	picks := flag.String("picks", "0,1", "which of the two upgrades is always chosen")
	ticks := flag.Uint64("ticks", 48000, "at most this many ticks each")
	idle := flag.Bool("idle", false, "nobody plays for the player: the matches should be lost")
	at := flag.Int("jobs", 3, "matches at the same time")
	flag.Parse()
	slots := make(chan struct{}, *at)
	var lines []*string
	var wg sync.WaitGroup
	for _, n := range numbers(*which) {
		for _, l := range numbers(*levels) {
			for _, k := range numbers(*picks) {
				p := war.Plan{Mission: n - 1, Level: l}
				for i := range n - 1 {
					p.Picks = append(p.Picks, war.Missions[i].Picks[k])
				}
				line := new(string)
				lines = append(lines, line)
				wg.Add(1)
				go func() {
					defer wg.Done()
					slots <- struct{}{}
					*line = play(p, *idle, *ticks)
					<-slots
				}()
			}
		}
	}
	wg.Wait()
	for _, l := range lines {
		fmt.Println(*l)
	}
}

func play(p war.Plan, idle bool, most uint64) string {
	g, d, err := warmatch.New(p)
	if err != nil {
		return err.Error()
	}
	if !idle {
		d = g.Stand()
	}
	for over := false; !over && g.Tick() < most; over, _, _ = g.GameOver() {
		d.Step(nil)
	}
	over, winner, tick := g.GameOver()
	result := "undecided"
	if over {
		result = "lost"
		if winner != 0 && g.Player(winner).Team == g.Player(1).Team {
			result = "won"
		}
	}
	return fmt.Sprintf("%-9s level %d picks %-45v %-9s %2d:%02d  targets left %d  kills %d, lost %d  state %016x", p.Match().ID, p.Level, p.Picks, result,
		tick/1200, tick/20%60, g.Left(), g.Player(1).Kills, g.Player(1).Lost, g.Hash())
}

func numbers(s string) (out []int) {
	for _, f := range strings.Split(s, ",") {
		if n, err := strconv.Atoi(f); err == nil {
			out = append(out, n)
		}
	}
	return out
}
