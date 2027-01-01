// Package defs is the data-driven unit and structure table. Adding a unit
// should mean adding an entry to All, not writing new logic.
//
// # Balance intent
//
// Numbers are first-pass and meant to be tuned, but the ratios are deliberate:
//
//   - PA values 1:1 (Ihsan, R2a: "no reason to re-invent balance"): metal
//     cost, HP, weapon DPS, build rates, commander income and storage,
//     extractor and plant output, builder EnergyPerMetal and ground speeds
//     come straight from docs/PA_UNITS.md sections 2–8. Ranges are 1:1.
//     Where PA_UNITS has no value we keep ours: sight ranges (1.3 × weapon
//     range). Storage capacity, the plant's (zero) storage, the orbital
//     launcher's build rate and the commander's vision are PA's (BAL-1).
//     Items cost metal only (E2): energy is
//     drained by the builder or factory at its EnergyPerMetal.
//   - Build time = Metal / BuildRate seconds: like PA, a build rate is metal
//     per second (econ.RequestFor).
//     A bot factory (15) builds a Scrapper (45) in 3 s like PA's Dox. A
//     builder or factory drains EnergyPerMetal energy per
//     metal (EnergyRate): a Rigger at full speed spends 7 metal/s
//     and 525 energy/s, one extractor plus most of a plant.
//   - Income: the commander gives 20 metal/s and 2000 energy/s. Each
//     extractor (170 metal, pays back in ~24 s) adds 7 metal/s and each
//     plant 600 energy/s. Metal is the scarce resource; energy mostly feeds
//     the fabricators.
//   - Classes (PA): bots are cheap, fast and fragile. Vehicles are slower
//     and tougher. Air is fast and fragile and pays extra energy. Naval is
//     the most expensive and the toughest per unit.
//   - Each factory builds 1 fabricator, a light combat unit and a heavy one.
//     Fabricators build at PA's rate relative to the commander (23–47%).
//   - Hotkeys: the commander/fabricator menu avoids A, B, S, P and Q because
//     they are global hotkeys (attack-move, build menu, stop, patrol, move;
//     G14). Factory menus reuse the
//     same letters (f = fabricator, r = light, h = heavy).
//   - Weapons: TargetLayers (R2) is what makes the counters. AA (Skyhook,
//     Kite, AA Turret) hits only air; ground guns can't hit air unless their
//     PA source could (Sentinel; the commander until R3). Fighters are hitscan. Weapon range ignores an air unit's
//     altitude (it is measured from the ground point under it), so raising
//     CruiseAltitude does not change who can hit whom. Projectiles take about 0.5 s to reach max range.
//   - R2 replaced the pre-roster duel tuning (heavy bot 560 HP etc.); the
//     counters are now tested in sim/roster_test.go.
//   - Orbital (Phase 3): the launcher costs about 1.8x a factory in metal;
//     its satellites are the most energy-hungry units in the game. The orbital fighter only hits
//     orbit; the laser satellite is slow and expensive and hits land and naval
//     within 40 of the point below it, so it has to fly over its target. A
//     Skylance (range 300) destroys one long before that; orbital fighters are
//     the other counter (three of them kill one in ~12 s).
//   - The Laser Tower (range 110) outranges Scrappers and Bulwarks but not
//     the Lobber (140), as in PA.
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

	// Weight (sim/weight.go): how fast it gains and loses speed (world units/s²)
	// and starts and stops turning (radians/s²). 0 = at once. TurnAccel also
	// marks a hull: it goes where it points, and a unit on legs doesn't have one.
	Accel, Brake, TurnAccel float64

	// CruiseAltitude (G4) is how far above max(ground, sea level) an air unit
	// flies. Air units must set it; every other def leaves it 0. New air units
	// leave the factory near the ground and take off from there (sim/air.go).
	CruiseAltitude float64

	// Passes marks an aircraft that never hovers in a fight: it flies over its
	// target, turns and comes back, as bombers do in PA.
	Passes bool

	Cost       protocol.Cost // total resources to build (spent continuously while building)
	BuildRate  float64       // builders/factories: cost (metal + energy) applied per second
	BuildRange float64       // builders: max distance from a structure they are building

	// EnergyPerMetal (R2, E2) is a builder's or factory's energy drain per
	// metal it spends, in PA units (fab bot 75, commander 58, bot factory 45).
	// Items cost metal only; the energy rate is metal rate × EnergyPerMetal
	// whatever is being built (see EnergyRate). Everything with a BuildRate
	// must set it; nothing else does.
	EnergyPerMetal float64
	Builds         []protocol.DefID // what this can build, in menu order

	// Tends marks a builder that heals whatever is damaged within its build
	// range by itself, standing or walking, whenever it has nothing else to do
	// (sim/repair.go): PA's combat fabricators.
	Tends bool

	Advanced bool // the second tier (T2): advanced factories, what they make, and what advanced fabricators build

	Production protocol.Cost // resources produced per second once finished
	Storage    protocol.Cost // storage capacity added once finished

	// Radar (R5, sim/radar.go): inside RadarRadius of a finished def the team
	// sees enemies outside its vision as blips. It works while the owner's
	// energy covers at least RadarSupply of the demand, which EnergyUse (per
	// second, once finished) is part of. Not scaled by VisionScale.
	RadarRadius float64
	EnergyUse   float64
	JamRadius   float64 // hides everything of its owner's within it from enemy radar, on EnergyUse like a radar
	RadarOrbit  bool    // its radar finds what is in orbit too: only a radar up there does

	// Teleporter (sim/teleport.go): land units walk into it and come out of the
	// one it is linked to. It uses EnergyUse only while it is linked.
	Teleporter bool

	// Hovers: a land unit that floats over water and lava too (nav.Hover).
	Hovers bool

	// ArmRate and ArmCost: a mobile launcher makes its own missiles, at ArmRate
	// metal a second, ArmCost each, while its Magazine has room.
	ArmRate, ArmCost float64

	Rocket         bool // orbital launcher (sim/liftoff.go): what it makes goes up on a rocket
	Holds          int  // unit cannon (sim/throw.go): it throws what it makes to its rally point, on any body, and holds this many
	Hidden         bool // a mine: enemies see it only within the MineVision of one of theirs
	MineVision     float64
	Lifetime       float64 // seconds until it drops out of the sky by itself (a drone), 0 = never
	Sub            bool    // a submarine: only torpedoes hit it, and enemies see it only within the Sonar of one of theirs
	Sonar          float64 // how far it finds submarines; ships that say nothing find them as far as they see (SonarRadius)
	Wall           bool    // nobody shoots at it by themselves while there is anything else
	NeedsGas       bool    // structure in orbit that must be over a gas giant
	NeedsMetalSpot bool    // structure must be placed on a planet metal spot
	// Upgrades is the structure this one may be built on top of, by the same
	// owner. The old one works until the new one is finished, and is then gone.
	Upgrades protocol.DefID
	// Becomes is the unit this structure turns into once finished: a titan is
	// built in place, by fabricators, and then walks away.
	Becomes protocol.DefID
	Weapon  Weapon // zero value = unarmed

	// Special (R3) is a second weapon that fires only on orders
	// (protocol.CmdSpecial, sim/special.go), one shot each. Zero = none.
	Special Weapon

	// Second is a weapon that works beside the main one, by itself: it picks its
	// own targets and fires in every direction, whatever the unit is doing (the
	// commander's anti-air missiles). Zero = none.
	Second Weapon

	// Blast (R3) is the explosion when it dies: like splash, but it hurts
	// friends too. Zero = none.
	Blast Blast

	// Fallout is what a death explosion leaves behind (sim/fallout.go). Zero = nothing.
	Fallout Fallout

	// Trigger marks a bomb on legs that goes off on orders (protocol.CmdDetonate), at what it was told
	// to attack, and on an attack-move once that is worth its price (sim/fallout.go), never for the
	// first enemy that happens to come by.
	Trigger bool

	// RadarSeen is the share of its usual range at which enemy radar finds this one; 0 = all of it.
	RadarSeen float64

	// Missiles (R8, sim/nuke.go). Ammo marks a def that is a missile: it is made
	// in a launcher and stays in it, and never stands on the map as a unit. A
	// launcher is a factory for missiles and holds up to
	// Magazine of them; its Special weapon fires one at a time. Intercept is
	// how far a launcher's own missiles shoot down enemy ones, by themselves.
	// Interplanetary marks a missile that flies to other bodies, and only to
	// those; the others stay on the one they are launched from. A launcher that
	// makes both kinds holds one missile at a time, of either.
	Ammo           bool
	Magazine       int
	Intercept      float64
	Interplanetary bool

	// Breaks marks a structure that destroys the planet it stands on, this many seconds
	// after it is finished (sim/planetbreak.go). Everybody sees it from its first stone.
	Breaks float64

	// Engine marks a structure that pushes the body it stands on out of its orbit and into another
	// one, together with as many more as that body takes (sim/ram.go).
	Engine bool

	// Announced marks a structure that every player sees and is told of, wherever they are,
	// from the moment its site is marked out (sim.unitVisibleTo, client/launchalert.go).
	Announced bool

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

	// Carries (sim/transport.go) is the radius of the biggest land unit this
	// transport can carry, one at a time. 0 = it carries nothing.
	Carries float64
}

// Weapon is a unit's single weapon (sim/combat.go). Range 0 means no weapon.
// Range is measured in 3D between unit centers and extended by the target's
// Radius, except that an air unit counts as being at the ground point under it
// (its altitude is ignored, G4): a bomber hits what is below it, and AA reach
// does not depend on CruiseAltitude.
type Weapon struct {
	Damage          float64            // per shot
	Range           float64            // world units
	Reload          float64            // seconds between shots
	ProjectileSpeed float64            // world units/s; 0 = hitscan (damage applies the tick it fires)
	TargetLayers    protocol.LayerMask // layers it can hit (R2: AA hits only air)

	// Splash (R2b) is the damage a hit deals to the enemies around it, on the
	// layers the weapon targets: all of it within SplashFull of the point of
	// impact, falling off linearly to nothing at SplashRadius. Distances run
	// to a unit's hit sphere, not its center. The unit that was hit takes
	// Damage instead. A shot that misses still bursts where it lands. Friendly
	// units are never hurt. A nuclear missile's Splash is a shockwave instead,
	// like a Blast: SplashFull means nothing there.
	Splash       float64
	SplashRadius float64
	SplashFull   float64

	// Arc (R2b) lobs the shot: it climbs to Arc times the distance to its aim
	// point halfway there, flying over whatever stands in between (0.25 is a
	// 45 degree shot, 0 a flat one). ProjectileSpeed is the speed over the
	// ground. Scatter is how far from its aim point a shot may land.
	Arc     float64
	Scatter float64

	// Homing is how fast a shot at an aircraft turns after it, in radians per second
	// (sim/homing.go); 0 = it flies where it was aimed. Shots at anything else always do.
	Homing float64

	// Fuse makes the shots flak: one that passes its target within Fuse of its hit
	// sphere goes off there, with its Splash, and so does one that gets to where it
	// was aimed.
	Fuse float64

	// Torpedo marks a weapon that runs along the surface of the water, until it
	// hits something or land. Only torpedoes hit submarines (Def.Sub), and Deep
	// weapons, whose splash reaches down there: nukes and death explosions.
	Torpedo bool
	Deep    bool

	// Stomp marks a weapon that goes off under its own unit, whatever it aims
	// at: only its splash reaches anybody. It needs no aiming.
	Stomp bool

	// Throws is the unit each shot becomes where it lands, instead of doing damage
	// (sim/throw.go). MetalPerShot is what it costs, out of the storage.
	Throws       protocol.DefID
	MetalPerShot float64

	// SelfDestruct marks a Stomp that its unit doesn't survive.
	SelfDestruct bool

	// Burst (R2b) is how many shots one trigger pull fires, BurstGap seconds
	// apart, before the Reload (0 and 1 both mean single shots).
	Burst    int
	BurstGap float64

	// EnergyPerShot (R4) is taken from the owner's stored energy for every
	// shot. Without that much in storage the weapon doesn't fire.
	EnergyPerShot float64

	// Muzzle (C1) is where shots leave the weapon, so they start at the
	// barrel tip rather than the unit's center. Zero = the unit's origin.
	Muzzle Muzzle
}

// Blast is a death explosion: a shockwave (sim/shockwave.go) that runs out to
// Radius. It does Damage most of the way, and nothing at the end. Speed is how fast it runs, in units per
// second, for one that isn't as fast as the others.
type Blast struct {
	Damage, Radius float64
	Speed          float64
}

// Fallout is the small sun that stays where something blew up: it does Damage per second to
// everybody within Radius in any direction, friends and aircraft too, for Seconds.
type Fallout struct {
	Damage, Radius, Seconds float64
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
	Raised  float64 // how far up the guns point at rest, radians
	Aft     bool    // there are the same guns as far astern of the origin, and they fire at what is behind
}

const deg = math.Pi / 180

