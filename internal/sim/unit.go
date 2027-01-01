package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// OrbitRadiusFactor is the orbital layer's height fallback on a body with no
// atmosphere: a constant radius of OrbitRadiusFactor × the body's radius.
// Bodies with air use Radius + OrbitAltitude (atmosphere.go) instead. The orbit
// is a sphere, not a terrain-following altitude.
// AT2: 1.135 (was 1.3), the orbit height lowered to 45%.
const OrbitRadiusFactor = 1.135

// Unit is any entity on a body: mobile units and structures alike.
// Lanes may ADD fields (call it out in the PR); never rename or remove them.
type Unit struct {
	ID    protocol.EntityID
	Def   *defs.Def
	Owner protocol.PlayerID
	Body  protocol.BodyID // 0 while in interplanetary transit (transfer.go)
	Layer protocol.Layer

	Pos     mathx.Vec3 // planet-local position (on the surface for land/naval/structures)
	Forward mathx.Vec3 // unit heading, tangent to the surface at Pos

	Health float64
	Built  float64 // build progress 0..1; 1 = finished

	Cell int32 // nearest terrain cell; also the hint for O(1) CellAtFrom/HeightAtFrom

	// Alt (G4) is an air unit's current height above max(ground, sea level).
	// It moves toward Def.CruiseAltitude by at most ClimbRate per second
	// (air.go). 0 for every other layer.
	Alt     float64
	takeoff takeoff // on its way up there from the ground (air.go)

	launch launchState // on a rocket to its orbit (liftoff.go)
	pad    int32       // launchers: ticks until the next rocket can leave

	motion inertia // its speed and turn (weight.go)

	Orders []Order           // executed front to back; Orders[0] is current
	Queue  []protocol.DefID  // factory build queue, front is in production
	fire   protocol.FireMode // when it shoots by itself (CmdFire)
	hold   bool              // it goes after nobody by itself (CmdHold)
	off    bool              // it builds nothing and uses no energy (CmdPower)
	repeat bool              // factory: what it finishes goes to the back of Queue again (CmdRepeat)
	once   int               // how many of Queue were ordered out of turn (CmdQueueFirst) and still wait, right behind the front
	onceIn bool              // the front itself is one of those: it doesn't go round
	Ammo   int               // launchers: missiles ready to fire (nuke.go)
	Loaded protocol.DefID    // and which kind they are

	move   moveState   // Lane A: movement bookkeeping for Orders[0] (movement.go)
	build  buildState  // Lane B: build-order and factory bookkeeping (build.go)
	combat combatState // Phase 2: weapon target, cooldown, chase bookkeeping (combat.go)

	gate gateState // teleporters (teleport.go)

	cargo  protocol.EntityID // transports: the unit aboard, 0 = none (transport.go)
	aboard protocol.EntityID // the transport that carries this unit, 0 = none; while set, Body is 0

	transit transitState // Phase 3: interplanetary transfer; while set, Body is 0 and Pos is in system coordinates (transfer.go)

	Rally mathx.Vec3 // factories: planet-local point on Body that new units move to; zero = none (T10, build.go)

	// RallyRadius (G14) > 0 makes the rally point a patrol: new units get an
	// OrderPatrol of the circle (Rally, RallyRadius) instead of a move.
	RallyRadius float64

	stops []Order // factories: every order that new units get, of which Rally is the first (stops.go)

	team  uint8  // its owner's, 0 = none (teams.go)
	pacts uint64 // and who that one has an alliance with (alliances.go)
	tech  table  // its owner's defs, nil = the usual ones (tech.go)

	charged int32 // ticks a finished Worldbreaker has charged (planetbreak.go)

	age int32 // ticks a drone has lasted (Def.Lifetime)

	// Unit cannons (throw.go): the body Rally is on, what waits to be thrown, and
	// the ticks until the next one.
	rallyBody protocol.BodyID
	stock     []protocol.DefID
	barrel    barrel
	reload    int32

	// building is what this unit put build progress into this tick (P1, for
	// V4; UnitState.Building), set by updateConstruction. It is derived each
	// tick from hashed state and read only by Snapshot, so it is not part of
	// Hash.
	building protocol.EntityID

	// reclaiming is the wreck it took metal from this tick (wreck.go), like
	// building an output of the tick, not hashed.
	reclaiming protocol.EntityID
	// taken says that builders took the last of it this tick (takeapart.go): it
	// is gone at the end of it, so this is not hashed either.
	taken bool

	// side and lanes are its place in the army that the command being applied
	// sends off, ahead how far it is in front of the army it marches with
	// (march.go). All are set anew before they are read, so not hashed.
	side  float64
	lanes int
	ahead float64

	// slot is its place in the flock that the same command sends off, zero if it goes
	// to the very spot (flock.go).
	slot mathx.Vec3

	// mending is what its repair order heals this tick (repair.go). Hashed:
	// updateFollow reads it before the next tick sets it.
	mending protocol.EntityID
}

