package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The biggest effects in the biggest battles: an ICBM coming down in the
// middle of -horde's armies, seen from the ground with the sky behind it.
var (
	hordeNuke = flag.Float64("horde-nuke", 0, "with -horde: an ICBM comes down between the armies this many seconds after the window opens (0 = none)")
	hordeLow  = flag.Bool("horde-low", false, "with -horde: a still camera low behind the own army, with the battle and the sky over it in the picture")
)

// stageHordeNuke plays b until its missile is hordeNuke seconds from landing.
func stageHordeNuke(b *horde.Battle, step func([]protocol.Command)) {
	side := b.Center.Cross(b.Along)
	r := b.Bodies[0].Radius
	at := func(along, across float64) mathx.Vec3 {
		return b.Center.Add(b.Along.Scale(along / r)).Add(side.Scale(across / r)).Norm()
	}
	if *hordeLow {
		ground := func(d mathx.Vec3, up float64) mathx.Vec3 {
			t := b.Bodies[0].Terrain
			return d.Scale(max(t.HeightAt(d), t.SeaLevel) + up)
		}
		client.StageCam = &[2]mathx.Vec3{ground(at(-200, 180), 95), ground(at(0, 0), 35)}
	}
	if *hordeNuke <= 0 {
		return
	}
	var silo *sim.Unit
	for i := 0; silo == nil && i < 60; i++ { // the first open spot behind the own army
		silo = b.SpawnUnit(defs.Get(defs.NukeLauncher), b.Players[0].ID, 1, at(-300-8*float64(i/5), 40*float64(i%5-2)))
	}
	if silo == nil {
		fmt.Fprintln(os.Stderr, "horde-nuke: no room for the silo")
		os.Exit(2)
	}
	silo.Ammo, silo.Loaded = 1, defs.NukeMissile
	step([]protocol.Command{{Player: b.Players[0].ID, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{silo.ID}, Body: 1, Pos: at(0, 0).Scale(r)}})
	left := int32(math.Round(*hordeNuke * sim.TickRate))
	for range 120 * sim.TickRate {
		for i := range b.Projectiles {
			if p := &b.Projectiles[i]; p.From.ID == defs.NukeLauncher && p.ToAim > 0 && p.ToAim-p.Age <= left {
				return
			}
		}
		step(nil)
	}
	fmt.Fprintln(os.Stderr, "horde-nuke: the missile never came down")
	os.Exit(2)
}