// IDs used by sim code, in table order.
const (
	Commander protocol.DefID = "commander"

	MetalExtractor protocol.DefID = "metal_extractor"
	EnergyPlant    protocol.DefID = "energy_plant"
	DefenseTurret  protocol.DefID = "laser_tower"
	AATurret       protocol.DefID = "aa_turret"
	MetalStorage   protocol.DefID = "metal_storage"
	EnergyStorage  protocol.DefID = "energy_storage"
	Radar          protocol.DefID = "radar"
	Artillery      protocol.DefID = "artillery_turret"
	Teleporter     protocol.DefID = "teleporter"
	BotFactory     protocol.DefID = "bot_factory"
	VehicleFactory protocol.DefID = "vehicle_factory"
	AirFactory     protocol.DefID = "air_factory"
	NavalFactory   protocol.DefID = "naval_factory"

	BotFabricator protocol.DefID = "fab_bot"
	BotRaider     protocol.DefID = "assault_bot"
	BotHeavy      protocol.DefID = "artillery_bot"

	VehicleFabricator protocol.DefID = "fab_vehicle"
	VehicleAA         protocol.DefID = "aa_vehicle"
	VehicleTank       protocol.DefID = "light_tank"

	AirFabricator protocol.DefID = "fab_air"
	AirFighter    protocol.DefID = "fighter"
	AirBomber     protocol.DefID = "bomber"

	NavalFabricator protocol.DefID = "fab_ship"
	NavalFrigate    protocol.DefID = "frigate"
	NavalDestroyer  protocol.DefID = "destroyer"

	// Advanced (T2) land tier.
	AdvExtractor      protocol.DefID = "metal_extractor_adv"
	AdvPlant          protocol.DefID = "energy_plant_adv"
	AdvTurret         protocol.DefID = "laser_tower_adv"
	AdvBotFactory     protocol.DefID = "bot_factory_adv"
	AdvVehicleFactory protocol.DefID = "vehicle_factory_adv"

	AdvBotFabricator protocol.DefID = "fab_bot_adv"
	BotAssault       protocol.DefID = "assault_bot_adv"
	BotSniper        protocol.DefID = "sniper_bot"

	AdvVehicleFabricator protocol.DefID = "fab_vehicle_adv"
	VehicleAssault       protocol.DefID = "tank_adv"
	VehicleMortar        protocol.DefID = "mortar_tank"
	VehicleFlame         protocol.DefID = "flame_tank"

	// Advanced (T2) aircraft and ships, and the last two advanced turrets.
	AdvAATurret     protocol.DefID = "flak_cannon"
	AdvArtillery    protocol.DefID = "siege_cannon"
	AdvAirFactory   protocol.DefID = "air_factory_adv"
	AdvNavalFactory protocol.DefID = "naval_factory_adv"

	AdvAirFabricator protocol.DefID = "fab_air_adv"
	AirGunship       protocol.DefID = "gunship"
	AdvAirFighter    protocol.DefID = "fighter_adv"
	AdvAirBomber     protocol.DefID = "bomber_adv"

	AdvNavalFabricator protocol.DefID = "fab_ship_adv"
	NavalMissile       protocol.DefID = "missile_ship"
	NavalBattleship    protocol.DefID = "battleship"

	// The rest of the basic roster (R7).
	BotTesla       protocol.DefID = "bot_tesla"
	BotAA          protocol.DefID = "bot_aa"
	BotBomb        protocol.DefID = "bot_bomb"
	VehicleRaider  protocol.DefID = "attack_vehicle"
	VehicleInferno protocol.DefID = "tank_armor"
	VehicleScout   protocol.DefID = "land_scout"
	AirScout       protocol.DefID = "air_scout"
	NavalScout     protocol.DefID = "sea_scout"
	AdvRadar       protocol.DefID = "radar_adv"

	// Two more defences: against orbit, and at long range (R9).
	OrbitTurret  protocol.DefID = "anti_orbital_turret"
	MissileTower protocol.DefID = "missile_tower"

	// Missiles and their launchers (R8).
	NukeLauncher protocol.DefID = "nuke_launcher"
	AntiNuke     protocol.DefID = "anti_nuke_launcher"
	NukeMissile  protocol.DefID = "nuke_missile"    // the ICBM
	NukeAcross   protocol.DefID = "nuke_missile_ip" // the IPBM
	Interceptor  protocol.DefID = "interceptor"

	// Titans, and the frames they are built in (Def.Becomes).
	BotTitan          protocol.DefID = "titan_bot"
	VehicleTitan      protocol.DefID = "titan_vehicle"
	AirTitan          protocol.DefID = "titan_air"
	BotTitanFrame     protocol.DefID = "titan_bot_frame"
	VehicleTitanFrame protocol.DefID = "titan_vehicle_frame"
	AirTitanFrame     protocol.DefID = "titan_air_frame"
	OrbitalTitan      protocol.DefID = "titan_orbital"
	OrbitalTitanFrame protocol.DefID = "titan_orbital_frame"
	PlanetBreaker     protocol.DefID = "titan_structure"
	PlanetEngine      protocol.DefID = "planet_engine"

	OrbitalLauncher protocol.DefID = "orbital_launcher"
	OrbitalFighter  protocol.DefID = "orbital_fighter"
	OrbitalLaser    protocol.DefID = "orbital_laser"
	OrbitalLander   protocol.DefID = "orbital_lander"

	OrbitalTransport protocol.DefID = "orbital_transport"

	// More of PA's orbital layer: eyes, power, and what is built up there.
	OrbitalProbe    protocol.DefID = "orbital_probe"
	RadarSat        protocol.DefID = "orbital_radar"
	AdvRadarSat     protocol.DefID = "orbital_radar_adv"
	SolarArray      protocol.DefID = "solar_array"
	OrbitalFab      protocol.DefID = "fab_orbital"
	OrbitalFactory  protocol.DefID = "orbital_factory"
	OrbitalPlatform protocol.DefID = "orbital_platform"
	OrbitalRailgun  protocol.DefID = "orbital_railgun"
	OrbitalWarship  protocol.DefID = "orbital_battleship"
	GasRig          protocol.DefID = "gas_rig"

	// The bots that heal the army (TT-5).
	BotMender    protocol.DefID = "fab_bot_combat"
	AdvBotMender protocol.DefID = "fab_bot_combat_adv"

	// More of the ground roster (TT-6).
	Wall          protocol.DefID = "wall"
	LightTurret   protocol.DefID = "laser_tower_light"
	Jammer        protocol.DefID = "radar_jammer"
	VehicleJammer protocol.DefID = "tank_jammer"
	VehicleFlak   protocol.DefID = "tank_flak"
	VehicleNuke   protocol.DefID = "tank_nuke"
	BotAdjutant   protocol.DefID = "support_commander"
	BotBurner     protocol.DefID = "bot_burner"

	// More aircraft, a repair barge and a missile bot (TT-7).
	AirTransport protocol.DefID = "air_transport"
	AirSolar     protocol.DefID = "solar_drone"
	AirStrafer   protocol.DefID = "strafer"
	AirMissile   protocol.DefID = "bomber_missile"
	AirMender    protocol.DefID = "support_platform"
	NavalMender  protocol.DefID = "fab_barge"
	BotMissile   protocol.DefID = "bot_missile"

	// Mines and thrown units (TT-9).
	Mine       protocol.DefID = "land_mine"
	Lob        protocol.DefID = "unit_lobber"
	UnitCannon protocol.DefID = "unit_cannon"

	// What hovers over land, water and lava (TT-11).
	VehicleHover protocol.DefID = "tank_hover"
	NavalHover   protocol.DefID = "hover_ship"
	VehicleWard  protocol.DefID = "tank_anti_nuke"
	BotSwarm     protocol.DefID = "bot_nanoswarm"

	// Under water (TT-12).
	NavalSub        protocol.DefID = "attack_sub"
	NavalNukeSub    protocol.DefID = "nuclear_sub"
	TorpedoTower    protocol.DefID = "torpedo_launcher"
	AdvTorpedoTower protocol.DefID = "torpedo_launcher_adv"

	// A carrier and what it launches (TT-13).
	NavalCarrier protocol.DefID = "drone_carrier"
	Drone        protocol.DefID = "drone"
)

// structureMenu is what the commander and every fabricator can build.
var structureMenu = []protocol.DefID{
	MetalExtractor, EnergyPlant, MetalStorage, EnergyStorage, DefenseTurret, AATurret,
	BotFactory, VehicleFactory, AirFactory, NavalFactory,
	OrbitalLauncher, OrbitTurret, LightTurret, Wall, Lob, TorpedoTower,
}

// commanderMenu is what the commander can build: as in PA teleporters too, but
// neither radar nor artillery. In its menu the teleporter has no key, because D
// is its Uber Cannon's (client, buildmenu.go).
var commanderMenu = append(slices.Clone(structureMenu), Teleporter)

// fabMenu is what every fabricator can build.
var fabMenu = append(slices.Clone(structureMenu), Radar, Artillery, Teleporter)

// Advanced (T2) factories: a basic fabricator can build its own class's, and
// that factory makes the advanced fabricator, which builds everything a basic
// one does plus the advanced structures.
var advStructures = []protocol.DefID{AdvExtractor, AdvPlant, AdvTurret, AdvAATurret, AdvArtillery, MissileTower, AdvRadar, NukeLauncher, AntiNuke, Jammer, UnitCannon, AdvTorpedoTower, PlanetBreaker, PlanetEngine}

// orbitalMenu is what the Orbital Launcher sends up, and the Orbital Factory
// makes too, beside the big satellites. PA leaves the Laser Satellite to the
// factory; here the launcher keeps it.
var orbitalMenu = []protocol.DefID{OrbitalFighter, OrbitalLaser, OrbitalLander, OrbitalTransport, OrbitalProbe, RadarSat, OrbitalFab}

func menu(base []protocol.DefID, more ...protocol.DefID) []protocol.DefID {
	return append(slices.Clone(base), more...)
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
	surface   = protocol.MaskOf(land, naval)
	anyLayer  = protocol.MaskOf(land, naval, air)
	airOnly   = protocol.MaskOf(air)
	navalOnly = protocol.MaskOf(naval)

	orbitalOnly = protocol.MaskOf(orbital)
)

// Movement handling: on legs or in the air a full reversal takes half a second,
// and a move order ends half a unit from its target.
const (
	turnStd = 2 * math.Pi
	// PA's turn rates for what drives or swims, as parts of a full turn a second,
	// at most half of one.
	turnHalf    = math.Pi
	turnThird   = 2 * math.Pi / 3
	turnQuarter = math.Pi / 2
	turnSixth   = math.Pi / 3
	turnEighth  = math.Pi / 4
	arriveStd   = 0.5

	// airCruise is the cruise altitude of every air unit today (G4: ~2.3x the
	// old global 30, so air reads clearly above ground units). 75 (2.5x) was
	// tried, but over the highest possible ground (+6% relief = 530 on a 500
	// planet) it left air only 45 below the orbital layer (650); 70 keeps 50.
	// transferStd is how fast every satellite flies between two planets.
	transferStd = 150.0

	airCruise = 31.5 // AT2: 45% of the old 70, matching the lowered atmosphere layers
)

// Where the unit cannon's barrel tips, above the ground, and how long it is from
// there to the muzzle; and how far up it rests. Match them to its model (lookgen.UnitCannon).
const (
	CannonPivot  = 0.96 * 16
	CannonBarrel = 1.62 * 16
	CannonRaised = 54.5 * math.Pi / 180
)

// AirCruise is the standard air def's CruiseAltitude. On a body with an
// atmosphere (AT1) the sim scales every air def's CruiseAltitude by
// (body air altitude / AirCruise); on an airless body it is used as is.
const AirCruise = airCruise

// orbitEyes divides VisionScale out of a vision radius taken straight from PA.
const orbitEyes = VisionScale

func cost(m, e float64) protocol.Cost { return protocol.Cost{Metal: m, Energy: e} }

