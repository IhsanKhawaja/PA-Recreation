package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Left alone, a Nuker has a missile in the air and a Titan its titan long before anybody else
// would, but no missile flies before there was time to find the silo.
func TestRacersGetThere(t *testing.T) {
	t.Parallel()
	const late = 18 * 1200
	for _, style := range []Style{Nuker, Titan, Balanced} {
		w, d, _ := against(style, 0, 1)
		var silo, flew, titan, came uint64
		for w.Tick() < late && flew == 0 && titan == 0 && w.Unit(w.Players[0].Commander) != nil {
			d.Step(nil)
			if w.Tick()%20 != 0 {
				continue
			}
			if came == 0 && besieged(w) > 2 {
				came = w.Tick()
			}
			for _, q := range w.Projectiles {
				if q.Special && q.From.ID == defs.NukeLauncher {
					flew = w.Tick()
				}
			}
			for _, u := range w.Units {
				if u.Def.ID == defs.NukeLauncher && silo == 0 {
					silo = w.Tick()
				}
				if titanDef(u.Def.ID) {
					titan = w.Tick()
				}
			}
		}
		at := func(tick uint64) float64 { return float64(tick) / 1200 }
		t.Logf("style %d: silo begun %.1f, missile %.1f, titan %.1f, came %.1f", style, at(silo), at(flew), at(titan), at(came))
		switch style {
		case Nuker:
			if flew == 0 || flew < styles[Nuker].race.launchFrom || flew < silo+2*1200 || came != 0 {
				t.Error("the Nuker's missile comes too early or not at all, or its army didn't wait for it")
			}
		case Titan:
			if titan == 0 || came != 0 {
				t.Error("the Titan has no titan, or its army didn't wait for it")
			}
		default:
			if flew != 0 || titan != 0 {
				t.Error("everybody is as fast as those who race for it")
			}
		}
	}
}

// A racer's army stays at home until a missile has flown or a titan stands beside it, and
// then all of it leaves. An easy one has nothing to race for and comes as usual.
func TestRacersLeaveBehindTheirPrize(t *testing.T) {
	for _, c := range []struct {
		name  string
		style Style
		easy  bool
		titan bool
		flown bool
		goes  bool
	}{
		{"nuker, waiting", Nuker, false, false, false, false},
		{"nuker, behind its missile", Nuker, false, false, true, true},
		{"titan, waiting", Titan, false, false, false, false},
		{"titan, with it", Titan, false, true, false, true},
		{"easy titan", Titan, true, false, false, true},
	} {
		sc := newScene(t)
		p := New(2, sc.td).Playing([]uint8{0, uint8(c.style)}, nil)
		if c.easy {
			p.ForIncomes([]float64{1, 0.5})
		}
		for i := range 60 {
			sc.add(2, 100+protocol.EntityID(i), defs.VehicleTank, sc.at(20+float64(i%5)*8, float64(i)), 0)
		}
		if c.titan {
			sc.add(2, 300, defs.BotTitan, sc.at(60, 1), 0)
		}
		if c.flown {
			p.flownAt = 16000 - 100
		}
		p.Think(sc.snap(15980))
		if c.flown {
			p.flownAt = 15990
		}
		p.Think(sc.snap(16000))
		if goes := p.waves > 0; goes != c.goes {
			t.Errorf("%s: %d waves", c.name, p.waves)
		}
	}
}

// An easy racer keeps to the rules of the easy ones.
func TestEasyRacerHasNoRaceYet(t *testing.T) {
	p := (&Player{id: 2}).ForIncomes([]float64{1, 0.5}).Playing([]uint8{0, uint8(Nuker)}, nil)
	if p.tick = easyLate - 1; p.racing() != nil {
		t.Error("it races before its time")
	}
	if p.tick = easyLate; p.racing() == nil {
		t.Error("it never races")
	}
}

// A Nuker whose missile finds nothing that a battery doesn't cover builds a titan.
func TestNukerStuckBuildsATitan(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td).Playing([]uint8{0, uint8(Nuker)}, nil)
	sc.add(2, 80, defs.NukeLauncher, sc.at(80, 0), 0)
	p.Think(sc.snap(0))
	if got := nukerPrize(p); got != "" {
		t.Errorf("wants %s beside its silo", got)
	}
	p.readyAt, p.tick = 13*1200, 13*1200+nukerStuck
	if got := nukerPrize(p); got != anyTitan {
		t.Errorf("with a missile that nobody can use it wants %q", got)
	}
}
