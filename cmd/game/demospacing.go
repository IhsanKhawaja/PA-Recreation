package main

import (
	"flag"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Aircraft and satellites that were sent somewhere together, to look at the room
// they keep between them.

var spacingAt = flag.Float64("demo-spacing-at", 20, "with -demo-stage airgroup or orbitgroup: how many seconds after the order")

// groupOf is so many of each def.
type groupOf struct {
	def protocol.DefID
	n   int
}

var spacingScenes = []scene{
	{"airgroup", func(s *stage) {
		sendGroup(s, []groupOf{{defs.AirFighter, 14}, {defs.AirBomber, 8}, {defs.AirGunship, 6}, {defs.AdvAirFighter, 6}, {defs.AdvAirBomber, 3}, {defs.AirScout, 3}})
	}},
	{"orbitgroup", func(s *stage) {
		sendGroup(s, []groupOf{{defs.OrbitalFighter, 14}, {defs.OrbitalLaser, 5}, {defs.OrbitalRailgun, 4}, {defs.RadarSat, 2}, {defs.OrbitalWarship, 2}, {defs.SolarArray, 2}, {defs.OrbitalLander, 3}})
	}},
}

// sendGroup sends all of these to the middle, one order for all as a right click gives it.
func sendGroup(s *stage, all []groupOf) {
	var ids []protocol.EntityID
	orbit := false
	for _, g := range all {
		for range g.n {
			k := float64(len(ids))
			a, r := k*2.4, 14*math.Sqrt(k)
			ids = append(ids, s.put(g.def, s.me, -300+r*math.Cos(a), -60+r*math.Sin(a), 0, 0))
			orbit = orbit || defs.Get(g.def).Layer == protocol.LayerOrbital
		}
	}
	s.order(protocol.CmdMove, s.me, 0, 0, ids...)
	s.play(*spacingAt)
	x, z := 0.0, 0.0
	if u := s.w.Unit(ids[0]); u != nil && len(u.Orders) > 0 { // on their way: along with them
		var n float64
		for _, id := range ids {
			if v := s.w.Unit(id); v != nil {
				d := v.Pos.Norm().Scale(s.w.Bodies[0].Radius)
				x, z, n = x+d.Dot(s.r), z+d.Dot(s.f), n+1
			}
		}
		x, z = x/n, z/n
	}
	s.look(x-60, 190, z-150, x, z)
	if orbit {
		s.lift()
	} else {
		for i := range client.StageCam {
			client.StageCam[i] = client.StageCam[i].Add(s.up.Scale(defs.AirCruise))
		}
	}
}

var _ = sim.TickRate
