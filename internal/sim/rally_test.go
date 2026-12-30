package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Forty units of a factory each get ground of their own: before it, off the way
// out, or around its rally point. Nobody stands in anybody, and all come to rest.
func TestNewUnitsDontPileUp(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rally bool
		def   *defs.Def
	}{
		{"exit, bots", false, defs.Get(defs.BotRaider)},
		{"exit, tanks", false, defs.Get(defs.VehicleTank)},
		{"rally, tanks", true, defs.Get(defs.VehicleTank)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := New(DefaultConfig())
			allLand(w)
			f := factoryFor(t, w, defs.VehicleFactory)
			b := w.Bodies[0]
			if tc.rally {
				f.Rally = nearDir(w, f.Pos.Norm(), 150).Scale(b.Radius)
			}
			var made []*Unit
			for i := range 40 {
				if !w.spawnFromFactory(f, tc.def) {
					t.Fatalf("no room for unit %d", i)
				}
				made = append(made, w.Units[len(w.Units)-1])
				for range 4 * TickRate {
					w.Step(nil)
				}
			}
			if !stepUntil(w, 40*TickRate, func() bool {
				for _, u := range made {
					if len(u.Orders) > 0 {
						return false
					}
				}
				return true
			}) {
				t.Error("still walking")
			}
			exit := f.Pos.Norm().Scale(b.Radius).Add(f.Forward.Scale(f.Def.Radius + tc.def.Radius + 2))
			for i, u := range made {
				if !tc.rally && surfaceDist(b, u.Pos, exit) < 2*tc.def.Radius {
					t.Errorf("unit %d stands in the exit", i)
				}
				for _, o := range made[:i] {
					if d := surfaceDist(b, u.Pos, o.Pos); d < 1.8*tc.def.Radius {
						t.Errorf("units %d and %d are %.1f apart", o.ID, u.ID, d)
					}
				}
			}
			if tc.rally {
				far := 0.0
				for _, u := range made {
					far = max(far, surfaceDist(b, u.Pos, f.Rally))
				}
				if far > 100 {
					t.Errorf("one waits %.0f from the rally point", far)
				}
			}
		})
	}
}
