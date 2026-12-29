package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A carrier sends twenty drones, half a second apart, out of its owner's metal.
// They hurt what it saw, and are gone when their time is up.
func TestCarrier(t *testing.T) {
	w, sea := highSeas(t)
	c := spawn(t, w, defs.NavalCarrier, 1, sea)
	foe := spawn(t, w, defs.NavalBattleship, 2, at(w, sea, 200, 0))
	foe.Health = 1e6
	drones := func() (n int) {
		for _, u := range w.Units {
			if u.Def.ID == defs.Drone {
				n++
			}
		}
		return n
	}
	most := 0
	for i := range 14 * TickRate {
		w.Player(1).Metal.Stored = 1000
		w.Step(nil)
		foe.Health, c.Health = 1e6, 1e6
		if i == 2*TickRate {
			if n := drones(); n < 3 || n > 5 {
				t.Errorf("%d drones after two seconds", n)
			}
		}
		most = max(most, drones())
	}
	if most < 15 || most > 20 {
		t.Errorf("%d drones out at most in the first burst", most)
	}
	before := w.Player(1).Lost
	c.fire = protocol.HoldFire
	for _, u := range w.Units {
		if u.Def.ID == defs.Drone {
			u.Health = 1e6 // so that nobody shoots them down
		}
	}
	for range 31 * TickRate {
		w.Step(nil)
		c.Health, foe.Health = 1e6, 1e6
	}
	if n := drones(); n != 0 {
		t.Errorf("%d drones left after their time", n)
	}
	if w.Player(1).Lost != before {
		t.Error("a drone whose time is up counts as a loss")
	}
}

func TestDronesHurt(t *testing.T) {
	w, sea := highSeas(t)
	spawn(t, w, defs.NavalCarrier, 1, sea)
	foe := spawn(t, w, defs.NavalFabricator, 2, at(w, sea, 180, 0))
	for range 14 * TickRate {
		w.Player(1).Metal.Stored = 1000
		w.Step(nil)
	}
	if u := w.Unit(foe.ID); u != nil && u.Health >= u.Def.MaxHealth {
		t.Error("the drones did nothing to an unarmed ship")
	}
}

// Without metal it launches nothing.
func TestCarrierNeedsMetal(t *testing.T) {
	w, sea := highSeas(t)
	spawn(t, w, defs.NavalCarrier, 1, sea)
	spawn(t, w, defs.NavalFabricator, 2, at(w, sea, 180, 0))
	for range 5 * TickRate {
		w.Player(1).Metal.Stored = 0
		w.Step(nil)
	}
	for _, u := range w.Units {
		if u.Def.ID == defs.Drone {
			t.Fatal("a drone for nothing")
		}
	}
}
