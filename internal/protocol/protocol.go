// Package protocol is THE CONTRACT between the simulation and the client.
//
// The client sends []Command into sim.Step(); the sim produces a Snapshot each
// tick and a TerrainData per body once at startup. Every type here is plain data
// (no pointers into sim internals, no funcs, no channels), so it can later be
// serialized over the network unchanged.
//
// Changes here affect every lane: keep them minimal and additive.
package protocol

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// PlayerID identifies a player. Player 0 is reserved for "no owner".
type PlayerID uint8

// EntityID identifies a unit or structure. IDs increase monotonically and are
// never reused. 0 means "none".
type EntityID uint32

// BodyID identifies a celestial body (planet, moon). 0 means "none".
type BodyID uint16

// DefID is a key into the sim/defs table, e.g. "metal_extractor".
type DefID string

// Layer is the movement/targeting layer an entity lives on.
type Layer uint8

// Movement layers. Rules check layers, never unit names.
const (
	LayerNone Layer = iota
	LayerLand
	LayerNaval
	LayerAir
	LayerOrbital // fixed orbit above the body (Phase 3); ignores terrain like air
)

func (l Layer) String() string {
	switch l {
	case LayerLand:
		return "land"
	case LayerNaval:
		return "naval"
	case LayerAir:
		return "air"
	case LayerOrbital:
		return "orbital"
	}
	return "none"
}

// LayerMask is a set of layers, bit 1<<Layer (R2: a weapon's TargetLayers).
type LayerMask uint8

// MaskOf returns the set holding layers.
func MaskOf(layers ...Layer) LayerMask {
	var m LayerMask
	for _, l := range layers {
		m |= 1 << l
	}
	return m
}

// Has reports whether l is in m.
func (m LayerMask) Has(l Layer) bool { return m&(1<<l) != 0 }

// Layers returns m's layers in enum order (Land, Naval, Air, Orbital).
func (m LayerMask) Layers() []Layer {
	var out []Layer
	for l := LayerLand; l <= LayerOrbital; l++ {
		if m.Has(l) {
			out = append(out, l)
		}
	}
	return out
}

// CommandKind says what a Command asks for.
type CommandKind uint8

// Command kinds.
const (
	CmdNone        CommandKind = iota
	CmdMove                    // Units move to Pos on Body
	CmdAttackMove              // Units move to Pos, engaging enemies on the way
	CmdAttack                  // Units attack Target, or without one every enemy they know of in the circle (Pos, Radius) on Body
	CmdStop                    // Units drop all orders
	CmdBuild                   // Units (builders) build Def at Pos on Body
	CmdQueueUnit               // Units (factories) queue Count of Def
	CmdCancelQueue             // Units (factories) remove Count of Def from their queue
	CmdTransfer                // Units (DefInfo.CanTransfer) fly to the orbit above Pos on another Body (Phase 3)
	CmdAssist                  // Units (builders) help build Target: an unfinished own structure, or a factory's current queue item (T10)
	CmdSetRally                // Units (factories) send new units to Pos on Body (Count 1: attacking on the way), or have them stay with Target and help it; Append: after what they were told before. Pos zero clears it all (T10)

	// Phase 5 protocol batch (P1).
	CmdFollow           // Units follow Target, an own unit: move with it, keeping a short distance (G5/G6)
	CmdDeleteStructures // Units are own structures to remove (finished or under construction); no refund (G9)

	// G14 (additive).
	CmdPatrol // Units wander inside the circle (Pos, Radius) on Body, engaging like attack-move, several with Append in turn; factories (Units) get it as a patrol rally point

	// R3 (additive).
	CmdSpecial // Units fire their special weapon once, at Target or else at the ground at Pos on Body, then carry on with their orders

	// R6 (additive).
	CmdReclaim // Units (builders) take the metal out of wreck Target, or of a standing unit Target (own or an enemy's), or of every wreck in the circle (Pos, Radius) on Body

	// G12 (additive).
	CmdLand // Player's commander comes down at Pos on Body, in Player's own LandingZone; only while Snapshot.Landing is on. Of a shared army's commanders the one with seat Target

	// Teleporters (additive).
	CmdLink     // Units (one DefInfo.Teleporter) and Target, another own one, become a pair; Target zero or itself takes its link away
	CmdTeleport // Units (land) walk through Target, an own linked teleporter

	// Transports (additive).
	CmdLoad   // Units (DefInfo.Carries > 0) pick up Target, an own land unit; each carries one
	CmdUnload // Units (transports) set down what they carry at Pos on Body, the one they are at; CmdTransfer does so on another

	// Multiplayer (additive).
	CmdSurrender // Player gives up: its commander blows up, which ends the match for it; also in the landing phase

	// Repeating factory orders (additive).
	CmdRepeat // Units (factories) build their queue over and over (Count 1) or once (Count 0)

	// Repair (additive).
	CmdRepair // Units (builders) heal Target, an own finished unit or structure, or everything of the player's that is damaged in the circle (Pos, Radius) on Body

	// Out of turn (additive).
	CmdQueueFirst // Units (factories) build Count of Def next, after what is in production; they don't go round with a repeated queue

	// Fire orders (additive).
	CmdFire // Units (anything armed) shoot as FireMode Count says from now on; so does what a factory among them builds

	// Power (additive).
	CmdPower // Units that build or run on energy stop doing so (Count 0) or go on (1): fabricators, factories, radars, jammers, teleporters

	// Hold position (additive).
	CmdHold // Units drop all orders and stay where they are: they shoot at what comes into range and go after nobody, until their next order

	// CmdSandbox, in a sandbox match only (Snapshot.Sandbox): Count of Def appear, finished
	// and for nothing, for player Target around Pos on Body; or, without a Def, Units (of anybody)
	// vanish; or, without either, player Target has the Sandbox... flags in Count.
	CmdSandbox

	// Player would like an alliance with player Target (Count 1): they have one if Target has said so too. Count 0: no
	// more alliance, and no offer, of either's. Only where Snapshot.Alliances is on.
	CmdAlly

	// CmdRam sends the body that Units, own Planet Engines, stand on into Body, to hit it at Pos. CmdStop
	// for one of them calls it off. It takes as many finished ones of the player's side as BodyState.Engines says.
	CmdRam

	// CmdDetonate sets off Units, own ones with DefInfo.Trigger, where they stand.
	CmdDetonate

	CmdLast = CmdDetonate // the highest kind there is: new kinds go above this line
)