// OrderKind is what a unit has been told to do.
type OrderKind uint8

// Order kinds. Lanes add kinds as needed (e.g. patrol).
const (
	OrderNone       OrderKind = iota
	OrderMove                 // go to Pos on Body (Lane A)
	OrderAttackMove           // go to Pos, engaging on the way (Lane A + Phase 2)
	OrderAttack               // attack Target (Phase 2)
	OrderBuild                // build Def at Pos on Body (Lane B)
	OrderAssist               // help factory Target (Def = its def, Pos = its direction) build its queue (T10)
	OrderEngage               // walk toward enemy Target seen within sight range (inserted by combat.go, T15); Pos = where it was last re-planned
	OrderFollow               // follow own unit Target, keeping a short distance (follow.go, P1/G5); never completes on its own
	OrderPatrol               // wander inside the circle (Pos, Radius) via attack-move legs (patrol.go, G14); never completes on its own
	OrderSpecial              // fire the special weapon once at Target, or at the ground at Pos (special.go, R3)
	OrderReclaim              // take the metal out of wreck Target, or of every wreck in the circle (Pos, Radius) (wreck.go, R6); Leg counts walks that fell short
	OrderTeleport             // walk into own teleporter Target; the orders behind it are for where that leads (teleport.go)
	OrderLoad                 // transports: pick up own unit Target (transport.go)
	OrderUnload               // transports: set down what is aboard at Pos
	OrderRepair               // heal own unit or structure Target, or everything damaged in the circle (Pos, Radius) (repair.go); Leg counts walks that fell short
	OrderSweep                // attack what is in the circle (Pos, Radius) one after the other (sweep.go); Target is the last one picked, Leg counts those it couldn't get to, Auto that it has been there to look
	OrderTransfer             // fly to the orbit above Pos on Body (transfer.go); what is queued behind it is dropped
)

// Order is one entry in a unit's order list. Plain data.
type Order struct {
	Kind   OrderKind
	Body   protocol.BodyID
	Pos    mathx.Vec3 // planet-local
	Target protocol.EntityID
	Def    protocol.DefID
	Group  int // Lane A: how many units got this move order together (crowded arrival)

	// G14 patrol (patrol.go). OrderPatrol: Radius is the circle's radius and
	// Leg counts the waypoints picked so far (the hash input for the next).
	// An attack-move leg a patrol inserted in front of itself carries the
	// patrol's Radius too, so Radius > 0 on an OrderAttackMove marks a leg.
	Radius float64
	Leg    uint32
	Stop   int // OrderPatrol: which stop of a route it is, 0 = the first or only one

	// Facing is which way the front of an OrderBuild's structure points: a
	// unit tangent at Pos, or zero for the default (placement.Facing).
	Facing mathx.Vec3

	Approach bool // an OrderMove inserted to get into range for the special shot or the reclaim order behind it (special.go, wreck.go), or a fighter's OrderAttackMove back to its post (intercept.go)

	Pace float64 // an OrderMove or OrderAttackMove at this speed at most, to stay with slower ones (Command.Pace); 0 = none

	Within float64 // an OrderMove that only has to get this close to Pos (world units), over the shortest way there is; 0 = to Pos

	// An army on the move (march.go).
	March uint64  // which one this unit goes with; 0 = none
	Side  float64 // where in its width the unit walks: 0 = its left edge, 1 = its right one
	Lanes int     // and over how many cells of ground it spreads there, 0 = in single file

	Auto bool // an OrderRepair or OrderReclaim that a builder on patrol took on by itself: it lets a patient go that moves away, and a wreck when the metal storage is full (repair.go)
}

