// Package ai is a simple computer opponent. It plays like a human client:
// it reads protocol.Snapshots and sends protocol.Commands. It never touches
// sim state, so the same AI works locally, on a server, or over the network.
//
// Behavior (CLAUDE.md "simple AI"): builders put up extractors, energy and
// factories around the base; factories make a couple of fabricators, then
// alternate light and heavy combat units; when enough combat units are idle,
// they attack-move at the enemy commander in a wave. Waves walk in legs and
// gather at each stop, wait for the next wave when the enemies ahead are too
// strong, and attack together (AI-2, march.go). They re-aim every few seconds
// as the commander moves, and units near it attack it directly. A wave that is
// losing pulls back to the wave behind it or home; a
// wave weaker than the enemy's home defenders raids an outlying extractor
// instead. Enemy units near the base or its structures draw the units at
// home out to fight them, and a serious attack recalls the waves. The
// commander stays home building.
//
// Sieges (AI-3, siege.go): artillery takes turrets down from out of their
// reach while the rest of the wave waits.
//
// Air and naval (T9b): an air factory once the economy is established, and
// a naval factory only where the sea reaches the enemy. Bombers join waves;
// fighters (air only) stay home and answer air threats, and every factory
// that can makes anti-air first while the enemy has more armed air than the
// AI has anti-air. Defenders each attack the nearest threat they can hit.
// Naval units sail as separate fleets to the water closest to the enemy
// commander (fleet.go), and what they are goes by the enemy's (ships.go).
//
// Orbital (T9c): once the economy is established and metal floats, an
// orbital launcher; up to maxStrike laser satellites that attack the enemy
// commander on their own. Against enemy orbital units, a launcher early and
// orbital fighters that hunt them anywhere on the body.
//
// T16: satellites first take out the enemy turrets and factories near their
// path to the enemy commander (or near the commander). Fighters that have no
// threat to answer escort the units enemies of their kind could hit: orbital
// fighters the satellites, air fighters a wave's bombers. Once the economy is
// established, the launcher sends an orbital lander to the moon, and the
// fabricator it lands as builds extractors (and a turret) there.
//
// T19: while the counter-launcher (or its fighters) is building and metal
// runs short, the other factories queue nothing. Satellites spread over
// distinct targets, and the launcher builds escort fighters with the first
// satellites.
//
// BAL-1: after 15 minutes (strikeCommanderAfter), satellites shoot the enemy
// commander whenever it is in sight, ending long ground stalemates.
//
// G7 fog of war (fog.go): the AI gets the snapshot its own team sees, so it
// knows only enemies in its vision. It remembers where the enemy commander
// was last seen (before that, the enemy start: known map info), attacks it
// by ID only while it is in sight, and searches metal spots once a
// remembered spot turns out empty.
//
// Determinism: decisions depend only on the snapshots it is given and its own
// state. It uses no randomness, iterates slices in ID order, and never ranges
// over a map.
package ai

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Tuning. Distances are world units (planet radius ~500).
const (
	ThinkEvery = 20 // ticks between decisions (1 s at 20 Hz)

	baseRadius   = 300.0  // structures (other than extractors) go within this of the base
	spotRadius   = 1300.0 // extractors go on spots within this walk of the base (M3: 900 → 1300, the next metal cluster is often farther than 900)
	openingReach = 150.0  // opening extractors: only spots this close to the builder
	maxTurrets   = 2
	spacing      = 6.0 // extra gap the AI leaves between its own structures
	reserveTicks = 60 * 20
	// Waves are sized by the metal cost of their units, not by count, so
	// they stay as strong when unit costs change (R2a). The first ones are
	// small (early pressure); from the third on a wave is about what the AI
	// earns in waveIncome seconds (AI-2), so armies grow with the economy
	// instead of leaving in steady trickles of 1,000 metal.
	firstWaveMetal = 480.0
	waveStepMetal  = 1000.0
	minWaveCap     = 1000.0
	waveIncome     = 60.0
	earlyUnits     = 12    // combat units before Scrappers get rare (pick)
	scrapperEvery  = 6     // ... to every this many-th
	closeEvery     = 6     // every this many-th unit is one that fights up close
	closeReach     = 70.0  // which means a weapon range below this
	wantFabs       = 2     // fabricators per AI (the commander builds too)
	maxFactories   = 6     // land factories, more only for income above what these spend (factoryCap)
	stockTime      = 120.0 // a stockpile above the usual capacity should be spent in this many seconds
	maxStorage     = 1     // metal storages, built when metal would go to waste
	minFactories   = 2     // built unconditionally; more only while metal piles up

	// assistDist is the shared placement rule's: an order this close to an
	// unfinished structure of the same def and owner joins it rather than overlapping.
	assistDist = placement.AssistDist

	// Army.
	commanderLeash = 250.0    // once a fabricator is out, the commander builds only within this walk of the base
	reaimEvery     = 5 * 20   // ticks between wave re-aims (5 s)
	reaimDist      = 60.0     // re-issue an order when its target moved this far
	focusDist      = 200.0    // wave units this close to the enemy commander attack it directly
	defendRadius   = 300.0    // enemy units this close to the base are a threat
	guardRadius    = 120.0    // ... or this close to one of the AI's structures
	waveWait       = 300 * 20 // launch a wave of at least half the size after waiting this long (ticks)

	// Retreat, raids and recall (T9a).
	homeRadius   = 150.0 // a retreating unit this close to the base is home again
	rallyDist    = 100.0 // retreating units walk to a point this far from the base, toward the enemy
	enemyBase    = 300.0 // enemy armed units/turrets this close to the enemy commander defend it
	outlyingDist = 300.0 // raid targets: enemy extractors at least this far from the enemy commander
	raidGuard    = 150.0 // enemy armed units/turrets this close to an extractor guard it
	seriousUnits = 3     // a serious attack (recalls waves) needs at least this many enemies at the base

	// Air and naval (T9b).
	airAfter   = 5        // extractors before the air factory (sooner once enemy air shows up)
	navalWalk  = 450.0    // a naval factory site must touch land within this walk of the base
	coastReach = 250.0    // ... and its sea must come this close to the enemy's start
	fleetSize  = 3        // naval combat units sail once this many are ready
	minAA      = 3        // anti-air units wanted once the enemy has any armed air
	maxAA      = 10       // ... and at most this many, however much air was seen
	airMemory  = 150 * 20 // enemy air stays "seen" this long after it was last in view (ticks)
	maxWaveAA  = 2
	maxAATurr  = 4 // AA turrets, at most; one once air is seen, one more per aaTurrPer enemy air seen
	aaTurrPer  = 3
	aaWavePer  = 6    // a wave takes one mobile AA unit per this many enemy air seen, at most maxWaveAA
	aaEconomy  = 60.0 // every second AA turret stands within this of one of the AI's extractors

	// Orbital (T9c).
	orbitAfter  = 8    // extractors before the launcher (sooner against enemy orbital strike units)
	orbitIncome = 60.0 // ... and metal income per second (M1: income is ~3.5x what it was)
	maxStrike   = 3    // orbital strike units (laser satellites), finished + queued

	// Urgent-build priority (T19).
	holdLow  = 0.1 // an urgent build holds other factory production once metal storage falls below this fraction
	holdHigh = 0.5 // ... until storage is back above this fraction (or the build is done)

	// Energy (E1, E2): builders drain ~45-75 energy per metal spent, so plants are built to keep energy income at energyRatio x
	// metal income, or when storage falls below energyLow with demand above
	// income.
	energyRatio = 70
	energyLow   = 0.05

	// Satellite escorts (T19): orbital fighters built with the first
	// satellites (one after each, finished + queued), whatever the enemy has.
	maxEscorts = 2

	// Satellite targeting (T16).
	strikePath = 150.0 // satellites take out turrets/factories this close to their path to the enemy commander first
	// BAL-1 stalemate breaker: from this tick on, satellites skip the
	// turrets and factories and shoot the enemy commander whenever it is in
	// sight. Before it, games play out as before; after it, a long ground
	// stalemate ends (40-seed sweep: with PA's launcher build rate 30, two
	// games ran past 40,000 ticks without it).
	strikeCommanderAfter = 15 * 60 * 20

	// Moon expansion (T16).
	maxLanders        = 3     // landers sent to each body: a lost outpost is retried this often
	outpostWalk       = 500.0 // outpost extractors: metal spots within this walk of the builder come first, then the ones farther off
	outpostCluster    = 150.0 // landing: the metal spot with the most other spots this close
	outpostGuard      = 150.0 // landing: never at a spot with an enemy structure this close
	outpostTurrets    = 1     // turrets per outpost, after outpostTurretAt extractors
	outpostTurretAt   = 2
	outpostTurretNear = 60.0 // the turret goes this close to the outpost's extractors
)

// Orbital catalog (T9c), found by layer and weapon Targets, not by name:
// launcher is the first structure in the commander's build menu that builds
// orbital units ("" if none).
var launcher = findLauncher()

func findLauncher() protocol.DefID {
	for _, id := range defs.Get(defs.Commander).Builds {
		d := defs.Get(id)
		if d == nil || d.Kind != protocol.DefStructure {
			continue
		}
		for _, b := range d.Builds {
			if bd := defs.Get(b); bd != nil && bd.Layer == protocol.LayerOrbital {
				return id
			}
		}
	}
	return ""
}

// isStrike reports whether def is an orbital unit that can hit the surface
// (land or naval): a laser satellite.
func isStrike(def protocol.DefID) bool {
	d := defs.Get(def)
	return d != nil && d.Layer == protocol.LayerOrbital &&
		(canHit(def, protocol.LayerLand) || canHit(def, protocol.LayerNaval))
}

// isLander reports whether d flies to another body and lands there as a builder.
// The other satellites can fly there too, but the AI keeps them at home.
func isLander(d *defs.Def) bool { return d != nil && d.CanTransfer && d.LandsAs != "" }

// station reports whether d is a structure in orbit. The AI builds none and
// takes no notice of anybody else's: they stand in nobody's way, no army can
// reach them, and its satellites aim at the ground.
func station(d *defs.Def) bool {
	return d != nil && d.Kind == protocol.DefStructure && d.Layer == protocol.LayerOrbital
}

// role is what a combat unit is doing for the AI.
type role uint8

const (
	roleHome    role = iota // at home, waiting for the next wave
	roleWave                // in an attack wave
	roleDefend              // answering a threat near the base
	roleRetreat             // leaving a broken wave, walking home to join the next one
	roleFleet               // naval: sails with the fleet, never in waves or defense
	roleStrike              // orbital strike unit: attacks the enemy commander on its own
	roleEscort              // follows units on its layer that it can protect (escort, T16)
	roleWing                // bombers of a flyer, on their way to a target of their own (wing.go)
	roleAway                // on its way to another body through the teleporters (gates.go)
)

// soldier is one of the AI's finished combat units. Role, wave and aim
// persist across Thinks; position, health and orders come from the latest
// snapshot.
type soldier struct {
	id     protocol.EntityID
	def    protocol.DefID
	layer  protocol.Layer
	pos    mathx.Vec3
	orders int
	hp     float64
	dps    float64
	role   role
	guard  bool              // stays home against satellites, for this Think (guard.go)
	wave   int               // roleWave: number of its wave (see Player.active)
	aim    mathx.Vec3        // where its last AI order sent it (planet-local)
	aimID  protocol.EntityID // target of its last CmdAttack, if any
	to     protocol.BodyID   // roleAway: where to
}

// wave is one launched attack wave. Its units are the soldiers with roleWave
// and this n.
type wave struct {
	n      int               // launch number (1, 2, ...)
	size   int               // units at launch (minus any recalled home)
	raid   bool              // attacking an outlying extractor instead of the commander
	target protocol.EntityID // raid: the extractor

	ferry  bool  // its first stop is on the far side of the teleporters (landing.go)
	harass int   // a rusher's: places near the enemy it has yet to look at before it goes for the commander, -1 = it has (rush.go)
	spot   int   // the metal spot it goes for, as an index, -1 = none yet
	been   []int // the ones it has been to

	// Marching together (march.go).
	stops  []mathx.Vec3 // the stops on its way to goal
	stop   int          // the stop it walks to; len(stops) = attacking
	stopAt uint64       // tick the first units reached that stop (0 = not yet)
	holdAt uint64       // tick the wave gathered there but was too weak to go on (0 = it isn't waiting for more)
	goal   mathx.Vec3   // where the route leads

	// Sieges (siege.go).
	siege     protocol.EntityID   // the turret it is taking down (0 = none)
	siegeAt   uint64              // since when
	siegeSkip []protocol.EntityID // turrets that held out for siegeMax: attacked by everyone
}

