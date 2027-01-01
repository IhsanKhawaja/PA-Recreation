package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Wreckage and reclaim (R6), with Planetary Annihilation's rules.
//
// A unit or structure that is destroyed leaves a wreck holding WreckShare of
// the metal that went into it, less what the killing blow did beyond its last
// health. Wrecks lie still, block nothing and stay until somebody reclaims
// them: whose unit it was doesn't matter. Aircraft fall to the ground and
// ships settle at the surface; what dies in orbit burns up.
//
// A builder told to reclaim (CmdReclaim) one wreck, or every wreck in a
// circle, walks into build range and takes its metal at its build rate,
// paying the energy it would pay to build that much. The metal counts as
// income of the next tick, so builds can use it at once and the resource bar
// shows it. A builder waits while its owner's metal storage is full.
//
// Fog of war works as for ghosts (ghosts.go): a team knows a wreck as it last
// saw it, and only finds out that it is gone by looking.

const (
	// WreckShare is the part of a unit's cost its wreck holds (PA: half).
	WreckShare = 0.5
	// MaxWrecks bounds how many wrecks there can be, for the tick and the
	// screen. Past it the ones holding the least metal go first.
	MaxWrecks = 4000
)

// Wreck is what is left of a destroyed unit. It keeps the unit's ID, which is
// never used again.
type Wreck struct {
	ID      protocol.EntityID
	Def     *defs.Def
	Body    protocol.BodyID
	Pos     mathx.Vec3
	Forward mathx.Vec3
	Cell    int32
	Metal   float64 // 0 = gone, and kept only until everybody who remembers it has seen that

	seen [MaxPlayers]float64 // per player (index ID-1): Metal when its team last saw it, 0 = never, or known to be gone
}

// reclaimJob is one builder at work on one wreck, or standing unit, this tick.
type reclaimJob struct {
	unit   *Unit
	wreck  protocol.EntityID
	stands bool // a standing unit
}

// Wreck returns the wreck with the given ID, or nil if its metal is gone.
func (w *World) Wreck(id protocol.EntityID) *Wreck {
	if k := w.wreckAt(id); k != nil && k.Metal > 0 {
		return k
	}
	return nil
}

// wreckAt is Wreck, but also finds the empty ones that somebody still
// remembers.
func (w *World) wreckAt(id protocol.EntityID) *Wreck {
	i, ok := slices.BinarySearchFunc(w.Wrecks, id, func(k Wreck, id protocol.EntityID) int { return cmp.Compare(k.ID, id) })
	if !ok {
		return nil
	}
	return &w.Wrecks[i]
}

// leaveWreck turns u, which just died, into a wreck (removeDead).
func (w *World) leaveWreck(u *Unit) {
	b := w.Body(u.Body)
	if b == nil || b.Terrain == nil || u.Layer == protocol.LayerOrbital {
		return
	}
	over := mathx.Clamp(-u.Health/u.Def.MaxHealth, 0, 1)
	metal := float64(float64(u.Def.Cost.Metal*u.Built) * float64(WreckShare*(1-over)))
	if metal < 1 {
		return
	}
	k := Wreck{ID: u.ID, Def: u.Def, Body: u.Body, Pos: u.Pos, Forward: u.Facing(), Cell: u.Cell, Metal: metal}
	if u.Layer == protocol.LayerAir {
		k.Pos = w.groundAt(u.Body, u.Pos)
	}
	for i := range min(len(w.Players), MaxPlayers) {
		if u.Owner == w.Players[i].ID || w.CellVisible(w.Players[i].ID, k.Body, k.Cell) {
			k.seen[i] = metal
			w.wreckNews[i+1] = true
		}
	}
	w.wreckNews[0] = true
	w.Wrecks = append(w.Wrecks, k)
}

// sortWrecks puts the wrecks of the units that died this tick in their place,
// and drops the smallest when there are too many.
func (w *World) sortWrecks() {
	slices.SortFunc(w.Wrecks, func(a, b Wreck) int { return cmp.Compare(a.ID, b.ID) })
	if len(w.Wrecks) <= MaxWrecks {
		return
	}
	metal := make([]float64, len(w.Wrecks))
	for i := range w.Wrecks {
		metal[i] = w.Wrecks[i].Metal
	}
	slices.Sort(metal)
	drop := len(metal) - MaxWrecks*9/10 // some room, so this stays rare
	least := metal[drop-1]
	w.Wrecks = slices.DeleteFunc(w.Wrecks, func(k Wreck) bool {
		if drop > 0 && k.Metal <= least {
			drop--
			return true
		}
		return false
	})
	for i := range w.wreckNews {
		w.wreckNews[i] = true
	}
}

