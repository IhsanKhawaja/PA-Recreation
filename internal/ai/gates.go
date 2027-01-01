package ai

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Armies on other planets (TP-3). Once an enemy shows up on a body where the
// AI has an outpost, and it can afford it, the outpost's builder puts up a
// teleporter there and a fabricator at home another one. The AI then sends
// part of the army through when something attacks the outpost, or to take down
// what the enemy has on that body, as many units as that takes. They gather
// at the far end, attack together, and come home when nothing is left there.
//
// A pair uses a lot of energy while it is linked, so the AI links it only
// while somebody is on the way. It builds no extra power plants for them: of 80
// games in which only one side had teleporters, that side won 38, but 31 when
// it did. When energy is too short to open a pair, those waiting go home.
const (
	gateIncome   = 100.0    // metal income per second for each pair of teleporters
	sortieMin    = 5        // units sent through at once, at least
	sortieMost   = 200      // ... and at most of an army that has nothing to do at home (then half of it)
	sortieAgain  = 40 * 20  // ... and this many ticks before more are sent to the same body
	sortieGather = 90 * 20  // the ones over there wait this long for the rest of them (ticks)
	sortieFrom   = 700.0    // ... from this far around the teleporter
	gateLinger   = 15 * 20  // the link stays this long after the last use (ticks)
	gateSpread   = 130.0    // the far teleporter goes this close to the outpost's extractors
	gateMuster   = 45.0     // units gather this far from the far teleporter's middle
	sortieRest   = 180 * 20 // nobody is sent for this long after a pair stayed closed on them (ticks)
	contestedFor = 8 * 1200 // an enemy seen on a body makes teleporters there worth it for this long (8 minutes)
)

// gate is one of the AI's own teleporters.
type gate struct {
	id    protocol.EntityID
	body  protocol.BodyID
	pos   mathx.Vec3
	built bool
	link  protocol.EntityID
}

// sortie is what the AI knows about its army on another body.
type sortie struct {
	troops []soldier // the AI's finished armed land units there, by ID
	old    []soldier // ... at the last look
	foes   []contact // enemy units in sight there that are on the ground, by ID

	enemyAt uint64 // when an enemy was last seen or remembered there (0 = never)
	sentAt  uint64 // when units were last sent there
	wait    uint64 // how long those over there wait for them (ticks)
	restTo  uint64 // ... and nobody is before this
	useAt   uint64 // when somebody last had a reason to go through
	aimedAt uint64 // when the troops last got orders
	out     bool   // the troops are attacking (or gathering)

	walkFrom int32 // cell walk was computed from
	walk     []float64
}

// observeTroop records unit u on another body: the AI's army there and the
// enemy's units on the ground.
func (o *outpost) observeTroop(u *protocol.UnitState, d *defs.Def, own, foe bool) {
	if d.Kind == protocol.DefStructure || u.Layer != protocol.LayerLand || d.Speed <= 0 {
		return
	}
	dps := dpsOf(d)
	if !own {
		if !foe {
			return
		}
		o.army.foes = append(o.army.foes, contact{u.ID, u.Def, u.Pos, u.Layer, false, u.Health, dps, u.Owner})
		return
	}
	if dps <= 0 || len(d.Builds) > 0 || u.Built < 1 {
		return
	}
	s := soldier{id: u.ID, def: u.Def, layer: u.Layer, pos: u.Pos, orders: u.Orders, hp: u.Health, dps: dps, role: roleAway}
	if i := slices.IndexFunc(o.army.old, func(s soldier) bool { return s.id == u.ID }); i >= 0 {
		s.aim = o.army.old[i].aim
	}
	o.army.troops = append(o.army.troops, s)
}

// gatesOn counts the AI's teleporters on body b, finished or not.
func (p *Player) gatesOn(b protocol.BodyID) int {
	n := 0
	for _, g := range p.gates {
		if g.body == b {
			n++
		}
	}
	return n
}

// pair returns the finished teleporters at home and on o that belong together:
// linked to each other, or else the first free ones. far alone is set when only
// that one exists.
func (p *Player) pair(o *outpost) (near, far gate, ok bool) {
	for _, f := range p.gates {
		if f.body != o.td.Body || !f.built {
			continue
		}
		if far.id == 0 {
			far = f
		}
		for _, n := range p.gates {
			if n.body == p.td.Body && n.built && !p.abroad(&n) && (n.link == f.id || n.link == 0 && f.link == 0 && !ok) {
				near, far, ok = n, f, true
				if n.link == f.id {
					return near, far, true
				}
			}
		}
	}
	return near, far, ok
}