// strength is a group's fighting value: total health times total damage per
// second (Lanchester's square law: doubling a group quadruples its value).
type strength struct{ hp, dps float64 }

func (s *strength) add(hp, dps float64) { s.hp += hp; s.dps += dps }
func (s strength) value() float64       { return float64(s.hp * s.dps) }

// dpsOf is a def's damage per second (0 if unarmed).
func dpsOf(d *defs.Def) float64 {
	if d.Weapon.Range <= 0 || d.Weapon.Reload <= 0 {
		return 0
	}
	if d.Weapon.SelfDestruct { // one shot, not one after the other
		return d.Weapon.Damage / selfDestructSpan
	}
	return d.Weapon.DPS()
}

// selfDestructSpan is over how many seconds the one shot of a unit that blows
// itself up counts in comparing strengths: about as long as a tank fights.
const selfDestructSpan = 15

// antiAir reports whether def counts as anti-air (myAA): it can hit aircraft,
// and isn't a light land unit that marches with the waves anyway (the Ripper).
func antiAir(def protocol.DefID) bool {
	d := defs.Get(def)
	return canHit(def, protocol.LayerAir) && !(d.Layer == protocol.LayerLand && canHit(def, protocol.LayerLand) && !d.Advanced)
}

// order records an order the AI is about to send. orders is set to 1 so the
// rest of this Think sees the unit as busy (the snapshot shows it next time).
func (s *soldier) order(r role, aim mathx.Vec3, aimID protocol.EntityID) {
	s.role, s.aim, s.aimID, s.orders = r, aim, aimID, 1
}

// contact is an enemy unit or structure on the AI's body (or, in turrets,
// one of the AI's own armed structures).
type contact struct {
	id        protocol.EntityID
	def       protocol.DefID
	pos       mathx.Vec3
	layer     protocol.Layer
	structure bool
	hp, dps   float64
	owner     protocol.PlayerID
}

// canHit reports whether one of def's weapons can hit something on layer l.
func canHit(def protocol.DefID, l protocol.Layer) bool {
	d := defs.Get(def)
	return d != nil && d.Hits(l)
}

// Player is one AI-controlled player.
type Player struct {
	wrecks    []protocol.WreckState        // wreckage it knows of (salvage.go)
	salvaged  map[protocol.EntityID]uint64 // wreck: the tick from which a builder may be sent to it again
	salvaging map[protocol.EntityID]bool   // builders with a reclaim order
	salvagers []protocol.UnitState         // the finished ones among them, for this look

	helping map[protocol.EntityID]protocol.EntityID // builder: the advanced factory it was sent to help build (advance.go)
	working []work                                  // the busy builders, for this look
	advFabs int                                     // advanced fabricators, finished or on the way

	cannonAt    uint64 // earliest tick of the commander's next Uber Cannon order (cannon.go)
	id          protocol.PlayerID
	teams       []uint8              // everybody's, in ID order (rivals.go)
	healers     []protocol.UnitState // own Welders here that are finished (healers.go)
	healersMade int                  // and all of them, those in a queue too
	friends     []known              // allies' units on the ground here (nukes.go)
	calls       []contact            // enemies at the bases of allies (allies.go)
	td          protocol.TerrainData
	loc         *geo.Locator

	locked  []protocol.DefID // what it can't build in this match (without.go)
	started bool
	base    mathx.Vec3 // direction of the commander at the first observation
	near    []int32    // cells within baseRadius of base, sorted by distance (then index)
	walk    []float64  // per cell: land path length from the base (+Inf if water or unreachable)
	paths   *walkMap   // the body as a graph for walking, (walk.go)
	sea     []int32    // per cell: water body label (-1 on land), see waterBodies
	seaOK   []bool     // per water body: it comes within coastReach of the enemy's start
	shores  [][]int32  // per water body: the cell of it closest to each cell, made when first needed (shore)

	reserved   []reservation // sites ordered but maybe not started yet
	hadFab     bool          // a fabricator has been finished (the commander's leash shortens for good)
	waves      int
	produced   int                  // combat units queued so far (alternates light/heavy)
	army       []soldier            // finished combat units, by ID (merged by observe)
	active     []wave               // launched waves that still have units, by n
	lastReaim  uint64               // tick of the last wave re-aim
	lastWave   uint64               // tick the last wave launched (or the first observation)
	lastFleet  uint64               // tick of the last fleet order pass
	lastOrbit  uint64               // tick of the last strike order pass
	lastEscort uint64               // tick of the last escort order pass
	others     []outpost            // the other bodies (AddTerrain), by body ID
	throwers   []protocol.UnitState // its unit cannons (breaker.go)
	thrownAt   uint64               // when the last crew left (0 = none has)
	gates      []gate               // the AI's own teleporters on every body, by ID (gates.go)
	hold       bool                 // non-urgent factory production is held for an urgent build (T19)

	// Separate land (landing.go).
	lands     []int32              // per cell: the land it is on, 0 = none
	isles     []isle               // the lands, the first is number 1
	homeLand  int32                // the base's
	exiled    int32                // the one the enemy commander is on, 0 = he can be walked to
	out       []protocol.UnitState // the scouts it has sent to separate land, as last seen (missScouts)
	landingTo mathx.Vec3           // where the teleporter goes there, as of landingAt
	landingAt uint64
	flyerAt   uint64 // when the last flying fabricator for it was ordered
	ferryAt   uint64 // when somebody last had a reason to go through (0 = the way is closed)

	// What the AI knows of the enemy's army (foes.go).
	foes, foesBuf []foe      // armed enemy units seen lately, by ID (foesBuf: spare, reused)
	ghostArms     []contact  // armed enemy structures out of view, by ID
	walks         []goalWalk // walking distances to recent wave targets (march.go)
	eyes          []eye      // the AI's own units and how far they see, rebuilt on every Think (fog.go)

	// Scouts and radar (intel.go).
	blips, blipsBuf []blip // blipsBuf: spare, reused
	known           []known
	scouted         []contact                   // enemies only a scout sees, by ID: not in enemies
	spiedOn         []contact                   // buildings only a scout ever saw, out of view, by ID: not in ghosts
	saw             map[protocol.EntityID]uint8 // enemy buildings: who has seen them
	scouts          []protocol.UnitState        // the finished ones, by ID
	scoutAt         uint64                      // when the last one was ordered
	baseSeen        []uint64                    // per player ID: when its commander's place was last in view
	spotSeen        []uint64                    // per td.MetalSpots entry, while there is a scout

	// Artillery buildings (guns.go), missiles (nukes.go) and ships (ships.go).
	gunAim    map[protocol.EntityID]protocol.EntityID // Siege Cannon: what it was told to shoot
	lastAim   uint64
	batteries []mathx.Vec3 // the enemy's, as far as it knows
	alarm     bool         // somebody else has missiles: batteries are worth it
	launchers []protocol.UnitState
	readyAt   uint64               // since when a missile has been ready (0 = none is)
	shipyard  []protocol.UnitState // idle Shipwrights
	shipsMade int                  // for pickShip
	orbit     orbitWork            // corona.go
	hulls     []hull               // enemy ships seen lately, by ID

	// Fog of war memory (G7, fog.go).
	starts    []mathx.Vec3      // every player's start position (SetStarts), index = ID-1
	policy    LandPolicy        // where it lands (planets.go)
	raided    int               // how often satellites went to another planet (skyraid.go)
	startsOn  []protocol.BodyID // and the body that is on, nil = the first (planets.go)
	guessed   bool              // the enemy starts have been put into memory (once)
	rivals    []rival           // what it knows of every enemy player, by ID (rivals.go)
	prey      protocol.PlayerID // the rival it attacks
	lastKnown mathx.Vec3        // where the last rival it attacked was believed to be: where a search starts
	searched  []bool            // per td.MetalSpots entry: looked at since the commander was last seen
	// enemyCmdr (below) is the enemy commander seen now, else remembered;
	// haveEnemy says it is set; seeCmdr says it is in this snapshot, so it
	// can be attacked by ID.

	// Rebuilt by observe on every Think.
	tick      uint64
	alive     bool
	structs   []structure // all structures on the AI's body, any owner, by ID
	builders  []protocol.UnitState
	commander protocol.EntityID
	factories []protocol.UnitState
	fabs      int // finished + queued fabricators
	fabsReady int // finished fabricators
	mine      map[protocol.DefID]int
	enemies   []contact // enemy units and structures on the AI's body, by ID
	ghosts    []contact // enemy structures out of view on the AI's body, where they were last seen (G8), by ID
	turrets   []contact // the AI's own finished armed structures, by ID

	hurt     []patient            // own buildings that need healing (mend.go)
	kingPos  mathx.Vec3           // where it is
	kingLeft float64              // its share of its health
	menders  []protocol.UnitState // builders told to heal it

	enemyCmdr   contact
	haveEnemy   bool
	seeCmdr     bool
	enemyAir    int // armed enemy air units on the AI's body
	airSeen     int // most armed enemy air seen at once, forgotten airMemory ticks after the last sighting
	airSeenAt   uint64
	satsSeen    int // most enemy satellites seen at once lately (guard.go)
	satsSeenAt  uint64
	sky         []skyHole // where satellites of its own were shot (skylance.go)
	flown       []flight
	skyHad      bool // it has had a Skylance
	lastOpen    uint64
	opened      mathx.Vec3 // the Skylance that its bombers were sent at
	opening     bool       // and that more of them are kept for
	tries       int        // how often they went at it
	pads        int        // what the enemies have to make satellites with, on all bodies (skylance.go)
	myAA        int        // the AI's finished combat units that can hit air
	enemyOrbit  int        // armed enemy orbital units on the AI's body
	enemyStrike int        // ... of which can hit the surface (laser satellites)
	myOrbital   int        // the AI's finished orbital units
	myAO        int        // the AI's finished and queued combat units that can hit orbit
	myStrike    int        // the AI's finished and queued orbital strike units
	landers     int        // the AI's landers: queued, on its body, or in transit
	idleLanders []protocol.EntityID
	metal, enrg protocol.Resource
	enrgSoon    float64 // energy income of the AI's unfinished structures (E1)

	style       Style               // style.go
	bombers     bombers             // wing.go
	crew        []protocol.EntityID // artillery.go: the builders of the line of guns
	gunFront    mathx.Vec3          // ... and where it has got to (direction)
	walled      mathx.Vec3          // turtle.go: the side of its fortress that the enemy comes to
	gunLine     bool                // ... with at least one gun
	strikesMade int                 // orbiter.go: laser satellites ordered so far
	landMade    uint64              // striker.go: when its land factories last had their turn
	firstAttack uint64              // the tick before which it doesn't attack

	skill      skill                        // level.go
	looksAt    uint64                       // when it next decides anything
	rests      map[protocol.EntityID]uint64 // until when a factory stands, 0 while it works
	expandedAt uint64                       // when it last went for metal away from its base, 0 = never
	expandedTo mathx.Vec3                   // ... and where

	// Drone Burners (burner.go), and what they leave (fallout.go).
	trips, oldTrips []trip // its own that are finished, by ID
	bombsMade       int    // all of them, those in a queue too
	burnAt          uint64 // when the last was ordered
	burnLooks       uint64 // when it next looks for a place for one
	ducked          []duck // who was told to get out of the way of what

	// Halleys (halley.go), and leaving a planet that is about to end (leave.go).
	later      []outpost            // the bodies that aren't there yet
	bodies     []protocol.BodyState // all of them, as the last snapshot has them
	movers     []mover              // the bodies that can move
	crashes    []crash              // the planets whose orbits lead into each other
	engines    []engine             // everybody's engines, by ID
	pushing    []engine             // its own, as of the last look
	lostOn     []lostEngine         // where it lost one
	anvilOn    protocol.BodyID      // the body it makes ready to send into another, as of anvilAt; 0 = none
	anvilAt    uint64
	kings      []king               // its commanders on all bodies
	transports []protocol.UnitState // its orbital transports, likewise
	allyKings  []protocol.BodyID    // where the commanders of its friends are
	fledTo     protocol.BodyID      // the planet it has chosen to go to
	ferrying   bool                 // a commander is on his way
	gateAt     uint64               // since when he tries to get through the teleporters, 0 = he doesn't
	fleeAt     uint64               // when the army was last told to follow
	homeGone   bool                 // its planet is destroyed, and he hasn't come down on another yet
}

type reservation struct {
	def   protocol.DefID
	dir   mathx.Vec3
	until uint64
}

type structure struct {
	id     protocol.EntityID
	def    protocol.DefID
	owner  protocol.PlayerID
	dir    mathx.Vec3
	radius float64
	built  float64
}

