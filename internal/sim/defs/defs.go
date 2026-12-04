// Package defs is the data-driven unit and structure table. Adding a unit
// should mean adding an entry to All, not writing new logic.
//
// # Balance intent
//
// Numbers are first-pass and meant to be tuned, but the ratios are deliberate:
//
//   - Build time = (Metal + Energy) / BuildRate seconds (see econ.RequestFor).
//     The commander (rate 20) builds an extractor in 4 s, an energy plant in
//     about 6 s and a factory in 16–20 s. Factories (rate 20) produce a light
//     unit in 8–30 s and a heavy unit in 20–60 s (naval is the slowest).
//   - Energy direction (E1, Ihsan): metal is what units and buildings are
//     made of; energy powers fabrication. Structures cost 3–4x more metal
//     than energy; units cost 3x more energy than metal (air and orbital 4x).
//     So a busy factory is the main energy sink (a factory at full speed
//     draws 15 energy/s and 5 metal/s), an idle one draws nothing, and
//     building structures barely touches energy.
//   - Income (M1, Ihsan: metal felt weak; ~3.5x): the commander alone gives 8
//     metal/s and 30 energy/s. Each extractor (100 metal, pays back in about
//     17 s, PA's is 24 s) adds 6 metal/s and each plant adds 30 energy/s, so
//     about one plant per 4 extractors keeps factories at full speed. Metal is still the scarce resource, and expanding onto metal
//     spots is what grows an army; skipping plants throttles every build.
//   - Classes: bots are cheap, slow-ish and short-ranged. Vehicles are tougher
//     and faster for the same metal. Air is fast and pays extra energy. Naval
//     is the most expensive and the toughest per unit.
//   - Each factory builds 1 fabricator, a light combat unit and a heavy one.
//     Fabricators build at half the commander's rate.
//   - Hotkeys: the commander/fabricator menu avoids A, B and S because they are
//     global hotkeys (attack-move, build menu, stop). Factory menus reuse the
//     same letters (f = fabricator, r = light, h = heavy).
//   - Weapons (Phase 2): bots are short-ranged and fast-firing, vehicles hit
//     harder, naval outranges everything, and the turret outranges every land
//     unit. Only the commander, fighters and frigates can hit air; fighters
//     can only hit air and are hitscan. Weapon range ignores an air unit's
//     altitude (it is measured from the ground point under it), so raising
//     CruiseAltitude does not change who can hit whom. Projectiles take about 0.5 s to reach max range.
//   - Playtest (2026-12-03, equal-metal duels of 1200 metal a side on flat
//     land): heavies used to lose to everything (heavy bot 0 survivors vs
//     raiders, scouts and tanks; tank lost to raiders and scouts). With the
//     heavy bot at 560 HP / 55 damage and the tank at 70 damage there is no
//     dominant unit: raiders beat tanks, tanks beat scouts, heavy bots beat
//     scouts, and the other pairs end within ~15% of even. Shots-to-kill is
//     what flips these duels (a 75-damage tank two-shots a 150 HP raider),
//     so check it when changing damage or health.
//   - Orbital (Phase 3): the launcher costs about 1.8x a factory in metal;
//     its satellites are the most energy-hungry units in the game. The orbital fighter only hits
//     orbit; the laser satellite is slow and expensive, hits land and naval
//     from orbit (Range 200 > the ~150 orbit height, reaching ~110 sideways
//     on the ground) and nothing on the ground can shoot back. Its counter is
//     your own orbital fighters (three of them kill one in ~12 s).
//   - The turret outranging every land unit (120) is deliberate: it is static
//     and fragile for its cost. 600 metal of any land unit kills one (150
//     metal) losing at most one unit (measured before E1, when the turret
//     cost 150 metal + 150 energy; its metal cost is unchanged).
//
// Lanes may ADD fields (call it out in the PR), never rename or remove them.
package defs

