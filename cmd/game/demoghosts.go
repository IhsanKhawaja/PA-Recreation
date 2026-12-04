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

// demoGhostSite is one enemy structure -demo-ghosts spawns: def, offset
// from the cluster center (distance, bearing) and build progress.
type demoGhostSite struct {
	def         protocol.DefID
	dist, angle float64
	built       float64
}

var demoGhostSites = []demoGhostSite{
	{def: defs.EnergyPlant, dist: 0, angle: 0, built: 1},
	{def: defs.EnergyPlant, dist: 28, angle: 0.4, built: 1},
	{def: defs.EnergyPlant, dist: 28, angle: 2.6, built: 0.4}, // a construction site: its ghost stays small
	{def: defs.BotFactory, dist: 45, angle: 4.4, built: 1},
}

const (
	demoGhostDist     = 210  // cluster distance from player 1's commander (its vision is ~104)
	demoGhostMaxTicks = 4000 // give up waiting for the scout after this
)

// demoGhosts scripts a G8 screenshot before the window opens: a cluster of
// player 2 structures is spawned (world.SpawnUnit, a screenshot-only
// shortcut) out of player 1's sight, with a player 1 bot fabricator beside
// it as a scout. mode "seen" stops once the scout sees them; "ghost" and
// "before" walk the scout home (a move command) until the cluster is out of
// sight, so player 1 has ghosts of it ("before" strips them from the
// snapshot in main, which is what the game showed before G8). It returns a
// camera direction over the cluster.
func demoGhosts(world *sim.World, game client.Sim, mode string) (mathx.Vec3, bool) {
	if mode != "seen" && mode != "ghost" && mode != "before" {
		fmt.Fprintln(os.Stderr, "demo-ghosts: mode must be seen, ghost or before")
		return mathx.Vec3{}, false
	}
	c := world.Unit(world.Players[0].Commander)
	if c == nil || len(world.Players) < 2 {
		return mathx.Vec3{}, false
	}
	body, home := c.Body, c.Pos
	var center mathx.Vec3
	var scout *sim.Unit
	for k := range 8 {
		ctr, ok := demoLandPoint(world, body, home, demoGhostDist, float64(k)*0.785)
		if !ok {
			continue
		}
		var pts []mathx.Vec3
		for _, s := range demoGhostSites {
			if p, ok := demoLandPoint(world, body, ctr, s.dist, s.angle); ok && p.Sub(ctr).Len() < s.dist+15 {
				pts = append(pts, p)
			}
		}
		if len(pts) < len(demoGhostSites) {
			continue
		}
		for i, s := range demoGhostSites {
			if u := world.SpawnUnit(defs.Get(s.def), world.Players[1].ID, body, pts[i]); u != nil {
				u.Built = s.built
			}
		}
		sp, ok := demoLandPoint(world, body, ctr, 30, 5.5)
		if !ok {
			continue
		}
		scout = world.SpawnUnit(defs.Get(defs.BotFabricator), world.Players[0].ID, body, sp)
		center = ctr
		break
	}
	if scout == nil {
		fmt.Fprintln(os.Stderr, "demo-ghosts: no land for the cluster")
		return mathx.Vec3{}, false
	}
	view, ok := game.(interface {
		SnapshotFor(protocol.PlayerID) protocol.Snapshot
	})
	if !ok {
		return mathx.Vec3{}, false
	}
	sees := func() bool {
		for _, u := range view.SnapshotFor(1).Units {
			if u.Owner == 2 && u.Def == defs.EnergyPlant {
				return true
			}
		}
		return false
	}
	for range demoGhostMaxTicks {
		if sees() {
			break
		}
		game.Step(nil)
	}
	if mode == "seen" {
		return center.Norm(), true
	}
	game.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{scout.ID}, Body: body, Pos: home}})
	for range demoGhostMaxTicks {
		if len(view.SnapshotFor(1).Ghosts) == len(demoGhostSites) && !sees() {
			return center.Norm(), true
		}
		game.Step(nil)
	}
	fmt.Fprintln(os.Stderr, "demo-ghosts: the cluster never became ghosts")
	return mathx.Vec3{}, false
}

// noGhosts strips Ghosts from every snapshot: the view before G8.
type noGhosts struct{ client.Sim }

func (n noGhosts) Snapshot() protocol.Snapshot {
	s := n.Sim.Snapshot()
	s.Ghosts = nil
	return s
}