// Unit returns the unit with the given ID, or nil. O(log n).
func (w *World) Unit(id protocol.EntityID) *Unit {
	i, ok := slices.BinarySearchFunc(w.Units, id, func(u *Unit, id protocol.EntityID) int {
		return int(int64(u.ID) - int64(id))
	})
	if !ok {
		return nil
	}
	return w.Units[i]
}

// SpawnUnit creates a finished unit of def for owner at the planet-local
// position pos on body, snapped to the surface for its layer. It returns nil
// if the body does not exist or has no terrain. Set Built (and Health) after
// spawning for structures that start as construction sites.
func (w *World) SpawnUnit(def *defs.Def, owner protocol.PlayerID, body protocol.BodyID, pos mathx.Vec3) *Unit {
	b := w.Body(body)
	if b == nil || b.Terrain == nil || def == nil {
		return nil
	}
	tech := w.techOf(owner)
	def = tech.own(def)
	dir := pos.Norm()
	if dir == (mathx.Vec3{}) {
		dir = mathx.V3(0, 1, 0)
	}
	alt := 0.0
	if def.Layer == protocol.LayerAir {
		alt = cruiseAltitude(def, b) // already flying; factories start theirs low (spawnFromFactory)
	} else if def.Layer == protocol.LayerOrbital {
		alt = layerOrbitAltitude(b) // Alt = height above the base radius; rangePos projects down by it
	}
	u := &Unit{
		ID:      w.NewEntityID(),
		Def:     def,
		Owner:   owner,
		team:    w.team(owner),
		pacts:   w.pacts(owner),
		tech:    tech,
		Body:    body,
		Layer:   def.Layer,
		Forward: defaultForward(dir),
		Health:  def.MaxHealth,
		Built:   1,
		Alt:     alt,
	}
	u.settle(b, dir, -1)
	w.Units = append(w.Units, u) // IDs only grow, so the slice stays sorted
	return u
}

// removeUnit deletes the unit with id, keeping Units sorted. IDs are never reused.
func (w *World) removeUnit(id protocol.EntityID) {
	w.Units = slices.DeleteFunc(w.Units, func(u *Unit) bool { return u.ID == id })
}

// moves is the movement class of units of def d: their layer, but for those that
// hover.
func moves(d *defs.Def) protocol.Layer {
	if d.Hovers {
		return nav.Hover
	}
	return d.Layer
}

// settle puts u's surface position above dir: the radius and the cell. One
// that hovers is a ship over water, for whoever shoots at it or is in its way.
func (u *Unit) settle(b *Body, dir mathx.Vec3, hint int32) {
	r, cell := surfaceRadius(b, moves(u.Def), dir, hint, u.Alt)
	u.Pos, u.Cell = dir.Scale(r), cell
	if u.Def.Hovers {
		u.Layer = protocol.LayerLand
		if b.Terrain.Water[cell] {
			u.Layer = protocol.LayerNaval
		}
	}
}

