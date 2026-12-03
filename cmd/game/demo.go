package main

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoFactoryMaxTicks bounds how long demoFactory waits for the factory.
const demoFactoryMaxTicks = 120 * sim.TickRate

// demoFactory scripts a factory-panel screenshot before the window opens:
// player 1's commander builds a bot factory on the closest valid site, the
// game runs until it is finished, and the factory queues a few units. It
// only issues protocol Commands through game.Step (the same path as the
// client); world is read to choose the site. It returns the factory's
// planet-local direction so the camera can be aimed at it.
func demoFactory(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	pos, ok := demoFactorySite(world, c, defs.BotFactory)
	if !ok {
		fmt.Fprintln(os.Stderr, "demo-factory: no valid bot factory site near the commander")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: c.Body, Pos: pos, Def: defs.BotFactory}})
	for range demoFactoryMaxTicks {
		for _, u := range game.Snapshot().Units {
			if u.Owner != p.ID || u.Def != defs.BotFactory || u.Built < 1 {
				continue
			}
			ids := []protocol.EntityID{u.ID}
			game.Step([]protocol.Command{
				{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: defs.BotRaider, Count: 3, Append: true},
				{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: defs.BotFabricator, Count: 1, Append: true},
				{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: defs.BotHeavy, Count: 2, Append: true},
			})
			return u.Pos.Norm(), true
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-factory: factory not finished after %d ticks\n", demoFactoryMaxTicks)
	return mathx.Vec3{}, false
}

// demoFactorySite is the closest cell to the commander where a structure of
// def can be placed without overlapping the commander.
func demoFactorySite(w *sim.World, c *sim.Unit, def protocol.DefID) (mathx.Vec3, bool) {
	b := w.Body(c.Body)
	if b == nil || b.Terrain == nil {
		return mathx.Vec3{}, false
	}
	pl := b.Terrain
	home := c.Pos.Norm()
	d := defs.Get(def)
	cells := make([]int32, len(pl.Cells))
	for i := range cells {
		cells[i] = int32(i)
	}
	dist := func(i int32) float64 { return pl.Cells[i].AngleTo(home) * b.Radius }
	slices.SortStableFunc(cells, func(x, y int32) int { return cmp.Compare(dist(x), dist(y)) })
	for _, i := range cells {
		pos := pl.Cells[i]
		if dist(i) < d.Radius+c.Def.Radius+2 {
			continue
		}
		if w.CanPlace(c.Owner, d, c.Body, pos) {
			return pos, true
		}
	}
	return mathx.Vec3{}, false
}

// demoOrbitalMaxTicks bounds how long demoOrbital waits for its orbital units.
const demoOrbitalMaxTicks = 20 * 60 * sim.TickRate

// demoOrbital scripts an orbital screenshot before the window opens: player
// 1's commander builds an orbital launcher next to it, the launcher queues 3
// orbital fighters and a laser satellite, and once they exist they fly a
// little away from the launcher (spread out) so the capture shows them in
// orbit over the base. Commands only, through game.Step; world is read to
// choose the site. It returns a camera direction offset from the base, so
// the orbit height shows against the planet.
func demoOrbital(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	pos, ok := demoFactorySite(world, c, defs.OrbitalLauncher)
	if !ok {
		fmt.Fprintln(os.Stderr, "demo-orbital: no valid launcher site near the commander")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: c.Body, Pos: pos, Def: defs.OrbitalLauncher}})
	queued := false
	for range demoOrbitalMaxTicks {
		var orbital []protocol.UnitState
		for _, u := range game.Snapshot().Units {
			if u.Owner != p.ID {
				continue
			}
			if !queued && u.Def == defs.OrbitalLauncher && u.Built >= 1 {
				ids := []protocol.EntityID{u.ID}
				game.Step([]protocol.Command{
					{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: defs.OrbitalFighter, Count: 3, Append: true},
					{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: defs.OrbitalLaser, Count: 1, Append: true},
				})
				queued = true
			}
			if u.Layer == protocol.LayerOrbital {
				orbital = append(orbital, u)
			}
		}
		if len(orbital) == 4 {
			return demoOrbitalSpread(game, p.ID, c.Body, pos, orbital), true
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-orbital: orbital units not built after %d ticks\n", demoOrbitalMaxTicks)
	return mathx.Vec3{}, false
}

// demoOrbitalSpread moves each orbital unit to its own point around the
// launcher at site, runs 10 s so they get there, and returns the camera
// direction: 25° from the site, so the units sit up off the planet's face.
func demoOrbitalSpread(game client.Sim, player protocol.PlayerID, body protocol.BodyID, site mathx.Vec3, units []protocol.UnitState) mathx.Vec3 {
	up := site.Norm()
	e1 := mathx.V3(0, 1, 0).ProjectOnPlane(up).Norm()
	if e1 == (mathx.Vec3{}) {
		e1 = up.AnyPerp()
	}
	e2 := up.Cross(e1)
	var cmds []protocol.Command
	for i, u := range units {
		a := float64(i) * 2 * math.Pi / float64(len(units))
		off := e1.Scale(math.Cos(a)).Add(e2.Scale(math.Sin(a))).Scale(0.06)
		cmds = append(cmds, protocol.Command{Player: player, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID},
			Body: body, Pos: up.Add(off).Norm()})
	}
	game.Step(cmds)
	for range 10 * sim.TickRate {
		game.Step(nil)
	}
	return up.Scale(math.Cos(0.45)).Sub(e2.Scale(math.Sin(0.45))).Norm()
}

