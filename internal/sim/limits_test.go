package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// What can still be made with each limit, starting from the commander.
func TestLimits(t *testing.T) {
	for i, l := range defs.Limits {
		cfg := DefaultConfig()
		cfg.Without(cfg.Players, defs.Barred(i))
		w := New(cfg)
		can := map[protocol.DefID]bool{}
		todo := []protocol.DefID{defs.Commander}
		for len(todo) > 0 {
			d := w.techOf(2).get(todo[0])
			for _, id := range d.Builds {
				if !can[id] {
					can[id] = true
					todo = append(todo, id)
				}
			}
			if d.Becomes != "" {
				can[d.Becomes] = true
			}
			todo = todo[1:]
		}
		t.Log(l.Name, len(can), "of", len(defs.All))
		out := func(ids ...protocol.DefID) (gone bool) {
			return !slices.ContainsFunc(ids, func(id protocol.DefID) bool { return can[id] })
		}
		titans, missiles := out(defs.BotTitan, defs.VehicleTitan, defs.AirTitan, defs.OrbitalTitan, defs.PlanetBreaker), out(defs.NukeLauncher, defs.NukeMissile, defs.AntiNuke, defs.Interceptor)
		orbit, air, adv := out(defs.OrbitalFighter, defs.OrbitalRailgun, defs.Teleporter, defs.UnitCannon), out(defs.AirFighter, defs.AirBomber, defs.AdvAirFactory), out(defs.AdvBotFactory, defs.BotAssault, defs.AdvBotFabricator)
		want := map[string][5]bool{
			"All units": {}, "No titans": {0: true}, "No missiles": {1: true}, "No superweapons": {true, true}, "No orbit": {2: true},
			"Basic units": {true, true, false, false, true}, "Land and sea": {2: true, 3: true}}[l.Name]
		if got := [5]bool{titans, missiles, orbit, air, adv}; got != want {
			t.Errorf("%s: titans, missiles, orbit, air and advanced gone: %v, want %v", l.Name, got, want)
		}
		if !can[defs.BotFactory] || !can[defs.BotRaider] || !can[defs.NavalFactory] || !can[defs.MetalExtractor] || !can[defs.VehicleTank] {
			t.Errorf("%s takes too much", l.Name)
		}
	}
}
