package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Moon expansion (T16). The AI plays its home body as before; every other
// body it knows (AddTerrain; Driver passes them all) is an outpost with its
// own terrain, structures and reservations, so decisions stay per body.
// Once the AI has a launcher and an established economy (orbitReady), the
// launcher builds an orbital lander (the CanTransfer unit); the AI sends it
// with CmdTransfer to a land cell next to the best metal spot on the first
// other body where it has no builder yet. It lands as a fabricator, which
// builds extractors on that body's metal spots and one turret. One lander at
// a time, and at most maxLanders to each body.

// outpost is the AI's view of another body.
type outpost struct {
	td       protocol.TerrainData
	loc      *geo.Locator
	reserved []reservation       // the outpost's build sites ordered lately
	walkFrom int32               // cell walk was computed from (-1: none yet)
	walk     []float64           // land walk from walkFrom (see landDistances)
	sent     []protocol.EntityID // landers sent here, by ID
	army     sortie              // the AI's army here (gates.go)
	doom     doom                // breaking the planet apart (breaker.go)
	closed   bool                // it moves, or is about to be hit: nobody goes there (ram.go)
	partyAt  uint64              // when the last landing party was sent (planets.go)
	beaches  []mathx.Vec3        // and where they all came down
	raiders  []soldier           // the AI's laser satellites here (skyraid.go)
	raidOn   protocol.EntityID   // the commander they shoot at
	raidAt   uint64              // when the last ones were sent
	paths    *walkMap            // the body as a graph for walking (walk.go)

	// Rebuilt by observe on every Think.
	structs    []structure          // all structures on the body, any owner, by ID
	builders   []protocol.UnitState // the AI's idle finished builders here
	fabs       int                  // the AI's builders here (any state)
	extractors int                  // the AI's extractors here (finished or not)
	turrets    int                  // the AI's armed structures here
	anchor     mathx.Vec3           // sum of the AI's extractor directions here
}

// AddTerrain tells the AI about another body (its own body and duplicates
// are ignored). Driver calls it for every body the sim has.
func (p *Player) AddTerrain(td protocol.TerrainData) {
	if td.Body == 0 || td.Body == p.td.Body || len(td.Cells) == 0 {
		return
	}
	i, found := slices.BinarySearchFunc(p.others, td.Body, func(o outpost, b protocol.BodyID) int { return int(o.td.Body) - int(b) })
	if found {
		return
	}
	p.rams = p.rams || td.Engines > 0 || p.td.Engines > 0
	p.others = slices.Insert(p.others, i, outpost{td: td, loc: locatorOf(&td), walkFrom: -1})
}

// reset clears what observe rebuilds and drops expired reservations.
func (o *outpost) reset(tick uint64) {
	o.structs, o.builders, o.raiders = o.structs[:0], o.builders[:0], o.raiders[:0]
	o.fabs, o.extractors, o.turrets, o.anchor = 0, 0, 0, mathx.Vec3{}
	o.army.old, o.army.troops = o.army.troops, o.army.old[:0]
	o.army.foes = o.army.foes[:0]
	o.doom = doom{crewAt: o.doom.crewAt, push: o.doom.push[:0], had: o.doom.own, lostAt: o.doom.lostAt}
	o.reserved = slices.DeleteFunc(o.reserved, func(r reservation) bool { return r.until <= tick })
}

// outpost returns the AI's view of body b, or nil.
func (p *Player) outpost(b protocol.BodyID) *outpost {
	for i := range p.others {
		if p.others[i].td.Body == b {
			return &p.others[i]
		}
	}
	return nil
}

// observeOther records unit u, which is not on the AI's body: the AI's
// landers in transit (Body 0), and structures and the AI's builders on the
// bodies it knows. Nothing here is a contact, soldier or home structure.
func (p *Player) observeOther(u *protocol.UnitState, d *defs.Def) {
	if u.Body == 0 {
		if u.Owner == p.id && isLander(d) {
			p.landers++
		}
		return
	}
	o := p.outpost(u.Body)
	if o == nil {
		return
	}
	if d.Kind == protocol.DefStructure {
		o.structs = append(o.structs, structure{u.ID, u.Def, u.Owner, u.Pos.Norm(), d.Radius, u.Built})
	}
	o.observeTroop(u, d, u.Owner == p.id, p.foe(u.Owner))
	p.noteDoom(o, u, d)
	if u.Owner != p.id {
		return
	}
	switch {
	case isStrike(u.Def) && u.Built >= 1:
		o.raiders = append(o.raiders, soldier{id: u.ID, def: u.Def, layer: u.Layer, pos: u.Pos, orders: u.Orders})
	case d.Kind == protocol.DefStructure:
		if d.NeedsMetalSpot {
			o.extractors++
			o.anchor = o.anchor.Add(u.Pos.Norm())
		}
		if d.Weapon.Range > 0 {
			o.turrets++
		}
	case len(d.Builds) > 0:
		o.fabs++
		if u.Built >= 1 && u.Orders == 0 {
			o.builders = append(o.builders, *u)
		}
	case isLander(d):
		p.landers++ // a lander waiting in another body's orbit
	}
}

