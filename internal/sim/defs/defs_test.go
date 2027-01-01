package defs

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestTableValid(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
}

// G4: altitude is per unit, in the table: every air unit cruises well above
// the old global 30, and nothing else has a cruise altitude.
func TestCruiseAltitudeOnAirDefsOnly(t *testing.T) {
	for _, d := range All {
		air := d.Kind == protocol.DefUnit && d.Layer == protocol.LayerAir
		switch {
		case air && d.CruiseAltitude < 27:
			t.Errorf("%s: cruise altitude %v, want at least 27 (AT2: 0.9x the old global 30)", d.ID, d.CruiseAltitude)
		case !air && d.CruiseAltitude != 0:
			t.Errorf("%s: not an air unit but has cruise altitude %v", d.ID, d.CruiseAltitude)
		}
	}
	for _, id := range []protocol.DefID{AirFabricator, AirFighter, AirBomber} {
		if Get(id).CruiseAltitude <= 0 {
			t.Errorf("%s has no cruise altitude", id)
		}
	}
}

func TestGet(t *testing.T) {
	c := Get(Commander)
	if c == nil || c.ID != Commander || c.Layer != protocol.LayerLand {
		t.Fatalf("Get(commander) = %+v", c)
	}
	if Get("no_such_unit") != nil {
		t.Fatal("unknown ID should return nil")
	}
	if Get(Commander) != Get(Commander) {
		t.Fatal("Get should return a stable pointer into the table")
	}
}

func TestCatalogMatchesTable(t *testing.T) {
	cat := Catalog()
	if len(cat) != len(All) {
		t.Fatalf("catalog has %d entries, table %d", len(cat), len(All))
	}
	for i, info := range cat {
		d := All[i]
		if info.ID != d.ID || info.Chassis != d.Chassis || info.Radius != d.Radius || info.Layer != d.Layer ||
			info.NeedsMetalSpot != d.NeedsMetalSpot {
			t.Fatalf("catalog entry %d mismatch: %+v vs %+v", i, info, d)
		}
	}
}

func TestIDsUnique(t *testing.T) {
	seen := map[protocol.DefID]bool{}
	for _, d := range All {
		if seen[d.ID] {
			t.Errorf("duplicate ID %q", d.ID)
		}
		seen[d.ID] = true
	}
}

func TestBuildsEntriesExist(t *testing.T) {
	for _, d := range All {
		for _, b := range d.Builds {
			if Get(b) == nil {
				t.Errorf("%s builds unknown %q", d.ID, b)
			}
		}
	}
}

var structures = []protocol.DefID{
	MetalExtractor, EnergyPlant, DefenseTurret,
	BotFactory, VehicleFactory, AirFactory, NavalFactory,
}

func TestAllCoreDefsPresent(t *testing.T) {
	for _, id := range structures {
		d := Get(id)
		if d == nil {
			t.Fatalf("missing structure %q", id)
		}
		if d.Kind != protocol.DefStructure || d.Speed != 0 {
			t.Errorf("%s: should be an immobile structure", id)
		}
	}
	if c := Get(Commander); c == nil || c.Kind != protocol.DefUnit {
		t.Fatal("commander must be a unit")
	}
}

