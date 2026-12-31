package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// demoAlert is for recordings of alerts.
var demoAlert = flag.Int("demo-click-alert", 0, "with -record: in this frame the pointer gets to the newest alert and clicks it")

// launchScenes show how a player hears of an enemy's Orbital Launcher. Run them with the fog
// on: "launcher" begins over the player's own base, and the enemy's is far out of sight.
var launchScenes = []scene{
	{"launcher", func(s *stage) {
		stageView = &s.up
		base := func(who protocol.PlayerID, x, z float64) {
			for i, id := range []protocol.DefID{defs.BotFactory, defs.VehicleFactory, defs.EnergyPlant, defs.EnergyPlant, defs.AirFactory, defs.EnergyPlant, defs.EnergyPlant} {
				a := float64(i)*2*math.Pi/7 + 0.3
				s.put(id, who, x+62*math.Cos(a), z+62*math.Sin(a), x, z)
			}
			for i := range 14 {
				s.put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy}[i%2], who, x+float64(i%7)*12-36, z-100-float64(i/7)*13, x, z-200)
			}
		}
		base(s.me, 0, 0)
		s.put(defs.Commander, s.me, 0, 0, 0, -40)
		s.play(4)
		for i := range 60 { // a dry place on the far side
			a, r := 0.7+0.6*float64(i), 850+8*float64(i)
			x, z := r*math.Cos(a), r*math.Sin(a)
			u := s.w.SpawnUnit(defs.Get(defs.Commander), s.enemy, 1, s.dir(x, z))
			if u == nil {
				continue
			}
			s.game.Step([]protocol.Command{{Player: s.enemy, Kind: protocol.CmdBuild, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: s.dir(x+190, z), Def: defs.OrbitalLauncher}})
			if len(u.Orders) > 0 {
				base(s.enemy, x-90, z)
				return
			}
			u.Health = 0
		}
		fmt.Fprintln(os.Stderr, "launcher: no room for the enemy")
		os.Exit(2)
	}},
}
