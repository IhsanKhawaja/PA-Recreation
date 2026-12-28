package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// R2a roster tests: the counters from docs/PA_UNITS.md R2's done list that
// need no splash or arcs (those are R2b).

// Each factory's menu starts with its first 3 units (PA_UNITS.md section 9; the
// AI cycles through a menu in order), and the
// fabricator menu has every structure in that table.
func TestFactoriesBuildTheirThreeFirst(t *testing.T) {
	want := map[protocol.DefID][]protocol.DefID{
		defs.BotFactory:     {"fab_bot", "assault_bot", "artillery_bot"},
		defs.VehicleFactory: {"fab_vehicle", "aa_vehicle", "light_tank"},
		defs.AirFactory:     {"fab_air", "fighter", "bomber"},
		defs.NavalFactory:   {"fab_ship", "frigate", "destroyer"},
	}
	for f, units := range want {
		got := defs.Get(f).Builds
		if len(got) < 3 || !slices.Equal(got[:3], units) {
			t.Errorf("%s builds %v, want %v first", f, got, units)
		}
	}
	menu := defs.Get(defs.Commander).Builds
	for _, s := range []protocol.DefID{"metal_extractor", "energy_plant", "laser_tower", "aa_turret",
		"bot_factory", "vehicle_factory", "air_factory", "naval_factory"} {
		if !slices.Contains(menu, s) {
			t.Errorf("structure %s missing from the build menu", s)
		}
	}
}

// AA can't hit ground: a Skyhook and an AA Turret next to an enemy Scrapper
// never target it.
func TestAACannotHitGround(t *testing.T) {
	w, base := combatWorld()
	sky := spawn(t, w, defs.VehicleAA, 1, base)
	tur := spawn(t, w, defs.AATurret, 1, at(w, base, 0, 40))
	bot := spawn(t, w, defs.BotRaider, 2, at(w, base, 30, 20))
	bot.Health = 1e6 // keep it alive whatever happens; only AA shots would hurt it
	for range 5 * TickRate {
		w.Step(nil)
		if sky.combat.target != 0 || tur.combat.target != 0 {
			t.Fatalf("AA acquired a ground target (skyhook %d, turret %d)", sky.combat.target, tur.combat.target)
		}
	}
	if bot.Health != 1e6 {
		t.Errorf("ground unit took %.1f damage from AA", 1e6-bot.Health)
	}
}

// Skyhooks shred Kites: equal metal (3 Skyhooks, 450; 2 Kites, 440) and the
// Kites die fast without scratching the Skyhooks (Kites only hit air).
func TestSkyhooksShredKites(t *testing.T) {
	w, base := combatWorld()
	var skies, kites []*Unit
	for i := range 3 {
		skies = append(skies, spawn(t, w, defs.VehicleAA, 1, at(w, base, 0, float64(15*(i-1)))))
	}
	for i := range 2 {
		kites = append(kites, spawn(t, w, defs.AirFighter, 2, at(w, base, 90, float64(20*i-10))))
	}
	allDead := func() bool {
		for _, k := range kites {
			if w.Unit(k.ID) != nil {
				return false
			}
		}
		return true
	}
	if !stepUntil(w, 8*TickRate, allDead) {
		t.Fatal("Kites survived 8 s over Skyhooks")
	}
	for _, s := range skies {
		if s.Health < s.Def.MaxHealth {
			t.Errorf("Skyhook %d took damage from Kites", s.ID)
		}
	}
}

// Bulwarks beat equal-cost Scrappers in a straight fight: 3 Bulwarks (450
// metal) against 10 Scrappers (450), both attack-moving at each other.
func TestBulwarksBeatEqualCostScrappers(t *testing.T) {
	w, base := combatWorld()
	var tanks, bots []protocol.EntityID
	for i := range 3 {
		tanks = append(tanks, spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, float64(16*(i-1)))).ID)
	}
	for i := range 10 {
		bots = append(bots, spawn(t, w, defs.BotRaider, 2, at(w, base, 160, float64(7*i-31))).ID)
	}
	tm := defs.Get(defs.VehicleTank).Cost.Metal * 3
	bm := defs.Get(defs.BotRaider).Cost.Metal * 10
	if math.Abs(tm-bm) > 0.05*tm {
		t.Fatalf("setup: unequal metal %v vs %v", tm, bm)
	}
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdAttackMove, Units: tanks, Body: 1, Pos: at(w, base, 160, 0)},
		{Player: 2, Kind: protocol.CmdAttackMove, Units: bots, Body: 1, Pos: base},
	})
	alive := func(ids []protocol.EntityID) int {
		n := 0
		for _, id := range ids {
			if w.Unit(id) != nil {
				n++
			}
		}
		return n
	}
	stepUntil(w, 60*TickRate, func() bool { return alive(tanks) == 0 || alive(bots) == 0 })
	t.Logf("survivors: %d/3 Bulwarks, %d/10 Scrappers", alive(tanks), alive(bots))
	if alive(bots) != 0 || alive(tanks) == 0 {
		t.Fatalf("Bulwarks should win: %d Bulwarks, %d Scrappers left", alive(tanks), alive(bots))
	}
}

