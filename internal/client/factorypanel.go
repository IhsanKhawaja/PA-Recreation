package client

import (
	"fmt"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Factory panel text and layout (T13). Pure (no raylib calls); hudraw.go
// draws it.

// factoryFront is the item a factory is producing (its Queue[0]) and its
// progress, 0..1. def is "" for an idle factory. waiting marks a factory
// still under construction (G3): it takes a queue but produces nothing yet.
type factoryFront struct {
	def      protocol.DefID
	progress float64
	waiting  bool
	repeat   bool // its queue goes round (CmdRepeat)
	off      bool // it is switched off (CmdPower)
}

// frontProgress returns the progress of every selected factory currently
// producing def (in ID order), for the panel's per-factory bars. A factory
// waiting for construction is not producing.
func frontProgress(fronts []factoryFront, def protocol.DefID) []float64 {
	var out []float64
	for _, f := range fronts {
		if f.def == def && !f.waiting {
			out = append(out, f.progress)
		}
	}
	return out
}

// factoryHeader is the text above the factory panel: name, how many
// factories, the total queue and (with several) how many are producing,
// a "waiting for construction" line when any selected factory is unfinished
// (G3), one when they repeat their queue, then the controls. capacity is how many missiles each launcher holds (0
// for a factory) and ready names the ones they have between them. Each line fits the panel width at font size 16.
func factoryHeader(name string, factories, queued int, fronts []factoryFront, ready string, capacity int) []string {
	busy, waiting, repeating, off := 0, 0, 0, 0
	for _, f := range fronts {
		if f.off {
			off++
		}
		if f.repeat {
			repeating++
		}
		switch {
		case f.waiting:
			waiting++
		case f.def != "":
			busy++
		}
	}
	first := fmt.Sprintf("%s x%d  queue %d", name, factories, queued)
	if factories > 1 {
		first += fmt.Sprintf("  (%d producing)", busy)
	}
	lines := []string{first}
	switch {
	case waiting == 0:
	case factories == 1:
		lines = append(lines, "waiting for construction")
	default:
		lines = append(lines, fmt.Sprintf("%d waiting for construction", waiting))
	}
	switch {
	case off == 0:
	case off == factories:
		lines = append(lines, "switched off: it builds nothing")
	default:
		lines = append(lines, fmt.Sprintf("%d switched off", off))
	}
	switch {
	case repeating == 0:
	case repeating == factories:
		lines = append(lines, "repeating: what is finished queues again")
	default:
		lines = append(lines, fmt.Sprintf("%d repeating", repeating))
	}
	if capacity > 0 { // a missile launcher (R8)
		return append(lines, "ready: "+ready, "click/key +1  right-click row -1")
	}
	return append(lines,
		"click/key +1  shift +5  "+strings.ToLower(controlName())+" first  right-click -1",
		"right-click: rally, shift adds  A: attack  P: patrol",
	)
}

// cannonHeader is the same for unit cannons, which say how they fire: aboard of room
// units wait in them, and firing is whether they have somewhere to throw them.
func cannonHeader(name string, cannons, queued, aboard, room int, waiting, firing bool) []string {
	lines := []string{fmt.Sprintf("%s x%d  queue %d", name, cannons, queued)}
	switch {
	case waiting:
		lines = append(lines, "waiting for construction")
	case firing:
		lines = append(lines, "firing them one by one as they are made", "right-click it to hold them for a salvo")
	case aboard >= room:
		lines = append(lines, fmt.Sprintf("full: %d of %d aboard", aboard, room), "right-click the ground to fire them there")
	default:
		lines = append(lines, fmt.Sprintf("holding %d of %d for a salvo", aboard, room), "right-click the ground to fire them there")
	}
	return append(lines, "click/key +1  shift +5  right-click -1")
}

// onlyCannons reports whether sel is unit cannons and nothing else.
func onlyCannons(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	n, other := 0, false
	forSelected(sel, units, func(u *protocol.UnitState) {
		n++
		other = other || catalog[u.Def].Holds == 0
	})
	return n > 0 && !other
}

// progressSeg is one factory's slice of a panel row's progress bar.
type progressSeg struct {
	x0, x1 float64
	i      int // index into the progress values
}

// progressSegments splits the span [x0, x1] into n equal segments with a
// 2 px gap between them (one per factory producing the row's item).
func progressSegments(x0, x1 float64, n int) []progressSeg {
	const gap = 2.0
	if n <= 0 {
		return nil
	}
	w := (x1 - x0 - gap*float64(n-1)) / float64(n)
	out := make([]progressSeg, n)
	for i := range out {
		left := x0 + float64(i)*(w+gap)
		out[i] = progressSeg{left, left + w, i}
	}
	return out
}
