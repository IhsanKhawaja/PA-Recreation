package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Staged scenes for screenshots and clips of combat features. Each scene
// spawns its units on open ground (World.SpawnUnit is a screenshot-only
// shortcut, as in the other demos), gives its orders and plays a few seconds.
var stageFlag = flag.String("demo-stage", "", "staged combat scene, with -ai=false -fog=false: "+strings.Join(stageNames(), ", "))

var (
	paradeFlag = flag.String("demo-parade", "commander", "with -demo-stage parade: the def IDs to show, separated by commas")
	stageNight = flag.Bool("demo-stage-night", false, "with -demo-stage: the scene lies on the night side")
	paradeTurn = flag.Float64("demo-parade-turn", 15, "with -demo-stage parade: degrees the camera stands to the left of straight ahead (180: from behind)")
	paradeFar  = flag.Float64("demo-parade-far", 1, "with -demo-stage parade: how many times as far away the camera stands")
	paradeTilt = flag.Float64("demo-parade-tilt", 0, "with -demo-stage parade: how many degrees the camera looks down, 0 = from low down")
)

// stageView is the ground a scene wants under the player's camera; nil for the
// scenes with a camera of their own.
var stageView *mathx.Vec3

// stage places things around the middle of an open stretch of ground: x to
// the right, z away from the camera's side, in world units.
type stage struct {
	w         *sim.World
	game      client.Sim
	up, r, f  mathx.Vec3
	me, enemy protocol.PlayerID
}

func (s *stage) dir(x, z float64) mathx.Vec3 {
	return s.up.Scale(s.w.Bodies[0].Radius).Add(s.r.Scale(x)).Add(s.f.Scale(z)).Norm()
}

// put spawns a def facing toward (fx, fz) and returns its ID (0 if it doesn't fit).
func (s *stage) put(def protocol.DefID, owner protocol.PlayerID, x, z, fx, fz float64) protocol.EntityID {
	u := s.w.SpawnUnit(defs.Get(def), owner, 1, s.dir(x, z))
	if u == nil {
		fmt.Fprintf(os.Stderr, "demo-stage: %s does not fit at %.0f,%.0f\n", def, x, z)
		return 0
	}
	if h := s.dir(fx, fz).Sub(u.Pos.Norm()).ProjectOnPlane(u.Pos.Norm()); h.LenSq() > 1e-12 {
		u.Forward = h.Norm()
	}
	return u.ID
}

// dummy is an enemy of def that nothing destroys and that stays where it is.
func (s *stage) dummy(def protocol.DefID, x, z float64) {
	if u := s.w.Unit(s.put(def, s.enemy, x, z, 0, 0)); u != nil {
		tough := *u.Def
		tough.MaxHealth, tough.Builds = 1e9, nil
		u.Def, u.Health = &tough, 1e9
	}
}

// arm puts a missile into silo id.
func (s *stage) arm(id protocol.EntityID, missile protocol.DefID) {
	if u := s.w.Unit(id); u != nil {
		u.Ammo, u.Loaded = 1, missile
	}
}

func (s *stage) order(kind protocol.CommandKind, owner protocol.PlayerID, x, z float64, ids ...protocol.EntityID) {
	d := s.dir(x, z)
	s.game.Step([]protocol.Command{{Player: owner, Kind: kind, Units: ids, Body: 1, Pos: d.Scale(s.w.Bodies[0].Radius)}})
}

func (s *stage) play(seconds float64) {
	for range int(seconds * sim.TickRate) {
		s.game.Step(nil)
	}
}

// scene is a staged scene.
type scene struct {
	name string
	run  func(*stage)
}

