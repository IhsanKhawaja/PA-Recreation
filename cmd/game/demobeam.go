package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoBeamsMaxTicks bounds each stage of demoBeams.
const demoBeamsMaxTicks = 5 * 60 * sim.TickRate

// demoBeams scripts a build-beam screenshot (V4) before the window opens,
// commands only: player 1's commander builds a bot factory, which makes two
// fabricators and then raiders. The commander starts an vehicle factory, one
// fabricator assists it and the other assists the factory, so the capture
// shows a builder beam, two assist beams and a factory beam. With "full" it
// stops while every build runs at 100% efficiency; with "low" it keeps
// adding builds until player 1's metal runs dry and efficiency is below
// 60%. It returns a camera direction beside the builders (demoBeamsView).
func demoBeams(world *sim.World, game client.Sim, mode string) (mathx.Vec3, bool) {
	if mode != "full" && mode != "low" {
		fmt.Fprintf(os.Stderr, "demo-beams: want full or low, got %q\n", mode)
		return mathx.Vec3{}, false
	}
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	fac, ok := demoBuildFactory(world, game, c, defs.BotFactory)
	if !ok {
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{
		{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{fac.ID}, Def: defs.BotFabricator, Count: 2},
		{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{fac.ID}, Def: defs.BotRaider, Count: 20, Append: true},
	})
	var fabs []protocol.EntityID
	for range demoBeamsMaxTicks {
		fabs = fabs[:0]
		for _, u := range game.Snapshot().Units {
			if u.Owner == p.ID && u.Def == defs.BotFabricator && u.Built >= 1 {
				fabs = append(fabs, u.ID)
			}
		}
		if len(fabs) >= 2 {
			break
		}
		game.Step(nil)
	}
	if len(fabs) < 2 {
		fmt.Fprintln(os.Stderr, "demo-beams: fabricators not built")
		return mathx.Vec3{}, false
	}
	site, ok := demoFactorySite(world, c, defs.VehicleFactory)
	if !ok {
		fmt.Fprintln(os.Stderr, "demo-beams: no vehicle factory site")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID}, Body: c.Body, Pos: site, Def: defs.VehicleFactory}})
	// Wait for the commander to start it, then send the fabricators.
	var site2 protocol.EntityID
	for range demoBeamsMaxTicks {
		if i := slices.IndexFunc(game.Snapshot().Units, func(u protocol.UnitState) bool {
			return u.Owner == p.ID && u.Def == defs.VehicleFactory && u.Built < 1
		}); i >= 0 {
			site2 = game.Snapshot().Units[i].ID
			break
		}
		game.Step(nil)
	}
	if site2 == 0 {
		fmt.Fprintln(os.Stderr, "demo-beams: vehicle factory not started")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{
		{Player: p.ID, Kind: protocol.CmdAssist, Units: fabs[:1], Target: site2},
		{Player: p.ID, Kind: protocol.CmdAssist, Units: fabs[1:2], Target: fac.ID},
	})
	// done reports whether the capture moment has come: every builder is
	// putting progress in, at the efficiency the mode asks for. It also
	// keeps center, the mean direction of the builders.
	var center mathx.Vec3
	done := func() bool {
		s := game.Snapshot()
		eff := 1.0
		for _, ps := range s.Players {
			if ps.ID == p.ID {
				eff = min(ps.Metal.Efficiency, ps.Energy.Efficiency)
			}
		}
		building := 0
		center = mathx.Vec3{}
		for _, u := range s.Units {
			if u.Owner == p.ID && u.Building != 0 {
				building++
				center = center.Add(u.Pos.Norm())
			}
		}
		if building < 4 {
			return false
		}
		if mode == "full" {
			return eff >= 1
		}
		return eff < 0.6
	}
	if mode == "low" {
		// Income is high enough that the starting stock would last the whole
		// build; spend it so the shortage shows at once (M1).
		world.Players[0].Metal.Stored = 0
	}
	for range demoBeamsMaxTicks {
		if done() {
			return demoBeamsView(center.Norm()), true
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-beams: %s-efficiency moment not reached after %d ticks\n", mode, demoBeamsMaxTicks)
	return fac.Pos.Norm(), false
}

// demoBeamsTilt is how far (radians) the camera direction is from the base.
const demoBeamsTilt = 0.1

// demoBeamsView tilts up (a base's direction) demoBeamsTilt sideways (along
// the latitude line), so the base sits beside the screen center: the
// screenshot cursor hovers there, and its hover marker stays off the base.
func demoBeamsView(up mathx.Vec3) mathx.Vec3 {
	side := up.Cross(mathx.V3(0, 1, 0)).Norm()
	if side == (mathx.Vec3{}) {
		side = up.AnyPerp().Norm()
	}
	return up.Scale(mathx.Cos(demoBeamsTilt)).Add(side.Scale(mathx.Sin(demoBeamsTilt))).Norm()
}