// surfaceRadius returns the radius a unit of the given layer sits at above
// direction dir on body b, and the nearest cell. hint < 0 means no hint.
// alt is the unit's altitude (Unit.Alt), used only by air.
//   - land (and land structures): interpolated ground height
//   - naval: sea level
//   - air: max(ground, sea) + alt
//   - orbital: OrbitRadius(b) (constant; Radius + OrbitAltitude)
func surfaceRadius(b *Body, layer protocol.Layer, dir mathx.Vec3, hint int32, alt float64) (float64, int32) {
	t := b.Terrain
	cell := t.CellAtFrom(dir, hint)
	if hint < 0 {
		cell = t.CellAt(dir)
	}
	ground := t.HeightAtFrom(dir, cell)
	switch layer {
	case protocol.LayerNaval:
		return t.SeaLevel, cell
	case protocol.LayerAir, nav.Hover:
		return math.Max(ground, t.SeaLevel) + alt, cell
	case protocol.LayerOrbital:
		return OrbitRadius(b), cell
	default:
		return ground, cell
	}
}

// OrbitRadius is the radius (planet-local) orbital units fly at around b.
// It is Radius + the per-body OrbitAltitude (atmosphere-based); a body with no
// atmosphere (the moon) falls back to OrbitRadiusFactor × Radius.
func OrbitRadius(b *Body) float64 {
	if a := OrbitAltitude(b); a > 0 {
		return b.Radius + a
	}
	return float64(OrbitRadiusFactor * b.Radius)
}

// defaultForward is a deterministic heading tangent to the surface at dir:
// toward the north pole (+Y), or +X near the poles.
func defaultForward(dir mathx.Vec3) mathx.Vec3 { return placement.DefaultFacing(dir) }

// applyCommands turns player commands into unit orders. It only validates and
// records; executing orders is each lane's per-tick phase. Commands for units
// the player does not own, or that make no sense for the unit, are ignored.
// Once the game is over (gameover.go) every command is ignored.
func (w *World) applyCommands(cmds []protocol.Command) {
	if w.gameOver {
		return
	}
	for i, c := range cmds {
		if !w.playerAlive(c.Player) || c.Kind == protocol.CmdSurrender {
			continue
		}
		if c.Kind == protocol.CmdAlly {
			w.ally(c) // alliances.go
			continue
		}
		if c.Kind == protocol.CmdSandbox {
			w.sandbox(c)
			continue
		}
		if p := w.player(c.Player); p.still { // sandbox.go
			continue
		}
		w.gatesKnown = false // teleport.go
		m := w.muster(cmds, i)
		for _, id := range c.Units {
			u := w.Unit(id)
			if u == nil || u.Owner != c.Player {
				continue
			}
			w.applyToUnit(u, c, m)
		}
	}
	if w.deleted {
		// CmdDeleteStructures: remove them now, before construction could
		// grow a deleted site's health back above 0 this tick.
		w.deleted, w.deleting = false, true
		w.removeDead()
		w.deleting = false
	}
	// After that: updateGameOver has to see these commanders die.
	w.surrenderLate() // gameover.go
	for _, c := range cmds {
		if c.Kind == protocol.CmdSurrender && w.playerAlive(c.Player) {
			w.surrender(c.Player)
		}
	}
}

