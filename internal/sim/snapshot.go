package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Snapshot returns the current dynamic state as plain protocol data, with
// nothing hidden (Viewer 0: spectator/debug/stats). Players get SnapshotFor.
// It shares no memory with the World (Wrecks is shared, but only between
// snapshots: the World never writes to a list it has handed out).
func (w *World) Snapshot() protocol.Snapshot { return w.snapshot(0) }

// SnapshotFor returns the Snapshot as player viewer's team sees it under fog
// of war (G7; see the contract on protocol.Snapshot and visibility.go):
//   - enemy units and structures outside the team's vision are left out;
//   - enemy projectiles are only sent while they fly over a cell the team
//     sees (its own projectiles always);
//   - OrderQueue, Orders, Queue, QueueProgress and Rally are only filled for
//     the viewer's own units (enemy intentions are not visible), and an own
//     order aimed at an enemy the team cannot see, or at a target that is
//     gone (it may have died in the fog), shows the ordering unit's own
//     position instead of the target's;
//   - Making and Made are filled for every visible factory: what it makes stands
//     on its pad for all to see (not what comes next);
//   - a visible enemy's Building and WeaponTarget, and an own unit's
//     WeaponTarget, are only kept when the target is visible (else 0);
//   - other players' economy is zeroed: only ID, Alive, Kills, Bounty and Fell remain
//     (who is still in the game and the score are public; stockpiles and
//     income would reveal the enemy's base size), and History waits for the end.
//
// Ghosts holds the viewer's last-seen enemy structures that it cannot see
// now (G8, ghosts.go), Blips what its radar finds beyond its vision (R5,
// radar.go). Viewer 0 is the same as Snapshot() (no ghosts).
func (w *World) SnapshotFor(viewer protocol.PlayerID) protocol.Snapshot {
	return w.snapshot(viewer)
}