// contested reports whether an enemy was on o lately.
func (p *Player) contested(o *outpost) bool {
	return o.army.enemyAt > 0 && p.tick < o.army.enemyAt+contestedFor
}

// wantGate reports whether the AI's builder on o should put up a teleporter.
func (p *Player) wantGate(o *outpost) bool {
	pairs := 1
	for i := range p.others {
		if p.gatesOn(p.others[i].td.Body) > 0 {
			pairs++
		}
	}
	if p.atRisk() && p.gatesOn(o.td.Body) == 0 && p.refuge() == o { // the way out (ram.go)
		return !slices.ContainsFunc(o.reserved, func(r reservation) bool { return r.def == defs.Teleporter })
	}
	if p.gated(o) {
		return p.gatesOn(o.td.Body) == 0 && !slices.ContainsFunc(o.reserved, func(r reservation) bool { return r.def == defs.Teleporter })
	}
	stranded := len(o.army.troops) > 0 // the army there has lost its way home
	return p.gatesOn(o.td.Body) == 0 && p.orbitReady() && !p.energyStalled() &&
		(stranded || p.contested(o) && o.extractors >= outpostTurretAt && p.metal.Income >= float64(p.gateIncome()*float64(pairs))) &&
		!slices.ContainsFunc(o.reserved, func(r reservation) bool { return r.def == defs.Teleporter })
}

// gateIncome is the metal per second that a pair of teleporters takes.
func (p *Player) gateIncome() float64 {
	if p.alone() {
		return aloneGate
	}
	return gateIncome
}

// gateSite is where the builder at from puts the teleporter on o.
func (p *Player) gateSite(o *outpost, from mathx.Vec3) (mathx.Vec3, bool) {
	v := p.view(o, from)
	at := o.anchor
	if o.extractors == 0 {
		at = from
	}
	v.near = slices.DeleteFunc(v.cellsNear(at.Norm(), gateSpread), func(c int32) bool {
		return math.IsInf(v.walk[c], 1) || p.guarded(o, o.td.Cells[c], true)
	})
	return v.baseSite(defs.Teleporter)
}

// wantHomeGate reports whether a teleporter that is of use on another body
// still needs its other end at home.
func (p *Player) wantHomeGate() bool {
	n := 0
	for i := range p.others {
		o := &p.others[i]
		if _, far, _ := p.pair(o); far.id != 0 && (p.contested(o) || len(o.army.troops) > 0) {
			n++
		}
	}
	if n == 0 && (p.doomed() != nil || p.invades() != nil || p.atRisk() && slices.ContainsFunc(p.gates, func(g gate) bool { return g.body != p.td.Body && p.outpost(g.body) == p.refuge() })) { // ready for the crew's (breaker.go)
		n = 1
	}
	if o, _ := p.goal(); p.gated(o) && p.gatesOn(o.td.Body) > 0 {
		n = max(n, 1)
	}
	have := p.count(defs.Teleporter)
	if p.exiled != 0 {
		have = 0
		for i := range p.gates {
			if g := &p.gates[i]; g.body == p.td.Body && !p.abroad(g) {
				have++
			}
		}
		for _, r := range p.reserved {
			if r.def == defs.Teleporter && !p.apart(r.dir) {
				have++
			}
		}
		if p.isleGate(p.exiled) != nil {
			n++
		}
	}
	return n > have && p.threats().atBase == 0
}

// finishGate sends builder b to a teleporter on body that somebody has left
// unfinished: the order for it (in reserved) has run out.
func (p *Player) finishGate(b *protocol.UnitState, body protocol.BodyID, reserved *[]reservation) (protocol.Command, bool) {
	for _, g := range p.gates {
		dir := g.pos.Norm()
		if g.body != body || p.abroad(&g) || g.built || !buildsGates(b.Def) || slices.ContainsFunc(*reserved, func(r reservation) bool { return r.def == defs.Teleporter && r.dir.Dot(dir) > 0.9999 }) {
			continue
		}
		*reserved = append(*reserved, reservation{defs.Teleporter, dir, p.tick + reserveTicks})
		return protocol.Command{Player: p.id, Kind: protocol.CmdAssist, Units: []protocol.EntityID{b.ID}, Target: g.id}, true
	}
	return protocol.Command{}, false
}