// Command is one player order. It is a single flat struct for every kind so it
// serializes trivially; fields a kind does not use stay zero.
type Command struct {
	Player PlayerID
	Kind   CommandKind
	Units  []EntityID // the ordered units (or the factory, for queue commands)
	Target EntityID   // CmdAttack / CmdAssist / CmdFollow / CmdReclaim (a WreckState)
	Body   BodyID     // body that Pos is on (CmdTransfer: the destination body)
	Pos    mathx.Vec3 // planet-local position
	Def    DefID      // CmdBuild / CmdQueueUnit / CmdQueueFirst / CmdCancelQueue
	Count  int        // CmdQueueUnit / CmdQueueFirst / CmdCancelQueue; CmdRepeat: 1 = on, 0 = off
	Append bool       // add to the order queue instead of replacing it (shift)
	Radius float64    // CmdPatrol / CmdReclaim / CmdRepair: circle radius around Pos, world units along the surface (G14)

	// Facing is which way the front of the structure points (CmdBuild), planet-local.
	// The sim lays it along the ground at the site. Zero = nobody turned it.
	Facing mathx.Vec3
	// Pace is how fast Units go at most on this CmdMove or CmdAttackMove, world units
	// per second, so that a mixed group stays together. On an attack-move the ones in front
	// also wait for the rest. Zero = each as fast as it can.
	Pace float64
}

// FireMode is when a unit shoots without being told to (CmdFire). A target it is
// ordered to attack it shoots in any mode.
type FireMode uint8

const (
	FireAtWill FireMode = iota // at every enemy in range, and it goes for those it sees
	ReturnFire                 // only for a while after it has been hit
	HoldFire                   // never
	numFireModes
)

// Valid reports whether m is one of the modes.
func (m FireMode) Valid() bool { return m < numFireModes }

// What Count is made of in a CmdSandbox about a player.
const (
	SandboxFull  = 1 << iota // its metal and energy never run out
	SandboxStill             // its orders don't count: a computer stands still
)

// ProjectileID identifies a projectile in flight. Projectiles have their own
// ID space (separate from EntityID); IDs increase monotonically and are never
// reused.
type ProjectileID uint32

// Snapshot is the dynamic world state after a tick. Every slice is sorted by ID.
//
// Fog of war contract (G7/G8): a Snapshot is built for one Viewer. A
// Snapshot with Viewer != 0 contains only what that viewer's team
// can see: enemy units outside its vision are left out entirely (the client
// never receives hidden enemy data and then skips drawing it; filtering
// happens in the sim so the Snapshot can go over the network as is). Enemy
// structures it saw before and cannot see now appear in Ghosts instead, as
// they were when last seen. Order queues (UnitState.OrderQueue) are only sent
// for the viewer's own units. Viewer 0 means unfiltered (spectator/debug).
//
// G7 implements the filtering (sim.World.SnapshotFor); until G8, Ghosts stays
// empty.
type Snapshot struct {
	Tick        uint64
	Bodies      []BodyState
	Units       []UnitState // units and structures
	Players     []PlayerState
	Projectiles []ProjectileState // shots in flight (hitscan weapons never appear)
	Waves       []WaveState       // shockwaves of big explosions under way, by ID
	Fallouts    []FalloutState    // ground that radiates after such an explosion, by ID
	Falls       []FallState       // spent rockets on their way down, in the order they let go

	// Sandbox: CmdSandbox works in this match. Alliances: CmdAlly does.
	Sandbox   bool
	Alliances bool

	// GameOver is set once at most one player is left alive (a commander's
	// death eliminates its owner). From then on the sim ignores commands.
	GameOver bool
	Winner   PlayerID // the last player alive; 0 = draw (or not over)

	// Fog of war (P1 protocol batch, logic in G7/G8; Ghosts is nil until G8).
	Viewer PlayerID     // whose view this is; 0 = unfiltered (everything)
	Wrecks []WreckState // wreckage as Viewer last saw it, sorted by ID (R6); shared between snapshots: never write to it
	Blips  []BlipState  // enemies on Viewer's radar that it cannot see (R5)
	Ghosts []GhostState // last-seen enemy structures now outside Viewer's vision, sorted by ID (G8)

	Landing LandingState // the landing phase before the game begins (G12); zero = the game is on

	// History is how the match went for each player, in Players' order: for
	// everybody once GameOver is set, before that only for Viewer 0. Shared
	// between snapshots: never write to it.
	History []PlayerHistory
}

