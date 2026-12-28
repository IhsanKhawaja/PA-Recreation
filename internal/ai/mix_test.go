package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Bot factories open with Scrappers and Lobbers in turn, then make mostly
// Lobbers; what other factories make is untouched. Extra factories come in
// pairs, one for bots and one for vehicles (AI-6).
func TestAIArmyMix(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	bots := []protocol.DefID{defs.BotRaider, defs.BotHeavy}
	count := func(from, to int) (raiders int) {
		for p.produced = from; p.produced < to; p.produced++ {
			if p.pick(bots) == defs.BotRaider {
				raiders++
			}
			if got := p.pick([]protocol.DefID{defs.VehicleTank}); got != defs.VehicleTank {
				t.Fatalf("a vehicle factory makes %q", got)
			}
		}
		return raiders
	}
	if n := count(0, earlyUnits); n != earlyUnits/2 {
		t.Errorf("%d Scrappers among the first %d units of a bot factory, want half", n, earlyUnits)
	}
	if n := count(earlyUnits, earlyUnits+60); n != 60/scrapperEvery {
		t.Errorf("%d Scrappers among 60 later ones, want %d", n, 60/scrapperEvery)
	}
	sc.add(2, 6, defs.BotFactory, sc.at(60, 1), 0)
	sc.add(2, 7, defs.VehicleFactory, sc.at(60, 2), 0)
	sc.add(2, 8, defs.VehicleFactory, sc.at(60, 3), 0)
	p.Think(sc.snap(0))
	if got := p.nextFactory(); got != defs.BotFactory {
		t.Errorf("1 bot and 2 vehicle factories: next is %q", got)
	}
	sc.add(2, 9, defs.BotFactory, sc.at(60, 4), 0)
	p.Think(sc.snap(20))
	if got := p.nextFactory(); got != defs.VehicleFactory {
		t.Errorf("2 of each: next is %q", got)
	}
}