// buildsGates reports whether def builds the AI's teleporters. Its commander could,
// but has better things to do at home.
func buildsGates(def protocol.DefID) bool {
	d := defs.Get(def)
	return d != nil && def != defs.Commander && slices.Contains(d.Builds, defs.Teleporter)
}

// strengthOn is the strength of the enemies within r of pos on o: units in
// sight, and turrets in sight or remembered.
func (p *Player) strengthOn(o *outpost, pos mathx.Vec3, r float64) strength {
	var s strength
	for _, f := range o.army.foes {
		if dist(f.pos, pos) <= r {
			s.add(f.hp, f.dps)
		}
	}
	for _, t := range o.structs {
		if d := defs.Get(t.def); p.foe(t.owner) && dpsOf(d) > 0 && dist(t.dir.Scale(o.td.Radius), pos) <= r {
			s.add(d.MaxHealth, dpsOf(d))
		}
	}
	return s
}

// quarry is what the AI's troops on o, at from and of power, should go for: the enemy unit
// closest to them that is at one of the AI's structures (threat), or else an enemy
// commander they are strong enough for, or else the
// closest enemy structure they can walk to, or else a commander all the same.
func (p *Player) quarry(o *outpost, from mathx.Vec3, power strength) (pos mathx.Vec3, threat, ok bool) {
	reach := func(at mathx.Vec3) bool {
		a := &o.army
		if start := o.loc.Nearest(from.Norm()); a.walk == nil || a.walkFrom != start && math.IsInf(a.walk[start], 1) {
			a.walkFrom, a.walk = start, o.landDistances(start)
		}
		// A structure's own cell can be next to water or a cliff.
		c := o.loc.Nearest(at.Norm())
		return !math.IsInf(a.walk[c], 1) || slices.ContainsFunc(o.td.Neighbors[c], func(n int32) bool { return !math.IsInf(a.walk[n], 1) })
	}
	if at, ok := p.enemyBreaker(o); ok && reach(at) {
		return at, true, true
	}
	best := -1.0
	for _, f := range o.army.foes {
		near := slices.ContainsFunc(o.structs, func(s structure) bool {
			return s.owner == p.id && float64(s.dir.AngleTo(f.pos.Norm())*o.td.Radius) <= guardRadius
		})
		if d := dist(f.pos, from); near && (best < 0 || d < best) && reach(f.pos) {
			pos, threat, best = f.pos, true, d
		}
	}
	if threat {
		return pos, true, true
	}
	if at, ok := p.breakGuardAt(o); ok {
		return at, true, true
	}
	if at, ok := p.kingToTake(o, from, power, reach); ok {
		return at, false, true
	}
	for _, s := range o.structs {
		at := s.dir.Scale(o.td.Radius)
		if d := dist(at, from); p.foe(s.owner) && (best < 0 || d < best) && reach(at) {
			pos, best = at, d
		}
	}
	if best < 0 {
		pos, ok = p.kingToTake(o, from, strength{math.Inf(1), 1}, reach)
		return pos, false, ok
	}
	return pos, false, best >= 0
}

// musterAt is where units gather on o: next to teleporter g, on the side of to.
func (o *outpost) musterAt(g gate, to mathx.Vec3) mathx.Vec3 {
	best, bestD := g.pos, -1.0
	for i, c := range o.td.Cells {
		at := c.Scale(o.td.Radius)
		if o.td.Water[i] || o.td.Cliff != nil && o.td.Cliff[i] || math.Abs(float64(dist(at, g.pos)-gateMuster)) > 15 {
			continue
		}
		if d := dist(at, to); bestD < 0 || d < bestD {
			best, bestD = at, d
		}
	}
	return best
}

