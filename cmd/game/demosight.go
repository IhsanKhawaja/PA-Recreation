package main

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// sightScenes show what a big fight does to the view: a field of wrecks that is
// fought over, and a big army's orders. Run "march" without -clean.
var sightScenes = []scene{
	{"scrapyard", func(s *stage) {
		kinds := []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.BotHeavy, defs.VehicleTank, defs.BotRaider, defs.VehicleAA}
		var dead []protocol.EntityID
		for i := range 150 {
			a, r := float64(i)*2.4, 5.6*math.Sqrt(float64(i)+0.6)
			dead = append(dead, s.put(kinds[i%len(kinds)], protocol.PlayerID(1+i%2), r*math.Cos(a), r*math.Sin(a), math.Cos(3*a), math.Sin(3*a)))
		}
		for _, id := range dead {
			s.w.Unit(id).Health = 0
		}
		s.play(4)
		for side, who := range [2]protocol.PlayerID{s.me, s.enemy} {
			x := float64(2*side - 1)
			var ids []protocol.EntityID
			for i := range 26 {
				ids = append(ids, s.put(kinds[i%5], who, x*(64+float64(i/9)*13), float64(i%9)*13-52, -x*60, 0))
			}
			s.order(protocol.CmdAttackMove, who, -x*20, 0, ids...)
		}
		s.look(-24, 92, -112, 0, 0)
		s.play(3.5)
	}},
	{"march", func(s *stage) {
		var tanks, bots []protocol.EntityID
		for i := range 90 {
			tanks = append(tanks, s.put(defs.VehicleTank, s.me, float64(i/9)*13-150, float64(i%9)*13-52, 60, 0))
		}
		for i := range 60 {
			bots = append(bots, s.put(defs.BotRaider, s.me, float64(i/10)*9-90, float64(i%10)*9+70, 60, 0))
		}
		for i := range 40 {
			s.put(defs.VehicleTank, s.enemy, 120+float64(i%4)*13, float64(i/4)*13-20, -60, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 160, 30, append(tanks, bots...)...)
		s.look(-60, 190, -230, 10, 10)
		s.play(2.5)
	}},
}