// snapshot builds the Snapshot for viewer (0 = everything).
func (w *World) snapshot(viewer protocol.PlayerID) protocol.Snapshot {
	s := protocol.Snapshot{
		Tick:     w.tick,
		GameOver: w.gameOver, Sandbox: w.cfg.Sandbox, Alliances: w.cfg.Alliances,
		Winner:  w.winner,
		Viewer:  viewer,
		Bodies:  make([]protocol.BodyState, 0, len(w.Bodies)),
		Players: make([]protocol.PlayerState, 0, len(w.Players)),
	}
	if viewer == 0 || w.gameOver {
		s.History = w.history // history.go: never written again
	}
	for i, b := range w.Bodies {
		bs := protocol.BodyState{ID: b.ID, Name: b.Name, Pos: b.Pos, Vel: b.Vel, Radius: b.Radius, Ends: b.Ends,
			Comes: b.Comes, Engines: b.Engines, Hit: b.hit, HitAt: b.hitAt, Crossing: b.hit != 0 && b.hit == b.cross && w.crossing(b)}
		if r := b.ram; r != nil {
			bs.Ram = protocol.RamState{To: r.to, By: r.by, At: r.Dir, Start: r.Start, End: r.End, Touch: r.Touch, Turn: r.Turn, Via: r.Via, Aside: r.Aside, Over: r.Over, Pace: r.Pace}
			bs.Ram.From, _ = w.ends(i, w.tick)
		}
		if b.loose {
			bs.Face = w.facing(i)
		}
		if b.Orbit != nil {
			bs.Parent = b.Orbit.Parent
		}
		s.Bodies = append(s.Bodies, bs)
	}
	for _, p := range w.Players {
		if viewer != 0 && p.ID != viewer {
			s.Players = append(s.Players, protocol.PlayerState{ID: p.ID, Team: p.Team, Alive: p.Alive, Kills: p.Kills, Bounty: p.bounty, Fell: p.fell})
			w.pactState(&s.Players[len(s.Players)-1], &p, viewer)
			continue
		}
		eff := econ.Result{MetalEff: 1, EnergyEff: 1} // before the first tick nothing is throttled
		if p.effSet {
			eff = p.Eff
		}
		s.Players = append(s.Players, protocol.PlayerState{
			ID: p.ID, Team: p.Team, Alive: p.Alive, Kills: p.Kills, Bounty: p.bounty, Fell: p.fell,
			Metal:  resource(p.Metal, eff.MetalEff),
			Energy: resource(p.Energy, eff.EnergyEff),
		})
		s.Players[len(s.Players)-1].Energy.Weapons = p.shotRate
		w.pactState(&s.Players[len(s.Players)-1], &p, viewer)
	}
	for i := range w.Players { // shared.go: whose commander is whose is for the army's own side
		if p := &w.Players[i]; p.kings != nil && (viewer == 0 || w.allied(viewer, p.ID)) {
			s.Players[i].Commanders = slices.Clone(p.kings)
		}
	}
	s.Units = make([]protocol.UnitState, 0, len(w.Units))
	// Every unit's OrderQueue is a sub-slice of one shared backing array, so
	// order queues cost one allocation per snapshot, not one per unit.
	total := 0
	for _, u := range w.Units {
		if viewer == 0 || u.Owner == viewer {
			total += len(u.Orders) + len(u.transit.then) + len(u.launch.then)
		}
	}
	orders := make([]protocol.OrderState, 0, total)
	for _, u := range w.Units {
		if w.landing.on || !w.unitVisibleTo(viewer, u) { // G12: nobody has landed yet
			continue
		}
		us := protocol.UnitState{
			ID: u.ID, Def: u.Def.ID, Owner: u.Owner, Layer: u.Layer, Body: u.Body,
			Pos: u.Pos, Alt: u.Alt, Forward: u.Facing(), // the body: differs from the heading while strafing (A3)
			Health: u.Health, MaxHealth: u.Def.MaxHealth, Built: u.Built,
			Building:     u.building,
			WeaponTarget: u.combat.target,
			Open:         u.gate.open,
			Bound:        u.transit.to, Left: u.transit.from, Eta: w.arrivesIn(u),
			Breaks: w.breaksIn(u), Launch: u.launchShare(),
		}
		if us.Made = u.queueProgress(); us.Made > 0 {
			us.Making = u.Queue[0]
		}
		if viewer != 0 && u.Owner != viewer {
			// A visible enemy's build and weapon targets must be visible
			// too, or their IDs would reveal hidden units (G7). The
			// protocol lets clients treat a missing target as "unknown".
			us.Building = w.visibleID(viewer, us.Building)
			us.WeaponTarget = w.visibleID(viewer, us.WeaponTarget)
		} else if viewer != 0 {
			us.WeaponTarget = w.visibleID(viewer, us.WeaponTarget) // own units can aim into the fog (air, long range)
		}
		if u.combat.unaimed == 0 && (viewer == 0 || u.Owner == viewer || us.WeaponTarget != 0) {
			us.Aim = u.combat.aim
		}
		if u.Def.Holds > 0 {
			us.Aim, _ = u.muzzle() // its barrel is there for all to see
		}
		if viewer == 0 || u.Owner == viewer { // intentions: own units only
			start := len(orders)
			orders = w.appendOrderStates(orders, u, viewer)
			if len(orders) > start {
				us.OrderQueue = orders[start:len(orders):len(orders)] // full slice expression: appending to one never clobbers the next
			}
			us.Queue = slices.Clone(u.Queue) // a copy: snapshots share no memory with the World
			us.Repeat, us.Fire, us.Off, us.Hold = u.repeat, u.fire, u.off, u.hold
			us.BoundAt = u.transit.dest
			us.Orders = len(u.Orders) + len(u.transit.then) + len(u.launch.then)
			us.QueueProgress = u.queueProgress()
			us.Ammo = u.Ammo
			if u.Ammo > 0 {
				us.Loaded = u.missile().ID
			}
			us.Rally = u.Rally
			us.RallyRadius = u.RallyRadius
			us.Stops = w.stopStates(u)
			if us.Held = len(u.stock); u.rallyBody != u.Body {
				us.RallyBody = u.rallyBody
			}
			us.Reclaiming = u.reclaiming
			us.Link = u.gate.link
			us.Cargo, us.Aboard = u.cargo, u.aboard
		}
		if w.allied(u.Owner, viewer) {
			us.Link = u.gate.link // allies use it too (teleport.go)
		}
		s.Units = append(s.Units, us)
	}
	s.Projectiles = make([]protocol.ProjectileState, 0, len(w.Projectiles))
	for i := range w.Projectiles {
		p := &w.Projectiles[i]
		if viewer != 0 && !w.allied(p.Owner, viewer) && !p.nuke() && !w.projectileVisibleTo(viewer, p) {
			continue
		}
		target, shooter := p.Target, p.Shooter
		if viewer != 0 {
			target = w.visibleID(viewer, target) // artillery fires at what only radar sees
			shooter = w.visibleID(viewer, shooter)
		}
		eta, dest := 0, mathx.Vec3{}
		if p.nuke() {
			if eta = w.landsIn(p); viewer == 0 || w.allied(p.Owner, viewer) {
				dest = p.dest()
			}
		}
		s.Projectiles = append(s.Projectiles, protocol.ProjectileState{
			ID: p.ID, Owner: p.Owner, Body: p.Body, Pos: p.Pos, Target: target,
			From: p.From.ID, Splash: p.weapon().SplashRadius, Special: p.Special, Second: p.Second, Cargo: p.Cargo, To: p.To, Left: p.Left,
			Shooter: shooter, Step: p.step, Eta: eta, Dest: dest,
		})
	}
	s.Waves = w.waveStates(viewer)
	s.Fallouts = w.falloutStates()
	s.Falls = w.fallStates(viewer)
	s.Ghosts = w.ghostStates(viewer)
	s.Blips = w.blips(viewer, s.Ghosts)
	s.Wrecks = w.wreckStates(viewer)
	s.Landing = w.landingState(viewer)
	return s
}

