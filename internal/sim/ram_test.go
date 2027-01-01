package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// stoneWorld is a small system of its own: a first planet with two moons, the near one moved by
// two engines, another planet, and a belt with two asteroids.
func stoneWorld(t *testing.T) *World {
	t.Helper()
	s := planetspec.System{Home: planetspec.Spec{Name: "Stones", Seed: 9, Radius: 300, Water: 0.1, Relief: 0.04, Metal: 24}}
	s.Add(planetspec.Moon{Kind: planetspec.Barren, Seed: 1, Radius: 150, Relief: 0.04, Metal: 6, Orbit: 1200, Engines: 2})
	s.Add(planetspec.Moon{Kind: planetspec.Barren, Seed: 2, Radius: 150, Relief: 0.04, Metal: 6, Orbit: 2400})
	s.Add(planetspec.Moon{Kind: planetspec.Desert, Seed: 3, Radius: 300, Water: 0.02, Relief: 0.04, Metal: 12, Around: planetspec.AroundSun, Orbit: 20000, Engines: 1})
	s.Belt = planetspec.NewBelt(4)
	s.Belt.Count, s.Belt.First, s.Belt.Every = 2, 10, 15
	s = s.Settle(0)
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Sun = true
	cfg.SetSystem(&s)
	w := New(cfg)
	for i := range w.Players {
		w.Players[i].Metal.Stored, w.Players[i].Energy.Stored = 1e6, 1e6
	}
	return w
}

// engines puts n finished engines of owner's on body, and returns them.
func engines(w *World, owner protocol.PlayerID, body protocol.BodyID, n int) (ids []protocol.EntityID) {
	for i := range n {
		u := w.SpawnUnit(defs.Get(defs.PlanetEngine), owner, body, mathx.V3(mathx.Cos(float64(i)), 0.2, mathx.Sin(float64(i))).Norm())
		ids = append(ids, u.ID)
	}
	return ids
}

func ramTo(player protocol.PlayerID, ids []protocol.EntityID, to protocol.BodyID, at mathx.Vec3) []protocol.Command {
	return []protocol.Command{{Player: player, Kind: protocol.CmdRam, Units: ids, Body: to, Pos: at.Norm().Scale(300)}}
}

// rideOut steps w until f says stop, and fails if a body jumps, or after most ticks.
// left is how many bodies there are.
func left(w *World) int {
	s := w.Snapshot()
	return s.Left()
}

func rideOut(t *testing.T, w *World, most int, f func() bool) {
	t.Helper()
	for range most {
		if f() {
			return
		}
		was := w.placeBodies(nil, w.tick, false)
		w.Step(nil)
		for i, b := range w.Bodies {
			if d := b.Pos.Dist(was[i].pos); !b.broken && d > 340 {
				t.Fatalf("tick %d: body %d jumps %.0f", w.tick, b.ID, d)
			}
		}
	}
	t.Fatalf("still going after %d ticks", most)
}

