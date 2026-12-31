package main

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/tight"
)

var (
	tightFlag = flag.String("tight", "", `count how units get on in crowded bases and narrow gaps (internal/tight): "all", or some of `+strings.Join(tight.Names, ", "))
	tightEach = flag.Bool("tight-each", false, "with -tight: a line for every trip that went wrong")
)

// runTight plays every stage once with each seed and prints how the trips in it went.
func runTight(out io.Writer, seeds []uint64) error {
	names := strings.Split(*tightFlag, ",")
	if *tightFlag == "all" {
		names = tight.Names
	}
	type job struct {
		s    *tight.Stage
		err  error
		took time.Duration
		top  time.Duration
		n    int
	}
	jobs := make([]job, len(names)*len(seeds))
	var wg sync.WaitGroup
	room := make(chan struct{}, 4)
	for i := range jobs {
		wg.Go(func() {
			room <- struct{}{}
			defer func() { <-room }()
			j := &jobs[i]
			if j.s, j.err = tight.New(names[i/len(seeds)], seeds[i%len(seeds)]); j.err != nil {
				return
			}
			for ; !j.s.Done() && j.n < 200000; j.n++ {
				t := time.Now()
				j.s.Step(nil)
				d := time.Since(t)
				j.took, j.top = j.took+d, max(j.top, d)
			}
		})
	}
	wg.Wait()
	fmt.Fprintf(out, "%-9s %5s %6s | %6s %6s | %6s %6s %6s | %7s | %s\n", "stage", "trips", "failed", "delay", "p90", "still%", "shake%", "inside%", "budged", "ms/tick mean max")
	for i, name := range names {
		var trips []*tight.Trip
		var budged float64
		var took, top time.Duration
		ticks := 0
		for k, j := range jobs[i*len(seeds) : (i+1)*len(seeds)] {
			if j.err != nil {
				return j.err
			}
			trips = append(trips, j.s.Trips...)
			budged += j.s.Budged
			took, top, ticks = took+j.took, max(top, j.top), ticks+j.n
			if *tightEach {
				for n, t := range j.s.Trips {
					if !t.OK || t.Took > 2.5*t.Direct+5 {
						fmt.Fprintf(out, "  %s seed %d trip %d: %s ok %v took %.0f s (direct %.0f), %.0f left, still %.0f, shake %.1f\n", name, seeds[k], n, t.Def, t.OK, t.Took, t.Direct, t.Left, t.Still, t.Shake)
					}
				}
			}
		}
		printTrips(out, name, trips, budged, float64(took.Microseconds())/1000/float64(max(1, ticks)), float64(top.Microseconds())/1000)
		if name == "solo" || name == "match" || name == "into" || name == "rows" { // by what walked
			by := map[protocol.DefID][]*tight.Trip{}
			var kinds []protocol.DefID
			for _, t := range trips {
				if by[t.Def] == nil {
					kinds = append(kinds, t.Def)
				}
				by[t.Def] = append(by[t.Def], t)
			}
			for _, k := range kinds {
				printTrips(out, "  "+string(k), by[k], 0, 0, 0)
			}
		}
	}
	return nil
}

func printTrips(out io.Writer, name string, trips []*tight.Trip, budged, mean, top float64) {
	var delay []float64 // seconds more than the straight way takes, per second of it
	var took, still, shake, inside float64
	failed := 0
	for _, t := range trips {
		if !t.OK {
			failed++
		}
		if t.Took > 0 {
			delay = append(delay, max(0, t.Took/max(t.Direct, 1)-1))
		}
		took, still, shake, inside = took+t.Took, still+t.Still, shake+t.Shake, inside+t.Inside
	}
	slices.Sort(delay)
	avg := 0.0
	for _, d := range delay {
		avg += d / float64(len(delay))
	}
	p90 := 0.0
	if len(delay) > 0 {
		p90 = delay[len(delay)*9/10]
	}
	took = max(took, sim.TickDT)
	fmt.Fprintf(out, "%-22.22s %5d %6d | %5.0f%% %5.0f%% | %6.1f %6.2f %6.1f | %7.0f | %.3f %.2f\n", name, len(trips), failed, 100*avg, 100*p90, 100*still/took, 100*shake/took, 100*inside/took, budged, mean, top)
}