// crossings runs the armies on other bodies: sending units, their orders over
// there, the way home, and the links.
func (p *Player) crossings(cmds []protocol.Command) []protocol.Command {
	for i := range p.others {
		o := &p.others[i]
		a := &o.army
		if p.ruled(o) || len(a.foes) > 0 || slices.ContainsFunc(o.structs, func(s structure) bool { return p.foe(s.owner) }) {
			a.enemyAt = p.tick
		}
		near, far, linked := p.pair(o)
		var power strength
		var center mathx.Vec3
		for _, s := range a.troops {
			power.add(s.hp, s.dps)
			center = center.Add(s.pos)
		}
		if len(a.troops) > 0 {
			center = center.Scale(1 / float64(len(a.troops)))
		} else {
			a.out = false
		}
		if far.id == 0 && len(a.troops) == 0 {
			continue
		}
		from := far.pos
		if len(a.troops) > 0 {
			from = nearestTo(a.troops, center)
		}
		target, threat, found := p.quarry(o, from, power)
		guard := p.strengthOn(o, target, raidGuard)
		if o.closed && linked && o.engineOn(p.foe) == nil {
			cmds = p.allHome(cmds, o, near, far)
			continue
		}
		if linked && found && !o.closed && (threat || !p.quiet()) && 8*p.crossing(o) <= len(a.troops) && p.tick >= a.restTo {
			cmds = p.sendTroops(cmds, o, near, far, target, power, guard)
		}
		crossing := p.crossing(o)
		if crossing > 0 {
			a.useAt = p.tick
			if p.tick >= a.sentAt+a.wait {
				cmds = p.callBack(cmds, o)
			}
		}
		if len(a.troops) > 0 && p.tick >= a.aimedAt+reaimEvery {
			a.aimedAt = p.tick
			ratio := holdRatio
			if threat {
				ratio = 1
			}
			gathered := 8*crossing <= len(a.troops) || // all but a few
				p.tick >= a.sentAt+a.wait
			switch v, g := power.value(), guard.value(); {
			case !found || v < float64(brokenRatio*g):
				a.out = false
			case gathered && v >= float64(ratio*g):
				a.out = true
			}
			switch {
			case a.out:
				cmds = p.orderTroops(p.takeKing(cmds, o), o, target)
			case found && far.id != 0:
				cmds = p.orderTroops(cmds, o, o.musterAt(far, target))
			case !found && linked && crossing == 0: // nothing left to do here
				a.useAt = p.tick
				cmds = append(cmds, p.link(near, far)...)
				cmds = p.comeHome(cmds, o)
			}
		}
		if near.link != 0 && near.link == far.id && p.tick > a.useAt+gateLinger {
			cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdLink, Units: []protocol.EntityID{near.id}})
		}
	}
	return cmds
}

// crossing counts the units at home on their way to o.
func (p *Player) crossing(o *outpost) int {
	n := 0
	for _, s := range p.army {
		if s.role == roleAway && s.to == o.td.Body {
			n++
		}
	}
	return n
}

// nearestTo is the position of the soldier closest to at.
func nearestTo(ss []soldier, at mathx.Vec3) mathx.Vec3 {
	best := ss[0].pos
	for _, s := range ss[1:] {
		if dist(s.pos, at) < dist(best, at) {
			best = s.pos
		}
	}
	return best
}

// link returns the command that links near to far, if they aren't yet, and
// notes it, so that another outpost doesn't take near in the same Think.
func (p *Player) link(near, far gate) []protocol.Command {
	if near.link == far.id {
		return nil
	}
	for i := range p.gates {
		switch p.gates[i].id {
		case near.id:
			p.gates[i].link = far.id
		case far.id:
			p.gates[i].link = near.id
		}
	}
	return []protocol.Command{{Player: p.id, Kind: protocol.CmdLink, Units: []protocol.EntityID{near.id}, Target: far.id}}
}

