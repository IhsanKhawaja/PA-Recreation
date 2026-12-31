package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// against is a match of a computer player of a style against somebody who does nothing.
func against(style Style, firstAttack uint64, level Level) (*sim.World, *Driver, *Player) {
	return againstOn(3, style, firstAttack, level)
}

// againstOn is against on another map.
func againstOn(seed uint64, style Style, firstAttack uint64, level Level) (*sim.World, *Driver, *Player) {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Moon, cfg.Sun, cfg.Cliffs = seed, true, true, true
	cfg.Levels, cfg.Styles, cfg.FirstAttacks = []uint8{0, uint8(level)}, []uint8{0, uint8(style)}, []uint64{0, firstAttack}
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	p := New(2, td).At(cfg.Levels).Playing(cfg.Styles, cfg.FirstAttacks)
	return w, NewDriver(w, p), p
}

// besieged counts player 2's units that fight within reach of player 1's commander.
func besieged(w *sim.World) (n int) {
	c := w.Unit(w.Players[0].Commander)
	for _, u := range w.Units {
		if c != nil && u.Owner == 2 && u.Def.Weapon.Range > 0 && u.Def.Speed > 0 && u.Body == c.Body && u.Pos.Sub(c.Pos).Len() < 250 {
			n++
		}
	}
	return n
}

// Nobody attacks before their time, whatever their style, and then they come.
func TestNoAttackBeforeItsTime(t *testing.T) {
	t.Parallel()
	const at = 4 * 1200
	for s := range NumStyles {
		w, d, _ := against(s, at, Absurd)
		came := uint64(0)
		for w.Tick() < 14*1200 && came == 0 {
			d.Step(nil)
			if w.Tick()%20 == 0 && besieged(w) > 0 {
				came = w.Tick()
			}
		}
		if came == 0 || came <= at || came <= styles[s].patience {
			t.Errorf("style %d with 4 minutes of quiet came at %.1f min", s, float64(came)/1200)
		}
	}
}

// The styles show in what stands after four minutes, and in when they come.
func TestStylesDiffer(t *testing.T) {
	t.Parallel()
	type sight struct {
		first     protocol.DefID // building
		air, land int            // factories
		turrets   int
		flying    float64 // share of the army's metal
		came      uint64
	}
	var saw [NumStyles]sight
	for s := range NumStyles {
		w, d, p := against(s, 0, Absurd)
		o := &saw[s]
		for w.Tick() < 5*1200 {
			d.Step(nil)
			for _, u := range w.Units {
				if u.Owner == 2 && u.Def.Kind == protocol.DefStructure && o.first == "" {
					o.first = u.Def.ID
				}
			}
			if o.came == 0 && w.Tick()%20 == 0 && besieged(w) > 2 {
				o.came = w.Tick()
			}
		}
		o.air, o.land = p.count(defs.AirFactory), p.count(defs.BotFactory)+p.count(defs.VehicleFactory)
		o.turrets = p.count(defs.DefenseTurret)
		all := 0.0
		for i := range p.army {
			m := defs.Get(p.army[i].def).Cost.Metal
			if all += m; p.army[i].layer == protocol.LayerAir {
				o.flying += m
			}
		}
		o.flying /= max(all, 1)
		t.Logf("style %d: %+v", s, *o)
	}
	if o := saw[Rusher]; o.first != defs.BotFactory || o.came == 0 || o.came > 3*1200 || saw[Balanced].came != 0 && saw[Balanced].came <= o.came {
		t.Errorf("rusher: %+v, balanced %+v", o, saw[Balanced])
	}
	if o := saw[Builder]; o.came != 0 || o.turrets <= saw[Balanced].turrets {
		t.Errorf("builder: %+v", o)
	}
	if o := saw[Flyer]; o.air < 2 || o.flying < 2*saw[Balanced].flying || o.flying < 0.3 {
		t.Errorf("flyer: %+v", o)
	}
}

// An easy one that has waited and gathered a crowd sends a small group, and the next only
// after a while. Its army doesn't grow beyond its size for the time.
func TestEasyComesInSmallGroups(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).ForIncomes([]float64{1, 0.5}).Playing(nil, []uint64{0, 12000})
	for i := range 60 {
		sc.add(2, 100+protocol.EntityID(i), defs.BotRaider, sc.at(20+float64(i%5)*4, float64(i)), 0)
	}
	if got := army(p.Think(sc.snap(11000))); len(got) != 0 {
		t.Fatalf("attacks before its time: %+v", got)
	}
	metal := func(cmds []protocol.Command) (m float64) {
		for _, c := range army(cmds) {
			for range c.Units {
				m += defs.Get(defs.BotRaider).Cost.Metal
			}
		}
		return m
	}
	first := metal(p.Think(sc.snap(12000)))
	if first < warEasy.waveMost*warEasy.wave || first > warEasy.waveMost+45 {
		t.Errorf("the first group is worth %.0f of %d", first, 60*45)
	}
	if w := p.waves; w != 1 {
		t.Fatal(w, "waves")
	}
	p.Think(sc.snap(12000 + warEasy.waveRest - 20))
	if p.waves != 1 {
		t.Error("the second came without a rest")
	}
	p.Think(sc.snap(12000 + warEasy.waveRest + 20))
	if p.waves != 2 {
		t.Error("the second never came")
	}
	if !p.full() {
		t.Error("room for more in an army of 2,700 metal at 12 minutes")
	}
	if p.skill = skills[Easy]; p.full() {
		t.Error("only the war has such limits")
	}
}

// Whoever has waited does not send everything at once either.
func TestFirstAttackAfterQuietIsNoFlood(t *testing.T) {
	for _, quiet := range []uint64{0, 12000} {
		sc := newScene(t)
		p := New(2, sc.td).Playing(nil, []uint64{0, quiet})
		for i := range 80 {
			sc.add(2, 100+protocol.EntityID(i), defs.BotRaider, sc.at(20+float64(i%5)*4, float64(i)), 0)
		}
		got := army(p.Think(sc.snap(12000)))
		if len(got) != 1 {
			t.Fatal(got)
		}
		n := len(got[0].Units)
		if most := raidersFor(quietMost * firstWaveMetal); quiet > 0 && n > most || quiet == 0 && n != 80 {
			t.Errorf("quiet %d: %d of 80 left at once", quiet, n)
		}
	}
}

// A flyer's bombers leave together for what is guarded least, and stay at home while
// everything they know of is guarded too well.
func TestWingPicksItsTarget(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Flyer)}, nil)
	var ids []protocol.EntityID
	for i := range wingFirst + 3 {
		id := 100 + protocol.EntityID(i)
		ids = append(ids, id)
		sc.add(2, id, defs.AirBomber, sc.at(10, float64(i)*0.3), 0)
	}
	sc.add(1, 50, defs.MetalExtractor, sc.at(150, 0), 0)
	sc.add(1, 51, defs.MetalExtractor, sc.at(150, 2), 0)
	for i := range 6 {
		sc.add(1, 60+protocol.EntityID(i), defs.AATurret, sc.at(150+float64(i), 0.05), 0)
	}
	var sent protocol.Command
	for _, c := range p.Think(sc.snap(100)) {
		if len(c.Units) == len(ids) && c.Kind == protocol.CmdAttack {
			sent = c
		}
	}
	if sent.Target != 51 {
		t.Errorf("the bombers go for %d, want the unguarded extractor 51 (%+v)", sent.Target, sent)
	}
}
