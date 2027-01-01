package main

import (
	"flag"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoArea shows the orders that a selection shares out over a circle (client/areahelp.go).
var demoArea = flag.String("demo-area", "", "with -screenshot -ai=false: a circle being dragged for 'assist' (builders, two factories and two unfinished buildings), 'load' or 'unload' (Storks and tanks); with -given behind it, such as 'load-given', the order has been given and they are at it")

// stageArea puts them beside player 1's commander and returns the middle of the circle.
func stageArea(w *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := w.Players[0]
	c := w.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	body, home := c.Body, c.Pos
	put := func(def protocol.DefID, dist, bearing float64) *sim.Unit {
		pos, ok := demoLandPoint(w, body, home, dist, bearing)
		if !ok {
			return nil
		}
		return w.SpawnUnit(defs.Get(def), p.ID, body, pos)
	}
	mid, _ := demoLandPoint(w, body, home, 75, 0)
	around := func(dist, bearing float64) mathx.Vec3 {
		pos, _ := demoLandPoint(w, body, mid, dist, bearing)
		return pos
	}
	mode := strings.TrimSuffix(*demoArea, "-given")
	if mode == "assist" {
		for i, def := range []protocol.DefID{defs.VehicleFactory, defs.BotFactory, defs.Radar, defs.DefenseTurret} {
			u := w.SpawnUnit(defs.Get(def), p.ID, body, around(34, 0.8+1.57*float64(i)))
			if u != nil && i >= 2 {
				u.Built, u.Health = 0.35, 0.35*u.Def.MaxHealth
			}
		}
		for i := range 8 {
			put(defs.VehicleFabricator, 78+float64(i/4)*10, 0.75+0.13*float64(i%4))
		}
	} else {
		for i := range 6 {
			put(defs.AirTransport, 70+float64(i/3)*16, 0.85+0.2*float64(i%3))
			w.SpawnUnit(defs.Get(defs.VehicleTank), p.ID, body, around(12+float64(i%2)*14, 1.05*float64(i)))
		}
	}
	game.Step(nil)
	if mode == "unload" { // each has one aboard already
		var tanks []protocol.EntityID
		var cmds []protocol.Command
		for _, u := range w.Units {
			if u.Def.ID == defs.VehicleTank {
				tanks = append(tanks, u.ID)
			}
		}
		for _, u := range w.Units {
			if u.Def.ID == defs.AirTransport && len(tanks) > 0 {
				cmds = append(cmds, protocol.Command{Player: p.ID, Kind: protocol.CmdLoad, Units: []protocol.EntityID{u.ID}, Target: tanks[0]})
				tanks = tanks[1:]
			}
		}
		game.Step(cmds)
		for range 15 * sim.TickRate {
			game.Step(nil)
		}
	}
	client.SetDemoArea(*demoArea, body, mid)
	return mid.Norm(), true
}
