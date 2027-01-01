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
		f, ok := demoBuildFactory(world, game, c, defs.BotFactory)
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

// demoUnfinishedFactory scripts a G3 screenshot: player 1's commander starts
// a bot factory on the closest valid site, the game runs until it is about
// half built, and 3 raiders are queued on it. Commands only, through
// game.Step. The client (DemoFactory) then selects it, so the factory panel
// shows the queue and "waiting for construction". It returns the factory's
// direction for the camera.
func demoUnfinishedFactory(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	pos, ok := demoFactorySite(world, c, defs.BotFactory)
	if !ok {
		fmt.Fprintln(os.Stderr, "demo-factory-unfinished: no valid bot factory site near the commander")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: c.Body, Pos: pos, Def: defs.BotFactory}})
	for range demoFactoryMaxTicks {
		for _, u := range game.Snapshot().Units {
			if u.Owner == p.ID && u.Def == defs.BotFactory && u.Built >= 0.5 && u.Built < 1 {
				game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdQueueUnit,
					Units: []protocol.EntityID{u.ID}, Def: defs.BotRaider, Count: 3}})
				return u.Pos.Norm(), true
			}
		}
		game.Step(nil)
	}
	fmt.Fprintf(os.Stderr, "demo-factory-unfinished: factory not half built after %d ticks\n", demoFactoryMaxTicks)
	return mathx.Vec3{}, false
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