// New returns an AI for player id on the body described by td.
func New(id protocol.PlayerID, td protocol.TerrainData) *Player {
	return &Player{
		id:    id,
		td:    td,
		loc:   locatorOf(&td),
		paths: newWalkMap(&td), // here, while the match loads
		mine:  map[protocol.DefID]int{},

		salvaged:  map[protocol.EntityID]uint64{},
		salvaging: map[protocol.EntityID]bool{},
		helping:   map[protocol.EntityID]protocol.EntityID{},
		saw:       map[protocol.EntityID]uint8{},
		gunAim:    map[protocol.EntityID]protocol.EntityID{},
	}
}

// ID returns the player this AI controls.
func (p *Player) ID() protocol.PlayerID { return p.id }

// Think returns this player's commands for the given snapshot. Call it every
// ThinkEvery ticks (Driver does this).
func (p *Player) Think(s protocol.Snapshot) []protocol.Command {
	if s.Tick < p.looksAt {
		return nil
	}
	p.looksAt = s.Tick + p.skill.looks
	if !p.lasting() {
		p.moveHome(&s)
	}
	p.observe(s)
	if !p.alive {
		return nil
	}
	var cmds []protocol.Command
	p.recallLoaders(&s)
	cmds = p.ferryKings(cmds)
	cmds = p.exodus(cmds)
	cmds = p.breakWorld(cmds)
	cmds = p.build(cmds)
	cmds = p.shipwrights(cmds)
	cmds = p.buildCorona(cmds)
	cmds = p.missiles(cmds)
	cmds = p.aimGuns(cmds)
	cmds = p.produce(cmds)
	cmds = p.attack(cmds)
	cmds = p.expand(cmds)
	cmds = p.cannon(cmds, &s)
	cmds = p.scout(cmds)
	cmds = p.smash(cmds)
	cmds = p.burn(cmds)
	return p.duck(cmds, &s) // fallout.go: last, it takes back what was ordered before
}

// observe rebuilds the AI's view of the world from s.
func (p *Player) observe(s protocol.Snapshot) {
	p.tick = s.Tick
	p.alive = false
	p.structs = p.structs[:0]
	p.builders, p.salvagers, p.working = p.builders[:0], p.salvagers[:0], p.working[:0]
	p.factories = p.factories[:0]
	p.enemies = p.enemies[:0]
	p.wrecks = s.Wrecks // shared and never written: fine to keep until the next look
	p.turrets = p.turrets[:0]
	p.hurt, p.menders, p.kingLeft = p.hurt[:0], p.menders[:0], 1
	p.fabs, p.advFabs = 0, 0
	p.fabsReady = 0
	clear(p.mine)
	p.enrgSoon = 0
	p.haveEnemy = false
	p.enemyAir, p.myAA = 0, 0
	p.enemyOrbit, p.enemyStrike, p.myOrbital, p.myAO, p.myStrike = 0, 0, 0, 0, 0
	p.landers, p.idleLanders = 0, p.idleLanders[:0]
	p.gates = p.gates[:0]
	p.scouts, p.shipyard = p.scouts[:0], p.shipyard[:0]
	p.healers, p.healersMade = p.healers[:0], 0
	p.orbit = orbitWork{fabs: p.orbit.fabs[:0]}
	p.trips, p.oldTrips, p.bombsMade = p.oldTrips[:0], p.trips, 0
	p.noteBodies(&s)
	p.dropGone(&s)
	p.observeEngines(&s)
	p.pads = 0
	for i := range p.others {
		p.others[i].reset(p.tick)
	}
	for _, g := range s.Ghosts {
		if !out(s, g.Owner) {
			p.observeOtherGhost(g)
		}
	}
	p.teams, p.friends = p.teams[:0], p.friends[:0]
	for _, pl := range s.Players {
		p.teams = append(p.teams, pl.Team)
		if pl.ID == p.id {
			p.alive = pl.Alive
			p.metal, p.enrg = pl.Metal, pl.Energy
		}
	}
	p.observeKings(&s)
	old := p.army
	p.army = make([]soldier, 0, len(old)+4)
	var commander *protocol.UnitState
	for i := range s.Units { // sorted by ID
		u := &s.Units[i]
		d := defs.Get(u.Def)
		// Only the AI's own body counts: units on other bodies, and units
		// in transit (Body 0, Pos in system coordinates), are neither
		// threats, targets nor the AI's army (TestAIIgnoresOtherBodies).
		if d != nil && u.Def == defs.OrbitalTitanFrame && u.Owner == p.id && u.Built < 1 {
			p.orbit.frame = u.ID
		}
		if d == nil {
			continue
		}
		p.notePad(&s, u, d)
		if station(d) {
			continue
		}
		if d.Teleporter && d.Kind == protocol.DefStructure && u.Owner == p.id {
			p.gates = append(p.gates, gate{u.ID, u.Body, u.Pos, u.Built >= 1, u.Link})
		}
		if u.Body != p.td.Body {
			p.observeOther(u, d)
			continue
		}
		if d.Kind == protocol.DefStructure {
			p.structs = append(p.structs, structure{u.ID, u.Def, u.Owner, u.Pos.Norm(), d.Radius, u.Built})
		}
		var dps float64
		if u.Built >= 1 {
			dps = dpsOf(d)
		}
		c := contact{u.ID, u.Def, u.Pos, u.Layer, d.Kind == protocol.DefStructure, u.Health, dps, u.Owner}
		if u.Owner != p.id {
			if p.foe(u.Owner) {
				p.enemies = append(p.enemies, c)
				if u.Layer == protocol.LayerAir && dps > 0 {
					p.enemyAir++
				}
				if u.Layer == protocol.LayerOrbital && dps > 0 {
					p.enemyOrbit++
					if isStrike(u.Def) {
						p.enemyStrike++
					}
				}
			} else if u.Owner != 0 && !c.structure && u.Layer != protocol.LayerOrbital {
				p.friends = append(p.friends, known{def: u.Def, pos: u.Pos, worth: d.Cost.Metal})
			}
			continue
		}
		p.mine[u.Def]++
		p.noteHurt(u, d)
		if u.Built < 1 {
			p.enrgSoon += d.Production.Energy
		}
		switch {
		case u.Def == defs.Commander:
			if commander == nil { // the first of them, if it has several (sim/shared.go)
				commander = u
				p.kingPos, p.kingLeft = u.Pos, u.Health/u.MaxHealth
			}
			p.sortBuilder(u)
		case d.Kind == protocol.DefStructure:
			if dps > 0 {
				p.turrets = append(p.turrets, c)
			}
			if len(d.Builds) > 0 && u.Built >= 1 {
				p.factories = append(p.factories, *u)
				for _, q := range u.Queue {
					if qd := defs.Get(q); q == defs.OrbitalFab {
						p.orbit.made++
					} else if q == defs.BotBurner {
						p.bombsMade++
					} else if qd != nil && qd.Tends {
						p.healersMade++
					} else if qd != nil && len(qd.Builds) > 0 && qd.Layer == protocol.LayerNaval {
						// no use on land (ships.go)
					} else if qd != nil && len(qd.Builds) > 0 {
						p.fabs++
						if qd.Advanced {
							p.advFabs++
						}
					} else if antiAir(q) {
						p.myAA++ // queued anti-air counts, so wantAA doesn't over-order
					}
					if canHit(q, protocol.LayerOrbital) {
						p.myAO++ // likewise for wantAO
					}
					if isStrike(q) {
						p.myStrike++
					}
					if isLander(defs.Get(q)) {
						p.landers++
					}
				}
			}
		case d.Tends:
			if p.healersMade++; u.Built >= 1 {
				p.healers = append(p.healers, *u)
			}
		case len(d.Builds) > 0 && u.Layer == protocol.LayerNaval:
			if u.Built >= 1 && u.Orders == 0 {
				p.shipyard = append(p.shipyard, *u)
			}
		case u.Def == defs.OrbitalFab: // no use for a base
			if p.orbit.made++; u.Built >= 1 {
				p.orbit.fabs = append(p.orbit.fabs, *u)
			}
		case d.Lifetime > 0: // a drone fights by itself
		case len(d.Builds) > 0: // fabricator
			p.fabs++
			if d.Advanced {
				p.advFabs++
			}
			if u.Built >= 1 {
				p.fabsReady++
			}
			p.sortBuilder(u)
		case isLander(d): // a lander: not a combat unit (see expand)
			p.landers++
			if u.Built >= 1 && u.Orders == 0 {
				p.idleLanders = append(p.idleLanders, u.ID)
			}
		case isScout(d):
			p.scouts = append(p.scouts, *u)
		case u.Def == defs.BotBurner: // no soldier (burner.go)
			p.noteBurner(u)
		case d.Weapon.Range > 0 && d.Speed > 0:
			if u.Built >= 1 {
				s := soldier{id: u.ID, def: u.Def, layer: d.Layer, pos: u.Pos, orders: u.Orders, hp: u.Health, dps: dps}
				if d.Layer == protocol.LayerNaval { // what hovers is no ship, even over water
					s.role = roleFleet
				}
				if isStrike(u.Def) {
					s.role = roleStrike
					p.myStrike++
				}
				if u.Layer == protocol.LayerOrbital {
					p.myOrbital++
				}
				if antiAir(u.Def) {
					p.myAA++
				}
				if canHit(u.Def, protocol.LayerOrbital) {
					p.myAO++
				}
				// Both lists are sorted by ID: carry role, wave and aim over.
				for len(old) > 0 && old[0].id < u.ID {
					old = old[1:]
				}
				if len(old) > 0 && old[0].id == u.ID {
					s.role, s.wave, s.aim, s.aimID, s.to = old[0].role, old[0].wave, old[0].aim, old[0].aimID, old[0].to
					if s.role == roleAway && s.orders == 0 {
						s.role = roleHome // the way is gone
					}
				}
				p.army = append(p.army, s)
			}
		}
	}
	p.openEyes(s)
	p.setAside(&s)
	if p.enemyAir > 0 {
		p.airSeen, p.airSeenAt = max(p.airSeen, p.enemyAir), p.tick
	} else if p.airSeen > 0 && p.tick >= p.airSeenAt+airMemory {
		p.airSeen = 0
	}
	p.watchOrbit()
	if commander != nil && !p.started { // before remember: rivals are compared by the walk from here
		p.base = commander.Pos.Norm()
		p.near = p.cellsNear(p.base, baseRadius)
		p.walk = p.landDistances(p.loc.Nearest(p.base))
		p.nearestOnFoot()
	}
	p.remember(s, commander)
	p.watchKings()
	p.findKings()
	p.rememberFoes()
	p.rememberTurrets(s)
	p.gatherIntel(&s)
	p.watchAllies(&s)
	p.watchSky(&s)
	p.watchSea()
	if commander == nil && (!p.started || !p.afield()) {
		p.alive = false
		return
	}
	if p.commander = 0; commander != nil {
		p.commander = commander.ID
	} else { // he has left (leave.go), and it goes on without him
		p.kingPos = p.base.Scale(p.td.Radius)
	}
	defer p.exile()
	if !p.started {
		p.started = true
		p.sea, p.seaOK = p.waterBodies()
		p.mapLands()
		p.lastWave = p.tick
	}
	p.reserved = slices.DeleteFunc(p.reserved, func(r reservation) bool { return r.until <= p.tick })
}

// cellsNear returns land and water cells within r of dir, nearest first.
func (p *Player) cellsNear(dir mathx.Vec3, r float64) []int32 {
	type cd struct {
		c int32
		d float64
	}
	var tmp []cd
	for i, c := range p.td.Cells {
		if d := float64(c.AngleTo(dir) * p.td.Radius); d <= r {
			tmp = append(tmp, cd{int32(i), d})
		}
	}
	slices.SortFunc(tmp, func(a, b cd) int {
		if c := cmp.Compare(a.d, b.d); c != 0 {
			return c
		}
		return cmp.Compare(a.c, b.c)
	})
	out := make([]int32, len(tmp))
	for i, t := range tmp {
		out[i] = t.c
	}
	return out
}

// landDistances returns, per cell, the shortest walk from cell start over
// walkable land cells (Dijkstra along the cell graph, edge length = arc
// between cell centers). Water, cliff (T2) and unreachable cells get +Inf. The heap breaks distance
// ties by cell index, so the result is deterministic.
func (p *Player) landDistances(start int32) []float64 {
	return p.paths.from(start)
}

