package ai

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Starts on several planets. A computer player's home is the planet that it lands on, and
// whoever it knows on another one is a rival abroad: nobody to march to, but somebody to get
// to in the end. With no enemy on its own planet (alone) it
//
//   - has its launcher early, and takes the planets that nobody is on;
//   - keeps its army at home, and builds a teleporter there once that is worth sending;
//   - then sends a party of landers all at once to the planet of an enemy, as far from
//     everything of his as it gets, where they do nothing before a teleporter stands (beach);
//   - sends the army through (sendTroops), for his commander as soon as it is strong enough
//     for who guards him (quarry). When the party is lost, another one goes somewhere else.
const (
	aloneSpots   = 7      // extractors before the launcher ...
	aloneIncome  = 45.0   // ... and metal per second
	aloneGate    = 60.0   // metal per second for a teleporter to an enemy
	partyArmy    = 3000.0 // metal in the army at home before anybody goes
	partySize    = 4      // landers
	trappedArmy  = 1500.0 // ... and this much will do when there is no time to lose (leave.go)
	trappedGate  = 45.0   // the same for a teleporter
	trappedFrom  = 32.0   // and for the launcher ...
	trappedSpots = 5      // ... with so many extractors
	partyAgain   = 90 * 20
	partyApart   = 300.0  // a party comes down at least this far from where the last ones did, if it can
	beachClear   = 350.0  // a lander comes down at least this far from an enemy commander, where there is such a place
	kingGuard    = 250.0  // who stands this near him counts as his guard
	kingSeen     = 60.0   // troops this close to where he was believed to be would see him
	aloneSends   = 0.85   // of its army goes at once
	aloneWalk    = 5000.0 // the whole planet is its own: how far from the base it takes metal ...
	aloneMore    = 2      // ... and the fabricators for that, beside the usual
	aloneArmy    = 12000  // metal in the army at home that is enough: the rest is for what ends a match from afar
	aloneSilo    = 90.0   // metal per second for a silo then
)

// Landed tells the AI where everybody has started (positions on the bodies of on, both in the
// order of the IDs; nil on = all on the first) and gives it the terrain of all bodies. Its home
// is where it started itself. Call it once, before the first Think.
func (p *Player) Landed(starts []mathx.Vec3, on []protocol.BodyID, terrain []protocol.TerrainData) {
	p.SetStarts(starts)
	p.startsOn = slices.Clone(on)
	if home := p.startBody(p.id); home != p.td.Body && len(on) > 0 {
		for _, td := range terrain {
			if td.Body == home {
				p.td, p.loc, p.paths = td, locatorOf(&td), newWalkMap(&td)
				p.others = slices.DeleteFunc(p.others, func(o outpost) bool { return o.td.Body == home })
			}
		}
	}
	for _, td := range terrain {
		p.AddTerrain(td)
	}
}

// LandPolicy says on which planet the computers start, where there are several to choose
// from. Titans has the same three.
type LandPolicy uint8

const (
	LandAnywhere LandPolicy = iota // each team on one of its own choice, those on a person's team with that person
	LandWith                       // on a planet that a person is on
	LandAway                       // on one that no person is on
	NumLandPolicies
)

// Landing sets on which planet the AI starts, and returns it.
func (p *Player) Landing(policy uint8) *Player {
	p.policy = LandPolicy(policy)
	return p
}

// lateLanding is when the computers choose at the latest: this many ticks before the end of
// the landing phase.
const lateLanding = 3 * ThinkEvery

