package main

import (
	"fmt"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoAimLead is how long (ticks) demoAim runs the game after giving its
// orders, before the window opens.
const demoAimLead = 3 * sim.TickRate

// demoAim scripts a turret-aim screenshot (A2) before the window opens. On
// land about 60 from player 1's commander, three player 1 tanks drive side
// by side across the scene while an enemy bot factory (unarmed, so it
// lasts) and a heavy bot (which shoots back) stand off to their side, and a
// player 1 defense turret covers them. The tanks' hulls follow their path
// while their turrets, and the defense turret's, swing toward the enemies.
// Units are spawned directly (world.SpawnUnit), like demoOrbital: a
// screenshot-only shortcut. The move order goes through game.Step. It
// returns the scene's planet-local direction for the camera.
func demoAim(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p1, p2 := world.Players[0], world.Players[1]
	c := world.Unit(p1.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	b := world.Body(c.Body)
	center := demoRallyPoint(world, protocol.UnitState{Body: c.Body, Pos: c.Pos})
	if b == nil || center == (mathx.Vec3{}) {
		fmt.Fprintln(os.Stderr, "demo-aim: no land site near the commander")
		return mathx.Vec3{}, false
	}
	up := center.Norm()
	e1 := c.Pos.Norm().ProjectOnPlane(up).Norm().Scale(-1) // away from the commander
	if e1 == (mathx.Vec3{}) {
		e1 = up.AnyPerp()
	}
	e2 := up.Cross(e1)
	// at is the surface direction a world units along e1 and s along e2
	// from the center. The commander is near a = -60, s = 0.
	at := func(a, s float64) mathx.Vec3 {
		return up.Add(e1.Scale(a / b.Radius)).Add(e2.Scale(s / b.Radius)).Norm()
	}
	spawn := func(def protocol.DefID, owner protocol.PlayerID, a, s float64) *sim.Unit {
		u := world.SpawnUnit(defs.Get(def), owner, c.Body, at(a, s))
		if u == nil {
			fmt.Fprintf(os.Stderr, "demo-aim: could not spawn %s\n", def)
		}
		return u
	}
	var tanks []protocol.EntityID
	for _, a := range []float64{-18, 0, 18} {
		u := spawn(defs.VehicleTank, p1.ID, a, -70)
		if u == nil {
			return mathx.Vec3{}, false
		}
		tanks = append(tanks, u.ID)
	}
	if spawn(defs.DefenseTurret, p1.ID, -30, 40) == nil ||
		spawn(defs.BotFactory, p2.ID, 55, -10) == nil ||
		spawn(defs.BotHeavy, p2.ID, 50, 35) == nil {
		return mathx.Vec3{}, false
	}
	dest := at(0, 150).Scale(b.Radius)
	game.Step([]protocol.Command{{Player: p1.ID, Kind: protocol.CmdMove, Units: tanks, Body: c.Body, Pos: dest}})
	for range demoAimLead {
		game.Step(nil)
	}
	return at(10, 5), true
}
