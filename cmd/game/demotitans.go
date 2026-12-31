package main

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Scenes of the orders that came from Titans on Dec 31 (sim/stops.go, sim/patrol.go).
var titansScenes = []scene{
	// A factory with four orders for its units, and the ones it has made on their way.
	{"factory-orders", func(s *stage) {
		f := s.put(defs.BotFactory, s.me, -110, -40, 0, -40)
		s.put(defs.EnergyPlant, s.me, -150, -10, 0, 0)
		s.put(defs.EnergyPlant, s.me, -150, -50, 0, 0)
		p := s.w.Player(s.me)
		p.Metal.Stored, p.Energy.Stored = 1e6, 1e8
		s.give(protocol.CmdSetRally, 0, false, -40, -40, 0, f)
		s.give(protocol.CmdSetRally, 1, true, 20, 40, 0, f)
		s.give(protocol.CmdPatrol, 0, true, 90, 40, 14, f)
		s.give(protocol.CmdPatrol, 0, true, 120, -30, 14, f)
		s.give(protocol.CmdPatrol, 0, true, 60, -50, 14, f)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f}, Def: defs.BotRaider, Count: 40}})
		s.look(-60, 190, -190, 0, -4)
		s.play(70)
		client.DemoGesture.Sel = []protocol.EntityID{f}
	}},
	// Tanks on a route round a base.
	{"patrol-route", func(s *stage) {
		s.put(defs.BotFactory, s.me, 0, 0, 0, -90)
		for i := range 4 {
			s.put(defs.EnergyPlant, s.me, -40+float64(i)*26, 45, 0, 0)
		}
		var ids []protocol.EntityID
		for i := range 5 {
			ids = append(ids, s.put(defs.VehicleTank, s.me, -90+float64(i)*12, -80, 0, -80))
		}
		for i, at := range [][2]float64{{-80, -70}, {80, -70}, {95, 80}, {-90, 80}} {
			s.give(protocol.CmdPatrol, 0, i > 0, at[0], at[1], 14, ids...)
		}
		s.look(-60, 190, -190, 0, 0)
		s.play(9)
		client.DemoGesture.Sel = ids
	}},
	// An extractor picked and dragged: a circle, and one on every metal spot inside.
	{"extractor-area", func(s *stage) {
		td, _ := s.w.Terrain(1)
		near := func(c int32) (n int) {
			for _, o := range td.MetalSpots {
				if td.Cells[c].AngleTo(td.Cells[o])*td.Radius < 270 {
					n++
				}
			}
			return n
		}
		at := td.Cells[slices.MaxFunc(td.MetalSpots, func(a, b int32) int { return cmp.Compare(near(a), near(b)) })]
		s.r = s.r.ProjectOnPlane(at).Norm() // the scene is where they are close together
		s.up, s.f = at, s.r.Cross(at)
		id := s.put(defs.BotFabricator, s.me, -30, -20, 0, 0)
		s.look(-60, 520, -230, 0, 0)
		s.play(0.5)
		g := &client.DemoGesture
		g.Sel, g.Place = []protocol.EntityID{id}, defs.MetalExtractor
		g.At, g.To = at.Scale(td.Radius), s.dir(270, 0).Scale(td.Radius)
	}},
	// A sandbox match: the menu with nothing selected, and an army of each side just put there.
	{"sandbox", func(s *stage) {
		r := s.w.Bodies[0].Radius
		put := func(def protocol.DefID, n int, side protocol.PlayerID, x, z float64) {
			s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdSandbox, Target: protocol.EntityID(side), Def: def, Count: n, Body: 1, Pos: s.dir(x, z).Scale(r)}})
		}
		put(defs.BotRaider, 100, s.me, -30, -40)
		put(defs.VehicleTank, 100, s.enemy, 170, 60)
		s.look(-130, 170, -190, 50, 0)
		s.play(1.5)
		client.DemoGesture.Sel = []protocol.EntityID{}
	}},
	// Builders take an enemy's factory and an own plant apart.
	{"take-apart", func(s *stage) {
		a, b := s.put(defs.BotFabricator, s.me, -30, -20, 0, 0), s.put(defs.VehicleFabricator, s.me, -34, 18, 0, 0)
		c := s.put(defs.BotFabricator, s.me, 60, -34, 30, -30)
		enemy, own := s.put(defs.BotFactory, s.enemy, 0, 0, -30, 0), s.put(defs.EnergyPlant, s.me, 40, -50, 0, 0)
		p := s.w.Player(s.me)
		p.Metal.Stored, p.Energy.Stored = 0, 1e6
		s.look(-60, 50, -75, 6, -8)
		s.play(1)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdReclaim, Units: []protocol.EntityID{a, b}, Target: enemy},
			{Player: s.me, Kind: protocol.CmdReclaim, Units: []protocol.EntityID{c}, Target: own}})
		s.play(9)
		client.DemoGesture.Sel = []protocol.EntityID{a, b, c}
	}},
	// Tanks on a long drive, with the camera going along.
	{"follow-camera", func(s *stage) {
		var ids []protocol.EntityID
		for i := range 6 {
			ids = append(ids, s.put(defs.VehicleTank, s.me, -60+float64(i%3)*16, -40+float64(i/3)*16, 300, 0))
		}
		s.give(protocol.CmdMove, 0, false, 500, 60, 0, ids...)
		s.look(-60, 90, -120, 0, 0)
		s.play(1)
		client.DemoGesture.Sel, client.DemoGesture.Follow = ids, true
	}},
}

// give is an order at (x, z), behind the others with more.
func (s *stage) give(kind protocol.CommandKind, count int, more bool, x, z, radius float64, ids ...protocol.EntityID) {
	s.game.Step([]protocol.Command{{Player: s.me, Kind: kind, Count: count, Units: ids, Body: 1, Radius: radius, Append: more,
		Pos: s.dir(x, z).Scale(s.w.Bodies[0].Radius)}})
}