// A moon with its engines is sent into its planet: both are gone in the same tick, with everybody on
// them, and both commanders on the planet make it a draw. Everybody knows all the way.
func TestSmash(t *testing.T) {
	w := stoneWorld(t)
	ids := engines(w, 1, 2, 2)
	tank := w.SpawnUnit(defs.Get(defs.VehicleTank), 1, 2, mathx.V3(0, 1, 0))
	safe := w.SpawnUnit(defs.Get(defs.VehicleTank), 1, 4, mathx.V3(0, 1, 0))
	at := w.Body(2).Pos.Sub(w.Body(1).Pos).Norm().Add(mathx.V3(0, 0.5, 0)).Norm()
	w.Step(ramTo(1, ids, 1, at))
	s := w.SnapshotFor(2)
	b := s.Bodies[1]
	if b.Ram.To != 1 || b.Ram.By != 1 || b.Hit != 1 || b.HitAt < b.Ram.End-20 || b.HitAt > b.Ram.End {
		t.Fatalf("the other player sees %+v", b)
	}
	if secs := float64(b.Ram.End-b.Ram.Start) / TickRate; secs < 12 || secs > 13 {
		t.Errorf("it takes %v s", secs)
	}
	rideOut(t, w, 2000, func() bool { return w.Bodies[1].Ends != 0 })
	s = w.Snapshot()
	if left := int(s.Bodies[1].Ends - s.Tick); left != finalTicks && left != finalTicks+1 || s.Bodies[0].Ends != s.Bodies[1].Ends {
		t.Errorf("%d ticks before the end, %d and %d", left, s.Bodies[0].Ends, s.Bodies[1].Ends)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: ids}})
	if w.Bodies[1].ram == nil {
		t.Error("it was called off in the last seconds")
	}
	rideOut(t, w, 200, func() bool { return w.Body(1) == nil })
	hit := w.Bodies[1].Pos.Sub(w.Bodies[0].Pos)
	if hit.AngleTo(at) > 0.1 || hit.Len() < 430 || hit.Len() > 460 {
		t.Errorf("it hit at %v, %.0f from the middle, and was to at %v", hit.Norm(), hit.Len(), at)
	}
	if w.Body(2) != nil || w.Unit(tank.ID) != nil || w.Unit(safe.ID) != nil {
		t.Error("something is left, or the winner's army goes on") // both are out
	}
	if over, winner, _ := w.GameOver(); !over || winner != 0 {
		t.Errorf("over %v, %d has won", over, winner)
	}
	if m := w.Bodies[2]; m.Orbit.Parent != 0 || m.broken {
		t.Errorf("the other moon still circles %d", m.Orbit.Parent)
	}
	s = w.Snapshot()
	if s.Left() != 2+1 && s.Left() != 2+2 { // the moon, the planet and the asteroids that have come
		t.Errorf("%d bodies are left", s.Left())
	}
}

// Somebody who isn't there wins it.
func TestSmashIsWon(t *testing.T) {
	w := stoneWorld(t)
	c := w.Unit(w.Players[0].Commander)
	put(w, c, 4, mathx.V3(0, 1, 0))
	w.Step(ramTo(1, engines(w, 1, 2, 2), 1, mathx.V3(1, 0, 0)))
	rideOut(t, w, 2000, func() bool { return w.gameOver })
	if w.winner != 1 {
		t.Errorf("%d has won", w.winner)
	}
}

// What an order needs: enough finished engines of one side, and another body that stands still.
func TestRamNeeds(t *testing.T) {
	w := stoneWorld(t)
	one := engines(w, 1, 2, 1)
	moving := func(id protocol.BodyID) bool { return w.Body(id).ram != nil }
	w.Step(ramTo(1, one, 1, mathx.V3(1, 0, 0)))
	if moving(2) {
		t.Fatal("one engine moved what takes two")
	}
	foe := w.SpawnUnit(defs.Get(defs.PlanetEngine), 2, 2, mathx.V3(0, -1, 0))
	w.Step(ramTo(1, one, 1, mathx.V3(1, 0, 0)))
	if moving(2) {
		t.Fatal("an enemy's engine helped")
	}
	foe.Owner, foe.Built = 1, 0.9
	w.Step(ramTo(1, one, 1, mathx.V3(1, 0, 0)))
	if moving(2) {
		t.Fatal("an unfinished engine helped")
	}
	foe.Built = 1
	for name, c := range map[string][]protocol.Command{"itself": ramTo(1, one, 2, mathx.V3(1, 0, 0)), "nothing": ramTo(1, one, 99, mathx.V3(1, 0, 0)),
		"no place": {{Player: 1, Kind: protocol.CmdRam, Units: one, Body: 1}}, "an asteroid to come": ramTo(1, one, 6, mathx.V3(1, 0, 0)), "another's": ramTo(2, one, 1, mathx.V3(1, 0, 0))} {
		if w.Step(c); moving(2) {
			t.Fatalf("it went for %s", name)
		}
	}
	w.Step(ramTo(1, one, 1, mathx.V3(1, 0, 0)))
	if !moving(2) {
		t.Fatal("it doesn't go")
	}
	far := engines(w, 1, 4, 1)
	w.Step(ramTo(1, far, 2, mathx.V3(1, 0, 0)))
	if moving(4) {
		t.Error("it went for a body on its way")
	}
}