// PlayerHistory is one player's part in Snapshot.History, oldest point first. The
// last point is the match's end, before what the loser still had blew up with it.
type PlayerHistory struct {
	Player PlayerID
	Points []HistoryPoint
}

// HistoryPoint is how a player stood at Tick.
type HistoryPoint struct {
	Tick          uint32
	Metal, Energy float32 // income per second, on average since the point before
	Units         int32   // finished units that fight, without the commander
	Army          float32 // the metal they cost
	Lost          int32   // units and buildings destroyed so far
	LostMetal     float32 // the metal that was in them
	Kills         int32   // PlayerState.Kills
}

// LandingState is the phase before the game begins, in which every player
// chooses where its commander lands (G12), and sees it come down. There are no units
// yet, and every command but CmdLand is ignored, that one too once all have chosen.
type LandingState struct {
	On        bool
	Stage     LandingStage
	TicksLeft int           // of the stage: until the choice is over, chosen or not, until the commanders drop, until they are down
	Zones     []LandingZone // the Viewer's own, one for each planet it can start on, the first planet's first, and its allies'; for Viewer 0 everybody's; by player ID. A shared army has as many of each as it has commanders
}

// LandingStage is how far the landing phase is.
type LandingStage uint8

const (
	LandingChoice    LandingStage = iota // the players choose
	LandingCountdown                     // all have, and see where their team lands
	LandingDrop                          // the commanders come down
)

// How long the last two take, in ticks.
const (
	CountdownTicks = 100
	DropTicks      = 80
)

// LandingZone is where one player may land. A Viewer gets its own and its allies': where
// the others land is for it to find out.
type LandingZone struct {
	Player PlayerID
	Body   BodyID
	Center mathx.Vec3 // planet-local
	Radius float64    // over the ground, world units
	Cells  []int32    // the cells a commander can land on, ascending; shared between snapshots: never write to it
	Spot   mathx.Vec3 // planet-local: the chosen spot, or the one it is offered. Without choosing it lands on that of its first zone
	Chosen bool       // at most one of a player's

	Seat int // of a shared army: whose commander it is for, from 0. Its zones on one planet are the same place
}

// WreckState is what is left of a destroyed unit or structure (R6). It has no
// owner: any builder can reclaim it.
type WreckState struct {
	ID      EntityID // the ID the unit had
	Def     DefID
	Body    BodyID
	Pos     mathx.Vec3 // planet-local
	Forward mathx.Vec3 // planet-local
	Metal   float64    // metal left in it when Viewer last saw it
}

// BlipState is an enemy unit or structure inside the Viewer's radar coverage
// and outside its vision (R5). A blip says where it is and nothing else: not
// what, not whose, and no ID, so it cannot be targeted. Blips are sorted by
// position, so their order says nothing either. Structures that are in
// Ghosts have no blip.
type BlipState struct {
	Body BodyID
	Pos  mathx.Vec3 // planet-local
}

// GhostState is the Viewer's memory of an enemy structure it saw and cannot
// see now (G8). It is a snapshot of the structure as it was at LastSeen, not
// its current state: it is updated or removed only when the Viewer's team sees
// that spot again. Enemy units never leave ghosts. A ghost has no health on
// purpose.
type GhostState struct {
	ID       EntityID // the structure's ID (it may since have been destroyed)
	Def      DefID
	Owner    PlayerID
	Body     BodyID
	Pos      mathx.Vec3 // planet-local, as last seen
	Forward  mathx.Vec3 // planet-local facing, as last seen
	Built    float64    // build progress 0..1 as last seen (a ghost can be a construction site)
	LastSeen uint64     // tick it was last seen
}

// OrderKind is the kind of one queued order in UnitState.OrderQueue (V2/V3).
type OrderKind uint8

// Order kinds as the client sees them.
const (
	OrderNone       OrderKind = iota
	OrderMove                 // go to Pos
	OrderAttackMove           // go to Pos, engaging enemies on the way
	OrderAttack               // attack Target (Pos = its current position)
	OrderBuild                // build Def at Pos facing Facing; Target = the construction site once placed
	OrderAssist               // help factory Target build its queue (Pos = its position)
	OrderEngage               // walking toward enemy Target it spotted (inserted by the sim, not the player; Pos = its position)
	OrderFollow               // follow own unit Target (Pos = its current position) (G5)
	OrderPatrol               // wander inside the circle (Pos, Radius), engaging enemies; never completes (G14)
	OrderSpecial              // fire the special weapon once at Target, or at the ground at Pos (R3)
	OrderReclaim              // take the metal out of wreckage at Pos, or in the circle (Pos, Radius) (R6)
	OrderTeleport             // walk through own teleporter Target (Pos = its position); the orders behind it are for the other side
	OrderLoad                 // transports: pick up own unit Target (Pos = its position)
	OrderUnload               // transports: set down what is aboard at Pos
	OrderRepair               // builders: heal own Target (Pos = its position), or everything damaged in the circle (Pos, Radius)
	OrderTransfer             // fly to the orbit above Pos on Body; the last order of a queue
)