// Scrappers outrun Bulwarks: on the same move order a Scrapper covers
// clearly more ground.
func TestScrappersOutrunBulwarks(t *testing.T) {
	w, base := combatWorld()
	bot := spawn(t, w, defs.BotRaider, 1, at(w, base, 0, -20))
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 20))
	b0, t0 := bot.Pos, tank.Pos
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{bot.ID}, Body: 1, Pos: at(w, base, 400, -20)},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: 1, Pos: at(w, base, 400, 20)},
	})
	for range 6 * TickRate {
		w.Step(nil)
	}
	db, dt := bot.Pos.Sub(b0).Len(), tank.Pos.Sub(t0).Len()
	t.Logf("6 s: Scrapper %.0f, Bulwark %.0f", db, dt)
	if db < 1.5*dt {
		t.Errorf("Scrapper %.0f should outrun Bulwark %.0f by 1.5x", db, dt)
	}
}

// EnergyPerMetal: a mobile builder on a structure drains energy at its own
// PA ratio (1:1); factories and unit builds keep the item's cost.
func TestBuilderEnergyPerMetal(t *testing.T) {
	plant := defs.Get(defs.EnergyPlant)
	for _, id := range []protocol.DefID{defs.Commander, defs.BotFabricator, defs.VehicleFabricator, defs.AirFabricator} {
		b := defs.Get(id)
		r := buildRequest(b, plant)
		want := float64(r.Metal * b.EnergyPerMetal)
		if r.Metal <= 0 || math.Abs(r.Energy-want) > 1e-12 {
			t.Errorf("%s: energy %v for metal %v, want %v", id, r.Energy, r.Metal, want)
		}
	}
	perMetal := func(id protocol.DefID) float64 {
		r := buildRequest(defs.Get(id), plant)
		return r.Energy / r.Metal
	}
	if !(perMetal(defs.Commander) < perMetal(defs.VehicleFabricator) && perMetal(defs.VehicleFabricator) < perMetal(defs.BotFabricator) &&
		perMetal(defs.BotFabricator) < perMetal(defs.AirFabricator)) {
		t.Error("energy per metal should rise commander < fab vehicle < fab bot < fab aircraft")
	}
	// E2: a factory building a unit, and a fab assisting it, drain at their own EPM.
	tank := defs.Get(defs.VehicleTank)
	for _, id := range []protocol.DefID{defs.VehicleFactory, defs.BotFabricator} {
		b := defs.Get(id)
		r := buildRequest(b, tank)
		if math.Abs(r.Energy/r.Metal-b.EnergyPerMetal) > 1e-9 {
			t.Errorf("%s on a unit: energy/metal %v, want its EPM %v", id, r.Energy/r.Metal, b.EnergyPerMetal)
		}
	}
}

// E2: units and structures cost metal only; every builder and factory has an EPM.
func TestItemsCostMetalOnly(t *testing.T) {
	for _, d := range defs.All {
		if d.Cost.Energy != 0 {
			t.Errorf("%s: energy cost %v, want 0", d.ID, d.Cost.Energy)
		}
		if (d.BuildRate > 0) != (d.EnergyPerMetal > 0) {
			t.Errorf("%s: build rate %v but EPM %v", d.ID, d.BuildRate, d.EnergyPerMetal)
		}
	}
	for id, want := range map[protocol.DefID]float64{defs.BotFactory: 45, defs.VehicleFactory: 45, defs.AirFactory: 45, defs.NavalFactory: 40, defs.NavalFabricator: 57.1} {
		if got := defs.Get(id).EnergyPerMetal; got != want {
			t.Errorf("%s EPM %v, want %v", id, got, want)
		}
	}
}

// E2: a producing factory drains metal rate x EPM, an assisting fabricator adds
// its own build rate x its own EPM, and a starved energy supply throttles the
// whole player by min(1, supply/demand).
func TestFactoryAndAssistantDrainAtOwnEPM(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	fab := w.SpawnUnit(defs.Get(defs.BotFabricator), f.Owner, f.Body, nearDir(w, f.Pos.Norm(), 20))
	if fab == nil {
		t.Fatal("spawn failed")
	}
	p := &w.Players[0]
	p.Metal.Stored, p.Energy.Stored = p.Metal.Capacity, p.Energy.Capacity
	queue(w, f, defs.BotHeavy, 1, false)
	w.Step(nil)
	want := float64(f.Def.BuildRate * f.Def.EnergyPerMetal)
	if math.Abs(p.Energy.Demand-want) > 1e-9 {
		t.Fatalf("factory alone: energy demand %v, want %v", p.Energy.Demand, want)
	}
	assist(w, fab, f.ID, false)
	w.Step(nil)
	want += float64(fab.Def.BuildRate * fab.Def.EnergyPerMetal)
	if math.Abs(p.Energy.Demand-want) > 1e-9 {
		t.Fatalf("with assistant: energy demand %v, want %v", p.Energy.Demand, want)
	}
	// Starve energy: supply below demand throttles builds by supply/demand.
	broke := *commander(w, 0).Def
	broke.Production = protocol.Cost{Metal: 20, Energy: want / 4}
	broke.Storage = protocol.Cost{}
	commander(w, 0).Def = &broke
	p.Energy.Stored = 0
	w.Step(nil)
	if p.Eff.EnergyEff < 0.24 || p.Eff.EnergyEff > 0.26 {
		t.Fatalf("energy efficiency %v, want about 0.25", p.Eff.EnergyEff)
	}
}