// waterBodies labels connected water cells (0, 1, ... in order of their
// lowest cell index; -1 on land) and reports, per water body, whether any of
// its cells is within coastReach of an enemy commander (as first seen): a
// fleet launched there can reach the enemy's coast.
func (p *Player) waterBodies() (label []int32, ok []bool) {
	label = make([]int32, len(p.td.Cells))
	for i := range label {
		label[i] = -1
	}
	if !p.td.Look.Kind.Sails() { // lava
		return label, nil
	}
	var queue []int32
	for start := range p.td.Cells {
		if !p.td.Water[start] || label[start] >= 0 {
			continue
		}
		n := int32(len(ok))
		reaches := false
		label[start] = n
		queue = append(queue[:0], int32(start))
		for len(queue) > 0 {
			c := queue[0]
			queue = queue[1:]
			if !reaches && p.nearRival(p.td.Cells[c].Scale(p.td.Radius), coastReach) {
				reaches = true
			}
			for _, nb := range p.td.Neighbors[c] {
				if p.td.Water[nb] && label[nb] < 0 {
					label[nb] = n
					queue = append(queue, nb)
				}
			}
		}
		ok = append(ok, reaches)
	}
	return label, ok
}

// count returns how many of def the AI has (finished, under construction, or
// reserved).
func (p *Player) count(def protocol.DefID) int {
	n := p.mine[def]
	for _, r := range p.reserved {
		if r.def == def {
			n++
		}
	}
	return n
}

// build gives each idle builder one structure to build.
func (p *Player) build(cmds []protocol.Command) []protocol.Command {
	if p.fabsReady > 0 {
		p.hadFab = true
	}
	p.breakOffSalvage()
	p.breakOffMending()
	for _, b := range p.builders {
		leash := p.spotReach()
		if b.ID == p.commander && p.hadFab {
			// Fabricators take the far spots; the commander stays home,
			// even after they die (new ones get queued).
			leash = commanderLeash
		}
		if cmd, ok := p.landingJob(&b); ok {
			if cmd.Kind == protocol.CmdBuild {
				p.reserved = append(p.reserved, reservation{cmd.Def, cmd.Pos, p.tick + reserveTicks})
			}
			cmds = append(cmds, cmd)
			continue
		}
		if cmd, ok := p.mend(&b, false); ok {
			cmds = append(cmds, cmd)
			continue
		}
		if cmd, ok := p.salvage(&b, false); ok {
			cmds = append(cmds, cmd)
			continue
		}
		if cmd, ok := p.advance(&b, leash); ok && !slices.Contains(p.crew, b.ID) {
			if cmd.Kind == protocol.CmdBuild {
				p.reserved = append(p.reserved, reservation{cmd.Def, cmd.Pos, p.tick + reserveTicks})
			}
			cmds = append(cmds, cmd)
			continue
		}
		if cmd, ok := p.finishGate(&b, p.td.Body, &p.reserved); ok {
			cmds = append(cmds, cmd)
			continue
		}
		var def protocol.DefID
		var dir mathx.Vec3
		ok := false
		if buildsGates(b.Def) && p.wantHomeGate() {
			def = defs.Teleporter
			dir, ok = p.baseSite(def)
		}
		if w := p.how().works; !ok && w != nil {
			if def, dir, ok = w(p, &b); ok && def == "" {
				continue // it waits
			}
		}
		if !ok {
			def, dir, ok = p.lookout(&b)
		}
		if !ok {
			def, dir, ok = p.nextBuild(b.Pos.Norm(), leash)
			if !ok || def == defs.DefenseTurret {
				if d, at, good := p.lookout(&b); good {
					def, dir, ok = d, at, true
				}
			}
		}
		if !ok {
			if cmd, ok := p.salvage(&b, true); ok {
				cmds = append(cmds, cmd)
			} else if cmd, ok := p.mend(&b, true); ok {
				cmds = append(cmds, cmd)
			}
			continue
		}
		if def == defs.MetalExtractor {
			p.expands(dir.Scale(p.td.Radius))
		}
		p.reserved = append(p.reserved, reservation{def, dir, p.tick + reserveTicks})
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdBuild,
			Units: []protocol.EntityID{b.ID}, Body: p.td.Body, Pos: dir, Def: def})
	}
	return cmds
}

// nextBuild picks the next structure and its site for a builder at from: the
// first entry of a priority list whose condition holds and that has a valid
// site. Opening: nearby extractors, an energy plant, a factory. Then energy
// when it runs short, farther extractors, a second factory, an air factory
// and a naval factory once the economy is established (air sooner if the
// enemy has armed air; naval only where the sea reaches the enemy), more
// land factories while metal piles up, a metal storage when it would go to
// waste, a few turrets. Extractors must be
// within leash of the base.
func (p *Player) nextBuild(from mathx.Vec3, leash float64) (protocol.DefID, mathx.Vec3, bool) {
	extractors := p.extractors()
	factories := p.count(defs.BotFactory) + p.count(defs.VehicleFactory)
	h := p.how()
	wantAir := p.count(defs.AirFactory) < h.airfields(p) || p.opening && p.tries > 0 && p.count(defs.AirFactory) < openFields || p.count(defs.AirFactory) < 1 && (factories >= minFactories && extractors >= airAfter && p.tick >= h.noAir || p.enemyAir > 0 || p.wantLanding())
	wantAir = wantAir && !(p.trapped() && p.alone()) // none of them gets to the enemy in time
	wantNaval := p.count(defs.NavalFactory) < 1 && factories >= minFactories && extractors >= airAfter && p.tick >= h.noSea
	floating := p.floating()
	energyTight := p.wantEnergy()
	noLauncher := launcher != "" && p.count(launcher) < 1
	plan := []struct {
		def   protocol.DefID
		when  bool
		reach float64 // extractors: max distance from the builder
	}{
		{p.firstFactory(), h.rush > 0 && factories < 1, 0},
		{defs.MetalExtractor, extractors < 2, openingReach},
		{p.firstFactory(), factories < min(h.rush, 2), 0},
		{defs.EnergyPlant, p.count(defs.EnergyPlant) < 1, 0},
		{p.firstFactory(), factories < 1, 0},
		{defs.EnergyPlant, energyTight, 0},
		{defs.AirFactory, h.airEarly && wantAir, 0},
		{p.firstFactory(), factories < h.rush && extractors >= rushExtractors, 0},
		{defs.DefenseTurret, p.count(defs.DefenseTurret) < h.earlyTurrets(extractors), 0},
		{defs.OrbitTurret, p.count(defs.OrbitTurret) < p.wantSkylances(), 0},
		{launcher, noLauncher && p.wantAO(), 0},                        // counter enemy orbit first
		{launcher, noLauncher && p.alone() && p.orbitReady(), 0},       // the way to the others
		{launcher, p.wantPad(), 0},                                     // skyraid.go
		{launcher, noLauncher && p.wary(), 0},                          // leave.go
		{defs.AATurret, p.count(defs.AATurret) < p.wantAATurrets(), 0}, // enemy air seen
		{defs.MetalStorage, factories >= maxFactories && p.nearCap() && p.count(defs.MetalStorage) < maxStorage, 0},
		{defs.MetalExtractor, true, p.spotReach()},
		{p.secondFactory(), factories < minFactories && extractors >= h.landAt, 0},
		{defs.AirFactory, wantAir, 0},
		{defs.NavalFactory, wantNaval, 0},
		{launcher, noLauncher && (p.orbitReady() && (floating || h.orbitAt > 0 && p.tick >= h.orbitAt) || p.wantGuard()), 0},
		{p.nextFactory(), factories < p.factoryCap() && floating, 0},
		{defs.DefenseTurret, p.count(defs.DefenseTurret) < h.turrets, 0},
	}
	for _, step := range plan {
		if !step.when {
			continue
		}
		var dir mathx.Vec3
		var ok bool
		if step.def == defs.MetalExtractor {
			dir, ok = p.spotSite(from, step.reach, leash)
		} else if step.def == defs.AATurret {
			dir, ok = p.aaSite()
		} else {
			dir, ok = p.baseSite(step.def)
		}
		if ok {
			return step.def, dir, true
		}
	}
	return "", mathx.Vec3{}, false
}

// spotSite returns the free metal spot closest to from, within reach of from
// (straight line) and within leash of the base (walking distance over land,
// so a spot just across a strait doesn't send a builder on a long detour).
func (p *Player) spotSite(from mathx.Vec3, reach, leash float64) (mathx.Vec3, bool) {
	best, bestD := mathx.Vec3{}, -1.0
	for _, s := range p.td.MetalSpots { // ascending cell index: ties go to the lower index
		dir := p.td.Cells[s]
		if p.walk[s] > leash || dir.AngleTo(from)*p.td.Radius > reach {
			continue
		}
		if _, ok := p.canPlace(defs.MetalExtractor, dir); !ok || p.reservedNear(defs.MetalExtractor, dir, 0) {
			continue
		}
		if d := dir.AngleTo(from); (bestD < 0 || d < bestD) && p.mayExpand(dir.Scale(p.td.Radius)) {
			best, bestD = dir, d
		}
	}
	return best, bestD >= 0
}

// nearestOnFoot sorts p.near by the walk from the base instead of the straight
// line: a site just across a cliff or an inlet is not near for the builder, nor
// for what a factory there makes. Cells nobody can walk to (water, for the
// naval factory; other landmasses) come last, still closest first.
func (p *Player) nearestOnFoot() {
	slices.SortStableFunc(p.near, func(a, b int32) int {
		if math.IsInf(p.walk[a], 1) && math.IsInf(p.walk[b], 1) {
			return 0
		}
		return cmp.Compare(p.walk[a], p.walk[b])
	})
}

// onFoot reports whether land units can get to pos (true while the base isn't
// known yet).
func (p *Player) onFoot(pos mathx.Vec3) bool {
	return p.walk == nil || !math.IsInf(p.walk[p.loc.Nearest(pos.Norm())], 1)
}

// baseSite returns the valid cell nearest the base for def, leaving spacing
// around the AI's structures and never covering a metal spot. Naval sites
// must also pass navalSite.
func (p *Player) baseSite(def protocol.DefID) (mathx.Vec3, bool) {
	if site, ok := p.homeSite(def, true); ok {
		return site, true
	}
	return p.homeSite(def, false)
}

// homeSite is baseSite, with the ground in front of factory doors left free or not.
func (p *Player) homeSite(def protocol.DefID, doors bool) (mathx.Vec3, bool) {
	d := defs.Get(def)
	if p.barred(def) {
		return mathx.Vec3{}, false
	}
	for _, c := range p.near {
		dir := p.td.Cells[c]
		if d.Layer == protocol.LayerNaval && !p.navalSite(c) {
			continue
		}
		if p.coversSpot(dir, d.Radius+spacing) || p.reservedNear(def, dir, spacing) {
			continue
		}
		crowded := false
		for _, s := range p.structs {
			if dir.AngleTo(s.dir)*p.td.Radius < d.Radius+s.radius+spacing {
				crowded = true
				break
			}
		}
		if crowded || doors && p.blocksDoor(d, dir) {
			continue
		}
		if site, ok := p.canPlace(def, dir); ok {
			return site, true
		}
	}
	return mathx.Vec3{}, false
}

const (
	doorStep = 11.0 // this far in front of a factory is where its units come out
	doorRoom = 11.0 // and so much room they need around it: a large tank's
)

// door is where units come out of a factory of d at dir; ok = false if it has no door on the ground.
func door(d *defs.Def, dir mathx.Vec3, planet float64) (mathx.Vec3, bool) {
	if d.Layer == protocol.LayerOrbital || !slices.ContainsFunc(d.Builds, func(id protocol.DefID) bool {
		b := defs.Get(id)
		return b.Speed > 0 && (b.Layer == protocol.LayerLand || b.Layer == protocol.LayerNaval)
	}) {
		return mathx.Vec3{}, false
	}
	a := (d.Radius + doorStep) / planet
	return dir.Scale(mathx.Cos(a)).Add(placement.DefaultFacing(dir).Scale(mathx.Sin(a))), true
}

// blocksDoor reports whether d at dir would stand in front of the door of a factory
// that the AI has or plans, or whether something stands in front of its own.
func (p *Player) blocksDoor(d *defs.Def, dir mathx.Vec3) bool {
	near := func(a, b mathx.Vec3, r float64) bool { return float64(a.AngleTo(b)*p.td.Radius) < r+doorRoom }
	own, mine := door(d, dir, p.td.Radius)
	blocks := func(def protocol.DefID, at mathx.Vec3) bool {
		o := defs.Get(def)
		if mine && near(own, at, o.Radius) {
			return true
		}
		out, ok := door(o, at, p.td.Radius)
		return ok && near(out, dir, d.Radius)
	}
	return slices.ContainsFunc(p.structs, func(s structure) bool { return s.owner == p.id && blocks(s.def, s.dir) }) ||
		slices.ContainsFunc(p.reserved, func(r reservation) bool { return blocks(r.def, r.dir) })
}

