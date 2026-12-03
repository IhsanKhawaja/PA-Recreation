// Package ai is a simple computer opponent. It plays like a human client:
// it reads protocol.Snapshots and sends protocol.Commands. It never touches
// sim state, so the same AI works locally, on a server, or over the network.
//
// Behavior (CLAUDE.md "simple AI"): builders put up extractors, energy and
// factories around the base; factories make a couple of fabricators, then
// alternate light and heavy combat units; when enough combat units are idle,
// they attack-move at the enemy commander in a wave.
//
// Determinism: decisions depend only on the snapshots it is given and its own
// state. It uses no randomness, iterates slices in ID order, and never ranges
// over a map.
package ai

import (
	"cmp"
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
	spotRadius   = 600.0 // extractors go on spots within this of the base
	openingReach = 150.0 // opening extractors: only spots this close to the builder
	maxTurrets   = 2
	spacing      = 6.0 // extra gap the AI leaves between its own structures
	reserveTicks = 60 * 20
	firstWave    = 6
	waveStep     = 2
	maxWave      = 12
	wantFabs     = 2 // fabricators per AI (the commander builds too)
	maxFactories = 2

	// assistDist mirrors the sim's: an order this close to an unfinished
	// structure of the same def and owner joins it rather than overlapping.
	assistDist = 1.0
)

// Player is one AI-controlled player.
type Player struct {
	id  protocol.PlayerID
	td  protocol.TerrainData
	loc *geo.Locator

	started bool
	base    mathx.Vec3 // direction of the commander at the first observation
	near    []int32    // cells within baseRadius of base, sorted by distance (then index)

	reserved []reservation // sites ordered but maybe not started yet
	waves    int
	produced int // combat units queued so far (alternates light/heavy)

	// Rebuilt by observe on every Think.
	tick        uint64
	alive       bool
	structs     []structure // all structures on the AI's body, any owner, by ID
	builders    []protocol.UnitState
	factories   []protocol.UnitState
	idleArmy    []protocol.EntityID
	fabs        int // finished + queued fabricators
	mine        map[protocol.DefID]int
	enemy       mathx.Vec3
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
	p.idleArmy = p.idleArmy[:0]
	p.fabs = 0
	clear(p.mine)
	p.haveEnemy = false
	for _, pl := range s.Players {
		if pl.ID == p.id {
			p.alive = pl.Alive
			p.metal, p.enrg = pl.Metal, pl.Energy
		}
	}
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
		if u.Def == defs.Commander && u.Owner != p.id && !p.haveEnemy {
			p.enemy, p.haveEnemy = u.Pos.Norm(), true
		}
		if u.Owner != p.id {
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
			if u.Built >= 1 && u.Orders == 0 {
				p.builders = append(p.builders, *u)
			}
		case d.Weapon.Range > 0 && d.Speed > 0:
			if u.Built >= 1 && u.Orders == 0 {
				p.idleArmy = append(p.idleArmy, u.ID)
			}
		}
	}
	if commander == nil {
		p.alive = false
		return
	}
	if !p.started {
		p.started = true
		p.base = commander.Pos.Norm()
		p.near = p.cellsNear(p.base, baseRadius)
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
		def, dir, ok := p.nextBuild(b.Pos.Norm())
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
func (p *Player) nextBuild(from mathx.Vec3) (protocol.DefID, mathx.Vec3, bool) {
	extractors := p.count(defs.MetalExtractor)
	factories := p.count(defs.BotFactory) + p.count(defs.VehicleFactory)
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
		{defs.VehicleFactory, factories < maxFactories, 0},
		{defs.DefenseTurret, p.count(defs.DefenseTurret) < maxTurrets, 0},
	}
	for _, step := range plan {
		if !step.when {
			continue
		}
		var dir mathx.Vec3
		var ok bool
		if step.def == defs.MetalExtractor {
			dir, ok = p.spotSite(from, step.reach)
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
// and within spotRadius of the base.
func (p *Player) spotSite(from mathx.Vec3, reach float64) (mathx.Vec3, bool) {
	best, bestD := mathx.Vec3{}, -1.0
	for _, s := range p.td.MetalSpots { // ascending cell index: ties go to the lower index
		dir := p.td.Cells[s]
		if dir.AngleTo(p.base)*p.td.Radius > spotRadius || dir.AngleTo(from)*p.td.Radius > reach {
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

// attack sends idle combat units at the enemy commander once a wave is ready.
func (p *Player) attack(cmds []protocol.Command) []protocol.Command {
	wave := min(firstWave+waveStep*p.waves, maxWave)
	if !p.haveEnemy || len(p.idleArmy) < wave {
		return cmds
	}
	p.waves++
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove,
		Units: slices.Clone(p.idleArmy), Body: p.td.Body, Pos: p.enemy.Scale(p.td.Radius)})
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
