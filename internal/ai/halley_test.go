package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

const thirdBody protocol.BodyID = 3

// smashScene is an established AI (player 2) on planet 1, with the moon, which can move, and a third
// body. The enemy commander and his base are on that one. set changes the bodies of the next
// snapshots.
func smashScene(t *testing.T) (sc *scene, p *Player, bodies []protocol.BodyState, think func(tick uint64, income float64) []protocol.Command, on func(owner protocol.PlayerID, id protocol.EntityID, def protocol.DefID, body protocol.BodyID, pos mathx.Vec3)) {
	t.Helper()
	sc = newScene(t)
	p = New(2, sc.td)
	moon := moonTerrain(t)
	moon.Engines = 1 // and so takesEngines below
	third := moon
	third.Body = thirdBody
	p.AddTerrain(moon)
	p.AddTerrain(third)
	on = func(owner protocol.PlayerID, id protocol.EntityID, def protocol.DefID, body protocol.BodyID, pos mathx.Vec3) {
		sc.add(owner, id, def, pos, 0)
		sc.unit(id).Body = body
	}
	spot := mathx.Vec3{}
	for _, s := range moon.MetalSpots {
		if !moon.Water[s] {
			spot = moon.Cells[s].Scale(moon.Radius)
			break
		}
	}
	sc.remove(1)
	on(1, 1, defs.Commander, thirdBody, spot)
	on(1, 300, defs.BotFactory, thirdBody, moon.Cells[moon.Neighbors[p.others[1].loc.Nearest(spot.Norm())][0]].Scale(moon.Radius))
	bodies = []protocol.BodyState{{ID: sc.td.Body, Radius: sc.td.Radius}, {ID: sim.MoonID, Radius: moon.Radius, Pos: mathx.Vec3{X: 4000}},
		{ID: thirdBody, Radius: third.Radius, Pos: mathx.Vec3{X: 4000, Z: 9000}}}
	takesEngines(&bodies[1], 1)
	think = func(tick uint64, income float64) []protocol.Command {
		established(sc, tick)
		s := sc.rich(tick, income)
		s.Bodies = slices.Clone(bodies)
		return p.Think(s)
	}
	think(20, 50)
	return sc, p, bodies, think, on
}

// Late in the match the AI throws a crew at the body that can move, has the engine built there,
// and sends it into its enemy's planet.
func TestAISmashesAPlanet(t *testing.T) {
	sc, p, bodies, think, on := smashScene(t)
	sc.add(2, 230, defs.AdvBotFabricator, sc.at(40, 1), 0)
	if think(smashQuick-20, 2*smashIncome); p.anvil() != nil {
		t.Fatal("too early")
	}
	if think(smashQuick, smashIncome-20); p.anvil() != nil {
		t.Fatal("too poor")
	}
	if c := ofKind(think(smashQuick+20, 2*smashIncome), protocol.CmdBuild, defs.UnitCannon); len(c) != 1 {
		t.Fatalf("want a unit cannon, got %+v", c)
	}
	sc.add(2, 235, defs.UnitCannon, sc.at(150, 3), 0)
	sc.unit(235).Held = smashCrew + smashGuard
	throw := ofKind(think(smashQuick+40, 2*smashIncome), protocol.CmdSetRally, "")
	if len(throw) != 1 || throw[0].Body != sim.MoonID {
		t.Fatalf("want the crew thrown to the moon, got %+v", throw)
	}
	sc.unit(235).Held, sc.unit(235).Rally = 0, mathx.Vec3{}
	on(2, 240, defs.AdvBotFabricator, sim.MoonID, throw[0].Pos)
	site := ofKind(think(smashQuick+60, 2*smashIncome), protocol.CmdBuild, halley)
	if len(site) != 1 || site[0].Body != sim.MoonID || site[0].Units[0] != 240 {
		t.Fatalf("want an engine on the moon, got %+v", site)
	}
	on(2, 241, halley, sim.MoonID, site[0].Pos)
	sc.unit(241).Built = 0.5
	if c := orderOf(think(smashQuick+80, 2*smashIncome), 240); c.Kind != protocol.CmdAssist || c.Target != 241 {
		t.Fatalf("want it to go on with the engine, got %+v", c)
	}
	sc.unit(241).Built = 1
	bodies[2].Pos = mathx.Vec3{X: -9000}
	if c := launches(think(smashQuick+90, 2*smashIncome)); len(c) != 0 {
		t.Fatalf("launched with its own planet in the way: %+v", c)
	}
	bodies[2].Pos = mathx.Vec3{X: 4000, Z: 9000}
	if c := launches(think(smashQuick+100, 2*smashIncome)); len(c) != 1 || c[0].Body != thirdBody || !slices.Contains(c[0].Units, 241) {
		t.Fatalf("want it launched at the enemy's planet, got %+v", c)
	}
	// Never at a friend's.
	headsFor(&bodies[1], 0, 0)
	on(3, 4, defs.Commander, thirdBody, throw[0].Pos)
	established(sc, smashQuick+120)
	s := sc.rich(smashQuick+120, 2*smashIncome)
	s.Bodies = slices.Clone(bodies)
	s.Players[0].Team, s.Players[1].Team = 1, 2
	s.Players = append(s.Players, protocol.PlayerState{ID: 3, Alive: true, Team: 2})
	if c := launches(p.Think(s)); len(c) != 0 {
		t.Errorf("launched at a friend: %+v", c)
	}
}

