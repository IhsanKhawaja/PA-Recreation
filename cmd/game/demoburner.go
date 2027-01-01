package main

import (
	"flag"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A Drone Burner goes off in an enemy's base (client/fallout.go), and the same in the middle of
// -horde's armies.
var (
	burnerCam  = flag.String("demo-burner-cam", "rts", "with -demo-stage burner: the camera: 'close' stands before the base, 'in' in the light, 'rts' looks down on it, 'edge' stands by the line, 'front' behind the army that looks at it, 'far' sees the beam from across the planet, or 'own' for the player's own (-dist)")
	burnerAt   = flag.Float64("demo-burner-at", 0.5, "with -demo-stage burner: seconds since the explosion when the window opens; less than 0: it is still to come")
	burnerWalk = flag.Bool("demo-burner-walk", false, "with -demo-stage burner: it walks there first and goes off at its target; -demo-burner-at then counts from the start of the walk")
	hordeBurn  = flag.Int("horde-burners", 0, "with -horde: this many Drone Burners go off between the armies as the window opens, and again as soon as the ground has calmed down")
)

var burnerScenes = []scene{
	{"burner", func(s *stage) {
		far := 0.0
		if *burnerWalk {
			far = -95
		}
		bomb := s.put(defs.BotBurner, s.me, far, 0, 60, 0)
		for i := range 14 { // the base
			a := float64(i)*2.4 + 0.5
			q := 40 + 27*math.Sqrt(float64(i))
			s.put([]protocol.DefID{defs.BotFactory, defs.EnergyPlant, defs.AdvTurret, defs.VehicleFactory, defs.AATurret, defs.EnergyStorage, defs.AdvPlant}[i%7], s.enemy, q*math.Cos(a), q*math.Sin(a), 0, 0)
		}
		for i := range 36 { // who is in it, and who stands right outside
			a := float64(i) * 2.4
			q := 62 + 19*math.Sqrt(float64(i))
			s.put([]protocol.DefID{defs.VehicleTank, defs.BotAssault, defs.VehicleAssault, defs.BotHeavy}[i%4], s.enemy, q*math.Cos(a), q*math.Sin(a), 0, 0)
		}
		for i := range 18 {
			s.put([]protocol.DefID{defs.VehicleTank, defs.BotAssault}[i%2], s.me, -176-float64(i/6)*12, float64(i%6)*12-30, 0, 0)
		}
		if !*burnerWalk { // the picture is about one thing
			var still []protocol.Command
			for _, u := range s.w.Units {
				still = append(still, protocol.Command{Player: u.Owner, Kind: protocol.CmdFire, Units: []protocol.EntityID{u.ID}, Count: int(protocol.HoldFire)})
			}
			s.game.Step(still)
		}
		switch *burnerCam {
		case "close":
			s.look(-270, 30, -140, 10, 10)
			client.StageCam[1] = client.StageCam[1].Add(s.up.Scale(58))
		case "in":
			s.look(-95, 30, -50, 10, 10)
			client.StageCam[1] = client.StageCam[1].Add(s.up.Scale(8))
		case "edge":
			s.look(-205, 16, -38, -80, 30)
			client.StageCam[1] = client.StageCam[1].Add(s.up.Scale(30))
		case "front":
			s.look(-268, 15, -46, 0, 0)
			client.StageCam[1] = client.StageCam[1].Add(s.up.Scale(62))
		case "far":
			s.look(-560, 130, -260, 0, 0)
			client.StageCam[1] = client.StageCam[1].Add(s.up.Scale(210))
		case "own":
			stageView = &s.up
		default:
			s.look(-60, 330, -300, 0, 12)
		}
		at := *burnerAt
		if *burnerWalk {
			s.order(protocol.CmdAttackMove, s.me, 60, 0, bomb)
			s.play(max(at, 0))
			return
		}
		order := []protocol.Command{{Player: s.me, Kind: protocol.CmdDetonate, Units: []protocol.EntityID{bomb}}}
		if at <= 0 {
			burnerLater = &laterSim{left: int(-at * sim.TickRate), cmds: order}
			return
		}
		s.game.Step(order)
		s.play(at)
	}},
}

// burnerLater gives an order some ticks after the window has opened.
var burnerLater *laterSim

type laterSim struct {
	client.Sim
	left int
	cmds []protocol.Command
}

// laterOrders is game with what a stage still wants to happen in it.
func laterOrders(game client.Sim) client.Sim {
	if burnerLater == nil {
		return game
	}
	burnerLater.Sim = game
	return burnerLater
}

func (l *laterSim) Step(cmds []protocol.Command) {
	if l.left--; l.left == -1 {
		cmds = append(l.cmds, cmds...)
	}
	l.Sim.Step(cmds)
}

// hordeBurners is a -horde battle with Drone Burners going off in the middle of it.
type hordeBurners struct {
	client.Sim
	b *horde.Battle
	n int
}

func (h *hordeBurners) Step(cmds []protocol.Command) {
	if h.n++; h.n%(12*sim.TickRate) == 1 {
		side, r := h.b.Center.Cross(h.b.Along), h.b.Bodies[0].Radius
		for i := range *hordeBurn {
			x := (float64(i) - float64(*hordeBurn-1)/2) * 110
			for k := range 40 {
				n := h.b.Center.Add(side.Scale((x + 6*float64(k%8)) / r)).Add(h.b.Along.Scale(6 * float64(k/8) / r)).Norm()
				if u := h.b.SpawnUnit(defs.Get(defs.BotBurner), h.b.Players[0].ID, 1, n); u != nil {
					cmds = append(cmds, protocol.Command{Player: u.Owner, Kind: protocol.CmdDetonate, Units: []protocol.EntityID{u.ID}})
					break
				}
			}
		}
	}
	h.Sim.Step(cmds)
}