// land chooses a zone for p in the landing phase, once. With several to choose from it waits
// for what the people choose.
func (d *Driver) land(p *Player, own protocol.LandingState) []protocol.Command {
	if slices.ContainsFunc(own.Zones, func(z protocol.LandingZone) bool { return z.Player == p.id && z.Chosen }) {
		return nil
	}
	var mine []protocol.LandingZone
	for _, z := range own.Zones {
		if z.Player == p.id {
			mine = append(mine, z)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	pick := 0
	if len(mine) > 1 {
		all := d.sim.Snapshot()
		people, ready := d.people(&all)
		if !ready && own.TicksLeft > lateLanding {
			return nil
		}
		pick = p.pickZone(mine, people, all.Players)
	}
	return []protocol.Command{{Player: p.id, Kind: protocol.CmdLand, Body: mine[pick].Body, Pos: mine[pick].Spot}}
}

// Land chooses a zone for the AI by itself, once: for one that gives a person's orders and
// knows nothing of the others.
func (p *Player) Land(own protocol.LandingState) []protocol.Command {
	var mine []protocol.LandingZone
	for _, z := range own.Zones {
		if z.Player == p.id && z.Chosen {
			return nil
		} else if z.Player == p.id {
			mine = append(mine, z)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	z := mine[p.pickZone(mine, nil, nil)]
	return []protocol.Command{{Player: p.id, Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot}}
}

// person is somebody who plays, and where they land.
type person struct {
	id protocol.PlayerID
	on protocol.BodyID // 0 = they haven't chosen
}

// people is every player that isn't one of d's, and whether all of them have chosen.
func (d *Driver) people(s *protocol.Snapshot) (out []person, ready bool) {
	ready = true
	for _, z := range s.Landing.Zones {
		if slices.ContainsFunc(d.ais, func(p *Player) bool { return p.id == z.Player }) {
			continue
		}
		i := slices.IndexFunc(out, func(q person) bool { return q.id == z.Player })
		if i < 0 {
			i, out = len(out), append(out, person{id: z.Player})
		}
		if z.Chosen {
			out[i].on = z.Body
		}
	}
	for i := range out {
		if out[i].on == 0 {
			ready, out[i].on = false, 1 // where they will be if they don't
		}
	}
	return out, ready
}

// pickZone is the one of zones, p's own, that it lands in.
func (p *Player) pickZone(zones []protocol.LandingZone, people []person, players []protocol.PlayerState) int {
	team := func(id protocol.PlayerID) uint8 {
		if i := slices.IndexFunc(players, func(s protocol.PlayerState) bool { return s.ID == id }); i >= 0 {
			return players[i].Team
		}
		return 0
	}
	zoneOn := func(b protocol.BodyID) int {
		return slices.IndexFunc(zones, func(z protocol.LandingZone) bool { return z.Body == b })
	}
	if p.policy == LandAnywhere {
		for _, q := range people { // an easy one never leaves its planet: nobody has to find a way to it
			if i := zoneOn(q.on); i >= 0 && (p.skill.stays || team(p.id) != 0 && team(q.id) == team(p.id)) {
				return i
			}
		}
	}
	var open []protocol.BodyID
	for _, z := range zones {
		here := slices.ContainsFunc(people, func(q person) bool { return q.on == z.Body })
		if len(people) == 0 || p.policy == LandAnywhere || here == (p.policy == LandWith) {
			open = append(open, z.Body)
		}
	}
	if len(open) == 0 {
		return 0 // it can't have what was asked for
	}
	return zoneOn(ChooseStart(open, p.id, team(p.id), math.Float64bits(zones[0].Center.X)))
}

// ChooseStart is the one of bodies that a computer starts on: any of them, but the same one
// for all of a team, as often as they can.
func ChooseStart(bodies []protocol.BodyID, id protocol.PlayerID, team uint8, seed uint64) (on protocol.BodyID) {
	who := uint64(id)
	if team != 0 {
		who = 1000 + uint64(team)
	}
	most := uint64(0)
	for _, b := range bodies {
		h := seed ^ who*0x9E3779B97F4A7C15 ^ uint64(b)*0xC2B2AE3D27D4EB4F
		h ^= h >> 31
		h *= 0xBF58476D1CE4E5B9
		if h ^= h >> 29; on == 0 || h > most {
			on, most = b, h
		}
	}
	return on
}

// startBody is the body that player id started on.
func (p *Player) startBody(id protocol.PlayerID) protocol.BodyID {
	if i := int(id) - 1; i >= 0 && i < len(p.startsOn) {
		return p.startsOn[i]
	}
	return 1
}

// alone reports whether every enemy that is left is on another planet, as far as the AI knows.
func (p *Player) alone() bool {
	some := false
	for i := range p.rivals {
		if r := &p.rivals[i]; r.alive {
			if r.abroad == 0 {
				return false
			}
			some = true
		}
	}
	return some
}

// spotReach is how far from its base the AI goes for metal.
func (p *Player) spotReach() float64 {
	if p.alone() && !p.finds() {
		return aloneWalk
	}
	return spotRadius
}

// aloneFabs is how many more fabricators that takes.
func (p *Player) aloneFabs() int {
	if p.alone() && !p.finds() && !p.skill.stays {
		return aloneMore
	}
	return 0
}

// finds reports whether the AI knows of something on its own planet for the army to go for.
func (p *Player) finds() bool {
	if _, ok := p.leftover(); ok || p.haveEnemy {
		return true
	}
	_, ok := p.echo()
	return ok
}

// kingsOn calls yield with every enemy whose commander is on o.
func (p *Player) kingsOn(o *outpost) func(yield func(*rival) bool) {
	return func(yield func(*rival) bool) {
		for i := range p.rivals {
			if r := &p.rivals[i]; r.alive && r.abroad == o.td.Body && !yield(r) {
				return
			}
		}
	}
}

// ruled reports whether an enemy commander is on o.
func (p *Player) ruled(o *outpost) bool {
	for range p.kingsOn(o) {
		return true
	}
	return false
}

// kingClear is how far dir on o is from the closest enemy commander there, where the AI knows.
func (p *Player) kingClear(o *outpost, dir mathx.Vec3) float64 {
	least := math.Pi
	for r := range p.kingsOn(o) {
		if r.there != (mathx.Vec3{}) {
			least = min(least, r.there.AngleTo(dir))
		}
	}
	return float64(least * o.td.Radius)
}

// watchKings notes the enemy commanders on other planets that are no longer where the AI
// believed them to be, because its troops stand there.
func (p *Player) watchKings() {
	for i := range p.others {
		o := &p.others[i]
		for r := range p.kingsOn(o) {
			if r.thereAt < p.tick && r.there != (mathx.Vec3{}) &&
				(slices.ContainsFunc(o.army.troops, func(s soldier) bool { return dist(s.pos, r.there) <= kingSeen }) ||
					slices.ContainsFunc(o.raiders, func(s soldier) bool { return dist(s.pos.Norm().Scale(r.there.Len()), r.there) <= kingSeen })) {
				r.there = mathx.Vec3{}
			}
		}
	}
}

// kingToTake is the enemy commander on o that troops of power, the closest of them at from,
// can take, the nearest if there are several.
func (p *Player) kingToTake(o *outpost, from mathx.Vec3, power strength, reach func(mathx.Vec3) bool) (pos mathx.Vec3, ok bool) {
	best := -1.0
	for r := range p.kingsOn(o) {
		if r.there == (mathx.Vec3{}) || !reach(r.there) || power.value() < float64(holdRatio*p.strengthOn(o, r.there, kingGuard).value()) {
			continue
		}
		if d := dist(r.there, from); best < 0 || d < best {
			pos, best, ok = r.there, d, true
		}
	}
	return pos, ok
}

// takeKing has the troops on o that are near an enemy commander in sight there shoot at him.
func (p *Player) takeKing(cmds []protocol.Command, o *outpost) []protocol.Command {
	for _, f := range o.army.foes {
		if f.def != defs.Commander {
			continue
		}
		c := protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Target: f.id}
		for i := range o.army.troops {
			if s := &o.army.troops[i]; dist(s.pos, f.pos) <= focusDist && canHit(s.def, f.layer) {
				if s.orders == 0 || dist(s.aim, f.pos) > reaimDist {
					c.Units = append(c.Units, s.id)
				}
				s.aim, s.orders = f.pos, 1
			}
		}
		if len(c.Units) > 0 {
			cmds = append(cmds, c)
		}
	}
	return cmds
}

// armyMetal is what the AI's army at home that could go through a teleporter cost.
func (p *Player) armyMetal() float64 {
	m := 0.0
	for i := range p.army {
		if s := &p.army[i]; s.layer == protocol.LayerLand && s.role != roleAway {
			m += defs.Get(s.def).Cost.Metal
		}
	}
	return m
}

// armed reports whether the AI has all the army that it can use, with every enemy on another
// planet. A fortress that is a planet away does not fall to more of the same: missiles that
// fly across (nukes.go), satellites (skyraid.go) and the Worldbreaker (breaker.go) are what
// the metal is for then.
func (p *Player) armed() bool {
	return p.alone() && !p.finds() && p.threats().atBase == 0 && p.tick >= siloAfter && p.armyMetal() >= aloneArmy
}

// siloFrom is the metal per second to spend before a silo.
func (p *Player) siloFrom() float64 {
	if p.alone() {
		return min(aloneSilo, p.how().silo)
	}
	return p.how().silo
}

// invades is the outpost whose planet the AI is to land on next: the first where an enemy
// commander is, if it has none at home and army enough; nil if there is none.
func (p *Player) invades() *outpost {
	hunted := p.hunted()
	if p.skill.stays || p.quiet() || !p.alone() && hunted == nil || p.threats().atBase > 0 || p.barred(defs.Teleporter) || p.ends(p.td.Body) {
		return nil
	}
	if hunted != nil && !p.beachHeld(hunted) && p.armyMetal() >= partyArmy { // halley.go
		return hunted
	}
	var o *outpost
	for i := range p.others {
		if q := &p.others[i]; p.ruled(q) && !p.ends(q.td.Body) && !p.beachHeld(q) && (o == nil || q.partyAt < o.partyAt) { // in turn
			o = q
		}
	}
	least := partyArmy
	if p.trapped() {
		least = trappedArmy
	}
	if o == nil || p.armyMetal() < least {
		return nil
	}
	return o
}

// beachHeld reports whether the AI has a finished teleporter on o, or builders to make one.
func (p *Player) beachHeld(o *outpost) bool {
	return o.fabs > 0 || slices.ContainsFunc(p.gates, func(g gate) bool { return g.body == o.td.Body && g.built })
}

// party sends the landers that wait to the planet that is to be invaded, once there are
// enough and the teleporter at home stands. ok reports whether they are for that.
func (p *Player) party(cmds []protocol.Command) (out []protocol.Command, ok bool) {
	o := p.invades()
	if o == nil {
		return cmds, false
	}
	home := slices.ContainsFunc(p.gates, func(g gate) bool { return g.body == p.td.Body && g.built && !p.abroad(&g) })
	if len(p.idleLanders) < partySize || !home || o.partyAt > 0 && p.tick < o.partyAt+partyAgain {
		return cmds, true
	}
	site, ok := p.beachSite(o)
	if !ok {
		return cmds, false
	}
	o.partyAt = p.tick
	o.beaches = append(o.beaches, site)
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdTransfer,
		Units: slices.Clone(p.idleLanders), Body: o.td.Body, Pos: site.Scale(o.td.Radius)}), true
}

// beachSite is where a party comes down on o: on open ground, as far as it gets from the
// enemies there and from where the last parties did.
func (p *Player) beachSite(o *outpost) (mathx.Vec3, bool) {
	best, most := int32(-1), 0.0
	bad := func(c int32) bool { return o.td.Water[c] || o.td.Cliff != nil && o.td.Cliff[c] }
	for i, c := range o.td.Cells {
		if bad(int32(i)) || slices.ContainsFunc(o.td.Neighbors[i], bad) {
			continue
		}
		d := p.clear(o, c)
		for _, b := range o.beaches[max(0, len(o.beaches)-2):] {
			if near := float64(b.AngleTo(c) * o.td.Radius); near < partyApart {
				d -= partyApart - near
			}
		}
		if best < 0 || d > most {
			best, most = int32(i), d
		}
	}
	if best < 0 {
		return mathx.Vec3{}, false
	}
	return o.td.Cells[best], true
}

// beach is what the idle builders on an enemy's planet o do, all of them together: the
// teleporter, before anything else. ok is false when it stands.
func (p *Player) beach(cmds []protocol.Command, o *outpost) (out []protocol.Command, ok bool) {
	if !(p.alone() && p.ruled(o)) && o != p.hunted() || p.skill.stays {
		return cmds, false
	}
	cmd := protocol.Command{Player: p.id, Body: o.td.Body}
	for _, b := range o.builders {
		if buildsGates(b.Def) {
			cmd.Units = append(cmd.Units, b.ID)
		}
	}
	for _, g := range p.gates {
		if g.body == o.td.Body && g.built {
			return cmds, false
		} else if g.body == o.td.Body {
			cmd.Kind, cmd.Target = protocol.CmdAssist, g.id
		}
	}
	if len(cmd.Units) == 0 {
		return cmds, false
	}
	if cmd.Kind != protocol.CmdAssist {
		for _, r := range o.reserved {
			if r.def == defs.Teleporter {
				cmd.Kind, cmd.Def, cmd.Pos = protocol.CmdBuild, r.def, r.dir
			}
		}
	}
	if cmd.Kind != protocol.CmdAssist && cmd.Kind != protocol.CmdBuild {
		site, ok := p.gateSite(o, o.builders[0].Pos.Norm())
		if !ok {
			return cmds, false
		}
		o.reserved = append(o.reserved, reservation{defs.Teleporter, site, p.tick + reserveTicks})
		cmd.Kind, cmd.Def, cmd.Pos = protocol.CmdBuild, defs.Teleporter, site
	}
	return append(cmds, cmd), true
}

// crossEnergy is what the teleporters of an army that is to go to another planet will use,
// energy per second.
func (p *Player) crossEnergy() float64 {
	if !p.alone() || p.count(defs.Teleporter) == 0 {
		return 0
	}
	return float64(2 * defs.Get(defs.Teleporter).EnergyUse)
}
