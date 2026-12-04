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

// demoShotsMaxTicks bounds how long demoShots waits for its volley.
const demoShotsMaxTicks = 10 * sim.TickRate

// demoShotsShooters are player 1's units, spawned in a row beside its
// commander; each gets an unarmed target across from it.
var demoShotsShooters = []protocol.DefID{defs.DefenseTurret, defs.VehicleTank, defs.BotHeavy}

// demoShotsGap is the spacing (world units) of the shooters' row, and
// demoShotsRange how far across their targets stand.
const (
	demoShotsGap   = 22.0
	demoShotsRange = 70.0
)

// demoShots scripts a muzzle screenshot (C1) before the window opens: a
// defense turret, a tank and a heavy bot are spawned in a row beside player
// 1's commander, with enemy bot fabricators (unarmed, so nothing dies on our
// side) across from the row and from the commander. The game runs until at
// least three shots are in flight, all fired within the last few ticks, so
// the capture shows where they leave the barrels. It returns a camera
// direction over the middle of the scene, nudged behind the shooters so the
// screenshot cursor's hover marker lands on open ground. Use -dist 1.3 for a
// close-up; best with -ai=false.
func demoShots(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil || len(world.Players) < 2 {
		return mathx.Vec3{}, false
	}
	enemy := world.Players[1].ID
	up := c.Pos.Norm()
	across := c.Forward.ProjectOnPlane(up).Norm()
	if across == (mathx.Vec3{}) {
		across = up.AnyPerp()
	}
	row := up.Cross(across)
	r := c.Pos.Len()
	place := func(along, out float64) mathx.Vec3 {
		return up.Scale(r).Add(row.Scale(along)).Add(across.Scale(out)).Norm()
	}
	if world.SpawnUnit(defs.Get(defs.BotFabricator), enemy, c.Body, place(0, demoShotsRange)) == nil {
		fmt.Fprintln(os.Stderr, "demo-shots: could not spawn a target")
		return mathx.Vec3{}, false
	}
	for i, def := range demoShotsShooters {
		along := float64(i+1) * demoShotsGap
		if world.SpawnUnit(defs.Get(def), p.ID, c.Body, place(along, 0)) == nil ||
			world.SpawnUnit(defs.Get(defs.BotFabricator), enemy, c.Body, place(along, demoShotsRange)) == nil {
			fmt.Fprintf(os.Stderr, "demo-shots: could not spawn %s or its target\n", def)
			return mathx.Vec3{}, false
		}
	}
	view := place(1.5*demoShotsGap, demoShotsRange/2)
	seen := map[protocol.ProjectileID]int{} // first tick each shot was in a snapshot
	for tick := range demoShotsMaxTicks {
		game.Step(nil)
		fresh := 0
		for _, pr := range game.Snapshot().Projectiles {
			if _, ok := seen[pr.ID]; !ok {
				seen[pr.ID] = tick
			}
			if pr.Owner == p.ID && tick-seen[pr.ID] <= 2 {
				fresh++
			}
		}
		if fresh >= 3 {
			return view, true
		}
	}
	fmt.Fprintf(os.Stderr, "demo-shots: no volley after %d ticks\n", demoShotsMaxTicks)
	return view, false
}