func (k OrderKind) String() string {
	switch k {
	case OrderMove:
		return "move"
	case OrderAttackMove:
		return "attack-move"
	case OrderAttack:
		return "attack"
	case OrderBuild:
		return "build"
	case OrderAssist:
		return "assist"
	case OrderEngage:
		return "engage"
	case OrderFollow:
		return "follow"
	case OrderPatrol:
		return "patrol"
	case OrderSpecial:
		return "special"
	case OrderReclaim:
		return "reclaim"
	case OrderTeleport:
		return "teleport"
	case OrderLoad:
		return "load"
	case OrderUnload:
		return "unload"
	case OrderRepair:
		return "repair"
	case OrderTransfer:
		return "transfer"
	}
	return "none"
}

// OrderState is one entry of a unit's order queue (V2 order lines, V3 build
// holograms). Plain data.
type OrderState struct {
	Kind   OrderKind
	Body   BodyID
	Pos    mathx.Vec3 // planet-local target point (for orders with a Target: the target's position this tick)
	Target EntityID   // attack/assist/engage/follow target, or the placed construction site of a build; 0 = none
	Def    DefID      // OrderBuild: the structure to build
	Facing mathx.Vec3 // OrderBuild: planet-local heading the structure will face (tangent at Pos)
	Radius float64    // OrderPatrol: circle radius around Pos (G14)
}

// WaveID identifies a shockwave: monotonically increasing, never reused.
type WaveID uint32

// WaveState is the shockwave of a big explosion, a nuclear missile's or a dying
// commander's or titan's, on its way out. It hurts what its front gets to, once.
// One missing from the next snapshot has run its course.
type WaveState struct {
	ID    WaveID
	From  DefID // what blew up, or launched the missile
	Body  BodyID
	Pos   mathx.Vec3 // planet-local: where it started
	Front float64    // how far out it is, along the ground
	Reach float64    // where it ends
	Force float64    // the share of its damage it still does at Front, 1 to 0
}

// FalloutState is the small sun an explosion left: a sphere of light that
// hurts everybody in it, its owner's side too. Everybody sees it. It opens with the explosion's wave, whose ID it
// has, and hurts from Opens ticks on until it ends. One missing from the next snapshot is over.
type FalloutState struct {
	ID     WaveID
	From   DefID // what blew up
	Owner  PlayerID
	Body   BodyID
	Pos    mathx.Vec3 // planet-local: where it blew up
	Radius float64    // in every direction
	Damage float64    // per second
	Age    int        // ticks since the explosion
	Opens  int        // ticks until the wave has run over all of it
	Ends   int        // ticks until it is over
}

// FallState is the spent rocket of an Orbital Launcher on its way down. It hurts the units within
// Reach of To, its owner's side too, and no building. One missing from the next snapshot has landed.
type FallState struct {
	ID    EntityID // the unit it took up
	Owner PlayerID
	Body  BodyID
	From  mathx.Vec3 // planet-local: where it let go
	To    mathx.Vec3 // and where it lands
	Reach float64
	Left  int // ticks until then, out of FallTicks
}

// ProjectileState is one projectile in flight. The client interpolates it
// between snapshots by ID; a projectile missing from the next snapshot has hit
// (or expired).
type ProjectileState struct {
	ID     ProjectileID
	Owner  PlayerID   // the shooter's owner, for team color
	Body   BodyID     // body that Pos is relative to
	Pos    mathx.Vec3 // planet-local
	Target EntityID   // the unit it is homing on (may already be gone)

	From   DefID   // what fired it (R2b, for how it looks and sounds)
	Splash float64 // radius it hurts around where it lands; 0 = only what it hits (R2b)

	Special bool // From's special weapon fired it (R3)
	Second  bool // From's second weapon fired it, the one that works by itself beside the main one

	Cargo DefID // the unit it becomes where it lands; "" = none

	Shooter EntityID   // the unit that fired it, 0 = the viewer can't see it
	Step    mathx.Vec3 // how far it flew in the last tick

	// Of a missile launched on orders: ticks until it lands, and where on that body (To, or
	// Body), which only the side that launched it knows. A zero Dest = not known.
	Eta  int
	Dest mathx.Vec3

	To   BodyID // a missile or a thrown unit for another body: which one, from its launch to its end (0 = any other shot). On the way there Body is 0 and Pos in system coordinates
	Left BodyID // and the body it comes from
}

// BodyState is a body's position and motion in system coordinates.
type BodyState struct {
	ID     BodyID
	Name   string // that whoever made the system gave it, "" = none
	Pos    mathx.Vec3
	Vel    mathx.Vec3
	Radius float64

	// Face is how it is turned, with all that is on it, whose places don't change for that. Only one that is on
	// its way into another turns, and after that was called off it turns back. The zero value: it isn't turned.
	Face mathx.Quat

	Parent BodyID // the body it circles; 0 = the sun, or nothing (PD-4)

	// Ends is the tick in which it breaks apart, or did: from the moment nothing can stop that
	// any more. 0 = nothing of the kind. From then on nothing is there, and its moons go on
	// around the place where it was. Everybody knows.
	Ends uint64

	// Comes is the tick in which an asteroid comes out of the belt: before it there is nothing
	// where it says it is, and nothing to send anybody to. 0 = it was always there.
	Comes uint64

	Engines int      // how many Planet Engines it takes to move it, 0 = nothing does
	Ram     RamState // on its way into another body

	// Hit is the body that this one is going to run into the way things are, and HitAt about when. For one out
	// of its orbit that is where it was sent, or what gets in the way. 0 = none, or none for a while.
	// With Crossing they meet on their own orbits, and have said so since the start of the match:
	// nothing prevents that but to push one of them away.
	Hit      BodyID
	HitAt    uint64
	Crossing bool
}

