package main

import (
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoFab shows the build menu of any builder, or the panel of any factory.
var demoFab = flag.String("demo-fab", "", "with -screenshot: put this def by player 1's commander, such as fab_bot_adv, and select only it (its build menu)")

// stageFab puts it there and looks at it.
func stageFab(w *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := w.Players[0]
	c := w.Unit(p.Commander)
	d := defs.Get(protocol.DefID(*demoFab))
	if c == nil || d == nil {
		return mathx.Vec3{}, false
	}
	if d.ID != defs.Commander {
		pos, ok := demoLandPoint(w, c.Body, c.Pos, 60, 2.4)
		if !ok || w.SpawnUnit(d, p.ID, c.Body, pos) == nil {
			return mathx.Vec3{}, false
		}
	}
	for range 5 {
		game.Step(nil)
	}
	return c.Pos.Norm(), true
}