// Every factory builds 1 fabricator and at least 2 combat units, all of its class.
func TestFactoriesBuildTheirClass(t *testing.T) {
	cases := []struct {
		factory protocol.DefID
		layer   protocol.Layer
		chassis protocol.Chassis
	}{
		{BotFactory, protocol.LayerLand, protocol.ChassisSphere},
		{VehicleFactory, protocol.LayerLand, protocol.ChassisBox},
		{AirFactory, protocol.LayerAir, protocol.ChassisCone},
		{NavalFactory, protocol.LayerNaval, protocol.ChassisFlatBox},
	}
	for _, tc := range cases {
		f := Get(tc.factory)
		if f == nil {
			t.Fatalf("missing %s", tc.factory)
		}
		if len(f.Builds) < 3 {
			t.Errorf("%s builds %d items, want 3 or more", f.ID, len(f.Builds))
			continue
		}
		if f.BuildRate <= 0 {
			t.Errorf("%s has no build rate", f.ID)
		}
		fabs, combat := 0, 0
		for _, id := range f.Builds {
			u := Get(id)
			if u.Kind != protocol.DefUnit || u.Layer != tc.layer || u.Chassis != tc.chassis {
				t.Errorf("%s builds %s (kind %v, layer %v, chassis %v), want a %v unit on %v",
					f.ID, u.ID, u.Kind, u.Layer, u.Chassis, tc.chassis, tc.layer)
			}
			switch {
			case len(u.Builds) > 0 && u.Weapon.Range == 0 && !u.Tends:
				fabs++
			case len(u.Builds) == 0 && u.Weapon.Range > 0:
				combat++
			}
		}
		if fabs != 1 || combat < 2 {
			t.Errorf("%s builds %d fabricators and %d combat units, want 1 and 2 or more", f.ID, fabs, combat)
		}
	}
}

// The commander and every fabricator can build every structure.
func TestBuildersBuildStructures(t *testing.T) {
	builders := []protocol.DefID{Commander, BotFabricator, VehicleFabricator, AirFabricator, NavalFabricator}
	for _, id := range builders {
		b := Get(id)
		if b == nil {
			t.Fatalf("missing builder %q", id)
		}
		if b.BuildRate <= 0 || b.BuildRange <= 0 {
			t.Errorf("%s: build rate %v, range %v", id, b.BuildRate, b.BuildRange)
		}
		for _, s := range structures {
			found := false
			for _, x := range b.Builds {
				found = found || x == s
			}
			if !found {
				t.Errorf("%s cannot build %s", id, s)
			}
		}
	}
}

func TestLayersMatchChassis(t *testing.T) {
	for _, d := range All {
		if err := checkShape(&d); err != nil {
			t.Error(err)
		}
	}
}

func TestCostsAndHealthPositive(t *testing.T) {
	for _, d := range All {
		if d.MaxHealth <= 0 || d.Radius <= 0 {
			t.Errorf("%s: health %v radius %v", d.ID, d.MaxHealth, d.Radius)
		}
		if d.ID == Commander {
			continue // never built
		}
		if d.Cost.Metal <= 0 || d.Cost.Energy != 0 {
			t.Errorf("%s: cost %+v must be metal only", d.ID, d.Cost)
		}
	}
}

func TestHotkeysUniquePerMenu(t *testing.T) {
	for _, d := range All {
		keys := map[string]protocol.DefID{}
		for _, id := range d.Builds {
			b := Get(id)
			if b.ID == AdvRadar || b.ID == AdvAATurret || b.ID == NukeLauncher || b.ID == AntiNuke || b.ID == OrbitTurret || b.ID == MissileTower || b.ID == Wall || b.ID == LightTurret || b.ID == Jammer || b.ID == Mine || b.ID == Lob || b.ID == UnitCannon || b.ID == TorpedoTower || b.ID == AdvTorpedoTower || b.ID == PlanetBreaker || b.ID == PlanetEngine {
				continue // click only: that menu is out of letters
			}
			if len(b.Hotkey) != 1 || b.Hotkey[0] < 'a' || b.Hotkey[0] > 'z' {
				t.Errorf("%s: hotkey %q is not one lowercase letter", b.ID, b.Hotkey)
			}
			if other, dup := keys[b.Hotkey]; dup {
				t.Errorf("%s menu: %q used by %s and %s", d.ID, b.Hotkey, other, id)
			}
			keys[b.Hotkey] = id
		}
	}
}