// visibleID returns id if viewer's team sees that unit, else 0.
func (w *World) visibleID(viewer protocol.PlayerID, id protocol.EntityID) protocol.EntityID {
	if id == 0 {
		return 0
	}
	if t := w.Unit(id); t != nil && w.unitVisibleTo(viewer, t) {
		return id
	}
	return 0
}

// projectileVisibleTo reports whether viewer's team sees the cell projectile
// p is over. The target's cell (if it still exists) is the lookup hint.
func (w *World) projectileVisibleTo(viewer protocol.PlayerID, p *Projectile) bool {
	b := w.Body(p.Body)
	if b == nil || b.Terrain == nil || p.Pos == (mathx.Vec3{}) {
		return false
	}
	var cell int32
	if t := w.Unit(p.Target); t != nil && t.Body == p.Body {
		cell = b.Terrain.CellAtFrom(p.Pos, t.Cell)
	} else {
		cell = b.Terrain.CellAt(p.Pos)
	}
	return w.CellVisible(viewer, p.Body, cell)
}

func resource(a econ.Account, eff float64) protocol.Resource {
	return protocol.Resource{Stored: a.Stored, Capacity: a.Capacity, Income: a.Income, Demand: a.Demand, Efficiency: eff}
}

// orderKinds maps sim order kinds to protocol ones. Kinds missing here are
// sim-internal and stay out of the snapshot.
var orderKinds = [...]protocol.OrderKind{
	OrderMove:       protocol.OrderMove,
	OrderAttackMove: protocol.OrderAttackMove,
	OrderAttack:     protocol.OrderAttack,
	OrderBuild:      protocol.OrderBuild,
	OrderAssist:     protocol.OrderAssist,
	OrderEngage:     protocol.OrderEngage,
	OrderFollow:     protocol.OrderFollow,
	OrderPatrol:     protocol.OrderPatrol,
	OrderSpecial:    protocol.OrderSpecial,
	OrderReclaim:    protocol.OrderReclaim,
	OrderTeleport:   protocol.OrderTeleport,
	OrderLoad:       protocol.OrderLoad,
	OrderUnload:     protocol.OrderUnload,
	OrderRepair:     protocol.OrderRepair,
	OrderTransfer:   protocol.OrderTransfer,
	OrderSweep:      protocol.OrderAttack,
}