// stages are the scenes; each one plays up to the moment worth seeing.
var stages = slices.Concat(spacingScenes, groundScenes, sightScenes, breakScenes, launchScenes, iconScenes, titansScenes, markScenes, airScenes, burnerScenes, filmScenes, []scene{
	// A close look at the defs named by -demo-parade, side by side.
	{"parade", parade},
	{"launch", launchScene}, // demorocket.go
	// The same on open sea, for ships and what stands in the water.
	{"harbor", parade},
	// The factories named by -demo-parade at work, on land and at sea.
	{"works", works},
	{"docks", works},
	// Builders that help a factory, and then build what was ordered next.
	{"helpers", helpers},
	// Lobbers shell a packed column over a line of Bulwarks while two Anvils
	// bomb its other end (R2b).
	{"barrage", func(s *stage) {
		var lobs, planes []protocol.EntityID
		for i := range 10 {
			lobs = append(lobs, s.put(defs.BotHeavy, s.me, -75-float64(i%2)*12, float64(i/2)*13-26, 0, 0))
		}
		for i := range 28 {
			s.put(defs.VehicleTank, s.enemy, 45+float64(i%4)*13, float64(i/4)*13-39, -60, 0)
		}
		for i := range 2 {
			planes = append(planes, s.put(defs.AirBomber, s.me, 65, -150-float64(i)*18, 65, 0))
		}
		s.order(protocol.CmdAttackMove, s.me, 62, 30, lobs...)
		s.order(protocol.CmdAttackMove, s.me, 62, 20, planes...)
		s.look(-20, 55, -120, 15, 0)
		s.play(2.2)
	}},
	// The commander's Uber Cannon on its way into a crowd (R3).
	{"uber", func(s *stage) {
		c := s.put(defs.Commander, s.me, -45, 0, 40, 0)
		for i := range 30 {
			s.put(defs.BotRaider, s.enemy, 38+float64(i%6)*8, float64(i/6)*8-16, -45, 0)
		}
		s.look(-95, 34, -70, 10, 4)
		s.play(0.5)
		s.w.Player(s.me).Energy.Stored = 45000
		d := s.dir(56, 0)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{c}, Body: 1, Pos: d.Scale(s.w.Bodies[0].Radius)}})
		s.play(0.55)
	}},
	// The commander's anti-air missiles against bombers, its gun on a tank (second.go).
	{"antiair", func(s *stage) {
		s.put(defs.Commander, s.me, 0, 0, 40, 0)
		s.put(defs.VehicleTank, s.enemy, 66, 14, 0, 0)
		s.put(defs.VehicleTank, s.enemy, 70, -12, 0, 0)
		var ids []protocol.EntityID
		for i := range 9 {
			ids = append(ids, s.put(defs.AirBomber, s.enemy, 120+float64(i%3)*24, float64(i/3)*24+20, 0, 0))
		}
		s.look(-74, 40, -58, 60, 20)
		client.StageCam[1] = client.StageCam[1].Scale(1.09) // up, where the bombers are
		s.order(protocol.CmdAttackMove, s.enemy, 0, 0, ids...)
		s.play(0.6)
	}},
	// Bombers over a pack of Lobbers and fighters that come to its help, seen
	// with the player's own camera: -dist says from how near.
	{"aircover", func(s *stage) {
		for i := range 20 {
			s.put(defs.BotHeavy, s.me, float64(i%5)*12-24, float64(i/5)*12-18, 0, -90)
		}
		for i := range 5 {
			s.put(defs.AirFighter, s.me, float64(i)*13-150, -215, 0, 0)
		}
		var planes []protocol.EntityID
		for i := range 4 {
			planes = append(planes, s.put(defs.AirBomber, s.enemy, 90+float64(i)*16, 150+float64(i%2)*14, 0, 0))
		}
		s.w.Player(s.enemy).Energy.Stored = 45000
		stageView = &s.up
		s.order(protocol.CmdAttackMove, s.enemy, 0, 0, planes...)
		s.play(1.2)
	}},
	// A radar and two artillery turrets shelling a column they can't see (R5).
	{"outpost", func(s *stage) {
		s.put(defs.Radar, s.me, -8, 12, 60, 0)
		s.put(defs.Artillery, s.me, 14, -10, 60, 0)
		s.put(defs.Artillery, s.me, 16, 20, 60, 0)
		s.put(defs.EnergyStorage, s.me, -34, -4, 60, 0)
		s.w.Player(s.me).Energy.Stored = 45000
		for i := range 12 {
			s.put(defs.VehicleTank, s.enemy, 180+float64(i%4)*14, float64(i/4)*14-14, 0, 0)
		}
		s.look(-34, 17, 34, 8, 4)
		s.play(5.8)
	}},
	// What a radar shows (R5): run it without -fog=false and -clean.
	{"radar", func(s *stage) {
		s.put(defs.Radar, s.me, 0, 0, 60, 0)
		s.put(defs.BotFactory, s.me, -30, 30, 60, 0)
		s.put(defs.VehicleTank, s.me, 30, 0, 60, 0)
		var tanks []protocol.EntityID
		for i := range 14 {
			tanks = append(tanks, s.put(defs.VehicleTank, s.enemy, 230+float64(i%5)*13, float64(i/5)*14-90, 0, 0))
		}
		s.put(defs.EnergyPlant, s.enemy, 180, 130, 0, 0)
		s.put(defs.BotFactory, s.enemy, 260, 90, 0, 0)
		s.put(defs.AirFighter, s.enemy, 200, 20, 0, 0)
		s.order(protocol.CmdMove, s.enemy, 0, 0, tanks...)
		s.look(-190, 250, 60, 90, 0)
		s.play(1)
	}},
	// Advanced units with their fabricator attacking a base behind towers.
	{"advanced", func(s *stage) {
		var army []protocol.EntityID
		for i := range 3 {
			z := float64(i)*26 - 26
			army = append(army, s.put(defs.VehicleFlame, s.me, 20, z, 200, z), s.put(defs.VehicleAssault, s.me, -4, z-9, 200, z), s.put(defs.VehicleAssault, s.me, -6, z+8, 200, z),
				s.put(defs.BotAssault, s.me, 6, z, 200, z), s.put(defs.BotAssault, s.me, 14, z+12, 200, z))
		}
		army = append(army, s.put(defs.VehicleMortar, s.me, -40, -16, 200, 0), s.put(defs.VehicleMortar, s.me, -40, 14, 200, 0), s.put(defs.BotSniper, s.me, -26, 2, 200, 0), s.put(defs.BotSniper, s.me, -27, 26, 200, 0))
		s.put(defs.AdvTurret, s.enemy, 112, -20, 0, 0)
		s.put(defs.AdvTurret, s.enemy, 112, 24, 0, 0)
		s.put(defs.AdvBotFactory, s.enemy, 160, 0, 0, 0)
		for i := range 16 {
			s.put(defs.VehicleTank, s.enemy, 90+float64(i%4)*12, float64(i/4)*18-27, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 160, 0, army...)
		s.look(-92, 44, -42, 40, 4)
		s.play(5.5)
	}},
	// Advanced aircraft over a base with its flak up.
	{"airstrike", func(s *stage) {
		var planes []protocol.EntityID
		for i := range 2 {
			planes = append(planes, s.put(defs.AdvAirBomber, s.me, -46, float64(i)*44-24, 60, 0))
		}
		for i := range 4 {
			planes = append(planes, s.put(defs.AirGunship, s.me, -4+float64(i%2)*10, float64(i)*22-30, 60, 0), s.put(defs.AdvAirFighter, s.me, -70, float64(i)*20-30, 60, 0))
		}
		s.w.Player(s.me).Energy.Stored = 45000
		s.put(defs.AdvAATurret, s.enemy, 74, -38, 0, 0)
		s.put(defs.AdvAATurret, s.enemy, 78, 40, 0, 0)
		s.put(defs.AdvPlant, s.enemy, 60, 0, 0, 0)
		for i := range 12 {
			s.put(defs.VehicleTank, s.enemy, 36+float64(i%3)*13, float64(i/3)*22-32, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 60, 0, planes...)
		s.look(-110, 235, -66, 40, 0)
		s.play(1.3)
	}},
	// Advanced ships shelling the enemy's fleet and shore.
	{"seabattle", func(s *stage) {
		var fleet []protocol.EntityID
		fleet = append(fleet, s.put(defs.NavalBattleship, s.me, -10, 0, 200, 0), s.put(defs.NavalMissile, s.me, -26, 46, 200, 20), s.put(defs.NavalMissile, s.me, -34, -44, 200, -20),
			s.put(defs.NavalDestroyer, s.me, 24, 34, 200, 0), s.put(defs.NavalDestroyer, s.me, 30, -32, 200, 0))
		for i := range 8 {
			s.put(defs.NavalDestroyer, s.enemy, 150+float64(i%2)*26, float64(i/2)*30-45, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 150, 0, fleet...)
		s.look(-84, 44, -66, 34, 4)
		s.play(1.5)
	}},
	// The three titans against an army (docs/PA_UNITS.md).
	{"titans", func(s *stage) {
		ids := []protocol.EntityID{s.put(defs.BotTitan, s.me, -12, 0, 80, 0), s.put(defs.VehicleTitan, s.me, -58, -44, 80, 0), s.put(defs.AirTitan, s.me, 52, 70, 120, 20)}
		s.put(defs.EnergyStorage, s.me, -150, 60, 0, 0)
		s.w.Player(s.me).Energy.Stored = 45000
		for i := range 96 {
			s.put([]protocol.DefID{defs.VehicleTank, defs.BotAssault, defs.VehicleTank, defs.BotHeavy}[i%4], s.enemy, 104+float64(i/12)*13, float64(i%12)*14-80, 0, 0)
		}
		s.put(defs.AdvTurret, s.enemy, 160, 30, 0, 0)
		s.order(protocol.CmdAttackMove, s.me, 120, 10, ids...)
		s.look(-90, 260, -150, 62, 14)
	}},
	// A missile standing ready in its silo beside a battery, and one on its way up (R8).
	{"silo", func(s *stage) {
		a, b := s.put(defs.NukeLauncher, s.me, -20, -24, 0, 0), s.put(defs.NukeLauncher, s.me, -8, 26, 0, 0)
		s.put(defs.AntiNuke, s.me, 32, -10, 0, 0)
		s.arm(a, defs.NukeAcross)
		s.arm(b, defs.NukeMissile)
		s.order(protocol.CmdSpecial, s.me, 260, 60, b)
		s.look(-64, 34, -44, 4, 22)
		s.play(0.9)
	}},
	// A missile landing in an army (R8).
	{"nuke", func(s *stage) {
		a := s.put(defs.NukeLauncher, s.me, -260, -40, 0, 0)
		s.arm(a, defs.NukeMissile)
		for i := range 90 {
			s.put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy, defs.VehicleAssault}[i%3], s.enemy, float64(i/10)*20-80, float64(i%10)*20-90, 200, 0)
		}
		s.put(defs.AdvVehicleFactory, s.enemy, 60, 120, 0, 0)
		s.order(protocol.CmdSpecial, s.me, 0, 0, a)
		s.look(-300, 190, -230, 0, 10)
		for range 60 * sim.TickRate {
			s.play(1.0 / sim.TickRate)
			if p := s.w.Projectiles; len(p) == 0 || p[0].ToAim-p[0].Age < 4 {
				break
			}
		}
	}},
	// The same from above: the shockwave runs through an army that is wider than it reaches.
	{"shockwave", func(s *stage) {
		a := s.put(defs.NukeLauncher, s.me, -520, 0, 0, 0)
		s.arm(a, defs.NukeMissile)
		for i := range 20 * 16 {
			s.put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy, defs.VehicleAssault, defs.BotRaider}[i%4], s.enemy, float64(i/20)*24-180, float64(i%20)*21-200, 400, 0)
		}
		s.order(protocol.CmdSpecial, s.me, 0, 0, a)
		s.look(-265, 175, -150, 25, 10)
		for range 60 * sim.TickRate {
			s.play(1.0 / sim.TickRate)
			if p := s.w.Projectiles; len(p) == 0 || p[0].ToAim-p[0].Age < 12 {
				break
			}
		}
	}},
	// An IPBM from its silo to a base on the moon, with -moon (demoacross.go).
	{"across", stageAcross},
	// Skylances against satellites and Ballistas against a column (R9).
	{"defences", func(s *stage) {
		for i := range 2 {
			s.put(defs.OrbitTurret, s.me, -24, float64(i)*30-22, 100, 0)
			s.put(defs.MissileTower, s.me, 8, float64(i)*32-10, 100, 0)
			s.put(defs.OrbitalLaser, s.enemy, 70+float64(i)*24, float64(i)*60-40, 0, 0)
		}
		for i := range 12 {
			s.put(defs.VehicleTank, s.enemy, 100+float64(i%4)*14, float64(i/4)*20-10, 0, 0)
		}
		s.look(-88, 26, -62, 40, 14)
		s.play(0.6)
	}},
	// The rest of the basic roster in a fight (R7).
	{"skirmish", func(s *stage) {
		var ids []protocol.EntityID
		put := func(def protocol.DefID, n int, x, dz float64) {
			for i := range n {
				ids = append(ids, s.put(def, s.me, x, (float64(i)-float64(n-1)/2)*dz, 60, 0))
			}
		}
		put(defs.VehicleInferno, 4, 26, 17)
		put(defs.BotTesla, 6, 2, 13)
		put(defs.VehicleRaider, 6, -14, 14)
		put(defs.BotAA, 4, -28, 14)
		put(defs.BotBomb, 5, 12, 18)
		s.put(defs.VehicleScout, s.me, -40, -20, 60, 0)
		s.put(defs.AirScout, s.me, 20, -30, 80, 0)
		s.put(defs.EnergyStorage, s.me, -120, 40, 0, 0)
		s.w.Player(s.me).Energy.Stored = 20000
		for i := range 18 {
			s.put([]protocol.DefID{defs.VehicleInferno, defs.VehicleTank, defs.VehicleInferno}[i/6], s.enemy, 58+float64(i/6)*17, float64(i%6)*17-42, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 110, 0, ids...)
		s.look(24, 92, -112, 44, 2)
	}},
	// A Colossus walking past, seen from the side, up to a tank.
	{"colossus", func(s *stage) {
		id := s.put(defs.BotTitan, s.me, -50, 6, 80, 6)
		s.order(protocol.CmdMove, s.me, 130, 6, id)
		s.put(defs.VehicleTank, s.me, 56, -32, -80, -60)
		s.look(2, 24, -126, 2, 0)
		client.StageCam[1] = client.StageCam[1].Add(client.StageCam[1].Norm().Scale(11)) // its middle, not the grass
		s.play(0.7)
	}},
	// A Colossus stamping on an outpost, and on those who come to its help.
	{"stomp", func(s *stage) {
		id := s.put(defs.BotTitan, s.me, -62, 0, 80, 0)
		s.put(defs.AdvVehicleFactory, s.enemy, 52, 10, 0, 0)
		for i := range 14 {
			s.put([]protocol.DefID{defs.VehicleTank, defs.BotHeavy}[i%2], s.enemy, 8+float64(i%2)*15, float64(i/2)*17-58, -100, 0)
		}
		var more []protocol.EntityID
		for i := range 10 {
			more = append(more, s.put(defs.VehicleTank, s.enemy, 84+float64(i/5)*15, float64(i%5)*16-84, -100, 0))
		}
		s.order(protocol.CmdAttackMove, s.me, 40, 0, id)
		s.order(protocol.CmdMove, s.enemy, -30, -48, more...)
		s.look(0, 78, -136, -8, -4)
	}},
	// Thunderheads over a column.
	{"storm", func(s *stage) {
		var ids []protocol.EntityID
		for i := range 4 {
			ids = append(ids, s.put(defs.AirTitan, s.me, -20+float64(i%2)*52, float64(i/2)*60-30, 90, float64(i/2)*60-30))
		}
		s.w.Player(s.me).Energy.Stored = 45000
		for i := range 40 {
			s.put(defs.VehicleAssault, s.enemy, 20+float64(i%5)*16, float64(i/5)*16-56, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 60, 0, ids...)
		s.look(-90, 210, -190, 40, 60)
		s.play(0.55)
	}},
	// The morning after: builders taking metal out of a battlefield (R6).
	{"wrecks", func(s *stage) {
		kinds := []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.BotHeavy, defs.VehicleTank, defs.BotRaider, defs.VehicleAA}
		var dead []protocol.EntityID
		for i := range 34 {
			a, r := float64(i)*2.4, 10*math.Sqrt(float64(i)+0.6)
			dead = append(dead, s.put(kinds[i%len(kinds)], protocol.PlayerID(1+i%2), r*math.Cos(a), r*math.Sin(a), math.Cos(3*a), math.Sin(3*a)))
		}
		dead = append(dead, s.put(defs.DefenseTurret, s.enemy, 34, -30, 0, 0), s.put(defs.AirBomber, s.me, -4, -34, 40, 9))
		for _, id := range dead {
			s.w.Unit(id).Health = 0
		}
		s.put(defs.MetalStorage, s.me, -120, 60, 0, 0)
		s.play(4)
		a, b := s.put(defs.BotFabricator, s.me, -24, 14, 0, 0), s.put(defs.VehicleFabricator, s.me, -20, -22, 0, 0)
		s.w.Player(s.me).Metal.Stored = 0
		at := s.dir(0, 0).Scale(s.w.Bodies[0].Radius)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdReclaim, Units: []protocol.EntityID{a, b}, Body: 1, Pos: at, Radius: 60}})
		s.look(-62, 26, 30, -2, -4)
		s.play(3)
	}},
	// Fabricators putting a shot-up defence and the army behind it back together.
	{"repair", func(s *stage) {
		hurt := func(id protocol.EntityID, left float64) {
			if u := s.w.Unit(id); u != nil {
				u.Health = u.Def.MaxHealth * left
			}
		}
		s.put(defs.MetalStorage, s.me, -120, 60, 0, 0)
		s.put(defs.AdvPlant, s.me, -140, 20, 0, 0)
		hurt(s.put(defs.DefenseTurret, s.me, 26, 18, 90, 18), 0.3)
		hurt(s.put(defs.DefenseTurret, s.me, 26, -18, 90, -18), 0.5)
		for i := range 6 {
			hurt(s.put(defs.VehicleTank, s.me, -14-float64(i%2)*16, float64(i/2)*18-18, 90, 0), 0.2+0.1*float64(i))
		}
		ids := []protocol.EntityID{s.put(defs.VehicleFabricator, s.me, 4, 6, 60, 0), s.put(defs.BotFabricator, s.me, 6, -10, 60, 0), s.put(defs.BotFabricator, s.me, -4, 30, 60, 0)}
		s.w.Player(s.me).Metal.Stored = 9000
		at := s.dir(0, 0).Scale(s.w.Bodies[0].Radius)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdRepair, Units: ids, Body: 1, Pos: at, Radius: 60}})
		s.look(-62, 34, 34, 2, 0)
		s.play(1.5)
	}},
	// The second batch of aircraft over an army on the move, a Bosun's bots apart.
	{"wings", func(s *stage) {
		for i := range 8 {
			u := s.w.Unit(s.put(defs.VehicleTank, s.me, float64(i%4)*17-26, float64(i/4)*18-10, 80, 0))
			u.Health = u.Def.MaxHealth * (0.3 + 0.08*float64(i))
		}
		s.put(defs.AirMender, s.me, -8, -34, 60, -34)
		s.put(defs.BotMissile, s.me, -36, 28, 80, 28)
		s.put(defs.BotMissile, s.me, -36, 14, 80, 14)
		s.put(defs.AirMissile, s.me, -60, -10, 100, 0)
		s.put(defs.AirSolar, s.me, -30, 48, 60, 48)
		s.put(defs.AirSolar, s.me, -44, 58, 60, 58)
		var up []protocol.EntityID
		for i := range 2 {
			st := s.put(defs.AirTransport, s.me, float64(i)*26-14, 40, 80, 40)
			t := s.put(defs.VehicleTank, s.me, float64(i)*26-14, 42, 80, 40)
			s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdLoad, Units: []protocol.EntityID{st}, Target: t}})
			up = append(up, st)
		}
		for i := range 3 {
			s.put(defs.AirStrafer, s.me, 10+float64(i)*8, -52+float64(i)*16, 100, 0)
		}
		for i := range 4 {
			s.put(defs.DefenseTurret, s.enemy, 130, float64(i)*24-36, 0, 0)
		}
		s.play(2)
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdUnload, Units: up, Body: 1, Pos: s.dir(100, 90)}})
		s.play(0.6)
		s.look(-24, 62, 128, 14, 44)
		if u := s.w.Unit(up[0]); u != nil {
			s.raise(u.Pos.Len() - s.w.Bodies[0].Terrain.HeightAt(s.up) - 14)
		}
	}},
	// A Corona over an enemy outpost, and the army that comes out below it.
	{"corona", func(s *stage) {
		h := s.put(defs.OrbitalTitan, s.me, 0, 0, 60, 30)
		g := s.put(defs.Teleporter, s.me, -260, -60, -200, -60)
		s.put(defs.EnergyStorage, s.me, -320, 0, 0, 0)
		s.put(defs.AdvPlant, s.me, -330, -60, 0, 0)
		var ids []protocol.EntityID
		for i := range 10 {
			ids = append(ids, s.put([]protocol.DefID{defs.BotRaider, defs.BotAssault}[i%2], s.me, -285-float64(i/2)*13, -66+float64(i%2)*12, -200, -60))
		}
		for i := range 4 {
			s.put(defs.DefenseTurret, s.enemy, 96, float64(i)*26-40, 0, 0)
		}
		s.w.Player(s.me).Energy.Stored = 45000
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdLink, Units: []protocol.EntityID{h}, Target: g}})
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdTeleport, Units: ids, Target: g},
			{Player: s.me, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: s.dir(96, 0), Append: true}})
		s.look(-120, 70, -128, 10, 10)
		s.play(5.5)
	}},
	// Two Aeries behind a screen of ships send their drones at a fleet (TT-13).
	{"drones", func(s *stage) {
		var fleet []protocol.EntityID
		for i := range 2 {
			fleet = append(fleet, s.put(defs.NavalCarrier, s.me, -30-float64(i)*20, float64(i)*110-46, 120, 0))
		}
		for i := range 3 {
			fleet = append(fleet, s.put(defs.NavalFrigate, s.me, 20, float64(i)*44-40, 120, 0))
		}
		s.put(defs.MetalStorage, s.me, -240, 0, 0, 0)
		for i := range 7 {
			s.put(defs.NavalDestroyer, s.enemy, 190+float64(i%2)*30, float64(i)*30-90, 0, 0)
		}
		s.play(0.5)
		s.order(protocol.CmdAttackMove, s.me, 30, 0, fleet...)
		s.look(-104, 62, -110, 40, 4)
		s.play(7)
	}},
	// Ships fire broadsides as they sail past targets that don't sink.
	{"broadside", func(s *stage) {
		b := s.put(defs.NavalBattleship, s.me, 0, -20, 0, 200)
		d := s.put(defs.NavalDestroyer, s.me, -34, -34, -34, 200)
		f := s.put(defs.NavalFrigate, s.me, -42, 10, -42, 200)
		m := s.put(defs.NavalMissile, s.me, 40, -10, 40, 200)
		s.dummy(defs.NavalFabricator, 190, 90)
		s.dummy(defs.NavalFabricator, 150, 20)
		s.dummy(defs.NavalFabricator, 130, -70)
		s.dummy(defs.AirScout, 40, 90)
		for _, id := range []protocol.EntityID{b, d, f, m} {
			at := map[protocol.EntityID]float64{b: 0, d: -34, f: -42, m: 40}[id]
			s.order(protocol.CmdMove, s.me, at, 300, id)
		}
		s.look(-84, 24, 4, 14, 16)
	}},
	// The turrets that stand on the ground, at targets near, far and in the air.
	{"turrets", func(s *stage) {
		for i, d := range []protocol.DefID{defs.Artillery, defs.AdvArtillery, defs.DefenseTurret, defs.AATurret, defs.AdvAATurret, defs.AdvTurret} {
			s.put(d, s.me, float64(i/3)*34-30, float64(i%3)*34-34, 0, 100)
		}
		s.put(defs.VehicleMortar, s.me, 32, -34, 32, 100)
		s.put(defs.BotHeavy, s.me, 32, -10, 32, 100)
		s.put(defs.VehicleTank, s.me, 32, 12, 32, 100)
		s.dummy(defs.VehicleFabricator, 110, -30)
		s.dummy(defs.VehicleFabricator, 100, 60)
		s.dummy(defs.AirScout, 30, 100)
		s.dummy(defs.AirScout, 90, 10)
		s.put(defs.AdvPlant, s.me, -140, 20, 0, 0)
		s.look(-60, 30, -84, 6, 2)
	}},
	// Aircraft of every kind take off one after the other.
	{"takeoff", func(s *stage) {
		pad := s.put(defs.AirFactory, s.me, -70, 10, 60, 10)
		adv := s.put(defs.AdvAirFactory, s.me, -70, -40, 60, -40)
		s.put(defs.MetalStorage, s.me, -130, 60, 0, 0)
		s.put(defs.AdvPlant, s.me, -150, 0, 0, 0)
		var cmds []protocol.Command
		for i, id := range []protocol.EntityID{pad, adv} {
			f := s.w.Unit(id)
			fast := *f.Def
			fast.BuildRate, fast.EnergyPerMetal = 260, 0.1
			f.Def = &fast
			f.Rally = s.dir(260, 120-float64(i)*200).Scale(s.w.Bodies[0].Radius)
			for _, d := range f.Def.Builds {
				cmds = append(cmds, protocol.Command{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{id}, Def: d, Count: 1, Append: true})
			}
		}
		p := s.w.Player(s.me)
		p.Metal.Stored, p.Energy.Stored = 9000, 90000
		s.game.Step(cmds)
		s.look(105, 16, -112, 30, -14)
	}},
	// Submarines meet a fleet under a torpedo battery (TT-12).
	{"wolfpack", func(s *stage) {
		var pack []protocol.EntityID
		for i := range 5 {
			pack = append(pack, s.put(defs.NavalSub, s.me, -60-float64(i%2)*24, float64(i)*30-60, 80, 0))
		}
		pack = append(pack, s.put(defs.NavalNukeSub, s.me, -20, 74, 80, 40), s.put(defs.NavalNukeSub, s.me, -34, -84, 80, -40))
		s.put(defs.AdvTorpedoTower, s.me, -72, 100, 80, 0)
		s.put(defs.TorpedoTower, s.me, -110, 40, 80, 0)
		for i := range 5 {
			s.put(defs.NavalDestroyer, s.enemy, 112+float64(i%2)*26, float64(i)*32-64, 0, 0)
		}
		for i := range 3 {
			s.put(defs.NavalFrigate, s.enemy, 84, float64(i)*50-50, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 110, 0, pack...)
		s.look(-116, 62, -92, 14, 2)
		s.play(3.4)
	}},
	// Hover units come out of the sea and up the beach (TT-11).
	{"beach", func(s *stage) {
		var ids []protocol.EntityID
		for i := range 10 {
			ids = append(ids, s.put(defs.VehicleHover, s.me, -72-float64(i/5)*18, float64(i%5)*18-36, 60, 0))
		}
		for i := range 2 {
			ids = append(ids, s.put(defs.NavalHover, s.me, -124, float64(i)*52-26, 60, 0))
		}
		ids = append(ids, s.put(defs.VehicleWard, s.me, -150, 0, 60, 0))
		for i := range 6 {
			ids = append(ids, s.put(defs.BotSwarm, s.me, -40, float64(i)*14-35, 60, 0))
		}
		for i := range 5 {
			s.put(defs.DefenseTurret, s.enemy, 110, float64(i)*24-48, 0, 0)
		}
		for i := range 8 {
			s.put(defs.BotRaider, s.enemy, 86, float64(i)*13-45, 0, 0)
		}
		s.order(protocol.CmdAttackMove, s.me, 120, 0, ids...)
		s.look(-118, 58, -104, -10, 4)
		s.play(4.2)
	}},
	// A unit cannon and two Slingers at work behind a minefield.
	{"cannon", func(s *stage) {
		c := s.put(defs.UnitCannon, s.me, 0, 0, 100, 0)
		s.put(defs.Lob, s.me, -10, 52, 200, 40)
		s.put(defs.Lob, s.me, -16, -48, 200, -40)
		s.put(defs.MetalStorage, s.me, -120, 60, 0, 0)
		s.put(defs.AdvPlant, s.me, -140, 20, 0, 0)
		for i := range 14 {
			s.put(defs.Mine, s.me, 60+float64(i%2)*14, float64(i)*11-70, 0, 0)
		}
		s.put(defs.VehicleScout, s.me, 40, 10, 100, 0)
		for i := range 6 {
			s.put(defs.EnergyPlant, s.enemy, 230+float64(i%2)*30, float64(i/2)*40-40, 0, 0)
		}
		s.put(defs.AirScout, s.me, 190, 0, 230, 0)
		p := s.w.Player(s.me)
		p.Metal.Stored, p.Energy.Stored = 9000, 90000
		s.game.Step([]protocol.Command{
			{Player: s.me, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{c}, Body: 1, Pos: s.dir(200, 10)},
			{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{c}, Def: defs.BotRaider, Count: 12},
			{Player: s.me, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{c}, Count: 1},
		})
		s.look(-96, 50, 62, 40, 4)
		s.play(2.4)
	}},
	// A unit cannon close up: bots go down its hatch, the barrel comes round, and
	// off they go. "landing" is where they come down.
	{"battery", func(s *stage) { battery(s, false) }},
	{"landing", func(s *stage) { battery(s, true) }},
	// A base in orbit: a factory at work, a fabricator putting up a platform,
	// power and radar, and the warships that keep a raid away.
	{"orbit", func(s *stage) {
		f := s.put(defs.OrbitalFactory, s.me, 0, 0, 60, -60)
		fab := s.put(defs.OrbitalFab, s.me, -6, -44, -34, -50)
		s.put(defs.SolarArray, s.me, -62, 30, -60, -40)
		s.put(defs.SolarArray, s.me, -64, -4, -60, -40)
		s.put(defs.AdvRadarSat, s.me, -30, 52, 0, 0)
		s.put(defs.RadarSat, s.me, 24, 46, 60, 0)
		s.put(defs.OrbitalWarship, s.me, 46, 6, 160, 0)
		s.put(defs.OrbitalRailgun, s.me, 52, -34, 160, -30)
		s.put(defs.OrbitalRailgun, s.me, 44, 36, 160, 30)
		s.put(defs.OrbitalPlatform, s.me, 34, -58, 160, -30)
		s.put(defs.OrbitalProbe, s.me, 14, -66, 60, -60)
		for i := range 8 {
			s.put(defs.OrbitalFighter, s.enemy, 175+float64(i%2)*14, float64(i)*13-50, 0, 0)
		}
		s.put(defs.OrbitalLaser, s.enemy, 190, 12, 0, 0)
		var raid []protocol.EntityID
		for _, u := range s.w.Units {
			if u.Owner == s.enemy && u.Def.Layer == protocol.LayerOrbital {
				raid = append(raid, u.ID)
			}
		}
		p := s.w.Player(s.me)
		p.Metal.Stored, p.Energy.Stored = 1500, 45000
		s.game.Step([]protocol.Command{
			{Player: s.me, Kind: protocol.CmdBuild, Units: []protocol.EntityID{fab}, Def: defs.OrbitalPlatform, Body: 1, Pos: s.dir(-34, -50)},
			{Player: s.me, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f}, Def: defs.SolarArray, Count: 4},
			{Player: s.enemy, Kind: protocol.CmdAttackMove, Units: raid, Body: 1, Pos: s.dir(0, 0)},
		})
		s.look(-84, 62, -104, 8, -2)
		s.lift()
		s.play(1.5)
	}},
	// A formation line held mid-drag (G15), and the same army a while after
	// the button came up. Run them without -clean.
	{"line", func(s *stage) { stageLine(s) }},
	{"line-done", func(s *stage) {
		spots := stageLine(s)
		client.DemoLine = nil
		s.game.Step(spots)
		s.play(16)
	}},
	// Two linked teleporters, and a column walking through the near one.
	{"airlift", func(s *stage) {
		// Orbital transports bring tanks over from the other side.
		var ids []protocol.EntityID
		for i := range 5 {
			x, z := -40-float64(i%3)*24, float64(i)*26-52
			tr, load := s.put(defs.OrbitalTransport, s.me, x, z, 200, z), s.put([]protocol.DefID{defs.VehicleTank, defs.VehicleFlame, defs.BotSniper}[i%3], s.me, x, z, 200, z)
			s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdLoad, Units: []protocol.EntityID{tr}, Target: load}})
			ids = append(ids, tr)
		}
		s.play(1)
		s.order(protocol.CmdMove, s.me, 160, 0, ids...)
		b := s.w.Bodies[0]
		r := sim.OrbitRadius(b)
		client.StageCam = &[2]mathx.Vec3{s.dir(62, -62).Scale(r + 46), s.dir(-8, -4).Scale(r - 4)}
		s.play(0.6)
	}},
	{"gate", func(s *stage) {
		near := s.put(defs.Teleporter, s.me, -52, -6, -200, -6)
		far := s.put(defs.Teleporter, s.me, 66, 22, 20, -120)
		s.put(defs.EnergyStorage, s.me, 10, 60, 0, -60)
		s.w.Player(s.me).Energy.Stored = 45000
		if near == 0 || far == 0 {
			return
		}
		var column []protocol.EntityID
		for i := range 5 {
			column = append(column, s.put(defs.VehicleTank, s.me, -78-float64(i)*17, -6, 0, -6),
				s.put(defs.BotRaider, s.me, -87-float64(i)*17, -11, 0, -11), s.put(defs.BotRaider, s.me, -87-float64(i)*17, -1, 0, -1))
		}
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdLink, Units: []protocol.EntityID{near}, Target: far}})
		s.game.Step([]protocol.Command{{Player: s.me, Kind: protocol.CmdTeleport, Units: column, Target: near}})
		s.look(-10, 62, -118, 8, 6)
		s.play(2.2)
	}},
	// 500 Scrappers on their way through four pairs of teleporters under 100
	// loaded transports, to time (docs/measure).
	{"crossing", func(s *stage) {
		var cmds []protocol.Command
		var army [4][]protocol.EntityID
		for i := range 4 {
			x := float64(i)*70 - 105
			near, far := s.put(defs.Teleporter, s.me, x, -30, x, -200), s.put(defs.Teleporter, s.me, x, 110, x, 300)
			s.put(defs.AdvPlant, s.me, x-10, 240, 0, 0)
			cmds = append(cmds, protocol.Command{Player: s.me, Kind: protocol.CmdLink, Units: []protocol.EntityID{near}, Target: far})
			for j := range 125 {
				army[i] = append(army[i], s.put(defs.BotRaider, s.me, x-30+float64(j%10)*6.5, -65-float64(j/10)*6.5, x, -30))
			}
			cmds = append(cmds, protocol.Command{Player: s.me, Kind: protocol.CmdTeleport, Units: army[i], Target: near})
		}
		s.w.Player(s.me).Energy.Stored = 45000
		var fleet []protocol.EntityID
		for i := range 100 {
			x, z := float64(i%10)*22-100, float64(i/10)*22+140
			tr, load := s.put(defs.OrbitalTransport, s.me, x, z, x, -200), s.put(defs.VehicleTank, s.me, x, z, x, -200)
			cmds = append(cmds, protocol.Command{Player: s.me, Kind: protocol.CmdLoad, Units: []protocol.EntityID{tr}, Target: load})
			fleet = append(fleet, tr)
		}
		s.game.Step(cmds)
		s.play(1)
		s.order(protocol.CmdUnload, s.me, 0, -260, fleet...)
		s.look(-20, 95, -190, 60, 45)
		s.play(1.5)
	}},
	// A commander going up, with both armies around it (R3).
	{"blast", func(s *stage) {
		c := s.put(defs.Commander, s.me, 0, 0, 40, 0)
		for i := range 36 {
			a := float64(i) * math.Pi / 18
			r := 45 + float64(i%3)*38
			who := s.enemy
			if i%6 == 0 {
				who = s.me
			}
			s.put(defs.VehicleTank, who, r*math.Cos(a), r*math.Sin(a), 0, 0)
		}
		s.look(-40, 85, -235, 0, 10)
		s.play(0.3)
		s.w.Unit(c).Health = 1
	}},
})

