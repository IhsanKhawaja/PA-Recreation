package ai

import (
	"fmt"
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// BenchmarkThink is one decision of an AI with n combat units on the march
// or at home, facing n enemy units it can see and 60 structures on each side
// (the game is meant for hordes of 500 to 1,000 units). An AI thinks once a
// second, inside one tick.
func BenchmarkThink(b *testing.B) {
	for _, n := range []int{100, 500, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			sc := newScene(b)
			far := math.Pi * sc.td.Radius
			kinds := []protocol.DefID{defs.BotRaider, defs.BotHeavy, defs.VehicleTank, defs.AirBomber}
			for i := range 60 {
				a := float64(i) * 0.7
				d := 60 + 4*float64(i)
				def := []protocol.DefID{defs.MetalExtractor, defs.EnergyPlant, defs.VehicleFactory, defs.DefenseTurret}[i%4]
				sc.add(2, protocol.EntityID(100+i), def, sc.at(d, a), 0)
				sc.add(1, protocol.EntityID(200+i), def, sc.at(far-d, a), 0)
			}
			for i := range n {
				a := float64(i) * 0.37
				sc.add(2, protocol.EntityID(1000+i), kinds[i%4], sc.at(100+float64(i%700), a), i%2)
				sc.add(1, protocol.EntityID(10000+i), kinds[i%4], sc.at(700+float64(i%800), a+0.1), 1)
			}
			p := New(2, sc.td)
			s := sc.snap(0)
			p.Think(s)
			b.ReportAllocs()
			// Every other decision half of the enemy's units are out of view
			// (remembered), which is the expensive case for the memory.
			hidden := s
			hidden.Units = nil
			for _, u := range s.Units {
				if u.Owner != 1 || u.ID < 10000 || u.ID%2 == 0 {
					hidden.Units = append(hidden.Units, u)
				}
			}
			views := []protocol.Snapshot{s, hidden}
			i := 0
			for b.Loop() {
				i++
				v := views[i%2]
				v.Tick = uint64(i * ThinkEvery)
				p.Think(v)
			}
		})
	}
}