// navalSite reports whether water cell c suits a naval factory: a builder
// can reach it (a land neighbor within navalWalk of the base) and its water
// body comes within coastReach of the enemy's start.
func (p *Player) navalSite(c int32) bool {
	if p.sea[c] < 0 || !p.seaOK[p.sea[c]] {
		return false
	}
	for _, nb := range p.td.Neighbors[c] {
		if p.walk[nb] <= navalWalk {
			return true
		}
	}
	return false
}

func (p *Player) coversSpot(dir mathx.Vec3, r float64) bool {
	for _, s := range p.td.MetalSpots {
		if dir.AngleTo(p.td.Cells[s])*p.td.Radius < r {
			return true
		}
	}
	return false
}

// reservedNear reports whether a reserved site would overlap def at dir.
func (p *Player) reservedNear(def protocol.DefID, dir mathx.Vec3, gap float64) bool {
	r := defs.Get(def).Radius
	for _, res := range p.reserved {
		if dir.AngleTo(res.dir)*p.td.Radius < r+defs.Get(res.def).Radius+gap {
			return true
		}
	}
	return false
}

// canPlace checks a site with the shared placement rules (internal/placement,
// the same call the sim makes) against the AI's view of the structures on its
// body. It returns the snapped direction (an extractor is centered on its spot).
func (p *Player) canPlace(def protocol.DefID, dir mathx.Vec3) (mathx.Vec3, bool) {
	d := defs.Get(def)
	if d == nil || p.barred(def) {
		return dir, false
	}
	pd := placement.Def{ID: d.ID, Structure: d.Kind == protocol.DefStructure, Radius: d.Radius,
		Layer: d.Layer, NeedsMetalSpot: d.NeedsMetalSpot, Engine: d.Engine, Upgrades: d.Upgrades}
	r := placement.Check(p.placeTerrain(), pd, p.id, dir.Norm(), p.placeStructs)
	return r.Dir, r.OK
}

// placeTerrain is the AI's body as placement sees it.
func (p *Player) placeTerrain() placement.Terrain {
	return placement.Terrain{Radius: p.td.Radius, Cells: p.td.Cells, Water: p.td.Water,
		MetalSpots: p.td.MetalSpots, Cliff: p.td.Cliff, Loc: p.loc, Lava: !p.td.Look.Kind.Sails(), Moves: p.td.Engines > 0}
}

// placeStructs yields p.structs (by ID) as placement structures.
func (p *Player) placeStructs(yield func(placement.Structure) bool) {
	for _, s := range p.structs {
		if !yield(placement.Structure{ID: s.id, Owner: s.owner, Def: s.def, Dir: s.dir, Radius: s.radius, Built: s.built}) {
			return
		}
	}
}

// orbitReady reports whether the economy is established enough for orbit:
// wantEnergy reports whether the AI should build another energy plant (E1).
// Builders drain ~45-75 energy per metal they spend (E2), so energy income has to keep
// up with metal income: the target is energyRatio energy per metal, counting
// plants already under construction or ordered. A stall (storage dry and
// demand above income) also asks for one, unless one is already coming.
func (p *Player) wantEnergy() bool {
	soon := p.enrgSoon
	for _, r := range p.reserved {
		if d := defs.Get(r.def); d != nil {
			soon += d.Production.Energy
		}
	}
	if p.enrg.Income+soon < float64(energyRatio*p.budget())+p.gunEnergy()+p.ferryEnergy()+p.crossEnergy() {
		return true
	}
	return p.energyStalled() && soon == 0
}

// orbitAfter extractors, minFactories land factories and orbitIncome metal
// income. It gates starting each strike unit, and (with metal floating, so
// orbit starts on what the land factories leave over) the launcher.
func (p *Player) orbitReady() bool {
	spots, income := p.orbitFrom()
	return p.extractors() >= spots &&
		p.count(defs.BotFactory)+p.count(defs.VehicleFactory) >= minFactories &&
		p.metal.Income >= income
}

// floating reports whether metal is piling up: over half of the usual capacity.
func (p *Player) floating() bool { return p.metal.Stored > float64(0.5*p.usualCap()) }

// usualCap is the metal capacity the thresholds here are fractions of: the
// commander's own storage. A Metal Storage adds 13 times as much, which
// would put half of capacity out of reach.
func (p *Player) usualCap() float64 {
	return min(p.metal.Capacity, defs.Get(defs.Commander).Storage.Metal)
}

// nearCap reports whether metal is about to go to waste. A stockpile above
// capacity doesn't count: it is being spent, and storage wouldn't save it.
func (p *Player) nearCap() bool {
	m := p.metal
	return m.Stored > float64(0.9*m.Capacity) && m.Stored <= m.Capacity && m.Income > m.Demand
}

// budget is the metal per second the AI can spend: its income, and what it
// has stored above the usual capacity spread over stockTime.
// The stockpile counts once the first factories stand: before that the power
// plants for it would only delay them.
func (p *Player) budget() float64 {
	if p.mine[defs.BotFactory]+p.mine[defs.VehicleFactory] < minFactories {
		return p.metal.Income
	}
	return p.metal.Income + max(0, p.metal.Stored-p.usualCap())/stockTime
}

// factoryCap is how many land factories the AI builds while metal piles up:
// maxFactories, plus what it takes to spend the budget that those and the air
// and naval factories can't. While energy is short, more factories would only
// slow the others down.
func (p *Player) factoryCap() int {
	if p.skill.factories > 0 {
		return p.skill.factories
	}
	if p.energyStalled() {
		return maxFactories
	}
	rate := defs.Get(defs.VehicleFactory).BuildRate
	busy := maxFactories + p.count(defs.AirFactory) + p.count(defs.NavalFactory)
	spare := p.budget() - float64(rate*float64(busy))
	return maxFactories + int(max(0, spare)/rate)
}

// energyStalled reports whether energy storage has run dry with demand above
// income.
func (p *Player) energyStalled() bool {
	return p.enrg.Stored < float64(energyLow*p.enrg.Capacity) && p.enrg.Demand > p.enrg.Income
}

// orbitThreat reports whether enemy orbital units threaten the AI: it has
// strike units that can hit the AI's surface units, or armed orbital units
// while the AI has orbital units of its own.
func (p *Player) orbitThreat() bool {
	return p.enemyStrike > 0 || p.enemyOrbit > 0 && p.myOrbital > 0
}

// wantAO reports whether the AI should build units that can hit orbit: there
// is an orbital threat and the AI has fewer orbit-capable units (finished or
// queued) than the enemy has armed orbital units.
func (p *Player) wantAO() bool {
	return p.orbitThreat() && p.myAO < p.enemyOrbit
}

// nextFactory is the land factory the AI adds once metal piles up: as many for
// bots as for vehicles. Bot factories make the Lobbers, which destroy more
// metal than they cost, but they need the vehicles' tanks in front (AI-6).
func (p *Player) nextFactory() protocol.DefID {
	if h := p.how(); h.nextFactory != nil {
		return h.nextFactory(p)
	}
	if p.count(defs.BotFactory) < p.count(defs.VehicleFactory) {
		return p.firstFactory()
	}
	return p.secondFactory()
}

// pick is the next combat unit among those a factory can make: each in turn,
// but after the first few of a match only every scrapperEvery-th from a bot
// factory is a Scrapper. They win early raids and die in a battle line (AI-6).
// The basic units that have to get close to do anything are for variety, every
// closeEvery-th: Lobbers and tanks kill more for their metal.
func (p *Player) pick(f protocol.DefID, combat []protocol.DefID) protocol.DefID {
	if own := p.how().picks; own != nil {
		if id, ok := own(p, f, combat); ok {
			return id
		}
	}
	near := slices.DeleteFunc(slices.Clone(combat), func(id protocol.DefID) bool { return !fightsClose(id) })
	combat = slices.DeleteFunc(slices.Clone(combat), fightsClose)
	if len(near) > 0 && (len(combat) == 0 || p.produced%closeEvery == closeEvery-1) {
		return near[p.produced/closeEvery%len(near)]
	}
	if p.produced >= earlyUnits && len(combat) > 1 && combat[0] == defs.BotRaider && p.produced%p.how().scrapperEvery != 0 {
		combat = combat[1:]
	}
	return combat[p.produced%len(combat)]
}

// fightsClose reports whether def is a basic unit with less reach than a
// Scrapper (Arclight, Kiln).
func fightsClose(def protocol.DefID) bool {
	d := defs.Get(def)
	return !d.Advanced && d.Layer == protocol.LayerLand && d.Weapon.Range < closeReach
}

// wantEscort reports whether the AI should build an escort for its
// satellites (T19): with the economy established, fewer orbit-capable units
// (finished or queued) than strike units, and fewer than maxEscorts. So the
// launcher alternates satellite, fighter, satellite, fighter, satellite.
// Without it fighters only came against enemy orbital units (wantAO), and
// the escort logic (escort.go) rarely had anyone to send.
func (p *Player) wantEscort() bool {
	return p.orbitReady() && p.myAO < p.guardsWanted()+min(maxEscorts, p.myStrike)
}

// wantAA reports whether the AI should build anti-air units: the enemy has
// armed air and the AI has fewer air-capable units than max(minAA, its count).
func (p *Player) wantAA() bool {
	return p.airSeen > 0 && p.myAA < min(maxAA, max(minAA, p.airSeen))
}

// wantAATurrets is how many AA turrets the AI wants: none until it has seen
// armed enemy air, then one, and one more per aaTurrPer enemy air seen, up to
// maxAATurr.
func (p *Player) wantAATurrets() int {
	if p.airSeen == 0 {
		return 0
	}
	return min(maxAATurr, 1+p.airSeen/aaTurrPer)
}

// aaSite places AA turrets alternately at the base (nearest free cell) and
// beside an extractor (the free cell nearest the base within aaEconomy of
// one), falling back to the base.
func (p *Player) aaSite() (mathx.Vec3, bool) {
	if p.count(defs.AATurret)%2 == 1 {
		d := defs.Get(defs.AATurret)
		for _, c := range p.near {
			dir := p.td.Cells[c]
			near := false
			for _, s := range p.structs {
				if isExtractor(s.def) && s.owner == p.id && dir.AngleTo(s.dir)*p.td.Radius < aaEconomy {
					near = true
					break
				}
			}
			if !near || p.coversSpot(dir, d.Radius+spacing) || p.reservedNear(defs.AATurret, dir, spacing) {
				continue
			}
			crowded := false
			for _, s := range p.structs {
				if dir.AngleTo(s.dir)*p.td.Radius < d.Radius+s.radius+spacing {
					crowded = true
					break
				}
			}
			if crowded {
				continue
			}
			if site, ok := p.canPlace(defs.AATurret, dir); ok {
				return site, true
			}
		}
	}
	return p.baseSite(defs.AATurret)
}

// urgent reports whether an urgent build is underway (T19): while enemy
// orbital units threaten the AI, its launcher is ordered or unfinished (the
// counter-launcher), or it is up and the AI still wants units that can hit
// orbit (wantAO) or a factory is building one.
func (p *Player) urgent() bool {
	if launcher == "" || !p.orbitThreat() {
		return false
	}
	have := false
	for _, s := range p.structs {
		if s.owner == p.id && s.def == launcher {
			if s.built < 1 {
				return true
			}
			have = true
		}
	}
	if !have {
		// Ordered, the builder is on its way?
		return slices.ContainsFunc(p.reserved, func(r reservation) bool { return r.def == launcher })
	}
	if p.wantAO() {
		return true // the launcher is up and the counter units are still wanted
	}
	for _, f := range p.factories {
		if len(f.Queue) > 0 && canHit(f.Queue[0], protocol.LayerOrbital) && p.myAO <= p.enemyOrbit {
			return true
		}
	}
	return false
}

// updateHold decides whether non-urgent factory production is held (T19).
// The flow economy slows every build by the same factor when metal runs out,
// so a counter-launcher competing with six factories crawls (~7% speed). The
// hold starts when an urgent build is underway, metal demand exceeds income
// and storage is below holdLow (of the usual capacity); it ends when storage is back above holdHigh
// (the urgent build then runs at full speed) or nothing urgent is left. The
// gap keeps it from flapping. Holding only stops new queue orders, so it
// sends no commands of its own.
func (p *Player) updateHold() {
	switch m := p.metal; {
	case !p.urgent() && !p.breaking():
		p.hold = false
	case m.Stored >= float64(holdHigh*p.usualCap()):
		p.hold = false
	case m.Stored < float64(holdLow*p.usualCap()) && m.Demand > m.Income:
		p.hold = true
	}
}