// Engines can be built only where they are of use.
func TestEnginePlacement(t *testing.T) {
	w := stoneWorld(t)
	fab := func(body protocol.BodyID) *Unit {
		return w.SpawnUnit(defs.Get(defs.AdvBotFabricator), 1, body, mathx.V3(0, 1, 0))
	}
	for body, want := range map[protocol.BodyID]bool{2: true, 3: false, 4: true} {
		ok := false
		for _, c := range w.Body(body).Terrain.Cells {
			_, _, fit := w.placement(1, defs.Get(defs.PlanetEngine), body, c)
			ok = ok || fit != siteBlocked
		}
		if ok != want {
			t.Errorf("body %d: %v", body, ok)
		}
		_ = fab
	}
}

// Every asteroid and moon has room for all the engines that it takes and two more, and for those who walk
// around them, also the smallest that the creator makes.
func TestEnginesFit(t *testing.T) {
	for seed := range uint64(12) {
		for _, c := range []struct {
			radius float64
			belt   bool
		}{{100, true}, {150, true}, {150, false}, {200, false}, {250, false}, {300, false}} {
			s := planetspec.System{Home: planetspec.Spec{Name: "Room", Seed: 9, Radius: 300, Water: 0.1, Relief: 0.04, Metal: 24}}
			kind := []planetspec.Kind{planetspec.Barren, planetspec.Ice, planetspec.Desert, planetspec.Metal}[seed%4]
			m := planetspec.Moon{Seed: seed, Radius: c.radius, Metal: 10, Orbit: 2400}.Typical(kind)
			m.Radius, m.Engines = max(c.radius, planetspec.MoonRadiusRange.Min), planetspec.MoonEngines(c.radius)
			s.Add(m)
			s.Belt = planetspec.NewBelt(seed)
			s.Belt.Count, s.Belt.First, s.Belt.Radius = 1, 0, planetspec.AsteroidRange.Clamp(c.radius)
			cfg := DefaultConfig()
			cfg.Sun = true
			s = s.Settle(0)
			cfg.SetSystem(&s)
			w := New(cfg)
			for range 5 {
				w.Step(nil)
			}
			body := protocol.BodyID(2)
			if c.belt {
				body = 3
			}
			b := w.Body(body)
			first := b.Terrain.Cells[int(seed*977)%len(b.Terrain.Cells)]
			n := 0
			for _, max := range []float64{0.9, 9} { // next to each other, and then wherever there is room
				for _, at := range b.Terrain.Cells {
					if at.AngleTo(first) > max || n >= b.Engines+2 {
						continue
					}
					if dir, other, fit := w.placement(1, defs.Get(defs.PlanetEngine), body, at); fit == siteFree && other == nil {
						w.SpawnUnit(defs.Get(defs.PlanetEngine), 1, body, dir)
						n++
					}
				}
			}
			if n < b.Engines+2 {
				t.Errorf("seed %d, radius %.0f, %v: %d of %d engines fit", seed, c.radius, kind, n, b.Engines)
				continue
			}
			if w.enginesOf(b, 1) < b.Engines {
				t.Errorf("seed %d: they don't count", seed)
			}
			// Whoever builds one gets to all the others.
			open := make([]bool, len(b.Terrain.Cells))
			for i, at := range b.Terrain.Cells {
				open[i] = (b.Terrain.Cliff == nil || !b.Terrain.Cliff[i]) && !b.Terrain.Water[i]
				for _, u := range w.Units {
					if u.Body == body && u.Def.Engine && surfaceDist(b, u.Pos, at) < u.Def.Radius+4 {
						open[i] = false
					}
				}
			}
			seen := make([]bool, len(open))
			var reach []int32 // the largest piece of ground between them
			for i := range open {
				if !open[i] || seen[i] {
					continue
				}
				piece := []int32{int32(i)}
				seen[i] = true
				for k := 0; k < len(piece); k++ {
					for _, j := range b.Terrain.Neighbors[piece[k]] {
						if open[j] && !seen[j] {
							piece, seen[j] = append(piece, j), true
						}
					}
				}
				if len(piece) > len(reach) {
					reach = piece
				}
			}
			there := 0
			for _, u := range w.Units {
				if u.Body == body && u.Def.Engine && slices.ContainsFunc(reach, func(i int32) bool {
					return surfaceDist(b, u.Pos, b.Terrain.Cells[i]) < u.Def.Radius+defs.Get(defs.AdvBotFabricator).BuildRange
				}) {
					there++
				}
			}
			if there < b.Engines { // one can be on a plateau
				t.Errorf("seed %d, radius %.0f, %v: somebody on foot gets to %d of %d engines", seed, c.radius, kind, there, n)
			}
		}
	}
}