// updateWreckSight brings every team's knowledge of the wrecks up to date
// with the grids just computed (updateVision), and forgets the gone ones that
// nobody remembers any more.
func (w *World) updateWreckSight() {
	for i := range w.Wrecks {
		k := &w.Wrecks[i]
		for t := range min(len(w.Players), MaxPlayers) {
			if k.seen[t] != k.Metal && w.CellVisible(w.Players[t].ID, k.Body, k.Cell) {
				k.seen[t] = k.Metal
				w.wreckNews[t+1] = true
			}
		}
	}
	w.Wrecks = slices.DeleteFunc(w.Wrecks, func(k Wreck) bool { return k.Metal <= 0 && k.seen == [MaxPlayers]float64{} })
}

// wreckStates is the wrecks viewer knows, as it last saw them (viewer 0: all,
// as they are). The slice is made anew when something about it changes and
// never written again, so snapshots can share it.
func (w *World) wreckStates(viewer protocol.PlayerID) []protocol.WreckState {
	if int(viewer) >= len(w.wreckNews) {
		return nil
	}
	if !w.wreckNews[viewer] {
		return w.wreckList[viewer]
	}
	out := make([]protocol.WreckState, 0, len(w.Wrecks))
	for i := range w.Wrecks {
		k := &w.Wrecks[i]
		metal := k.Metal
		if viewer != 0 {
			metal = k.seen[viewer-1]
		}
		if metal > 0 {
			out = append(out, protocol.WreckState{ID: k.ID, Def: k.Def.ID, Body: k.Body, Pos: k.Pos, Forward: k.Forward, Metal: metal})
		}
	}
	w.wreckNews[viewer], w.wreckList[viewer] = false, out
	return out
}

// applyReclaim handles CmdReclaim for u: Target names one wreck, else every
// wreck in the circle (Pos, Radius) is meant.
func (w *World) applyReclaim(u *Unit, c protocol.Command) {
	if u.Def.Speed <= 0 || u.Def.BuildRate <= 0 || u.Def.BuildRange <= 0 {
		return
	}
	o := Order{Kind: OrderReclaim, Body: c.Body}
	if t := w.Unit(c.Target); t != nil {
		w.orderDismantle(u, t, c) // takeapart.go
		return
	}
	if c.Target != 0 {
		k := w.wreckAt(c.Target) // maybe gone by now: the builder finds out when it gets there
		if k == nil || !w.knowsWreck(u.Owner, k) {
			return
		}
		o.Target, o.Pos, o.Body = k.ID, k.Pos, k.Body
	} else {
		b := w.Body(c.Body)
		if b == nil || c.Radius <= 0 || c.Pos == (mathx.Vec3{}) {
			return
		}
		o.Pos, o.Radius = c.Pos, clampPatrolRadius(b, c.Radius)
	}
	if w.reach(u, o.Body, &c.Append, len(c.Units)) {
		u.addOrder(o, c.Append)
	}
}

func (w *World) knowsWreck(p protocol.PlayerID, k *Wreck) bool {
	return p > 0 && int(p) <= MaxPlayers && k.seen[p-1] > 0
}

const (
	// maxReclaimTries is how many walks toward a wreck may end out of reach of
	// it before the builder gives up on it,
	maxReclaimTries = 3
	// and maxReclaimSkips how many wrecks in a row it gives up on before it
	// drops the order.
	maxReclaimSkips = 3
)

