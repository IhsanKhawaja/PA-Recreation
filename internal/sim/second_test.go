package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func seconds(w *World) (n int) {
	for _, p := range w.Projectiles {
		if p.Second {
			n++
		}
	}
	return n
}

// The commander shoots at aircraft by itself while its gun is on something else
// and its orders go on, and at nothing but aircraft (second.go).
func TestCommanderAntiAir(t *testing.T) {
	w, base := flatWorld()
	cmd := spawn(t, w, defs.Commander, 1, base)
	for range 2 * TickRate {
		w.Step(nil)
	}
	tank := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 60, 0))
	tank.Health = 1e6
	for range 2 * TickRate {
		w.Step(nil)
		if seconds(w) > 0 {
			t.Fatal("anti-air missiles at a building")
		}
	}
	plane := spawn(t, w, defs.AirScout, 2, at(w, base, -140, 0)) // behind its back
	plane.Health = 1e6
	if !inRange(cmd, tank) || inRange(cmd, plane) {
		t.Fatal("setup: the gun should reach the building and not the plane")
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{cmd.ID}, Body: 1, Pos: at(w, base, 0, 30).Scale(505)}})
	from, shots, main := cmd.Pos, 0, 0
	last := w.nextProjID
	for range 3 * TickRate {
		w.Step(nil)
		for _, p := range w.Projectiles {
			if p.ID > last && p.Owner == 1 {
				if last = p.ID; p.Second {
					shots++
				} else {
					main++
				}
			}
		}
	}
	if shots < 5 || shots > 7 || main < 5 || main > 7 { // two a second, each
		t.Errorf("%d missiles and %d shells in 3 seconds, want 6 of each", shots, main)
	}
	if hurt := 1e6 - plane.Health; hurt < 800 || hurt > 1200 {
		t.Errorf("the plane took %.0f, want about 1,000", hurt)
	}
	if cmd.Pos.Sub(from).Len() < 15 {
		t.Error("it stopped walking to shoot")
	}
}

// One bomber gets nowhere near a commander, in range or not of its gun.
func TestCommanderStopsBomber(t *testing.T) {
	w, base := flatWorld()
	cmd := spawn(t, w, defs.Commander, 1, base)
	bomber := spawn(t, w, defs.AirBomber, 2, at(w, base, 300, 0))
	attack(w, bomber, cmd, false)
	if !stepUntil(w, 10*TickRate, gone(w, bomber)) {
		t.Fatal("the bomber is still flying")
	}
	if cmd.Health < cmd.Def.MaxHealth {
		t.Errorf("it dropped something first: %.0f health", cmd.Health)
	}
	for range TickRate {
		w.Step(nil)
	}
	if g := cmd.combat.second; g.target != 0 {
		t.Errorf("still aimed at unit %d, which is gone", g.target)
	}
}

// Scouts circling a commander don't draw its missiles away from bombers.
func TestCommanderAntiAirPicksBombers(t *testing.T) {
	w, base := flatWorld()
	cmd := spawn(t, w, defs.Commander, 1, base)
	scout := spawn(t, w, defs.AirScout, 2, at(w, base, 40, 0))
	scout.Health = 1e6
	if !stepUntil(w, 5*TickRate, func() bool { return cmd.combat.second.target == scout.ID }) {
		t.Fatal("it left the scout alone")
	}
	bomber := spawn(t, w, defs.AirBomber, 2, at(w, base, 120, 0))
	bomber.Health = 1e6
	attack(w, bomber, cmd, false)
	if !stepUntil(w, ScanInterval+1, func() bool { return cmd.combat.second.target == bomber.ID }) {
		t.Fatal("it kept shooting at the scout")
	}
	for range 2 * TickRate {
		if w.Step(nil); cmd.combat.second.target == scout.ID && canHit(cmd, &cmd.Def.Second, bomber) && reaches(cmd, &cmd.Def.Second, bomber) {
			t.Fatal("it went back to the scout")
		}
	}
}
