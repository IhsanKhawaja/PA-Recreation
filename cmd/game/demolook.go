package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Flags of the graphics look test (docs/looktest/README.md).
var (
	lookFlag   = flag.String("look", "", "graphics quality: 'classic', 'low' or 'high' (default: the Quality setting)")
	lookQual   = flag.String("demo-quality", "", "with -screenshot: switch through these qualities while running, one every 10 frames, such as 'low,high,classic'")
	lookMatch  = flag.Float64("demo-match", 0, "watch the AI play every side, starting this many minutes in; the camera follows the fighting")
	lookScale  = flag.Float64("look-scale", 0, "at high quality: scene pixels drawn per window pixel, each way (1 = fastest, 2 = smoothest edges, 0 = by window size)")
	lookScene  = flag.String("look-shot", "", "staged look scene with a fixed camera: 'tank', 'factory', 'base', 'rts', 'clip' (moves through them), or the battle: 'war', 'war-low', 'war-base', 'war-top', 'fleet', 'film' (cuts between them); 'biome:jungle' and so on looks over a biome, 'tour' over each in turn, 'site:forest' has a factory built in one")
	lookClean  = flag.Bool("clean", false, "hide panels, rings and labels")
	lookRecord = flag.String("record", "", "save -frames frames as PNGs in this folder, the game advancing 1/60 s per frame")
	lookFrom   = flag.Int("record-from", 0, "with -record or -screenshot: play this many frames of 1/60 s first without drawing them")
	lookEvery  = flag.Int("record-every", 1, "with -record: save only every so many frames, for a quick look")
	lookSheet  = flag.String("lineup-sheet", "", "with -demo-lineup: save a close-up of every model in this folder and quit")
	lookArmy   = flag.Bool("fake-detailed", false, "with -fakeunits: only light tanks and vehicle factories (the two remade models)")
)

