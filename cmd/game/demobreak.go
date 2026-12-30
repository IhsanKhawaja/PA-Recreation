package main

import (
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// breakScenes show the last titan at work: "worldend" on the home planet, seen with the
// player's own camera (-dist), "moonend" on the moon with the armies that dug in there.
var breakIn = flag.Float64("demo-break-in", 3, "with -demo-stage worldend or moonend: seconds until the planet breaks when the window opens")

var breakCrowd = flag.Int("demo-break-units", 0, "with -demo-stage worldend or moonend: this many small units more around the titan, for speed tests")

var breakScenes = []scene{
	{"worldend", func(s *stage) {
		stageView = &s.up
		s.siege(1, func(x, z float64) mathx.Vec3 { return s.dir(x, z) })
	}},
	{"moonend", func(s *stage) {
		m := s.w.Bodies[1]
		if m.Terrain == nil {
			fmt.Fprintln(os.Stderr, "moonend: needs the moon (-moon)")
			os.Exit(2)
		}
		up := mathx.V3(0.3, 0.8, 0.5).Norm()
		for i, c := range m.Terrain.Cells { // a dry place that faces the home planet
			if h := m.Terrain.Heights[i]; h > m.Terrain.SeaLevel+4 && !m.Terrain.Cliff[i] && c.Dot(up) > 0.98 {
				up = c
				break
			}
		}
		r := up.AnyPerp().Norm()
		f := r.Cross(up)
		stageView = &up
		s.siege(2, func(x, z float64) mathx.Vec3 {
			return up.Scale(m.Radius).Add(r.Scale(x)).Add(f.Scale(z)).Norm()
		})
	}},
}

// siege puts a Worldbreaker of the player's on body, the enemy's base next to it and both
// armies around, and plays until the end is near.
func (s *stage) siege(body protocol.BodyID, dir func(x, z float64) mathx.Vec3) {
	put := func(def protocol.DefID, owner protocol.PlayerID, x, z float64) {
		if d := defs.Get(def); d != nil {
			if u := s.w.SpawnUnit(d, owner, body, dir(x, z)); u != nil {
				u.Forward = dir(0, 0).Sub(u.Pos.Norm()).ProjectOnPlane(u.Pos.Norm()).Norm()
			}
		}
	}
	put(defs.PlanetBreaker, s.me, 0, 0)
	for i := range 10 {
		a := float64(i) * math.Pi / 5
		put(defs.AdvTurret, s.me, 62*math.Cos(a), 62*math.Sin(a))
	}
	for i := range 30 {
		a := float64(i) * 2.4
		q := 175 + 9*math.Sqrt(float64(i))
		put([]protocol.DefID{defs.AdvTurret, defs.EnergyPlant, defs.Artillery, defs.BotFactory, defs.AATurret}[i%5], s.enemy, q*math.Cos(a), q*math.Sin(a))
	}
	for i := range 80 {
		put([]protocol.DefID{defs.VehicleTank, defs.BotAssault, defs.VehicleAssault}[i%3], s.me, float64(i%10)*11-50, 78+float64(i/10)*11)
	}
	for i := range *breakCrowd {
		a, q := float64(i)*2.4, 110+7*math.Sqrt(float64(i))
		put([]protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.BotHeavy}[i%3], s.me, q*math.Cos(a), q*math.Sin(a))
	}
	for range 400 * sim.TickRate {
		left := 0
		for _, u := range s.w.Snapshot().Units {
			left = max(left, u.Breaks)
		}
		if left > 0 && float64(left) <= *breakIn*sim.TickRate {
			return
		}
		s.game.Step(nil)
	}
	fmt.Fprintln(os.Stderr, "demo-stage: the Worldbreaker never got there")
	os.Exit(2)
}
