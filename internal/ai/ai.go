// Package ai is a simple computer opponent. It plays like a human client:
// it reads protocol.Snapshots and sends protocol.Commands. It never touches
// sim state, so the same AI works locally, on a server, or over the network.
//
// Behavior (CLAUDE.md "simple AI"): builders put up extractors, energy and
// factories around the base; factories make a couple of fabricators, then
// alternate light and heavy combat units; when enough combat units are idle,
// they attack-move at the enemy commander in a wave. Waves re-aim every few
// seconds as the commander moves, and units near it attack it directly.
// Enemy units near the base or its structures draw the units at home out to
// fight them. The commander stays home building.
//
// Determinism: decisions depend only on the snapshots it is given and its own
// state. It uses no randomness, iterates slices in ID order, and never ranges
// over a map.
package ai

import (
	"cmp"
	"container/heap"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Tuning. Distances are world units (planet radius ~500).
const (
	ThinkEvery = 20 // ticks between decisions (1 s at 20 Hz)

	baseRadius   = 300.0 // structures (other than extractors) go within this of the base
	spotRadius   = 900.0 // extractors go on spots within this walk of the base
	openingReach = 150.0 // opening extractors: only spots this close to the builder
	maxTurrets   = 2
	spacing      = 6.0 // extra gap the AI leaves between its own structures
	reserveTicks = 60 * 20
	firstWave    = 6
	waveStep     = 2
	maxWave      = 16
	wantFabs     = 2 // fabricators per AI (the commander builds too)
	maxFactories = 6
	minFactories = 2 // built unconditionally; more only while metal piles up

	// assistDist mirrors the sim's: an order this close to an unfinished
	// structure of the same def and owner joins it rather than overlapping.
	assistDist = 1.0

	// Army.
	commanderLeash = 250.0   // once a fabricator is out, the commander builds only within this walk of the base
	reaimEvery     = 5 * 20  // ticks between wave re-aims (5 s)
	reaimDist      = 60.0    // re-issue an order when its target moved this far
	focusDist      = 200.0   // wave units this close to the enemy commander attack it directly
	defendRadius   = 300.0   // enemy units this close to the base are a threat
	guardRadius    = 120.0   // ... or this close to one of the AI's structures
	waveWait       = 90 * 20 // launch a smaller wave after waiting this long (ticks)
)

// role is what a combat unit is doing for the AI.
type role uint8

const (
	roleHome   role = iota // at home, waiting for the next wave
	roleWave               // in an attack wave
	roleDefend             // answering a threat near the base
)

// soldier is one of the AI's finished combat units. Role and aim persist
// across Thinks; position and orders come from the latest snapshot.
type soldier struct {
	id     protocol.EntityID
	pos    mathx.Vec3
	orders int
	role   role
	aim    mathx.Vec3        // where its last AI order sent it (planet-local)
	aimID  protocol.EntityID // target of its last CmdAttack, if any
}

// order records an order the AI is about to send. orders is set to 1 so the
// rest of this Think sees the unit as busy (the snapshot shows it next time).
func (s *soldier) order(r role, aim mathx.Vec3, aimID protocol.EntityID) {
	s.role, s.aim, s.aimID, s.orders = r, aim, aimID, 1
}

// contact is an enemy unit or structure on the AI's body.
type contact struct {
	id        protocol.EntityID
	pos       mathx.Vec3
	structure bool
}

// Player is one AI-controlled player.
type Player struct {
	id  protocol.PlayerID
	td  protocol.TerrainData
	loc *geo.Locator

	started bool
	base    mathx.Vec3 // direction of the commander at the first observation
	near    []int32    // cells within baseRadius of base, sorted by distance (then index)
	walk    []float64  // per cell: land path length from the base (+Inf if water or unreachable)

	reserved  []reservation // sites ordered but maybe not started yet
	waves     int
	produced  int       // combat units queued so far (alternates light/heavy)
	army      []soldier // finished combat units, by ID (merged by observe)
	lastReaim uint64    // tick of the last wave re-aim
	lastWave  uint64    // tick the last wave launched (or the first observation)

	// Rebuilt by observe on every Think.
	tick        uint64
	alive       bool
	structs     []structure // all structures on the AI's body, any owner, by ID
	builders    []protocol.UnitState
	commander   protocol.EntityID
	factories   []protocol.UnitState
	fabs        int // finished + queued fabricators
	fabsReady   int // finished fabricators
	mine        map[protocol.DefID]int
	enemies     []contact // enemy units and structures on the AI's body, by ID
	enemyCmdr   contact
	haveEnemy   bool
	metal, enrg protocol.Resource
}

type reservation struct {
	def   protocol.DefID
	dir   mathx.Vec3
	until uint64
}

type structure struct {
	def    protocol.DefID
	owner  protocol.PlayerID
	dir    mathx.Vec3
	radius float64
	built  float64
}

// New returns an AI for player id on the body described by td.
func New(id protocol.PlayerID, td protocol.TerrainData) *Player {
	return &Player{
		id:   id,
		td:   td,
		loc:  geo.NewLocator(td.Cells, td.Neighbors, td.Triangles),
		mine: map[protocol.DefID]int{},
	}
}

// ID returns the player this AI controls.
func (p *Player) ID() protocol.PlayerID { return p.id }

// Think returns this player's commands for the given snapshot. Call it every
// ThinkEvery ticks (Driver does this).
func (p *Player) Think(s protocol.Snapshot) []protocol.Command {
	p.observe(s)
	if !p.alive {
		return nil
	}
	var cmds []protocol.Command
	cmds = p.build(cmds)
	cmds = p.produce(cmds)
	cmds = p.attack(cmds)
	return cmds
}

// observe rebuilds the AI's view of the world from s.
func (p *Player) observe(s protocol.Snapshot) {
	p.tick = s.Tick
	p.alive = false
	p.structs = p.structs[:0]
	p.builders = p.builders[:0]
	p.factories = p.factories[:0]
	p.enemies = p.enemies[:0]
	p.fabs = 0
	p.fabsReady = 0
	clear(p.mine)
	p.haveEnemy = false
	for _, pl := range s.Players {
		if pl.ID == p.id {
			p.alive = pl.Alive
			p.metal, p.enrg = pl.Metal, pl.Energy
		}
	}
	old := p.army
	p.army = make([]soldier, 0, len(old)+4)
	var commander *protocol.UnitState
	for i := range s.Units { // sorted by ID
		u := &s.Units[i]
		d := defs.Get(u.Def)
		if d == nil || u.Body != p.td.Body {
			continue
		}
		if d.Kind == protocol.DefStructure {
			p.structs = append(p.structs, structure{u.Def, u.Owner, u.Pos.Norm(), d.Radius, u.Built})
		}
		if u.Owner != p.id {
			if u.Owner != 0 {
				c := contact{u.ID, u.Pos, d.Kind == protocol.DefStructure}
				p.enemies = append(p.enemies, c)
				if u.Def == defs.Commander && !p.haveEnemy {
					p.enemyCmdr, p.haveEnemy = c, true
				}
			}
			continue
		}
		p.mine[u.Def]++
		switch {
		case u.Def == defs.Commander:
			commander = u
			if u.Built >= 1 && u.Orders == 0 {
				p.builders = append(p.builders, *u)
			}
		case d.Kind == protocol.DefStructure:
			if len(d.Builds) > 0 && u.Built >= 1 {
				p.factories = append(p.factories, *u)
				for _, q := range u.Queue {
					if qd := defs.Get(q); qd != nil && len(qd.Builds) > 0 {
						p.fabs++
					}
				}
			}
		case len(d.Builds) > 0: // fabricator
			p.fabs++
			if u.Built >= 1 {
				p.fabsReady++
			}
			if u.Built >= 1 && u.Orders == 0 {
				p.builders = append(p.builders, *u)
			}
		case d.Weapon.Range > 0 && d.Speed > 0:
			if u.Built >= 1 {
				s := soldier{id: u.ID, pos: u.Pos, orders: u.Orders}
				// Both lists are sorted by ID: carry role and aim over.
				for len(old) > 0 && old[0].id < u.ID {
					old = old[1:]
				}
				if len(old) > 0 && old[0].id == u.ID {
					s.role, s.aim, s.aimID = old[0].role, old[0].aim, old[0].aimID
				}
				p.army = append(p.army, s)
			}
		}
	}
	if commander == nil {
		p.alive = false
		return
	}
	p.commander = commander.ID
	if !p.started {
		p.started = true
		p.base = commander.Pos.Norm()
		p.near = p.cellsNear(p.base, baseRadius)
		p.walk = p.landDistances(p.loc.Nearest(p.base))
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
		if d := c.AngleTo(dir) * p.td.Radius; d <= r {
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
// land cells (Dijkstra along the cell graph, edge length = arc between cell
// centers). Water and unreachable cells get +Inf. The heap breaks distance
// ties by cell index, so the result is deterministic.
func (p *Player) landDistances(start int32) []float64 {
	dist := make([]float64, len(p.td.Cells))
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	if p.td.Water[start] {
		return dist
	}
	dist[start] = 0
	h := &cellHeap{{start, 0}}
	for h.Len() > 0 {
		cur := heap.Pop(h).(cellDist)
		if cur.d > dist[cur.c] {
			continue // stale entry
		}
		for _, n := range p.td.Neighbors[cur.c] {
			if p.td.Water[n] {
				continue
			}
			if d := cur.d + p.td.Cells[cur.c].AngleTo(p.td.Cells[n])*p.td.Radius; d < dist[n] {
				dist[n] = d
				heap.Push(h, cellDist{n, d})
			}
		}
	}
	return dist
}

type cellDist struct {
	c int32
	d float64
}

// cellHeap is a min-heap of cellDist by distance, then cell index.
type cellHeap []cellDist

func (h cellHeap) Len() int { return len(h) }
func (h cellHeap) Less(i, j int) bool {
	return h[i].d < h[j].d || h[i].d == h[j].d && h[i].c < h[j].c
}
func (h cellHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *cellHeap) Push(x any)   { *h = append(*h, x.(cellDist)) }
func (h *cellHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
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
	for _, b := range p.builders {
		leash := spotRadius
		if b.ID == p.commander && p.fabsReady > 0 {
			leash = commanderLeash // fabricators take the far spots; the commander stays home
		}
		def, dir, ok := p.nextBuild(b.Pos.Norm(), leash)
		if !ok {
			continue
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
// when it runs short, farther extractors, a second factory, a few turrets.
// Extractors must be within leash of the base.
func (p *Player) nextBuild(from mathx.Vec3, leash float64) (protocol.DefID, mathx.Vec3, bool) {
	extractors := p.count(defs.MetalExtractor)
	factories := p.count(defs.BotFactory) + p.count(defs.VehicleFactory)
	floating := p.metal.Stored > 0.5*p.metal.Capacity
	energyTight := p.enrg.Demand > 0.9*p.enrg.Income && p.enrg.Stored < 0.3*p.enrg.Capacity
	plan := []struct {
		def   protocol.DefID
		when  bool
		reach float64 // extractors: max distance from the builder
	}{
		{defs.MetalExtractor, extractors < 2, openingReach},
		{defs.EnergyPlant, p.count(defs.EnergyPlant) < 1, 0},
		{defs.BotFactory, factories < 1, 0},
		{defs.EnergyPlant, energyTight, 0},
		{defs.MetalExtractor, true, spotRadius},
		{defs.VehicleFactory, factories < minFactories || factories < maxFactories && floating, 0},
		{defs.DefenseTurret, p.count(defs.DefenseTurret) < maxTurrets, 0},
	}
	for _, step := range plan {
		if !step.when {
			continue
		}
		var dir mathx.Vec3
		var ok bool
		if step.def == defs.MetalExtractor {
			dir, ok = p.spotSite(from, step.reach, leash)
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
		if d := dir.AngleTo(from); bestD < 0 || d < bestD {
			best, bestD = dir, d
		}
	}
	return best, bestD >= 0
}

// baseSite returns the valid cell nearest the base for def, leaving spacing
// around the AI's structures and never covering a metal spot.
func (p *Player) baseSite(def protocol.DefID) (mathx.Vec3, bool) {
	d := defs.Get(def)
	for _, c := range p.near {
		dir := p.td.Cells[c]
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
		if crowded {
			continue
		}
		if site, ok := p.canPlace(def, dir); ok {
			return site, true
		}
	}
	return mathx.Vec3{}, false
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

// canPlace mirrors sim.World.CanPlace using only the snapshot and terrain:
// the right surface (naval layer on water), extractors on a metal spot
// (snapped to its center), and no overlap with any structure except an
// unfinished one of the same def and owner at the same spot. It returns the
// snapped direction. TestPlacementMirrorsSim keeps the two in agreement.
func (p *Player) canPlace(def protocol.DefID, dir mathx.Vec3) (mathx.Vec3, bool) {
	d := defs.Get(def)
	if d == nil || d.Kind != protocol.DefStructure {
		return dir, false
	}
	dir = dir.Norm()
	if dir == (mathx.Vec3{}) {
		return dir, false
	}
	cell := p.loc.Nearest(dir)
	if d.NeedsMetalSpot {
		if _, found := slices.BinarySearch(p.td.MetalSpots, cell); !found {
			return dir, false
		}
		dir = p.td.Cells[cell]
	}
	if p.td.Water[cell] != (d.Layer == protocol.LayerNaval) {
		return dir, false
	}
	assisted := false
	for _, s := range p.structs {
		dist := s.dir.AngleTo(dir) * p.td.Radius
		if dist >= s.radius+d.Radius {
			continue
		}
		if !assisted && s.owner == p.id && s.def == def && s.built < 1 && dist <= assistDist {
			assisted = true
			continue
		}
		return dir, false
	}
	return dir, true
}

// produce keeps every finished factory busy with one item at a time.
func (p *Player) produce(cmds []protocol.Command) []protocol.Command {
	for _, f := range p.factories {
		if len(f.Queue) > 0 {
			continue
		}
		fd := defs.Get(f.Def)
		var fab protocol.DefID
		var combat []protocol.DefID
		for _, id := range fd.Builds {
			if d := defs.Get(id); d != nil && len(d.Builds) > 0 {
				fab = id
			} else {
				combat = append(combat, id)
			}
		}
		var item protocol.DefID
		switch {
		// One fabricator first, the second after a few combat units.
		case fab != "" && p.fabs < min(wantFabs, 1+p.produced/4):
			item = fab
			p.fabs++
		case len(combat) > 0:
			item = combat[p.produced%len(combat)]
			p.produced++
		default:
			continue
		}
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdQueueUnit,
			Units: []protocol.EntityID{f.ID}, Def: item, Count: 1, Append: true})
	}
	return cmds
}

// attack runs the army: defense first, then launching and re-aiming waves.
func (p *Player) attack(cmds []protocol.Command) []protocol.Command {
	cmds = p.defend(cmds)
	cmds = p.launchWave(cmds)
	return p.reaim(cmds)
}

// dist is the straight-line distance between two planet-local positions.
func dist(a, b mathx.Vec3) float64 { return a.Sub(b).Len() }

// threat returns the enemy mobile unit closest to the base among those within
// defendRadius of the base or guardRadius of one of the AI's structures.
func (p *Player) threat() (contact, bool) {
	base := p.base.Scale(p.td.Radius)
	var best contact
	bestD := -1.0
	for _, e := range p.enemies { // by ID: ties go to the lower ID
		if e.structure {
			continue
		}
		d := dist(e.pos, base)
		near := d <= defendRadius
		for i := 0; !near && i < len(p.structs); i++ {
			s := p.structs[i]
			near = s.owner == p.id && e.pos.Norm().AngleTo(s.dir)*p.td.Radius <= guardRadius
		}
		if near && (bestD < 0 || d < bestD) {
			best, bestD = e, d
		}
	}
	return best, bestD >= 0
}

// defend sends home and defending units at the closest threat to the base,
// re-ordering only units that are idle or were sent somewhere else. When no
// threat is left, defenders go back to waiting for the next wave.
func (p *Player) defend(cmds []protocol.Command) []protocol.Command {
	t, ok := p.threat()
	var ids []protocol.EntityID
	for i := range p.army {
		s := &p.army[i]
		if s.role == roleWave {
			continue
		}
		if !ok {
			s.role = roleHome
			continue
		}
		if s.role == roleDefend && s.orders > 0 && dist(s.aim, t.pos) <= reaimDist {
			continue
		}
		s.order(roleDefend, t.pos, 0)
		ids = append(ids, s.id)
	}
	if len(ids) == 0 {
		return cmds
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
		Units: ids, Body: p.td.Body, Pos: t.pos})
}

// waveTarget is what waves attack: the enemy commander, or else the enemy
// structure closest to the base. ok is false when there is nothing to attack.
func (p *Player) waveTarget() (contact, bool) {
	if p.haveEnemy {
		return p.enemyCmdr, true
	}
	base := p.base.Scale(p.td.Radius)
	var best contact
	bestD := -1.0
	for _, e := range p.enemies {
		if d := dist(e.pos, base); e.structure && (bestD < 0 || d < bestD) {
			best, bestD = e, d
		}
	}
	return best, bestD >= 0
}

// launchWave sends the idle home units out once there are enough of them, or
// after waveWait with at least half a wave.
func (p *Player) launchWave(cmds []protocol.Command) []protocol.Command {
	t, ok := p.waveTarget()
	if !ok {
		return cmds
	}
	var ids []protocol.EntityID
	for _, s := range p.army {
		if s.role == roleHome && s.orders == 0 {
			ids = append(ids, s.id)
		}
	}
	want := min(firstWave+waveStep*p.waves, maxWave)
	if len(ids) < want && (p.tick < p.lastWave+waveWait || len(ids) < (want+1)/2) {
		return cmds
	}
	p.waves++
	p.lastWave = p.tick
	for i := range p.army {
		if s := &p.army[i]; slices.Contains(ids, s.id) {
			s.order(roleWave, t.pos, 0)
		}
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
		Units: ids, Body: p.td.Body, Pos: t.pos})
}

// reaim, every reaimEvery ticks, points wave units at the current target:
// those close to the enemy commander attack it directly; the others
// attack-move toward it if they are idle or their order went somewhere that
// is now more than reaimDist off. Units already on course get no command.
func (p *Player) reaim(cmds []protocol.Command) []protocol.Command {
	if p.tick < p.lastReaim+reaimEvery {
		return cmds
	}
	t, ok := p.waveTarget()
	if !ok {
		return cmds
	}
	p.lastReaim = p.tick
	var move, focus []protocol.EntityID
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleWave {
			continue
		}
		if p.haveEnemy && dist(s.pos, t.pos) <= focusDist {
			if s.orders == 0 || s.aimID != t.id {
				s.order(roleWave, t.pos, t.id)
				focus = append(focus, s.id)
			}
			continue
		}
		if s.orders > 0 && s.aimID != 0 && s.aimID == t.id {
			continue // already chasing the target
		}
		if s.orders == 0 || s.aimID != 0 || dist(s.aim, t.pos) > reaimDist {
			s.order(roleWave, t.pos, 0)
			move = append(move, s.id)
		}
	}
	if len(move) > 0 {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
			Units: move, Body: p.td.Body, Pos: t.pos})
	}
	if len(focus) > 0 {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack,
			Units: focus, Target: t.id})
	}
	return cmds
}

