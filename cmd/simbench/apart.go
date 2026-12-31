package main

import (
	"flag"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Matches with a commander dug in on another planet: the ones that used to have
// no end. -apart is short for -planets 2 -starts 1,2 (planets.go).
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