// Without enough engines it stops, and circles the sun from there, without a jump. An engine more than it
// takes is one to lose.
func TestRamStops(t *testing.T) {
	for name, stop := range map[string]func(w *World, ids []protocol.EntityID) []protocol.Command{
		"shot": func(w *World, ids []protocol.EntityID) []protocol.Command { w.Unit(ids[0]).Health = 0; return nil },
		"called off": func(w *World, ids []protocol.EntityID) []protocol.Command {
			return []protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: ids[:1]}}
		},
	} {
		w := stoneWorld(t)
		ids := engines(w, 1, 4, 2)
		w.Step(ramTo(1, ids, 1, mathx.V3(1, 0, 0)))
		if name == "shot" {
			w.Unit(ids[1]).Health = 0
		}
		for range 250 {
			w.Step(nil)
		}
		b := w.Body(4)
		if b.ram == nil {
			t.Fatalf("%s: it has stopped already", name)
		}
		vel := b.Vel
		w.Step(stop(w, ids))
		w.Step(nil)
		if b.ram != nil || b.Orbit.Parent != 0 {
			t.Fatalf("%s: it goes on", name)
		}
		if b.Vel.Dist(vel) > 0.15*vel.Len() {
			t.Errorf("%s: it moved at %v and now at %v", name, vel, b.Vel)
		}
		n := 0
		rideOut(t, w, 500, func() bool { n++; return n > 400 })
		if speed := b.Vel.Len(); speed > 45 || math.Abs(b.Pos.Len()-b.Orbit.Radius) > 1 {
			t.Errorf("%s: after a while it moves at %v, %v from the sun on an orbit of %v", name, speed, b.Pos.Len(), b.Orbit.Radius)
		}
		if left(w) < 4 {
			t.Errorf("%s: something is gone", name)
		}
	}
}

// What gets in the way is hit instead.
func TestRamHitsWhatIsInTheWay(t *testing.T) {
	w := stoneWorld(t)
	w.Step(ramTo(1, engines(w, 1, 4, 1), 1, mathx.V3(1, 0, 0)))
	b := w.Body(4)
	tick := b.ram.End - 400
	i := w.bodyIndex(4)
	at := w.posAt(i, tick)
	far := w.Body(3) // the second moon, put where it will pass
	far.Orbit = w.orbitFrom(at)
	far.Orbit.PeriodTicks = 1 << 50
	far.Orbit.Phase = math.Pi / 2
	w.newWays()
	if s := w.Snapshot(); s.Bodies[i].Hit != 3 {
		t.Fatalf("it doesn't know: %+v", s.Bodies[i])
	}
	for w.Body(4) != nil && w.tick < tick+100 {
		w.Step(nil)
	}
	if w.Body(3) != nil || w.Body(4) != nil || w.Body(1) == nil {
		t.Errorf("left: %v %v %v", w.Body(1) != nil, w.Body(3) != nil, w.Body(4) != nil)
	}
	was := w.Bodies[i].Pos.Sub(far.Pos)
	for range 100 {
		w.Step(nil)
	}
	if now := w.Bodies[i].Pos.Sub(far.Pos); now.Dist(was) > 5 {
		t.Errorf("the rubble of the two moves apart: %v, %v", was, now)
	}
}

// Nobody can be sent to a body on its way, but those who are on their way arrive, and who is there can leave.
func TestTripsToAMovingBody(t *testing.T) {
	w := stoneWorld(t)
	ids := engines(w, 1, 4, 1)
	early := w.SpawnUnit(defs.Get(defs.OrbitalFighter), 1, 1, mathx.V3(0, 1, 0))
	late := w.SpawnUnit(defs.Get(defs.OrbitalFighter), 1, 1, mathx.V3(0, 1, 0.2).Norm())
	out := w.SpawnUnit(defs.Get(defs.OrbitalFighter), 1, 4, mathx.V3(0, 1, 0))
	go4 := protocol.Command{Kind: protocol.CmdTransfer, Body: 4, Pos: mathx.V3(0, 300, 0)}
	give(w, early, go4)
	for w.tick < 200 || early.transit.due > w.tick+120 { // far enough to be there in time
		w.Step(nil)
	}
	w.Step(ramTo(1, ids, 1, mathx.V3(-1, 0, 0)))
	give(w, late, go4)
	if late.InTransit() {
		t.Error("somebody set off for a body on its way")
	}
	give(w, out, protocol.Command{Kind: protocol.CmdTransfer, Body: 2, Pos: mathx.V3(0, 150, 0)})
	if !out.InTransit() {
		t.Error("nobody can leave it")
	}
	due := early.transit.due
	for early.InTransit() && w.tick < due+200 {
		w.Step(nil)
	}
	if early.Body != 4 || math.Abs(float64(w.tick)-float64(due)) > 40 {
		t.Errorf("it is at body %d at tick %d, and was due at %d", early.Body, w.tick, due)
	}
}