// observeOtherGhost records a remembered enemy structure on another body: the
// AI sees nothing there once its builder is gone, and must not send the next
// one to the turret that killed it.
func (p *Player) observeOtherGhost(g protocol.GhostState) {
	if o, d := p.outpost(g.Body), defs.Get(g.Def); o != nil && d != nil && !station(d) {
		o.structs = append(o.structs, structure{g.ID, g.Def, g.Owner, g.Pos.Norm(), d.Radius, g.Built})
	}
}

// landSpots is how many of o's metal spots are on land.
func (o *outpost) landSpots() int {
	n := 0
	for _, s := range o.td.MetalSpots {
		if !o.td.Water[s] {
			n++
		}
	}
	return n
}

// target returns the body to expand to next: the first other body with a land
// metal spot left where the AI has no builder, that it didn't lose maxLanders
// landers on and that has a landing site away from the enemy, or nil. Bodies are sorted by ID, so the moon comes
// first and the far ones after it (MP-1).
func (p *Player) target() *outpost {
	if o := p.stepping(); o != nil {
		return o
	}
	alone := p.alone()
	for i := range p.others {
		if o := &p.others[i]; p.settles(o) && !(alone && p.ruled(o)) { // there it takes more than one (planets.go)
			return o
		}
	}
	return nil
}

// settles reports whether the AI wants an outpost on o, and has none.
func (p *Player) settles(o *outpost) bool {
	if o.closed || o.fabs > 0 || len(o.sent) >= p.landersFor() || o.extractors >= o.landSpots() {
		return false
	}
	_, ok := p.landingSite(o)
	return ok
}

// wantLander reports whether the launcher should build a lander: there is a
// body to expand to, the economy is established, and no lander is queued or
// out.
func (p *Player) wantLander() bool {
	if p.landers < partySize && p.invades() != nil {
		return true
	}
	return p.landers == 0 && p.orbitReady() && p.tick >= p.expandedAt+p.skill.expandEvery && p.target() != nil
}

// expand sends idle landers to the expansion body and gives the AI's idle
// builders on other bodies something to build there.
func (p *Player) expand(cmds []protocol.Command) []protocol.Command {
	cmds, invade := p.party(cmds)
	if len(p.idleLanders) > 0 && !invade {
		o := p.target()
		for i := 0; o == nil && i < len(p.others); i++ { // none needs one: better there than idle
			if _, ok := p.landingSite(&p.others[i]); ok && !p.others[i].closed {
				o = &p.others[i]
			}
		}
		if o != nil {
			cmds = p.sendLanders(cmds, o)
		}
	}
	for i := range p.others {
		o := &p.others[i]
		if o.closed {
			continue
		}
		if out, ok := p.beach(cmds, o); ok {
			cmds = out
			continue
		}
		for _, b := range o.builders {
			if cmd, ok := p.finishGate(&b, o.td.Body, &o.reserved); ok {
				cmds = append(cmds, cmd)
				continue
			}
			if cmd, ok := p.breakerJob(o, &b); ok {
				cmds = append(cmds, cmd)
				continue
			}
			var def protocol.DefID
			var dir mathx.Vec3
			ok := false
			if buildsGates(b.Def) && p.wantGate(o) {
				def = defs.Teleporter
				dir, ok = p.gateSite(o, b.Pos.Norm())
			}
			if !ok {
				def, dir, ok = p.outpostBuild(o, b.Pos.Norm())
			}
			if !ok {
				continue
			}
			o.reserved = append(o.reserved, reservation{def, dir, p.tick + reserveTicks})
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdBuild,
				Units: []protocol.EntityID{b.ID}, Body: o.td.Body, Pos: dir, Def: def})
		}
	}
	return cmds
}

// sendLanders sends the idle landers to o.
func (p *Player) sendLanders(cmds []protocol.Command, o *outpost) []protocol.Command {
	site, ok := p.landingSite(o)
	if !ok {
		return cmds
	}
	if p.skill.expandEvery > 0 {
		p.expandedAt, p.expandedTo = p.tick, mathx.Vec3{}
	}
	for _, id := range p.idleLanders {
		if i, found := slices.BinarySearch(o.sent, id); !found {
			o.sent = slices.Insert(o.sent, i, id)
		}
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdTransfer,
		Units: slices.Clone(p.idleLanders), Body: o.td.Body, Pos: site.Scale(o.td.Radius)})
}

