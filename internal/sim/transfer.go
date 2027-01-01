package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Interplanetary transfer (Phase 3, T7b).
//
// A unit whose def has CanTransfer accepts protocol.CmdTransfer{Body, Pos}:
// it leaves its body at once and flies in system coordinates to the
// point on the destination body's orbit sphere above Pos, or beside it when several
// go together. The way is internal/flight's: along its orbit first, then across, and
// into the other orbit along that. While in transit:
//   - Unit.Body is 0 and Unit.Pos is in system coordinates (the snapshot
//     carries both as they are, so the client can draw it in system space);
//   - it belongs to no body, so nothing can target it and it targets nothing. There is
//     no turning back, but it takes orders for what it does once it is there
//     (orderAhead);
//   - everybody sees it, and which body it is bound for, but not for which place there
//     (snapshot.go): there is no fog in open space, as in Titans;
//   - it aims anew every tick, because bodies move, at up to Def.TransferSpeed. It moves
//     along with the body it leaves at first and with the other one at the end, and
//     between them with its launch system's sun orbit (S1);
//   - it never enters any body's orbit sphere (OrbitRadius): a step that
//     would is projected onto the sphere, so it flies around a planet in the
//     way instead of through it.
//
// On arrival it enters the destination body's orbit above Pos, and an aircraft comes
// down from there to where it flies. If the def
// has LandsAs it then lands: the same entity (its ID is kept, so a player's
// selection follows it) becomes a unit of that def on the surface below,
// keeping its health fraction. The landing site was checked when the command
// was accepted (land for a land unit, water for a naval one).

// transitState is a unit's transfer bookkeeping. to == 0 = not in transit.
type transitState struct {
	to   protocol.BodyID // destination body
	dest mathx.Vec3      // planet-local unit direction on the destination body
	// drift is the launch body's sun-orbit velocity (its root ancestor's Vel),
	// kept for the whole flight: a craft keeps the momentum of the planet it
	// left, so a moving home system does not leave it behind (S1). Zero when
	// the system does not move.
	drift mathx.Vec3
	from  protocol.BodyID // where it left
	since uint64          // at this tick
	due   uint64          // about when it will be there
	then  []Order         // what it does there: its orders for that body
}

func (t *transitState) hashInto(u64 func(uint64), vec func(mathx.Vec3), order func(*Order)) {
	u64(uint64(t.to))
	vec(t.dest)
	vec(t.drift)
	if t.to != 0 {
		u64(uint64(t.from))
		u64(t.since)
		u64(t.due)
		u64(uint64(len(t.then)))
		for i := range t.then {
			order(&t.then[i])
		}
	}
}

// InTransit reports whether u is on no body (Body is then 0): it is flying
// between two, or a transport has it aboard (transport.go).
func (u *Unit) InTransit() bool { return u.transit.to != 0 || u.aboard != 0 }

// startTransfer validates a CmdTransfer for u and launches it, or queues it
// behind u's orders (Append). Rejected
// (no change) if u cannot transfer, is unfinished, the destination is u's own
// body or does not exist, Pos is zero, or the landing site is invalid for
// the LandsAs def.
func (w *World) startTransfer(u *Unit, c protocol.Command) {
	d := u.Def
	at := u.Body
	if c.Append {
		at, _ = w.endOf(u)
	}
	if !d.CanTransfer || d.TransferSpeed <= 0 || u.Built < 1 || u.InTransit() || c.Body == at {
		return
	}
	from, to := w.Body(u.Body), w.Body(c.Body)
	if from == nil || to == nil || to.Terrain == nil || to.ram != nil {
		return
	}
	dir := c.Pos.Norm()
	if dir == (mathx.Vec3{}) {
		return
	}
	spot := dir
	if n := slices.Index(c.Units, u.ID); n > 0 {
		dir = spread(dir, n, u.Def.Room(), to)
	}
	ok := func(dir mathx.Vec3) bool {
		return (d.LandsAs == "" || landable(to, defs.Get(d.LandsAs), dir)) && (u.cargo == 0 || !to.Terrain.WaterAt(dir))
	}
	if !ok(dir) {
		dir = spot // beside it is water: at the same place as the first one, then
	}
	if !ok(dir) {
		return
	}
	if c.Append && len(u.Orders) > 0 {
		u.addOrder(Order{Kind: OrderTransfer, Body: c.Body, Pos: dir}, true)
		return
	}
	u.clearOrders()
	u.combat, u.takeoff = combatState{}, takeoff{}
	u.Pos = from.Pos.Add(u.Pos) // planet-local -> system coordinates
	u.Body = 0
	u.transit = transitState{to: c.Body, dest: dir, drift: w.rootBody(from).Vel, from: from.ID, since: w.tick}
	u.Forward = flight.Leave(from.Pos, u.Pos, u.transit.aim(to))
	u.transit.due = w.forecast(u)
}