// sendTroops sends units waiting at home through the teleporters to o when the
// ones there (power) can't beat the target's guard: as few as together can,
// and nobody while they are too few or the base is under attack.
func (p *Player) sendTroops(cmds []protocol.Command, o *outpost, near, far gate, target mathx.Vec3, power, guard strength) []protocol.Command {
	a := &o.army
	need := float64(holdRatio * guard.value())
	clear, least, wait := p.homeClear(), sortieMin, uint64(sortieGather)
	free := func(s *soldier) bool { // to go: with nobody to fight at home those in the waves too, who only search
		return (s.role == roleHome || clear && s.role == roleWave && dist(s.pos, near.pos) <= sortieFrom) &&
			!s.guard && s.layer == protocol.LayerLand && canHit(s.def, protocol.LayerLand)
	}
	if clear { // there is more over there than meets the eye, and the army has nothing else to do
		n := 0
		for i := range p.army {
			if free(&p.army[i]) {
				n++
			}
		}
		least, wait = max(sortieMin, min(n/2, sortieMost)), 2*sortieGather
		if p.alone() {
			least = max(sortieMin, min(int(aloneSends*float64(n)), sortieMost))
		}
	}
	if a.sentAt > 0 && p.tick < a.sentAt+sortieAgain || p.threats().atBase > 0 ||
		len(a.troops) > 0 && power.value() >= need && (!clear || len(a.troops) >= least/2) {
		return cmds
	}
	var going []*soldier
	for i := range p.army {
		if s := &p.army[i]; free(s) {
			going = append(going, s)
		}
	}
	if clear { // those who are closest first (ties: lower ID)
		slices.SortStableFunc(going, func(a, b *soldier) int { return cmp.Compare(dist(a.pos, near.pos), dist(b.pos, near.pos)) })
	}
	var ids []protocol.EntityID
	for _, s := range going {
		if len(ids)+len(a.troops) >= least && power.value() >= need {
			break
		}
		ids = append(ids, s.id)
		power.add(s.hp, s.dps)
	}
	slices.Sort(ids)
	if len(ids)+len(a.troops) < sortieMin || power.value() < need {
		return cmds
	}
	to := o.musterAt(far, target)
	for i := range p.army {
		if s := &p.army[i]; slices.Contains(ids, s.id) {
			s.order(roleAway, to, 0)
			s.wave, s.to = 0, o.td.Body
		}
	}
	a.sentAt, a.useAt, a.wait = p.tick, p.tick, wait
	cmds = append(cmds, p.link(near, far)...)
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: ids, Body: o.td.Body, Pos: to})
}

// homeClear reports whether the AI knows of no enemy to fight at home: no commander, and no
// building. An easy player's army stays a small one all the same.
func (p *Player) homeClear() bool {
	if p.haveEnemy || p.skill.stays {
		return false
	}
	_, left := p.leftover()
	return !left
}

// orderTroops attack-moves the troops on o to pos, except those already on
// their way or waiting there.
func (p *Player) orderTroops(cmds []protocol.Command, o *outpost, pos mathx.Vec3) []protocol.Command {
	var ids []protocol.EntityID
	r := stopReach(len(o.army.troops))
	for i := range o.army.troops {
		s := &o.army.troops[i]
		same := dist(s.aim, pos) <= reaimDist
		if same && (s.orders > 0 || !o.army.out && dist(s.pos, pos) <= r) {
			continue
		}
		s.order(roleAway, pos, 0)
		ids = append(ids, s.id)
	}
	if len(ids) == 0 {
		return cmds
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: ids, Body: o.td.Body, Pos: pos})
}

// callBack gives up on those who still haven't got through to o.
func (p *Player) callBack(cmds []protocol.Command, o *outpost) []protocol.Command {
	o.army.restTo = p.tick + sortieRest
	var ids []protocol.EntityID
	to := p.rally()
	for i := range p.army {
		if s := &p.army[i]; s.role == roleAway && s.to == o.td.Body {
			s.order(roleHome, to, 0)
			ids = append(ids, s.id)
		}
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: to})
}

// allHome sends everybody on o back through the teleporters: it is about to be destroyed.
func (p *Player) allHome(cmds []protocol.Command, o *outpost, near, far gate) []protocol.Command {
	to := p.rally()
	var ids []protocol.EntityID
	for i := range o.army.troops {
		if s := &o.army.troops[i]; s.orders == 0 || s.aim != to {
			s.order(roleAway, to, 0)
			ids = append(ids, s.id)
		}
	}
	for _, b := range o.builders {
		ids = append(ids, b.ID)
	}
	o.army.useAt = p.tick
	if len(ids) == 0 {
		return cmds
	}
	cmds = append(cmds, p.link(near, far)...)
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: to})
}

// comeHome sends the idle troops on o back through the teleporters.
func (p *Player) comeHome(cmds []protocol.Command, o *outpost) []protocol.Command {
	var ids []protocol.EntityID
	for i := range o.army.troops {
		if s := &o.army.troops[i]; s.orders == 0 {
			s.order(roleAway, mathx.Vec3{}, 0)
			ids = append(ids, s.id)
		}
	}
	if len(ids) == 0 {
		return cmds
	}
	return append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdMove, Units: ids, Body: p.td.Body, Pos: p.rally()})
}
