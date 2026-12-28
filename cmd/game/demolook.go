package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Flags of the graphics look test (docs/looktest/README.md).
var (
	lookFlag   = flag.String("look", "classic", "graphics look test: 'classic' (the game as it was), 'low' or 'high'")
	lookScale  = flag.Float64("look-scale", 2, "with -look high: scene pixels drawn per window pixel, each way (1 = fastest, 2 = smoothest edges)")
	lookScene  = flag.String("look-shot", "", "staged look scene with a fixed camera: 'tank', 'factory', 'base', 'rts', or 'clip' (moves through them)")
	lookClean  = flag.Bool("clean", false, "hide panels, rings and labels")
	lookRecord = flag.String("record", "", "save -frames frames as PNGs in this folder, the game advancing 1/60 s per frame")
	lookFast   = flag.Bool("fast", false, "skip units out of view and upload ground decals in one go; always on with -look low and high")
	lookSheet  = flag.String("lineup-sheet", "", "with -demo-lineup: save a close-up of every model in this folder and quit")
	lookArmy   = flag.Bool("fake-detailed", false, "with -fakeunits: only light tanks and vehicle factories (the two remade models)")
)

// setupLook reads the look flags into cfg.
func setupLook(cfg *client.Config) {
	q, err := client.ParseQuality(*lookFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	cfg.Look, cfg.LookScale, cfg.LookShot = q, *lookScale, *lookScene
	cfg.FastDraw = *lookFast || q != client.QualityClassic
	cfg.LineupSheet = *lookSheet
	cfg.Clean, cfg.RecordDir, cfg.FakeDetailed = *lookClean, *lookRecord, *lookArmy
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