func TestEconomyStructures(t *testing.T) {
	if m := Get(MetalExtractor); m.Production.Metal <= 0 || !m.NeedsMetalSpot {
		t.Errorf("metal extractor: %+v", m)
	}
	if e := Get(EnergyPlant); e.Production.Energy <= 0 {
		t.Errorf("energy plant produces no energy: %+v", e)
	}
	for _, d := range All {
		if d.NeedsMetalSpot != (d.ID == MetalExtractor || d.ID == AdvExtractor) {
			t.Errorf("%s NeedsMetalSpot = %v", d.ID, d.NeedsMetalSpot)
		}
	}
}

// BAL-1: the five numbers that used to be guesses in ASKS.md are PA's now
// (palobby economy and factory tables, PA_UNITS §2).
func TestPAValuesFromAsks(t *testing.T) {
	cases := []struct {
		name      string
		got, want float64
	}{
		{"metal storage capacity", Get(MetalStorage).Storage.Metal, 20000},
		{"energy storage capacity", Get(EnergyStorage).Storage.Energy, 300000},
		{"energy plant storage", Get(EnergyPlant).Storage.Energy + Get(EnergyPlant).Storage.Metal, 0},
		{"orbital launcher build rate", Get(OrbitalLauncher).BuildRate, 30},
		{"commander vision radius", Get(Commander).VisionRadius, 150},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if got, want := Get(Commander).Vision(), float64(150*VisionScale); math.Abs(got-want) > 1e-9 {
		t.Errorf("commander Vision() = %v, want 150 x VisionScale = %v", got, want)
	}
}

// Validate must reject the mistakes the table tests guard against.
func TestValidateCatchesErrors(t *testing.T) {
	orig := All
	defer func() { All = orig; index = buildIndex() }()
	mutate := func(name string, f func(t []Def)) {
		t.Helper()
		All = append([]Def(nil), orig...)
		for i := range All {
			All[i].Builds = append([]protocol.DefID(nil), orig[i].Builds...)
		}
		f(All)
		index = buildIndex()
		if Validate() == nil {
			t.Errorf("%s: Validate accepted a broken table", name)
		}
	}
	find := func(tab []Def, id protocol.DefID) *Def {
		for i := range tab {
			if tab[i].ID == id {
				return &tab[i]
			}
		}
		t.Fatalf("missing %s", id)
		return nil
	}
	mutate("bad chassis", func(tab []Def) { find(tab, BotRaider).Chassis = protocol.ChassisCone })
	mutate("zero cost", func(tab []Def) { find(tab, EnergyPlant).Cost.Metal = 0 })
	mutate("energy cost", func(tab []Def) { find(tab, EnergyPlant).Cost.Energy = 5 })
	mutate("dup hotkey", func(tab []Def) { find(tab, BotHeavy).Hotkey = find(tab, BotRaider).Hotkey })
	mutate("bad hotkey", func(tab []Def) { find(tab, BotHeavy).Hotkey = "1" })
	mutate("unknown build", func(tab []Def) { find(tab, BotFactory).Builds[0] = "nope" })
	mutate("mobile structure", func(tab []Def) { find(tab, DefenseTurret).Speed = 5 })
	mutate("immobile unit", func(tab []Def) { find(tab, VehicleTank).Speed = 0 })
	mutate("no turn rate", func(tab []Def) { find(tab, VehicleTank).TurnRate = 0 })
	mutate("no arrive distance", func(tab []Def) { find(tab, AirFighter).ArriveDist = 0 })
	mutate("structure turn rate", func(tab []Def) { find(tab, DefenseTurret).TurnRate = 1 })
	mutate("zero damage", func(tab []Def) { find(tab, VehicleTank).Weapon.Damage = 0 })
	mutate("zero reload", func(tab []Def) { find(tab, BotRaider).Weapon.Reload = 0 })
	mutate("negative projectile speed", func(tab []Def) { find(tab, DefenseTurret).Weapon.ProjectileSpeed = -1 })
	mutate("no target layers", func(tab []Def) { find(tab, AirFighter).Weapon.TargetLayers = 0 })
	mutate("fixed-weapon structure", func(tab []Def) { find(tab, DefenseTurret).Turreted = false })
	mutate("unarmed turret", func(tab []Def) { find(tab, BotFabricator).Turreted = true })
	mutate("unknown target layer", func(tab []Def) {
		find(tab, AirFighter).Weapon.TargetLayers = protocol.MaskOf(protocol.LayerNone)
	})
	mutate("orbital chassis on air", func(tab []Def) { find(tab, AirFighter).Chassis = protocol.ChassisOrbital })
	mutate("orbital layer on a bot chassis", func(tab []Def) { find(tab, OrbitalFighter).Chassis = protocol.ChassisSphere })
	mutate("stats without range", func(tab []Def) { find(tab, BotFabricator).Weapon.Damage = 5 })
	mutate("sight range without a weapon", func(tab []Def) { find(tab, BotFabricator).SightRange = 50 })
	mutate("sight shorter than weapon range", func(tab []Def) { find(tab, VehicleTank).SightRange = 90 })
	mutate("land unit transfers", func(tab []Def) {
		d := find(tab, BotRaider)
		d.CanTransfer, d.TransferSpeed = true, 100
	})
	mutate("builder without energy ratio", func(tab []Def) { find(tab, BotFabricator).EnergyPerMetal = 0 })
	mutate("factory without energy ratio", func(tab []Def) { find(tab, BotFactory).EnergyPerMetal = 0 })
	mutate("energy ratio on a turret", func(tab []Def) { find(tab, DefenseTurret).EnergyPerMetal = 50 })
	mutate("transfer without speed", func(tab []Def) { find(tab, OrbitalLander).TransferSpeed = 0 })
	mutate("lands as a structure", func(tab []Def) { find(tab, OrbitalLander).LandsAs = MetalExtractor })
	mutate("lands as unknown", func(tab []Def) { find(tab, OrbitalLander).LandsAs = "nope" })
	mutate("transfer stats without CanTransfer", func(tab []Def) { find(tab, OrbitalFighter).CanTransfer = false })
}

// Every armed def has real stats, and the layer roles hold: the turret and
// land units cannot hit air, fighters only hit air, and something on every
// surface layer can hit air.
func TestWeaponStats(t *testing.T) {
	armed := 0
	for _, d := range All {
		w := d.Weapon
		if w.Range == 0 {
			continue
		}
		armed++
		if w.Damage <= 0 && w.Throws == "" || w.Reload <= 0 || w.ProjectileSpeed < 0 || w.TargetLayers == 0 {
			t.Errorf("%s: bad weapon %+v", d.ID, w)
		}
		if d.Layer == protocol.LayerAir && w.TargetLayers.Has(protocol.LayerLand) && w.Range <= 30 {
			t.Errorf("%s: air-to-ground range %v cannot reach the ground from altitude", d.ID, w.Range)
		}
	}
	if armed < 10 {
		t.Errorf("only %d armed defs; the commander, turret and 8 combat units should all be armed", armed)
	}
	hitsAir := func(id protocol.DefID) bool { return Get(id).Weapon.TargetLayers.Has(protocol.LayerAir) }
	for _, id := range []protocol.DefID{Commander, DefenseTurret, BotRaider, BotHeavy, VehicleTank, AirBomber} {
		if hitsAir(id) {
			t.Errorf("%s should not hit air", id)
		}
	}
	// R2: AA weapons hit only air.
	for _, id := range []protocol.DefID{AirFighter, VehicleAA, AATurret} {
		if f := Get(id).Weapon.TargetLayers; f != protocol.MaskOf(protocol.LayerAir) {
			t.Errorf("%s targets %v, want air only", id, f.Layers())
		}
	}
	if !hitsAir(NavalFrigate) || !Get(Commander).Special.TargetLayers.Has(protocol.LayerAir) {
		t.Error("the frigate and the Uber Cannon should hit air")
	}
}

func TestCatalogCarriesMetalSpotRule(t *testing.T) {
	// The client mirrors placement from the catalog, so the rule must reach it.
	for _, info := range Catalog() {
		if want := info.ID == MetalExtractor || info.ID == AdvExtractor; info.NeedsMetalSpot != want {
			t.Errorf("%s: NeedsMetalSpot = %v, want %v", info.ID, info.NeedsMetalSpot, want)
		}
	}
}

// The client reads every stat from DefInfo, so none may be left behind.
func TestInfoStats(t *testing.T) {
	seen := map[string]bool{}
	for i := range All {
		d := &All[i]
		in := Info(d)
		for _, c := range []struct {
			name      string
			got, want float64
		}{
			{"MaxHealth", in.MaxHealth, d.MaxHealth}, {"Speed", in.Speed, d.Speed},
			{"BuildRate", in.BuildRate, d.BuildRate}, {"EnergyPerMetal", in.EnergyPerMetal, d.EnergyPerMetal},
			{"WeaponDPS", in.WeaponDPS, d.Weapon.DPS()}, {"WeaponRange", in.WeaponRange, d.Weapon.Range},
			{"WeaponDamage", in.WeaponDamage, d.Weapon.Damage}, {"WeaponSplash", in.WeaponSplash, d.Weapon.Splash},
			{"WeaponSplashRadius", in.WeaponSplashRadius, d.Weapon.SplashRadius}, {"WeaponEnergy", in.WeaponEnergy, d.Weapon.EnergyPerShot},
			{"SpecialRange", in.SpecialRange, d.Special.Range}, {"SpecialEnergy", in.SpecialEnergy, d.Special.EnergyPerShot},
			{"SpecialSplash", in.SpecialSplash, d.Special.Splash}, {"SpecialRadius", in.SpecialRadius, d.Special.SplashRadius},
			{"BlastDamage", in.BlastDamage, d.Blast.Damage}, {"BlastRadius", in.BlastRadius, d.Blast.Radius},
			{"RadarRadius", in.RadarRadius, d.RadarRadius}, {"EnergyUse", in.EnergyUse, d.EnergyUse},
			{"Production.Metal", in.Production.Metal, d.Production.Metal}, {"Production.Energy", in.Production.Energy, d.Production.Energy},
			{"Storage.Metal", in.Storage.Metal, d.Storage.Metal}, {"Storage.Energy", in.Storage.Energy, d.Storage.Energy},
		} {
			if c.got != c.want {
				t.Errorf("%s: DefInfo.%s = %v, want %v", d.ID, c.name, c.got, c.want)
			}
			seen[c.name] = seen[c.name] || c.got != 0
		}
	}
	for name, ok := range seen {
		if !ok {
			t.Errorf("no def has %s: this test proves nothing about it", name)
		}
	}
}

func TestVision(t *testing.T) {
	for i := range All {
		d := &All[i]
		// Nothing sets off toward an enemy it can't see. Artillery
		// shoots past what it sees: others or radar have to spot for it.
		if v := d.Vision(); v <= 0 || v < d.SightRange && !slices.Contains([]protocol.DefID{Artillery, VehicleMortar, AdvArtillery, NavalBattleship, MissileTower, Lob}, d.ID) {
			t.Errorf("%s: Vision() = %v, want > 0 and >= SightRange %v", d.ID, v, d.SightRange)
		}
		if got := Info(d).VisionRadius; got != d.Vision() {
			t.Errorf("%s: DefInfo.VisionRadius = %v, want Vision() %v", d.ID, got, d.Vision())
		}
	}
	cases := []struct {
		d    Def
		want float64
	}{
		{Def{Kind: protocol.DefUnit}, float64(DefaultUnitVision * VisionScale)},
		{Def{Kind: protocol.DefStructure}, float64(DefaultStructureVision * VisionScale)},
		{Def{Kind: protocol.DefUnit, SightRange: 250}, float64(250 * VisionScale)},
		{Def{Kind: protocol.DefUnit, SightRange: 250, VisionRadius: 40}, float64(40 * VisionScale)}, // an explicit radius wins
	}
	for i, c := range cases {
		if got := c.d.Vision(); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("case %d: Vision() = %v, want %v", i, got, c.want)
		}
	}
}

