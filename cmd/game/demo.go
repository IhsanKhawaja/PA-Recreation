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
// player 1's commander builds n bot factories (one after another) on the
// closest valid sites, the game runs until they are finished, and each
// queues a few units (the second one heavies first, so the multi-factory
// panel shows two rows in production). It only issues protocol Commands
// through game.Step (the same path as the client); world is read to choose
// the sites. It returns the first factory's planet-local direction so the
// camera can be aimed at it.
func demoFactory(world *sim.World, game client.Sim, n int) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	var facs []protocol.UnitState
	for range max(n, 1) {
		f, ok := demoBuildFactory(world, game, c)
		if !ok {
			return mathx.Vec3{}, false
		}
		facs = append(facs, f)
	}
	var cmds []protocol.Command
	for i, u := range facs {
		ids := []protocol.EntityID{u.ID}
		first, second := defs.BotRaider, defs.BotHeavy
		if i%2 == 1 {
			first, second = second, first
		}
		cmds = append(cmds,
			protocol.Command{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: first, Count: 3, Append: true},
			protocol.Command{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: defs.BotFabricator, Count: 1, Append: true},
			protocol.Command{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: ids, Def: second, Count: 2, Append: true},
			// T10: a rally point beside the factory, so the capture shows the marker.
			protocol.Command{Player: p.ID, Kind: protocol.CmdSetRally, Units: ids, Body: u.Body, Pos: demoRallyPoint(world, u)},
		)
	}
	game.Step(cmds)
	// Run until the first factory's item is partway, so the panel's progress bar shows.
	for range demoFactoryMaxTicks {
		s := game.Snapshot()
		if i := slices.IndexFunc(s.Units, func(v protocol.UnitState) bool { return v.ID == facs[0].ID }); i < 0 || s.Units[i].QueueProgress >= 0.4 {
			break
		}
		game.Step(nil)
	}
	return facs[0].Pos.Norm(), true
}