// RamState is a body on its way into another one (CmdRam), as flight.Ram has it. Nobody can be
// sent there any more, but whoever is there can leave.
type RamState struct {
	To          BodyID     // the one it was sent to, 0 = it isn't on its way anywhere
	By          PlayerID   // whose engines push it
	At          mathx.Vec3 // where it is to hit, a direction from the middle of To
	Start, End  uint64     // ticks
	From        mathx.Vec3 // where its old orbit would have it now, in system coordinates
	Touch, Turn float64
	Via, Aside  mathx.Vec3
	Over        float64
	Pace        []float64 // nobody writes to it
}

// Gone reports whether there is nothing of b as of tick: it has broken apart, or isn't there yet.
func (b *BodyState) Gone(tick uint64) bool { return b.Broken(tick) || tick < b.Comes }

// Broken reports whether b has broken apart as of tick.
func (b *BodyState) Broken(tick uint64) bool { return b.Ends != 0 && tick >= b.Ends }

// Moving reports whether b is on its way into another one.
func (b *BodyState) Moving() bool { return b.Ram.To != 0 }

// Left is how many bodies there are.
func (s *Snapshot) Left() int {
	n := 0
	for i := range s.Bodies {
		if !s.Bodies[i].Gone(s.Tick) {
			n++
		}
	}
	return n
}

// UnitState is one unit or structure.
//
// A unit in interplanetary transit (CmdTransfer) has Body 0, and its Pos is
// in system coordinates (like BodyState.Pos) instead of planet-local, and so is
// its Forward. Every player sees it.
type UnitState struct {
	ID        EntityID
	Def       DefID
	Owner     PlayerID
	Layer     Layer
	Body      BodyID     // 0 = in transit between bodies
	Pos       mathx.Vec3 // planet-local (system coordinates when Body is 0)
	Forward   mathx.Vec3 // planet-local unit heading, tangent to the surface
	Alt       float64    // aircraft: height above the ground or the sea under it; 0 for the others
	Health    float64
	MaxHealth float64
	Built     float64    // build progress 0..1; 1 = finished
	Breaks    int        // of a finished Worldbreaker, which everybody sees: ticks until its planet breaks apart
	Queue     []DefID    // factories: build queue, front is in production (nil otherwise)
	Repeat    bool       // factories: what is finished goes to the back of Queue again (CmdRepeat)
	Fire      FireMode   // when it shoots by itself (CmdFire), own units only
	Off       bool       // switched off (CmdPower), own units only
	Hold      bool       // it stays where it is (CmdHold), own units only
	Launch    float64    // on its way into orbit: up to 1 on its rocket, up to 2 putting itself together there; 0 = it isn't
	Left      BodyID     // where it came from, 0 = it is on Body
	Bound     BodyID     // the body it is flying to (CmdTransfer), for everybody to see; 0 = none
	Eta       int        // and about how many ticks it still takes
	BoundAt   mathx.Vec3 // and over which place there, a direction from the body's middle: own units only
	Orders    int        // number of orders queued (0 = idle); lets players/AIs find idle units

	// OrderQueue is the unit's orders front to back; OrderQueue[0] is current
	// (P1, for V2/V3). nil when idle. Approach moves the sim inserts in front
	// of a build are left out, so it can be shorter than Orders. Under fog
	// of war (G7) it is only filled for the Viewer's own units.
	OrderQueue []OrderState

	// Building is what this unit actually put build progress into this tick
	// (P1, for V4 build beams); 0 = none. A builder on a construction site:
	// the site. A builder assisting a factory: the factory. A factory
	// producing: its own ID (a unit in production is not an entity until it
	// is finished). A builder healing something: that. It is 0 while a builder is still walking to its site and
	// when progress stalls completely (efficiency 0); throttled progress
	// (0 < efficiency < 1) still counts. The target may have died the same tick.
	Building EntityID

	QueueProgress float64    // factories: build progress 0..1 of Queue[0] (0 when the queue is empty) (T10)
	Making        DefID      // factories: what they have in the works, for everybody who sees them: it stands on their pad. "" = nothing
	Made          float64    // and how much of it is there, 0..1
	Ammo          int        // missile launchers: missiles ready to fire (R8), own units only
	Held          int        // unit cannons: units that wait to be thrown (DefInfo.Holds), own units only
	Loaded        DefID      // and which kind they are; "" = none
	Rally         mathx.Vec3 // factories: planet-local rally point on Body; zero = none (T10)
	RallyBody     BodyID     // unit cannons: which body Rally is on, where that isn't Body; 0 = Body
	RallyRadius   float64    // factories: > 0 = new units patrol the circle (Rally, RallyRadius) instead of moving there (G14)

	// Stops are all the orders that a factory's new units get, one after the other, own ones only: moves,
	// attack-moves, patrols, and a Target to stay with and help. Rally is the first one's place.
	Stops []OrderState

	// WeaponTarget is the entity this unit's weapon is aimed at this tick
	// (A1, for turret aim); 0 = none (unarmed, idle, or no valid target in
	// range), OR the target is not visible to this viewer: aim unknown.
	// Fog of war (G7) zeroes a target outside the Viewer's vision, so a
	// turret firing into the fog reads 0 (the client holds its last aim
	// briefly, then eases back to rest; A2). It is set for every armed unit
	// and structure, including the defense turret. The weapon points from
	// Pos toward the target's Pos; Forward stays the hull facing, so the
	// client can turn a turret or barrel separately from the body.
	//
	// A nonzero target may still be missing from the same Snapshot (it may
	// have died this tick). Clients must treat a WeaponTarget not found in
	// Units as "aim unknown" too (for example keep the last aim or fall back
	// to Forward), never as an error.
	WeaponTarget EntityID

	// Aim is the direction (planet-local, unit length) its gun points in: along
	// the path its shots set off on, so up for a shell that is lobbed and ahead
	// of a target that moves. A turret takes time to come round to it. Zero for a
	// gun at rest, and for an enemy's whose target the viewer can't see; an own
	// unit's is there whatever it fires at. A unit cannon's barrel is there for
	// everybody who sees it.
	Aim mathx.Vec3

	// Reclaiming is the wreck (WreckState.ID) or standing unit it is taking metal from this
	// tick (R6), 0 = none.
	Reclaiming EntityID

	// Link is the teleporter an own teleporter is paired with, 0 = none. Open
	// says units can walk through it now: both ends are finished and the
	// energy is there. Of a visible enemy's only Open is sent.
	Link EntityID
	Open bool

	// Cargo is what an own transport carries, and Aboard the transport that
	// carries this unit; 0 = none. A unit aboard has Body 0, and its Pos is the
	// transport's in system coordinates.
	Cargo  EntityID
	Aboard EntityID
}