// A3: which weapons are on turrets. Tanks, scouts (a turret block on the V5
// model), ships, the laser satellite and the defense turret fire in any
// direction while moving; bots (commander included), aircraft and the
// orbital fighter carry fixed weapons. Unarmed defs have no turret.
func TestTurretedTable(t *testing.T) {
	want := map[protocol.DefID]bool{
		DefenseTurret: true, AATurret: true, Artillery: true, VehicleAA: true, VehicleTank: true,
		NavalFrigate: true, NavalDestroyer: true, OrbitalLaser: true,
		AdvTurret: true, VehicleAssault: true, VehicleMortar: true, VehicleFlame: true,
		VehicleTitan: true, VehicleRaider: true, VehicleInferno: true, NavalScout: true, AdvAATurret: true, AdvArtillery: true, NavalMissile: true, NavalBattleship: true, OrbitTurret: true, MissileTower: true,
		OrbitalPlatform: true, OrbitalWarship: true, LightTurret: true, VehicleFlak: true, Mine: true, Lob: true, OrbitalTitan: true, VehicleHover: true, NavalHover: true, NavalSub: true, NavalCarrier: true, NavalNukeSub: true, TorpedoTower: true, AdvTorpedoTower: true,
	}
	for _, d := range All {
		if d.Turreted != want[d.ID] {
			t.Errorf("%s: Turreted = %v, want %v", d.ID, d.Turreted, want[d.ID])
		}
		if d.Turreted && d.Weapon.Range <= 0 {
			t.Errorf("%s: turreted but unarmed", d.ID)
		}
		if d.Kind == protocol.DefStructure && d.Weapon.Range > 0 && !d.Turreted {
			t.Errorf("%s: armed structure without a turret", d.ID)
		}
	}
	for _, id := range []protocol.DefID{Commander, BotRaider, BotHeavy, AirFighter, AirBomber} {
		if Get(id).Turreted {
			t.Errorf("%s should have a fixed weapon", id)
		}
	}
}