// orderAhead gives u, on its way to another body, an order for when it is there. It
// is checked like any other, as if u were there already.
func (w *World) orderAhead(u *Unit, c protocol.Command, m uint64) {
	to := w.Body(u.transit.to)
	if to == nil {
		return // aboard a transport
	}
	at := c.Body
	switch c.Kind {
	case protocol.CmdStop:
		u.transit.then = nil
		return
	case protocol.CmdMove, protocol.CmdAttackMove, protocol.CmdPatrol, protocol.CmdBuild, protocol.CmdUnload:
	case protocol.CmdAttack:
		if t := w.Unit(c.Target); t != nil {
			at = t.Body
		}
	default:
		return
	}
	if at != to.ID {
		return
	}
	pos, trip := u.Pos, u.transit
	u.Body, u.Pos, u.Orders, u.transit = to.ID, trip.dest.Scale(OrbitRadius(to)), trip.then, transitState{}
	w.applyToUnit(u, c, m)
	trip.then = u.Orders
	u.Body, u.Pos, u.Orders, u.transit = 0, pos, nil, trip
}

// spread is the place of the n-th ship of a group around dir: they come out side by
// side, in rings around the first.
func spread(dir mathx.Vec3, n int, room float64, to *Body) mathx.Vec3 {
	r := float64(1.25*room) * math.Sqrt(float64(n)+1.5) / OrbitRadius(to)
	r = math.Min(r, 1.2)
	turn := float64(float64(n) * 2.399963229728653) // the golden angle
	x := dir.AnyPerp().Norm()
	y := dir.Cross(x)
	out := x.Scale(mathx.Cos(turn)).Add(y.Scale(mathx.Sin(turn)))
	return dir.Scale(mathx.Cos(r)).Add(out.Scale(mathx.Sin(r))).Norm()
}

// aim is where it is going, in system coordinates.
func (t *transitState) aim(to *Body) mathx.Vec3 {
	return to.Pos.Add(t.dest.Scale(OrbitRadius(to)))
}

// rootBody returns the ancestor of b that orbits the sun (or moves freely):
// the body whose motion b's whole planetary system shares.
func (w *World) rootBody(b *Body) *Body {
	for range w.Bodies { // bounded: no cycles
		if b.Orbit == nil {
			return b
		}
		p := w.anyBody(b.Orbit.Parent)
		if p == nil {
			return b
		}
		b = p
	}
	return b
}

// landable reports whether a unit of def may land above dir on b: land units
// need a land cell, naval units a water cell; others land anywhere.
func landable(b *Body, def *defs.Def, dir mathx.Vec3) bool {
	if def == nil {
		return false
	}
	water := b.Terrain.Water[b.Terrain.CellAt(dir)]
	switch def.Layer {
	case protocol.LayerLand:
		return !water
	case protocol.LayerNaval:
		return water && b.Terrain.Sails()
	}
	return true
}

// updateTransit flies every unit in transit one tick, in unit-ID order, and
// lands those that arrive. It runs after movement, while bodies are still at
// this tick's positions.
func (w *World) updateTransit() {
	var next []bodyPlace // the bodies move after the ships: where they are then
	var spheres []flight.Sphere
	for _, u := range w.Units {
		if len(u.Orders) > 0 && u.Orders[0].Kind == OrderTransfer && u.Health > 0 { // queued behind what is done now: off it goes next tick
			o, then := u.Orders[0], slices.Clone(u.Orders[1:])
			w.startTransfer(u, protocol.Command{Body: o.Body, Pos: o.Pos})
			if u.InTransit() {
				u.transit.then = then
			} else {
				u.clearOrders() // it can't go: neither can it do what comes after that
			}
			continue
		}
		if u.transit.to == 0 || u.Health <= 0 {
			continue
		}
		to := w.Body(u.transit.to)
		if to == nil {
			continue // no planet is left (planetbreak.go)
		}
		if next == nil {
			next = w.placeBodies(nil, w.tick+1, true)
			spheres = w.spheres(nil, next)
		}
		age := float64(float64(w.tick-u.transit.since) * TickDT)
		var there bool
		u.Pos, u.Forward, there = w.glide(u, u.Pos, u.Forward, age, TickDT, next, spheres)
		if there {
			w.arrive(u, to)
		}
	}
}

// glide is dt seconds of u's flight, age seconds after it left, from pos heading for dir. next
// and spheres are the bodies as they are after that.
func (w *World) glide(u *Unit, pos, dir mathx.Vec3, age, dt float64, next []bodyPlace, spheres []flight.Sphere) (mathx.Vec3, mathx.Vec3, bool) {
	from, k := next[w.bodyIndex(u.transit.from)], w.bodyIndex(u.transit.to)
	to := next[k]
	aim := to.pos.Add(u.transit.dest.Scale(OrbitRadius(w.Bodies[k])))
	dist := aim.Sub(pos).Len()
	along := u.transit.drift.Lerp(from.vel, mathx.Clamp(1-age/flight.Spool, 0, 1)).Lerp(to.vel, mathx.Clamp(1.4-dist/withIt, 0, 1))
	speed := float64(cruise(u.Def.TransferSpeed, dist) * flight.Pace(age, dist))
	return flight.Step(pos.Add(along.Scale(dt)), dir, aim, to.pos, float64(speed*dt), spheres)
}

