// Package protocol is THE CONTRACT between the simulation and the client.
//
// The client sends []Command into sim.Step(); the sim produces a Snapshot each
// tick and a TerrainData per body once at startup. Every type here is plain data
// (no pointers into sim internals, no funcs, no channels), so it can later be
// serialized over the network unchanged.
//
// Changes here affect every lane: keep them minimal and additive.
package protocol

import "github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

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

// CommandKind says what a Command asks for.
type CommandKind uint8

// Command kinds.
const (
	CmdNone        CommandKind = iota
	CmdMove                    // Units move to Pos on Body
	CmdAttackMove              // Units move to Pos, engaging enemies on the way
	CmdAttack                  // Units attack Target
	CmdStop                    // Units drop all orders
	CmdBuild                   // Units (builders) build Def at Pos on Body
	CmdQueueUnit               // Units (factories) queue Count of Def
	CmdCancelQueue             // Units (factories) remove Count of Def from their queue
	CmdTransfer                // Units (DefInfo.CanTransfer) fly to the orbit above Pos on another Body (Phase 3)
	CmdAssist                  // Units (builders) help build Target: an unfinished own structure, or a factory's current queue item (T10)
	CmdSetRally                // Units (factories) send new units to Pos on Body; Pos zero clears the rally point (T10)
)

// Command is one player order. It is a single flat struct for every kind so it
// serializes trivially; fields a kind does not use stay zero.
type Command struct {
	Player PlayerID
	Kind   CommandKind
	Units  []EntityID // the ordered units (or the factory, for queue commands)
	Target EntityID   // CmdAttack / CmdAssist
	Body   BodyID     // body that Pos is on (CmdTransfer: the destination body)
	Pos    mathx.Vec3 // planet-local position
	Def    DefID      // CmdBuild / CmdQueueUnit / CmdCancelQueue
	Count  int        // CmdQueueUnit / CmdCancelQueue
	Append bool       // add to the order queue instead of replacing it (shift)
}

// ProjectileID identifies a projectile in flight. Projectiles have their own
// ID space (separate from EntityID); IDs increase monotonically and are never
// reused.
type ProjectileID uint32

// Snapshot is the dynamic world state after a tick. Every slice is sorted by ID.
type Snapshot struct {
	Tick        uint64
	Bodies      []BodyState
	Units       []UnitState // units and structures
	Players     []PlayerState
	Projectiles []ProjectileState // shots in flight (hitscan weapons never appear)

	// GameOver is set once at most one player is left alive (a commander's
	// death eliminates its owner). From then on the sim ignores commands.
	GameOver bool
	Winner   PlayerID // the last player alive; 0 = draw (or not over)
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
}

// BodyState is a body's position and motion in system coordinates.
type BodyState struct {
	ID     BodyID
	Pos    mathx.Vec3
	Vel    mathx.Vec3
	Radius float64
}

// UnitState is one unit or structure.
//
// A unit in interplanetary transit (CmdTransfer) has Body 0, and its Pos is
// in system coordinates (like BodyState.Pos) instead of planet-local.
type UnitState struct {
	ID        EntityID
	Def       DefID
	Owner     PlayerID
	Layer     Layer
	Body      BodyID     // 0 = in transit between bodies
	Pos       mathx.Vec3 // planet-local (system coordinates when Body is 0)
	Forward   mathx.Vec3 // planet-local unit heading, tangent to the surface
	Health    float64
	MaxHealth float64
	Built     float64 // build progress 0..1; 1 = finished
	Queue     []DefID // factories: build queue, front is in production (nil otherwise)
	Orders    int     // number of orders queued (0 = idle); lets players/AIs find idle units

	QueueProgress float64    // factories: build progress 0..1 of Queue[0] (0 when the queue is empty) (T10)
	Rally         mathx.Vec3 // factories: planet-local rally point on Body; zero = none (T10)
}

// PlayerState is one player's economy and status.
type PlayerState struct {
	ID     PlayerID
	Metal  Resource
	Energy Resource
	Alive  bool // false once the player's commander has died
	Kills  int  // enemy units and structures this player destroyed (the lethal hit was theirs; T15)
}

// Resource is the flow-economy state for one resource type. Rates are per second.
type Resource struct {
	Stored   float64
	Capacity float64
	Income   float64
	Demand   float64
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
}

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

	NeedsMetalSpot bool // structure must be placed on a metal spot
	CanTransfer    bool // accepts CmdTransfer (Phase 3, added after the others)
}
