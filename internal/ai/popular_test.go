package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The plans of AI-12 (turtle.go, orbiter.go, striker.go, creeper.go, expander.go), each
// played against somebody who does nothing: what a person who looks would see.

// have counts player 2's finished things of def, and how close the closest is to player 1's commander.
func have(w *sim.World, def protocol.DefID) (n int, nearest float64) {
	c := w.Unit(w.Players[0].Commander)
	for _, u := range w.Units {
		if u.Owner == 2 && u.Def.ID == def && u.Built >= 1 {
			n++
			if c != nil && u.Body == c.Body {
				if d := u.Pos.Sub(c.Pos).Len(); n == 1 || d < nearest {
					nearest = d
				}
			}
		}
	}
	return n, nearest
}

// until plays to tick.
func until(w *sim.World, d *Driver, tick uint64) {
	for w.Tick() < tick {
		d.Step(nil)
	}
}

// A turtle stays at home behind a ring of towers with walls and guns, and comes out in the end.
func TestTurtleHoldsAFortress(t *testing.T) {
	t.Parallel()
	w, d, p := both(Turtle, 5)
	for w.Tick() < 10*1200 {
		d.Step(nil)
		if len(p.active) > 0 {
			t.Fatalf("it attacks at minute %.1f", float64(w.Tick())/1200)
		}
	}
	until(w, d, 12*1200)
	fort := func(w *sim.World) (towers, walls, guns int) {
		towers, _ = have(w, defs.DefenseTurret)
		walls, _ = have(w, defs.Wall)
		guns, _ = have(w, defs.Artillery)
		return towers, walls, guns
	}
	towers, walls, guns := fort(w)
	for _, seed := range []uint64{4, 7} { // one map says little: a raid may just have been there
		w, d, _ := both(Turtle, seed)
		until(w, d, 12*1200)
		a, b, c := fort(w)
		towers, walls, guns = towers+a, walls+b, guns+c
	}
	if towers < 3*4 || walls < 3*3 || guns < 3 {
		t.Errorf("%d towers, %d walls and %d guns after twelve minutes on three maps", towers, walls, guns)
	}
	for _, s := range p.structs {
		if s.owner == 2 && s.def == defs.DefenseTurret && p.fromBase(s.dir.Scale(p.td.Radius)) > ringNear+ringMore+ringFind+30 {
			t.Errorf("a tower %.0f from the base", p.fromBase(s.dir.Scale(p.td.Radius)))
		}
	}
	for w.Tick() < 20*1200 && len(p.active) == 0 {
		d.Step(nil)
	}
	if len(p.active) == 0 {
		t.Error("it never comes out")
	}
}

// An army that is stronger out there doesn't lure a turtle out, a few raiders do.
func TestTurtleStaysIn(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Turtle)}, nil)
	for i := range 12 {
		sc.add(2, 100+protocol.EntityID(i), defs.VehicleTank, sc.at(20+float64(i%3)*8, float64(i)), 0)
	}
	sc.add(2, 50, defs.MetalExtractor, sc.at(fortHold+80, 0), 0)
	sc.add(1, 60, defs.BotRaider, sc.at(fortHold+90, 0), 0)
	if got := army(p.Think(sc.snap(100))); len(got) == 0 {
		t.Error("one raider is let off")
	}
	for i := range 12 {
		sc.add(1, 61+protocol.EntityID(i), defs.VehicleTank, sc.at(fortHold+90, float64(i)*0.02), 0)
	}
	q := New(2, sc.td).Playing([]uint8{0, uint8(Turtle)}, nil)
	if got := army(q.Think(sc.snap(100))); len(got) != 0 {
		t.Errorf("it goes out to meet an army: %+v", got)
	}
}

// An orbiter's satellites end a match with somebody who has no answer, but not before
// gentleUntil unless the level is a high one.
func TestOrbiterWaitsForBeginners(t *testing.T) {
	t.Parallel()
	first := func(level Level, till uint64) uint64 {
		w, d, _ := against(Orbiter, 7*1200, level)
		foe := w.Unit(w.Players[0].Commander)
		c := foe.Pos
		for w.Tick() < till {
			foe.Health = foe.Def.MaxHealth // or its army would end it first
			d.Step(nil)
			for _, u := range w.Units {
				if u.Owner == 2 && isStrike(u.Def.ID) && u.Built >= 1 && u.Body == 1 && u.Pos.Sub(c).Len() < 300 {
					return w.Tick()
				}
			}
			if !w.Players[0].Alive {
				break
			}
		}
		return 0
	}
	if at := first(Normal, 14*1200); at != 0 && at < gentleUntil {
		t.Errorf("on Normal a satellite is there at minute %.1f", float64(at)/1200)
	}
	if at := first(Absurd, 12*1200); at == 0 {
		t.Error("on Absurd none came in twelve minutes")
	}
	if at := first(Easy, 12*1200); at != 0 && at < gentleUntil {
		t.Errorf("on Easy a satellite came at minute %.1f", float64(at)/1200)
	}
}

// A striker's bombers stay at home until there are enough, and then all go for the commander.
func TestStrikerSendsAllAtOnce(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Striker)}, nil)
	add := func(from, to int) {
		for i := from; i < to; i++ {
			sc.add(2, 100+protocol.EntityID(i), defs.AirBomber, sc.at(10, float64(i)*0.2), 0)
		}
	}
	sent := func(tick uint64) (n int) {
		for _, c := range p.Think(sc.snap(tick)) {
			if (c.Kind == protocol.CmdAttack || c.Kind == protocol.CmdMove || c.Kind == protocol.CmdAttackMove) && len(c.Units) > n {
				n = len(c.Units)
			}
		}
		return n
	}
	add(0, strikeFirst-5)
	if n := sent(11 * 1200); n != 0 {
		t.Errorf("%d leave before there are enough", n)
	}
	add(strikeFirst-5, strikeFirst)
	if n := sent(gentleUntil - 100); n != 0 {
		t.Errorf("%d leave before their time", n)
	}
	if n := sent(11*1200 + 100); n != strikeFirst {
		t.Errorf("%d of %d leave", n, strikeFirst)
	}
}