// All is the definitions table, in a fixed order (menus and catalogs follow it).
var All = []Def{
	// Commander: PA's HP, speed, build arm, economy, main gun (160 DPS, range
	// 100, ground and sea), Uber Cannon, anti-air missiles and death explosion (R3).
	{
		ID: Commander, Name: "Commander", Kind: unit, Layer: land, Chassis: protocol.ChassisSphere,
		Radius: 9, MaxHealth: 12500, Speed: 8, TurnRate: turnHalf, Accel: 16, ArriveDist: arriveStd,
		Cost:      cost(0, 0), // never built
		BuildRate: 30, BuildRange: 45, Builds: commanderMenu, EnergyPerMetal: 58,
		Production: cost(20, 2000),
		Storage:    cost(1500, 45000),
		Weapon:     Weapon{Damage: 80, Range: 100, Reload: 0.5, ProjectileSpeed: 160, TargetLayers: surface, Muzzle: Muzzle{Height: 6.75, Forward: 6.75, Side: 7}},
		Special: Weapon{Damage: 700, Range: 100, Reload: 4, ProjectileSpeed: 100, TargetLayers: anyLayer, Splash: 700, SplashRadius: 20, SplashFull: 5, EnergyPerShot: 10000,
			Muzzle: Muzzle{Height: 6.75, Forward: 6.75, Side: 7}},
		Second: Weapon{Damage: 200, Range: 150, Reload: 0.5, ProjectileSpeed: 150, Homing: 360 * deg, TargetLayers: airOnly, Splash: 10, SplashRadius: 1.5, SplashFull: 0.75,
			Muzzle: Muzzle{Height: 15.5, Side: 6.5}},
		Blast:        Blast{Damage: 3000, Radius: 130},
		SightRange:   130, // 1.3 × range: how far it engages (ASKS: sight ranges)
		VisionRadius: 150, // PA commander vision_radius (PA_UNITS §2), before VisionScale
	},

	// Structures (commander/fabricator menu): PA cost, HP and output.
	{
		ID: MetalExtractor, Name: "Metal Extractor", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "m",
		Radius: 6, MaxHealth: 1000, Cost: cost(170, 0),
		Production: cost(7, 0), NeedsMetalSpot: true,
		VisionRadius: 75,
	},
	{
		ID: EnergyPlant, Name: "Energy Plant", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "e",
		Radius: 8, MaxHealth: 1000, Cost: cost(400, 0),
		Production:   cost(0, 600), // PA plants store nothing
		VisionRadius: 100,
	},
	// Storage: PA's cost, HP and capacity (palobby economy table, BAL-1):
	// +20,000 metal, +300,000 energy.
	{
		ID: MetalStorage, Name: "Metal Storage", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "k",
		Radius: 7, MaxHealth: 3500, Cost: cost(450, 0),
		Storage:      cost(20000, 0),
		VisionRadius: 100,
	},
	{
		ID: EnergyStorage, Name: "Energy Storage", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "y", // G14: was "p", now Patrol
		Radius: 7, MaxHealth: 3500, Cost: cost(450, 0),
		Storage:      cost(0, 300000),
		VisionRadius: 100,
	},
	// Laser Tower = PA Laser Defense Tower (350 m, 1500 HP, 150 DPS, range 110).
	{
		ID: DefenseTurret, Name: "Laser Tower", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "t",
		Radius: 6, MaxHealth: 1500, Cost: cost(350, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 150, Range: 110, Reload: 1, ProjectileSpeed: 200, TargetLayers: surface, Muzzle: Muzzle{Height: 6.3, Forward: 7.5}},
		SightRange:   143,
		VisionRadius: 130,
	},
	// AA Turret = PA Galata (225 m, 1000 HP, 100 DPS, range 150, air only).
	{
		ID: AATurret, Name: "AA Turret", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "g",
		Radius: 6, MaxHealth: 1000, Cost: cost(225, 0),
		Turreted:   true,
		Weapon:     Weapon{Damage: 50, Range: 150, Reload: 0.5, ProjectileSpeed: 200, Homing: 720 * deg, TargetLayers: airOnly, Muzzle: Muzzle{Height: 6.3, Forward: 7.5, Raised: 30 * deg}},
		SightRange: 195,
	},
	// Radar = PA T1 Radar (200 m, 500 HP, radar 450, 150 energy/s).
	{
		ID: Radar, Name: "Radar", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "r",
		Radius: 6, MaxHealth: 500, Cost: cost(200, 0),
		RadarRadius: 450, EnergyUse: 150, VisionRadius: 100,
	},
	// Artillery Turret = PA Pelter (900 m, 1000 HP, 60 DPS, range 240): slow
	// shells that take 1,000 energy each. It outranges everything a T1 army has.
	{
		ID: Artillery, Name: "Artillery Turret", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "u",
		Radius: 8, MaxHealth: 1000, Cost: cost(900, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 300, Range: 240, Reload: 5, ProjectileSpeed: 150, TargetLayers: surface, Splash: 300, SplashRadius: 12, SplashFull: 2,
			Arc: 0.25, EnergyPerShot: 1000, Muzzle: Muzzle{Height: 13.3, Forward: 8.1, Raised: 40 * deg}},
		SightRange: 240, VisionRadius: 100,
	},
	// Factories = PA T1 factories (600 m, 6000 HP, rate 15; naval 20).
	// Teleporter = PA's (1000 m, 7000 HP, 1000 energy/s while linked).
	{
		ID: Teleporter, Name: "Teleporter", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "d",
		Radius: 15, MaxHealth: 7000, Cost: cost(1000, 0),
		Teleporter: true, EnergyUse: 1000, VisionRadius: 100,
	},
	{
		ID: BotFactory, Name: "Bot Factory", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "o",
		Radius: 14, MaxHealth: 6000, Cost: cost(600, 0), BuildRate: 15, EnergyPerMetal: 45,
		Builds:       []protocol.DefID{BotFabricator, BotRaider, BotHeavy, BotTesla, BotAA, BotBomb, BotMender},
		VisionRadius: 100,
	},
	{
		ID: VehicleFactory, Name: "Vehicle Factory", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "v",
		Radius: 15, MaxHealth: 6000, Cost: cost(600, 0), BuildRate: 15, EnergyPerMetal: 45,
		Builds:       []protocol.DefID{VehicleFabricator, VehicleAA, VehicleTank, VehicleRaider, VehicleInferno, VehicleHover, VehicleScout},
		VisionRadius: 100,
	},
	{
		ID: AirFactory, Name: "Air Factory", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "i",
		Radius: 15, MaxHealth: 6000, Cost: cost(600, 0), BuildRate: 15, EnergyPerMetal: 45,
		Builds:       []protocol.DefID{AirFabricator, AirFighter, AirBomber, AirScout, AirTransport, AirSolar},
		VisionRadius: 100,
	},
	{
		ID: NavalFactory, Name: "Naval Factory", Kind: structure, Layer: naval,
		Chassis: protocol.ChassisBlock, Hotkey: "n",
		Radius: 16, MaxHealth: 6000, Cost: cost(600, 0), BuildRate: 20, EnergyPerMetal: 40,
		Builds:       []protocol.DefID{NavalFabricator, NavalFrigate, NavalDestroyer, NavalSub, NavalScout, NavalMender},
		VisionRadius: 100,
	},

	// Advanced structures = PA's T2 Metal Extractor (1800 m, +18), T2 Energy
	// Plant (2800 m, +6000) and Advanced Laser Defense Tower (900 m, 750 DPS).
	{
		ID: AdvExtractor, Name: "Advanced Extractor", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "x",
		Radius: 6, MaxHealth: 3000, Cost: cost(1800, 0),
		Production: cost(18, 0), NeedsMetalSpot: true, Upgrades: MetalExtractor,
		VisionRadius: 75,
	},
	{
		ID: AdvPlant, Name: "Advanced Energy Plant", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "z",
		Radius: 12, MaxHealth: 3000, Cost: cost(2800, 0),
		Production:   cost(0, 6000),
		VisionRadius: 100,
	},
	{
		ID: AdvTurret, Name: "Advanced Laser Tower", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "h",
		Radius: 8, MaxHealth: 4000, Cost: cost(900, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 225, Range: 120, Reload: 0.3, ProjectileSpeed: 300, TargetLayers: surface, Muzzle: Muzzle{Height: 10.65, Forward: 11.05}},
		SightRange:   156,
		VisionRadius: 130,
	},
	// Flak Cannon = PA's (900 m, 2000 HP, 192 DPS before splash): four 40
	// damage bursts at a time, one 160 burst here.
	{
		ID: AdvAATurret, Name: "Flak Cannon", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  8, MaxHealth: 2000, Cost: cost(900, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 160, Range: 120, Reload: 0.85, ProjectileSpeed: 400, Homing: 3600 * deg, Fuse: 5, TargetLayers: airOnly, Splash: 160, SplashRadius: 20, SplashFull: 5,
			Muzzle: Muzzle{Height: 13.4, Forward: 8, Side: 3, Raised: 30 * deg}},
		SightRange:   156,
		VisionRadius: 155,
	},
	// Siege Cannon = PA Holkins (10,000 m, 5000 HP): one shell of 5000 every
	// 15 s, 600 away, for 37,500 energy.
	{
		ID: AdvArtillery, Name: "Siege Cannon", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "j",
		Radius: 13, MaxHealth: 5000, Cost: cost(10000, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 5000, Range: 600, Reload: 15, ProjectileSpeed: 150, TargetLayers: surface, Splash: 5000, SplashRadius: 20, SplashFull: 5, Scatter: 2,
			Arc: 0.25, EnergyPerShot: 37500, Muzzle: Muzzle{Height: 23.3, Forward: 11.7, Raised: 42 * deg}},
		SightRange: 600, VisionRadius: 100,
	},
	// Advanced factories = PA's T2 factories (4800 m, 30,000 HP, rate 45).
	// They make the basic units of their class too.
	{
		ID: AdvBotFactory, Name: "Advanced Bot Factory", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "b",
		Radius: 18, MaxHealth: 30000, Cost: cost(4800, 0), BuildRate: 45, EnergyPerMetal: 33.3,
		Builds:       []protocol.DefID{AdvBotFabricator, BotAssault, BotSniper, BotMissile, AdvBotMender, BotAdjutant, BotSwarm, BotBurner, BotFabricator, BotRaider, BotHeavy, BotTesla, BotAA, BotBomb, BotMender},
		VisionRadius: 110,
	},
	{
		ID: AdvVehicleFactory, Name: "Advanced Vehicle Factory", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "b",
		Radius: 19, MaxHealth: 30000, Cost: cost(4800, 0), BuildRate: 45, EnergyPerMetal: 33.3,
		Builds:       []protocol.DefID{AdvVehicleFabricator, VehicleAssault, VehicleMortar, VehicleFlame, VehicleFlak, VehicleJammer, VehicleNuke, VehicleWard, VehicleFabricator, VehicleAA, VehicleTank, VehicleRaider, VehicleInferno, VehicleHover, VehicleScout},
		VisionRadius: 100,
	},

	{
		ID: AdvAirFactory, Name: "Advanced Air Factory", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "b",
		Radius: 19, MaxHealth: 30000, Cost: cost(4800, 0), BuildRate: 45, EnergyPerMetal: 33.3,
		Builds:       []protocol.DefID{AdvAirFabricator, AirGunship, AdvAirFighter, AdvAirBomber, AirStrafer, AirMissile, AirMender, AirFabricator, AirFighter, AirBomber, AirScout, AirTransport, AirSolar},
		VisionRadius: 100,
	},
	{
		ID: AdvNavalFactory, Name: "Advanced Naval Factory", Advanced: true, Kind: structure, Layer: naval,
		Chassis: protocol.ChassisBlock, Hotkey: "b",
		Radius: 23, MaxHealth: 30000, Cost: cost(4800, 0), BuildRate: 60, EnergyPerMetal: 29.2,
		Builds:       []protocol.DefID{AdvNavalFabricator, NavalMissile, NavalBattleship, NavalNukeSub, NavalCarrier, NavalHover, NavalFabricator, NavalFrigate, NavalDestroyer, NavalSub, NavalScout, NavalMender},
		VisionRadius: 100,
	},

	// Bots (sphere, land). PA: Fabrication Bot, Dox, Grenadier.
	{
		ID: BotFabricator, Name: "Rigger", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "c",
		Radius: 4, MaxHealth: 50, Speed: 16, TurnRate: turnStd, Accel: 64, ArriveDist: arriveStd, Cost: cost(150, 0),
		BuildRate: 7, BuildRange: 45, Builds: menu(fabMenu, AdvBotFactory), EnergyPerMetal: 75,
		VisionRadius: 100,
	},
	{
		ID: BotRaider, Name: "Scrapper", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "r",
		Radius: 3, MaxHealth: 40, Speed: 20, TurnRate: turnStd, Accel: 80, ArriveDist: arriveStd, Cost: cost(45, 0),
		Weapon:       Weapon{Damage: 9, Range: 75, Reload: 0.5, ProjectileSpeed: 150, TargetLayers: surface, Muzzle: Muzzle{Height: 3.6, Forward: 3.15, Side: 1.2}},
		SightRange:   98,
		VisionRadius: 105,
	},
	// Lobber = PA Grenadier: two 60-damage shells every 2 s, 80 units/s, lobbed
	// over whatever is in the way. PA lists 15 area damage within 2 for them.
	{
		ID: BotHeavy, Name: "Lobber", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "h",
		Radius: 5, MaxHealth: 80, Speed: 12, TurnRate: turnStd, Accel: 48, ArriveDist: arriveStd, Cost: cost(100, 0),
		Weapon:       Weapon{Damage: 60, Range: 140, Reload: 1, ProjectileSpeed: 80, TargetLayers: surface, Splash: 15, SplashRadius: 2, Arc: 0.25, Muzzle: Muzzle{Height: 5.9, Forward: 5, Side: 3.5}},
		SightRange:   167, // as far as it sees
		VisionRadius: 100,
	},

	// Vehicles (box, land). PA: Fabrication Vehicle, Spinner, Ant.
	{
		ID: VehicleFabricator, Name: "Wrench", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "c",
		Radius: 5, MaxHealth: 150, Speed: 12, TurnRate: turnHalf, Accel: 15, Brake: 30, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(200, 0),
		BuildRate: 11, BuildRange: 45, Builds: menu(fabMenu, AdvVehicleFactory), EnergyPerMetal: 64,
		VisionRadius: 100,
	},
	{
		ID: VehicleAA, Name: "Skyhook", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "r",
		Radius: 5, MaxHealth: 160, Speed: 10, TurnRate: turnHalf, Accel: 12.5, Brake: 25, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(150, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 30, Range: 130, Reload: 0.5, ProjectileSpeed: 200, Homing: 720 * deg, TargetLayers: airOnly, Muzzle: Muzzle{Height: 3.6, Pivot: -1.75, Forward: 5.25, Raised: 28 * deg}},
		SightRange:   167,
		VisionRadius: 100,
	},
	{
		ID: VehicleTank, Name: "Bulwark", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "h",
		Radius: 6, MaxHealth: 250, Speed: 10, TurnRate: turnThird, Accel: 12.5, Brake: 25, TurnAccel: 8, ArriveDist: arriveStd, Cost: cost(150, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 57.5, Range: 100, Reload: 1.25, ProjectileSpeed: 160, TargetLayers: surface, Muzzle: Muzzle{Height: 5, Pivot: -0.9, Forward: 8.1}},
		SightRange:   130,
		VisionRadius: 100,
	},

	// Advanced bots. PA: Advanced Fabrication Bot, Slammer, Gil-E.
	{
		ID: AdvBotFabricator, Name: "Foreman", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "e",
		Radius: 5, MaxHealth: 150, Speed: 16, TurnRate: turnStd, Accel: 64, ArriveDist: arriveStd, Cost: cost(1800, 0),
		BuildRate: 45, BuildRange: 45, Builds: menu(fabMenu, append(slices.Clone(advStructures), AdvBotFactory, BotTitanFrame)...), EnergyPerMetal: 40,
		VisionRadius: 100,
	},
	// Slammer: PA fires 60 six times a second; 72 five times is the same. Its
	// torpedoes reach 160 there, twice as far as it sees; here 85.
	{
		ID: BotAssault, Name: "Mauler", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "m",
		Radius: 5, MaxHealth: 360, Speed: 14, TurnRate: turnStd, Accel: 56, ArriveDist: arriveStd, Cost: cost(500, 0),
		Weapon:       Weapon{Damage: 72, Range: 110, Reload: 0.2, ProjectileSpeed: 150, TargetLayers: surface, Muzzle: Muzzle{Height: 4.9, Forward: 5.8, Side: 4.2}},
		Second:       Weapon{Damage: 250, Range: 85, Reload: 1.35, ProjectileSpeed: 75, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   141, // all it sees
		VisionRadius: 85,
	},
	// Gil-E: 600 damage every 5 s from 200 away, aircraft too. PA's shell
	// flies at 1000, faster than anything can move out of the way.
	{
		ID: BotSniper, Name: "Longshot", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "l",
		Radius: 4.5, MaxHealth: 150, Speed: 12, TurnRate: turnStd, Accel: 48, ArriveDist: arriveStd, Cost: cost(800, 0),
		Weapon:       Weapon{Damage: 600, Range: 200, Reload: 5, ProjectileSpeed: 1000, TargetLayers: anyLayer, Muzzle: Muzzle{Height: 7.45, Forward: 7, Side: 1.6}},
		SightRange:   260,
		VisionRadius: 200,
	},

	// Advanced vehicles. PA: Advanced Fabrication Vehicle, Leveler, Sheller,
	// Vanguard.
	{
		ID: AdvVehicleFabricator, Name: "Gantry", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "e",
		Radius: 6.5, MaxHealth: 400, Speed: 12, TurnRate: turnHalf, Accel: 12, Brake: 24, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(2025, 0),
		BuildRate: 60, BuildRange: 45, Builds: menu(fabMenu, append(slices.Clone(advStructures), AdvVehicleFactory, VehicleTitanFrame)...), EnergyPerMetal: 37.5,
		VisionRadius: 100,
	},
	// Leveler: two 250 shells a second, one after the other here.
	{
		ID: VehicleAssault, Name: "Warhammer", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "m",
		Radius: 7.5, MaxHealth: 1300, Speed: 10, TurnRate: turnSixth, Accel: 10, Brake: 20, TurnAccel: 2.5, ArriveDist: arriveStd, Cost: cost(800, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 250, Range: 120, Reload: 0.5, ProjectileSpeed: 160, TargetLayers: surface, Splash: 250, SplashRadius: 3, SplashFull: 1, Muzzle: Muzzle{Height: 6.65, Pivot: -1.05, Forward: 10.45, Side: 1.5}},
		SightRange:   156,
		VisionRadius: 100,
	},
	// Sheller: a mortar that outranges the Artillery Turret, and sees 167.
	{
		ID: VehicleMortar, Name: "Siegebreaker", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "g",
		Radius: 7.5, MaxHealth: 125, Speed: 10, TurnRate: turnSixth, Accel: 10, Brake: 20, TurnAccel: 2.5, ArriveDist: arriveStd, Cost: cost(1200, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 400, Range: 260, Reload: 4, ProjectileSpeed: 140, TargetLayers: surface, Splash: 300, SplashRadius: 15, SplashFull: 1,
			Arc: 0.25, Muzzle: Muzzle{Height: 11.5, Pivot: -1.2, Forward: 5, Raised: 45 * deg}},
		SightRange:   260,
		VisionRadius: 100,
	},
	// Vanguard: slow, very tough, and deadly up close.
	{
		ID: VehicleFlame, Name: "Juggernaut", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "j",
		Radius: 9, MaxHealth: 5000, Speed: 10, TurnRate: turnHalf, Accel: 10, Brake: 20, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(1500, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 1000, Range: 50, Reload: 1, ProjectileSpeed: 100, TargetLayers: surface, Splash: 1000, SplashRadius: 10, SplashFull: 1, Muzzle: Muzzle{Height: 6.2, Forward: 9.1}},
		SightRange:   90,
		VisionRadius: 100,
	},

	// Air (cone, air). PA: Fabrication Aircraft, Hummingbird, Bumblebee.
	{
		ID: AirFabricator, Name: "Hoverwright", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "c",
		Radius: 4, MaxHealth: 100, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(225, 0),
		BuildRate: 9, BuildRange: 45, Builds: menu(fabMenu, AdvAirFactory), EnergyPerMetal: 89,
		VisionRadius: 100,
	},
	{
		ID: AirFighter, Name: "Kite", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "r",
		Radius: 4, MaxHealth: 120, Speed: 90, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(220, 0),
		Weapon:       Weapon{Damage: 40, Range: 100, Reload: 0.5, ProjectileSpeed: 0, TargetLayers: airOnly, Muzzle: Muzzle{Height: 2.4, Forward: 4.4}},
		SightRange:   150, // as far as it sees
		VisionRadius: 150,
	},
	// Anvil = PA Bumblebee: a stick of 6 bombs, 75 damage and 50 splash each,
	// 7.5 a second (0.15 s is the nearest whole tick), then 4.25 s to reload.
	{
		ID: AirBomber, Name: "Anvil", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "h",
		Radius: 6, MaxHealth: 100, Speed: 75, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Passes: true, Cost: cost(320, 0),
		Weapon:       Weapon{Damage: 75, Range: 50, Reload: 4.25, ProjectileSpeed: 80, TargetLayers: surface, Splash: 50, SplashRadius: 12, SplashFull: 1, Scatter: 6, Burst: 6, BurstGap: 0.15, EnergyPerShot: 75, Muzzle: Muzzle{Height: 1.5}},
		SightRange:   65,
		VisionRadius: 200,
	},

	// Advanced aircraft. PA: Advanced Fabrication Aircraft, Kestrel, Phoenix,
	// Wyrm.
	{
		ID: AdvAirFabricator, Name: "Skywright", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "e",
		Radius: 6, MaxHealth: 100, Speed: 35, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(2200, 0),
		BuildRate: 54, BuildRange: 45, Builds: menu(fabMenu, append(slices.Clone(advStructures), AdvAirFactory, AirTitanFrame)...), EnergyPerMetal: 41.7,
		VisionRadius: 100,
	},
	// Kestrel: two guns of 80 DPS each.
	{
		ID: AirGunship, Name: "Vulture", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "g",
		Radius: 6, MaxHealth: 300, Speed: 60, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(800, 0),
		Weapon:       Weapon{Damage: 40, Range: 60, Reload: 0.25, ProjectileSpeed: 150, TargetLayers: surface, Muzzle: Muzzle{Height: 3, Forward: 6.3, Side: 2.6}},
		SightRange:   100,
		VisionRadius: 100,
	},
	{
		ID: AdvAirFighter, Name: "Falcon", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "m",
		Radius: 5, MaxHealth: 240, Speed: 80, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(820, 0),
		CanTransfer: true, TransferSpeed: transferStd, // the one aircraft in PA that does
		Weapon:       Weapon{Damage: 135, Range: 120, Reload: 0.3, ProjectileSpeed: 0, TargetLayers: airOnly, Muzzle: Muzzle{Height: 3.2, Forward: 5.05, Side: 1.8}},
		SightRange:   156,
		VisionRadius: 150,
	},
	// Wyrm: six bombs of 2500 a second apart, then 3 s to reload.
	{
		ID: AdvAirBomber, Name: "Stormcrow", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "l",
		Radius: 11, MaxHealth: 3000, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Passes: true, Cost: cost(3300, 0),
		Weapon: Weapon{Damage: 2500, Range: 50, Reload: 4, ProjectileSpeed: 80, TargetLayers: surface, Splash: 2500, SplashRadius: 20, SplashFull: 5, Scatter: 6,
			Burst: 6, BurstGap: 1, EnergyPerShot: 750, Muzzle: Muzzle{Height: 3.75}},
		SightRange:   65,
		VisionRadius: 200,
	},

	// Naval (flat box, naval). PA: Fabrication Ship, Narwhal, Orca.
	{
		ID: NavalFabricator, Name: "Shipwright", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "c",
		Radius: 6, MaxHealth: 150, Speed: 12, TurnRate: turnThird, Accel: 6, Brake: 8, TurnAccel: 2, ArriveDist: arriveStd, Cost: cost(200, 0),
		BuildRate: 14, BuildRange: 45, Builds: menu(fabMenu, AdvNavalFactory), EnergyPerMetal: 57.1,
		VisionRadius: 100,
	},
	// Sentinel: PA's Narwhal has cannon + AA + torpedoes (~217 DPS total);
	// with one weapon slot it gets one gun that hits everything, at about
	// the cannon's share of that DPS.
	{
		ID: NavalFrigate, Name: "Sentinel", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "r",
		Radius: 7, MaxHealth: 750, Speed: 12, TurnRate: turnSixth, Accel: 6, Brake: 8, TurnAccel: 1, ArriveDist: arriveStd, Cost: cost(450, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 100, Range: 130, Reload: 1, ProjectileSpeed: 220, Homing: 720 * deg, TargetLayers: anyLayer, Muzzle: Muzzle{Height: 2.7, Pivot: 3.15, Forward: 3.85}},
		Second:       Weapon{Damage: 200, Range: 150, Reload: 2.5, ProjectileSpeed: 50, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   169,
		VisionRadius: 180,
	},
	{
		ID: NavalDestroyer, Name: "Cutlass", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "h",
		Radius: 10, MaxHealth: 1500, Speed: 12, TurnRate: turnEighth, Accel: 4.8, Brake: 6, TurnAccel: 0.8, ArriveDist: arriveStd, Cost: cost(600, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 300, Range: 180, Reload: 2.5, ProjectileSpeed: 180, TargetLayers: surface, Muzzle: Muzzle{Height: 4, Pivot: 5.5, Forward: 5.5, Aft: true}},
		SightRange:   234,
		VisionRadius: 180,
	},

	// Advanced ships. PA: Advanced Fabrication Ship, Stingray, Leviathan.
	{
		ID: AdvNavalFabricator, Name: "Dockmaster", Advanced: true, Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "e",
		Radius: 8, MaxHealth: 600, Speed: 10, TurnRate: turnQuarter, Accel: 4, Brake: 5, TurnAccel: 1.5, ArriveDist: arriveStd, Cost: cost(2400, 0),
		BuildRate: 80, BuildRange: 45, Builds: menu(fabMenu, append(slices.Clone(advStructures), AdvNavalFactory)...), EnergyPerMetal: 31.2,
		VisionRadius: 100,
	},
	// Stingray: its big missile (1000 every 4 s, 260 away) hits everything up
	// to orbit, and it carries a radar. Its rack of anti-air missiles fires four a
	// second by itself; its few missiles against what is in orbit are left out.
	{
		ID: NavalMissile, Name: "Tempest", Advanced: true, Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "m",
		Radius: 13, MaxHealth: 3000, Speed: 11, TurnRate: turnEighth, Accel: 3.7, Brake: 4.4, TurnAccel: 0.5, ArriveDist: arriveStd, Cost: cost(3200, 0),
		Turreted:    true,
		Weapon:      Weapon{Damage: 1000, Range: 260, Reload: 4, ProjectileSpeed: 260, TargetLayers: anyLayer | orbitalOnly, Muzzle: Muzzle{Height: 11.4, Pivot: 5.45, Forward: 7, Side: 2, Raised: 26 * deg}},
		Second:      Weapon{Damage: 200, Range: 150, Reload: 0.25, ProjectileSpeed: 250, Homing: 360 * deg, TargetLayers: airOnly, Splash: 10, SplashRadius: 1.5, SplashFull: 0.75, Muzzle: Muzzle{Height: 11}},
		SightRange:  338,
		RadarRadius: 350, VisionRadius: 250,
	},
	// Leviathan: four turrets of three 200 damage guns, a salvo every 5 s.
	{
		ID: NavalBattleship, Name: "Dreadnought", Advanced: true, Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "b",
		Radius: 17, MaxHealth: 6000, Speed: 11, TurnRate: turnEighth, Accel: 3.1, Brake: 3.7, TurnAccel: 0.5, ArriveDist: arriveStd, Cost: cost(4800, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 200, Range: 400, Reload: 3.35, ProjectileSpeed: 150, TargetLayers: surface, Splash: 200, SplashRadius: 7, SplashFull: 2, Scatter: 4,
			Arc: 0.15, Burst: 12, BurstGap: 0.15, Muzzle: Muzzle{Height: 8.1, Pivot: 9.2, Forward: 12, Side: 2.5, Aft: true}},
		SightRange:   400,
		VisionRadius: 200,
	},

	// The rest of the basic roster (R7). PA: Spark, Stinger, Boom, Stryker,
	// Inferno, Skitter, Firefly, Piranha.
	{
		ID: BotTesla, Name: "Arclight", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "z",
		Radius: 4.5, MaxHealth: 130, Speed: 14, TurnRate: turnStd, Accel: 56, ArriveDist: arriveStd, Cost: cost(105, 0),
		Weapon: Weapon{Damage: 160, Range: 67.5, Reload: 2, ProjectileSpeed: 180, TargetLayers: surface, Splash: 60, SplashRadius: 10, SplashFull: 5, EnergyPerShot: 200,
			Muzzle: Muzzle{Height: 5, Forward: 5.1}},
		SightRange:   88,
		VisionRadius: 120,
	},
	{
		ID: BotAA, Name: "Needler", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "v",
		Radius: 3.5, MaxHealth: 55, Speed: 18, TurnRate: turnStd, Accel: 72, ArriveDist: arriveStd, Cost: cost(110, 0),
		Weapon:       Weapon{Damage: 30, Range: 75, Reload: 1.9, ProjectileSpeed: 120, Homing: 3600 * deg, TargetLayers: airOnly, Burst: 2, BurstGap: 0.1, Muzzle: Muzzle{Height: 6.4, Forward: 1.85, Side: 1.9, Raised: 42 * deg}},
		SightRange:   98,
		VisionRadius: 100,
	},
	// Boom: runs up and blows itself up. PA's range is 10; ours goes closer, so
	// that big targets get the full damage too. The slow shot is seen, once.
	{
		ID: BotBomb, Name: "Firecracker", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "x",
		Radius: 2.5, MaxHealth: 20, Speed: 40, TurnRate: turnStd, Accel: 160, ArriveDist: arriveStd, Cost: cost(45, 0),
		Weapon:       Weapon{Damage: 600, Range: 4, Reload: 1, ProjectileSpeed: 20, TargetLayers: surface, Splash: 600, SplashRadius: 15, SplashFull: 10, Stomp: true, SelfDestruct: true, Muzzle: Muzzle{Height: 2}},
		SightRange:   50,
		VisionRadius: 50,
	},
	{
		ID: VehicleRaider, Name: "Ripper", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "v",
		Radius: 4, MaxHealth: 60, Speed: 14, TurnRate: turnHalf, Accel: 23, Brake: 40, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(55, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 15, Range: 80, Reload: 0.5, ProjectileSpeed: 140, TargetLayers: anyLayer, Muzzle: Muzzle{Height: 3.9, Pivot: -1.1, Forward: 4.1, Side: 0.4}},
		SightRange:   104,
		VisionRadius: 110,
	},
	{
		ID: VehicleInferno, Name: "Kiln", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "n",
		Radius: 7, MaxHealth: 1000, Speed: 10, TurnRate: turnHalf, Accel: 12.5, Brake: 25, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(225, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 100, Range: 20, Reload: 0.25, ProjectileSpeed: 100, TargetLayers: surface, Muzzle: Muzzle{Height: 5.6, Pivot: 0.85, Forward: 6.35}},
		SightRange:   70,
		VisionRadius: 100,
	},
	{
		ID: VehicleScout, Name: "Skimmer", Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "t",
		Radius: 3.5, MaxHealth: 10, Speed: 25, TurnRate: turnHalf, Accel: 42, Brake: 70, TurnAccel: 12, ArriveDist: arriveStd, Cost: cost(75, 0),
		VisionRadius: 200,
		MineVision:   200,
	},
	{
		ID: AirScout, Name: "Gnat", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "t",
		Radius: 3, MaxHealth: 85, Speed: 90, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(100, 0),
		VisionRadius: 250,
	},
	{
		ID: NavalScout, Name: "Minnow", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "t",
		Radius: 5, MaxHealth: 150, Speed: 18, TurnRate: turnHalf, Accel: 15, Brake: 18, TurnAccel: 3, ArriveDist: arriveStd, Cost: cost(150, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 20, Range: 105, Reload: 0.5, ProjectileSpeed: 130, TargetLayers: surface, Muzzle: Muzzle{Height: 1.9, Pivot: 2.3, Forward: 2.35}},
		SightRange:   137,
		VisionRadius: 150,
	},
	// PA's T2 radar: twice the basic one's reach. Out of letters for its menu:
	// click only.
	{
		ID: AdvRadar, Name: "Advanced Radar", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  9, MaxHealth: 1500, Cost: cost(2400, 0),
		RadarRadius: 900, EnergyUse: 4000, VisionRadius: 300,
	},

	// Skylance = PA Umbrella (900 m, 900 HP): 100 damage every half second, 300
	// away, and from 180 on missiles of 400 beside it, both at things in orbit
	// only. PA's missiles also hit what a unit cannon throws. Click only: no
	// letters left.
	{
		ID: OrbitTurret, Name: "Skylance", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  8, MaxHealth: 900, Cost: cost(900, 0),
		Turreted:   true,
		Weapon:     Weapon{Damage: 100, Range: 300, Reload: 0.5, ProjectileSpeed: 1000, TargetLayers: orbitalOnly, Muzzle: Muzzle{Height: 15.25, Forward: 2.45, Raised: 70 * deg}},
		Second:     Weapon{Damage: 400, Range: 180, Reload: 0.5, ProjectileSpeed: 400, TargetLayers: orbitalOnly, Muzzle: Muzzle{Height: 15.25}},
		SightRange: 300, VisionRadius: 180, // PA: 100, and 500 for things in orbit; this is just enough for its range
	},
	// Ballista = PA Catapult (2000 m, 1500 HP): a missile of 1000 every 4 s, 280
	// away, at land, sea and orbit. As fast as our other big missiles, which
	// don't home in (PA: 120, homing).
	{
		ID: MissileTower, Name: "Ballista", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock,
		Radius:  10, MaxHealth: 1500, Cost: cost(2000, 0),
		Turreted:   true,
		Weapon:     Weapon{Damage: 1000, Range: 280, Reload: 4, ProjectileSpeed: 260, TargetLayers: surface | orbitalOnly, Muzzle: Muzzle{Height: 18.7, Forward: 4.95, Raised: 45 * deg}},
		SightRange: 280, VisionRadius: 100,
	},

	// Doomsday Silo = PA Nuclear Missile Launcher (14,400 m, 1500 HP, rate 90):
	// one missile of 30,000 metal, whose shockwave (sim/shockwave.go) does 33,000
	// damage out to 165, friends too. PA's reaches 150; Ihsan wants it 10% bigger
	// (2026-12-29). Click only, like the big radar.
	// Ihsan split PA's missile in two: the ICBM stays on its planet, the IPBM
	// only goes to others. Same price, same blast.
	{
		ID: NukeLauncher, Name: "Doomsday Silo", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  16, MaxHealth: 1500, Cost: cost(14400, 0), BuildRate: 90, EnergyPerMetal: 66.7,
		Builds: []protocol.DefID{NukeMissile, NukeAcross}, Magazine: 1,
		Special: Weapon{Damage: 33000, Range: 5000, Reload: 1, ProjectileSpeed: 75, TargetLayers: anyLayer, Deep: true, Splash: 33000, SplashRadius: 165, Arc: 0.4,
			Muzzle: Muzzle{Height: 16}},
		VisionRadius: 100,
	},
	{
		ID: NukeMissile, Name: "ICBM", Advanced: true, Kind: unit, Layer: land, Ammo: true,
		Chassis: protocol.ChassisSphere, Hotkey: "n",
		Radius: 7, MaxHealth: 100, Speed: 75, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(30000, 0), VisionRadius: 1,
	},
	{
		ID: NukeAcross, Name: "IPBM", Advanced: true, Kind: unit, Layer: land, Ammo: true, Interplanetary: true,
		Chassis: protocol.ChassisSphere, Hotkey: "m",
		Radius: 7, MaxHealth: 100, Speed: 75, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(30000, 0), VisionRadius: 1,
	},
	// Aegis Battery = PA Anti-Nuke Launcher (12,000 m, 3500 HP, rate 60):
	// up to three interceptors of 5000 metal, range 300, radar 310.
	{
		ID: AntiNuke, Name: "Aegis Battery", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock,
		Radius:  14, MaxHealth: 3500, Cost: cost(12000, 0), BuildRate: 60, EnergyPerMetal: 66.7,
		Builds: []protocol.DefID{Interceptor}, Magazine: 3, Intercept: 300,
		RadarRadius: 310, VisionRadius: 100,
	},
	{
		ID: Interceptor, Name: "Interceptor", Advanced: true, Kind: unit, Layer: land, Ammo: true,
		Chassis: protocol.ChassisSphere, Hotkey: "i",
		Radius: 4, MaxHealth: 100, Speed: 1500, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(5000, 0), VisionRadius: 1,
	},

	// Titans. PA: Atlas, Ares, Zeus. An advanced fabricator of the class builds
	// one in place (the frame), at 30,000 metal, and it walks or flies off.
	{
		ID: BotTitanFrame, Name: "Colossus", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "w",
		Radius: 23, MaxHealth: 60000, Cost: cost(30000, 0), Becomes: BotTitan, VisionRadius: 100,
	},
	{
		ID: VehicleTitanFrame, Name: "Behemoth", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "w",
		Radius: 24, MaxHealth: 50000, Cost: cost(30000, 0), Becomes: VehicleTitan, VisionRadius: 100,
	},
	{
		ID: AirTitanFrame, Name: "Thunderhead", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock, Hotkey: "w",
		Radius: 22, MaxHealth: 12000, Cost: cost(30000, 0), Becomes: AirTitan, VisionRadius: 100,
	},
	// Atlas: it stomps, and everything within 80 takes 8000; that falls off to
	// nothing at 140. PA's range is 135, where the stomp does next to nothing;
	// ours walks up to 90 first.
	{
		ID: BotTitan, Name: "Colossus", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere,
		Radius:  23, MaxHealth: 60000, Speed: 11, TurnRate: math.Pi / 3, Accel: 9, Brake: 14, ArriveDist: arriveStd, Cost: cost(30000, 0),
		Weapon: Weapon{Damage: 8000, Range: 90, Reload: 5, ProjectileSpeed: 100, TargetLayers: surface, Splash: 8000, SplashRadius: 140, SplashFull: 80, Stomp: true,
			Muzzle: Muzzle{Height: 10}},
		Blast:        Blast{Damage: 5000, Radius: 60},
		SightRange:   176,
		VisionRadius: 200,
	},
	// Ares: four 800 damage guns, 400 away. Its three small turrets are left
	// out: one weapon a unit.
	{
		ID: VehicleTitan, Name: "Behemoth", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox,
		Radius:  24, MaxHealth: 50000, Speed: 10, TurnRate: math.Pi / 6, Accel: 5, Brake: 10, TurnAccel: 0.65, ArriveDist: arriveStd, Cost: cost(30000, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 800, Range: 400, Reload: 3.05, ProjectileSpeed: 190, TargetLayers: surface, Splash: 800, SplashRadius: 15, SplashFull: 5, Scatter: 4,
			Arc: 0.15, Burst: 4, BurstGap: 0.1, Muzzle: Muzzle{Height: 24, Pivot: -4, Forward: 38.3, Side: 4}},
		Blast:        Blast{Damage: 5000, Radius: 70},
		SightRange:   400,
		VisionRadius: 250,
	},
	// Zeus: a bolt of lightning every 1.8 s, for 10,000 energy each.
	{
		ID: AirTitan, Name: "Thunderhead", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone,
		Radius:  22, MaxHealth: 12000, Speed: 30, TurnRate: math.Pi / 3.6, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(30000, 0),
		Weapon: Weapon{Damage: 1500, Range: 100, Reload: 1.8, ProjectileSpeed: 240, TargetLayers: anyLayer, Splash: 500, SplashRadius: 50, SplashFull: 5, EnergyPerShot: 10000,
			Muzzle: Muzzle{Height: 1.5}},
		Blast:        Blast{Damage: 5000, Radius: 70},
		SightRange:   130,
		VisionRadius: 200,
	},

	// Ragnarok: the last titan. It never moves and has no gun. Once finished it charges
	// for 176 s, then drops a bomb into the core, and the planet is gone.
	{
		ID: PlanetBreaker, Name: "Worldbreaker", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  25, MaxHealth: 15000, Cost: cost(60000, 0), VisionRadius: 110,
		Breaks: 176,
	},

	// Planet Engine: PA's Halley. As many as a moon or an asteroid takes push it into
	// another body, which is the end of both.
	{
		ID: PlanetEngine, Name: "Planet Engine", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  25, MaxHealth: 20000, Cost: cost(40000, 0), VisionRadius: 110,
		Engine: true, Announced: true,
	},

	// Orbital (Phase 3 stretch). The launcher is a land structure that builds
	// orbital units like a factory; they fly at sim.OrbitRadiusFactor × the body
	// radius (650 on the default planet, 120+ above any ground). Only weapons
	// with the orbital layer in TargetLayers can hit them: the orbital fighter
	// and the Tempest (no turret, commander or air weapon reaches orbit).
	{
		ID: OrbitalLauncher, Name: "Orbital Launcher", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder, Hotkey: "l",
		Radius: 13, MaxHealth: 6000, Cost: cost(900, 0), BuildRate: 30, EnergyPerMetal: 33.3, // PA orbital launcher rate (palobby factories table); orbital factory E/M ratio
		Builds:    orbitalMenu,
		Rocket:    true,
		Announced: true, // Titans does this for Halleys, Catalysts and the Ragnarok, not for this one: Ihsan's wish (2026-12-30)
	},
	{
		ID: OrbitalFighter, Name: "Orbital Fighter", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "r",
		Radius: 5, MaxHealth: 50, Speed: 65, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(300, 0),
		Weapon:      Weapon{Damage: 20, Range: 80, Reload: 0.5, ProjectileSpeed: 300, TargetLayers: orbitalOnly, Muzzle: Muzzle{Height: 2.25, Forward: 4.5}},
		SightRange:  104,
		CanTransfer: true, TransferSpeed: transferStd,
	},
	// Laser Satellite = PA SXX-1304 (4000 m, 1100 HP, speed 25): 1000 damage
	// every 4 s to what is within 40 of the point below it, all of it to 3 around
	// the hit and down to nothing at 20, for 12,000 energy a shot. Range 200 came
	// from when range was measured from orbit, 150 up.
	{
		ID: OrbitalLaser, Name: "Laser Satellite", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "h",
		Radius: 8, MaxHealth: 1100, Speed: 25, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(4000, 0),
		Turreted:   true,
		Weapon:     Weapon{Damage: 1000, Range: 40, Reload: 4, ProjectileSpeed: 400, TargetLayers: surface, Splash: 1000, SplashRadius: 20, SplashFull: 3, EnergyPerShot: 12000},
		SightRange: 52, VisionRadius: 100 / orbitEyes, // PA's, like the other satellites
		CanTransfer: true, TransferSpeed: transferStd,
	},
	// The lander (T7b) is how a player expands to the moon: an unarmed
	// orbital unit that can transfer to another body, where it lands and
	// becomes a bot fabricator. Cost, HP and speed are PA's Astraeus. TransferSpeed 150 is ~4x the moon's
	// orbital speed (~35/s on the default planet), so it always catches it.
	{
		ID: OrbitalLander, Name: "Orbital Lander", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "t",
		Radius: 6, MaxHealth: 150, Speed: 50, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(200, 0),
		CanTransfer: true, TransferSpeed: transferStd, LandsAs: BotFabricator,
	},
	// Orbital Transport = PA's Astraeus (200 m, 150 HP, speed 50): one unit
	// there, and back. It lifts everything on land but titans.
	{
		ID: OrbitalTransport, Name: "Orbital Transport", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "g",
		Radius: 7, MaxHealth: 150, Speed: 50, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(200, 0),
		CanTransfer: true, TransferSpeed: transferStd, Carries: 10,
	},

	// PA's other satellites, with its metal, HP, speeds, radars and weapons.
	// Their vision is PA's, which VisionScale would stretch over half a planet,
	// so it is divided out (orbitEyes). All of them can fly to other planets.
	// Hermes: a fast unarmed eye.
	{
		ID: OrbitalProbe, Name: "Orbital Probe", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "v",
		Radius: 4, MaxHealth: 50, Speed: 75, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(200, 0),
		VisionRadius: 200 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
	},
	// ARKYD: radar over the ground and in orbit.
	{
		ID: RadarSat, Name: "Radar Satellite", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "e",
		Radius: 7, MaxHealth: 600, Speed: 15, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(800, 0),
		RadarRadius: 600, RadarOrbit: true, EnergyUse: 700,
		VisionRadius: 300 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
	},
	{
		ID: AdvRadarSat, Name: "Advanced Radar Satellite", Advanced: true, Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "l",
		Radius: 11, MaxHealth: 5000, Speed: 10, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(4800, 0),
		RadarRadius: 1000, RadarOrbit: true, EnergyUse: 9000,
		VisionRadius: 600 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
	},
	{
		ID: SolarArray, Name: "Solar Array", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "z",
		Radius: 10, MaxHealth: 1000, Speed: 10, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(1600, 0),
		Production:   cost(0, 2800),
		VisionRadius: 100 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
	},
	// The Orbital Fabricator builds the two structures that float in orbit, and
	// from up there extractors and teleporters on the ground below it, on
	// planets where nobody has landed.
	{
		ID: OrbitalFab, Name: "Orbital Fabricator", Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "c",
		Radius: 6, MaxHealth: 100, Speed: 20, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(1300, 0),
		BuildRate: 45, BuildRange: 30, EnergyPerMetal: 33.3,
		Builds:       []protocol.DefID{OrbitalFactory, OrbitalPlatform, GasRig, MetalExtractor, Teleporter, OrbitalTitanFrame},
		VisionRadius: 100 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
	},
	{
		ID: OrbitalFactory, Name: "Orbital Factory", Kind: structure, Layer: orbital,
		Chassis: protocol.ChassisCylinder, Hotkey: "o",
		Radius: 18, MaxHealth: 9000, Cost: cost(4200, 0), BuildRate: 60, EnergyPerMetal: 33.3,
		Builds:       menu(orbitalMenu, SolarArray, AdvRadarSat, OrbitalRailgun, OrbitalWarship),
		VisionRadius: 120 / orbitEyes,
		Announced:    true, // as the launcher
	},
	// Anchor: two guns for orbit, and one for whatever is below.
	{
		ID: OrbitalPlatform, Name: "Orbital Defense Platform", Kind: structure, Layer: orbital,
		Chassis: protocol.ChassisCylinder, Hotkey: "t",
		Radius: 10, MaxHealth: 2000, Cost: cost(1500, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 65, Range: 150, Reload: 0.25, ProjectileSpeed: 500, TargetLayers: orbitalOnly, Muzzle: Muzzle{Height: 7, Forward: 8}},
		Second:       Weapon{Damage: 100, Range: 80, Reload: 0.67, ProjectileSpeed: 400, TargetLayers: anyLayer},
		SightRange:   195,
		VisionRadius: 200 / orbitEyes,
	},
	// Jig: the only thing that makes metal on a gas giant. It goes up with a
	// bang that takes the rigs around it along.
	{
		ID: GasRig, Name: "Gas Rig", Kind: structure, Layer: orbital,
		Chassis: protocol.ChassisCylinder, Hotkey: "g",
		Radius: 14, MaxHealth: 3000, Cost: cost(4000, 0),
		NeedsGas:     true,
		Production:   cost(30, 3750),
		Blast:        Blast{Damage: 4000, Radius: 250},
		VisionRadius: 120 / orbitEyes,
	},

	// PA's combat fabricators, Stitch and Mend: they go with the army and heal
	// it, and build little besides.
	{
		ID: BotMender, Name: "Welder", Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "t",
		Radius: 3.5, MaxHealth: 50, Speed: 12, TurnRate: turnStd, Accel: 48, ArriveDist: arriveStd, Cost: cost(250, 0),
		BuildRate: 30, BuildRange: 60, EnergyPerMetal: 13.3, Tends: true,
		Builds:       []protocol.DefID{Teleporter, Mine},
		VisionRadius: 100,
		MineVision:   100,
	},
	{
		ID: AdvBotMender, Name: "Overhauler", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "g",
		Radius: 5, MaxHealth: 350, Speed: 12, TurnRate: turnStd, Accel: 48, ArriveDist: arriveStd, Cost: cost(1000, 0),
		BuildRate: 60, BuildRange: 75, EnergyPerMetal: 13.3, Tends: true,
		Builds:       []protocol.DefID{DefenseTurret, AATurret, OrbitTurret, AdvAATurret, Radar, Teleporter, AntiNuke, LightTurret, Wall, Mine},
		VisionRadius: 100,
		MineVision:   100,
	},
	// PA's Wall and Single Laser Defense Tower. A Rampart stands along the way
	// it faces, so a line of them, drawn like any other, closes up.
	{
		ID: Wall, Name: "Rampart", Kind: structure, Layer: land,
		Chassis: protocol.ChassisBlock,
		Radius:  4, MaxHealth: 2000, Cost: cost(50, 0),
		Wall:         true,
		VisionRadius: 10,
	},
	{
		ID: LightTurret, Name: "Sentry Gun", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  4, MaxHealth: 400, Cost: cost(225, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 60, Range: 100, Reload: 0.5, ProjectileSpeed: 200, TargetLayers: surface, Muzzle: Muzzle{Height: 4.7, Forward: 4.4}},
		SightRange:   130,
		VisionRadius: 130,
	},
	// Radar Jamming Station and Nyx: what is within their jammer isn't on enemy
	// radar, themselves included.
	{
		ID: Jammer, Name: "Shroud Tower", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  7, MaxHealth: 5000, Cost: cost(2000, 0),
		JamRadius: 200, EnergyUse: 2000, VisionRadius: 100,
	},
	{
		ID: VehicleJammer, Name: "Shroud", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "l",
		Radius: 5, MaxHealth: 1000, Speed: 10, TurnRate: turnThird, Accel: 12.5, Brake: 25, TurnAccel: 8, ArriveDist: arriveStd, Cost: cost(500, 0),
		JamRadius: 75, RadarRadius: 260, EnergyUse: 700, VisionRadius: 100,
	},
	// Storm: flak that spares nothing in the air around its target.
	{
		ID: VehicleFlak, Name: "Thresher", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "z",
		Radius: 6, MaxHealth: 400, Speed: 10, TurnRate: turnSixth, Accel: 12.5, Brake: 25, TurnAccel: 2.5, ArriveDist: arriveStd, Cost: cost(750, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 15, Range: 100, Reload: 0.7, Burst: 4, BurstGap: 0.1, ProjectileSpeed: 250, Fuse: 40, TargetLayers: airOnly, Splash: 10, SplashRadius: 80, SplashFull: 40,
			Muzzle: Muzzle{Height: 7.5, Forward: 3, Side: 1, Raised: 52 * deg}},
		SightRange:   130,
		VisionRadius: 100,
	},
	// Manhattan: drives up and goes off, or is shot and goes off where it is. The
	// explosion is its Blast, so it spares nobody.
	{
		ID: VehicleNuke, Name: "Reckoner", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisBox, Hotkey: "x",
		Radius: 9, MaxHealth: 15000, Speed: 10, TurnRate: turnSixth, Accel: 8, Brake: 17, TurnAccel: 2.5, ArriveDist: arriveStd, Cost: cost(8000, 0),
		Weapon:       Weapon{Damage: 10, Range: 40, Reload: 1, ProjectileSpeed: 20, TargetLayers: surface, Splash: 10, SplashRadius: 15, SplashFull: 10, Stomp: true, SelfDestruct: true, Muzzle: Muzzle{Height: 2}},
		Blast:        Blast{Damage: 33000, Radius: 150},
		RadarRadius:  150,
		SightRange:   60,
		VisionRadius: 100,
	},
	// Not in PA: Ihsan's Drone Burner (2027-01-01), a Manhattan carried by two bots. Health, speed
	// and the radar are his numbers ("merge it with 1000 hp", "Speed 12", "20%, very stealthy"), and so is the speed of the
	// blast ("make it's explosion grow thrice as fast": three times 120); the price is an eighth more than the
	// Manhattan's, the blast about a fifth stronger and as wide.
	{
		ID: BotBurner, Name: "Drone Burner", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "k",
		Radius: 9, MaxHealth: 1000, Speed: 12, TurnRate: turnStd / 2, Accel: 30, ArriveDist: arriveStd, Cost: cost(9000, 0),
		Weapon:       Weapon{Damage: 10, Range: 30, Reload: 1, ProjectileSpeed: 20, TargetLayers: surface, Splash: 10, SplashRadius: 15, SplashFull: 10, Stomp: true, SelfDestruct: true, Muzzle: Muzzle{Height: 2}},
		Blast:        Blast{Damage: 40000, Radius: 150, Speed: 360},
		Fallout:      Fallout{Damage: 2000, Radius: 150, Seconds: 10}, // "500 damage every half second for 10 seconds", then "up the damage double"
		Trigger:      true,
		RadarSeen:    0.2,
		SightRange:   60,
		VisionRadius: 100,
	},
	// Colonel: the commander's right hand, half a titan and half a builder.
	{
		ID: BotAdjutant, Name: "Adjutant", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "n",
		Radius: 8, MaxHealth: 8000, Speed: 12, TurnRate: turnStd / 2, Accel: 30, ArriveDist: arriveStd, Cost: cost(6000, 0),
		BuildRate: 80, BuildRange: 45, EnergyPerMetal: 31.2, Builds: menu(fabMenu, append(slices.Clone(advStructures), AdvBotFactory)...),
		Weapon: Weapon{Damage: 200, Range: 100, Reload: 0.5, ProjectileSpeed: 200, TargetLayers: anyLayer, Splash: 200, SplashRadius: 12, SplashFull: 5,
			Muzzle: Muzzle{Height: 7.4, Forward: 8.2, Side: 5.6}},
		SightRange:   130,
		VisionRadius: 150,
	},
	// Mine: goes off under the first enemy that comes within 5.
	{
		ID: Mine, Name: "Mine", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  1.5, MaxHealth: 5, Cost: cost(20, 0),
		Hidden: true, Turreted: true,
		Weapon:       Weapon{Damage: 1000, Range: 5, Reload: 1, ProjectileSpeed: 20, TargetLayers: surface, Splash: 1000, SplashRadius: 15, SplashFull: 8, Stomp: true, SelfDestruct: true},
		SightRange:   6,
		VisionRadius: 6, // 2 in PA, less than its own reach
	},
	// Lob: nine Scrappers in two seconds, then half a minute to reload.
	{
		ID: Lob, Name: "Slinger", Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  9, MaxHealth: 1000, Cost: cost(1200, 0),
		Turreted: true,
		Weapon: Weapon{Range: 340, Reload: 33.2, Burst: 9, BurstGap: 0.2, ProjectileSpeed: 150, Arc: 0.4, Scatter: 12, TargetLayers: surface,
			Throws: BotRaider, MetalPerShot: 50, Muzzle: Muzzle{Height: 9, Forward: 9, Raised: 38 * deg}},
		SightRange:   340,
		VisionRadius: 100,
	},
	{
		ID: UnitCannon, Name: "Unit Cannon", Advanced: true, Kind: structure, Layer: land,
		Chassis: protocol.ChassisCylinder,
		Radius:  16, MaxHealth: 18000, Cost: cost(5600, 0),
		BuildRate: 45, EnergyPerMetal: 50, Holds: 16,
		Builds:       []protocol.DefID{BotRaider, BotHeavy, BotTesla, BotAA, BotBomb, BotAssault, BotMender, AdvBotMender, BotSwarm, BotFabricator, AdvBotFabricator},
		VisionRadius: 100,
	},
	// Drifter: a light hover tank with a heavy slow gun.
	{
		ID: VehicleHover, Name: "Skiff", Kind: unit, Layer: land, Hovers: true,
		Chassis: protocol.ChassisBox, Hotkey: "y",
		Radius: 6, MaxHealth: 250, Speed: 14, TurnRate: turnQuarter, Accel: 14, Brake: 17.5, TurnAccel: 4, ArriveDist: arriveStd, Cost: cost(210, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 125, Range: 110, Reload: 2.5, ProjectileSpeed: 300, TargetLayers: surface, Muzzle: Muzzle{Height: 3.76, Pivot: 1.08, Forward: 6.2}},
		SightRange:   143,
		VisionRadius: 100,
	},
	// Kaiju: a destroyer that drives up the beach. Two twin guns that reach 180
	// and lighter ones that reach 110.
	{
		ID: NavalHover, Name: "Corsair", Advanced: true, Kind: unit, Layer: land, Hovers: true,
		Chassis: protocol.ChassisBox, Hotkey: "l",
		Radius: 13, MaxHealth: 2000, Speed: 11, TurnRate: turnEighth, Accel: 5.5, Brake: 7, TurnAccel: 0.8, ArriveDist: arriveStd, Cost: cost(1500, 0),
		Turreted: true,
		Weapon: Weapon{Damage: 200, Range: 180, Reload: 2, Burst: 4, BurstGap: 0.15, ProjectileSpeed: 170, TargetLayers: surface, Splash: 200, SplashRadius: 5, SplashFull: 2,
			Muzzle: Muzzle{Height: 6.2, Pivot: 6, Forward: 7.7, Side: 0.7, Aft: true}},
		Second:       Weapon{Damage: 100, Range: 110, Reload: 0.5, ProjectileSpeed: 150, TargetLayers: surface, Muzzle: Muzzle{Height: 9, Side: 3}},
		SightRange:   234,
		VisionRadius: 200,
	},
	// Ward: an anti-nuke that goes along with the army, one missile at a time.
	{
		ID: VehicleWard, Name: "Warden", Advanced: true, Kind: unit, Layer: land, Hovers: true,
		Chassis: protocol.ChassisBox, Hotkey: "b",
		Radius: 9, MaxHealth: 3000, Speed: 10, TurnRate: turnSixth, Accel: 8, Brake: 17, TurnAccel: 2.5, ArriveDist: arriveStd, Cost: cost(8000, 0),
		Magazine: 1, Intercept: 300, ArmCost: 7500, ArmRate: 75,
		RadarRadius: 310, VisionRadius: 100,
	},
	// Locusts: a swarm that eats what it flies over, 200 a second from close by.
	{
		ID: BotSwarm, Name: "Hive", Advanced: true, Kind: unit, Layer: land, Hovers: true,
		Chassis: protocol.ChassisBox, Hotkey: "y",
		Radius: 5, MaxHealth: 160, Speed: 30, TurnRate: 2 * math.Pi, Accel: 120, ArriveDist: arriveStd, Cost: cost(500, 0),
		Weapon:       Weapon{Damage: 40, Range: 30, Reload: 0.2, TargetLayers: surface, Muzzle: Muzzle{Height: 2.4, Forward: 3}},
		SightRange:   60,
		VisionRadius: 60, // 45 in PA
	},
	// Barracuda: a submarine that hunts ships.
	{
		ID: NavalSub, Name: "Moray", Kind: unit, Layer: naval, Sub: true,
		Chassis: protocol.ChassisFlatBox, Hotkey: "v",
		Radius: 7, MaxHealth: 550, Speed: 14, TurnRate: turnSixth, Accel: 7, Brake: 7, TurnAccel: 1, ArriveDist: arriveStd, Cost: cost(500, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 250, Range: 150, Reload: 1.65, ProjectileSpeed: 50, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   150,
		VisionRadius: 150,
	},
	// Kraken: comes up close to a coast without being seen, and empties its
	// missile hatches over it. In PA its missiles spread by 30 on average.
	{
		ID: NavalNukeSub, Name: "Abyss", Advanced: true, Kind: unit, Layer: naval, Sub: true,
		Chassis: protocol.ChassisFlatBox, Hotkey: "k",
		Radius: 13, MaxHealth: 2100, Speed: 12, TurnRate: turnSixth, Accel: 4, Brake: 4.8, TurnAccel: 1, ArriveDist: arriveStd, Cost: cost(1800, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 200, Range: 150, Reload: 0.2, ProjectileSpeed: 140, Arc: 0.3, Scatter: 24, Splash: 200, SplashRadius: 3, SplashFull: 1, TargetLayers: surface, Muzzle: Muzzle{Height: 3, Side: 1.4}},
		Second:       Weapon{Damage: 250, Range: 150, Reload: 1.65, ProjectileSpeed: 50, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   200,
		VisionRadius: 200,
	},
	{
		ID: TorpedoTower, Name: "Torpedo Launcher", Kind: structure, Layer: naval,
		Chassis: protocol.ChassisCylinder,
		Radius:  7, MaxHealth: 2000, Cost: cost(350, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 250, Range: 200, Reload: 1.65, ProjectileSpeed: 60, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   200,
		VisionRadius: 120, RadarRadius: 200, Sonar: 200, // PA sees 100 and has the rest from radar
	},
	{
		ID: AdvTorpedoTower, Name: "Advanced Torpedo Launcher", Advanced: true, Kind: structure, Layer: naval,
		Chassis: protocol.ChassisCylinder,
		Radius:  9, MaxHealth: 4000, Cost: cost(1000, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 250, Range: 210, Reload: 0.5, ProjectileSpeed: 60, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   210,
		VisionRadius: 160, RadarRadius: 210, Sonar: 210,
	},
	// Typhoon: launches a drone every half second, twenty in a row, and takes 10
	// seconds to load the next twenty.
	{
		ID: NavalCarrier, Name: "Aerie", Advanced: true, Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "n",
		Radius: 18, MaxHealth: 5000, Speed: 11, TurnRate: turnEighth, Accel: 3.1, Brake: 3.7, TurnAccel: 0.5, ArriveDist: arriveStd, Cost: cost(5200, 0),
		Turreted:     true,
		Weapon:       Weapon{Range: 250, Reload: 10, Burst: 20, BurstGap: 0.5, ProjectileSpeed: 110, TargetLayers: anyLayer, Throws: Drone, MetalPerShot: 30},
		SightRange:   250,
		VisionRadius: 250,
	},
	// Its drone fights by itself for as long as its battery lasts. No source says
	// how long that is in PA; ours is half a minute.
	{
		ID: Drone, Name: "Gadfly", Kind: unit, Layer: air, Lifetime: 30,
		Chassis: protocol.ChassisCone,
		Radius:  2.5, MaxHealth: 40, Speed: 40, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(30, 0),
		Weapon:       Weapon{Damage: 50, Range: 100, Reload: 1.25, ProjectileSpeed: 150, TargetLayers: anyLayer, Splash: 20, SplashRadius: 1.5, SplashFull: 0.75, Muzzle: Muzzle{Height: 1, Forward: 1.2}},
		Second:       Weapon{Damage: 75, Range: 100, Reload: 1.25, ProjectileSpeed: 50, Torpedo: true, TargetLayers: navalOnly},
		SightRange:   100,
		VisionRadius: 60, // 50 in PA, short of its own range
	},
	// Helios: two beams of 82.5 a second at everything from the ground to orbit,
	// and the far end of a teleporter: what walks in comes out below it.
	{
		ID: OrbitalTitanFrame, Name: "Corona", Advanced: true, Kind: structure, Layer: orbital,
		Chassis: protocol.ChassisBlock, Hotkey: "w",
		Radius: 22, MaxHealth: 13000, Cost: cost(30000, 0), Becomes: OrbitalTitan, VisionRadius: 100 / orbitEyes,
	},
	{
		ID: OrbitalTitan, Name: "Corona", Advanced: true, Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital,
		Radius:  22, MaxHealth: 13000, Speed: 25, TurnRate: math.Pi / 2, ArriveDist: arriveStd, Cost: cost(30000, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 55, Range: 140, Reload: 0.35, ProjectileSpeed: 500, TargetLayers: protocol.MaskOf(land, naval, air, orbital), Muzzle: Muzzle{Height: 4, Forward: 6}},
		Blast:        Blast{Damage: 1000, Radius: 75},
		SightRange:   180,
		VisionRadius: 200 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
		Teleporter: true, EnergyUse: 1000,
	},
	// Pelican: carries a land unit about its own planet.
	{
		ID: AirTransport, Name: "Stork", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "v",
		Radius: 5, MaxHealth: 120, Speed: 70, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(140, 0),
		Carries: 10, VisionRadius: 70,
	},
	// Icarus: a flying power plant with a beam of two 20 damage hits every 3 s.
	{
		ID: AirSolar, Name: "Sunwing", Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "x",
		Radius: 4, MaxHealth: 50, Speed: 50, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(150, 0),
		Production:   cost(0, 175),
		Weapon:       Weapon{Damage: 20, Range: 105, Reload: 3, Burst: 2, BurstGap: 0.1, ProjectileSpeed: 0, TargetLayers: airOnly, EnergyPerShot: 450, Muzzle: Muzzle{Height: 2, Forward: 2.2}},
		SightRange:   120,
		VisionRadius: 72, // 50 in PA, short of its own beam
	},
	// Horsefly: 240 a second at anything that isn't in orbit.
	{
		ID: AirStrafer, Name: "Shrike", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "z",
		Radius: 6, MaxHealth: 1250, Speed: 70, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(1800, 0),
		Weapon:       Weapon{Damage: 36, Range: 150, Reload: 0.15, ProjectileSpeed: 150, TargetLayers: anyLayer, Muzzle: Muzzle{Height: 3, Forward: 4.2, Side: 1.8}},
		SightRange:   200,
		VisionRadius: 200,
	},
	// Hornet: a 1000 damage missile every 2.5 s from out of reach of most flak.
	{
		ID: AirMissile, Name: "Harrier", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "b",
		Radius: 7, MaxHealth: 600, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(3200, 0),
		Weapon:       Weapon{Damage: 1000, Range: 190, Reload: 2.5, ProjectileSpeed: 160, TargetLayers: surface, Muzzle: Muzzle{Height: 3.4, Forward: 3.5}},
		SightRange:   200,
		VisionRadius: 200,
	},
	// Angel, without its beam against anti-air missiles: shots at aircraft
	// aren't missiles that can be shot down here.
	{
		ID: AirMender, Name: "Guardian", Advanced: true, Kind: unit, Layer: air,
		Chassis: protocol.ChassisCone, Hotkey: "n",
		Radius: 7, MaxHealth: 1200, Speed: 40, TurnRate: turnStd, ArriveDist: arriveStd, CruiseAltitude: airCruise, Cost: cost(4000, 0),
		BuildRate: 120, BuildRange: 120, EnergyPerMetal: 3.3, Tends: true,
		VisionRadius: 200,
	},
	// Barnacle.
	{
		ID: NavalMender, Name: "Bosun", Kind: unit, Layer: naval,
		Chassis: protocol.ChassisFlatBox, Hotkey: "g",
		Radius: 7, MaxHealth: 500, Speed: 14, TurnRate: turnQuarter, Accel: 7, Brake: 9, TurnAccel: 1.5, ArriveDist: arriveStd, Cost: cost(550, 0),
		BuildRate: 45, BuildRange: 65, EnergyPerMetal: 8.9, Tends: true,
		Builds:       []protocol.DefID{Teleporter, Mine},
		VisionRadius: 150,
		MineVision:   150,
	},
	// Bluehawk: 355 a second in tactical missiles.
	{
		ID: BotMissile, Name: "Trebuchet", Advanced: true, Kind: unit, Layer: land,
		Chassis: protocol.ChassisSphere, Hotkey: "b",
		Radius: 5, MaxHealth: 800, Speed: 12, TurnRate: turnStd, Accel: 48, ArriveDist: arriveStd, Cost: cost(700, 0),
		Weapon:       Weapon{Damage: 710, Range: 200, Reload: 2, ProjectileSpeed: 160, TargetLayers: surface, Muzzle: Muzzle{Height: 7.6, Forward: 2.6, Side: 1, Raised: 24 * deg}},
		SightRange:   200,
		VisionRadius: 120, // 100 in PA; as far as it shoots
	},
	// Artemis: a railgun that outranges everything else in orbit.
	{
		ID: OrbitalRailgun, Name: "Railgun Satellite", Advanced: true, Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "m",
		Radius: 8, MaxHealth: 350, Speed: 30, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(2000, 0),
		Weapon:       Weapon{Damage: 300, Range: 350, Reload: 5, ProjectileSpeed: 500, TargetLayers: orbitalOnly, EnergyPerShot: 1000, Muzzle: Muzzle{Height: 3.6, Forward: 14}},
		SightRange:   400,
		VisionRadius: 410 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
	},
	// Omega: four beams for every layer, and a heavy one for the ground.
	{
		ID: OrbitalWarship, Name: "Orbital Battleship", Advanced: true, Kind: unit, Layer: orbital,
		Chassis: protocol.ChassisOrbital, Hotkey: "b",
		Radius: 15, MaxHealth: 4000, Speed: 15, TurnRate: turnStd, ArriveDist: arriveStd, Cost: cost(14000, 0),
		Turreted:     true,
		Weapon:       Weapon{Damage: 120, Range: 130, Reload: 0.25, ProjectileSpeed: 500, TargetLayers: protocol.MaskOf(land, naval, air, orbital), Muzzle: Muzzle{Height: 9, Forward: 10}},
		Second:       Weapon{Damage: 300, Range: 120, Reload: 2, ProjectileSpeed: 400, TargetLayers: anyLayer, Splash: 300, SplashRadius: 4, SplashFull: 1},
		SightRange:   170,
		VisionRadius: 200 / orbitEyes,
		CanTransfer:  true, TransferSpeed: transferStd,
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

// SonarRadius is how far d finds submarines, 0 = not at all.
func (d *Def) SonarRadius() float64 {
	if d.Sonar == 0 && d.Layer == protocol.LayerNaval && !d.Ammo {
		return d.Vision()
	}
	return d.Sonar
}

// Room is how much room a unit keeps around its middle, where nobody else's reaches
// (sim/flock.go): its radius, and in the air and in orbit as much more as its wings or solar
// panels need and some sky around them.
func (d *Def) Room() float64 {
	switch {
	case d.Speed <= 0:
	case d.Layer == air:
		return d.Radius + math.Min(float64(airRoom*d.Radius), flyRoomMost)
	case d.Layer == orbital:
		return d.Radius + math.Min(float64(orbitRoom*d.Radius), flyRoomMost)
	}
	return d.Radius
}

const (
	airRoom     = 0.5 // in radii: wings reach 1.2 from the middle
	orbitRoom   = 1.1 // ... and solar panels 1.9
	flyRoomMost = 10.0
)

// HasSwitch reports whether d can be switched off to save energy (CmdPower): it
// builds, or runs on energy.
func (d *Def) HasSwitch() bool { return d.BuildRate > 0 || d.EnergyUse > 0 }

// Info returns the client-facing part of d.
func Info(d *Def) protocol.DefInfo {
	return protocol.DefInfo{
		ID: d.ID, Name: d.Name, Kind: d.Kind, Layer: d.Layer, Chassis: d.Chassis,
		Radius: d.Radius, Cost: d.Cost, Builds: slices.Clone(d.Builds), Hotkey: d.Hotkey,
		NeedsMetalSpot: d.NeedsMetalSpot, NeedsGas: d.NeedsGas, Hovers: d.Hovers, Lifetime: d.Lifetime, Sub: d.Sub, Torpedo: d.Weapon.Torpedo, SecondTorpedo: d.Second.Torpedo, Holds: d.Holds, WeaponThrows: d.Weapon.Throws, WeaponMetal: d.Weapon.MetalPerShot, Hidden: d.Hidden, Tends: d.Tends, Upgrades: d.Upgrades, Becomes: d.Becomes, CanTransfer: d.CanTransfer, Lands: d.LandsAs != "", Carries: d.Carries, Teleporter: d.Teleporter,
		VisionRadius: d.Vision(),
		MaxHealth:    d.MaxHealth, Speed: d.Speed, BuildRate: d.BuildRate, EnergyPerMetal: d.EnergyPerMetal,
		WeaponDPS: d.Weapon.DPS(), WeaponRange: d.Weapon.Range, TargetLayers: d.Weapon.TargetLayers,
		SpecialRange: d.Special.Range, SpecialEnergy: d.Special.EnergyPerShot, BlastRadius: d.Blast.Radius,
		RadarRadius: d.RadarRadius, JamRadius: d.JamRadius, EnergyUse: d.EnergyUse,
		WeaponDamage: d.Weapon.Damage, WeaponSplash: d.Weapon.Splash, WeaponSplashRadius: d.Weapon.SplashRadius, WeaponEnergy: d.Weapon.EnergyPerShot, WeaponHomes: d.Weapon.Homing > 0,
		SpecialSplash: d.Special.Splash, SpecialRadius: d.Special.SplashRadius, BlastDamage: d.Blast.Damage,
		Ammo: d.Ammo, Magazine: d.Magazine, Intercept: d.Intercept, Interplanetary: d.Interplanetary,
		Production: d.Production, Storage: d.Storage, Breaks: d.Breaks, Engine: d.Engine, Announced: d.Announced, Trigger: d.Trigger, FalloutDamage: d.Fallout.Damage, FalloutRadius: d.Fallout.Radius, FalloutSeconds: d.Fallout.Seconds, RadarSeen: d.RadarSeen,
		SecondDamage: d.Second.Damage, SecondDPS: d.Second.DPS(), SecondRange: d.Second.Range, SecondLayers: d.Second.TargetLayers,
	}
}

// Hits reports whether one of the weapons d fires by itself can hit something on
// layer l.
func (d *Def) Hits(l protocol.Layer) bool {
	return d.Weapon.Range > 0 && d.Weapon.TargetLayers.Has(l) || d.Second.Range > 0 && d.Second.TargetLayers.Has(l)
}

// HitsSub reports whether one of d's weapons can hit a submarine.
func (d *Def) HitsSub() bool { return d.Weapon.Torpedo || d.Second.Torpedo }

// commanderWorth is what PA lists as a commander's cost, though nobody builds one.
const commanderWorth = 25000

// RepairCost is the metal it takes to heal one of d from nothing: as much as
// building it.
func (d *Def) RepairCost() float64 {
	if d.Cost.Metal > 0 {
		return d.Cost.Metal
	}
	return commanderWorth
}

// DPS is w's damage per second (0 if unarmed).
func (w *Weapon) DPS() float64 {
	if w.Range <= 0 || w.Reload <= 0 {
		return 0
	}
	n := float64(max(w.Burst, 1))
	return float64(n*w.Damage) / (w.Reload + float64((n-1)*w.BurstGap))
}

// EnergyRate is the energy per second builder b drains while spending
// metalRate metal per second on item (R2, E2). Every builder, mobile or a
// factory, drains metalRate × its own EnergyPerMetal, whatever it builds;
// items cost metal only. Anything without an EPM falls back to the item's
// Cost.Energy share.
func EnergyRate(b, item *Def, metalRate, costRate float64) float64 {
	if b.EnergyPerMetal > 0 {
		return float64(metalRate * b.EnergyPerMetal)
	}
	return costRate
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
		if d.Becomes != "" {
			if u := Get(d.Becomes); d.Kind != protocol.DefStructure || d.Weapon.Range > 0 || u == nil || u.Kind != protocol.DefUnit || u.Radius != d.Radius {
				return fmt.Errorf("%s: becomes %q, but only an unarmed structure becomes a unit, of its own size", d.ID, d.Becomes)
			}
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
		if d.Breaks < 0 || d.Breaks > 0 && (d.Kind != protocol.DefStructure || d.Layer != protocol.LayerLand) {
			return fmt.Errorf("%s: only a structure on the ground breaks its planet", d.ID)
		}
		if d.Engine && (d.Kind != protocol.DefStructure || d.Layer != protocol.LayerLand) {
			return fmt.Errorf("%s: only a structure on the ground pushes its planet", d.ID)
		}
		if d.RadarRadius < 0 || d.JamRadius < 0 || d.EnergyUse < 0 {
			return fmt.Errorf("%s: radar radius and energy use must not be negative", d.ID)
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
		if d.Accel < 0 || d.Brake < 0 || d.TurnAccel < 0 || d.Speed == 0 && (d.Accel != 0 || d.Brake != 0 || d.TurnAccel != 0) {
			return fmt.Errorf("%s: only what moves has weight, and none is negative", d.ID)
		}
		if d.NeedsGas && (d.Kind != protocol.DefStructure || d.Layer != protocol.LayerOrbital) || d.Tends && (d.Kind != protocol.DefUnit || d.BuildRate <= 0) {
			return fmt.Errorf("%s: only structures in orbit float over gas, and only builders tend", d.ID)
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
		if builder := d.BuildRate > 0; builder != (d.EnergyPerMetal > 0) || d.EnergyPerMetal < 0 {
			return fmt.Errorf("%s: builders and factories need a positive EnergyPerMetal and nothing else has one (got %v)", d.ID, d.EnergyPerMetal)
		}
		if d.Cost.Energy != 0 {
			return fmt.Errorf("%s: items cost metal only (energy comes from builder EPM), got %+v", d.ID, d.Cost)
		}
		if err := checkWeapon(d); err != nil {
			return err
		}
		if err := checkTransfer(d); err != nil {
			return err
		}
		if err := checkLauncher(d); err != nil {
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
			if bd.Cost.Metal <= 0 {
				return fmt.Errorf("%s: buildable, so its cost %+v must be positive", b, bd.Cost)
			}
			if bd.Hotkey == "" && bd.Kind == protocol.DefStructure {
				continue // click only: the structures' menus are out of letters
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
		if w.Damage != 0 || w.Reload != 0 || w.ProjectileSpeed != 0 || w.TargetLayers != 0 || w.Muzzle != (Muzzle{}) || d.SightRange != 0 || d.Turreted {
			return fmt.Errorf("%s: weapon stats, sight range or turret without a weapon range", d.ID)
		}
		if d.Second != (Weapon{}) {
			return fmt.Errorf("%s: a second weapon needs a main one", d.ID)
		}
		if d.Special != (Weapon{}) {
			if d.Magazine == 0 {
				return fmt.Errorf("%s: a special weapon needs a main one, or missiles", d.ID)
			}
			return checkStats(d, &d.Special)
		}
		return nil
	}
	if b := d.Blast; b.Damage < 0 || (b.Damage > 0) != (b.Radius > 0) {
		return fmt.Errorf("%s: death explosion %+v needs damage and a radius", d.ID, b)
	}
	if f := d.Fallout; f != (Fallout{}) && (f.Damage <= 0 || f.Radius <= 0 || f.Seconds <= 0 || d.Blast.Damage <= 0) {
		return fmt.Errorf("%s: fallout %+v needs damage, a radius, a time and a death explosion", d.ID, f)
	}
	if d.Trigger && (!w.SelfDestruct || d.Blast.Damage <= 0) {
		return fmt.Errorf("%s: a trigger needs something to set off", d.ID)
	}
	if d.RadarSeen < 0 || d.RadarSeen > 1 {
		return fmt.Errorf("%s: radar finds it at %v of its range", d.ID, d.RadarSeen)
	}
	if d.Special != (Weapon{}) {
		if d.Special.Range <= 0 {
			return fmt.Errorf("%s: a special weapon needs a range", d.ID)
		}
		if err := checkStats(d, &d.Special); err != nil {
			return err
		}
	}
	if s := &d.Second; *s != (Weapon{}) {
		if s.Range <= 0 || s.Range > d.Vision() || s.Stomp || s.Burst > 1 {
			return fmt.Errorf("%s: a second weapon needs a range, as far as it sees at most, and fires single shots", d.ID)
		}
		if err := checkStats(d, s); err != nil {
			return err
		}
	}
	if w.Stomp && (w.SplashFull <= 0 || w.ProjectileSpeed <= 0 || w.TargetLayers.Has(protocol.LayerAir) || w.TargetLayers.Has(protocol.LayerOrbital)) {
		return fmt.Errorf("%s: a stomp needs splash and a projectile, and stays on the ground", d.ID)
	}
	if w.SelfDestruct && !w.Stomp {
		return fmt.Errorf("%s: a unit that blows itself up does it with a stomp", d.ID)
	}
	if d.Kind == protocol.DefStructure && !d.Turreted {
		return fmt.Errorf("%s: armed structures cannot turn, so their weapon must be Turreted", d.ID)
	}
	if d.SightRange < w.Range {
		return fmt.Errorf("%s: sight range %v must be at least the weapon range %v", d.ID, d.SightRange, w.Range)
	}
	return checkStats(d, &w)
}

// checkStats checks one armed weapon of d by itself.
func checkStats(d *Def, w *Weapon) error {
	if w.EnergyPerShot < 0 {
		return fmt.Errorf("%s: negative energy per shot", d.ID)
	}
	if t := Get(w.Throws); w.Throws != "" && (t == nil || t.Kind != protocol.DefUnit || t.Layer != protocol.LayerLand && t.Lifetime == 0 || w.Damage != 0 || w.ProjectileSpeed <= 0) || w.MetalPerShot < 0 {
		return fmt.Errorf("%s: throws %q, which has to be a land unit in place of damage", d.ID, w.Throws)
	}
	if w.Damage <= 0 && w.Throws == "" || w.Reload <= 0 {
		return fmt.Errorf("%s: armed, so damage %v and reload %v must be positive", d.ID, w.Damage, w.Reload)
	}
	if w.Splash < 0 || (w.Splash > 0) != (w.SplashRadius > 0) || w.SplashFull < 0 || w.SplashFull > w.SplashRadius {
		return fmt.Errorf("%s: splash %v needs a radius %v, and full damage only within it (got %v)", d.ID, w.Splash, w.SplashRadius, w.SplashFull)
	}
	if w.Arc < 0 || w.Scatter < 0 || (w.Arc > 0 || w.Scatter > 0) && w.ProjectileSpeed == 0 {
		return fmt.Errorf("%s: arc %v and scatter %v need a projectile", d.ID, w.Arc, w.Scatter)
	}
	if w.Homing < 0 || w.Homing > 0 && (w.ProjectileSpeed <= 0 || w.Arc > 0 || w.Torpedo || w.Stomp || w.Throws != "" || !w.TargetLayers.Has(protocol.LayerAir)) {
		return fmt.Errorf("%s: only shots that fly at aircraft home in (%v)", d.ID, w.Homing)
	}
	if w.Fuse < 0 || w.Fuse > 0 && (w.ProjectileSpeed <= 0 || w.Fuse >= w.SplashRadius) {
		return fmt.Errorf("%s: a fuse of %v needs a shell whose splash of %v reaches farther", d.ID, w.Fuse, w.SplashRadius)
	}
	if w.Burst < 0 || (w.Burst > 1) != (w.BurstGap > 0) {
		return fmt.Errorf("%s: a burst of %d needs a gap, single shots have none (got %v)", d.ID, w.Burst, w.BurstGap)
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
	if w.Muzzle.Aft && w.Muzzle.Pivot <= 0 {
		return fmt.Errorf("%s: guns astern need others ahead", d.ID)
	}
	if w.TargetLayers == 0 {
		return fmt.Errorf("%s: armed but can target no layer", d.ID)
	}
	if w.TargetLayers&^protocol.MaskOf(protocol.LayerLand, protocol.LayerNaval, protocol.LayerAir, protocol.LayerOrbital) != 0 {
		return fmt.Errorf("%s: weapon targets unsupported layers %08b", d.ID, w.TargetLayers)
	}
	return nil
}

// checkTransfer: only orbital units and aircraft can transfer, they need a positive
// TransferSpeed, and LandsAs (if set) must be an existing mobile unit that is
// not itself a transfer unit. Defs that cannot transfer carry no transfer stats.
func checkTransfer(d *Def) error {
	if !d.CanTransfer {
		if d.TransferSpeed != 0 || d.LandsAs != "" {
			return fmt.Errorf("%s: transfer stats without CanTransfer", d.ID)
		}
		return nil
	}
	if d.Kind != protocol.DefUnit || d.Layer != protocol.LayerOrbital && d.Layer != protocol.LayerAir {
		return fmt.Errorf("%s: only orbital units and aircraft can transfer", d.ID)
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

// checkLauncher: a launcher is a structure that makes nothing but missiles, and
// either fires them on orders or shoots enemy ones down with them. With more than
// one kind it holds a single one, or it wouldn't know which is up.
func checkLauncher(d *Def) error {
	if d.Magazine == 0 && d.Intercept == 0 {
		for _, b := range d.Builds {
			if m := Get(b); m != nil && m.Ammo {
				return fmt.Errorf("%s makes %s but has no magazine", d.ID, b)
			}
		}
		return nil
	}
	if d.ArmCost > 0 {
		if d.ArmRate <= 0 || d.Magazine <= 0 || d.Intercept <= 0 || len(d.Builds) > 0 {
			return fmt.Errorf("%s: a mobile launcher needs a magazine, a rate and an Intercept, and builds nothing", d.ID)
		}
		return nil
	}
	if d.Kind != protocol.DefStructure || d.Magazine <= 0 || len(d.Builds) == 0 || len(d.Builds) > 1 && d.Magazine > 1 {
		return fmt.Errorf("%s: a launcher is a structure with a magazine for its missile", d.ID)
	}
	for _, b := range d.Builds {
		if m := Get(b); m == nil || !m.Ammo || m.Interplanetary && d.Special.Range <= 0 {
			return fmt.Errorf("%s: %s is no missile it could launch", d.ID, b)
		}
	}
	if (d.Intercept > 0) == (d.Special.Range > 0) {
		return fmt.Errorf("%s: a launcher either fires on orders or intercepts", d.ID)
	}
	return nil
}

// checkShape enforces the CLAUDE.md art rules: bots are spheres (land),
// vehicles boxes (land), air cones (air), naval flat boxes (naval), orbital
// discs (orbital);
// structures are cylinders or blocks, on land or water or in orbit.
func checkShape(d *Def) error {
	if d.Kind == protocol.DefStructure {
		if d.Chassis != protocol.ChassisCylinder && d.Chassis != protocol.ChassisBlock {
			return fmt.Errorf("%s: structures must be cylinders or blocks", d.ID)
		}
		if d.Layer == protocol.LayerAir {
			return fmt.Errorf("%s: structures sit on land or water, or float in orbit", d.ID)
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
