package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// airScenes show what is made against aircraft at work (sim/homing.go).
var airScenes = []scene{
	// Bombers come for a small base with AA Turrets, a Flak Cannon and two Skyhooks.
	{"airraid", func(s *stage) {
		for i := range 4 {
			s.put(defs.EnergyPlant, s.me, float64(i%2)*24-12, float64(i/2)*24-12, 0, 0)
		}
		s.put(defs.AATurret, s.me, 36, 22, 90, 40)
		s.put(defs.AATurret, s.me, -34, 26, -40, 90)
		s.put(defs.AdvAATurret, s.me, 4, 42, 0, 120)
		s.put(defs.VehicleAA, s.me, 40, -10, 90, 0)
		s.put(defs.VehicleAA, s.me, -38, -8, -90, 0)
		var ids []protocol.EntityID
		for i := range 18 {
			ids = append(ids, s.put(defs.AirBomber, s.enemy, float64(i%6)*17-10, 235+float64(i/6)*30, 0, 0))
		}
		s.w.Player(s.enemy).Energy.Stored = 45000
		s.look(-70, 118, -150, 8, 52)
		client.StageCam[1] = client.StageCam[1].Scale(1.02)
		s.order(protocol.CmdAttackMove, s.enemy, 0, 6, ids...)
		s.play(1)
	}},
}
