package main

import (
	"flag"
	"math"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The scene "launch": Orbital Launchers that finish a unit each a moment after the window opens.
var (
	launchDefs  = flag.String("demo-launch", "orbital_radar", "with -demo-stage launch: what the launchers build, separated by commas")
	launchCount = flag.Int("demo-launch-n", 1, "with -demo-stage launch: how many launchers")
	launchEarly = flag.Float64("demo-launch-early", 1.5, "with -demo-stage launch: seconds until the first rocket leaves when the window opens, negative when it already left")
	launchCam   = flag.String("demo-launch-cam", "close", "with -demo-stage launch: the camera: 'close' stands beside the pad, 'follow' climbs along, 'orbit' waits up there, 'play' is the player's own")
)

func launchScene(s *stage) {
	kinds := strings.Split(*launchDefs, ",")
	var pads []protocol.EntityID
	for i := range *launchCount {
		r, a := 46*math.Sqrt(float64(i)), 2.399963*float64(i)
		x, z := r*math.Cos(a), r*math.Sin(a)
		id := s.put(defs.OrbitalLauncher, s.me, x, z, x-20, z-60)
		if id == 0 {
			continue
		}
		pads = append(pads, id)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{id}, Def: protocol.DefID(kinds[i%len(kinds)]), Count: 1}})
	}
	if *launchCam == "play" {
		stageView = &s.up
	}
	s.put(defs.EnergyPlant, s.me, 32, 14, 0, 0)
	s.put(defs.VehicleTank, s.me, -26, -18, -60, -60)
	s.put(defs.BotFabricator, s.me, -20, 12, 0, 0)
	d := defs.Get(protocol.DefID(kinds[0]))
	each := float64(defs.Get(defs.OrbitalLauncher).BuildRate) / d.Cost.Metal / sim.TickRate
	for range 4000 {
		p := s.w.Player(s.me)
		p.Metal.Capacity, p.Energy.Capacity = 1e9, 1e9
		p.Metal.Stored, p.Energy.Stored = 1e9, 1e9
		if made := s.w.Unit(pads[0]).MadeSoFar(); made > 0 && (1-made)/each <= max(*launchEarly*sim.TickRate, 1) {
			break
		}
		s.game.Step(nil)
	}
	for range int(-*launchEarly * sim.TickRate) { // already on its way
		s.game.Step(nil)
	}
	if *launchCam == "play" {
		return
	}
	b := s.w.Bodies[0]
	pad := s.w.Unit(pads[0]).Pos
	up, orbit := pad.Norm(), sim.OrbitRadius(b)
	ground := pad.Len()
	at := func(x, z, h float64) mathx.Vec3 { // h above the pad's ground
		return s.dir(x, z).Scale(ground + h)
	}
	client.StagePath = func(t float64) (eye, to mathx.Vec3, fovy float64) {
		top := orbit - ground
		switch *launchCam {
		case "orbit":
			R := d.Radius
			return at(-2.3*R, -4.2*R, top+1.6*R), up.Scale(orbit + 0.4*R), 40
		case "pad":
			return at(-26, -44, 16), up.Scale(ground + 19), 40
		case "follow": // along with the rocket, and close to what it carried once it is up there
			R, since := d.Radius, t-*launchEarly
			climb := client.LaunchClimb(since)
			near := mathx.Clamp((since-4.6)/1.6, 0, 1)
			near *= near * (3 - 2*near)
			mix := func(far, close float64) float64 { return far + (close-far)*near }
			h := mix(19+(top-10)*climb, top+0.3*R)
			return at(mix(-26-6*climb, -2.6*R), mix(-44-10*climb, -4.6*R), mix(16+(top-8)*climb, top+1.9*R)), up.Scale(ground + h), 42
		}
		return at(-34, -74, 9), up.Scale(ground + 26), 46
	}
}