// produce keeps every finished factory busy with one item at a time. Combat
// units are picked (pick) among those that can hit the ground (the enemy commander's
// layer); units that can only hit air are built while wantAA holds, and then
// every factory that can make an air-capable unit makes that first. While
// production is held for an urgent build, only anti-orbit units are queued.
func (p *Player) produce(cmds []protocol.Command) []protocol.Command {
	p.updateHold()
	for _, f := range p.factories {
		if len(f.Queue) > 0 || p.resting(f.ID) {
			continue
		}
		fd := defs.Get(f.Def)
		var fab, aa, ao, lander, scout, wright, healer, orbiter protocol.DefID
		var combat []protocol.DefID
		for _, id := range fd.Builds {
			d := defs.Get(id)
			if fd.Advanced && d != nil && !d.Advanced {
				continue // the basic factories make those
			}
			switch {
			case id == defs.BotMender:
				healer = id
			case d != nil && (d.Tends || len(d.Builds) > 0 && d.Weapon.Range > 0):
				// nobody has taught the AI to use the others that heal, or an Adjutant
			case d != nil && d.Weapon.Throws != "":
				// a carrier: see pickShip
			case id == defs.OrbitalFab:
				orbiter = id // only for a Corona
			case isLander(d):
				lander = id // only for moon expansion (T16)
			case d != nil && isScout(d):
				scout = id
			case d == nil || d.Weapon.Range <= 0 && len(d.Builds) == 0:
				// unarmed and not a builder: nothing the AI does with it
			case len(d.Builds) > 0:
				// A naval fabricator can't reach the AI's land sites: it
				// would sit on its first order forever, counted as a fab. One in
				// orbit can't build a base either.
				if d.Layer != protocol.LayerNaval && d.Layer != protocol.LayerOrbital {
					fab = id
				} else if !d.Advanced && !fd.Advanced {
					wright = id // but it is the only one to build the advanced naval factory (ships.go)
				}
			default:
				if aa == "" && canHit(id, protocol.LayerAir) && !(fd.Layer == protocol.LayerNaval && fd.Advanced) { // a Tempest is no answer to a few bombers
					aa = id
				}
				if ao == "" && canHit(id, protocol.LayerOrbital) && !(fd.Layer == protocol.LayerNaval) {
					ao = id
				}
				// Orbital strike units are expensive: only a few, and only
				// while the economy is established (T9c).
				if isStrike(id) && (p.alone() && !p.raids() || p.myStrike >= p.strikesMost() || !p.orbitReady() || p.simple() || p.tick < p.strikesFrom()) {
					continue
				}
				if d.Weapon.SelfDestruct {
					continue // its waves are too slow and too spread out for these
				}
				if canHit(id, protocol.LayerLand) {
					combat = append(combat, id)
				}
			}
		}
		var item protocol.DefID
		switch {
		case p.hold && (ao == "" || !p.wantAO()):
			continue // the urgent build needs the metal (T19)
		case fd.Advanced && p.wantBurner(&f): // burner.go
			item, p.burnAt = defs.BotBurner, p.tick
			p.bombsMade++
		case fd.Advanced && fab != "":
			if p.advFabs < advFabs && (p.advFabs == 0 || p.produced%4 == 0) {
				item = fab
				p.advFabs++
				break
			}
			if aa != "" && p.wantAA() {
				item = aa
				p.myAA++
				break
			}
			if len(combat) == 0 {
				continue
			}
			if item = p.pick(f.Def, combat); item == "" {
				continue
			}
			p.produced++
		case p.hold:
			item = ao // the counter itself is urgent
			p.myAO++
		// One fabricator first, the second after a few combat units.
		case fab != "" && p.fabs < min(p.fabsWanted(), 1+p.produced/p.how().fabEvery) && p.fabFrom(f.Def):
			item = fab
			p.fabs++
		case fab == defs.AirFabricator && p.wantFlyer():
			item, p.flyerAt = fab, p.tick
			p.fabs++
		case wright != "" && p.wantShipwright():
			item = wright
		case scout != "" && p.wantScout():
			item = scout
			p.scoutAt = p.tick
		case aa != "" && p.wantAA():
			item = aa
			p.myAA++ // queued: don't make every factory answer the same threat
		case ao != "" && p.wantAO():
			item = ao
			p.myAO++
		case ao != "" && p.wantGuard():
			item = ao
			p.myAO++
		case lander != "" && p.wantLander():
			item = lander
			p.landers++
		case orbiter != "" && p.wantOrbitFab():
			item = orbiter
			p.orbit.made++
		case ao != "" && p.wantEscort():
			item = ao
			p.myAO++
		case healer != "" && p.wantHealer():
			item = healer
			p.healersMade++
		case p.full() || p.armed() && f.Def != launcher || p.saves() && f.Def != launcher:
			continue
		case fd.Layer == protocol.LayerNaval:
			if item = p.pickShip(&f); item == "" {
				continue
			}
			p.shipsMade++
			p.produced++
		case len(combat) > 0:
			if item = p.pick(f.Def, combat); item == "" {
				continue
			}
			p.produced++
			if isStrike(item) {
				p.myStrike++
				p.strikesMade++
			}
		default:
			continue
		}
		p.works(f.ID)
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdQueueUnit,
			Units: []protocol.EntityID{f.ID}, Def: item, Count: 1, Append: true})
	}
	return cmds
}

// attack runs the army: retreating broken waves, defense (which may recall
// the waves), then launching and re-aiming waves.
func (p *Player) attack(cmds []protocol.Command) []protocol.Command {
	cmds = p.retreat(cmds)
	cmds = p.defend(cmds)
	cmds = p.crossings(cmds)
	cmds = p.skyRaid(cmds)
	cmds = p.gatherAtCamp(cmds)
	cmds = p.launchWave(cmds)
	cmds = p.march(cmds)
	cmds = p.reaim(cmds)
	cmds = p.closeFerry(cmds)
	cmds = p.sail(cmds)
	cmds = p.strike(cmds)
	cmds = p.wing(cmds)
	cmds = p.openSky(cmds) // skylance.go
	cmds = p.escort(cmds)
	cmds = p.heal(cmds)
	p.pruneWaves()
	return cmds
}

// dist is the straight-line distance between two planet-local positions.
func dist(a, b mathx.Vec3) float64 { return a.Sub(b).Len() }

// threatSet is what threats found: per layer, the threat closest to the
// base (bestD < 0 if none), and the number and strength of the enemies at the
// base itself. Submarines, which only torpedoes hit, are a layer of their own.
type threatSet struct {
	closest [underwater + 1]contact
	bestD   [underwater + 1]float64
	atBase  int
	power   strength
}

const underwater = protocol.LayerOrbital + 1

// target returns the threat closest to the base that def can hit (ties go
// to the lower layer), or ok false if def can hit none of them.
func (t *threatSet) target(def protocol.DefID) (c contact, ok bool) {
	best := -1.0
	for l, d := range t.bestD {
		hits := canHit(def, protocol.Layer(l))
		if l == int(underwater) {
			hits = defs.Get(def).HitsSub()
		}
		if d >= 0 && hits && (best < 0 || d < best) {
			c, best = t.closest[l], d
		}
	}
	return c, best >= 0
}

// threats looks at the enemy mobile units within defendRadius of the base or
// guardRadius of one of the AI's structures. Per layer it finds the one
// closest to the base (so anti-air units answer bombers while land units
// answer raiders), and it counts the number and strength of those at the
// base itself (within defendRadius): a raider at an outlying extractor is a
// threat, but not an attack on the base.
func (p *Player) threats() threatSet {
	var t threatSet
	for i := range t.bestD {
		t.bestD[i] = -1
	}
	base := p.base.Scale(p.td.Radius)
	for _, e := range p.enemies { // by ID: ties go to the lower ID
		if e.structure || e.layer > protocol.LayerOrbital {
			continue
		}
		layer := e.layer
		if defs.Get(e.def).Sub {
			layer = underwater
		}
		d := dist(e.pos, base)
		near := d <= defendRadius
		if near {
			t.atBase++
			t.power.add(e.hp, e.dps)
		}
		// Hardly anything on the ground can hit orbit (only the Tempest), so any enemy orbital unit
		// on the body is a threat for the units that can (T9c).
		near = near || e.layer == protocol.LayerOrbital
		for i := 0; !near && i < len(p.structs); i++ {
			s := p.structs[i]
			near = s.owner == p.id && e.pos.Norm().AngleTo(s.dir)*p.td.Radius <= guardRadius
		}
		if near && (t.bestD[layer] < 0 || d < t.bestD[layer]) {
			t.closest[layer], t.bestD[layer] = e, d
		}
	}
	return t
}

// homeStrength is what the base can answer a threat with without the waves:
// home, defending and retreating units plus the AI's turrets within
// defendRadius of the base.
func (p *Player) homeStrength() strength {
	var s strength
	for _, u := range p.army {
		if u.role != roleWave && u.role != roleFleet && u.role != roleStrike && u.role != roleEscort && u.role != roleWing && u.role != roleAway {
			s.add(u.hp, u.dps)
		}
	}
	base := p.base.Scale(p.td.Radius)
	for _, t := range p.turrets {
		if dist(t.pos, base) <= defendRadius {
			s.add(t.hp, t.dps)
		}
	}
	return s
}

// defend sends home, defending and retreating units at the threat closest
// to the base that each can hit (fighters at bombers, land units at raiders),
// re-ordering only units that are idle or were sent somewhere else. If at
// least seriousUnits enemies are at the base and they are stronger than all
// of those plus the base turrets (a serious attack), wave units are recalled
// to defend too, except those already within focusDist of the enemy
// commander. When no threat a unit can hit is left, it goes back to waiting
// for the next wave. The fleet never defends, and guards (guard.go) leave
// orbital threats that aren't over the base to the other fighters.
func (p *Player) defend(cmds []protocol.Command) []protocol.Command {
	p.postGuards()
	th := p.threats()
	serious := th.atBase >= seriousUnits && th.power.value() > p.homeStrength().value()
	type group struct {
		target contact
		ids    []protocol.EntityID
	}
	var groups []group // in order of their first unit's ID
	for i := range p.army {
		s := &p.army[i]
		if s.role == roleFleet || s.role == roleStrike || s.role == roleWing || s.role == roleAway {
			continue
		}
		if p.saved(s, serious) {
			if s.role == roleDefend {
				s.role = roleHome
			}
			continue
		}
		t, ok := th.target(s.def)
		if ok && s.guard && t.layer == protocol.LayerOrbital && p.fromBase(t.pos) > guardReach {
			ok = false // not over the base: the others hunt it
		}
		if ok && p.quiet() && p.haveEnemy && dist(t.pos, p.enemyCmdr.pos) <= focusDist && p.fromBase(t.pos) > guardReach {
			ok = false // a builder went too close to the enemy: no reason to begin before the time
		}
		if ok && p.style == Turtle && s.role != roleWave && p.staysIn(t) {
			ok = false
		}
		switch {
		case s.role == roleWave:
			if !serious || !ok || p.haveEnemy && dist(s.pos, p.enemyCmdr.pos) <= focusDist {
				continue
			}
			if w := p.wave(s.wave); w != nil {
				w.size-- // recalled, not lost: don't count it against the wave
			}
			s.wave = 0
		case !ok:
			if s.role == roleDefend {
				s.role = roleHome
			}
			continue // escorts keep escorting (see escort)
		case s.role == roleDefend && s.orders > 0 && dist(s.aim, t.pos) <= reaimDist:
			continue
		}
		s.order(roleDefend, t.pos, 0)
		gi := slices.IndexFunc(groups, func(g group) bool { return g.target.id == t.id })
		if gi < 0 {
			groups = append(groups, group{target: t})
			gi = len(groups) - 1
		}
		groups[gi].ids = append(groups[gi].ids, s.id)
	}
	for _, g := range groups {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
			Units: g.ids, Body: p.td.Body, Pos: g.target.pos})
	}
	return cmds
}

// wave returns the active wave numbered n, or nil.
func (p *Player) wave(n int) *wave {
	for i := range p.active {
		if p.active[i].n == n {
			return &p.active[i]
		}
	}
	return nil
}

// members counts the units still in wave n and returns their strength and
// mean position.
func (p *Player) members(n int) (count int, power strength, center mathx.Vec3) {
	for _, s := range p.army {
		if s.role == roleWave && s.wave == n {
			count++
			power.add(s.hp, s.dps)
			center = center.Add(s.pos)
		}
	}
	if count > 0 {
		center = center.Scale(1 / float64(count))
	}
	return count, power, center
}

// pruneWaves drops waves with no units left.
func (p *Player) pruneWaves() {
	p.active = slices.DeleteFunc(p.active, func(w wave) bool {
		n, _, _ := p.members(w.n)
		return n == 0
	})
}

