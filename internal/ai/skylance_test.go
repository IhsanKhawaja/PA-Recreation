package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// An enemy marks out a launcher, wherever, or has a satellite: a Skylance goes up at the base,
// and no second one.
func TestAIAnswersALauncherWithSkylances(t *testing.T) {
	for _, where := range []protocol.BodyID{1, 2} {
		sc := newScene(t)
		p := New(2, sc.td)
		sc.add(2, 5, defs.EnergyPlant, sc.at(700, 0), 0)
		sc.add(2, 6, defs.BotFactory, sc.at(700, 1), 0)
		sc.add(2, 7, defs.MetalExtractor, sc.at(700, 3), 0)
		sc.add(2, 8, defs.MetalExtractor, sc.at(700, 4), 0)
		next := func(tick uint64) protocol.DefID {
			p.observe(incomeSnap(sc, tick, 20))
			def, dir, _ := p.nextBuild(p.base, spotRadius)
			if def == defs.OrbitTurret && dir.AngleTo(p.base)*sc.td.Radius > defs.Get(def).Second.Range/2 {
				t.Errorf("the Skylance stands %.0f from the commander", dir.AngleTo(p.base)*sc.td.Radius)
			}
			return def
		}
		if def := next(0); def == defs.OrbitTurret {
			t.Fatal("a Skylance against nothing")
		}
		sc.add(1, 50, launcher, sc.at(1100, 2), 0)
		sc.unit(50).Built, sc.unit(50).Body = 0.01, where
		if def := next(20); def != defs.OrbitTurret {
			t.Fatalf("a launcher is begun on body %d: next is %q", where, def)
		}
		sc.add(2, 60, defs.OrbitTurret, sc.at(40, 1), 0)
		if def := next(40); def == defs.OrbitTurret {
			t.Fatal("two Skylances against a launcher")
		}
		sc.addOrbital(1, 51, defs.OrbitalLaser, sc.at(900, 2), 1)
		if def := next(60); def == defs.OrbitTurret {
			t.Fatal("two Skylances against a satellite")
		}
		sc.remove(60)
		sc.remove(50)
		if def := next(80); def != defs.OrbitTurret {
			t.Fatalf("a satellite and no Skylance: next is %q", def)
		}
	}
}

// An ally's launcher is no threat, nor is that of somebody who is out. An easy player waits
// until it is finished.
func TestAIWhoseLauncher(t *testing.T) {
	sc := newScene(t)
	sc.add(1, 50, launcher, sc.at(1100, 2), 0)
	want := func(p *Player, s protocol.Snapshot, n int, when string) {
		t.Helper()
		if p.observe(s); p.wantSkylances() != n {
			t.Errorf("%s: wants %d Skylances, not %d", when, p.wantSkylances(), n)
		}
	}
	want(New(2, sc.td), sc.snap(0), 1, "an enemy's")
	allied, out := sc.snap(0), sc.snap(0)
	allied.Players[0].Team, allied.Players[1].Team = 1, 1
	out.Players[0].Alive = false
	want(New(2, sc.td), allied, 0, "an ally's")
	want(New(2, sc.td), out, 0, "of somebody who is out")
	easy := New(2, sc.td).ForIncomes([]float64{1, 0.5})
	sc.unit(50).Built = 0.9
	want(easy, sc.snap(20), 0, "easy, unfinished")
	sc.unit(50).Built = 1
	want(easy, sc.snap(40), 1, "easy, finished")
}

// Late in a match it still answers the first launcher, but doesn't replace its Skylance:
// satellites have to be able to end it.
func TestAIBuildsNoSkylancesLate(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	wants := func(tick uint64) int {
		p.observe(sc.snap(tick))
		return p.wantSkylances()
	}
	sc.add(1, 50, launcher, sc.at(1100, 2), 0)
	if wants(skyUntil+1200) != 1 {
		t.Error("a first one late: no")
	}
	sc.add(2, 60, defs.OrbitTurret, sc.at(40, 1), 0)
	wants(skyUntil + 1220)
	sc.remove(60)
	if wants(skyUntil+1240) != 0 {
		t.Error("it is lost late, and another one is wanted")
	}
}

// What it is told of a launcher is for its defense: its army learns where the launcher
// stands when somebody of its own sees it, and remembers it then.
func TestAIArmyDoesNotKnowTheLauncher(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(1, 50, launcher, sc.at(1100, 2), 0)
	knows := func(tick uint64) bool {
		p.observe(sc.snap(tick))
		for _, e := range p.enemies {
			if e.id == 50 {
				return true
			}
		}
		return false
	}
	if knows(0) {
		t.Error("the army knows where it is")
	}
	sc.add(2, 20, defs.VehicleTank, sc.at(1080, 2), 0)
	if !knows(20) {
		t.Error("a tank stands beside it")
	}
	sc.remove(20)
	if !knows(40) {
		t.Error("forgotten")
	}
}

