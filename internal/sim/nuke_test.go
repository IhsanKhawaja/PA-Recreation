package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func launch(w *World, u *Unit, at mathx.Vec3) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: at}})
}

// A launcher makes its missile, keeps it, and makes no second one until that
// has been fired.
func TestSiloMakesOneMissile(t *testing.T) {
	w, base := flatWorld()
	silo := spawn(t, w, defs.NukeLauncher, 1, base)
	n := len(w.Units)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{silo.ID}, Def: defs.NukeMissile, Count: 2}})
	launch(w, silo, at(w, base, 300, 0))
	if len(w.Projectiles) != 0 || len(silo.Orders) != 0 {
		t.Fatal("it fired a missile it didn't have")
	}
	spent := 0.0
	for range 360 * TickRate { // 30,000 metal at 90 a second: 333 s
		w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 1500, 45000
		w.Step(nil)
		spent += w.Players[0].Metal.Demand * TickDT
	}
	if silo.Ammo != 1 || len(silo.Queue) != 1 || silo.build.progress != 0 || len(w.Units) != n {
		t.Fatalf("%d missiles, %d queued at %.2f, %d units more", silo.Ammo, len(silo.Queue), silo.build.progress, len(w.Units)-n)
	}
	if spent < 29000 || spent > 31000 {
		t.Errorf("it took %.0f metal", spent)
	}
	launch(w, silo, at(w, base, 300, 0))
	for range 10 {
		w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 1500, 45000
		w.Step(nil)
	}
	if silo.Ammo != 0 || len(w.Projectiles) != 1 || silo.build.progress == 0 {
		t.Errorf("after the launch: %d missiles, %d in the air, next one at %.3f", silo.Ammo, len(w.Projectiles), silo.build.progress)
	}
}

// A nuke reaches the far side of the planet, flies over everything on the way,
// and destroys whatever is near where it lands, friends too.
func TestNukeLands(t *testing.T) {
	for _, dist := range []float64{300, 1000, 1570} {
		w, base := flatWorld()
		silo := spawn(t, w, defs.NukeLauncher, 1, base)
		silo.Ammo = 1
		wall := spawn(t, w, defs.VehicleTank, 2, at(w, base, 40, 0))
		foe := spawn(t, w, defs.AdvBotFactory, 2, at(w, base, dist+100, 0))
		friend := spawn(t, w, defs.VehicleTank, 1, at(w, base, dist, 60))
		far := spawn(t, w, defs.VehicleTank, 2, at(w, base, dist-200, 0))
		launch(w, silo, at(w, base, dist, 0))
		if len(w.Projectiles) != 1 {
			t.Fatal("no launch")
		}
		high := 0.0
		ticks := 0
		for ; len(w.Projectiles) > 0 && ticks < 60*TickRate; ticks++ {
			high = max(high, w.Projectiles[0].Pos.Len()-base.Len()*w.Body(1).Radius)
			w.Step(nil)
		}
		if s := float64(ticks) * TickDT; s < dist/75-2 || s > dist/75+4 {
			t.Errorf("%.0f away: it flew %.1f s", dist, s)
		}
		w.Step(nil)
		if !gone(w, foe)() || !gone(w, friend)() {
			t.Errorf("%.0f away: something survived", dist)
		}
		if gone(w, far)() || gone(w, wall)() || high < 50 {
			t.Errorf("%.0f away: hit what it shouldn't, or flew low (%.0f)", dist, high)
		}
	}
}

// A battery shoots an enemy nuke down before it lands, one missile each, and
// leaves its owner's alone. Everybody sees a nuke, even over ground they don't.
func TestInterceptor(t *testing.T) {
	for _, c := range []struct {
		name  string
		owner protocol.PlayerID
		ammo  int
		dist  float64 // battery to target
		stops bool
	}{
		{"ready", 2, 3, 100, true},
		{"empty", 2, 0, 100, false},
		{"too far", 2, 3, 500, false},
		{"own", 1, 3, 100, false},
	} {
		w, base := flatWorld()
		silo := spawn(t, w, defs.NukeLauncher, 1, base)
		silo.Ammo = 1
		foe := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 900, 0))
		bat := spawn(t, w, defs.AntiNuke, c.owner, at(w, base, 900+c.dist, 40))
		bat.Ammo = c.ammo
		launch(w, silo, foe.Pos)
		if got := len(w.SnapshotFor(2).Projectiles); got != 1 {
			t.Errorf("%s: the enemy sees %d missiles", c.name, got)
		}
		met := false
		for i := 0; len(w.Projectiles) > 0 && i < 60*TickRate; i++ {
			if len(w.Projectiles) == 2 {
				a, b := &w.Projectiles[0], &w.Projectiles[1]
				if a.Doom == 1 {
					met = a.Pos.Sub(b.Aim).Len() < 10 && b.Life <= 2
				}
			}
			w.Step(nil)
		}
		w.Step(nil)
		if gone(w, foe)() == c.stops || met != c.stops {
			t.Errorf("%s: target gone %v, met in the air %v", c.name, gone(w, foe)(), met)
		}
		if want := c.ammo - map[bool]int{true: 1}[c.stops]; w.Unit(bat.ID) != nil && bat.Ammo != want {
			t.Errorf("%s: %d interceptors left, want %d", c.name, bat.Ammo, want)
		}
	}
}

// Sent at an aircraft, it goes off on the ground below.
func TestNukeAtAircraft(t *testing.T) {
	w, base := flatWorld()
	silo := spawn(t, w, defs.NukeLauncher, 1, base)
	silo.Ammo = 1
	foe := spawn(t, w, defs.AirGunship, 2, at(w, base, 300, 0))
	foe.Alt = 60
	spawn(t, w, defs.AirScout, 1, at(w, base, 330, 0)) // to see it with
	for range 20 {
		w.Step(nil)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdSpecial, Units: []protocol.EntityID{silo.ID}, Body: 1, Target: foe.ID}})
	if len(w.Projectiles) != 1 {
		t.Fatal("no launch")
	}
	if h, g := w.Projectiles[0].Aim.Len(), w.groundAt(1, foe.Pos).Len(); h-g > 1 || h-g < -1 {
		t.Errorf("aimed %.0f above the ground", h-g)
	}
}