// An easy one builds no engine, and doesn't leave.
func TestEasyLeavesHalleysAlone(t *testing.T) {
	_, p, bodies, think, _ := smashScene(t)
	p.At([]uint8{uint8(Easy), uint8(Easy)})
	if think(smashLate+1200, 400); p.anvil() != nil || p.hunted() != nil {
		t.Error("an easy one thinks of engines")
	}
	headsFor(&bodies[1], 1, smashLate+9000)
	if think(smashLate+1200+skills[Easy].looks, 400); p.ferrying {
		t.Error("an easy one leaves its planet")
	}
}

// When a body is on its way to the AI's planet its commander leaves in an orbital transport. The
// AI lives on where he lands once its planet is gone, and goes back if nothing came.
func TestAILeavesItsPlanet(t *testing.T) {
	for _, comes := range []bool{true, false} {
		sc, p, bodies, think, on := smashScene(t)
		sc.add(2, 131, launcher, sc.at(150, 3), 0)
		on(1, 301, halley, sim.MoonID, p.outpost(sim.MoonID).td.Cells[0].Scale(p.outpost(sim.MoonID).td.Radius))
		if c := ofKind(think(40, 60), protocol.CmdQueueFirst, defs.OrbitalTransport); len(c) != 1 {
			t.Fatalf("want a transport ready, got %+v", c)
		}
		sc.addOrbital(2, 140, defs.OrbitalTransport, sc.at(60, 0), 0)
		if c := ofKind(think(60, 60), protocol.CmdLoad, ""); len(c) != 0 {
			t.Fatalf("he leaves though nothing is on its way: %+v", c)
		}
		// Player 1's commander flees too: the refuge is where nobody is.
		headsFor(&bodies[1], 1, 4000)
		fourth := p.outpost(thirdBody).td
		fourth.Body = 4
		p.AddTerrain(fourth)
		bodies = append(bodies, protocol.BodyState{ID: 4})
		think4 := func(tick uint64) []protocol.Command {
			s := sc.rich(tick, 60)
			s.Bodies = slices.Clone(bodies)
			return p.Think(s)
		}
		c := ofKind(think4(80), protocol.CmdLoad, "")
		if len(c) != 1 || c[0].Units[0] != 140 || c[0].Target != 2 {
			t.Fatalf("want him aboard, got %+v", c)
		}
		sc.unit(2).Body, sc.unit(2).Aboard, sc.unit(140).Cargo = 0, 140, 2
		c = transfers(think4(100))
		if len(c) != 1 || c[0].Body != 4 || c[0].Units[0] != 140 {
			t.Fatalf("want him flown to planet 4, got %+v", c)
		}
		sc.unit(140).Body = 0
		if think4(120); !p.alive {
			t.Fatal("the AI stops while he flies")
		}
		sc.unit(2).Body, sc.unit(2).Aboard, sc.unit(2).Pos = 4, 0, c[0].Pos
		sc.unit(140).Body, sc.unit(140).Cargo = 4, 0
		if think4(140); !p.alive || p.td.Body != 1 {
			t.Fatalf("alive %v, at home on %d", p.alive, p.td.Body)
		}
		if !comes { // somebody has stopped it
			headsFor(&bodies[1], 0, 0)
			sc.remove(301)
			if c := ofKind(think4(160), protocol.CmdLoad, ""); len(c) != 1 || c[0].Target != 2 {
				t.Fatalf("want him back, got %+v", c)
			}
			continue
		}
		bodies[0].Ends, bodies[1].Ends = 160, 160
		for _, id := range []protocol.EntityID{301} {
			sc.remove(id)
		}
		sc.units = slices.DeleteFunc(sc.units, func(u protocol.UnitState) bool { return u.Body == 1 })
		cmds := think4(180)
		if p.td.Body != 4 || !p.alive || p.commander != 2 || len(p.others) != 1 {
			t.Fatalf("at home on %d, alive %v, commander %d, %d other bodies", p.td.Body, p.alive, p.commander, len(p.others))
		}
		if b := orderOf(cmds, 2); b.Kind != protocol.CmdBuild || b.Body != 4 {
			t.Errorf("he builds nothing there: %+v", b)
		}
	}
}

