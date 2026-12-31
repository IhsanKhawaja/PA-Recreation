package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Enemies on separate land. Everybody starts where the others can walk to, but a commander can
// be taken to an island, or up on a plateau, and used to be safe there from every army. Now the AI
//
//   - has its scouts look at such places too once it has lost him;
//   - puts Artillery Turrets on the nearest shore that reaches him (shoreGun);
//   - sends a flying fabricator over, if there is a place out of his towers' reach, which puts up
//     a teleporter, and marches the waves through it (ferry).
//
// Until then its waves take down what he has left on this side.
const (
	shoreGuns    = 5       // Artillery Turrets that reach him
	shoreIncome  = 25.0    // metal per second to spend before the first
	landIncome   = 40.0    // ... and before a teleporter over there
	landFlyers   = 2       // flying fabricators for it
	landClear    = 300.0   // farther than this from him is no better
	flyerEvery   = 45 * 20 // ticks after one was sent until the next is
	landEnergy   = 2.0     // teleporters whose energy it wants to have to spare
	landLeast    = 12      // cells of land that are worth a look
	ferryGather  = 90 * 20 // ticks a wave waits on the far side for the rest of it
	islandLook   = 180 * 20
	islandWeight = 3.0
	missedNear   = 150.0 // a scout lost this close to the shore was shot from there (an AA Turret's reach)
	missedCell   = 9.0   // about half the width of a cell of land
)

// mapLands labels the land cells that can be walked to from each other: 1, 2, ... in order of
// their lowest cell, 0 for water and cliffs.
func (p *Player) mapLands() {
	blocked := func(c int32) bool { return p.td.Water[c] || p.td.Cliff != nil && p.td.Cliff[c] }
	p.lands = make([]int32, len(p.td.Cells))
	n := int32(0)
	for start := range p.td.Cells {
		if blocked(int32(start)) || p.lands[start] != 0 {
			continue
		}
		n++
		p.lands[start] = n
		queue := []int32{int32(start)}
		sum := mathx.Vec3{}
		for i := 0; i < len(queue); i++ {
			sum = sum.Add(p.td.Cells[queue[i]])
			for _, nb := range p.td.Neighbors[queue[i]] {
				if !blocked(nb) && p.lands[nb] == 0 {
					p.lands[nb] = n
					queue = append(queue, nb)
				}
			}
		}
		p.isles = append(p.isles, isle{cells: queue, mid: sum.Norm().Scale(p.td.Radius)})
	}
	p.homeLand = p.landOf(p.base)
}

// isle is a piece of land.
type isle struct {
	cells []int32
	mid   mathx.Vec3
	seen  uint64 // when the AI last had a look at its middle
}

// landOf is the land at pos, or right beside it if pos is in shallow water or on a ledge. 0 = none.
func (p *Player) landOf(pos mathx.Vec3) int32 {
	c := p.loc.Nearest(pos.Norm())
	if k := p.lands[c]; k != 0 {
		return k
	}
	for _, nb := range p.td.Neighbors[c] {
		if k := p.lands[nb]; k != 0 {
			return k
		}
	}
	return 0
}

// apart reports whether pos is on land that nobody can walk to from the base.
func (p *Player) apart(pos mathx.Vec3) bool {
	k := p.landOf(pos)
	return k != 0 && k != p.homeLand
}

// exile notes the enemy commander the AI is after, if he is on separate land. It runs at the end of
// observe.
func (p *Player) exile() {
	p.exiled = 0
	if p.haveEnemy && p.apart(p.enemyCmdr.pos) {
		p.exiled = p.landOf(p.enemyCmdr.pos)
	}
}

// footTarget is waveTarget for the army: while the enemy commander is where it can't go, what he
// has left on this side.
func (p *Player) footTarget() (contact, bool) {
	if p.exiled != 0 && p.farGate() == nil && !p.mustStop() {
		if c, ok := p.leftover(); ok && !p.apart(c.pos) {
			return c, true
		}
	}
	return p.waveTarget()
}

// shoreGun is where the next Artillery Turret against an exiled commander goes: the place within its reach
// of him with the shortest walk from the base.
func (p *Player) shoreGun() (mathx.Vec3, bool) {
	if p.exiled == 0 || p.budget() < shoreIncome || p.quiet() {
		return mathx.Vec3{}, false
	}
	at, reach := p.enemyCmdr.pos, defs.Get(defs.Artillery).Weapon.Range-gunSlack
	n := 0
	for _, s := range p.structs {
		if s.owner == p.id && s.def == defs.Artillery && dist(s.dir.Scale(p.td.Radius), at) <= reach {
			n++
		}
	}
	for _, r := range p.reserved {
		if r.def == defs.Artillery && dist(r.dir.Scale(p.td.Radius), at) <= reach {
			n++
		}
	}
	if n >= shoreGuns {
		return mathx.Vec3{}, false
	}
	best := -1
	for c := range p.td.Cells {
		if math.IsInf(p.walk[c], 1) || best >= 0 && p.walk[c] >= p.walk[best] {
			continue
		}
		if pos := p.td.Cells[c].Scale(p.td.Radius); dist(pos, at) <= reach && !p.threatened(pos) && !p.endangered(pos) {
			best = c
		}
	}
	if best < 0 {
		return mathx.Vec3{}, false
	}
	return p.siteNear(defs.Artillery, p.td.Cells[best], gunNear, func(pos mathx.Vec3) bool { return dist(pos, at) <= reach && !p.threatened(pos) })
}

