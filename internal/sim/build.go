package sim

import (
	"iter"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Construction (Lane B, #7).
//
// Each tick runs in two halves around the economy:
//
//  1. collectBuilds (called by updateEconomy) lists every build in progress:
//     a builder whose current order is a placed, unfinished structure within
//     its build range, and every finished factory with a non-empty queue.
//     It only reads state.
//  2. updateConstruction applies the progress the economy granted, then does
//     the order bookkeeping in unit-ID order: walking into range, placing new
//     structures (Built = 0), joining a structure another builder already
//     started, finishing orders, and spawning factory output.
//
// Builders walk into range with an ordinary OrderMove inserted in front of the
// build order (Lane A's movement executes it). The move is dropped as soon as
// the builder is in range. If the move ends and the site is still out of
// range, the builder approaches again as long as each attempt got it closer
// (up to maxApproaches attempts in a row); an attempt that made no progress
// means the site is unreachable and the build order is dropped. Being in
// range resets this, so a builder pushed away mid-build always walks back
// (T10 fix: the order used to be dropped on any second approach, abandoning
// half-built structures).
//
// Assist (T10, CmdAssist): a builder told to assist an unfinished structure
// gets an ordinary build order with Target already set, so it walks into
// range and adds its build rate like any helper. Assisting a finished
// factory gives an OrderAssist: the builder walks into range and adds its
// build rate to the factory's current queue item (a BuildJob with Assist
// set). With no order behind it that goes on for as long as the factory exists
// (an empty queue just idles it). With one waiting, the builder moves on to it
// once the factory has nothing left to build (helpOver), or, when the queue
// goes round, once the item in production is done (relieve).
//
// Follow assist (G6): a builder following a unit that is building helps build
// the same target while keeping its follow order (followBuild in follow.go
// adds its job here; updateFollow walks it into reach and back).
//
// Rally points (T10, CmdSetRally): a factory with a Rally point gives each
// unit it spawns a move order there.

// placement.AssistDist is how close (world units) a build order must be to an
// unfinished structure of the same def and owner to help build it instead of
// being rejected as overlapping. Selecting several builders and placing one
// structure sends the same position to all of them.

// rallyGroup is the Group of the move order a factory gives a new unit to its
// rally point: units arriving one by one at a crowded rally point stop
// within the arrival radius of a group this size instead of shoving.
const rallyGroup = 9

// maxApproaches bounds how many approach moves in a row a builder makes
// without reaching build range before it drops the order.
const maxApproaches = 5

// approachProgress is how much closer (world units) an approach must get the
// builder to its site for another approach to be worth trying.
const approachProgress = 1.0

// approachGiveUp is how many ticks an approach move may go without progress
// (movement's stall counter: pressed against structures it can't get past)
// before it ends; approach then decides from the progress made whether to try
// again or drop the build order. Without it a builder wedged short of range
// pressed on forever (T17).
const approachGiveUp = 3 * TickRate

// buildState is per-unit construction bookkeeping. Not part of the protocol.
type buildState struct {
	approach   Order // builders: the build order (Target zeroed) we already walked toward
	approached bool
	from       float64 // builders: distance to the site when the current approach started
	tries      int     // builders: approaches in a row without reaching build range

	working Order // builders: the build order (Target zeroed) we reached range of (T17 hold range)
	worked  bool

	def      protocol.DefID // factories: the queue item progress belongs to
	progress float64        // factories: progress of def, 0..1
}

// CanPlace reports whether owner may place a structure of def at pos on body:
// it must be a structure on an existing body with terrain, and pass the shared
// rules in internal/placement (metal spots, land/water, overlap with assist).
func (w *World) CanPlace(owner protocol.PlayerID, def *defs.Def, body protocol.BodyID, pos mathx.Vec3) bool {
	_, _, fit := w.placement(owner, def, body, pos)
	return fit == siteFree
}

// siteFit says whether a structure can go on a site.
type siteFit uint8

const (
	siteBlocked siteFit = iota
	siteFree
	siteTaken // only enemy structures that the owner hasn't seen are in the way
)

// placement validates a site with placement.Check, the rules the client and
// the AI share. It returns the snapped direction (a metal extractor is
// centered on its spot), and the unfinished structure to help build if the
// site is one already started.
func (w *World) placement(owner protocol.PlayerID, def *defs.Def, body protocol.BodyID, pos mathx.Vec3) (dir mathx.Vec3, assist *Unit, fit siteFit) {
	b := w.Body(body)
	if b == nil || b.Terrain == nil || def == nil {
		return dir, nil, siteBlocked
	}
	r := placement.Check(placeTerrain(b), placeDef(def), owner, pos.Norm(), w.structuresOn(body, 0))
	if !r.OK {
		if r.Reason == placement.Overlap && placement.Check(placeTerrain(b), placeDef(def), owner, pos.Norm(), w.structuresOn(body, owner)).OK {
			return r.Dir, nil, siteTaken
		}
		return r.Dir, nil, siteBlocked
	}
	if r.Assist != 0 {
		assist = w.Unit(r.Assist)
	}
	return r.Dir, assist, siteFree
}

// placeTerrain is b's terrain as placement sees it (b.Terrain must be set).
func placeTerrain(b *Body) placement.Terrain {
	pl := b.Terrain
	return placement.Terrain{Radius: b.Radius, Cells: pl.Cells, Water: pl.Water, Cliff: pl.Cliff,
		MetalSpots: pl.MetalSpots, Loc: pl.Locator(), Lava: !pl.Sails(), Gas: pl.Kind.Gas()}
}

// placeDef is def as placement sees it.
func placeDef(d *defs.Def) placement.Def {
	return placement.Def{ID: d.ID, Structure: d.Kind == protocol.DefStructure, Radius: d.Radius,
		Layer: d.Layer, NeedsMetalSpot: d.NeedsMetalSpot, NeedsGas: d.NeedsGas, Upgrades: d.Upgrades}
}

// structuresOn yields every structure (finished or not) on body that viewer
// knows of (0: all of them), by ID.
func (w *World) structuresOn(body protocol.BodyID, viewer protocol.PlayerID) iter.Seq[placement.Structure] {
	return func(yield func(placement.Structure) bool) {
		for _, u := range w.Units {
			if u.Body != body || u.Def.Kind != protocol.DefStructure || !w.unitVisibleTo(viewer, u) && !w.remembers(viewer, u.ID) {
				continue
			}
			s := placement.Structure{ID: u.ID, Owner: u.Owner, Def: u.Def.ID, Dir: u.Pos.Norm(),
				Radius: u.Def.Radius, Built: u.Built, Orbit: u.Layer == protocol.LayerOrbital}
			if !yield(s) {
				return
			}
		}
	}
}

// surfaceDist is the great-circle distance between two planet-local points,
// measured at the body's base radius.
func surfaceDist(b *Body, p, q mathx.Vec3) float64 {
	return float64(p.Norm().AngleTo(q.Norm()) * b.Radius)
}

// inBuildRange reports whether builder u is within reach of a structure of def
// at pos: BuildRange from its footprint (center distance BuildRange + radius).
// Approach moves walk this far in, and a builder starts work here.
func (w *World) inBuildRange(u *Unit, def *defs.Def, pos mathx.Vec3) bool {
	b := w.Body(u.Body)
	return b != nil && surfaceDist(b, u.Pos, pos) <= u.Def.BuildRange+def.Radius
}

// inHoldRange reports whether u is within reach of def at pos plus its own
// radius: BuildRange measured edge to edge.
func (w *World) inHoldRange(u *Unit, def *defs.Def, pos mathx.Vec3) bool {
	b := w.Body(u.Body)
	return b != nil && surfaceDist(b, u.Pos, pos) <= u.Def.BuildRange+def.Radius+u.Def.Radius
}

// canWork reports whether builder u may work on its build or assist order o
// (on a structure of def at pos) this tick. Within reach always; and once it
// has reached range for this order, as long as it stays within hold range
// (T17 hysteresis). Without the slack, a builder that stopped exactly at the
// edge of reach and was pushed a fraction of a unit out (separation, often
// out of a structure it overlapped) walked back in, stopped at the edge
// again, and cycled every few ticks forever.
func (w *World) canWork(u *Unit, o Order, def *defs.Def, pos mathx.Vec3) bool {
	if w.inBuildRange(u, def, pos) {
		return true
	}
	return u.build.holds(o) && w.inHoldRange(u, def, pos)
}

// orderKey is o as the build bookkeeping identifies it: Target zeroed, since
// placing the structure sets it on the same order.
func orderKey(o Order) Order {
	o.Target = 0
	return o
}

// holds reports whether the builder already reached range for order o.
func (b *buildState) holds(o Order) bool {
	return b.worked && b.working == orderKey(o)
}

// buildRequest is builder b's full-speed request for item: econ.RequestFor
// its cost, with the energy rate set by b's EnergyPerMetal when b is a mobile
// builder working on a structure (R2, defs.EnergyRate).
func buildRequest(b, item *defs.Def) econ.Request {
	r := econ.RequestFor(item.Cost, b.BuildRate)
	r.Energy = defs.EnergyRate(b, item, r.Metal, r.Energy)
	return r
}

// collectBuilds returns this tick's builds in progress, sorted by Builder ID,
// each with its full-speed econ.Request. updateEconomy grants them a Factor.
// It reuses w.builds' storage and does not change any unit.
func (w *World) collectBuilds() []BuildJob {
	jobs := w.builds[:0]
	for _, u := range w.Units {
		if u.Built < 1 || u.off {
			continue
		}
		if u.Def.ArmCost > 0 && u.Ammo < u.Def.Magazine {
			jobs = append(jobs, BuildJob{Builder: u.ID, Owner: u.Owner, Arm: true, Req: econ.RequestFor(protocol.Cost{Metal: u.Def.ArmCost}, u.Def.ArmRate)})
			continue
		}
		if len(u.Orders) > 0 && u.Orders[0].Kind == OrderAssist {
			f := w.Unit(u.Orders[0].Target)
			if f == nil || f.Built < 1 || !w.canWork(u, u.Orders[0], f.Def, f.Pos) {
				continue
			}
			if d := f.producing(); d != nil {
				jobs = append(jobs, BuildJob{Builder: u.ID, Target: f.ID, Owner: u.Owner, Assist: true,
					Req: buildRequest(u.Def, d)})
			}
			continue
		}
		if len(u.Orders) > 0 && u.Orders[0].Kind == OrderBuild && u.Orders[0].Target != 0 {
			t := w.Unit(u.Orders[0].Target)
			if t == nil || t.Built >= 1 || !w.canWork(u, u.Orders[0], t.Def, t.Pos) {
				continue
			}
			jobs = append(jobs, BuildJob{Builder: u.ID, Target: t.ID, Owner: u.Owner,
				Req: buildRequest(u.Def, t.Def)})
			continue
		}
		if j, ok := w.followBuild(u); ok { // G6: a follower helping its leader build
			jobs = append(jobs, j)
			continue
		}
		if j, ok := w.repairBuild(u); ok {
			jobs = append(jobs, j)
			continue
		}
		if u.Def.Kind == protocol.DefStructure {
			if d := u.producing(); d != nil {
				jobs = append(jobs, BuildJob{Builder: u.ID, Owner: u.Owner,
					Req: buildRequest(u.Def, d)})
			}
		}
	}
	return jobs
}

// producing returns the def factory f is building right now: the front of
// its queue, unless that is already finished and waiting for room to spawn, or
// a missile it has no room for.
// nil if there is nothing to build.
func (f *Unit) producing() *defs.Def {
	if len(f.Queue) == 0 || f.off {
		return nil
	}
	d := f.tech.get(f.Queue[0])
	if d == nil || (f.build.def == d.ID && f.build.progress >= 1) || d.Ammo && f.Ammo >= f.Def.Magazine {
		return nil
	}
	return d
}

// queueProgress is factory f's progress (0..1) on the front of its queue, as
// the snapshot shows it: 0 for an empty queue or an item not started yet.
func (f *Unit) queueProgress() float64 {
	if len(f.Queue) == 0 || f.build.def != f.Queue[0] {
		return 0
	}
	return f.build.progress
}

// updateConstruction applies this tick's granted progress, then executes
// build orders and factory queues in unit-ID order.
func (w *World) updateConstruction() {
	for _, u := range w.Units {
		u.building, u.combat.buildFace = 0, 0
	}
	for _, j := range w.builds {
		p := float64(j.Req.Progress * j.Factor * TickDT)
		if j.Arm {
			if u := w.Unit(j.Builder); u != nil {
				if u.build.progress += p; u.build.progress >= 1 {
					u.build.progress = 0
					u.Ammo++
				}
			}
			continue
		}
		if j.Repair {
			if t := w.Unit(j.Target); t != nil {
				t.Health = min(t.Def.MaxHealth, t.Health+float64(p*t.Def.MaxHealth))
				w.markBuilding(j.Builder, t.ID, p)
			}
			continue
		}
		if j.Target != 0 && !j.Assist {
			if t := w.Unit(j.Target); t != nil && t.Built < 1 {
				grow(t, p)
				if t.Built >= 1 && t.Def.Upgrades != "" {
					w.dropUpgraded(t)
				}
				if t.Built >= 1 && t.Def.Becomes != "" {
					w.become(t)
				}
				w.markBuilding(j.Builder, t.ID, p)
			}
			continue
		}
		fid := j.Builder // the factory's own job
		if j.Assist {
			fid = j.Target // a builder helping the factory
		}
		if f := w.Unit(fid); f != nil && len(f.Queue) > 0 {
			if f.build.def != f.Queue[0] {
				f.build.def, f.build.progress = f.Queue[0], 0
			}
			f.build.progress = min(1, f.build.progress+p)
			w.markBuilding(j.Builder, f.ID, p) // units in production are not entities yet: the factory stands in
		}
	}
	w.builds = w.builds[:0]

	// Spawning appends to w.Units; new units start next tick.
	for i, n := 0, len(w.Units); i < n; i++ {
		u := w.Units[i]
		if u.Def.Kind == protocol.DefStructure {
			w.updateFactory(u)
		} else {
			w.updateBuildOrder(u)
		}
	}
}

// become turns the finished frame t into the titan it was built as: the same
// entity (selections, groups and orders on it stay), now free to move.
func (w *World) become(t *Unit) {
	b, d := w.Body(t.Body), t.tech.get(t.Def.Becomes)
	for _, u := range w.Units { // done for builders still on their way, too: the site is free again, and they would start another
		if u.Owner == t.Owner {
			w.dropBuildOrders(u, t, b)
		}
	}
	t.Def, t.Layer, t.Health = d, d.Layer, d.MaxHealth*t.Health/t.Def.MaxHealth
	t.Orders, t.move = nil, moveState{}
	if d.Layer == protocol.LayerAir {
		t.takeoff = takeoff{tick: 1, from: t.Alt} // from where it stands (air.go)
	}
}

// dropBuildOrders takes the orders to build t, and the walks there, off u's list.
func (w *World) dropBuildOrders(u, t *Unit, b *Body) {
	builds := func(o *Order) bool {
		return o.Kind == OrderBuild && o.Def == t.Def.ID && o.Body == t.Body && surfaceDist(b, o.Pos, t.Pos) <= placement.AssistDist
	}
	for i := len(u.Orders) - 1; i >= 0; i-- {
		if !builds(&u.Orders[i]) {
			continue
		}
		from := i
		if i == 1 && u.Orders[0].Kind == OrderMove && u.Orders[0].Pos == u.Orders[1].Pos {
			from = 0
		}
		if from == 0 {
			u.move = moveState{}
		}
		u.Orders = slices.Delete(u.Orders, from, i+1)
		i = from
	}
	if len(u.Orders) == 0 {
		u.Orders = nil
	}
}

// dropUpgraded takes away the structure that t, just finished, was built on
// top of. It leaves no wreck and isn't a loss.
func (w *World) dropUpgraded(t *Unit) {
	b := w.Body(t.Body)
	for _, u := range w.Units {
		if u.Def.ID == t.Def.Upgrades && u.Owner == t.Owner && u.Body == t.Body && surfaceDist(b, u.Pos, t.Pos) <= placement.AssistDist {
			w.removeUnit(u.ID)
			return
		}
	}
}

// markBuilding records that builder put progress p into target this tick
// (UnitState.Building, for V4 build beams; combat.buildFace, which the next
// tick's updateCombat faces, B1). A stalled job (p = 0, efficiency 0) does
// not count.
func (w *World) markBuilding(builder, target protocol.EntityID, p float64) {
	if p <= 0 {
		return
	}
	if b := w.Unit(builder); b != nil {
		b.building, b.combat.buildFace = target, target
	}
}

// grow advances a structure under construction by p (0..1 of the build);
// health rises with progress.
func grow(t *Unit, p float64) {
	before := t.Built
	t.Built = min(1, t.Built+p)
	t.Health = min(t.Def.MaxHealth, t.Health+float64(t.Def.MaxHealth*(t.Built-before)))
}

// updateBuildOrder executes a mobile builder's current build order.
func (w *World) updateBuildOrder(u *Unit) {
	if len(u.Orders) == 0 {
		return
	}
	// An approach move inserted by us (same position as the build order
	// behind it) ends as soon as the builder is in reach. It also ends when it
	// stalls (pressed against structures): within hold range the builder
	// works from there; after approachGiveUp anywhere, approach decides.
	if o := u.Orders[0]; o.Kind == OrderMove && len(u.Orders) > 1 {
		next := u.Orders[1]
		if (next.Kind == OrderBuild || next.Kind == OrderAssist) && next.Pos == o.Pos && next.Body == o.Body {
			if d := u.tech.get(next.Def); d != nil {
				taken := false
				if next.Kind == OrderBuild && next.Target == 0 && w.tick == w.visTick { // the owner may see now what is there: no need to go on
					_, _, fit := w.placement(u.Owner, d, next.Body, next.Pos)
					taken = fit == siteBlocked
				}
				if f := w.Unit(next.Target); next.Kind == OrderAssist && len(u.Orders) > 2 && f != nil && f.helpOver() {
					taken = true // nothing to help with any more: the next case ends that order too
				}
				switch {
				case taken:
					u.popOrder()
				case w.inBuildRange(u, d, next.Pos):
					u.popOrder()
				case u.move.stall >= StallTicks && w.inHoldRange(u, d, next.Pos):
					u.popOrder()
					u.build.reached(next)
				case u.move.stall >= approachGiveUp:
					u.popOrder()
				}
			}
		}
	}
	if len(u.Orders) > 0 && u.Orders[0].Kind == OrderAssist {
		f := w.Unit(u.Orders[0].Target)
		switch {
		case f == nil:
			w.endBuildOrder(u) // the factory was destroyed
		case len(u.Orders) > 1 && f.helpOver():
			w.endBuildOrder(u) // on to what was ordered next
		case !w.canWork(u, u.Orders[0], f.Def, f.Pos):
			w.approach(u)
		default:
			u.build.reached(u.Orders[0])
		}
		return
	}
	if len(u.Orders) == 0 || u.Orders[0].Kind != OrderBuild {
		return
	}
	o := &u.Orders[0]
	def := u.tech.get(o.Def)
	if o.Target != 0 {
		t := w.Unit(o.Target)
		switch {
		case t == nil || t.Built >= 1:
			w.endBuildOrder(u) // finished (by us or a helper) or destroyed
		case !w.canWork(u, *o, t.Def, t.Pos):
			w.approach(u)
		default:
			u.build.reached(*o)
		}
		return
	}
	dir, assist, fit := w.placement(u.Owner, def, o.Body, o.Pos)
	switch {
	case fit == siteBlocked:
		w.endBuildOrder(u) // the site was taken since the order was given, or the owner sees now that it is
	case !w.canWork(u, *o, def, dir):
		w.approach(u)
	case fit == siteTaken:
		w.endBuildOrder(u)
	case assist != nil:
		o.Target = assist.ID
		u.build.reached(*o)
	default:
		u.build.reached(*o)
		s := w.SpawnUnit(def, u.Owner, o.Body, dir)
		if s == nil {
			w.endBuildOrder(u)
			return
		}
		s.Built, s.Health = 0, 1
		if o.Facing != (mathx.Vec3{}) {
			s.Forward = placement.Facing(dir, o.Facing) // again: a metal spot moves the site
		}
		o.Target = s.ID
	}
}

// helps reports whether builder u can work on structure t from where it is: on
// the ground or in orbit like itself, or something it could build.
func (u *Unit) helps(t *Unit) bool {
	return (t.Layer == protocol.LayerOrbital) == (u.Layer == protocol.LayerOrbital) || slices.Contains(u.Def.Builds, t.Def.ID)
}

// startAssist turns a CmdAssist into an order for mobile unit u: a build
// order on an unfinished structure (Target set, so it joins that build), or
// an OrderAssist on a finished factory. Targets must be u's owner's
// structures on u's body; anything else is ignored. u must be a builder.
func (w *World) startAssist(u *Unit, c protocol.Command) {
	t := w.Unit(c.Target)
	if len(u.Def.Builds) == 0 || u.Def.BuildRate <= 0 || t == nil || t.Owner != u.Owner ||
		t.Def.Kind != protocol.DefStructure || !u.helps(t) || t.Built >= 1 && len(t.Def.Builds) == 0 || !w.reach(u, t.Body, &c.Append, len(c.Units)) {
		return
	}
	o := Order{Body: t.Body, Pos: t.Pos.Norm(), Def: t.Def.ID, Target: t.ID}
	if o.Kind = OrderBuild; t.Built >= 1 {
		o.Kind = OrderAssist
	}
	u.addOrder(o, c.Append)
}

// approach sends u toward its build site. A repeat approach (the last one
// ended out of range) is made only if the last one got u at least
// approachProgress closer and fewer than maxApproaches were made in a row;
// otherwise the site is unreachable and the order is dropped.
func (w *World) approach(u *Unit) {
	key := orderKey(u.Orders[0])
	d := math.Inf(1)
	if b := w.Body(u.Body); b != nil {
		d = surfaceDist(b, u.Pos, key.Pos)
	}
	if u.build.approached && u.build.approach == key {
		if d > u.build.from-approachProgress || u.build.tries >= maxApproaches {
			w.endBuildOrder(u)
			return
		}
	} else {
		u.build.approach, u.build.approached, u.build.tries = key, true, 0
	}
	u.build.from = d
	u.build.tries++
	mv := Order{Kind: OrderMove, Body: key.Body, Pos: key.Pos}
	if def := u.tech.get(key.Def); def != nil {
		mv.Within = within(u.Def.BuildRange + def.Radius)
	}
	u.Orders = slices.Insert(u.Orders, 0, mv)
	u.move = moveState{}
}

// within is Order.Within for an approach to something that u reaches from reach
// away: a little less, or it might stop a hair too far out.
func within(reach float64) float64 { return max(reach-withinSlack, 1) }

// withinSlack is that little.
const withinSlack = 2.0

// endBuildOrder pops u's current (build) order.
func (w *World) endBuildOrder(u *Unit) {
	u.popOrder()
	u.build.forgetOrder()
}

// forgetOrder clears a builder's per-order bookkeeping (approach attempts and
// the hold-range claim). Called whenever its build order ends or its orders
// are replaced or cleared, so a later order for the same site starts fresh:
// without it, re-issuing a stopped build let the builder skip the approach
// from inside hold range (T17 review).
func (b *buildState) forgetOrder() {
	b.approach, b.approached, b.from, b.tries = Order{}, false, 0, 0
	b.working, b.worked = Order{}, false
}

// reached records that the builder is in range for order o: the approach
// bookkeeping is cleared (a later approach starts fresh) and it may keep
// working on o within hold range (canWork).
func (b *buildState) reached(o Order) {
	b.approach, b.approached, b.from, b.tries = Order{}, false, 0, 0
	b.working, b.worked = orderKey(o), true
}

// updateFactory keeps a factory's progress in step with its queue and spawns
// the front item once it is done. Cancelling the item in production discards
// its progress (resources already spent are not refunded, as in a flow economy).
func (w *World) updateFactory(f *Unit) {
	if f.pad > 0 {
		f.pad--
	}
	if len(f.Queue) == 0 {
		f.build.def, f.build.progress = "", 0
		return
	}
	if f.build.def != f.Queue[0] {
		f.build.def, f.build.progress = f.Queue[0], 0
		return
	}
	if f.build.progress < 1 {
		return
	}
	if d := f.tech.get(f.build.def); d != nil && d.Ammo {
		f.load(d)
	} else if d != nil && !w.spawnFromFactory(f, d) {
		return // no free exit cell this tick; try again next tick
	}
	round := f.repeat && !f.onceIn
	f.unqueue(0)
	if round { // to the back of the line: the queue goes round (PA's continuous build)
		f.Queue = append(f.Queue, f.build.def)
		w.relieve(f)
	}
	if len(f.Queue) == 0 {
		f.Queue = nil
	}
	f.build.def, f.build.progress = "", 0
}

// helpOver reports whether factory f has nothing for helpers to build: its queue
// is empty, it is switched off, or it is a silo with no room for another missile.
func (f *Unit) helpOver() bool {
	if len(f.Queue) == 0 || f.off {
		return true
	}
	d := f.tech.get(f.Queue[0])
	return d == nil || d.Ammo && f.Ammo >= f.Def.Magazine
}

// relieve lets the builders go that help factory f and have something else to
// do after it. Its queue goes round, so it will never be empty.
func (w *World) relieve(f *Unit) {
	for _, u := range w.Units {
		if len(u.Orders) > 1 && u.Orders[0].Kind == OrderAssist && u.Orders[0].Target == f.ID {
			w.endBuildOrder(u)
		}
	}
}

// queueFirst puts d next in factory f's queue: behind what is in production and
// what was ordered this way before.
func (f *Unit) queueFirst(d protocol.DefID) {
	if len(f.Queue) == 0 {
		f.Queue, f.onceIn = append(f.Queue, d), true
		return
	}
	f.once++
	f.Queue = slices.Insert(f.Queue, f.once, d)
}

// unqueue takes entry i out of factory f's queue.
func (f *Unit) unqueue(i int) {
	f.Queue = slices.Delete(f.Queue, i, i+1)
	if i == 0 {
		f.onceIn = f.once > 0
	}
	if i <= f.once && f.once > 0 {
		f.once--
	}
}

// spawnFromFactory places a finished unit of d just outside factory f, on the
// first passable cell for d's layer, trying 8 directions starting at the
// factory's front. The unit faces away from the factory.
func (w *World) spawnFromFactory(f *Unit, d *defs.Def) bool {
	if f.Def.Holds > 0 {
		if len(f.stock) < f.Def.Holds {
			f.stock = append(slices.Clone(f.stock), d.ID)
			return true
		}
		return false
	}
	b := w.Body(f.Body)
	if b == nil || b.Terrain == nil || f.pad > 0 {
		return false
	}
	up := f.Pos.Norm()
	fwd := f.Forward.ProjectOnPlane(up).Norm()
	if fwd == (mathx.Vec3{}) {
		fwd = defaultForward(up)
	}
	left := up.Cross(fwd)
	dist := f.Def.Radius + d.Radius + 2
	home := w.waterside(f, b, d.Layer)
	probe := &Unit{Def: d, Body: f.Body, Layer: d.Layer}
	for k := range 40 {
		a := float64(k-16) * math.Pi / 8
		if k < 16 { // out of the door, or else as close to it as no other structure is in the way
			a = float64((k+1)/2) * math.Pi / 8
			if k%2 == 0 {
				a = -a
			}
		}
		if k == 32 { // no room all round: farther out
			dist += float64(1.5 * d.Radius)
		}
		h := fwd.Scale(mathx.Cos(a)).Add(left.Scale(mathx.Sin(a)))
		dir, out := advance(up, h, dist/b.Radius)
		if k < 16 && w.standsIn(probe, b, dir) != nil {
			continue
		}
		if !passableFor(b, moves(d), dir) || home >= 0 && b.Nav.Component(d.Layer, b.Nav.Locator().Nearest(dir)) != home {
			continue
		}
		spot := mathx.Vec3{} // where it waits (rally.go); looked for before it stands in the way itself
		if f.Rally != (mathx.Vec3{}) {
			spot = w.rallySpot(f, d, f.Rally)
		} else {
			spot = w.exitSpot(f, d, dir)
		}
		u := w.SpawnUnit(d, f.Owner, f.Body, dir)
		if u == nil {
			return false
		}
		if o := out.ProjectOnPlane(u.Pos.Norm()).Norm(); o != (mathx.Vec3{}) {
			u.Forward = o
		}
		u.fire = f.fire
		if u.Layer == protocol.LayerAir {
			w.takeOff(u, b) // air.go
		}
		if f.Rally != (mathx.Vec3{}) && d.Speed > 0 {
			if f.RallyRadius > 0 { // G14 patrol rally (patrol.go)
				u.Orders = append(u.Orders, Order{Kind: OrderPatrol, Body: f.Body, Pos: f.Rally, Radius: f.RallyRadius, Group: 1})
			} else {
				u.Orders = append(u.Orders, Order{Kind: OrderMove, Body: f.Body, Pos: spot, Group: rallyGroup})
			}
		} else if spot != (mathx.Vec3{}) {
			u.Orders = append(u.Orders, Order{Kind: OrderMove, Body: f.Body, Pos: spot, Group: rallyGroup})
		}
		if f.Def.Rocket {
			if len(u.Orders) == 0 { // out of the way of the next one
				u.Orders = append(u.Orders, Order{Kind: OrderMove, Body: f.Body, Pos: dir.Scale(b.Radius), Group: rallyGroup})
			}
			w.liftOff(u, f, b) // liftoff.go
		}
		return true
	}
	return false
}

// waterside is the body of water that ship factory f stands on, which its ships
// must come out in (not in a pond next door), or -1 where that says nothing.
func (w *World) waterside(f *Unit, b *Body, layer protocol.Layer) int32 {
	if layer != protocol.LayerNaval || b.Nav == nil {
		return -1
	}
	return b.Nav.Component(layer, f.Cell)
}

// passableFor reports whether a unit of layer may stand at direction dir.
func passableFor(b *Body, layer protocol.Layer, dir mathx.Vec3) bool {
	switch layer {
	case protocol.LayerLand:
		return !b.Terrain.WaterAt(dir)
	case protocol.LayerNaval:
		return b.Terrain.WaterAt(dir) && b.Terrain.Sails()
	default:
		return true
	}
}

// MadeSoFar is how much of the front of its queue factory f has made, 0..1.
func (f *Unit) MadeSoFar() float64 { return f.queueProgress() }