// withIt is how close to its goal, about, a ship moves along with it.
const withIt = 500.0

const (
	forecastTicks = 4    // between two steps of a forecast
	forecastMost  = 4000 // steps
)

// forecast flies u's way ahead of it, in larger steps, and returns about the tick at which
// it will be there.
func (w *World) forecast(u *Unit) uint64 {
	f := &w.ahead
	if f.tick != w.tick || len(f.places) == 0 {
		*f = bodyForecast{tick: w.tick, places: f.places[:0], spheres: f.spheres[:0]}
	}
	n := len(w.Bodies)
	pos, dir := u.Pos, u.Forward
	const dt = forecastTicks * TickDT
	for i := range forecastMost {
		tick := w.tick + uint64((i+1)*forecastTicks)
		if len(f.places) <= i*n {
			f.places = w.placeBodies(f.places, tick, false)
			f.spheres = w.spheres(f.spheres, f.places[i*n:])
		}
		m := len(f.spheres) * n / len(f.places)
		var there bool
		pos, dir, there = w.glide(u, pos, dir, float64(float64(i)*dt), dt, f.places[i*n:(i+1)*n], f.spheres[i*m:(i+1)*m])
		if there {
			return tick
		}
	}
	return w.tick + forecastMost*forecastTicks
}

// bodyForecast is where the bodies will be, every forecastTicks from a tick on. Ships that
// leave together share it. It is worked out from hashed state, so it isn't hashed.
type bodyForecast struct {
	tick    uint64
	places  []bodyPlace
	spheres []flight.Sphere
}

func (w *World) bodyIndex(id protocol.BodyID) int {
	return slices.IndexFunc(w.Bodies, func(b *Body) bool { return b.ID == id })
}

// arrivesIn is about how many ticks u still flies until it is where it is bound for, 0 if it
// isn't on its way.
func (w *World) arrivesIn(u *Unit) int {
	if u.transit.to == 0 {
		return 0
	}
	return int(max(u.transit.due, w.tick+1) - w.tick)
}

// farOff is the distance from which flights go faster, the more the farther:
// only between planets that circle the sun apart from each other (PD-4). A
// flight across the whole system then takes minutes, not a quarter of an hour.
const farOff = 9500.0

// cruise is how fast something that flies at speed goes with dist to go.
func cruise(speed, dist float64) float64 {
	if dist <= farOff {
		return speed
	}
	return float64(speed*dist) / farOff
}

// spheres appends what flights go around to dst: the orbits of all bodies at places, and
// the sun.
func (w *World) spheres(dst []flight.Sphere, places []bodyPlace) []flight.Sphere {
	for i, p := range places {
		if !w.Bodies[i].there(w.tick) {
			continue
		}
		dst = append(dst, flight.Sphere{At: p.pos, R: OrbitRadius(w.Bodies[i])})
	}
	if w.cfg.Sun {
		dst = append(dst, flight.Sphere{R: float64(sunFactor * w.Bodies[0].Radius)})
	}
	return dst
}

// sunFactor is how wide a berth the sun gets, in radii of the home planet: it is
// drawn 2.5 of them large.
const sunFactor = 2.8

// arrive puts u into to's orbit above its destination and, if its def lands
// as another unit, converts it.
func (w *World) arrive(u *Unit, to *Body) {
	dir := u.transit.dest
	u.Orders = u.transit.then
	u.transit = transitState{}
	u.Body = to.ID
	u.Alt = layerOrbitAltitude(to)
	r, cell := surfaceRadius(to, u.Layer, dir, -1, u.Alt)
	u.Pos, u.Cell = dir.Scale(r), cell
	if u.Forward = u.Forward.ProjectOnPlane(dir).Norm(); u.Forward == (mathx.Vec3{}) {
		u.Forward = defaultForward(dir)
	}
	if u.cargo != 0 && !slices.ContainsFunc(u.Orders, func(o Order) bool { return o.Kind == OrderUnload }) {
		w.setDown(u, dir)
	}
	land := u.tech.get(u.Def.LandsAs)
	if land == nil {
		return
	}
	u.Health = land.MaxHealth * u.Health / u.Def.MaxHealth
	u.Def, u.Layer, u.Alt = land, land.Layer, cruiseAltitude(land, to)
	r, cell = surfaceRadius(to, u.Layer, dir, -1, u.Alt)
	u.Pos, u.Cell = dir.Scale(r), cell
}
