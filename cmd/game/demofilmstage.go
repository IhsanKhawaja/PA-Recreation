package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// filmScenes are staged for the feature films only.
var filmScenes = []scene{
	// The player's army, which waits for its orders, and the enemy's, which is on its way.
	{"film-battle", func(s *stage) {
		stageView = &s.up
		for i := range 70 {
			def := protocol.DefID(defs.VehicleTank)
			switch r := i / 14; {
			case r == 1:
				def = defs.BotRaider
			case r == 2 && i%2 == 0:
				def = defs.VehicleInferno
			case r == 3:
				def = defs.BotHeavy
			}
			s.put(def, s.me, float64(i%14)*13-85, -60-float64(i/14)*14, 0, 200)
		}
		var foes []protocol.EntityID
		for i := range 78 {
			def := []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.VehicleTank, defs.BotTesla}[i/20]
			foes = append(foes, s.put(def, s.enemy, float64(i%13)*13-80, 150+float64(i/13)*14, 0, -200))
		}
		s.put(defs.Commander, s.me, -20, -190, 0, 0)
		s.w.Player(s.me).Energy.Stored = 45000
		s.order(protocol.CmdAttackMove, s.enemy, 0, -60, foes...)
	}},
}