// setupLook reads the look flags into cfg.
func setupLook(cfg *client.Config) {
	if *lookFlag != "" {
		if _, err := client.ParseQuality(*lookFlag); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	cfg.Look, cfg.LookScale, cfg.LookShot = *lookFlag, *lookScale, *lookScene
	cfg.Effects = effectsFlag // demoeffects.go
	cfg.RecordFrom, cfg.RecordEvery = *lookFrom, *lookEvery
	cfg.DemoTour = *demoTour
	cfg.DemoAlert = *demoAlert // demolaunch.go
	cfg.DemoCamera = *demoCamera
	cfg.DemoPings = *demoRules == "pings" || *demoRules == "alliances" // demorules.go
	cfg.DemoMatch = *lookMatch > 0 && *styleLook == ""
	if *lookQual != "" {
		cfg.DemoQuality = strings.Split(*lookQual, ",")
	}
	cfg.LineupSheet = *lookSheet
	cfg.Clean, cfg.RecordDir, cfg.FakeDetailed = *lookClean, *lookRecord, *lookArmy
}

// stageMatch is a match between AIs, *lookMatch minutes in.
func stageMatch(w *sim.World, terrain []protocol.TerrainData) client.Sim {
	g := bothAI(w, terrain)
	for range int(*lookMatch * 60 * sim.TickRate) {
		g.Step(nil)
	}
	fmt.Printf("match: %.1f minutes in, %d units\n", *lookMatch, len(w.Snapshot().Units))
	return g
}

// lookSite finds the best stage for the staged scene: a gentle grassy spot
// with room around it, some stony ground and water in sight. It returns the
// cell and the way the factory should face (toward the water).
func lookSite(td protocol.TerrainData) (int, mathx.Vec3) {
	top := td.SeaLevel
	for _, h := range td.Heights {
		top = math.Max(top, h)
	}
	best, bestScore := 0, math.Inf(-1)
	var bestFwd mathx.Vec3
	for i, c := range td.Cells {
		h := td.Heights[i]
		if td.Water[i] || h-td.SeaLevel < 0.06*(top-td.SeaLevel) || h-td.SeaLevel > 0.4*(top-td.SeaLevel) {
			continue
		}
		rough, cliffs, wet := 0.0, 0.0, 0.0
		var toWater mathx.Vec3
		ok := true
		for j, d := range td.Cells {
			dot := c.Dot(d)
			if dot < 0.955 { // about 150 units
				continue
			}
			dist := math.Acos(math.Min(1, dot)) * td.Radius
			switch {
			case dist < 52:
				if td.Water[j] || (td.Cliff != nil && td.Cliff[j]) {
					ok = false
				}
				rough = math.Max(rough, math.Abs(td.Heights[j]-h))
			case dist < 150:
				if td.Water[j] {
					wet++
					toWater = toWater.Add(d.Sub(c).ProjectOnPlane(c).Norm())
				} else if td.Heights[j]-h > 6 {
					cliffs++
				}
			}
			if !ok {
				break
			}
		}
		if !ok {
			continue
		}
		s := -rough*6 + math.Min(wet, 60)*0.4 + math.Min(cliffs, 60)*0.4
		if s > bestScore {
			best, bestScore, bestFwd = i, s, toWater
		}
	}
	return best, bestFwd
}

// stageLook places the staged scene before the window opens: a vehicle
// factory at work, the hero tank in front of it, and a few more tanks, two of
// them driving past. World.SpawnUnit is a screenshot-only shortcut, as in the
// other demos.
func stageLook(world *sim.World, game client.Sim) bool {
	td, ok := world.Terrain(1)
	p := world.Players[0]
	if !ok {
		return false
	}
	if strings.HasPrefix(*lookScene, "biome:") || *lookScene == "tour" {
		return true
	}
	if name, yes := strings.CutPrefix(*lookScene, "site:"); yes {
		return stageSite(world, game, td, name)
	}
	if strings.HasPrefix(*lookScene, "war") || *lookScene == "fleet" || *lookScene == "film" {
		return stageWar(world, game, td)
	}
	cell, face := lookSite(td)
	up := td.Cells[cell]
	fac := world.SpawnUnit(defs.Get(defs.VehicleFactory), p.ID, 1, up)
	if fac == nil {
		return false
	}
	// Face so that the water lies to the left of the bay, in most of the shots.
	if _, n, f := client.LookFrame(up, face); face != (mathx.Vec3{}) {
		fac.Forward = f.Cross(n).Scale(-1)
	}
	right, _, fwd := client.LookFrame(up, fac.Forward)
	place := func(v mathx.Vec3) mathx.Vec3 {
		return up.Scale(fac.Pos.Len()).Add(right.Scale(v.X)).Add(fwd.Scale(v.Z)).Norm()
	}
	put := func(v mathx.Vec3, heading float64) *sim.Unit {
		u := world.SpawnUnit(defs.Get(defs.VehicleTank), p.ID, 1, place(v))
		if u != nil {
			a := heading * math.Pi / 180
			u.Forward = right.Scale(math.Sin(a)).Add(fwd.Scale(math.Cos(a))).ProjectOnPlane(u.Pos.Norm()).Norm()
		}
		return u
	}
	put(client.LookTankSpot, 14)
	put(mathx.V3(-13, 0, 33), 8)
	put(mathx.V3(-27, 0, 30), -4)
	drive := []*sim.Unit{put(mathx.V3(32, 0, -4), 0), put(mathx.V3(43, 0, -16), 0)}
	sun := right.Scale(-0.62).Add(up.Scale(0.62)).Add(fwd.Scale(0.42)).Norm()
	client.LookSunDir = &sun
	var cmds []protocol.Command
	for i, u := range drive {
		if u == nil {
			continue
		}
		cmds = append(cmds, protocol.Command{Player: p.ID, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1,
			Pos: place(mathx.V3(30+float64(i)*13, 0, 190)).Scale(fac.Pos.Len())})
	}
	cmds = append(cmds, protocol.Command{Player: p.ID, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{fac.ID}, Def: defs.VehicleTank, Count: 5, Append: true})
	game.Step(cmds)
	return true
}

// stageSite has three fabricators start a vehicle factory in the middle of a
// biome, to show the site being cleared.
func stageSite(world *sim.World, game client.Sim, td protocol.TerrainData, biome string) bool {
	ground := lookgen.NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), 2)
	at, toward := ground.Stretch(biome, client.SiteReach)
	if at == (mathx.Vec3{}) {
		return false
	}
	p := world.Players[0]
	p.Metal.Stored, p.Energy.Stored = 1e5, 1e6
	client.LookSpot = &[2]mathx.Vec3{at, toward}
	right, up, fwd := client.LookFrame(at, toward)
	var ids []protocol.EntityID
	for _, v := range [][2]float64{{-30, -20}, {31, -16}, {-6, -33}} {
		dir := up.Scale(td.Radius).Add(right.Scale(v[0])).Add(fwd.Scale(v[1])).Norm()
		if u := world.SpawnUnit(defs.Get(defs.VehicleFabricator), p.ID, 1, dir); u != nil {
			u.Forward = at.Sub(u.Pos).ProjectOnPlane(dir).Norm()
			ids = append(ids, u.ID)
		}
	}
	laterCmds = []protocol.Command{{Player: p.ID, Kind: protocol.CmdBuild, Units: ids, Body: 1, Pos: up.Scale(td.Radius), Def: defs.VehicleFactory}}
	return true
}

