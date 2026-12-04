package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// E1: the AI wants another energy plant while its energy income (counting
// plants under construction or ordered) is below energyRatio x its metal
// income, or when energy storage runs dry with demand above income and no
// plant is coming. Otherwise it doesn't.
func TestAIWantsEnergy(t *testing.T) {
	plant := defs.Get(defs.EnergyPlant).Production.Energy
	cases := []struct {
		name     string
		metalInc float64
		energy   protocol.Resource
		soon     float64 // unfinished plants' income
		reserved int     // plants ordered but not placed
		want     bool
	}{
		{"income keeps up", 10, protocol.Resource{Income: energyRatio*10 + 1, Stored: 1000, Capacity: 1000}, 0, 0, false},
		{"income behind metal", 10, protocol.Resource{Income: energyRatio*10 - 1, Stored: 1000, Capacity: 1000}, 0, 0, true},
		{"plant under construction covers it", 10, protocol.Resource{Income: energyRatio*10 - 1, Stored: 1000, Capacity: 1000}, plant, 0, false},
		{"plant ordered covers it", 10, protocol.Resource{Income: energyRatio*10 - 1, Stored: 1000, Capacity: 1000}, 0, 1, false},
		{"stalled", 1, protocol.Resource{Income: 20, Demand: 40, Stored: 0, Capacity: 1000}, 0, 0, true},
		{"stalled, plant coming", 1, protocol.Resource{Income: 20, Demand: 40, Stored: 0, Capacity: 1000}, plant, 0, false},
		{"storage low but demand covered", 0.5, protocol.Resource{Income: 40, Demand: 30, Stored: 0, Capacity: 1000}, 0, 0, false},
	}
	for _, c := range cases {
		sc := newScene(t)
		p := New(2, sc.td)
		p.metal = protocol.Resource{Income: c.metalInc}
		p.enrg = c.energy
		p.enrgSoon = c.soon
		for range c.reserved {
			p.reserved = append(p.reserved, reservation{def: defs.EnergyPlant, dir: sc.at(50, 0)})
		}
		if got := p.wantEnergy(); got != c.want {
			t.Errorf("%s: wantEnergy() = %v, want %v", c.name, got, c.want)
		}
	}
}

// E1: observe counts the energy income of the AI's unfinished structures
// (and only its own), so a plant under construction stops more plants.
func TestAIObserveCountsUnfinishedPlants(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.EnergyPlant, sc.at(50, 0), 0)
	sc.unit(5).Built = 0.4
	sc.add(2, 6, defs.EnergyPlant, sc.at(50, 1), 0) // finished: in Income already
	sc.add(1, 7, defs.EnergyPlant, sc.at(900, 0), 0)
	sc.unit(7).Built = 0.4 // the enemy's
	p.observe(sc.snap(0))
	if want := defs.Get(defs.EnergyPlant).Production.Energy; p.enrgSoon != want {
		t.Fatalf("enrgSoon = %v, want %v", p.enrgSoon, want)
	}
}
