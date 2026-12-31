package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// iconScenes show which units are icons: rows of the same units from near the
// camera to far away, under the player's own camera. -dist sets how high it is.
var iconScenes = []scene{
	{"icons", func(s *stage) {
		s.rows([]protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.AirFighter, defs.EnergyPlant, defs.BotTitan, defs.VehicleFactory, defs.OrbitalFighter, defs.BotHeavy}, 62)
	}},
	{"icons-sea", func(s *stage) {
		s.rows([]protocol.DefID{defs.NavalScout, defs.NavalFrigate, defs.NavalDestroyer, defs.NavalBattleship, defs.AirBomber, defs.NavalSub}, 70)
	}},
}

// rows puts a row of each def across the view, 13 deep, the farthest over the
// horizon of a low camera. Every other unit is the enemy's, and some are hurt.
func (s *stage) rows(kinds []protocol.DefID, apart float64) {
	stageView = &s.up
	// The player's camera has north at the top.
	s.f = mathx.V3(0, 1, 0).ProjectOnPlane(s.up).Norm()
	s.r = s.f.Cross(s.up).Norm()
	for i := range 13 {
		for k, def := range kinds {
			x, z := (float64(k)-float64(len(kinds)-1)/2)*apart, float64(i)*65-230
			owner := s.me
			if (i+k)%2 == 1 {
				owner = s.enemy
			}
			if u := s.w.Unit(s.put(def, owner, x, z, x, z+50)); u != nil {
				calm := *u.Def
				calm.Weapon, calm.Builds = defs.Weapon{}, nil
				u.Def = &calm
				if i%3 == 1 {
					u.Health *= 0.6
				}
			}
		}
	}
	s.play(1)
}