// A rocket takes LiftTicks from its pad to orbit (UnitState.Launch), and what was on it then
// UnfoldTicks to put itself together. The rocket takes FallTicks back to the ground.
const (
	LiftTicks   = 100
	UnfoldTicks = 60
	FallTicks   = 80
)

// PlayerState is one player's economy and status.
type PlayerState struct {
	ID     PlayerID
	Metal  Resource
	Energy Resource
	Team   uint8 // players with the same one are allies, 0 = none
	Alive  bool  // false once the player's commander has died
	Kills  int   // enemy units and structures this player destroyed (the lethal hit was theirs; T15)

	Bounty float64 // what destroying commanders has added to this player's income, as a share of the usual (0.25 = 25% more)
	// Commanders are a shared army's, by seat (Command.Target of a CmdLand), 0 = gone. nil for
	// a player with one commander, and for an enemy's army.
	Commanders []EntityID
	// With Snapshot.Alliances, a bit for each player ID (1 << ID): who this player is allied with, whom they have
	// asked, and who has asked them. Only Viewer's own, and everybody's once the match is over.
	Allies, Offers, Asked uint64

	Fell PlayerID // sudden death: the ally whose commander's end took this player out of the match, 0 = none
}

// Resource is the flow-economy state for one resource type. Rates are per second.
type Resource struct {
	Stored   float64
	Capacity float64
	Income   float64
	Demand   float64

	// Efficiency is the factor (0..1) the sim actually granted builds of this
	// resource this tick: min(1, supply/demand) once storage is empty, else 1
	// (P1, for the U3 resource bar). 1 when nothing is throttled.
	Efficiency float64

	// Weapons is the stored energy weapons use per second, averaged over the
	// last few seconds (R4). It comes straight out of Stored, so it is not
	// part of Demand. Energy only.
	Weapons float64
}

// TerrainData is a body's static terrain. It is produced once per body at startup
// (not every tick) so the client can build its mesh without importing the sim.
type TerrainData struct {
	Body       BodyID
	Radius     float64      // base radius
	SeaLevel   float64      // absolute radius of the water surface
	Cells      []mathx.Vec3 // unit direction per cell (= icosphere vertex)
	Heights    []float64    // absolute radius of the ground per cell
	Water      []bool       // Heights[i] < SeaLevel
	Triangles  []int32      // index triples into Cells
	Neighbors  [][]int32    // cell adjacency
	MetalSpots []int32      // cell indices

	// Atmosphere is the body's air shell, drawn by the client (AT1). The
	// zero value means airless (a moon).
	Atmosphere Atmosphere

	// AirAltitude is the standard air unit's cruise height above
	// max(ground, sea level) on this body, and OrbitAltitude the orbital
	// layer's height above Radius (AT1). The client uses them for the
	// icon-view and camera-tilt thresholds.
	AirAltitude   float64
	OrbitAltitude float64

	// CamAirAltitude and CamOrbitAltitude (AT2, additive) are the pre-AT2
	// layer heights. The client's zoom-tilt curve and icon trigger use them
	// so lowering the units does not move the camera thresholds.
	CamAirAltitude   float64
	CamOrbitAltitude float64

	// Cliff (T2, additive) marks cliff rim cells: land cells a terrace step
	// above a neighbor, impassable for land units. Nil = no cliffs.
	Cliff []bool

	Look TerrainLook // PD-4, additive; zero = the usual home planet

	Engines int // BodyState.Engines

	// What a planet's designer put on it by hand (PD-5, additive). Heights and
	// Water have the platforms in them, Ground is the land as it is below them
	// (nil without any).
	Ground    []float64
	Platforms []Platform
	Growth    []Growth

	// Starts are the cells where the players would start, only in a preview for the system creator.
	Starts []int32
}