// appendOrderStates appends u's orders, front to back, as protocol data.
// Moves the sim inserted in front of another order (a builder's approach to
// its site, an attacker's or follower's chase leg) are left out: the order behind them
// already shows where the unit is going. Orders with a live Target show the
// target's current position. If viewer's team cannot see the target, or the
// target is gone (died, maybe in the fog: the stored o.Pos follows a chased
// target regardless of vision), they show u's own position instead, so the
// order line leaks nothing (G7; viewer 0 sees everything). Body always goes
// with Pos: the target's body, or u's when u's position is shown. It is set
// here rather than stored on the order, because a target can change bodies
// (transfer) after the order is issued. Build orders show
// the site on the ground and the facing the structure will get.
func (w *World) appendOrderStates(dst []protocol.OrderState, u *Unit, viewer protocol.PlayerID) []protocol.OrderState {
	list := u.Orders
	if u.transit.to != 0 {
		list = u.transit.then
	} else if u.launching() {
		list = u.launch.then
	}
	start := len(dst)
	for i, o := range list {
		if int(o.Kind) >= len(orderKinds) || orderKinds[o.Kind] == protocol.OrderNone {
			continue
		}
		if o.Kind == OrderMove && i+1 < len(list) {
			next := list[i+1]
			approach := (next.Kind == OrderBuild || next.Kind == OrderAssist) && next.Pos == o.Pos && next.Body == o.Body
			chase := o.Target != 0 && next.Target == o.Target // combat.go's attack chase, follow.go's chase leg
			if approach || chase || o.Approach {
				continue
			}
		}
		if o.patrolLeg() || o.Kind == OrderAttackMove && i+1 < len(list) && list[i+1].Kind == OrderSweep && list[i+1].Auto {
			continue // G14: the patrol order behind it, or the area attack, shows the circle
		}
		st := protocol.OrderState{Kind: orderKinds[o.Kind], Body: o.Body, Pos: o.Pos, Target: o.Target, Def: o.Def}
		if o.Kind == OrderPatrol || o.Kind == OrderReclaim || o.Kind == OrderRepair || o.Kind == OrderSweep {
			st.Radius = o.Radius
		}
		if (o.Kind == OrderRepair || o.Kind == OrderSweep) && o.Radius > 0 { // the circle, not who is being healed or shot at in it
			st.Target = 0
			dst = append(dst, st)
			continue
		}
		if o.Kind == OrderReclaim { // its target is a wreck, which stays where it is
			st.Target = 0
			dst = append(dst, st)
			continue
		}
		t := w.Unit(o.Target)
		switch {
		case o.Target == 0:
		case o.Kind == OrderBuild:
			// The placed construction site: always the builder's own.
			// Without one (not placed yet, or gone) the site on the ground
			// is filled in below.
			if t != nil {
				st.Pos = t.Pos
			}
		case t == nil:
			// The target is gone. o.Pos may be where combat.go's chase last
			// saw it, fog or not, so it could reveal where a hidden enemy
			// died: show the ordering unit's own position instead (G7).
			// Viewer 0 keeps o.Pos, a chase point on u's body.
			st.Body = u.Body
			if viewer != 0 {
				st.Pos = u.Pos
			}
		case w.unitVisibleTo(viewer, t):
			st.Body, st.Pos = t.Body, t.Pos
		default:
			st.Body, st.Pos = u.Body, u.Pos // a target the viewer can't see (G7)
		}
		if o.Kind == OrderBuild {
			switch b := w.Body(o.Body); {
			case t != nil:
				st.Facing = t.Forward // the construction site exists
			case b != nil && b.Terrain != nil:
				dir := o.Pos.Norm() // build orders store the snapped site direction
				if d := defs.Get(o.Def); d != nil {
					r, _ := surfaceRadius(b, d.Layer, dir, -1, 0) // structures: alt only matters for air
					st.Pos = dir.Scale(r)
				}
				st.Facing = placement.Facing(dir, o.Facing) // what the structure will get
			}
		}
		dst = append(dst, st)
	}
	if n := len(list); n > 2 && list[0].patrolLeg() { // a route: the stop it is on its way to has gone behind the others already
		k := 1
		for k < n && list[k].Kind == OrderPatrol && list[k].Body == u.Body {
			k++
		}
		if route := dst[start:][:k-1]; k > 2 {
			here := route[len(route)-1]
			copy(route[1:], route)
			route[0] = here
		}
	}
	return dst
}