// Sim is what Driver needs from a simulation (the client's Sim interface).
type Sim interface {
	Step(cmds []protocol.Command)
	Snapshot() protocol.Snapshot
}

// Driver wraps a Sim and adds the AI players' commands to each Step. It
// satisfies the same interface, so the client (or simbench) uses it in place
// of the world. The AIs think every ThinkEvery ticks, on a shared snapshot.
type Driver struct {
	sim  Sim
	ais  []*Player
	tick uint64
	buf  []protocol.Command
	last []protocol.Command // commands sent on the most recent Step (tests)
}

// NewDriver returns a Driver for s with the given AI players.
func NewDriver(s Sim, ais ...*Player) *Driver { return &Driver{sim: s, ais: ais} }

// Step sends cmds plus any AI commands to the sim.
func (d *Driver) Step(cmds []protocol.Command) {
	d.buf = append(d.buf[:0], cmds...)
	if len(d.ais) > 0 && d.tick%ThinkEvery == 0 {
		snap := d.sim.Snapshot()
		for _, p := range d.ais {
			d.buf = append(d.buf, p.Think(snap)...)
		}
	}
	d.last = d.buf
	d.sim.Step(d.buf)
	d.tick++
}

// Snapshot returns the wrapped sim's snapshot.
func (d *Driver) Snapshot() protocol.Snapshot { return d.sim.Snapshot() }