// parade lines up the defs named by -demo-parade.
func parade(s *stage) {
	ids := strings.Split(*paradeFlag, ",")
	x, tall := 0.0, 0.0
	at := make([]float64, len(ids))
	for i, id := range ids {
		d := defs.Get(protocol.DefID(id))
		if d == nil {
			fmt.Fprintf(os.Stderr, "demo-parade: no def %q\n", id)
			return
		}
		if i > 0 {
			x += 1.35 * d.Radius
		}
		at[i] = x
		x += 1.35 * d.Radius
		tall = max(tall, d.Radius)
	}
	mid := (x - 1.35*defs.Get(protocol.DefID(ids[0])).Radius) / 2
	var first protocol.EntityID
	for i, id := range ids {
		if e := s.put(protocol.DefID(id), s.me, at[i]-mid, 0, at[i]-mid-60, -100); i == 0 {
			first = e
		}
	}
	k := *paradeTurn * math.Pi / 180
	d := (max(1.15*mid, 2.6*tall) + 1.5*tall) * *paradeFar
	up := 1.1*tall + 0.35*d
	if t := *paradeTilt * math.Pi / 180; t > 0 {
		d, up = d*math.Cos(t), 3+d*math.Sin(t)
	}
	s.look(-d*math.Sin(k), up, -d*math.Cos(k), 0, 0)
	s.raise((*paradeFar - 1) * tall)
	switch t := s.w.Bodies[0].Terrain; defs.Get(protocol.DefID(ids[0])).Layer {
	case protocol.LayerOrbital:
		s.lift()
	case protocol.LayerAir:
		if u := s.w.Unit(first); u != nil {
			s.raise(u.Pos.Len() - max(t.HeightAt(s.up), t.SeaLevel))
		}
	}
	s.play(0.2)
}