// Asteroids come out of the belt when it is time, and until then there is nothing.
func TestAsteroids(t *testing.T) {
	w := stoneWorld(t)
	if len(w.Bodies) != 6 {
		t.Fatalf("%d bodies", len(w.Bodies))
	}
	ship := w.SpawnUnit(defs.Get(defs.OrbitalLander), 1, 1, mathx.V3(0, 1, 0))
	goes := protocol.Command{Kind: protocol.CmdTransfer, Body: 5, Pos: mathx.V3(0, 150, 0)}
	for w.tick < 10*TickRate {
		give(w, ship, goes)
		if w.Body(5) != nil || ship.InTransit() || left(w) != 4 {
			t.Fatalf("tick %d: it is there", w.tick)
		}
	}
	give(w, ship, goes)
	give(w, ship, goes)
	s := w.SnapshotFor(2)
	if w.Body(5) == nil || w.Body(6) != nil || !ship.InTransit() || s.Left() != 5 || s.Bodies[4].Name != "Asteroid 1" || s.Bodies[4].Engines != 3 {
		t.Fatalf("after ten seconds: %+v", s.Bodies[4])
	}
	if d := w.Body(5).Pos.Len(); math.Abs(d-w.cfg.Belt.Orbit) > 1 {
		t.Errorf("it is %v from the sun, the belt at %v", d, w.cfg.Belt.Orbit)
	}
	for w.tick < 25*TickRate+2 {
		w.Step(nil)
	}
	if w.Body(6) == nil {
		t.Error("the second one is late")
	}
	dry := w.Body(5).Terrain
	flat := 0
	for i := range dry.Cells {
		if !dry.Water[i] && (dry.Cliff == nil || !dry.Cliff[i]) {
			flat++
		}
	}
	if flat < len(dry.Cells)*2/3 || len(dry.MetalSpots) < 4 {
		t.Errorf("%d of %d cells to build on, %d metal spots", flat, len(dry.Cells), len(dry.MetalSpots))
	}
	// Three engines, into the other one.
	w.Step(ramTo(1, engines(w, 1, 5, 3), 6, mathx.V3(1, 0, 0)))
	rideOut(t, w, 7000, func() bool { return w.Body(5) == nil })
	if w.Body(6) != nil || w.gameOver {
		t.Error("the other asteroid is left, or the match is over")
	}
}

// The landing phase puts the asteroids off.
func TestAsteroidsWaitForLanding(t *testing.T) {
	cfg := stoneWorld(t).cfg
	cfg.Landing = true
	w := New(cfg)
	for w.landing.on {
		w.Step(nil)
	}
	if got, want := w.Bodies[4].Comes, w.tick+10*TickRate+1; got != want && got != want-1 {
		t.Errorf("the first comes at %d, want %d", got, want)
	}
}

// The same orders give the same world, and where bodies will be is where they come to be.
func TestRamIsTheSameTwice(t *testing.T) {
	var hash [2]uint64
	for i := range hash {
		w := stoneWorld(t)
		w.Step(ramTo(1, engines(w, 1, 4, 1), 3, mathx.V3(0, 0, 1)))
		w.Step(ramTo(2, engines(w, 2, 2, 2), 4, mathx.V3(0, 0, 1)))
		ahead := w.placeBodies(nil, w.tick+220, false)
		for range 220 {
			w.Step(nil)
		}
		for k, b := range w.Bodies {
			if d := b.Pos.Dist(ahead[k].pos); d > 1e-6 {
				t.Errorf("body %d is %v from where it was to be", b.ID, d)
			}
		}
		for w.Body(4) != nil && w.tick < 9000 {
			w.Step(nil)
		}
		if w.Body(4) != nil {
			t.Error("it never gets there")
		}
		hash[i] = w.Hash()
	}
	if hash[0] != hash[1] {
		t.Error("two worlds")
	}
}

