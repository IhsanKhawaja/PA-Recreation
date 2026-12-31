package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// When each player had its first heavy things, for the styles that race to them.

// heavies are the milestones of one player in one game, as ticks (0 = never).
type heavies struct {
	first    [len(heavyNames)]uint64
	launches int
	titans   int
	shots    map[protocol.EntityID]bool
	flew     map[protocol.ProjectileID]bool
}

var heavyNames = [...]string{"advanced factory", "silo begun", "silo", "launch", "titan begun", "titan", "battery"}

// note looks at the world; call it often enough to see every missile in flight.
func (h *heavies) note(w *sim.World, owner protocol.PlayerID) {
	if h.shots == nil {
		h.shots, h.flew = map[protocol.EntityID]bool{}, map[protocol.ProjectileID]bool{}
	}
	mark := func(i int) {
		if h.first[i] == 0 {
			h.first[i] = w.Tick()
		}
	}
	for _, p := range w.Projectiles {
		if p.Special && p.From.ID == defs.NukeLauncher && p.Owner == owner && !h.flew[p.ID] {
			h.flew[p.ID] = true
			h.launches++
			mark(3)
		}
	}
	for _, u := range w.Units {
		if u.Owner != owner {
			continue
		}
		d := u.Def
		switch {
		case d.ID == defs.NukeLauncher:
			mark(1)
			if u.Built >= 1 {
				mark(2)
			}
		case d.ID == defs.AntiNuke && u.Built >= 1:
			mark(6)
		case d.Becomes != "" && u.Built < 1:
			mark(4)
		case d.Kind == protocol.DefUnit && d.Cost.Metal == 30000 && !d.Ammo:
			mark(5)
			if !h.shots[u.ID] {
				h.shots[u.ID] = true
				h.titans++
			}
		case d.Kind == protocol.DefStructure && d.Advanced && len(d.Builds) > 0 && d.Magazine == 0 && d.Holds == 0 && u.Built >= 1:
			mark(0)
		}
	}
}

// printHeavies prints the milestones of one side of some games.
func printHeavies(out io.Writer, who string, all []*heavies) {
	fmt.Fprintf(out, "%-10s", who)
	for i, name := range heavyNames {
		var at []float64
		for _, h := range all {
			if t := h.first[i]; t > 0 {
				at = append(at, float64(t)*sim.TickDT/60)
			}
		}
		if len(at) == 0 {
			continue
		}
		slices.Sort(at)
		fmt.Fprintf(out, " %s %.0f%% (%.1f, first %.1f);", name, 100*float64(len(at))/float64(len(all)), at[len(at)/2], at[0])
	}
	launches, titans := 0, 0
	for _, h := range all {
		launches += h.launches
		titans += h.titans
	}
	fmt.Fprintf(out, " a game: %.1f launches, %.1f titans\n", float64(launches)/float64(len(all)), float64(titans)/float64(len(all)))
}