// lift moves the camera, set for the ground (look), up to what is in orbit.
func (s *stage) lift() {
	b := s.w.Bodies[0]
	s.raise(sim.OrbitRadius(b) - max(b.Terrain.HeightAt(s.up), b.Terrain.SeaLevel))
}

// raise moves the camera up by h.
func (s *stage) raise(h float64) {
	for i := range client.StageCam {
		client.StageCam[i] = client.StageCam[i].Add(s.up.Scale(h))
	}
}

// look puts the camera at (x, up, z) looking at the ground at (tx, tz).
func (s *stage) look(x, up, z, tx, tz float64) {
	pos := func(x, h, z float64) mathx.Vec3 {
		t := s.w.Bodies[0].Terrain
		return s.dir(x, z).Scale(max(t.HeightAt(s.dir(x, z)), t.SeaLevel) + h)
	}
	client.StageCam = &[2]mathx.Vec3{pos(x, up, z), pos(tx, 3, tz)}
}

func stageNames() (out []string) {
	for _, s := range stages {
		out = append(out, s.name)
	}
	return out
}

// stageDemo sets up the scene -demo-stage names, on the widest meadow.
func stageDemo(w *sim.World, game client.Sim, td protocol.TerrainData) {
	if *stageFlag == "" {
		return
	}
	i := slices.Index(stageNames(), *stageFlag)
	if i < 0 {
		fmt.Fprintf(os.Stderr, "demo-stage: no scene %q\n", *stageFlag)
		os.Exit(2)
	}
	if *stageFlag == "harbor" || *stageFlag == "docks" || *stageFlag == "seabattle" || *stageFlag == "broadside" || *stageFlag == "wolfpack" || *stageFlag == "drones" || *stageFlag == "icons-sea" {
		stageAt(w, game, i, openSea(td), mathx.V3(0, 1, 0))
		return
	}
	if *stageFlag == "beach" {
		at, inland := beach(td)
		stageAt(w, game, i, at, inland)
		return
	}
	if *stageFlag != "turning" && *stageFlag != "boots" && slices.ContainsFunc(groundScenes, func(s scene) bool { return s.name == *stageFlag }) {
		at, along := uneven(w, td, *stageFlag == "wall")
		stageAt(w, game, i, at, along)
		return
	}
	ground := lookgen.NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), 2)
	at, toward := ground.Stretch("meadow", 110)
	if at == (mathx.Vec3{}) {
		at, toward = ground.Stretch("savanna", 110)
	}
	if at == (mathx.Vec3{}) {
		fmt.Fprintln(os.Stderr, "demo-stage: this planet has no meadow or savanna; try another -seed")
		os.Exit(2)
	}
	stageAt(w, game, i, at, toward)
}