// Everything can go: who is in space when the last body breaks has nowhere to go, and it is a draw.
func TestTheLastBodies(t *testing.T) {
	w := stoneWorld(t)
	for _, b := range w.Bodies[4:] {
		b.broken, b.Ends = true, 1
	}
	w.Body(3).broken = true
	w.Body(4).broken = true
	for p := range w.Players { // both commanders in transports, sort of
		c := w.Unit(w.Players[p].Commander)
		c.Body, c.aboard = 0, c.ID
	}
	w.Step(ramTo(1, engines(w, 1, 2, 2), 1, mathx.V3(1, 0, 0)))
	for !w.gameOver && w.tick < 4000 {
		w.Step(nil)
	}
	if !w.gameOver || w.winner != 0 {
		t.Errorf("over %v, won by %d", w.gameOver, w.winner)
	}
}

// A moon of one planet is sent at another one on the far side of the sun, from wherever it is on its orbit: it goes
// around its own planet and around the sun, hits nothing else, and lands where it was aimed, though the planet has
// gone on meanwhile. The time that everybody reads is right from the start.
func TestAcrossTheSun(t *testing.T) {
	s := planetspec.System{Home: planetspec.Spec{Name: "Far Side", Seed: 9, Radius: 520, Water: 0.15, Relief: 0.06, Metal: 36, Orbit: 14000, Angle: 90}}
	s.Add(planetspec.Moon{Kind: planetspec.Desert, Seed: 102, Radius: 430, Water: 0.04, Relief: 0.07, Metal: 24, Around: planetspec.AroundSun, Orbit: 20000, Tilt: 3, Angle: 270})
	m := planetspec.Moon{Kind: planetspec.Barren, Seed: 101, Radius: 210, Relief: 0.07, Metal: 8, Around: 2, Orbit: 1900, Tilt: 10, Engines: planetspec.MoonEngines(210)}
	s.Add(m)
	s = s.Settle(0)
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Sun = true
	cfg.SetSystem(&s)
	for part := range uint64(8) {
		w := New(cfg)
		for w.tick < 5+part*w.Body(3).Orbit.PeriodTicks/8 {
			w.Step(nil)
		}
		at := mathx.V3(0.3, 0.8, -0.5).Norm()
		w.Step(ramTo(1, engines(w, 1, 3, 6), 1, at))
		b, home := w.Body(3), w.Body(1)
		if b.hit != 1 || b.hitAt+20 < b.ram.End || b.hitAt > b.ram.End {
			t.Fatalf("part %d: it is to hit %d at %d, and planet 1 at %d", part, b.hit, b.hitAt, b.ram.End)
		}
		said, start, sun, own, fast, turned := b.hitAt, w.tick, math.Inf(1), math.Inf(1), 0.0, home.Pos
		rideOut(t, w, 4000, func() bool {
			sun = math.Min(sun, b.Pos.Len())
			own = math.Min(own, b.Pos.Dist(w.Body(2).Pos)-b.Radius-w.Body(2).Radius)
			fast = math.Max(fast, b.Vel.Len())
			return w.Body(1) == nil
		})
		hit, aim := b.Pos.Sub(home.Pos), b.ram.Dir
		t.Logf("part %d: %.0f s, %.0f from the sun, %.0f above its own planet, at most %.0f a second, hit %.2f beside its aim, the planet moved %.0f",
			part, float64(said-start)/TickRate, sun, own, fast, hit.AngleTo(aim), home.Pos.Dist(turned))
		if w.tick < said || w.tick > said+2 || w.Body(3) != nil || w.Body(2) == nil {
			t.Errorf("part %d: it was to hit at %d, and it is %d", part, said, w.tick)
		}
		if sun < 9000 || own < 50 || hit.AngleTo(aim) > 0.1 || aim.AngleTo(at) > 0.9 {
			t.Errorf("part %d: %.0f from the sun, %.0f above its own planet, %.2f beside its aim", part, sun, own, hit.AngleTo(aim))
		}
	}
}