// DefCatalog returns the client-facing unit/structure definitions, in table
// order. Like TerrainData it is static: send it once at startup.
func (w *World) DefCatalog() []protocol.DefInfo { return defs.Catalog() }

// Terrain returns the static terrain of body id as plain protocol data
// (a deep copy). ok is false if the body does not exist or has no terrain.
func (w *World) Terrain(id protocol.BodyID) (td protocol.TerrainData, ok bool) {
	b := w.anyBody(id)
	if b == nil || b.Terrain == nil {
		return td, false
	}
	return terrainData(b), true
}

func terrainData(b *Body) protocol.TerrainData {
	t := b.Terrain
	nb := make([][]int32, len(t.Neighbors))
	for i, n := range t.Neighbors {
		nb[i] = slices.Clone(n)
	}
	return protocol.TerrainData{
		Body:             b.ID,
		Radius:           t.Radius,
		SeaLevel:         t.SeaLevel,
		Cells:            slices.Clone(t.Cells),
		Heights:          slices.Clone(t.Heights),
		Water:            slices.Clone(t.Water),
		Triangles:        slices.Clone(t.Triangles),
		Neighbors:        nb,
		MetalSpots:       slices.Clone(t.MetalSpots),
		Atmosphere:       b.Atmosphere,
		AirAltitude:      layerAirAltitude(b),
		OrbitAltitude:    layerOrbitAltitude(b),
		CamAirAltitude:   camAirAltitude(b),
		CamOrbitAltitude: camOrbitAltitude(b),
		Cliff:            slices.Clone(t.Cliff),
		Look:             b.Look,
		Engines:          b.Engines,
		Ground:           slices.Clone(t.Ground),
		Platforms:        slices.Clone(t.Plates),
		Growth:           slices.Clone(t.Growth),
	}
}