// laterCmds are orders to give one second after the window opens.
var laterCmds []protocol.Command

// later gives laterCmds.
type later struct {
	client.Sim
	tick int
}

func (l *later) Step(cmds []protocol.Command) {
	if l.tick++; l.tick == sim.TickRate {
		cmds = append(cmds, laterCmds...)
	}
	l.Sim.Step(cmds)
}

// stageWar sets up a base with one of nearly everything, two armies walking
// into each other in front of it, aircraft overhead, and a naval fight on the
// nearest open water.
func stageWar(world *sim.World, game client.Sim, td protocol.TerrainData) bool {
	cell, face := lookSite(td)
	up := td.Cells[cell]
	blue, red := world.Players[0].ID, world.Players[1].ID
	fac := world.SpawnUnit(defs.Get(defs.VehicleFactory), blue, 1, up)
	if fac == nil {
		return false
	}
	if _, n, f := client.LookFrame(up, face); face != (mathx.Vec3{}) {
		fac.Forward = f.Cross(n).Scale(-1)
	}
	right, _, fwd := client.LookFrame(up, fac.Forward)
	h := fac.Pos.Len()
	place := func(x, z float64) mathx.Vec3 { return up.Scale(h).Add(right.Scale(x)).Add(fwd.Scale(z)).Norm() }
	put := func(id protocol.DefID, who protocol.PlayerID, x, z, heading float64) *sim.Unit {
		u := world.SpawnUnit(defs.Get(id), who, 1, place(x, z))
		if u != nil {
			a := heading * math.Pi / 180
			u.Forward = right.Scale(math.Sin(a)).Add(fwd.Scale(math.Cos(a))).ProjectOnPlane(u.Pos.Norm()).Norm()
		}
		return u
	}
	for _, b := range []struct {
		id   protocol.DefID
		x, z float64
		t    float64
	}{
		{defs.BotFactory, -42, -4, 8}, {defs.AirFactory, 44, -2, -10}, {defs.OrbitalLauncher, 22, -42, 0},
		{defs.EnergyPlant, -14, -36, 0}, {defs.EnergyPlant, -34, -36, 0}, {defs.EnergyStorage, -52, -34, 20}, {defs.MetalStorage, 50, -34, 0},
		{defs.DefenseTurret, 26, 30, 0}, {defs.AATurret, -26, 28, 0}, {defs.MetalExtractor, -64, -14, 0},
	} {
		put(b.id, blue, b.x, b.z, b.t)
	}
	if site := put(defs.EnergyPlant, blue, 0, -58, 0); site != nil {
		site.Built, site.Health = 0.55, site.Def.MaxHealth*0.55
	}
	put(defs.VehicleFabricator, blue, 6, 24, 40)
	put(defs.BotFabricator, blue, -14, 24, -20)
	army := func(who protocol.PlayerID, z, dir, heading float64) (ids []protocol.EntityID) {
		add := func(id protocol.DefID, x, back float64) {
			if u := put(id, who, x*dir, z-back*dir, heading); u != nil {
				ids = append(ids, u.ID)
			}
		}
		for i := range 6 {
			add(defs.VehicleTank, -45+float64(i)*18, 0)
		}
		for i := range 8 {
			add(defs.BotRaider, -49+float64(i)*14, -12)
		}
		for i := range 4 {
			add(defs.BotHeavy, -33+float64(i)*22, 16)
		}
		add(defs.VehicleAA, -12, 18)
		add(defs.VehicleAA, 16, 18)
		add(defs.AirFighter, -26, 40)
		add(defs.AirFighter, -10, 48)
		add(defs.AirFighter, 8, 44)
		add(defs.AirBomber, 28, 50)
		return ids
	}
	a := army(blue, 52, 1, 0)
	if c := put(defs.Commander, blue, 0, 40, 0); c != nil {
		a = append(a, c.ID)
	}
	b := army(red, 168, -1, 180)
	sun := right.Scale(-0.62).Add(up.Scale(0.55)).Add(fwd.Scale(0.42)).Norm()
	client.LookSunDir = &sun
	cmds := []protocol.Command{
		{Player: blue, Kind: protocol.CmdAttackMove, Units: a, Body: 1, Pos: place(0, 112).Scale(h)},
		{Player: red, Kind: protocol.CmdAttackMove, Units: b, Body: 1, Pos: place(0, 60).Scale(h)},
		{Player: blue, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{fac.ID}, Def: defs.VehicleTank, Count: 5, Append: true},
	}
	// The fleet: the nearest cell with plenty of water around it.
	best, bestD := -1, math.Inf(1)
	for i, c := range td.Cells {
		if !td.Water[i] || c.Dot(up) < 0 {
			continue
		}
		open := true
		for j, d := range td.Cells {
			if !td.Water[j] && c.Dot(d) > math.Cos(75/td.Radius) {
				open = false
				break
			}
		}
		if d := c.Dist(up); open && d < bestD {
			best, bestD = i, d
		}
	}
	if best >= 0 {
		c := td.Cells[best]
		r, _, f := client.LookFrame(c, up)
		ship := func(id protocol.DefID, who protocol.PlayerID, x, z, s float64) protocol.EntityID {
			u := world.SpawnUnit(defs.Get(id), who, 1, c.Scale(td.Radius).Add(r.Scale(x)).Add(f.Scale(z)).Norm())
			if u == nil {
				return 0
			}
			u.Forward = r.Scale(s).ProjectOnPlane(u.Pos.Norm()).Norm()
			return u.ID
		}
		nb := []protocol.EntityID{ship(defs.NavalDestroyer, blue, -58, 0, 1), ship(defs.NavalFrigate, blue, -48, 24, 1), ship(defs.NavalFrigate, blue, -52, -24, 1)}
		nr := []protocol.EntityID{ship(defs.NavalDestroyer, red, 62, 6, -1), ship(defs.NavalFrigate, red, 54, -22, -1)}
		ship(defs.NavalFabricator, blue, -74, 18, 1)
		at := func(x float64) mathx.Vec3 { return c.Scale(td.Radius).Add(r.Scale(x)).Norm().Scale(td.SeaLevel) }
		cmds = append(cmds,
			protocol.Command{Player: blue, Kind: protocol.CmdAttackMove, Units: nb, Body: 1, Pos: at(30)},
			protocol.Command{Player: red, Kind: protocol.CmdAttackMove, Units: nr, Body: 1, Pos: at(-30)})
		if *lookScene == "fleet" {
			s := r.Scale(-0.5).Add(c.Scale(0.6)).Add(f.Scale(0.5)).Norm()
			client.LookSunDir = &s
		}
	}
	game.Step(cmds)
	return true
}
