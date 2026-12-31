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
	fights := func(factory protocol.DefID) (out []protocol.DefID) {
		for _, id := range defs.Get(factory).Builds {
			if canHit(id, protocol.LayerLand) && !defs.Get(id).Weapon.SelfDestruct {
				out = append(out, id)
			}
		}
		return out
	}
	bots, vehicles := fights(defs.BotFactory), fights(defs.VehicleFactory)
	close, made := 0, map[protocol.DefID]int{}
	count := func(from, to int) (raiders int) {
		for p.produced = from; p.produced < to; p.produced++ {
			b, v := p.pick(defs.BotFactory, bots), p.pick(defs.VehicleFactory, vehicles)
			if b == defs.BotRaider {
				raiders++
			}
			if fightsClose(b) {
				close++
			}
			made[b]++
			made[v]++
		}
		return raiders
	}
	if n := count(0, earlyUnits); n < earlyUnits/3 || n > earlyUnits/2 {
		t.Errorf("%d Scrappers among the first %d units of a bot factory, want nearly half", n, earlyUnits)
	}
	close = 0
	if n := count(earlyUnits, earlyUnits+60); n < 60/scrapperEvery/2 || n > 60/scrapperEvery {
		t.Errorf("%d Scrappers among 60 later ones, want about %d", n, 60/scrapperEvery)
	}
	if close != 60/closeEvery {
		t.Errorf("%d bots that fight up close among 60, want %d", close, 60/closeEvery)
	}
	for _, id := range append(bots, vehicles...) {
		if made[id] == 0 {
			t.Errorf("no %s", id)
		}
	}
	if made[defs.BotHeavy] < made[defs.BotTesla]*3 || made[defs.VehicleTank] < made[defs.VehicleInferno]*2 {
		t.Errorf("the mix is %v", made)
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