// rally is where retreating units walk to: rallyDist from the base toward
// the enemy commander (or any direction if there is none, or it is exactly
// opposite). Not the base itself, where the commander stands and builds:
// a crowd walking onto it pushes it around.
func (p *Player) rally() mathx.Vec3 {
	if at, ok := p.camp(); ok {
		return at
	}
	var toward mathx.Vec3
	if p.haveEnemy {
		toward = p.enemyCmdr.pos.Norm().ProjectOnPlane(p.base)
	}
	if p.style == Turtle && p.walled != (mathx.Vec3{}) {
		toward = p.walled.ProjectOnPlane(p.base)
	}
	if toward.Len() < 1e-6 {
		toward = p.base.AnyPerp()
	}
	a := rallyDist / p.td.Radius
	return p.base.Scale(mathx.Cos(a)).Add(toward.Norm().Scale(mathx.Sin(a))).Scale(p.td.Radius)
}

// retreat pulls broken waves (see broken) out of the fight: they would
// otherwise die piecemeal at the enemy's defenses. They join a wave on its way
// behind them if there is one (fallBack), else they go home. Units going home
// walk to the rally point and become home units when they
// get there, so they join the next wave. Units are home again once they are
// within homeRadius of the base or their move order is done.
func (p *Player) retreat(cmds []protocol.Command) []protocol.Command {
	base := p.base.Scale(p.td.Radius)
	for i := range p.army {
		s := &p.army[i]
		if s.role == roleRetreat && (s.orders == 0 || dist(s.pos, base) <= homeRadius) {
			s.role = roleHome
		}
	}
	rally := p.rally()
	var ids []protocol.EntityID
	for _, w := range p.active {
		if !p.broken(w) {
			continue
		}
		if p.fallBack(w, &cmds) {
			continue
		}
		for i := range p.army {
			if s := &p.army[i]; s.role == roleWave && s.wave == w.n {
				s.order(roleRetreat, rally, 0)
				s.wave = 0
				ids = append(ids, s.id)
			}
		}
	}
	if len(ids) == 0 {
		return cmds
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove,
		Units: ids, Body: p.td.Body, Pos: rally})
}

// waveTarget is what waves attack: the enemy commander (seen or
// remembered), or else an enemy structure (leftover), or else what radar finds
// (echo), or else a metal spot to search (fog of war, G7). ok is false when there is nothing to attack or
// search. A ghost is only a position: waves attack-move there, and the sim
// drops the ghost once they see the spot.
func (p *Player) waveTarget() (contact, bool) {
	if b, ok := p.breaker(); ok && p.onFoot(b.pos) {
		return b, true
	}
	if p.haveEnemy {
		return p.enemyCmdr, true
	}
	if c, ok := p.leftover(); ok {
		return c, true
	}
	if pos, ok := p.echo(); ok {
		return contact{pos: pos, layer: protocol.LayerLand}, true
	}
	if pos, ok := p.searchTarget(); ok { // fog: nothing known, go and look (G7)
		return contact{pos: pos, layer: protocol.LayerLand}, true
	}
	return contact{}, false
}

// leftover picks a structure to attack while the enemy commander is lost:
// first what is left around the place it was believed to be (ofBase), then
// anything in sight, then anything remembered (ghosts, G8); of those the
// shortest walk from the base (ties: lower ID).
func (p *Player) leftover() (contact, bool) {
	var best contact
	bestRank, bestD := 3, 0.0
	try := func(c contact, rank int) {
		if p.ofBase(c) {
			rank = 0
		}
		if d := p.walkFromBase(c.pos); rank < bestRank || rank == bestRank && d < bestD {
			best, bestRank, bestD = c, rank, d
		}
	}
	for _, e := range p.enemies {
		if e.structure {
			try(e, 1)
		}
	}
	for _, g := range p.ghosts {
		try(g, 2)
	}
	return best, bestRank < 3
}

// guards returns the strength of the enemy's armed units and turrets within
// r of pos, not counting the commander.
func (p *Player) guards(pos mathx.Vec3, r float64) strength {
	var s strength
	for _, e := range p.enemies {
		if e.dps > 0 && e.id != p.enemyCmdr.id && dist(e.pos, pos) <= r {
			s.add(e.hp, e.dps)
		}
	}
	return s
}

// raidTarget picks what a wave with the given strength and center should
// raid instead of the enemy commander: if the commander's defenders (armed
// units and turrets within enemyBase of it) are stronger than the wave, the
// enemy extractor nearest the wave that is at least outlyingDist from the
// commander, can be reached on foot and whose own guards are weaker than the
// wave. ok is false when
// the wave should attack the commander (it is strong enough, or nothing is
// worth raiding).
func (p *Player) raidTarget(power strength, center mathx.Vec3) (contact, bool) {
	if !p.haveEnemy || p.guards(p.enemyCmdr.pos, enemyBase).value() <= power.value() {
		return contact{}, false
	}
	var best contact
	bestD := -1.0
	for _, e := range p.enemies { // by ID: ties go to the lower ID
		if !isExtractor(e.def) || dist(e.pos, p.enemyCmdr.pos) < outlyingDist || !p.onFoot(e.pos) {
			continue
		}
		if p.guards(e.pos, raidGuard).value() >= power.value() {
			continue
		}
		if d := dist(e.pos, center); bestD < 0 || d < bestD {
			best, bestD = e, d
		}
	}
	return best, bestD >= 0
}

// enemy returns the enemy contact with the given ID.
func (p *Player) enemy(id protocol.EntityID) (contact, bool) {
	i, found := slices.BinarySearchFunc(p.enemies, id, func(c contact, id protocol.EntityID) int { return cmp.Compare(c.id, id) })
	if !found {
		return contact{}, false
	}
	return p.enemies[i], true
}

// plan decides what wave w attacks: its raid extractor while that stands,
// else (re-planned) another raid target or the commander.
func (p *Player) plan(w *wave) {
	if p.mustStop() {
		w.raid = false
		return
	}
	if w.raid {
		if _, ok := p.enemy(w.target); ok {
			return
		}
	}
	_, power, center := p.members(w.n)
	t, ok := p.raidTarget(power, center)
	w.raid, w.target = ok, t.id
}

// launchWave sends the home units out once their metal cost reaches the wave
// threshold, or after waveWait with at least half of it. Every home unit that can hit the
// target goes, including units still walking (a defender whose threat left,
// a retreating unit within homeRadius): they have move orders but are home
// units. Units that came back from a broken wave merge into this one this
// way. Units that can't hit the target (fighters against a land commander)
// stay home as base anti-air, and naval units sail with the fleet instead.
func (p *Player) launchWave(cmds []protocol.Command) []protocol.Command {
	if h := p.how(); h.harass > 0 { // the quick ones and the others by themselves
		n := p.waves
		if cmds = p.launch(cmds, quick, h.harass); p.waves > n {
			return cmds
		}
		return p.launch(cmds, func(s *soldier) bool { return !quick(s) }, 0)
	}
	return p.launch(cmds, func(*soldier) bool { return true }, 0)
}

// launch is launchWave with those units that fit and, for a rusher, a wave that looks
// at so many places before it goes for the commander.
func (p *Player) launch(cmds []protocol.Command, fit func(*soldier) bool, harass int) []protocol.Command {
	t, ok := p.footTarget()
	stop := p.mustStop()
	if !ok || p.quiet() && !stop || p.skill.waveRest > 0 && p.waves > 0 && p.tick < p.lastWave+p.skill.waveRest {
		return cmds
	}
	if stop {
		harass = 0
	}
	if p.alone() && !p.finds() {
		return cmds // it is wanted elsewhere (planets.go)
	}
	h := p.how()
	if harass == 0 && h.harass > 0 {
		h = &styles[Balanced]
	}
	ally, called := p.help(p.base.Scale(p.td.Radius))
	if called && !stop {
		t, harass = ally, 0
	}
	want := min(h.firstWave+float64(h.waveStep*float64(p.waves)), max(h.waveCap, float64(h.waveIncome*p.metal.Income)))
	most := math.Inf(1)
	if k := &p.skill; k.waveMost > 0 {
		most = float64((k.waveMost + float64(k.waveMore*float64(p.waves))) * h.easyTimes)
		if p.tick > k.late {
			most = float64(3 * most)
		}
		want = min(float64(want*k.wave), most)
	} else if p.firstAttack > 0 && p.waves < quietWaves { // not all that has gathered in the meantime at once
		most = float64(quietMost * want)
	}
	var ids []protocol.EntityID
	metal := 0.0
	for _, s := range p.army {
		if s.role == roleHome && canHit(s.def, t.layer) && metal < most && !p.winged(&s) && fit(&s) {
			ids = append(ids, s.id)
			metal += defs.Get(s.def).Cost.Metal
		}
	}
	// Mobile anti-air that can't hit the target (a Skyhook against a land
	// commander) still escorts the wave against the enemy's bombers: one per
	// aaWavePer enemy air seen. Air units stay home (T16 escorts them).
	if n := min(maxWaveAA, (p.airSeen+aaWavePer-1)/aaWavePer); n > 0 && len(ids) > 0 {
		for _, s := range p.army {
			if n > 0 && s.role == roleHome && s.layer != protocol.LayerAir && !canHit(s.def, t.layer) && canHit(s.def, protocol.LayerAir) {
				ids = append(ids, s.id)
				n--
			}
		}
	}
	if stop {
		if len(ids) == 0 {
			return cmds
		}
		want = 0
	} else if called {
		want = float64(want * 0.5)
	}
	if metal < want && (p.tick < p.lastWave+h.waveWait || metal < float64(want*0.5)) {
		return cmds
	}
	p.waves++
	p.lastWave = p.tick
	w := wave{n: p.waves, size: len(ids)}
	for _, id := range ids {
		if i, ok := slices.BinarySearchFunc(p.army, id, func(s soldier, id protocol.EntityID) int { return cmp.Compare(s.id, id) }); ok {
			p.army[i].role, p.army[i].wave = roleWave, w.n
		}
	}
	p.plan(&w)
	if w.raid && !called {
		t, _ = p.enemy(w.target)
	}
	if harass > 0 {
		w.harass, w.spot = harass, -1
		t = p.pester(&w, p.base.Scale(p.td.Radius), t)
	}
	from := p.base
	if at, ok := p.camp(); ok {
		from = at
	}
	p.plotRoute(&w, from, t.pos)
	to := w.heading(t.pos)
	for i := range p.army {
		if s := &p.army[i]; s.wave == w.n && s.role == roleWave {
			s.order(roleWave, to, 0)
		}
	}
	p.active = append(p.active, w)
	return p.sendWave(cmds, ids, to)
}

// reaim, every reaimEvery ticks, points each wave's units at its current
// target (re-planning raids whose extractor died): units close to the enemy
// commander attack it directly; the others attack-move toward the target if
// they are idle or their order went somewhere that is now more than reaimDist
// off. Units already on course get no command.
func (p *Player) reaim(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastReaim+reaimEvery {
		return cmds
	}
	goal, ok := p.footTarget()
	if !ok {
		return cmds
	}
	p.lastReaim = p.tick
	for wi := range p.active {
		w := &p.active[wi]
		p.plan(w)
		t := goal
		if w.raid {
			t, _ = p.enemy(w.target)
		}
		n, power, center := p.members(w.n)
		if n == 0 {
			continue
		}
		if ally, ok := p.help(center); ok && !p.mustStop() && dist(center, ally.pos) < dist(center, t.pos) {
			t = ally
		}
		if turret, ok := p.siegeTarget(w, power, center, t.pos); ok {
			if w.siege != turret.id || p.tick < w.siegeAt+siegeMax {
				cmds = p.siege(cmds, w, turret, center)
				continue
			}
			w.siegeSkip = append(w.siegeSkip, turret.id)
		}
		t = p.pester(w, center, t)
		w.siege = 0
		// A wave waiting for backup stays where it is, whatever its target
		// does; it gets a new route once it goes on.
		from, _ := p.nearestMember(w.n, center)
		if w.holdAt == 0 && (dist(t.pos, w.goal) > rerouteDist || !w.ferry && p.exiled != 0 && p.ferryRoute(from, t.pos) != nil) {
			p.plotRoute(w, from, t.pos)
		}
		to, marching := w.heading(t.pos), w.stop < len(w.stops)
		var move, focus []protocol.EntityID
		for i := range p.army {
			s := &p.army[i]
			if s.role != roleWave || s.wave != w.n {
				continue
			}
			if p.seeCmdr && dist(s.pos, p.enemyCmdr.pos) <= focusDist && !p.ferries(s, p.enemyCmdr.pos) {
				if s.orders == 0 || s.aimID != p.enemyCmdr.id {
					s.order(roleWave, p.enemyCmdr.pos, p.enemyCmdr.id)
					focus = append(focus, s.id)
				}
				continue
			}
			if s.orders > 0 && s.aimID != 0 && s.aimID == p.enemyCmdr.id && p.haveEnemy {
				continue // already chasing the commander
			}
			if marching && s.orders == 0 && s.aimID == 0 && dist(s.aim, to) <= reaimDist && dist(s.pos, to) <= stopReach(n) {
				continue // at the stop, waiting for the others
			}
			if s.orders == 0 || s.aimID != 0 || dist(s.aim, to) > reaimDist {
				s.order(roleWave, to, 0)
				move = append(move, s.id)
			}
		}
		if len(move) > 0 {
			cmds = p.sendWave(cmds, move, to)
		}
		if len(focus) > 0 {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack,
				Units: focus, Target: p.enemyCmdr.id})
		}
	}
	return cmds
}