// An asteroid can be sent at any other one of its belt, over those in between.
func TestAlongTheBelt(t *testing.T) {
	s, err := planetspec.Find("Stone Rain")
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Sun = true
	cfg.SetSystem(&s)
	w := New(cfg)
	w.tick = 30000
	for i := range w.Bodies {
		w.Bodies[i].Pos = w.posAt(i, w.tick)
	}
	for _, b := range w.Bodies {
		if b.Comes == 0 {
			continue
		}
		ids := engines(w, 1, b.ID, b.Engines)
		for _, to := range w.Bodies {
			if to == b || to.ID == 1 || to.ID == 3 {
				continue
			}
			orbit := *b.Orbit
			w.startRam(w.Unit(ids[0]), ramTo(1, ids, to.ID, mathx.V3(0.3, 0.9, 0.2))[0])
			if b.hit != to.ID {
				t.Errorf("from %d to %d it hits %d", b.ID, to.ID, b.hit)
			}
			b.ram, b.loose, b.Orbit = nil, false, &orbit
		}
	}
}

// A body on its way turns until its engines are behind it, and keeps them there, and it gets faster until it hits:
// near and far, seen from where it goes.
func TestRamFacesAhead(t *testing.T) {
	for name, c := range map[string]struct {
		body, to protocol.BodyID
		at       mathx.Vec3
	}{"its own planet": {2, 1, mathx.V3(0.2, 0.9, 0.3)}, "across": {4, 1, mathx.V3(1, 0, 0)}, "far": {2, 3, mathx.V3(0, 1, 0)}} {
		w := stoneWorld(t)
		b, to := w.Body(c.body), w.Body(c.to)
		w.Step(ramTo(1, engines(w, 1, c.body, 2), c.to, c.at))
		i := w.bodyIndex(c.body)
		push, was, top, face := b.ram.Push, b.Pos.Sub(to.Pos), 0.0, mathx.Quat{}.One()
		swung := math.Max(0.12*float64(b.ram.End-b.ram.Start), 50) + 1
		if push.Len() < 0.99 || !w.facing(i).Turn(push).ApproxEq(push, 0.01) {
			t.Fatalf("%s: pushed to %v, and turned already", name, push)
		}
		rideOut(t, w, 3000, func() bool {
			if w.Body(c.body) == nil {
				return true
			}
			now := b.Pos.Sub(to.Pos)
			step := now.Sub(was)
			was = now
			q := w.facing(i)
			if d := q.Turn(push).AngleTo(face.Turn(push)); d > 0.2 {
				t.Errorf("%s: it turns by %.2f at once", name, d)
			}
			face = q
			if gone := w.tick - b.ram.Start; float64(gone) > swung {
				if off := q.Turn(push).AngleTo(step); off > 0.06 && step.Len() > 1 {
					t.Errorf("%s: tick %d: it looks %.2f off its way", name, gone, off)
				}
			}
			if step.Len() < 0.97*top-1 {
				t.Errorf("%s: tick %d: %.1f after %.1f", name, w.tick-b.ram.Start, step.Len(), top)
			}
			top = math.Max(top, step.Len())
			return false
		})
		t.Logf("%s: %.0f s, turned after %.1f s, %.0f a second at the end", name, float64(b.ram.End-b.ram.Start)/TickRate, swung/TickRate, top*TickRate)
	}
}

// One that is called off turns back.
func TestFaceAfterStop(t *testing.T) {
	w := stoneWorld(t)
	ids := engines(w, 1, 4, 2)
	w.Step(ramTo(1, ids, 1, mathx.V3(1, 0, 0)))
	for range 250 {
		w.Step(nil)
	}
	i := w.bodyIndex(4)
	before := w.facing(i)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: ids[:1]}})
	x := mathx.V3(0, 1, 0)
	if now := w.facing(i); before.Still() || now.Turn(x).AngleTo(before.Turn(x)) > 0.1 {
		t.Errorf("%v, and then %v", before, now)
	}
	for range 9 * TickRate {
		w.Step(nil)
	}
	if !w.facing(i).Still() || !w.Snapshot().Bodies[i].Face.Still() {
		t.Error("it stays turned")
	}
}