// updateReclaim runs every reclaim order: picking the next wreck, walking
// there, and listing who works on what this tick (w.reclaims) for the economy.
func (w *World) updateReclaim() {
	w.reclaims = w.reclaims[:0]
	for _, u := range w.Units {
		u.reclaiming = 0
		if len(u.Orders) == 0 || u.Built < 1 || u.InTransit() {
			continue
		}
		walking := u.Orders[0].Approach && len(u.Orders) > 1 && u.Orders[1].Kind == OrderReclaim
		if !walking && u.Orders[0].Kind != OrderReclaim {
			continue
		}
		o := &u.Orders[0]
		if walking {
			o = &u.Orders[1]
		}
		if t := w.Unit(o.Target); t != nil { // it still stands
			w.dismantle(u, o, walking, t)
			continue
		}
		k := w.reclaimable(u, o.Target)
		if k == nil {
			if walking {
				u.popOrder()
				o = &u.Orders[0]
				walking = false
			}
			o.Leg = 0
			if o.Radius <= 0 || !w.nextWreck(u, o) {
				u.popOrder()
				continue
			}
			k = w.wreckAt(o.Target)
		}
		if w.inReach(u, k) {
			o.Leg = 0
			if walking {
				u.popOrder()
			}
			p := w.player(u.Owner)
			if p != nil && p.reclaimRoom > 0 { // else it waits: the storage is full
				u.reclaiming = k.ID
				w.reclaims = append(w.reclaims, reclaimJob{u, k.ID, false})
			} else if o.Auto { // a builder on patrol goes on instead
				u.popOrder()
			}
			continue
		}
		if walking {
			continue
		}
		if o.Leg > 0 && o.Leg%maxReclaimTries == 0 { // can't get to it: another one, if this is a circle
			if o.Radius <= 0 || o.Leg >= maxReclaimTries*maxReclaimSkips || !w.nextWreck(u, o) {
				u.popOrder()
				continue
			}
			k = w.wreckAt(o.Target)
		}
		o.Leg++
		u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: k.Pos, Group: 1, Approach: true, Within: within(u.Def.BuildRange + k.Def.Radius)})
		u.move = moveState{}
	}
}

// inReach reports whether u can take wreck k's metal from where it is.
func (w *World) inReach(u *Unit, k *Wreck) bool {
	return surfaceDist(w.Body(u.Body), u.Pos, k.Pos) <= u.Def.BuildRange+k.Def.Radius
}

// reclaimable is the wreck with id as far as u's owner can tell, or nil: one
// that is gone without them having seen it counts until u is there.
func (w *World) reclaimable(u *Unit, id protocol.EntityID) *Wreck {
	k := w.wreckAt(id)
	if k == nil || k.Metal <= 0 && (!w.knowsWreck(u.Owner, k) || w.inReach(u, k)) {
		return nil
	}
	return k
}

// nextWreck points circle order o at the nearest wreck in it that u's owner
// knows and u can get to, other than the one it is at. It reports false when
// none is left.
func (w *World) nextWreck(u *Unit, o *Order) bool {
	b := w.Body(u.Body)
	center := o.Pos.Norm()
	least := mathx.Cos(o.Radius / b.Radius)
	at, best := u.Pos.Norm(), -2.0
	reach := mathx.Cos(u.Def.BuildRange / b.Radius)
	for i := range w.Wrecks {
		k := &w.Wrecks[i]
		if k.Body != u.Body || k.ID == o.Target || k.Metal <= 0 && w.inReach(u, k) {
			continue
		}
		dir := k.Pos.Norm()
		near := at.Dot(dir)
		if near <= best || center.Dot(dir) < least || !w.knowsWreck(u.Owner, k) || near < reach && !w.patrolReachable(u, b, dir) {
			continue
		}
		o.Target, best = k.ID, near
	}
	return best > -2
}

// reclaimRequest is what u's work on a wreck asks of the economy at full
// speed: energy for its build rate. Progress is the metal per second.
func reclaimRequest(u *Unit) econ.Request {
	return econ.Request{Energy: float64(u.Def.BuildRate * u.Def.EnergyPerMetal), Progress: u.Def.BuildRate}
}

// takeMetal takes up to want metal out of the wreck with id, or out of the unit
// if it still stands, for player by, and returns what it got.
func (w *World) takeMetal(id protocol.EntityID, want float64, by protocol.PlayerID) float64 {
	if t := w.Unit(id); t != nil {
		return w.takeFrom(t, want, by) // takeapart.go
	}
	k := w.Wreck(id)
	if k == nil || want <= 0 {
		return 0
	}
	got := math.Min(want, k.Metal)
	k.Metal -= got
	if k.Metal < 0.01 {
		k.Metal = 0
	}
	w.wreckNews[0] = true
	return got
}

// hashWrecks feeds the wrecks into Hash.
func (w *World) hashWrecks(u64 func(uint64), f64 func(float64), vec func(mathx.Vec3)) {
	u64(uint64(len(w.Wrecks)))
	for i := range w.Wrecks {
		k := &w.Wrecks[i]
		u64(uint64(k.ID))
		u64(uint64(k.Body)<<32 | uint64(uint32(k.Cell)))
		f64(k.Def.Radius)
		vec(k.Pos)
		vec(k.Forward)
		f64(k.Metal)
		for _, s := range k.seen[:max(8, len(w.Players))] { // eight, as when there were no more
			f64(s)
		}
	}
}
