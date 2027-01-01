package main

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// filmScenes are staged for the feature films only.
var filmScenes = []scene{
	// A Drone Burner on its way into an enemy base that holds its fire, and six of the player's tanks beside it
	// (client/filmsburner.go). The base is at 0, 0 and the bomb comes from the left.
	{"film-burner", func(s *stage) {
		stageView = &s.up
		s.put(defs.BotBurner, s.me, -95, 0, 0, 0)
		for i := range 14 {
			a := float64(i)*2.4 + 0.5
			q := 40 + 27*math.Sqrt(float64(i))
			s.put([]protocol.DefID{defs.BotFactory, defs.EnergyPlant, defs.AdvTurret, defs.VehicleFactory, defs.AATurret, defs.EnergyStorage, defs.AdvPlant}[i%7], s.enemy, q*math.Cos(a), q*math.Sin(a), 0, 0)
		}
		for i := range 36 {
			a := float64(i) * 2.4
			q := 62 + 19*math.Sqrt(float64(i))
			if x, z := q*math.Cos(a), q*math.Sin(a); x > -60 || math.Abs(z) > 30 {
				s.put([]protocol.DefID{defs.VehicleTank, defs.BotAssault, defs.VehicleAssault, defs.BotHeavy}[i%4], s.enemy, x, z, -95, 0)
			}
		}
		for i := range 6 {
			s.put(defs.VehicleAssault, s.me, -266-float64(i/3)*18, float64(i%3)*18-18, 0, 0)
		}
		var still []protocol.Command
		for _, u := range s.w.Units {
			still = append(still, protocol.Command{Player: u.Owner, Kind: protocol.CmdFire, Units: []protocol.EntityID{u.ID}, Count: int(protocol.HoldFire)})
		}
		s.game.Step(still)
	}},
	// Only the two bots, on their way.
	{"film-burner-walk", func(s *stage) {
		stageView = &s.up
		id := s.put(defs.BotBurner, s.me, -95, 0, 0, 0)
		s.order(protocol.CmdMove, s.me, 60, 0, id)
	}},
	// A radar of the player's, and far out in front of it a Mauler and a Drone Burner of the enemy's side by side.
	{"film-burner-radar", func(s *stage) {
		stageView = &s.up
		s.put(defs.Radar, s.me, 0, 0, 0, 100)
		a, b := s.put(defs.BotAssault, s.enemy, -30, 225, -30, 0), s.put(defs.BotBurner, s.enemy, 30, 225, 30, 0)
		s.order(protocol.CmdMove, s.enemy, -30, 60, a)
		s.order(protocol.CmdMove, s.enemy, 30, 60, b)
	}},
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