import (
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Def is one unit or structure type. Distances are world units (planet radius
// is ~500); rates are per second.
type Def struct {
	ID      protocol.DefID
	Name    string
	Kind    protocol.DefKind
	Layer   protocol.Layer
	Chassis protocol.Chassis
	Hotkey  string // single lowercase letter, unique within one build menu

	Radius    float64 // footprint / collision radius
	MaxHealth float64
	Speed     float64 // max movement speed; 0 for structures

	// Movement handling (sim/movement.go). Units must set both.
	TurnRate   float64 // how fast the heading turns, radians per second
	ArriveDist float64 // surface distance at which a move order counts as done

	// CruiseAltitude (G4) is how far above max(ground, sea level) an air unit
	// flies. Air units must set it; every other def leaves it 0. New air units
	// leave the factory near the ground and climb to it at sim.ClimbRate.
	CruiseAltitude float64

	Cost       protocol.Cost    // total resources to build (spent continuously while building)
	BuildRate  float64          // builders/factories: cost (metal + energy) applied per second
	BuildRange float64          // builders: max distance from a structure they are building
	Builds     []protocol.DefID // what this can build, in menu order

	Production protocol.Cost // resources produced per second once finished
	Storage    protocol.Cost // storage capacity added once finished

	NeedsMetalSpot bool   // structure must be placed on a planet metal spot
	Weapon         Weapon // zero value = unarmed

	// Turreted (A3, sim/combat.go) marks a weapon on a turret that turns on
	// its own: the unit fires in any direction while moving and its hull
	// follows its movement. A fixed weapon (false) points where the body
	// faces: a moving land unit strafes (turns its body toward the target
	// while still walking its path, slower when not facing forward) and
	// fires only within sim.FireArcCos; other moving fixed-weapon units
	// (air, orbital) fire only within the arc of their heading. Armed
	// structures must set it. Only meaningful with a weapon.
	Turreted bool

	// SightRange (T15, sim/combat.go) is how far an armed unit sees enemies
	// to engage: an idle (non-builder) or attack-moving unit walks toward a
	// valid target within it. Measured like Weapon.Range (3D between centers,
	// air units at the ground point under them, plus the target's radius). Armed defs need SightRange >= Weapon.Range
	// (the table uses ~1.3x); unarmed defs leave it 0. Structures carry one
	// too but never move, so for them it is unused.
	SightRange float64

	// VisionRadius (P1, for fog of war G7) is how far this def reveals the
	// map for its team. 0 = derived: use Vision(), which falls back to
	// SightRange or a per-kind default, so table entries only set it to
	// override.
	VisionRadius float64

	// Interplanetary transfer (Phase 3, T7b; sim/transfer.go). A def with
	// CanTransfer accepts protocol.CmdTransfer: it leaves its body and flies
	// in system coordinates at TransferSpeed to another body's orbit. If
	// LandsAs is set it then lands and becomes a new unit of that def (on the
	// surface, so the target point must be valid ground for it).
	CanTransfer   bool
	TransferSpeed float64        // world units per second in transit
	LandsAs       protocol.DefID // "" = stays in orbit on arrival
}

// Weapon is a unit's single weapon (sim/combat.go). Range 0 means no weapon.
// Range is measured in 3D between unit centers and extended by the target's
// Radius, except that an air unit counts as being at the ground point under it
// (its altitude is ignored, G4): a bomber hits what is below it, and AA reach
// does not depend on CruiseAltitude.
type Weapon struct {
	Damage          float64          // per shot
	Range           float64          // world units
	Reload          float64          // seconds between shots
	ProjectileSpeed float64          // world units/s; 0 = hitscan (damage applies the tick it fires)
	Targets         []protocol.Layer // layers it can hit

	// Muzzle (C1) is where shots leave the weapon, so they start at the
	// barrel tip rather than the unit's center. Zero = the unit's origin.
	Muzzle Muzzle
}

// Muzzle (C1, sim/combat.go muzzlePos) places a weapon's barrel tip relative
// to the unit, in world units. The aim direction is horizontal (tangent to the
// surface): toward the target for a Turreted weapon, the body facing for a
// fixed one. The offsets match the barrel tips of the client models
// (internal/client/models.go, drawn at Radius scale), but the sim does not
// depend on the client.
type Muzzle struct {
	Height  float64 // above the unit's origin: the ground point for surface units, the flight point for air and orbital
	Pivot   float64 // Turreted only: the turret's center, this far ahead of the origin along the body facing
	Forward float64 // the barrel tip, this far ahead of the pivot along the aim direction
	Side    float64 // the barrel tip, this far to the right of the aim direction (an arm or shoulder gun)
}

// IDs used by sim code, in table order.
const (
	Commander protocol.DefID = "commander"

	MetalExtractor protocol.DefID = "metal_extractor"
	EnergyPlant    protocol.DefID = "energy_plant"
	DefenseTurret  protocol.DefID = "defense_turret"
	MetalStorage   protocol.DefID = "metal_storage"
	EnergyStorage  protocol.DefID = "energy_storage"
	BotFactory     protocol.DefID = "bot_factory"
	VehicleFactory protocol.DefID = "vehicle_factory"
	AirFactory     protocol.DefID = "air_factory"
	NavalFactory   protocol.DefID = "naval_factory"

	BotFabricator protocol.DefID = "bot_fabricator"
	BotRaider     protocol.DefID = "bot_raider"
	BotHeavy      protocol.DefID = "bot_heavy"

	VehicleFabricator protocol.DefID = "vehicle_fabricator"
	VehicleScout      protocol.DefID = "vehicle_scout"
	VehicleTank       protocol.DefID = "vehicle_tank"

	AirFabricator protocol.DefID = "air_fabricator"
	AirFighter    protocol.DefID = "air_fighter"
	AirBomber     protocol.DefID = "air_bomber"

	NavalFabricator protocol.DefID = "naval_fabricator"
	NavalFrigate    protocol.DefID = "naval_frigate"
	NavalDestroyer  protocol.DefID = "naval_destroyer"

	OrbitalLauncher protocol.DefID = "orbital_launcher"
	OrbitalFighter  protocol.DefID = "orbital_fighter"
	OrbitalLaser    protocol.DefID = "orbital_laser"
	OrbitalLander   protocol.DefID = "orbital_lander"
)

// structureMenu is what the commander and every fabricator can build.
var structureMenu = []protocol.DefID{
	MetalExtractor, EnergyPlant, MetalStorage, EnergyStorage, DefenseTurret,
	BotFactory, VehicleFactory, AirFactory, NavalFactory,
	OrbitalLauncher,
}

const (
	land      = protocol.LayerLand
	naval     = protocol.LayerNaval
	air       = protocol.LayerAir
	orbital   = protocol.LayerOrbital
	unit      = protocol.DefUnit
	structure = protocol.DefStructure
)

var (
	surface  = []protocol.Layer{land, naval}
	anyLayer = []protocol.Layer{land, naval, air}
	airOnly  = []protocol.Layer{air}

	orbitalOnly = []protocol.Layer{orbital}
)

// Standard movement handling: a full reversal takes half a second, and a move
// order ends half a unit from its target. Every unit uses these for now (the
// values the global movement constants had before they moved into the table).
const (
	turnStd   = 2 * math.Pi
	arriveStd = 0.5

	// airCruise is the cruise altitude of every air unit today (G4: ~2.3x the
	// old global 30, so air reads clearly above ground units). 75 (2.5x) was
	// tried, but over the highest possible ground (+6% relief = 530 on a 500
	// planet) it left air only 45 below the orbital layer (650); 70 keeps 50.
	airCruise = 70.0
)

// AirCruise is the standard air def's CruiseAltitude. On a body with an
// atmosphere (AT1) the sim scales every air def's CruiseAltitude by
// (body air altitude / AirCruise); on an airless body it is used as is.
const AirCruise = airCruise

func cost(m, e float64) protocol.Cost { return protocol.Cost{Metal: m, Energy: e} }

// All is the definitions table, in a fixed order (menus and catalogs follow it).
var All = []Def{
	{
		ID: Commander, Name: "Commander", Kind: unit, Layer: land, Chassis: protocol.ChassisSphere,
		Radius: 9, MaxHealth: 5000, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd,
		Cost:      cost(0, 0), // never built
		BuildRate: 20, BuildRange: 40, Builds: structureMenu,
		Production: cost(8, 30),
		Storage:    cost(500, 1500),
		Weapon:     Weapon{Damage: 40, Range: 80, Reload: 1, ProjectileSpeed: 160, Targets: anyLayer, Muzzle: Muzzle{Height: 6.75, Forward: 6.75, Side: 7}},
		SightRange: 104,
	},

	// Structures (commander/fabricator menu).
	{
		ID: MetalExtractor, Name: "Metal Extractor", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "m",
		Radius: 6, MaxHealth: 400, Cost: cost(100, 25),
		Production: cost(6, 0), NeedsMetalSpot: true,
	},
	{
		ID: EnergyPlant, Name: "Energy Plant", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "e",
		Radius: 8, MaxHealth: 600, Cost: cost(100, 25),
		Production: cost(0, 30), Storage: cost(0, 300),
	},
	// Storage: PA's are 450 metal / 3500 HP; ours are ~1/3 cost. 150 metal
	// buys +1000 metal (two commanders' worth, ~3 min of one extractor) or
	// +3000 energy (10x a plant's built-in 300; 100 s of one plant). Mostly
	// metal, like every structure (E1).
	{
		ID: MetalStorage, Name: "Metal Storage", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "k",
		Radius: 7, MaxHealth: 1200, Cost: cost(150, 25),
		Storage: cost(1000, 0),
	},
	{
		ID: EnergyStorage, Name: "Energy Storage", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "p",
		Radius: 7, MaxHealth: 1200, Cost: cost(150, 25),
		Storage: cost(0, 3000),
	},
	{
		ID: DefenseTurret, Name: "Defense Turret", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "t",
		Radius: 6, MaxHealth: 1500, Cost: cost(150, 50),
		Turreted:   true,
		Weapon:     Weapon{Damage: 30, Range: 120, Reload: 1, ProjectileSpeed: 200, Targets: surface, Muzzle: Muzzle{Height: 6.3, Forward: 7.5}},
		SightRange: 156,
	},
	{
		ID: BotFactory, Name: "Bot Factory", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "o",
		Radius: 14, MaxHealth: 2500, Cost: cost(250, 80), BuildRate: 20,
		Builds: []protocol.DefID{BotFabricator, BotRaider, BotHeavy},
	},
	{
		ID: VehicleFactory, Name: "Vehicle Factory", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "v",
		Radius: 15, MaxHealth: 3000, Cost: cost(250, 80), BuildRate: 20,
		Builds: []protocol.DefID{VehicleFabricator, VehicleScout, VehicleTank},
	},
	{
		ID: AirFactory, Name: "Air Factory", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "i",
		Radius: 15, MaxHealth: 2500, Cost: cost(250, 100), BuildRate: 20,
		Builds: []protocol.DefID{AirFabricator, AirFighter, AirBomber},
	},
	{
		ID: NavalFactory, Name: "Naval Factory", Kind: structure, Layer: naval,
		Chassis: protocol.ChassisBlock, Hotkey: "n",
		Radius: 16, MaxHealth: 3500, Cost: cost(300, 100), BuildRate: 20,
		Builds: []protocol.DefID{NavalFabricator, NavalFrigate, NavalDestroyer},
	},

	// Bots (sphere, land).
	{
		ID: BotFabricator, Name: "Bot Fabricator", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "f",
		Radius: 4, MaxHealth: 200, Speed: 25, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(50, 150),
		BuildRate: 10, BuildRange: 30, Builds: structureMenu,
	},
	{
		ID: BotRaider, Name: "Raider Bot", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "r",
		Radius: 3, MaxHealth: 150, Speed: 35, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(40, 120),
		Weapon:     Weapon{Damage: 8, Range: 60, Reload: 0.5, ProjectileSpeed: 150, Targets: surface, Muzzle: Muzzle{Height: 3.6, Forward: 3.15, Side: 1.2}},
		SightRange: 78,
	},
	{
		ID: BotHeavy, Name: "Heavy Bot", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "h",
		Radius: 5, MaxHealth: 560, Speed: 20, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(100, 300),
		Weapon:     Weapon{Damage: 55, Range: 90, Reload: 2, ProjectileSpeed: 120, Targets: surface, Muzzle: Muzzle{Height: 5.9, Forward: 5, Side: 3.5}},
		SightRange: 117,
	},

	// Vehicles (box, land).
	{
		ID: VehicleFabricator, Name: "Vehicle Fabricator", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "f",
		Radius: 5, MaxHealth: 350, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(60, 180),
		BuildRate: 10, BuildRange: 30, Builds: structureMenu,
	},
	{
		ID: VehicleScout, Name: "Scout Vehicle", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "r",
		Radius: 4, MaxHealth: 250, Speed: 45, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(60, 180),
		Turreted:   true,
		Weapon:     Weapon{Damage: 10, Range: 70, Reload: 0.5, ProjectileSpeed: 160, Targets: surface, Muzzle: Muzzle{Height: 2.9, Pivot: -1.4, Forward: 4.2}},
		SightRange: 91,
	},
	{
		ID: VehicleTank, Name: "Tank", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "h",
		Radius: 6, MaxHealth: 900, Speed: 22, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(150, 450),
		Turreted:   true,
		Weapon:     Weapon{Damage: 70, Range: 100, Reload: 2, ProjectileSpeed: 130, Targets: surface, Muzzle: Muzzle{Height: 5, Pivot: -0.9, Forward: 8.1}},
		SightRange: 130,
	},

	// Air (cone, air).
	{
		ID: AirFabricator, Name: "Air Fabricator", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "f",
		Radius: 4, MaxHealth: 150, Speed: 60, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(80, 240),
		BuildRate: 10, BuildRange: 40, Builds: structureMenu,
	},
	{
		ID: AirFighter, Name: "Fighter", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "r",
		Radius: 4, MaxHealth: 180, Speed: 80, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(80, 320),
		Weapon:     Weapon{Damage: 15, Range: 70, Reload: 0.5, ProjectileSpeed: 0, Targets: airOnly, Muzzle: Muzzle{Height: 2.4, Forward: 4.4}},
		SightRange: 91,
	},
	{
		ID: AirBomber, Name: "Bomber", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "h",
		Radius: 6, MaxHealth: 400, Speed: 55, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(160, 640),
		Weapon:     Weapon{Damage: 120, Range: 50, Reload: 3, ProjectileSpeed: 80, Targets: surface, Muzzle: Muzzle{Height: 1.5}},
		SightRange: 65,
	},

	// Naval (flat box, naval).
	{
		ID: NavalFabricator, Name: "Naval Fabricator", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "f",
		Radius: 6, MaxHealth: 500, Speed: 25, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(100, 300),
		BuildRate: 12, BuildRange: 40, Builds: structureMenu,
	},
	{
		ID: NavalFrigate, Name: "Frigate", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "r",
		Radius: 7, MaxHealth: 800, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(150, 450),
		Turreted:   true,
		Weapon:     Weapon{Damage: 25, Range: 110, Reload: 1, ProjectileSpeed: 220, Targets: anyLayer, Muzzle: Muzzle{Height: 2.7, Pivot: 3.15, Forward: 3.85}},
		SightRange: 143,
	},
	{
		ID: NavalDestroyer, Name: "Destroyer", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "h",
		Radius: 10, MaxHealth: 2000, Speed: 20, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(300, 900),
		Turreted:   true,
		Weapon:     Weapon{Damage: 90, Range: 150, Reload: 2.5, ProjectileSpeed: 150, Targets: surface, Muzzle: Muzzle{Height: 4, Pivot: 5.5, Forward: 5.5}},
		SightRange: 195,
	},

	// Orbital (Phase 3 stretch). The launcher is a land structure that builds
	// orbital units like a factory; they fly at sim.OrbitRadiusFactor × the body
	// radius (650 on the default planet, 120+ above any ground). Only weapons
	// with the orbital layer in Targets can hit them: today that is the orbital
	// fighter alone (no turret, commander or air weapon reaches orbit).
	{
		ID: OrbitalLauncher, Name: "Orbital Launcher", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "l",
		Radius: 13, MaxHealth: 2500, Cost: cost(450, 150), BuildRate: 20,
		Builds: []protocol.DefID{OrbitalFighter, OrbitalLaser, OrbitalLander},
	},
	{
		ID: OrbitalFighter, Name: "Orbital Fighter", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "r",
		Radius: 5, MaxHealth: 400, Speed: 50, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(120, 480),
		Weapon:     Weapon{Damage: 20, Range: 80, Reload: 0.5, ProjectileSpeed: 300, Targets: orbitalOnly, Muzzle: Muzzle{Height: 2.25, Forward: 4.5}},
		SightRange: 104,
	},
	{
		ID: OrbitalLaser, Name: "Laser Satellite", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "h",
		Radius: 8, MaxHealth: 1500, Speed: 12, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(500, 2000),
		Turreted:   true,
		Weapon:     Weapon{Damage: 90, Range: 200, Reload: 3, ProjectileSpeed: 400, Targets: surface},
		SightRange: 260,
	},
	// The lander (T7b) is how a player expands to the moon: an unarmed
	// orbital unit that can transfer to another body, where it lands and
	// becomes a bot fabricator. It costs a fabricator plus the trip (about
	// 2.5x the fabricator in metal). TransferSpeed 150 is ~4x the moon's
	// orbital speed (~35/s on the default planet), so it always catches it.
	{
		ID: OrbitalLander, Name: "Orbital Lander", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "t",
		Radius: 6, MaxHealth: 300, Speed: 40, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(120, 480),
		CanTransfer: true, TransferSpeed: 150, LandsAs: BotFabricator,
	},
}

var index = buildIndex()

func buildIndex() map[protocol.DefID]int {
	m := make(map[protocol.DefID]int, len(All))
	for i, d := range All {
		m[d.ID] = i
	}
	return m
}

// Get returns the definition with the given ID, or nil.
func Get(id protocol.DefID) *Def {
	if i, ok := index[id]; ok {
		return &All[i]
	}
	return nil
}

// Default vision radii for defs that set neither VisionRadius nor a larger
// SightRange (see Def.Vision).
const (
	DefaultUnitVision      = 100.0
	DefaultStructureVision = 60.0
	// VisionScale multiplies every vision radius (F1: +67%). One knob keeps
	// the ratios between defs intact.
	VisionScale = 1.67
)

// Vision is d's fog-of-war vision radius: VisionRadius if set, otherwise the
// larger of SightRange and the per-kind default (DefaultUnitVision or
// DefaultStructureVision). Always use this, never VisionRadius directly.
func (d *Def) Vision() float64 {
	if d.VisionRadius > 0 {
		return float64(d.VisionRadius * VisionScale)
	}
	if d.Kind == protocol.DefStructure {
		return float64(max(d.SightRange, DefaultStructureVision) * VisionScale)
	}
	return float64(max(d.SightRange, DefaultUnitVision) * VisionScale)
}

// Info returns the client-facing part of d.
func Info(d *Def) protocol.DefInfo {
	return protocol.DefInfo{
		ID: d.ID, Name: d.Name, Kind: d.Kind, Layer: d.Layer, Chassis: d.Chassis,
		Radius: d.Radius, Cost: d.Cost, Builds: slices.Clone(d.Builds), Hotkey: d.Hotkey,
		NeedsMetalSpot: d.NeedsMetalSpot, CanTransfer: d.CanTransfer,
		VisionRadius: d.Vision(),
	}
}

// Catalog returns Info for every definition, in table order.
func Catalog() []protocol.DefInfo {
	out := make([]protocol.DefInfo, len(All))
	for i := range All {
		out[i] = Info(&All[i])
	}
	return out
}

// Validate checks the table for internal consistency: unique IDs, every Builds
// entry exists, sane stats, layers that match chassis, positive costs for
// anything buildable, and one-letter hotkeys unique within each build menu.
func Validate() error {
	seen := map[protocol.DefID]bool{}
	for i := range All {
		d := &All[i]
		if d.ID == "" {
			return fmt.Errorf("def with empty ID: %+v", d)
		}
		if seen[d.ID] {
			return fmt.Errorf("duplicate def ID %q", d.ID)
		}
		seen[d.ID] = true
		if d.Radius <= 0 || d.MaxHealth <= 0 {
			return fmt.Errorf("%s: radius and max health must be positive", d.ID)
		}
		if d.VisionRadius < 0 {
			return fmt.Errorf("%s: vision radius must not be negative", d.ID)
		}
		if d.Kind == protocol.DefStructure && d.Speed != 0 {
			return fmt.Errorf("%s: structures cannot move", d.ID)
		}
		if d.Kind == protocol.DefUnit && d.Speed <= 0 {
			return fmt.Errorf("%s: units must move", d.ID)
		}
		if d.Kind == protocol.DefUnit && (d.TurnRate <= 0 || d.ArriveDist <= 0) {
			return fmt.Errorf("%s: units need a turn rate and an arrive distance", d.ID)
		}
		if d.Kind == protocol.DefStructure && (d.TurnRate != 0 || d.ArriveDist != 0) {
			return fmt.Errorf("%s: structures have no movement handling", d.ID)
		}
		if err := checkShape(d); err != nil {
			return err
		}
		if air := d.Kind == protocol.DefUnit && d.Layer == protocol.LayerAir; air != (d.CruiseAltitude > 0) || d.CruiseAltitude < 0 {
			return fmt.Errorf("%s: air units need a positive cruise altitude and nothing else has one (got %v)", d.ID, d.CruiseAltitude)
		}
		if d.Kind == protocol.DefUnit && len(d.Builds) > 0 && d.BuildRange <= 0 {
			return fmt.Errorf("%s builds things but has no build range", d.ID)
		}
		if err := checkWeapon(d); err != nil {
			return err
		}
		if err := checkTransfer(d); err != nil {
			return err
		}
	}
	for _, d := range All {
		keys := map[string]protocol.DefID{}
		for _, b := range d.Builds {
			bd := Get(b)
			if bd == nil {
				return fmt.Errorf("%s builds unknown def %q", d.ID, b)
			}
			if d.BuildRate <= 0 {
				return fmt.Errorf("%s builds things but has no build rate", d.ID)
			}
			if bd.Cost.Metal <= 0 || bd.Cost.Energy <= 0 {
				return fmt.Errorf("%s: buildable, so its cost %+v must be positive", b, bd.Cost)
			}
			if len(bd.Hotkey) != 1 || bd.Hotkey[0] < 'a' || bd.Hotkey[0] > 'z' {
				return fmt.Errorf("%s: hotkey %q must be one lowercase letter", b, bd.Hotkey)
			}
			if other, dup := keys[bd.Hotkey]; dup {
				return fmt.Errorf("%s menu: hotkey %q used by both %s and %s", d.ID, bd.Hotkey, other, b)
			}
			keys[bd.Hotkey] = b
		}
	}
	return nil
}

// checkWeapon: an armed def (Range > 0) needs positive damage and reload, a
// non-negative projectile speed, at least one real target layer and a sight
// range of at least its weapon range; an armed structure must be Turreted. An
// unarmed def carries no weapon stats, no sight range and no turret at all.
func checkWeapon(d *Def) error {
	w := d.Weapon
	if w.Range < 0 {
		return fmt.Errorf("%s: negative weapon range", d.ID)
	}
	if w.Range == 0 {
		if w.Damage != 0 || w.Reload != 0 || w.ProjectileSpeed != 0 || len(w.Targets) != 0 || w.Muzzle != (Muzzle{}) || d.SightRange != 0 || d.Turreted {
			return fmt.Errorf("%s: weapon stats, sight range or turret without a weapon range", d.ID)
		}
		return nil
	}
	if d.Kind == protocol.DefStructure && !d.Turreted {
		return fmt.Errorf("%s: armed structures cannot turn, so their weapon must be Turreted", d.ID)
	}
	if d.SightRange < w.Range {
		return fmt.Errorf("%s: sight range %v must be at least the weapon range %v", d.ID, d.SightRange, w.Range)
	}
	if w.Damage <= 0 || w.Reload <= 0 {
		return fmt.Errorf("%s: armed, so damage %v and reload %v must be positive", d.ID, w.Damage, w.Reload)
	}
	if w.ProjectileSpeed < 0 {
		return fmt.Errorf("%s: negative projectile speed", d.ID)
	}
	if m := w.Muzzle; m.Height < 0 || m.Forward < 0 || m.Height > 2*d.Radius || math.Abs(m.Pivot)+m.Forward+math.Abs(m.Side) > 2*d.Radius {
		return fmt.Errorf("%s: muzzle %+v must be within 2 radii of the unit", d.ID, m)
	}
	if w.Muzzle.Pivot != 0 && !d.Turreted {
		return fmt.Errorf("%s: a muzzle pivot needs a Turreted weapon", d.ID)
	}
	if len(w.Targets) == 0 {
		return fmt.Errorf("%s: armed but can target no layer", d.ID)
	}
	for _, l := range w.Targets {
		if l != protocol.LayerLand && l != protocol.LayerNaval && l != protocol.LayerAir && l != protocol.LayerOrbital {
			return fmt.Errorf("%s: weapon targets unsupported layer %v", d.ID, l)
		}
	}
	return nil
}

// checkTransfer: only orbital units can transfer, they need a positive
// TransferSpeed, and LandsAs (if set) must be an existing mobile unit that is
// not itself a transfer unit. Defs that cannot transfer carry no transfer stats.
func checkTransfer(d *Def) error {
	if !d.CanTransfer {
		if d.TransferSpeed != 0 || d.LandsAs != "" {
			return fmt.Errorf("%s: transfer stats without CanTransfer", d.ID)
		}
		return nil
	}
	if d.Kind != protocol.DefUnit || d.Layer != protocol.LayerOrbital {
		return fmt.Errorf("%s: only orbital units can transfer", d.ID)
	}
	if d.TransferSpeed <= 0 {
		return fmt.Errorf("%s: transfer speed must be positive", d.ID)
	}
	if d.LandsAs != "" {
		l := Get(d.LandsAs)
		if l == nil || l.Kind != protocol.DefUnit || l.CanTransfer {
			return fmt.Errorf("%s lands as %q, which must be a mobile non-transfer unit", d.ID, d.LandsAs)
		}
	}
	return nil
}

// checkShape enforces the CLAUDE.md art rules: bots are spheres (land),
// vehicles boxes (land), air cones (air), naval flat boxes (naval), orbital
// discs (orbital);
// structures are cylinders or blocks on land or water.
func checkShape(d *Def) error {
	if d.Kind == protocol.DefStructure {
		if d.Chassis != protocol.ChassisCylinder && d.Chassis != protocol.ChassisBlock {
			return fmt.Errorf("%s: structures must be cylinders or blocks", d.ID)
		}
		if d.Layer != protocol.LayerLand && d.Layer != protocol.LayerNaval {
			return fmt.Errorf("%s: structures sit on land or water", d.ID)
		}
		return nil
	}
	var want protocol.Layer
	switch d.Chassis {
	case protocol.ChassisSphere, protocol.ChassisBox:
		want = protocol.LayerLand
	case protocol.ChassisCone:
		want = protocol.LayerAir
	case protocol.ChassisFlatBox:
		want = protocol.LayerNaval
	case protocol.ChassisOrbital:
		want = protocol.LayerOrbital
	default:
		return fmt.Errorf("%s: units cannot use chassis %v", d.ID, d.Chassis)
	}
	if d.Layer != want {
		return fmt.Errorf("%s: chassis %v needs layer %v, has %v", d.ID, d.Chassis, want, d.Layer)
	}
	return nil
}