// An engine on the AI's own planet is what everybody goes for, and one on another is what a
// party is sent to.
func TestAIHuntsEngines(t *testing.T) {
	sc, p, _, think, on := smashScene(t)
	on(1, 301, halley, sim.MoonID, p.outpost(sim.MoonID).td.Cells[0].Scale(p.outpost(sim.MoonID).td.Radius))
	for i := range 30 {
		sc.add(2, protocol.EntityID(400+i), defs.VehicleTank, sc.at(40+float64(i%6)*8, float64(i)), 0)
	}
	if think(40, 100); p.invades() == nil || p.invades().td.Body != sim.MoonID {
		t.Fatal("no party to the engine")
	}
	sc.addOrbital(2, 500, defs.OrbitalLaser, sc.at(60, 0), 0)
	sc.addOrbital(2, 501, defs.OrbitalLaser, sc.at(60, 1), 0)
	if c := transfers(think(60, 100)); len(c) != 1 || c[0].Body != sim.MoonID || !slices.Equal(c[0].Units, []protocol.EntityID{500, 501}) {
		t.Errorf("want the satellites sent at it, got %+v", c)
	}
	sc.unit(301).Body = 1
	for d := 300.0; d < 700; d += 20 {
		if at := sc.at(d, 1); p.onFoot(at) {
			sc.unit(301).Pos = at
			break
		}
	}
	if think(80, 100); !p.mustStop() {
		t.Error("an engine at home stops nobody from waiting")
	}
}

func takesEngines(b *protocol.BodyState, n int) { b.Engines = n }

// headsFor has b on its way to another body, or stopped (0).
func headsFor(b *protocol.BodyState, to protocol.BodyID, at uint64) {
	b.Ram = protocol.RamState{To: to, End: at}
	b.Hit, b.HitAt = to, at
}

func launches(cmds []protocol.Command) []protocol.Command { return ofKind(cmds, protocol.CmdRam, "") }

// When its planet and the enemy's will meet and there is no third one, the AI has no use for aircraft, and
// in the last minutes everybody goes, however few they are and whatever there is to do at home.
func TestTrappedAIGoesAllIn(t *testing.T) {
	sc, p, moon, spot, on := gateScene(t)
	sc.remove(1)
	on(1, 1, defs.Commander, spot(6))
	on(1, 300, defs.BotFactory, spot(6))
	on(2, 220, defs.Teleporter, moon.Cells[moon.Neighbors[p.others[0].loc.Nearest(spot(1).Norm())][0]].Scale(moon.Radius))
	sc.add(2, 221, defs.Teleporter, sc.at(150, 3), 0)
	for i := range 3 {
		sc.add(2, protocol.EntityID(400+i), defs.VehicleTank, sc.at(50, float64(i)), 0)
	}
	const crash = 15 * 1200
	think := func(tick uint64) []protocol.Command {
		s := rich(sc, tick)
		s.Bodies = []protocol.BodyState{{ID: sc.td.Body, Hit: sim.MoonID, HitAt: crash, Crossing: true}, {ID: sim.MoonID, Hit: sc.td.Body, HitAt: crash, Crossing: true}}
		return p.Think(s)
	}
	sent := func(cmds []protocol.Command) (n int) {
		for _, c := range cmds {
			if c.Kind == protocol.CmdAttackMove && c.Body == sim.MoonID {
				n += len(c.Units)
			}
		}
		return n
	}
	early := think(crash - allInBefore - reaimEvery)
	if !p.trapped() || p.desperate() || sent(early) != 0 {
		t.Fatalf("trapped %v, desperate %v, %d sent", p.trapped(), p.desperate(), sent(early))
	}
	late := think(crash - allInBefore)
	if !p.desperate() || sent(late) != 3 {
		t.Errorf("desperate %v, %d of 3 sent", p.desperate(), sent(late))
	}
	if c := ofKind(append(early, late...), protocol.CmdBuild, defs.AirFactory); len(c) != 0 {
		t.Errorf("aircraft don't get there: %+v", c)
	}
}
