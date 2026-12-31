package main

import (
	"flag"
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Matches with a commander dug in on another planet: the ones that used to have
// no end. Nobody starts there in the real game, so this moves player 2 over
// before the first tick; the computer plays the moon as its home.
var apartFlag = flag.Bool("apart", false, "player 2 starts on the first moon instead of the home planet, to see how a match across two planets ends")

const apartBody protocol.BodyID = 2

var fortFlag = flag.Bool("fort", false, "with -apart or -island: player 2 is a fortress there that does nothing by itself; use it with -ai 1")

// ring is so many buildings around a commander.
type ring struct {
	def   protocol.DefID
	n     int
	reach float64
}

// fort is what stands in rings around player 2's commander with -fort.
var fort = []ring{
	{defs.AdvTurret, 6, 70}, {defs.AdvAATurret, 4, 45}, {defs.AntiNuke, 2, 100}, {defs.DefenseTurret, 12, 130},
	{defs.AATurret, 6, 110}, {defs.Artillery, 4, 90},
}

// buildFort puts them up, where the ground lets them.
func buildFort(w *sim.World) {
	at := w.Unit(w.Players[1].Commander).Pos
	a := at.AnyPerp().Norm()
	b := at.Norm().Cross(a)
	for _, f := range fort {
		for i := range f.n {
			turn := 2 * math.Pi * float64(i) / float64(f.n)
			dir := a.Scale(math.Cos(turn)).Add(b.Scale(math.Sin(turn)))
			pos := at.Add(dir.Scale(f.reach))
			if !w.Body(apartBody).Terrain.WaterAt(pos.Norm()) {
				w.SpawnUnit(defs.Get(f.def), 2, apartBody, pos)
			}
		}
	}
}

// homeOf is the body player id starts on.
func homeOf(id protocol.PlayerID) protocol.BodyID {
	if *apartFlag && id == 2 {
		return apartBody
	}
	return 1
}

// moveApart gives player 2 a new commander on the moon, at the land metal spot
// with the most others around, in place of the one it has.
func moveApart(w *sim.World) error {
	td, ok := w.Terrain(apartBody)
	if !ok || len(w.Players) < 2 {
		return fmt.Errorf("-apart: needs a moon and two players")
	}
	best, most := -1, -1
	for i, s := range td.MetalSpots {
		if td.Water[s] {
			continue
		}
		n := 0
		for _, t := range td.MetalSpots {
			if !td.Water[t] && td.Cells[t].AngleTo(td.Cells[s])*td.Radius < 150 {
				n++
			}
		}
		if n > most {
			best, most = i, n
		}
	}
	if best < 0 {
		return fmt.Errorf("-apart: no metal on land there")
	}
	at := td.Neighbors[td.MetalSpots[best]][0]
	p := &w.Players[1]
	old := w.Unit(p.Commander)
	u := w.SpawnUnit(defs.Get(defs.Commander), 2, apartBody, td.Cells[at])
	p.Commander = u.ID
	for i, v := range w.Units {
		if v == old {
			w.Units = append(w.Units[:i], w.Units[i+1:]...)
			break
		}
	}
	if *fortFlag {
		buildFort(w)
	}
	return nil
}