// demoBuilders scripts a build-menu screenshot (U2): demoFactory builds a
// bot factory and queues raiders then a fabricator, and the game runs until
// player 1 has a finished bot fabricator. The client then selects every own
// mobile unit (commander, raiders, fabricator), so the build menu shows a
// Commander tab and a Bot Fabricator tab.
func demoBuilders(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	dir, ok := demoFactory(world, game, 1)
	if !ok {
		return mathx.Vec3{}, false
	}
	owner := world.Players[0].ID
	for range demoFactoryMaxTicks {
		if slices.ContainsFunc(game.Snapshot().Units, func(u protocol.UnitState) bool {
			return u.Owner == owner && u.Def == defs.BotFabricator && u.Built >= 1
		}) {
			return dir, true
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-builders: no bot fabricator after %d ticks\n", demoFactoryMaxTicks)
	return dir, false
}

// demoBuildFactory has commander c build one bot factory on the closest
// valid site and runs the game until it is finished.
func demoBuildFactory(world *sim.World, game client.Sim, c *sim.Unit) (protocol.UnitState, bool) {
	pos, ok := demoFactorySite(world, c, defs.BotFactory)
	if !ok {
		fmt.Fprintln(os.Stderr, "demo-factory: no valid bot factory site near the commander")
		return protocol.UnitState{}, false
	}
	game.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: c.Body, Pos: pos, Def: defs.BotFactory}})
	for range demoFactoryMaxTicks {
		for _, u := range game.Snapshot().Units {
			if u.Owner == c.Owner && u.Def == defs.BotFactory && u.Built >= 1 && u.Pos.Norm().AngleTo(pos.Norm()) < 1e-3 {
				return u, true
			}
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-factory: factory not finished after %d ticks\n", demoFactoryMaxTicks)
	return protocol.UnitState{}, false
}

// demoRallyPoint is a planet-local surface point about 60 from factory f,
// on the land cell closest to that distance (toward the north, else any).
func demoRallyPoint(w *sim.World, f protocol.UnitState) mathx.Vec3 {
	b := w.Body(f.Body)
	if b == nil || b.Terrain == nil {
		return mathx.Vec3{}
	}
	pl := b.Terrain
	home := f.Pos.Norm()
	best, bestErr := -1, math.Inf(1)
	for i, c := range pl.Cells {
		if pl.Water[i] {
			continue
		}
		if e := math.Abs(c.AngleTo(home)*b.Radius-60) - 0.01*c.Y; e < bestErr {
			best, bestErr = i, e
		}
	}
	if best < 0 {
		return mathx.Vec3{}
	}
	return pl.Cells[best].Scale(pl.Heights[best])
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

// demoTransferMaxTicks bounds each stage of demoTransfer.
const demoTransferMaxTicks = 5 * 60 * sim.TickRate

// demoTransfer scripts an interplanetary transfer screenshot before the
// window opens (commands only, through game.Step; world is read to choose
// sites): player 1's commander builds an orbital launcher, it builds a
// lander, and the lander transfers to a land metal spot on the moon. With
// stage "transit" it stops halfway and returns a side-on camera direction
// for the home planet; with "landed" it waits for the landing, orders the new
// fabricator to build an extractor on the spot, runs 4 s, and returns the
// spot's direction (pair with -focus 2). With "ready" it stops once the
// lander is built (not sent) and returns the spot's direction, for the
// landing-preview capture (-focus 2 -demo-target water|land).
func demoTransfer(world *sim.World, game client.Sim, stage string) (mathx.Vec3, bool) {
	if stage != "transit" && stage != "landed" && stage != "ready" {
		fmt.Fprintf(os.Stderr, "demo-transfer: want transit, landed or ready, got %q\n", stage)
		return mathx.Vec3{}, false
	}
	moon := world.Body(sim.MoonID)
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if moon == nil || c == nil {
		fmt.Fprintln(os.Stderr, "demo-transfer: needs the moon (-moon) and player 1's commander")
		return mathx.Vec3{}, false
	}
	spot, ok := mathx.Vec3{}, false
	for _, m := range moon.Terrain.MetalSpots {
		if !moon.Terrain.Water[m] {
			spot, ok = moon.Terrain.Cells[m], true
			break
		}
	}
	site, okSite := demoFactorySite(world, c, defs.OrbitalLauncher)
	if !ok || !okSite {
		fmt.Fprintln(os.Stderr, "demo-transfer: no launcher site or no land metal spot on the moon")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: c.Body, Pos: site, Def: defs.OrbitalLauncher}})
	// own returns player 1's first finished unit of def, if any.
	own := func(def protocol.DefID) (protocol.UnitState, bool) {
		for _, u := range game.Snapshot().Units {
			if u.Owner == p.ID && u.Def == def && u.Built >= 1 {
				return u, true
			}
		}
		return protocol.UnitState{}, false
	}
	wait := func(what string, done func() bool) bool {
		for range demoTransferMaxTicks {
			if done() {
				return true
			}
			game.Step(nil)
		}
		fmt.Fprintf(os.Stderr, "demo-transfer: %s not done after %d ticks\n", what, demoTransferMaxTicks)
		return false
	}
	var launcher, lander protocol.UnitState
	if !wait("launcher", func() bool { launcher, ok = own(defs.OrbitalLauncher); return ok }) {
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{launcher.ID}, Def: defs.OrbitalLander, Count: 1}})
	if !wait("lander", func() bool { lander, ok = own(defs.OrbitalLander); return ok }) {
		return mathx.Vec3{}, false
	}
	if stage == "ready" {
		// T13: stop before the transfer, so a capture with -focus 2 and
		// -demo-target water|land shows the landing preview on the moon.
		return spot, true
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{lander.ID}, Body: sim.MoonID, Pos: spot}})
	u := world.Unit(lander.ID)
	if u == nil || !u.InTransit() {
		fmt.Fprintln(os.Stderr, "demo-transfer: the transfer was rejected")
		return mathx.Vec3{}, false
	}
	if stage == "transit" {
		start := u.Pos
		half := moon.Pos.Sub(start).Len() / 2
		if !wait("half the trip", func() bool { return u.Pos.Sub(start).Len() >= half }) {
			return mathx.Vec3{}, false
		}
		// Mostly side-on to the home-moon line, from a little behind the home
		// planet, so the planet, the lander and the moon all fit in the frame.
		side := moon.Pos.Cross(mathx.V3(0, 1, 0)).Norm()
		return side.Sub(moon.Pos.Norm().Scale(0.8)).Add(mathx.V3(0, 0.4, 0)).Norm(), true
	}
	if !wait("landing", func() bool { return u.Body == sim.MoonID }) {
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{u.ID},
		Body: sim.MoonID, Pos: spot, Def: defs.MetalExtractor}})
	for range 4 * sim.TickRate {
		game.Step(nil)
	}
	return spot, true
}