// Platform is a metal plate to build on (PD-5): flat on top, at one height, with
// walls down to the ground and perhaps ramps. Its own coordinates x and z are
// world units along the ground from At, z toward Turn, clockwise from north.
type Platform struct {
	At    mathx.Vec3 // the middle, length 1
	Size  float64    // from the middle to each side, or the radius if Round
	Turn  float64
	Top   float64 // radius of its surface, from the middle of the planet
	Round bool
	Half  float64    // half the width of a ramp
	Ramps [4]float64 // how far the ramp on each side reaches out, 0 = none; the sides are +z, +x, -z, -x
}

// Over is how far (x, z) is outside the plate, negative inside.
func (p *Platform) Over(x, z float64) float64 {
	if p.Round {
		return math.Sqrt(float64(x*x)+float64(z*z)) - p.Size
	}
	return max(math.Abs(x), math.Abs(z)) - p.Size
}

// RampPlace is where (x, z) is for a ramp on the given side: how far out from
// the middle of the platform and how far beside the ramp's middle line.
func RampPlace(side int, x, z float64) (out, across float64) {
	switch side {
	case 0:
		return z, x
	case 1:
		return x, -z
	case 2:
		return -z, -x
	}
	return -x, z
}

// RampGrade is how steep the ramps of a Platform are.
const RampGrade = 0.45

// Ramp is the height of the ramp at (x, z), if one is there.
func (p *Platform) Ramp(x, z float64) (float64, bool) {
	for side, long := range p.Ramps {
		if long <= 0 {
			continue
		}
		out, across := RampPlace(side, x, z)
		// A round plate curves away from the ramp's straight edge: the ramp begins inside.
		if out > 0 && math.Abs(across) <= p.Half && out-p.Size <= long {
			return p.Top - float64(max(0, out-p.Size)*RampGrade), true
		}
	}
	return 0, false
}

// Growth is a brush of plants or rocks over what grows by itself (PD-5). It is
// scenery: nothing in the game depends on it.
type Growth struct {
	At     mathx.Vec3 // length 1
	Size   float64    // world units
	Amount float64    // 0 to 1; below 0 it takes away what grows
	Kind   uint8      // of tree: 0 what the climate grows, else planetspec's
	Rocks  bool
}

// TerrainLook is what a body is like beyond its shape (PD-4). But for the kind it
// is only for how it is drawn.
type TerrainLook struct {
	Kind  PlanetKind
	Heat  float64 // each -1..1, 0 = as usual for the kind (planetspec.Knobs)
	Wet   float64
	Trees float64

	Asteroid bool // a lump of rock out of a belt
}

// PlanetKind is a type of planet (PD-4). Water in TerrainData.Water is what
// fills its seas: water, lava on a volcano planet, and all there is on a gas
// giant. Only on water can ships sail; nothing can stand on any of them.
type PlanetKind uint8

// Planet kinds. New ones go at the end: they are part of saved systems' hashes.
const (
	KindEarth   PlanetKind = iota // a bit of everything: the usual home planet
	KindOcean                     // much water
	KindLush                      // forest from pole to pole
	KindDesert                    //
	KindIce                       //
	KindVolcano                   // ash and lava seas
	KindMoon                      // grey and airless: the usual moon
	KindMetal                     // built, not grown
	KindGas                       // no ground: only satellites can be there
	NumKinds
)

var kindNames = [NumKinds]string{"earth", "ocean", "lush", "desert", "ice", "volcano", "moon", "metal", "gas"}

// String is the kind's name in files.
func (k PlanetKind) String() string {
	if k < NumKinds {
		return kindNames[k]
	}
	return "unknown"
}

// KindOf is the kind that String calls name.
func KindOf(name string) (PlanetKind, bool) {
	for i, n := range kindNames {
		if n == name {
			return PlanetKind(i), true
		}
	}
	return 0, false
}

// Gas reports whether there is no ground.
func (k PlanetKind) Gas() bool { return k == KindGas }

// Sails reports whether ships can sail on its seas.
func (k PlanetKind) Sails() bool { return k != KindVolcano && k != KindGas }

// HasAir reports whether it has an atmosphere.
func (k PlanetKind) HasAir() bool { return k != KindMoon && k != KindMetal }

// Atmosphere describes a body's air shell (AT1). It is static, like the
// rest of TerrainData, and only affects rendering.
type Atmosphere struct {
	Height  float64    // shell top above Radius, as a fraction of Radius; 0 = no atmosphere
	Density float64    // peak opacity of the limb glow, 0..1
	Color   mathx.Vec3 // day-side scattering color, 0..1 per channel
}

// HasAir reports whether the atmosphere is drawn at all.
func (a Atmosphere) HasAir() bool { return a.Height > 0 && a.Density > 0 }

// DefKind says whether a definition is a mobile unit or a structure.
type DefKind uint8

// Definition kinds.
const (
	DefUnit DefKind = iota
	DefStructure
)

