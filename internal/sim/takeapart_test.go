package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A builder takes apart an own building and an enemy's tank: half of what they
// cost comes back, less when they are damaged, and nothing is left behind.
func TestTakeApart(t *testing.T) {
	for _, c := range []struct {
		def    protocol.DefID
		owner  protocol.PlayerID
		health float64
	}{{defs.EnergyPlant, 1, 1}, {defs.VehicleTank, 2, 1}, {defs.VehicleTank, 1, 0.5}, {defs.VehicleFabricator, 2, 1}} {
		w, fab, base := wreckWorld(t)
		u := spawn(t, w, c.def, c.owner, at(w, base, 90, 0))
		peace := *u.Def // it doesn't shoot the builder
		peace.Weapon = defs.Weapon{}
		u.Def = &peace
		see(w)
		u.Health = u.Def.MaxHealth * c.health
		want := u.Def.Cost.Metal / 2 * c.health
		p := &w.Players[0]
		p.Metal.Stored = 0
		reclaim(w, fab, u.ID, mathx.Vec3{}, 0)
		got, sawIt := 0.0, false
		for range 200 * TickRate {
			before := u.Health
			w.Step(nil)
			got += p.reclaimed * TickDT
			if u.Health < before && u.Health > 0 {
				sawIt = sawIt || fab.reclaiming == u.ID
			}
			if w.Unit(u.ID) == nil {
				break
			}
		}
		if w.Unit(u.ID) != nil || !sawIt {
			t.Fatalf("%s of player %d still stands with %.0f health", c.def, c.owner, u.Health)
		}
		if math.Abs(got-want) > 0.1 {
			t.Errorf("%s: %.2f metal, want %.2f", c.def, got, want)
		}
		if w.Wreck(u.ID) != nil {
			t.Error("it left a wreck as well")
		}
		w.Step(nil)
		if len(fab.Orders) != 0 {
			t.Errorf("the builder goes on: %+v", fab.Orders)
		}
		if kills := p.Kills; kills != int(c.owner)-1 {
			t.Errorf("%d kills for one of player %d", kills, c.owner)
		}
	}
}

// Commanders, aircraft, an ally's things and the builder itself stay whole, and a
// circle leaves everything that stands alone.
func TestNotTakenApart(t *testing.T) {
	w, fab, base := wreckWorld(t)
	w.Players[1].Team, w.Players[0].Team = 0, 0
	plane := spawn(t, w, defs.AirFighter, 2, at(w, base, 0, 20))
	plant := spawn(t, w, defs.EnergyPlant, 1, at(w, base, 30, 0))
	com := w.Unit(w.Players[1].Commander)
	if com != nil {
		com.Pos = at(w, base, 40, 40)
		see(w)
	}
	for _, id := range []protocol.EntityID{plane.ID, fab.ID, w.Players[1].Commander} {
		if id == 0 {
			continue
		}
		if reclaim(w, fab, id, mathx.Vec3{}, 0); len(fab.Orders) != 0 {
			t.Errorf("it goes for %s", w.Unit(id).Def.ID)
		}
	}
	reclaim(w, fab, 0, base, 60)
	for range 5 * TickRate {
		w.Step(nil)
	}
	if plant.Health < plant.Def.MaxHealth {
		t.Error("a circle takes down the own base")
	}
}

// An enemy's tank under fire from nobody but builders dies faster with more of
// them, one that drives off is followed, and what blows up doesn't.
func TestTakeApartOnTheMove(t *testing.T) {
	w, fab, base := wreckWorld(t)
	u := spawn(t, w, defs.VehicleTank, 1, at(w, base, 50, 0))
	see(w)
	reclaim(w, fab, u.ID, mathx.Vec3{}, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: at(w, base, 160, 0)}})
	if !stepUntil(w, 90*TickRate, func() bool { return w.Unit(u.ID) == nil }) {
		t.Fatalf("it got away, with %.0f of %.0f health", u.Health, u.Def.MaxHealth)
	}
	bomb := spawn(t, w, defs.EnergyPlant, 1, at(w, fabAt(w, fab), 20, 0))
	bomb.Def = blastingDef(bomb.Def)
	reclaim(w, fab, bomb.ID, mathx.Vec3{}, 0)
	if !stepUntil(w, 90*TickRate, func() bool { return w.Unit(bomb.ID) == nil }) {
		t.Fatal("it still stands")
	}
	if len(w.waves) != 0 || fab.Health < fab.Def.MaxHealth {
		t.Error("taken apart it blew up")
	}
}

func fabAt(w *World, u *Unit) mathx.Vec3 { return u.Pos }

// blastingDef is d with a bang when it dies.
func blastingDef(d *defs.Def) *defs.Def {
	c := *d
	c.Blast = defs.Get(defs.Commander).Blast
	return &c
}

// With the metal storage full a building comes down all the same, as fast as ever: a
// player whose metal is full, which it is most of the first minutes, clicked and nothing
// happened. A wreck still waits for room.
func TestTakeApartWithFullStorage(t *testing.T) {
	w, fab, base := wreckWorld(t)
	u := spawn(t, w, defs.EnergyPlant, 1, at(w, base, 40, 0))
	see(w)
	p := &w.Players[0]
	p.Metal.Stored = p.Metal.Capacity
	reclaim(w, fab, u.ID, mathx.Vec3{}, 0)
	secs := u.Def.Cost.Metal/2/fab.Def.BuildRate + 5 // and the way there
	for range int(secs * TickRate) {
		w.Step(nil)
		if p.Metal.Stored > p.Metal.Capacity {
			t.Fatalf("%.1f metal in a storage of %.1f", p.Metal.Stored, p.Metal.Capacity)
		}
	}
	if w.Unit(u.ID) != nil {
		t.Errorf("it still stands with %.0f health", u.Health)
	}
}
