package main

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Every style against every other (-matrix), both ways round on each seed: who wins,
// how long it takes and what each style spends its metal on.
var matrixFlag = flag.String("matrix", "", `with -seeds: styles that play against each other, like "turtle,balanced", "all", or "turtle:all" for one against the rest`)

func styleList(s string) ([]string, error) {
	if s == "all" {
		return styleNames, nil
	}
	list := strings.Split(s, ",")
	for _, f := range list {
		if !slices.Contains(styleNames, f) {
			return nil, fmt.Errorf("-matrix: no style %q", f)
		}
	}
	return list, nil
}

func runMatrix(out io.Writer, seeds []uint64, ticks int, cfg sim.Config, spec string) error {
	left, right, two := strings.Cut(spec, ":")
	rows, err := styleList(left)
	if err != nil {
		return err
	}
	cols := rows
	if two {
		if cols, err = styleList(right); err != nil {
			return err
		}
	}
	type job struct {
		a, b string // player 1 and 2
		seed uint64
		r    gameResult
		err  error
	}
	var jobs []*job
	for i, a := range rows {
		for j, b := range cols {
			if !two && j <= i || two && slices.Contains(rows, b) && slices.Index(rows, b) < i {
				continue
			}
			for _, s := range seeds {
				if a == b { // counts twice, as a win and as a loss
					jobs = append(jobs, &job{a: a, b: b, seed: s})
					continue
				}
				jobs = append(jobs, &job{a: a, b: b, seed: s}, &job{a: b, b: a, seed: s})
			}
		}
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for _, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			c := cfg
			c.Players, c.Seed = 2, j.seed
			c.Styles = []uint8{uint8(slices.Index(styleNames, j.a)), uint8(slices.Index(styleNames, j.b))}
			j.r, j.err = playGame(c, ticks, "1,2", nil)
		}()
	}
	wg.Wait()
	won, played, open := map[[2]string]int{}, map[[2]string]int{}, map[[2]string]int{}
	metal := map[string]map[protocol.DefID]float64{}
	mins := map[string][]float64{}
	heavy := map[string][]*heavies{}
	for _, j := range jobs {
		if j.err != nil {
			return j.err
		}
		if j.r.panicked != "" || j.r.nanTicks > 0 {
			fmt.Fprintf(out, "BROKEN: %s against %s, seed %d: %s, NaN x%d\n", j.a, j.b, j.seed, j.r.panicked, j.r.nanTicks)
		}
		for i, s := range []string{j.a, j.b} {
			o := []string{j.b, j.a}[i]
			played[[2]string{s, o}]++
			if !j.r.over {
				open[[2]string{s, o}]++
			} else if j.r.winner == protocol.PlayerID(i+1) {
				won[[2]string{s, o}]++
			}
			mins[s] = append(mins[s], float64(j.r.tick)*sim.TickDT/60)
			heavy[s] = append(heavy[s], &j.r.players[i].heavy)
			if metal[s] == nil {
				metal[s] = map[protocol.DefID]float64{}
			}
			for d, n := range j.r.players[i].built {
				metal[s][d] += float64(n) * defs.Get(d).Cost.Metal
			}
		}
	}
	all := slices.Clone(rows)
	for _, c := range cols {
		if !slices.Contains(all, c) {
			all = append(all, c)
		}
	}
	fmt.Fprintf(out, "%-10s", "wins of")
	for _, c := range all {
		fmt.Fprintf(out, " %9.9s", c)
	}
	fmt.Fprintf(out, " %9s %6s %6s\n", "all", "open", "min")
	for _, a := range all {
		fmt.Fprintf(out, "%-10s", a)
		w, p, o := 0, 0, 0
		for _, b := range all {
			k := [2]string{a, b}
			if played[k] == 0 {
				fmt.Fprintf(out, " %9s", "-")
				continue
			}
			fmt.Fprintf(out, " %9s", fmt.Sprintf("%d/%d", won[k], played[k]))
			w, p, o = w+won[k], p+played[k], o+open[k]
		}
		slices.Sort(mins[a])
		fmt.Fprintf(out, " %8.0f%% %6d %6.1f\n", 100*float64(w)/float64(max(p, 1)), o, mins[a][len(mins[a])/2])
	}
	for _, j := range jobs {
		if !j.r.over {
			fmt.Fprintf(out, "open: %s against %s, seed %d\n", j.a, j.b, j.seed)
		}
	}
	fmt.Fprintln(out, "what they spend it on, metal of finished things:")
	for _, a := range all {
		var ids []protocol.DefID
		sum := 0.0
		for _, d := range defs.All {
			if m := metal[a][d.ID]; m > 0 {
				ids = append(ids, d.ID)
				sum += m
			}
		}
		slices.SortStableFunc(ids, func(x, y protocol.DefID) int { return cmp.Compare(metal[a][y], metal[a][x]) })
		var parts []string
		for _, d := range ids[:min(len(ids), 14)] {
			parts = append(parts, fmt.Sprintf("%s %.0f%%", defs.Get(d).Name, 100*metal[a][d]/sum))
		}
		fmt.Fprintf(out, "%-10s %s\n", a, strings.Join(parts, ", "))
	}
	fmt.Fprintln(out, "when they first had what (share of games, median minute, earliest):")
	for _, a := range all {
		printHeavies(out, a, heavy[a])
	}
	return nil
}