// Bombers that had to help out at home wait for the strike again afterwards.
func TestStrikerCallsItsBombersBack(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Striker)}, nil)
	sc.add(2, 100, defs.AirBomber, sc.at(10, 0), 0)
	for i := range 20 {
		sc.add(1, 200+protocol.EntityID(i), defs.VehicleTank, sc.at(60, float64(i)*0.1), 0)
	}
	p.Think(sc.snap(9 * 1200))
	if r := p.army[0].role; r != roleDefend {
		t.Fatalf("role %d while the base is overrun", r)
	}
	sc.units = slices.DeleteFunc(sc.units, func(u protocol.UnitState) bool { return u.ID >= 200 && u.ID < 220 })
	p.Think(sc.snap(9*1200 + 200))
	if r := p.army[0].role; r != roleHome {
		t.Errorf("role %d afterwards", r)
	}
}

// both is a match of two computer players, player 2 with the style.
func both(style Style, seed uint64) (*sim.World, *Driver, *Player) {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Moon, cfg.Sun, cfg.Cliffs, cfg.Styles = seed, true, true, true, []uint8{0, uint8(style)}
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	p := New(2, td).Playing(cfg.Styles, nil)
	return w, NewDriver(w, New(1, td), p), p
}

// A creeper's towers get closer to the enemy with time. A match can go otherwise now and then, so it
// plays three.
func TestTowersCreep(t *testing.T) {
	t.Parallel()
	crept := 0
	for _, seed := range []uint64{4, 5, 7} {
		w, d, _ := both(Creeper, seed)
		until(w, d, 5*1200)
		n, from := have(w, defs.DefenseTurret)
		most, to := n, from
		for w.Tick() < 16*1200 && w.Players[0].Alive {
			if d.Step(nil); w.Tick()%200 == 0 && w.Players[0].Alive {
				m, at := have(w, defs.DefenseTurret)
				if most = max(most, m); m > 0 {
					to = min(to, at)
				}
			}
		}
		t.Logf("map %d: %d towers and the nearest at %.0f, later up to %d and at %.0f", seed, n, from, most, to)
		if most >= 8 && to <= from-90 {
			crept++
		}
	}
	if crept < 2 {
		t.Errorf("the towers crept on %d of 3 maps", crept)
	}
}

// An expander has more extractors and a smaller army than others after six minutes, on three maps taken together.
func TestExpanderGoesForMetal(t *testing.T) {
	t.Parallel()
	look := func(s Style) (spots int, metal float64) {
		for _, seed := range []uint64{4, 5, 7} {
			w, d, p := both(s, seed)
			until(w, d, 6*1200)
			for i := range p.army {
				metal += defs.Get(p.army[i].def).Cost.Metal
			}
			spots += p.extractors()
		}
		return spots, metal
	}
	es, em := look(Expander)
	bs, bm := look(Balanced)
	t.Logf("%d extractors and an army of %.0f, balanced ones have %d and %.0f", es, em, bs, bm)
	if es <= bs || em > bm*3/4 {
		t.Errorf("%d extractors and an army of %.0f, a balanced one has %d and %.0f", es, em, bs, bm)
	}
}

// Nobody of the new ones brings anything near the enemy before the match lets them.
func TestLinesWaitForTheirTime(t *testing.T) {
	t.Parallel()
	w, d, _ := against(Creeper, 9*1200, Absurd)
	until(w, d, 9*1200-20)
	if n, at := have(w, defs.DefenseTurret); n > 0 && at < creepQuiet {
		t.Errorf("a tower stands %.0f from the enemy", at)
	}
}

// While bombers gather, a striker's factories on land go on at half speed, however seldom its
// level looks and whatever second that falls on.
func TestStrikerKeepsAnArmy(t *testing.T) {
	sc := newScene(t)
	for _, looks := range []uint64{20, 160, 200} {
		p := New(2, sc.td).Playing([]uint8{0, uint8(Striker)}, nil)
		p.mine[defs.AirFactory] = 1
		p.metal = protocol.Resource{Stored: 0, Capacity: 1000}
		n := 0
		for p.tick = strikerFrom + 20; p.tick < strikerFrom+2400; p.tick += looks {
			if id, ok := p.strikerPick(defs.BotFactory, nil); id == "" && !ok {
				n++
			}
		}
		if want := 2400 / int(max(looks, strikerRest*ThinkEvery)); n < want-1 || n > want+1 {
			t.Errorf("looking every %d ticks: %d turns in two minutes, want about %d", looks, n, want)
		}
	}
}

// The army doesn't wait at a gun that is gone.
func TestCampNeedsItsGun(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Artillery)}, nil)
	at := sc.at(200, 0)
	p.base, p.gunFront, p.gunLine = sc.at(0, 0).Norm(), at.Norm(), true
	if _, ok := p.camp(); ok {
		t.Error("a camp without a gun")
	}
	p.structs = []structure{{id: 9, owner: 2, def: defs.Artillery, dir: at.Norm(), built: 1}}
	if _, ok := p.camp(); !ok {
		t.Error("no camp at the gun")
	}
}