// wantLanding reports whether the AI wants a teleporter on the exiled commander's land.
func (p *Player) wantLanding() bool {
	return p.exiled != 0 && !p.quiet() && !p.simple() && p.budget() >= landIncome && p.landing(p.exiled) != (mathx.Vec3{})
}

// isleGate is the AI's teleporter on land k of its own planet, finished or not, nil if there is none.
func (p *Player) isleGate(k int32) *gate {
	for i := range p.gates {
		if g := &p.gates[i]; g.body == p.td.Body && p.landOf(g.pos) == k {
			return g
		}
	}
	return nil
}

// farGate is the finished teleporter on the exiled commander's land, nil if there is none.
func (p *Player) farGate() *gate {
	if p.exiled == 0 {
		return nil
	}
	if g := p.isleGate(p.exiled); g != nil && g.built {
		return g
	}
	return nil
}

// abroad reports whether gate g is one on separate land of the AI's own planet.
func (p *Player) abroad(g *gate) bool { return g.body == p.td.Body && p.apart(g.pos) }

// landing is where a teleporter on land k goes: out of reach of everything the AI knows of there, and
// as far from it as need be; of such places the closest to the base. Zero if there is none.
func (p *Player) landing(k int32) mathx.Vec3 {
	if p.landingAt == p.tick && p.landingAt > 0 {
		return p.landingTo
	}
	p.landingAt, p.landingTo = p.tick, mathx.Vec3{}
	best := math.Inf(-1)
	for _, c := range p.isles[k-1].cells {
		pos := p.td.Cells[c].Scale(p.td.Radius)
		v := min(dist(pos, p.enemyCmdr.pos), landClear) - float64(0.2*dist(pos, p.base.Scale(p.td.Radius)))
		if v <= best || p.threatened(pos) || p.endangered(pos) || p.flak(pos) > 0 {
			continue
		}
		if site, ok := p.canPlace(defs.Teleporter, p.td.Cells[c]); ok {
			best, p.landingTo = v, site
		}
	}
	return p.landingTo
}

// ferryEnergy is what the teleporters of a landing will use, energy per second.
func (p *Player) ferryEnergy() float64 {
	if p.exiled == 0 || p.isleGate(p.exiled) == nil {
		return 0
	}
	return float64(landEnergy * defs.Get(defs.Teleporter).EnergyUse)
}

// flyers is how many flying fabricators the AI has, those in a queue too.
func (p *Player) flyers() int {
	n := p.mine[defs.AirFabricator]
	for i := range p.factories {
		for _, q := range p.factories[i].Queue {
			if q == defs.AirFabricator {
				n++
			}
		}
	}
	return n
}

// wantFlyer reports whether an air factory should make one, for a landing.
func (p *Player) wantFlyer() bool {
	return p.wantLanding() && p.flyers() < landFlyers && p.farGate() == nil && (p.flyerAt == 0 || p.tick >= p.flyerAt+flyerEvery)
}

// landingJob is what idle builder b does for a landing, if it can fly.
func (p *Player) landingJob(b *protocol.UnitState) (protocol.Command, bool) {
	cmd := protocol.Command{Player: p.id, Units: []protocol.EntityID{b.ID}, Body: p.td.Body}
	if p.exiled == 0 || b.Layer != protocol.LayerAir || !buildsGates(b.Def) {
		return cmd, false
	}
	if g := p.isleGate(p.exiled); g != nil {
		cmd.Kind, cmd.Target = protocol.CmdAssist, g.id
		return cmd, !g.built
	}
	if !p.wantLanding() {
		return cmd, false
	}
	cmd.Kind, cmd.Def, cmd.Pos = protocol.CmdBuild, defs.Teleporter, p.landing(p.exiled)
	return cmd, true
}

// ferry returns the open or closed pair that leads to land k: the teleporter at home and the one there.
func (p *Player) ferry(k int32) (near, far *gate, ok bool) {
	far = p.isleGate(k)
	if k == 0 || k == p.homeLand || far == nil || !far.built {
		return nil, nil, false
	}
	for i := range p.gates {
		g := &p.gates[i]
		if g.body != p.td.Body || !g.built || p.abroad(g) || g.link != 0 && g.link != far.id {
			continue
		}
		if near == nil || g.link == far.id {
			near = g
		}
	}
	return near, far, near != nil
}

