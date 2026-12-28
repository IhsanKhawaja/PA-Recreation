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

// stageAcross: an IPBM leaves its silo for an enemy base on the moon. The camera
// goes with it (client.StageAcross).
func stageAcross(s *stage) {
	if len(s.w.Bodies) < 2 {
		fmt.Fprintln(os.Stderr, "demo-stage across: needs -moon")
		os.Exit(2)
	}
	silo := s.put(defs.NukeLauncher, s.me, 0, 0, 0, 0)
	s.w.Unit(silo).Ammo, s.w.Unit(silo).Loaded = 1, defs.NukeAcross
	s.put(defs.AntiNuke, s.me, 46, 20, 0, 0)
	s.put(defs.EnergyStorage, s.me, -34, 34, 0, 0)
	s.put(defs.AdvPlant, s.me, 20, 62, 0, 0)

	moon := s.w.Bodies[1]
	up := flatSpot(moon, *client.LookSunDir)
	r, _, f := client.LookFrame(up, up.AnyPerp())
	at := func(x, z float64) mathx.Vec3 {
		return up.Scale(moon.Radius).Add(r.Scale(x)).Add(f.Scale(z)).Norm()
	}
	put := func(def protocol.DefID, x, z float64) { s.w.SpawnUnit(defs.Get(def), s.enemy, moon.ID, at(x, z)) }
	put(defs.AdvBotFactory, 0, 30)
	put(defs.VehicleFactory, -48, -8)
	put(defs.EnergyPlant, 40, 0)
	put(defs.EnergyPlant, 40, 24)
	put(defs.MetalStorage, -10, -40)
	for i := range 40 {
		put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy}[i%2], float64(i%8)*15-52, float64(i/8)*15-90)
	}
	ground := func(b *sim.Body, d mathx.Vec3, h float64) mathx.Vec3 {
		return d.Scale(max(b.Terrain.HeightAt(d), b.Terrain.SeaLevel) + h)
	}
	home := s.w.Bodies[0]
	client.StageAcross = &client.AcrossCam{
		Home:  [2]mathx.Vec3{ground(home, s.dir(-58, -62), 14), ground(home, s.dir(0, 0), 16)},
		There: [2]mathx.Vec3{ground(moon, at(-150, -190), 120), ground(moon, at(0, 0), 4)},
		To:    moon.ID,
	}
	s.play(0.5)
	s.w.Player(s.me).Energy.Stored = 45000
	s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{silo}, Body: moon.ID, Pos: up.Scale(moon.Radius)}})
}

// flatSpot is a wide, dry, level place on b, well lit from sun.
func flatSpot(b *sim.Body, sun mathx.Vec3) (best mathx.Vec3) {
	low := 1e9
	for _, up := range b.Terrain.Cells {
		if lit := up.Norm().Dot(sun); lit < 0.55 || lit > 0.9 {
			continue
		}
		up = up.Norm()
		r, _, f := client.LookFrame(up, up.AnyPerp())
		h0, rough := b.Terrain.HeightAt(up), 0.0
		for x := -100.0; x <= 100; x += 25 {
			for z := -100.0; z <= 100; z += 25 {
				h := b.Terrain.HeightAt(up.Scale(b.Radius).Add(r.Scale(x)).Add(f.Scale(z)).Norm())
				if h < b.Terrain.SeaLevel {
					rough += 1e3
				}
				rough += (h - h0) * (h - h0)
			}
		}
		if rough < low {
			low, best = rough, up
		}
	}
	return best
}