// Hash returns an FNV-1a hash of the full simulation state, including the RNG.
// Two worlds with the same hash are (with overwhelming probability) identical.
// Use it for determinism tests and desync detection.
func (w *World) Hash() uint64 {
	h := fnv.New64a()
	var buf [8]byte
	u64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		h.Write(buf[:])
	}
	f64 := func(v float64) { u64(math.Float64bits(v)) }

	u64(w.tick)
	u64(uint64(w.nextID))
	rngState, _ := w.pcg.MarshalBinary() // cannot fail for PCG
	h.Write(rngState)
	if w.cfg.Planet != nil { // PD-1; the usual planet's hashes stay what they were
		u64(w.cfg.Planet.Hash())
	}
	for _, m := range w.cfg.moons() { // PD-3
		u64(m.HashMoon())
	}
	if h := w.cfg.Belt.Hash(); h != 0 {
		u64(h)
	}
	for _, b := range w.Bodies {
		u64(uint64(b.ID))
		f64(b.Pos.X)
		f64(b.Pos.Y)
		f64(b.Pos.Z)
		f64(b.Vel.X)
		f64(b.Vel.Y)
		f64(b.Vel.Z)
		f64(b.Radius)
		if b.Ends != 0 {
			u64(b.Ends<<8 | uint64(b.endedBy))
		}
		b.hashRam(u64, f64) // ram.go
		if b.Terrain != nil {
			f64(b.Terrain.SeaLevel)
			u64(uint64(len(b.Terrain.Cells)))
		}
	}
	for _, p := range w.Players {
		u64(uint64(p.ID) | uint64(p.Team)<<32)
		if p.Alive {
			u64(1)
		} else {
			u64(0)
		}
		u64(uint64(p.Commander))
		for _, id := range p.kings { // shared.go: matches without shared armies keep their hashes
			u64(uint64(id))
		}
		u64(uint64(p.Lost))
		u64(uint64(p.Kills))
		if p.quit { // only in the landing phase, so other games keep their hashes
			u64(2)
		}
		if w.cfg.Bounty > 0 { // so matches without it keep their hashes
			f64(p.bounty)
			u64(uint64(p.lastFoe))
		}
		if p.pacts|p.offers != 0 {
			u64(p.pacts)
			u64(p.offers)
		}
		if p.full || p.still {
			flags := uint64(1 << 33)
			if p.full {
				flags |= protocol.SandboxFull
			}
			if p.still {
				flags |= protocol.SandboxStill
			}
			u64(flags)
		}
		if p.fell != 0 { // the same
			u64(uint64(p.fell) | 1<<32)
		}
		f64(p.reclaimed)
		f64(p.reclaimRoom)
		for _, a := range []econ.Account{p.Metal, p.Energy} {
			f64(a.Stored)
			f64(a.Capacity)
			f64(a.Income)
			f64(a.Demand)
		}
	}
	vec := func(v mathx.Vec3) { f64(v.X); f64(v.Y); f64(v.Z) }
	str := func(s string) { u64(uint64(len(s))); h.Write([]byte(s)) }
	face := func(v mathx.Vec3) { // games in which nobody turns a building keep their hashes
		if v != (mathx.Vec3{}) {
			vec(v)
		}
	}
	order := func(o *Order) {
		u64(uint64(o.Kind)<<16 | uint64(o.Body))
		vec(o.Pos)
		u64(uint64(o.Target))
		str(string(o.Def))
		u64(uint64(o.Group))
		f64(o.Radius) // G14 patrol
		u64(uint64(o.Leg))
		if o.Stop > 0 {
			u64(uint64(o.Stop) | 1<<36)
		}
		if o.Approach {
			u64(1)
		}
		if o.Auto {
			u64(2)
		}
		if o.Pace > 0 {
			f64(o.Pace)
		}
		if o.Within > 0 {
			f64(o.Within)
		}
		if o.March != 0 {
			u64(o.March)
			f64(o.Side)
			u64(uint64(o.Lanes))
		}
		face(o.Facing)
	}
	for _, u := range w.Units {
		u64(uint64(u.ID))
		str(string(u.Def.ID))
		u64(uint64(u.Owner)<<32 | uint64(u.Body)<<8 | uint64(u.Layer))
		vec(u.Pos)
		vec(u.Forward)
		f64(u.Health)
		f64(u.Built)
		u64(uint64(int64(u.Cell)))
		f64(u.Alt) // G4 air altitude
		if u.takeoff.tick > 0 {
			u64(uint64(u.takeoff.tick))
			f64(u.takeoff.from)
		}
		u.launch.hashInto(u64, f64, vec, order) // liftoff.go
		if u.pad > 0 {
			u64(uint64(u.pad) | 1<<35)
		}
		if u.motion != (inertia{}) {
			f64(u.motion.pace)
			f64(u.motion.spin)
			if u.motion.turn {
				u64(1)
			}
		}
		u64(uint64(len(u.Orders)))
		for i := range u.Orders {
			order(&u.Orders[i])
		}
		if u.fire != 0 || u.combat.provoked != 0 {
			u64(uint64(u.fire)<<32 | uint64(uint32(u.combat.provoked)))
		}
		if u.off {
			u64(0x0FF)
		}
		if u.hold {
			u64(0x401D)
		}
		if u.mending != 0 {
			u64(uint64(u.mending))
		}
		u.move.hashInto(u64, f64, vec) // Lane A movement bookkeeping (movement.go)
		if u.age > 0 {
			u64(uint64(u.age))
		}
		if u.charged > 0 {
			u64(uint64(u.charged) | 1<<33)
		}
		line := uint64(len(u.Queue))<<32 | uint64(u.Ammo)
		if u.repeat {
			line |= 1 << 63
		}
		if u.onceIn {
			line |= 1 << 62
		}
		if u.once > 0 {
			u64(uint64(u.once))
		}
		u64(line)
		str(string(u.Loaded))
		for _, d := range u.Queue {
			str(string(d))
		}
		str(string(u.build.def))
		f64(u.build.progress)
		if u.build.approached {
			a := u.build.approach
			u64(uint64(a.Kind)<<16 | uint64(a.Body))
			vec(a.Pos)
			str(string(a.Def))
			face(a.Facing)
			f64(u.build.from)
			u64(uint64(u.build.tries))
		}
		if u.build.worked { // T17 hold range
			a := u.build.working
			u64(uint64(a.Kind)<<16 | uint64(a.Body) | 1<<40)
			vec(a.Pos)
			str(string(a.Def))
			face(a.Facing)
		}
		if u.Def.Holds > 0 { // throw.go
			u64(uint64(u.rallyBody)<<32 | uint64(uint32(u.reload)))
			vec(u.barrel.dir)
			f64(u.barrel.up)
			for _, d := range u.stock {
				str(string(d))
			}
		}
		vec(u.Rally)             // T10 factory rally point
		f64(u.RallyRadius)       // G14 patrol rally
		for i := range u.stops { // stops.go
			if o := &u.stops[i]; i > 0 || o.Kind != OrderMove && o.Kind != OrderPatrol { // a lone rally point is hashed above
				order(o)
			}
		}
		u.combat.hashInto(u64, vec)         // Phase 2 weapon bookkeeping (combat.go)
		u.transit.hashInto(u64, vec, order) // Phase 3 transfer bookkeeping (transfer.go)
		u.gate.hashInto(u64)                // teleport.go
		if u.cargo != 0 || u.aboard != 0 {  // transport.go
			u64(uint64(u.cargo)<<32 | uint64(u.aboard))
		}
	}
	if w.gameOver {
		u64(1)
	} else {
		u64(0)
	}
	u64(uint64(w.winner))
	u64(w.gameOverTick)
	u64(uint64(w.nextProjID))
	if w.inDoubt {
		u64(1)
	}
	w.hashVision(h)             // G7 fog of war grids
	w.hashGhosts(u64, f64, vec) // G8 last-seen enemy structures
	w.hashWrecks(u64, f64, vec) // R6
	w.hashLanding(u64, vec)     // G12
	u64(uint64(len(w.Projectiles)))
	for i := range w.Projectiles {
		w.Projectiles[i].hashInto(u64, f64, vec) // projectile.go
	}
	if w.nextWaveID > 0 {
		u64(uint64(w.nextWaveID))
	}
	for i := range w.waves {
		w.waves[i].hashInto(u64, f64, vec) // shockwave.go
	}
	for i := range w.fallouts {
		w.fallouts[i].hashInto(u64, vec) // fallout.go
	}
	for i := range w.falls {
		w.falls[i].hashInto(u64, vec) // rocketfall.go
	}
	return h.Sum64()
}