// Satellites leave alone what stands under a Skylance, or behind one, or where one of them
// was lost a while ago, and raid what doesn't. A silo is worth one anyway.
func TestAISatellitesStayClearOfSkylances(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	king := sc.at(1100, 0)
	sc.add(1, 1, defs.Commander, king, 0)
	sc.add(2, 20, defs.VehicleTank, sc.at(1000, 0), 1) // sees him
	sc.add(1, 60, defs.DefenseTurret, sc.at(1060, 0), 0)
	sc.add(1, 61, defs.MetalExtractor, sc.at(500, 1.5), 0)
	sc.add(2, 21, defs.VehicleTank, sc.at(480, 1.5), 1) // and that
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(100, 0), 0)
	target := func(tick uint64) protocol.EntityID {
		t.Helper()
		p.observe(sc.snap(tick))
		for i := range p.army {
			if s := &p.army[i]; s.id == 10 {
				return p.strikeTargets([]*soldier{s})[0].id
			}
		}
		t.Fatal("no satellite")
		return 0
	}
	if got := target(0); got != 60 {
		t.Fatalf("nothing guards the base: goes for %d", got)
	}
	sc.add(1, 62, defs.OrbitTurret, sc.at(1090, 0.02), 0)
	if got := target(20); got != 61 {
		t.Errorf("a Skylance beside the commander: goes for %d, not the extractor", got)
	}
	sc.add(1, 63, defs.OrbitTurret, sc.at(510, 1.5), 0)
	if got := target(40); got != 0 {
		t.Errorf("a Skylance over everything: goes for %d, not home", got)
	}
	sc.add(1, 64, defs.NukeLauncher, sc.at(1080, 0.1), 0)
	if got := target(60); got != 64 {
		t.Errorf("a silo: goes for %d", got)
	}
	// Nobody has seen what shot the last one.
	for _, id := range []protocol.EntityID{62, 63, 64} {
		sc.remove(id)
	}
	sc.addOrbital(2, 11, defs.OrbitalLaser, sc.at(950, 0), 1)
	p.observe(sc.snap(80))
	sc.remove(11)
	if got := target(100); got != 61 {
		t.Errorf("one was lost near the commander: goes for %d, not the extractor", got)
	}
	if got := target(100 + skyMemory); got != 60 {
		t.Errorf("that is long ago: goes for %d", got)
	}
}

// Late in a match its bombers stay at home until there are enough of them for the Skylance
// beside the enemy commander, and with that down nothing keeps the satellites from him.
func TestAIBombersOpenTheSky(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(1, 1, defs.Commander, sc.at(1100, 0), 0)
	sc.add(1, 62, defs.OrbitTurret, sc.at(1090, 0.02), 0)
	sc.add(2, 20, defs.VehicleTank, sc.at(1060, 0), 1) // sees both
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(60, 0), 0)
	bomb := func(n int) {
		for i := range n {
			sc.add(2, protocol.EntityID(200+i), defs.AirBomber, sc.at(50, float64(i)), 0)
		}
	}
	sent := func(tick uint64) (n int) {
		p.observe(sc.snap(tick))
		for _, c := range p.openSky(nil) {
			if c.Kind != protocol.CmdAttack || c.Target != 62 {
				t.Errorf("tick %d: %+v", tick, c)
			}
			n += len(c.Units)
		}
		return n
	}
	bomb(openBombers)
	if n := sent(strikeCommanderAfter - reaimEvery); n != 0 || p.opening {
		t.Errorf("early: %d bombers go", n)
	}
	for i := range openBombers {
		sc.remove(protocol.EntityID(200 + i))
	}
	bomb(openBombers - 1)
	if n := sent(strikeCommanderAfter); n != 0 || !p.winged(&soldier{def: defs.AirBomber, layer: protocol.LayerAir}) {
		t.Errorf("too few: %d go, and are the others kept at home", n)
	}
	sc.remove(200)
	bomb(1)
	sc.add(2, 230, defs.AirBomber, sc.at(50, 3), 0)
	if n := sent(strikeCommanderAfter + reaimEvery); n != openBombers {
		t.Errorf("enough: %d go", n)
	}
	p.sky = append(p.sky, skyHole{sc.at(1000, 0), p.tick})
	sc.remove(62)
	if n := sent(strikeCommanderAfter + 2*reaimEvery); n != 0 || len(p.sky) != 0 || p.opening {
		t.Errorf("it is down: %d go, %d places to stay clear of", n, len(p.sky))
	}
	sc.add(1, 63, defs.OrbitTurret, sc.at(1090, 0.02), 0)
	sc.remove(10)
	if sent(strikeCommanderAfter + 3*reaimEvery); p.opening {
		t.Error("without a satellite, and nothing to make one, they wait for nothing")
	}
}