// R1: every def has a display Name distinct from its snake_case ID, and no
// Planetary Annihilation unit names leak into player-facing text.
func TestDisplayNames(t *testing.T) {
	banned := []string{"dox", "ant", "bumblebee", "grenadier", "spinner", "hummingbird", "orca", "narwhal", "galata", "fabrication"}
	for _, d := range All {
		if d.Name == "" || d.Name == string(d.ID) {
			t.Errorf("%s: needs a display Name distinct from its ID, got %q", d.ID, d.Name)
		}
		for _, b := range banned {
			if slices.Contains(strings.Fields(strings.ToLower(d.Name)), b) {
				t.Errorf("%s: display name %q contains PA name %q", d.ID, d.Name, b)
			}
		}
	}
}

// Every titan has a frame on an advanced fabricator's menu, and only that.
func TestTitanFrames(t *testing.T) {
	menus := map[protocol.DefID]int{}
	for i := range All {
		for _, id := range All[i].Builds {
			menus[id]++
		}
	}
	n := 0
	for i := range All {
		d := &All[i]
		if d.Becomes == "" {
			continue
		}
		n++
		titan := Get(d.Becomes)
		if menus[d.ID] != 1 || menus[titan.ID] != 0 {
			t.Errorf("%s is on %d menus and %s on %d, want 1 and 0", d.ID, menus[d.ID], titan.ID, menus[titan.ID])
		}
		if titan.Cost != d.Cost || titan.MaxHealth != d.MaxHealth || titan.Name != d.Name {
			t.Errorf("%s and %s differ in cost, health or name", d.ID, titan.ID)
		}
	}
	if n != 4 {
		t.Errorf("%d frames", n)
	}
}