// demoBattleMaxTicks bounds how long demoBattle waits for a fight.
const demoBattleMaxTicks = 40 * 60 * sim.TickRate

// demoBattleMinShots is how many projectiles must be in flight near one spot
// for runDemoBattle to call it a fight.
const demoBattleMinShots = 9

// runDemoBattle scripts a combat screenshot before the window opens: the
// computer opponent also plays player 1 (on top of game, which may already
// drive player 2), so both sides build up and attack. Everything goes
// through protocol Commands and game.Step. It stops at the first tick with
// at least demoBattleMinShots projectiles within demoBattleRadius of each
// other and returns that spot's planet-local direction for the camera.
func runDemoBattle(world *sim.World, game client.Sim, td protocol.TerrainData) (mathx.Vec3, bool) {
	drv := ai.NewDriver(game, ai.New(world.Players[0].ID, td))
	for tick := range demoBattleMaxTicks {
		drv.Step(nil)
		s := game.Snapshot()
		if dir, n := densestShots(s.Projectiles); n >= demoBattleMinShots {
			fmt.Fprintf(os.Stderr, "demo-battle: %d shots in flight near one spot after %d ticks\n", n, tick+1)
			return dir, true
		}
	}
	fmt.Fprintf(os.Stderr, "demo-battle: no fight after %d ticks\n", demoBattleMaxTicks)
	return mathx.Vec3{}, false
}

// demoBattleRadius is the neighborhood densestShots counts shots in.
const demoBattleRadius = 120.0

// densestShots returns the direction of the projectile with the most other
// projectiles within demoBattleRadius, and that count (itself included).
func densestShots(ps []protocol.ProjectileState) (mathx.Vec3, int) {
	best, bestN := mathx.Vec3{}, 0
	for _, p := range ps {
		n := 0
		for _, q := range ps {
			if q.Body == p.Body && q.Pos.Dist(p.Pos) <= demoBattleRadius {
				n++
			}
		}
		if n > bestN {
			best, bestN = p.Pos.Norm(), n
		}
	}
	return best, bestN
}

// demoGameOver ends the game for a screenshot of the game-over overlay:
// "victory" kills player 2's commander, "defeat" player 1's, "draw" both.
// Unlike demoFactory it writes sim state directly (sets Health to 0): a
// screenshot-only shortcut, since a real commander kill takes minutes. The
// sim's normal removeDead/updateGameOver path then does the rest. It
// returns player 1's start direction for the camera.
func demoGameOver(world *sim.World, game client.Sim, outcome string) (mathx.Vec3, bool) {
	var victims []int
	switch outcome {
	case "victory":
		victims = []int{1}
	case "defeat":
		victims = []int{0}
	case "draw":
		victims = []int{0, 1}
	default:
		fmt.Fprintf(os.Stderr, "demo-gameover: want victory, defeat or draw, got %q\n", outcome)
		return mathx.Vec3{}, false
	}
	if len(world.Players) < 2 {
		return mathx.Vec3{}, false
	}
	var dir mathx.Vec3
	if c := world.Unit(world.Players[0].Commander); c != nil {
		dir = c.Pos.Norm()
	}
	for _, i := range victims {
		if c := world.Unit(world.Players[i].Commander); c != nil {
			c.Health = 0
		}
	}
	game.Step(nil)
	if over, _, _ := world.GameOver(); !over {
		fmt.Fprintln(os.Stderr, "demo-gameover: the game did not end")
		return mathx.Vec3{}, false
	}
	return dir, dir != (mathx.Vec3{})
}
