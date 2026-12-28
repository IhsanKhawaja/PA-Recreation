package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The number of land factories follows what the AI has to spend: maxFactories
// for a normal economy, more for a large income or a stockpile.
func TestAIFactoryCap(t *testing.T) {
	for _, c := range []struct {
		income, stored, capacity float64
		want                     int
	}{
		{80, 1500, 1500, maxFactories},
		{120, 1500, 1500, maxFactories},
		{180, 1500, 1500, maxFactories + 4},
		{20, 20000, 1500, maxFactories + 3}, // Full storage in the skirmish setup
		{120, 1500, 21500, maxFactories},    // a Metal Storage alone changes nothing
	} {
		p := &Player{metal: protocol.Resource{Income: c.income, Stored: c.stored, Capacity: c.capacity}}
		if got := p.factoryCap(); got != c.want {
			t.Errorf("income %v, %v of %v stored: %d factories, want %d", c.income, c.stored, c.capacity, got, c.want)
		}
	}
}

// A Metal Storage goes up when metal is about to go to waste, once, and it
// doesn't move the point where metal counts as piling up.
func TestAIBuildsMetalStorage(t *testing.T) {
	w := sim.New(sim.DefaultConfig())
	td, _ := w.Terrain(1)
	d := NewDriver(w, New(2, td))
	c := w.Unit(w.Players[1].Commander)
	up := c.Pos.Norm()
	for i := range maxFactories { // idle factories would spend the metal, so these stay unfinished
		a := float64(i)
		dir := up.AnyPerp().Scale(mathx.Cos(a)).Add(up.Cross(up.AnyPerp()).Scale(mathx.Sin(a)))
		f := w.SpawnUnit(defs.Get(defs.VehicleFactory), 2, 1, c.Pos.Add(dir.Scale(200)))
		f.Built = 0.5
	}
	built := 0
	for range 15 * 60 * 20 {
		w.Players[1].Metal.Stored = w.Players[1].Metal.Capacity
		w.Players[1].Energy.Stored = w.Players[1].Energy.Capacity
		w.Players[1].Metal.Demand = 0
		d.Step(nil)
	}
	for _, u := range w.Units {
		if u.Owner == 2 && u.Def.ID == defs.MetalStorage {
			built++
		}
	}
	if built != maxStorage {
		t.Fatalf("%d metal storages after 15 minutes at full storage, want %d", built, maxStorage)
	}
	p := &Player{metal: protocol.Resource{Stored: 1000, Capacity: w.Players[1].Metal.Capacity}}
	if !p.floating() {
		t.Errorf("1000 metal of %v doesn't count as piling up any more", p.metal.Capacity)
	}
}

// An AI with a normal economy breaks a ring of 16 Laser Towers around the
// enemy commander (AI-3): its Lobbers outrange them.
func TestAIBreaksAFort(t *testing.T) {
	w := sim.New(sim.DefaultConfig())
	td, _ := w.Terrain(1)
	d := NewDriver(w, New(2, td))
	at := w.Unit(w.Players[0].Commander).Pos
	e1 := at.Norm().AnyPerp()
	e2 := at.Norm().Cross(e1)
	for i := range 16 {
		a := float64(i) * 2 * 3.14159 / 16
		w.SpawnUnit(defs.Get(defs.DefenseTurret), 1, 1, at.Add(e1.Scale(90*mathx.Cos(a))).Add(e2.Scale(90*mathx.Sin(a))))
	}
	for range 15 * 60 * 20 {
		if over, _, _ := w.GameOver(); over {
			break
		}
		d.Step(nil)
	}
	over, winner, tick := w.GameOver()
	if !over || winner != 2 {
		t.Fatalf("the fort stands after 15 minutes (over %v, winner %d)", over, winner)
	}
	t.Logf("the fort fell after %.1f min, %d units lost", float64(tick)/1200, w.Players[1].Lost)
}
