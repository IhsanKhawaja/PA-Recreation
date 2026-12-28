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
		energy                   float64
		want                     int
	}{
		{80, 1500, 1500, 5000, maxFactories},
		{90, 1500, 1500, 5000, maxFactories},
		{150, 1500, 1500, 5000, maxFactories + 4},
		{20, 20000, 1500, 5000, maxFactories + 5}, // Full storage in the skirmish setup
		{20, 20000, 1500, 0, maxFactories},        // no energy to run more
		{90, 1500, 21500, 5000, maxFactories},     // a Metal Storage alone changes nothing
	} {
		p := &Player{metal: protocol.Resource{Income: c.income, Stored: c.stored, Capacity: c.capacity},
			enrg: protocol.Resource{Income: 1000, Demand: 2000, Stored: c.energy, Capacity: 5000},
			mine: map[protocol.DefID]int{defs.VehicleFactory: maxFactories}}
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