// demoBuildFactory has commander c build one factory of def on the closest
// valid site and runs the game until it is finished.
func demoBuildFactory(world *sim.World, game client.Sim, c *sim.Unit, def protocol.DefID) (protocol.UnitState, bool) {
	pos, ok := demoFactorySite(world, c, def)
	if !ok {
		fmt.Fprintf(os.Stderr, "demo: no valid %s site near the commander\n", def)
		return protocol.UnitState{}, false
	}
	game.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: c.Body, Pos: pos, Def: def}})
	for range demoFactoryMaxTicks {
		for _, u := range game.Snapshot().Units {
			if u.Owner == c.Owner && u.Def == def && u.Built >= 1 && u.Pos.Norm().AngleTo(pos.Norm()) < 1e-3 {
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

// demoOrbitalMaxTicks bounds how long demoOrbital waits for its launcher.
const demoOrbitalMaxTicks = 20 * 60 * sim.TickRate

// demoOrbitalUnits is what demoOrbital puts in orbit: 3 fighters and a
// laser satellite.
var demoOrbitalUnits = []protocol.DefID{defs.OrbitalFighter, defs.OrbitalFighter, defs.OrbitalFighter, defs.OrbitalLaser}

// demoOrbital scripts an orbital screenshot before the window opens: player
// 1's commander builds an orbital launcher next to it (a command, through
// game.Step), then 3 orbital fighters and a laser satellite are spawned in
// orbit around the launcher and the game runs 2 s. The units are spawned
// directly (world.SpawnUnit), like demoGameOver writes Health: a
// screenshot-only shortcut, because building ~1300 metal of orbital units on
// the commander's income alone takes minutes, and with the AI on, player 1
// lost before they were done once balance changed (E1). It returns a camera
// direction offset from the base, so the orbit height shows against the
// planet.
func demoOrbital(world *sim.World, game client.Sim) (mathx.Vec3, bool) {
	p := world.Players[0]
	c := world.Unit(p.Commander)
	if c == nil {
		return mathx.Vec3{}, false
	}
	body := c.Body
	pos, ok := demoFactorySite(world, c, defs.OrbitalLauncher)
	if !ok {
		fmt.Fprintln(os.Stderr, "demo-orbital: no valid launcher site near the commander")
		return mathx.Vec3{}, false
	}
	game.Step([]protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
		Body: body, Pos: pos, Def: defs.OrbitalLauncher}})
	built := false
	for range demoOrbitalMaxTicks {
		if built = slices.ContainsFunc(game.Snapshot().Units, func(u protocol.UnitState) bool {
			return u.Owner == p.ID && u.Def == defs.OrbitalLauncher && u.Built >= 1
		}); built {
			break
		}
		game.Step(nil)
	}
	if !built {
		fmt.Fprintf(os.Stderr, "demo-orbital: orbital launcher not built after %d ticks\n", demoOrbitalMaxTicks)
		return mathx.Vec3{}, false
	}
	up := pos.Norm()
	e1 := mathx.V3(0, 1, 0).ProjectOnPlane(up).Norm()
	if e1 == (mathx.Vec3{}) {
		e1 = up.AnyPerp()
	}
	e2 := up.Cross(e1)
	for i, def := range demoOrbitalUnits {
		a := float64(i) * 2 * math.Pi / float64(len(demoOrbitalUnits))
		off := e1.Scale(math.Cos(a)).Add(e2.Scale(math.Sin(a))).Scale(0.06)
		if world.SpawnUnit(defs.Get(def), p.ID, body, up.Add(off)) == nil {
			fmt.Fprintf(os.Stderr, "demo-orbital: could not spawn %s\n", def)
			return mathx.Vec3{}, false
		}
	}
	for range 2 * sim.TickRate {
		game.Step(nil)
	}
	// Camera 25° from the site, so the units sit up off the planet's face.
	return up.Scale(math.Cos(0.45)).Sub(e2.Scale(math.Sin(0.45))).Norm(), true
}

// demoBattleMaxTicks bounds how long runDemoBattle watches the AI game.
const demoBattleMaxTicks = 40 * 60 * sim.TickRate

// demoBattleMinShots is the fewest projectiles near one spot that
// runDemoBattle accepts as a fight worth a screenshot. It was 9 when the
// demo stopped at the first fight that big, but after E1/G4 the AI games on
// seeds 1, 2, 3 and 6 never got past 7-8 shots at once. runDemoBattle now
// picks the game's biggest fight anyway, so this is only a floor against
// capturing a lone stray shot: 4 still means several units firing together.
const demoBattleMinShots = 4

// runDemoBattle scripts a combat screenshot before the window opens: the
// computer opponent also plays player 1 (on top of whatever newWorld's game
// already drives), so both sides build up and attack. Everything goes
// through protocol Commands and Step.
//
// It does not stop at the first fight above a fixed size (that broke
// whenever balance changed how many shots fly at once). Pass 1 plays the
// game until it ends or demoBattleMaxTicks pass, and records the tick with
// the most projectiles within demoBattleRadius of each other (the earliest
// on a tie). Pass 2 replays a fresh world from newWorld to that tick (the
// sim and AI are deterministic) and returns that world and game, with the
// fight's planet-local direction for the camera. It fails, printing why and
// returning nil world and game, if the best fight has fewer than minShots
// shots or the replay diverges.
func runDemoBattle(newWorld func() (*sim.World, client.Sim), td protocol.TerrainData, minShots int) (*sim.World, client.Sim, mathx.Vec3, bool) {
	start := func() (*sim.World, client.Sim, *ai.Driver) {
		w, g := newWorld()
		return w, g, ai.NewDriver(g, ai.New(w.Players[0].ID, td))
	}
	w, g, drv := start()
	bestTick, bestN := 0, 0
	for tick := 1; tick <= demoBattleMaxTicks; tick++ {
		drv.Step(nil)
		if over, _, _ := w.GameOver(); over {
			break
		}
		if _, n := densestShots(g.Snapshot().Projectiles); n > bestN {
			bestTick, bestN = tick, n
		}
	}
	if bestN < minShots {
		fmt.Fprintf(os.Stderr, "demo-battle: no fight with %d+ shots near one spot in %d ticks (best %d)\n",
			minShots, w.Tick(), bestN)
		return nil, nil, mathx.Vec3{}, false
	}
	w, g, drv = start()
	for range bestTick {
		drv.Step(nil)
	}
	dir, n := densestShots(g.Snapshot().Projectiles)
	if n != bestN {
		fmt.Fprintf(os.Stderr, "demo-battle: replay diverged at tick %d (%d shots, want %d)\n", bestTick, n, bestN)
		return nil, nil, mathx.Vec3{}, false
	}
	fmt.Fprintf(os.Stderr, "demo-battle: %d shots in flight near one spot after %d ticks\n", n, bestTick)
	return w, g, dir, true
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
	for i := 2; i < len(world.Players); i++ { // who else is there is out before
		victims = append(victims, i)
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
			if u.Owner == p.ID && u.Def == def && u.Built >= 1 && u.Launch == 0 {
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