// strike runs the orbital strike units (laser satellites), every reaimEvery
// ticks. Only a Tempest can shoot back from below, so each one goes on its own,
// with no waves or retreats. With an enemy commander on the body, each
// attacks its target from strikeTargets (a turret or factory near its path or
// near the commander, spread over the satellites, else the commander; the
// sim's chase flies it there, shooting
// whatever it passes in range). Without one, or while the commander is out
// of sight and nothing else is a candidate, it attack-moves at the wave
// target (G7: only units in sight are attacked by ID). A unit already on
// its target is not re-ordered, so a pass only re-aims satellites whose target died or changed (the commander moved and
// defenses near its new position come first).
func (p *Player) strike(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastOrbit+reaimEvery || p.quiet() || p.how().snipes && p.tick < p.surprise() {
		return cmds
	}
	p.lastOrbit = p.tick
	goal, ok := p.waveTarget()
	if !ok {
		return cmds
	}
	type group struct {
		target protocol.EntityID
		ids    []protocol.EntityID
	}
	var groups []group // in order of their first unit's ID
	var move []protocol.EntityID
	var sats []*soldier // by ID
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleStrike {
			continue
		}
		if !p.haveEnemy {
			if s.orders > 0 && s.aimID == 0 && dist(s.aim, goal.pos) <= reaimDist {
				continue
			}
			s.order(roleStrike, goal.pos, 0)
			move = append(move, s.id)
			continue
		}
		sats = append(sats, s)
	}
	var targets []contact
	if len(sats) > 0 {
		targets = p.strikeTargets(sats)
	}
	for i, s := range sats {
		t := targets[i]
		if t.id == 0 && t.pos != (mathx.Vec3{}) { // skylance.go: something out of sight, or home
			if s.orders == 0 && float64(s.pos.Norm().AngleTo(t.pos.Norm())*p.td.Radius) > reaimDist || s.orders > 0 && (s.aimID != 0 || dist(s.aim, t.pos) > reaimDist) {
				s.order(roleStrike, t.pos, 0)
				cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{s.id}, Body: p.td.Body, Pos: t.pos})
			}
			continue
		}
		if t.id == 0 || t.id == p.enemyCmdr.id && !p.seeCmdr {
			// The commander is out of sight (G7): fly to where it is
			// believed to be (goal) instead of attacking it by ID.
			if s.orders > 0 && s.aimID == 0 && dist(s.aim, goal.pos) <= reaimDist {
				continue
			}
			s.order(roleStrike, goal.pos, 0)
			move = append(move, s.id)
			continue
		}
		if s.orders > 0 && s.aimID == t.id {
			continue
		}
		s.order(roleStrike, t.pos, t.id)
		gi := slices.IndexFunc(groups, func(g group) bool { return g.target == t.id })
		if gi < 0 {
			groups = append(groups, group{target: t.id})
			gi = len(groups) - 1
		}
		groups[gi].ids = append(groups[gi].ids, s.id)
	}
	for _, g := range groups {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Units: g.ids, Target: g.target})
	}
	if len(move) > 0 {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
			Units: move, Body: p.td.Body, Pos: goal.pos})
	}
	return cmds
}

// strikeCandidates returns the enemy structures strike unit s may attack
// (there is an enemy commander), closest to s first (ties: lower ID): those
// that are armed or build units (turrets, factories, launchers; by def data,
// not name) within strikePath of its path to the enemy commander (the
// great-circle arc below it) or within enemyBase of the commander. A silo
// comes first, wherever it stands.
func (p *Player) strikeCandidates(s *soldier) []contact {
	from, to := s.pos.Norm(), p.enemyCmdr.pos.Norm()
	type cand struct {
		c contact
		a float64
	}
	var cands []cand
	for _, e := range p.enemies { // by ID
		d := defs.Get(e.def)
		if !e.structure || d == nil || dpsOf(d) <= 0 && len(d.Builds) == 0 && !deadly(e.def) {
			continue
		}
		dir := e.pos.Norm()
		if e.def == defs.NukeLauncher || deadly(e.def) { // before anything else, wherever it stands
			cands = append(cands, cand{e, -1})
			continue
		}
		if float64(dir.AngleTo(to)*p.td.Radius) > enemyBase && float64(arcDistance(dir, from, to)*p.td.Radius) > strikePath {
			continue
		}
		cands = append(cands, cand{e, dir.AngleTo(from)})
	}
	slices.SortStableFunc(cands, func(a, b cand) int { return cmp.Compare(a.a, b.a) }) // stable: ties keep ID order
	out := make([]contact, len(cands))
	for i, c := range cands {
		out[i] = c.c
	}
	return out
}

// strikeTargets is what each of the strike units sats (in ID order) attacks
// (there is an enemy commander). Satellites spread over their candidates
// (T19; T16 had each pick the one closest to it, so all three often shot
// the same turret): first, each satellite on a candidate keeps it, unless a
// satellite with a lower ID already kept it, so a moving satellite doesn't
// switch every pass; then the others take, in ID order, their closest
// candidate that no satellite has yet. When every candidate is taken, a
// satellite focuses fire: on its current target if that is a candidate, else
// on its closest. A satellite with no candidate attacks the commander. From
// strikeCommanderAfter on, no satellite has candidates while the commander is
// in sight (stalemate breaker, BAL-1).
func (p *Player) strikeTargets(sats []*soldier) []contact {
	out := make([]contact, len(sats))
	cands := make([][]contact, len(sats))
	done := make([]bool, len(sats))
	var taken []protocol.EntityID
	has := func(cs []contact, id protocol.EntityID) int {
		return slices.IndexFunc(cs, func(c contact) bool { return c.id == id })
	}
	snipe := p.seeCmdr && (p.tick >= strikeCommanderAfter || p.how().snipes)
	if _, ok := p.breaker(); ok {
		snipe = false
	}
	for i, s := range sats {
		if !snipe {
			cands[i] = p.strikeCandidates(s)
		}
		if s.orders == 0 || s.aimID == 0 || slices.Contains(taken, s.aimID) {
			continue
		}
		if j := has(cands[i], s.aimID); j >= 0 {
			out[i], done[i] = cands[i][j], true
			taken = append(taken, s.aimID)
		}
	}
	for i, s := range sats {
		if done[i] {
			continue
		}
		cs := cands[i]
		switch free := slices.IndexFunc(cs, func(c contact) bool { return !slices.Contains(taken, c.id) }); {
		case len(cs) == 0:
			out[i] = p.enemyCmdr
		case free >= 0:
			out[i] = cs[free]
		case s.orders > 0 && has(cs, s.aimID) >= 0:
			out[i] = cs[has(cs, s.aimID)]
		default:
			out[i] = cs[0]
		}
		taken = append(taken, out[i].id)
	}
	p.stayClear(sats, out) // skylance.go
	return out
}

// arcDistance is the angle between unit vector x and the shorter
// great-circle arc from unit vector a to unit vector b.
func arcDistance(x, a, b mathx.Vec3) float64 {
	ends := min(x.AngleTo(a), x.AngleTo(b))
	n := a.Cross(b)
	if n.Len() < 1e-9 {
		return ends // a and b (nearly) equal or opposite: no single arc
	}
	n = n.Norm()
	foot := x.ProjectOnPlane(n)
	if foot.Len() < 1e-9 {
		return ends
	}
	foot = foot.Norm()
	if foot.AngleTo(a)+foot.AngleTo(b) > a.AngleTo(b)+1e-9 {
		return ends // the closest point of the great circle is off the arc
	}
	return x.AngleTo(foot)
}

// Sim is what Driver needs from a simulation (the client's Sim interface).
type Sim interface {
	Step(cmds []protocol.Command)
	Snapshot() protocol.Snapshot
}

// TerrainSource is optionally implemented by a Sim (sim.World does): the
// static terrain of each body. Driver uses it to hand the AIs every body's
// terrain (AddTerrain), so they can expand to the moon (T16).
type TerrainSource interface {
	Terrain(id protocol.BodyID) (protocol.TerrainData, bool)
}

// Driver wraps a Sim and adds the AI players' commands to each Step. It
// satisfies the same interface, so the client (or simbench) uses it in place
// of the world. The AIs think every ThinkEvery ticks, in turn, each on the snapshot
// its own team sees if the sim is a ViewSource (fog of war, G7), else on an
// unfiltered snapshot. It hands the AIs the bodies' terrain
// (TerrainSource) and the start positions (StartSource) once.
type Driver struct {
	sim  Sim
	ais  []*Player
	tick uint64
	buf  []protocol.Command
	last []protocol.Command // commands sent on the most recent Step (tests)

	bodies bool // the bodies' terrain has been handed to the AIs
}

// NewDriver returns a Driver for s with the given AI players.
func NewDriver(s Sim, ais ...*Player) *Driver { return &Driver{sim: s, ais: ais} }

// Step sends cmds plus any AI commands to the sim.
func (d *Driver) Step(cmds []protocol.Command) {
	d.buf = append(d.buf[:0], cmds...)
	for i, p := range d.ais {
		if d.thinks(i) {
			var snap protocol.Snapshot
			if vs, ok := d.sim.(ViewSource); ok {
				snap = vs.SnapshotFor(p.ID()) // each AI sees only what its team sees (G7)
			} else {
				snap = d.sim.Snapshot()
			}
			if snap.Landing.On { // G12: every AI lands on a spot it is offered, which is a fair one
				d.buf = append(d.buf, d.land(p, snap.Landing)...) // planets.go
				continue
			}
			d.addBodies(snap)
			d.buf = append(d.buf, p.Think(snap)...)
		}
	}
	d.last = d.buf
	d.sim.Step(d.buf)
	d.tick++
}

// thinks reports whether the i-th AI thinks on the next Step. They take turns:
// all of them on one tick, and all the paths their units then look for, made
// that tick up to 50 ms long on a large planet.
func (d *Driver) thinks(i int) bool {
	return (d.tick+uint64(i*ThinkEvery/len(d.ais)))%ThinkEvery == 0
}

// addBodies hands each body's terrain to the AIs, once, if the sim is a
// TerrainSource. Bodies never appear later (sim.World creates them all).
func (d *Driver) addBodies(snap protocol.Snapshot) {
	if d.bodies {
		return
	}
	d.bodies = true
	var starts []mathx.Vec3
	var on []protocol.BodyID
	var terrain []protocol.TerrainData
	if ss, ok := d.sim.(StartSource); ok {
		starts = ss.StartPositions()
	}
	if bs, ok := d.sim.(StartBodySource); ok {
		on = bs.StartBodies()
	}
	if ts, ok := d.sim.(TerrainSource); ok {
		for _, b := range snap.Bodies { // by ID
			if td, ok := ts.Terrain(b.ID); ok {
				terrain = append(terrain, td)
			}
		}
	}
	for _, p := range d.ais {
		p.Landed(starts, on, terrain)
	}
}

// Snapshot returns the wrapped sim's snapshot.
func (d *Driver) Snapshot() protocol.Snapshot { return d.sim.Snapshot() }

// SnapshotFor returns the wrapped sim's snapshot for viewer. It fails
// closed: if the sim is not a ViewSource it cannot filter, so it panics
// rather than hand out an unfiltered view labelled as viewer's (G7). Check
// CanFilter first if the sim may not be a ViewSource.
func (d *Driver) SnapshotFor(viewer protocol.PlayerID) protocol.Snapshot {
	vs, ok := d.sim.(ViewSource)
	if !ok {
		panic("ai.Driver.SnapshotFor: the wrapped sim cannot filter by viewer (not an ai.ViewSource)")
	}
	return vs.SnapshotFor(viewer)
}

// CanFilter reports whether the wrapped sim is a ViewSource, so SnapshotFor works.
func (d *Driver) CanFilter() bool {
	_, ok := d.sim.(ViewSource)
	return ok
}