// Chassis is the primitive shape the client draws for a definition.
type Chassis uint8

// Chassis shapes (CLAUDE.md: bot = sphere, vehicle = box, air = cone,
// naval = flat box, structures = cylinders/boxes; orbital = a flat disc).
const (
	ChassisSphere   Chassis = iota // bots, commander
	ChassisBox                     // vehicles
	ChassisCone                    // air
	ChassisFlatBox                 // naval
	ChassisCylinder                // round structures
	ChassisBlock                   // square structures
	ChassisOrbital                 // orbital units: a flattened disc (Phase 3, added after the others)
)

// Cost is an amount of each resource.
type Cost struct {
	Metal  float64
	Energy float64
}

// DefInfo is the client-facing part of a unit/structure definition. The sim
// produces the full catalog once at startup (like TerrainData) so the client
// can draw and offer builds without importing the sim's definitions table.
type DefInfo struct {
	ID      DefID
	Name    string
	Kind    DefKind
	Layer   Layer
	Chassis Chassis
	Radius  float64
	Cost    Cost
	Builds  []DefID // what this builder/factory can build, in menu order
	Hotkey  string  // single lowercase letter; unique within one build menu

	NeedsMetalSpot bool    // structure must be placed on a metal spot
	Upgrades       DefID   // the structure it may be built on top of, and replaces once finished
	Becomes        DefID   // the unit this structure turns into once finished (a titan's frame)
	CanTransfer    bool    // accepts CmdTransfer (Phase 3, added after the others)
	NeedsGas       bool    // structure in orbit that must be over a gas giant
	Tends          bool    // builder that heals what is damaged around it by itself
	Lands          bool    // comes down as a builder where CmdTransfer sends it; the others stay in orbit
	Carries        float64 // radius of the biggest land unit this transport carries, one at a time; 0 = it is none
	Teleporter     bool    // links to another one with CmdLink; EnergyUse counts while it is linked

	VisionRadius float64 // how far it sees for fog of war, world units (P1, used by G7)

	// Stats (R2, for the U6 tooltip; added after the others). Zero when the
	// def has no such stat.
	MaxHealth      float64
	Speed          float64
	BuildRate      float64   // builders/factories: cost (metal + energy) per second
	EnergyPerMetal float64   // builders: energy drained per metal spent (see sim/defs)
	WeaponDPS      float64   // damage per second of its weapon
	WeaponRange    float64   // world units
	TargetLayers   LayerMask // layers its weapon can hit

	SpecialRange  float64 // range of its special weapon, fired with CmdSpecial; 0 = none (R3)
	SpecialEnergy float64 // stored energy each special shot takes
	BlastRadius   float64 // how far its death explosion reaches; 0 = none (R3)

	RadarRadius float64 // how far it finds enemies as blips; 0 = no radar (R5)
	JamRadius   float64 // how far it hides what is its owner's from enemy radar; 0 = it doesn't
	EnergyUse   float64 // energy per second it runs on once finished (R5)

	// The rest of what a tooltip says (U6). Zero when the def has no such stat.
	WeaponDamage       float64 // damage of one hit
	WeaponSplash       float64 // damage of one hit to enemies around it
	WeaponSplashRadius float64 // how far that reaches
	WeaponEnergy       float64 // stored energy each shot takes
	WeaponHomes        bool    // its shots at aircraft turn after them
	SpecialSplash      float64 // damage of a special shot, all of it splash
	SpecialRadius      float64 // how far that reaches

	Ammo          bool    // a missile: made in its launcher, never a unit on the map (R8)
	Lifetime      float64 // seconds a drone lasts, 0 = no limit
	Sub           bool    // a submarine: only torpedoes hit it
	Torpedo       bool    // its weapon is a torpedo
	SecondTorpedo bool    // its second weapon is
	Hovers        bool    // a land unit that crosses water and lava too; over water its state's Layer is LayerNaval
	Holds         int     // unit cannons: how many units it holds; it throws them to its rally point, on any body
	WeaponThrows  DefID   // each shot becomes this unit where it lands
	WeaponMetal   float64 // metal per shot
	Hidden        bool    // a mine: enemies see it only close to one of their units that looks for mines
	Magazine      int     // launchers: missiles it holds
	Intercept     float64 // launchers: how far it shoots down enemy missiles
	BlastDamage   float64 // damage of its death explosion
	Production    Cost    // resources per second once finished
	Storage       Cost    // storage capacity it adds once finished

	// Second weapon: it fires by itself beside the main one. Zero = none.
	SecondDamage float64   // damage of one hit
	SecondDPS    float64   // damage per second
	SecondRange  float64   // world units
	SecondLayers LayerMask // layers it can hit

	Engine bool    // it pushes the body it stands on into another one (CmdRam)
	Breaks float64 // seconds it charges once finished, and then destroys the planet it stands on; 0 = it doesn't

	Interplanetary bool // a missile that flies to other bodies, and only to those

	Announced bool // every player sees it wherever it stands, from the moment its site is marked out

	Trigger        bool    // it goes off on CmdDetonate
	FalloutDamage  float64 // per second, of the radiation its death explosion leaves (FalloutState); 0 = none
	FalloutRadius  float64
	FalloutSeconds float64
	RadarSeen      float64 // the share of its range at which enemy radar finds it; 0 = all of it
}