func (w *World) applyToUnit(u *Unit, c protocol.Command, m uint64) {
	if u.InTransit() {
		w.orderAhead(u, c, m) // transfer.go
		return
	}
	if u.launching() {
		w.orderAloft(u, c, m) // liftoff.go
		return
	}
	mobile := u.Def.Kind == protocol.DefUnit && u.Def.Speed > 0
	switch c.Kind {
	case protocol.CmdFire, protocol.CmdPower:
	default: // any other order ends it
		u.hold = c.Kind == protocol.CmdHold && mobile
	}
	switch c.Kind {
	case protocol.CmdStop, protocol.CmdHold:
		u.clearOrders()
		u.combat.focus = 0 // stop also forgets the focus target (C2)
		u.combat.post = mathx.Vec3{}
		if u.Def.Engine {
			w.stopRam(w.Body(u.Body), u.Owner) // ram.go
		}
	case protocol.CmdRam:
		w.startRam(u, c)
	case protocol.CmdMove, protocol.CmdAttackMove:
		if !mobile || w.Body(c.Body) == nil || !w.reach(u, c.Body, &c.Append, len(c.Units)) {
			return
		}
		kind := OrderMove
		if c.Kind == protocol.CmdAttackMove {
			kind = OrderAttackMove
		}
		o := Order{Kind: kind, Body: c.Body, Pos: c.Pos, Group: len(c.Units), March: m}
		if u.slot != (mathx.Vec3{}) {
			o.Pos, o.Group = u.slot, 1
		}
		if c.Pace > 0 {
			o.Pace = max(c.Pace, 1)
		}
		if n := len(u.Orders); c.Append && n > 0 && u.Orders[n-1].March != 0 && u.Orders[n-1].Kind == kind {
			o.March, o.Side, o.Lanes = u.Orders[n-1].March, u.Orders[n-1].Side, u.Orders[n-1].Lanes // on with the same army
		} else if m != 0 {
			o.Side, o.Lanes = u.side, u.lanes
		}
		u.addOrder(o, c.Append)
	case protocol.CmdAttack:
		if c.Target == 0 {
			w.applySweep(u, c)
			return
		}
		t := w.Unit(c.Target)
		if t == nil || !u.foe(t) || t.InTransit() {
			return
		}
		if w.unitVisibleTo(u.Owner, t) { // else the way there would say which planet it is on
			w.reach(u, t.Body, &c.Append, len(c.Units)) // no way there: the order ends at once
		}
		u.addOrder(Order{Kind: OrderAttack, Target: c.Target}, c.Append)
	case protocol.CmdBuild:
		// Placement (metal spots, land/water, overlap) is checked now, so an
		// invalid site is rejected with no structure and no cost, and again
		// when the structure is placed (the site may have been taken since).
		// The order stores the snapped site (a unit direction).
		if !mobile || !slices.Contains(u.Def.Builds, c.Def) {
			return
		}
		// A structure in the way that the owner can't know of doesn't count yet:
		// the builder finds it when it gets there (updateBuildOrder).
		site, _, fit := w.placement(u.Owner, u.tech.get(c.Def), c.Body, c.Pos)
		if fit == siteBlocked || !w.reach(u, c.Body, &c.Append, len(c.Units)) {
			return
		}
		o := Order{Kind: OrderBuild, Body: c.Body, Pos: site, Def: c.Def}
		if c.Facing != (mathx.Vec3{}) {
			o.Facing = placement.Facing(site, c.Facing)
		}
		u.addOrder(o, c.Append)
	case protocol.CmdQueueUnit, protocol.CmdQueueFirst:
		// Append is ignored: the one always goes to the back (the usual RTS
		// behavior), the other behind the unit in production.
		if u.Def.Kind != protocol.DefStructure || !slices.Contains(u.Def.Builds, c.Def) {
			return
		}
		if w.bodiesLeft() < 2 && defs.Get(c.Def).Interplanetary {
			return // nowhere to send it
		}
		for i := 0; i < max(c.Count, 1) && len(u.Queue) < maxQueue; i++ {
			if c.Kind == protocol.CmdQueueFirst {
				u.queueFirst(c.Def)
				continue
			}
			u.Queue = append(u.Queue, c.Def)
		}
	case protocol.CmdCancelQueue:
		// Remove the last Count entries of Def (most recently queued first).
		n := max(c.Count, 1)
		for i := len(u.Queue) - 1; i >= 0 && n > 0; i-- {
			if u.Queue[i] == c.Def {
				u.unqueue(i)
				n--
			}
		}
	case protocol.CmdRepeat:
		if u.Def.Kind == protocol.DefStructure && len(u.Def.Builds) > 0 {
			u.repeat = c.Count > 0
		}
	case protocol.CmdPower:
		u.off = c.Count <= 0 && u.Def.HasSwitch()
	case protocol.CmdFire:
		if m := protocol.FireMode(c.Count); c.Count >= 0 && c.Count < 256 && m.Valid() {
			u.fire = m
			if m != protocol.FireAtWill && len(u.Orders) > 0 && u.Orders[0].Kind == OrderEngage { // it was going for somebody by itself
				u.popOrder()
				u.combat.engage = 0
			}
		}
	case protocol.CmdTransfer:
		w.startTransfer(u, c) // transfer.go
	case protocol.CmdAssist:
		if mobile {
			w.startAssist(u, c) // build.go
		}
	case protocol.CmdSetRally:
		if u.Def.Holds > 0 {
			w.orderThrow(u, c) // throw.go
			return
		}
		// Factories only (finished or not); Pos zero clears the rally point.
		if u.Def.Kind == protocol.DefStructure && len(u.Def.Builds) > 0 {
			w.orderRally(u, c) // stops.go
		}
	case protocol.CmdLink:
		w.linkGate(u, c.Target) // teleport.go
	case protocol.CmdTeleport:
		w.orderTeleport(u, c)
	case protocol.CmdLoad:
		w.orderLoad(u, c) // transport.go
	case protocol.CmdUnload:
		w.orderUnload(u, c)
	case protocol.CmdReclaim:
		w.applyReclaim(u, c) // wreck.go
	case protocol.CmdRepair:
		w.applyRepair(u, c) // repair.go
	case protocol.CmdSpecial:
		w.orderSpecial(u, c) // special.go
	case protocol.CmdDetonate:
		u.detonate() // fallout.go
	case protocol.CmdPatrol:
		w.applyPatrol(u, c, mobile) // patrol.go
	case protocol.CmdFollow:
		t := w.Unit(c.Target)
		if !mobile || t == nil || t == u || !w.allied(t.Owner, u.Owner) || t.InTransit() {
			return
		}
		at := u.Body
		if c.Append {
			at, _ = w.endOf(u)
		}
		if t.Body != at {
			return
		}
		// Pos is where the target was when the last chase began (follow.go);
		// zero = not chased yet.
		u.addOrder(Order{Kind: OrderFollow, Body: t.Body, Target: t.ID, Group: 1}, c.Append)
	case protocol.CmdDeleteStructures:
		// Own structures only (applyCommands checked the owner), finished or
		// under construction; no refund. Health 0 with no killer: removeDead
		// (run right after the commands) removes it and cleans up orders
		// that point at it, and builders on a deleted site drop their order.
		if u.Def.Kind == protocol.DefStructure {
			u.Health = 0
			u.combat.killedBy = 0
			w.deleted = true
		}
	}
}

// Far more than anybody queues by hand. In a match over the network the orders
// are somebody else's, and no stream of them may fill this computer's memory.
const (
	maxOrders = 1000 // per unit
	maxQueue  = 5000 // per factory
)

func (u *Unit) addOrder(o Order, appendIt bool) {
	if appendIt && len(u.Orders) >= maxOrders {
		return
	}
	if !appendIt {
		u.Orders = u.Orders[:0]
		u.move = moveState{} // the current order changed
		u.build.forgetOrder()
	}
	u.Orders = append(u.Orders, o)
}

// clearOrders drops all of u's orders and the bookkeeping tied to them
// (movement, build approach and hold range).
func (u *Unit) clearOrders() {
	u.Orders = nil
	u.move = moveState{}
	u.build.forgetOrder()
	u.combat.tried = false
}

func (w *World) playerAlive(id protocol.PlayerID) bool {
	for _, p := range w.Players {
		if p.ID == id {
			return p.Alive
		}
	}
	return false
}