// guarded reports whether an enemy structure (seen or remembered) stands
// within outpostGuard of dir on o; armed counts only those that can shoot.
func (p *Player) guarded(o *outpost, dir mathx.Vec3, armed bool) bool {
	return slices.ContainsFunc(o.structs, func(s structure) bool {
		return p.foe(s.owner) && (!armed || defs.Get(s.def).Weapon.Range > 0) &&
			float64(s.dir.AngleTo(dir)*o.td.Radius) <= outpostGuard
	})
}

// landingSite picks where a lander lands on o: the land metal spot with the
// most other land metal spots within outpostCluster (ties go to the lower
// cell index), skipping spots with an enemy structure (seen or remembered) within outpostGuard;
// then the lowest-index land neighbor of that spot that isn't a metal spot
// (so the fabricator doesn't stand on its first build site), or the spot.
func (p *Player) landingSite(o *outpost) (mathx.Vec3, bool) {
	best, bestN := int32(-1), -1
	far := !p.ruled(o) || slices.ContainsFunc(o.td.MetalSpots, func(s int32) bool {
		return !o.td.Water[s] && p.kingClear(o, o.td.Cells[s]) >= beachClear && !p.guarded(o, o.td.Cells[s], false)
	})
	for _, s := range o.td.MetalSpots { // ascending cell index
		dir := o.td.Cells[s]
		if o.td.Water[s] {
			continue
		}
		if p.guarded(o, dir, false) || far && p.kingClear(o, dir) < beachClear {
			continue
		}
		n := 0
		for _, t := range o.td.MetalSpots {
			if t != s && !o.td.Water[t] && float64(o.td.Cells[t].AngleTo(dir)*o.td.Radius) <= outpostCluster {
				n++
			}
		}
		if len(o.sent) >= maxLanders || !far { // they fell where the metal is: as far from the enemy as it gets
			n = int(p.clear(o, dir))
		}
		if n > bestN {
			best, bestN = s, n
		}
	}
	if best < 0 {
		return mathx.Vec3{}, false
	}
	land := best
	nbs := slices.Clone(o.td.Neighbors[best])
	slices.Sort(nbs)
	for _, nb := range nbs {
		if _, spot := slices.BinarySearch(o.td.MetalSpots, nb); !o.td.Water[nb] && !spot {
			land = nb
			break
		}
	}
	return o.td.Cells[land], true
}

// outpostBuild picks what an idle builder at from builds on o: extractors
// on free metal spots within outpostWalk (nearest first), with one turret
// near the outpost's extractors once it has outpostTurretAt of them, then the
// spots farther off. It keeps away from enemy turrets.
func (p *Player) outpostBuild(o *outpost, from mathx.Vec3) (protocol.DefID, mathx.Vec3, bool) {
	v := p.view(o, from)
	v.td.MetalSpots = nil // without those an enemy turret would kill the builder at
	for _, s := range o.td.MetalSpots {
		if !p.guarded(o, o.td.Cells[s], true) {
			v.td.MetalSpots = append(v.td.MetalSpots, s)
		}
	}
	if o.extractors < outpostTurretAt || o.turrets >= outpostTurrets {
		if dir, ok := v.spotSite(from, math.Inf(1), outpostWalk); ok {
			return defs.MetalExtractor, dir, true
		}
	}
	turretOrdered := slices.ContainsFunc(o.reserved, func(r reservation) bool { return r.def == defs.DefenseTurret })
	if o.turrets < outpostTurrets && o.extractors > 0 && !turretOrdered {
		v.near = v.cellsNear(o.anchor.Norm(), outpostTurretNear)
		if dir, ok := v.baseSite(defs.DefenseTurret); ok {
			return defs.DefenseTurret, dir, true
		}
	}
	for _, walk := range []float64{outpostWalk, math.MaxFloat64} {
		if dir, ok := v.spotSite(from, math.Inf(1), walk); ok {
			return defs.MetalExtractor, dir, true
		}
	}
	return "", mathx.Vec3{}, false
}

// landDistances is Player.landDistances for o.
func (o *outpost) landDistances(start int32) []float64 {
	if o.paths == nil {
		o.paths = newWalkMap(&o.td)
	}
	return o.paths.from(start)
}

// view returns a Player that sees body o as its own, for reusing the home
// body's site choice (spotSite, baseSite, canPlace) on an outpost: o's
// terrain, structures and reservations, with walking distances from the
// cell at from. It shares o's slices; only read from it.
func (p *Player) view(o *outpost, from mathx.Vec3) *Player {
	v := &Player{id: p.id, td: o.td, loc: o.loc, tick: p.tick, structs: o.structs, reserved: o.reserved}
	if start := o.loc.Nearest(from); start != o.walkFrom {
		o.walkFrom = start
		o.walk = o.landDistances(start)
	}
	v.walk = o.walk
	return v
}