// beach is a point on the shore of the largest sea, and the way inland there.
func beach(td protocol.TerrainData) (at, inland mathx.Vec3) {
	sea := openSea(td)
	best := -2.0
	for c, wet := range td.Water {
		if d := td.Cells[c].Dot(sea); !wet && (td.Cliff == nil || !td.Cliff[c]) && d > best {
			best, at = d, td.Cells[c]
		}
	}
	return at, sea.Neg()
}

// openSea is the middle of the water cell farthest from any land.
func openSea(td protocol.TerrainData) mathx.Vec3 {
	far := make([]int, len(td.Cells)) // steps from land, 0 = not reached yet
	var queue []int
	for c, wet := range td.Water {
		if !wet {
			far[c] = 1
			queue = append(queue, c)
		}
	}
	last := 0
	for i := 0; i < len(queue); i++ {
		last = queue[i]
		for _, n := range td.Neighbors[last] {
			if n >= 0 && far[n] == 0 {
				far[n] = far[last] + 1
				queue = append(queue, int(n))
			}
		}
	}
	return td.Cells[last]
}

// stageAt runs scene i around at, looking toward the given direction.
func stageAt(w *sim.World, game client.Sim, i int, at, toward mathx.Vec3) {
	up := at.Norm()
	r, _, f := client.LookFrame(up, toward)
	sun := r.Scale(-0.55).Add(up.Scale(0.62)).Add(f.Scale(-0.35)).Norm()
	if *stageNight {
		sun = up.Scale(-0.8).Add(r.Scale(0.5)).Add(f.Scale(0.33)).Norm()
	}
	client.LookSunDir = &sun
	stages[i].run(&stage{w: w, game: game, up: up, r: r, f: f, me: w.Players[0].ID, enemy: w.Players[1].ID})
}
