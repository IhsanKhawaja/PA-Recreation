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

func (s *stage) order(kind protocol.CommandKind, owner protocol.PlayerID, x, z float64, ids ...protocol.EntityID) {
	d := s.dir(x, z)
	s.game.Step([]protocol.Command{{Player: owner, Kind: kind, Units: ids, Body: 1, Pos: d.Scale(s.w.Bodies[0].Radius)}})
}

func (s *stage) play(seconds float64) {
	for range int(seconds * sim.TickRate) {
		s.game.Step(nil)
	}
}

// stages are the scenes; each one plays up to the moment worth seeing.
var stages = []struct {
	name string
	run  func(*stage)
}{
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
	// A formation line held mid-drag (G15), and the same army a while after
	// the button came up. Run them without -clean.
	{"line", func(s *stage) { stageLine(s) }},
	{"line-done", func(s *stage) {
		spots := stageLine(s)
		client.DemoLine = nil
		s.game.Step(spots)
		s.play(16)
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
}

// look puts the camera at (x, up, z) looking at the ground at (tx, tz).
func (s *stage) look(x, up, z, tx, tz float64) {
	pos := func(x, h, z float64) mathx.Vec3 {
		return s.dir(x, z).Scale(s.w.Bodies[0].Terrain.HeightAt(s.dir(x, z)) + h)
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
	ground := lookgen.NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), false, 2)
	at, toward := ground.Stretch("meadow", 110)
	if at == (mathx.Vec3{}) {
		at, toward = ground.Stretch("savanna", 110)
	}
	if at == (mathx.Vec3{}) {
		fmt.Fprintln(os.Stderr, "demo-stage: this planet has no meadow or savanna; try another -seed")
		os.Exit(2)
	}
	up := at.Norm()
	r, _, f := client.LookFrame(up, toward)
	sun := r.Scale(-0.55).Add(up.Scale(0.62)).Add(f.Scale(-0.35)).Norm()
	client.LookSunDir = &sun
	stages[i].run(&stage{w: w, game: game, up: up, r: r, f: f, me: w.Players[0].ID, enemy: w.Players[1].ID})
}