// ferries reports whether soldier s has to go through a teleporter to get to pos, and there is one.
func (p *Player) ferries(s *soldier, pos mathx.Vec3) bool {
	if p.exiled == 0 || s.layer != protocol.LayerLand || defs.Get(s.def).Hovers {
		return false
	}
	k := p.landOf(pos)
	if k == p.homeLand || p.landOf(s.pos) == k {
		return false
	}
	_, _, ok := p.ferry(k)
	return ok
}

// sendWave attack-moves units to pos, those who need it through the teleporters.
func (p *Player) sendWave(cmds []protocol.Command, ids []protocol.EntityID, pos mathx.Vec3) []protocol.Command {
	var walk, ride []protocol.EntityID
	for _, id := range ids {
		if i := slices.IndexFunc(p.army, func(s soldier) bool { return s.id == id }); p.exiled != 0 && i >= 0 && p.ferries(&p.army[i], pos) {
			ride = append(ride, id)
		} else {
			walk = append(walk, id)
		}
	}
	go_ := protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: walk, Body: p.td.Body, Pos: pos}
	if len(walk) > 0 {
		cmds = append(cmds, go_)
	}
	if len(ride) > 0 {
		near, far, _ := p.ferry(p.landOf(pos))
		p.ferryAt = p.tick
		cmds = append(cmds, p.link(*near, *far)...)
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdTeleport, Units: ride, Target: near.id})
		go_.Units, go_.Append = slices.Clone(ride), true
		cmds = append(cmds, go_)
	}
	return cmds
}

// closeFerry ends the link once nobody is on the way any more.
func (p *Player) closeFerry(cmds []protocol.Command) []protocol.Command {
	if p.ferryAt == 0 {
		return cmds
	}
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.orders > 0 && p.apart(s.aim) && p.ferries(s, s.aim) {
			p.ferryAt = p.tick
			return cmds
		}
	}
	if p.tick < p.ferryAt+gateLinger {
		return cmds
	}
	p.ferryAt = 0
	for i := range p.gates {
		if g := &p.gates[i]; g.link != 0 && p.abroad(g) {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdLink, Units: []protocol.EntityID{g.id}})
		}
	}
	return cmds
}

// ferryRoute is a wave's stops from the base to goal by way of the teleporters: beside the far one, and
// from there on foot. nil if there is no such way.
func (p *Player) ferryRoute(from, goal mathx.Vec3) []mathx.Vec3 {
	k := p.landOf(goal)
	if k == p.landOf(from) {
		return nil
	}
	_, far, ok := p.ferry(k)
	if !ok {
		return nil
	}
	walk := p.walkTo(p.footing(far.pos, k))
	best := int32(-1)
	for _, c := range p.isles[k-1].cells {
		pos := p.td.Cells[c].Scale(p.td.Radius)
		if walk[c] <= 2*gateMuster && dist(pos, far.pos) >= gateMuster && (best < 0 || dist(pos, goal) < dist(p.td.Cells[best].Scale(p.td.Radius), goal)) {
			best = c
		}
	}
	at := far.pos
	if best >= 0 {
		at = p.td.Cells[best].Scale(p.td.Radius)
	}
	return append([]mathx.Vec3{at}, p.route(at, goal)...)
}

// footing is the cell of land k at pos.
func (p *Player) footing(pos mathx.Vec3, k int32) int32 {
	c := p.loc.Nearest(pos.Norm())
	if p.lands[c] == k {
		return c
	}
	for _, nb := range p.td.Neighbors[c] {
		if p.lands[nb] == k {
			return nb
		}
	}
	return c
}

// lost reports whether some enemy commander on this planet is nowhere that the AI knows of.
func (p *Player) lost() bool {
	return slices.ContainsFunc(p.rivals, func(r rival) bool { return r.alive && !r.known && r.abroad == 0 })
}

// missScouts draws a conclusion from a scout that doesn't come back from separate land: something there
// shot it before it saw what. While the AI has no idea of an enemy commander, that is where it takes him to be,
// until it has looked.
func (p *Player) missScouts() {
	p.out = slices.DeleteFunc(p.out, func(o protocol.UnitState) bool {
		i := slices.IndexFunc(p.scouts, func(u protocol.UnitState) bool { return u.ID == o.ID })
		if i >= 0 {
			return p.scouts[i].Orders == 0
		}
		for k := range p.isles {
			l := &p.isles[k]
			if int32(k+1) == p.homeLand || len(l.cells) < landLeast || dist(l.mid, o.Pos) > missedNear+float64(math.Sqrt(float64(len(l.cells)))*missedCell) {
				continue
			}
			for j := range p.rivals {
				if r := &p.rivals[j]; r.alive && !r.known && r.abroad == 0 {
					r.cmdr = contact{def: defs.Commander, pos: l.mid, layer: protocol.LayerLand, owner: r.id}
					r.known, r.spot = true, l.mid
					return true
				}
			}
		}
		return true
	})
	for i := range p.out {
		j := slices.IndexFunc(p.scouts, func(u protocol.UnitState) bool { return u.ID == p.out[i].ID })
		p.out[i] = p.scouts[j]
	}
}
