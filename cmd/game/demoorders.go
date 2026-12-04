package main

import (
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoOrders scripts an order-lines screenshot (V2) before the window opens.
// Next to player 1's commander it spawns (world.SpawnUnit, a screenshot-only
// shortcut like demoOrbital):
//   - a raider with 4 shift-queued move waypoints;
//   - a group of group tanks moved to one point together;
//   - two tanks ordered to attack an enemy heavy bot, and a scout on
//     attack-move.
//
// The orders are real commands (game.Step) and the game then runs half a
// second, so the units are on their way. The client selects every own unit
// with orders (Config.DemoOrders). With a large group this doubles as the V2
// stress test (50+ selected units with queues). It returns a camera
// direction over the scene.
func demoOrders(world *sim.World, game client.Sim, group int) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	body := c.Body
	home := c.Pos
	spawn := func(def protocol.DefID, owner protocol.PlayerID, dist, bearing float64) (protocol.EntityID, bool) {
		pos, ok := demoLandPoint(world, body, home, dist, bearing)
		if !ok {
			return 0, false
		}
		u := world.SpawnUnit(defs.Get(def), owner, body, pos)
		if u == nil {
			fmt.Fprintf(os.Stderr, "demo-orders: could not spawn %s\n", def)
			return 0, false
		}
		return u.ID, true
	}
	point := func(dist, bearing float64) mathx.Vec3 {
		pos, _ := demoLandPoint(world, body, home, dist, bearing)
		return pos
	}
	var cmds []protocol.Command
	move := func(units []protocol.EntityID, kind protocol.CommandKind, pos mathx.Vec3, appendIt bool) {
		cmds = append(cmds, protocol.Command{Player: p.ID, Kind: kind, Units: units, Body: body, Pos: pos, Append: appendIt})
	}

	// One raider, 4 shift-queued waypoints (the acceptance case).
	raider, ok := spawn(defs.BotRaider, p.ID, 30, 0)
	if !ok {
		return mathx.Vec3{}, false
	}
	for i, wp := range [][2]float64{{70, -0.5}, {110, -0.2}, {120, 0.35}, {85, 0.7}} {
		move([]protocol.EntityID{raider}, protocol.CmdMove, point(wp[0], wp[1]), i > 0)
	}

	// A group moved together.
	var tanks []protocol.EntityID
	cx, cy := 40*math.Cos(2.0), 40*math.Sin(2.0) // block center, tangent coordinates
	for i := range group {
		x := cx + float64(i%8-4)*9
		y := cy + float64(i/8-group/16)*9
		id, ok := spawn(defs.VehicleTank, p.ID, math.Hypot(x, y), math.Atan2(y, x))
		if !ok {
			return mathx.Vec3{}, false
		}
		tanks = append(tanks, id)
	}
	if len(tanks) > 0 {
		move(tanks, protocol.CmdMove, point(150, 2.3), false)
	}
	if group > 6 { // stress test: everyone gets a queue
		for _, wp := range [][2]float64{{190, 2.7}, {150, 3.1}} {
			move(tanks, protocol.CmdMove, point(wp[0], wp[1]), true)
		}
	}

	// An attack order on an enemy, and an attack-move.
	enemy, ok := spawn(defs.BotHeavy, world.Players[1].ID, 130, -1.6)
	if !ok {
		return mathx.Vec3{}, false
	}
	var attackers []protocol.EntityID
	for i := range 2 {
		id, ok := spawn(defs.VehicleTank, p.ID, 35, -1.3-float64(i)*0.25)
		if !ok {
			return mathx.Vec3{}, false
		}
		attackers = append(attackers, id)
	}
	cmds = append(cmds, protocol.Command{Player: p.ID, Kind: protocol.CmdAttack, Units: attackers, Target: enemy})
	scout, ok := spawn(defs.VehicleScout, p.ID, 30, -2.4)
	if !ok {
		return mathx.Vec3{}, false
	}
	move([]protocol.EntityID{scout}, protocol.CmdAttackMove, point(115, -2.6), false)

	game.Step(cmds)
	for range sim.TickRate / 2 {
		game.Step(nil)
	}
	return home.Norm(), true
}

// demoLandPoint is the planet-local surface point of the land cell closest to
// the point dist (planet units, along the surface) from center, at bearing
// radians around center's up (0 = toward the north pole's side).
func demoLandPoint(w *sim.World, body protocol.BodyID, center mathx.Vec3, dist, bearing float64) (mathx.Vec3, bool) {
	b := w.Body(body)
	if b == nil || b.Terrain == nil {
		return mathx.Vec3{}, false
	}
	pl := b.Terrain
	up := center.Norm()
	e1 := mathx.V3(0, 1, 0).ProjectOnPlane(up).Norm()
	if e1 == (mathx.Vec3{}) {
		e1 = up.AnyPerp()
	}
	e2 := up.Cross(e1)
	ang := dist / b.Radius
	side := e1.Scale(math.Cos(bearing)).Add(e2.Scale(math.Sin(bearing)))
	want := up.Scale(math.Cos(ang)).Add(side.Scale(math.Sin(ang))).Norm()
	best, bestD := -1, math.Inf(1)
	for i, c := range pl.Cells {
		if pl.Water[i] {
			continue
		}
		if d := c.AngleTo(want); d < bestD {
			best, bestD = i, d
		}
	}
	if best < 0 {
		fmt.Fprintln(os.Stderr, "demo-orders: no land on this body")
		return mathx.Vec3{}, false
	}
	return pl.Cells[best].Scale(pl.Heights[best]), true
}
