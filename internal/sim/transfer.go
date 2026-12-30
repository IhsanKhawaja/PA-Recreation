package sim

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Interplanetary transfer (Phase 3, T7b).
//
// A unit whose def has CanTransfer accepts protocol.CmdTransfer{Body, Pos}:
// it leaves its body at once and flies in system coordinates toward the
// point on the destination body's orbit sphere above Pos. While in transit:
//   - Unit.Body is 0 and Unit.Pos is in system coordinates (the snapshot
//     carries both as they are, so the client can draw it in system space);
//   - it belongs to no body, so nothing can target it, it targets nothing,
//     and it ignores every command (there is no turning back);
//   - it re-aims every tick, because bodies move, at Def.TransferSpeed, on
//     top of the drift it inherited from its launch system's sun orbit (S1);
//   - it never enters any body's orbit sphere (OrbitRadius): a step that
//     would is projected onto the sphere, so it flies around a planet in the
//     way instead of through it.
//
// On arrival it enters the destination body's orbit above Pos. If the def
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
}

func (t *transitState) hashInto(u64 func(uint64), vec func(mathx.Vec3)) {
	u64(uint64(t.to))
	vec(t.dest)
	vec(t.drift)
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
	if !d.CanTransfer || d.TransferSpeed <= 0 || u.Built < 1 || u.InTransit() || c.Body == u.Body {
		return
	}
	from, to := w.Body(u.Body), w.Body(c.Body)
	if from == nil || to == nil || to.Terrain == nil {
		return
	}
	dir := c.Pos.Norm()
	if dir == (mathx.Vec3{}) {
		return
	}
	if d.LandsAs != "" && !landable(to, defs.Get(d.LandsAs), dir) || u.cargo != 0 && to.Terrain.WaterAt(dir) {
		return
	}
	if c.Append && len(u.Orders) > 0 {
		u.addOrder(Order{Kind: OrderTransfer, Body: c.Body, Pos: dir}, true)
		return
	}
	u.clearOrders()
	u.combat = combatState{}
	u.Pos = from.Pos.Add(u.Pos) // planet-local -> system coordinates
	u.Body = 0
	u.transit = transitState{to: c.Body, dest: dir, drift: w.rootBody(from).Vel}
}

// rootBody returns the ancestor of b that orbits the sun (or moves freely):
// the body whose motion b's whole planetary system shares.
func (w *World) rootBody(b *Body) *Body {
	for range w.Bodies { // bounded: no cycles
		if b.Orbit == nil {
			return b
		}
		p := w.Body(b.Orbit.Parent)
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
	for _, u := range w.Units {
		if len(u.Orders) > 0 && u.Orders[0].Kind == OrderTransfer && u.Health > 0 { // queued behind what is done now: off it goes next tick
			o := u.Orders[0]
			u.popOrder()
			w.startTransfer(u, protocol.Command{Body: o.Body, Pos: o.Pos})
			continue
		}
		if u.transit.to == 0 || u.Health <= 0 {
			continue
		}
		to := w.Body(u.transit.to)
		if to == nil {
			continue // bodies are never removed; defensive
		}
		u.Pos = u.Pos.Add(u.transit.drift.Scale(TickDT))
		aim := to.Pos.Add(u.transit.dest.Scale(OrbitRadius(to)))
		off := aim.Sub(u.Pos)
		step := float64(cruise(u.Def.TransferSpeed, off.Len()) * TickDT)
		if off.Len() <= step {
			w.arrive(u, to)
			continue
		}
		dir := w.avoidOrbits(u.Pos, off.Norm())
		u.Pos = w.outsideOrbits(u.Pos.Add(dir.Scale(step)))
		u.Forward = dir
	}
}

// arrivesIn is about how many ticks u still flies until it is where it is bound for, 0 if it
// isn't on its way. Bodies move, and some are in the way, so it is only as good as that.
func (w *World) arrivesIn(u *Unit) int {
	to := w.Body(u.transit.to)
	if to == nil || u.Def.TransferSpeed <= 0 {
		return 0
	}
	way := to.Pos.Add(u.transit.dest.Scale(OrbitRadius(to))).Sub(u.Pos).Len()
	return int(way / cruise(u.Def.TransferSpeed, way) * TickRate)
}

// farOff is the distance from which flights go faster, the more the farther:
// only between planets that circle the sun apart from each other (PD-4). A
// flight across the whole system then takes minutes, not a quarter of an hour.
const farOff = 15000.0

// cruise is how fast something that flies at speed goes with dist to go.
func cruise(speed, dist float64) float64 {
	if dist <= farOff {
		return speed
	}
	return float64(speed*dist) / farOff
}

// spheres are what flights go around: every body's orbit sphere, and the sun.
func (w *World) spheres(yield func(center mathx.Vec3, r float64) bool) {
	for _, b := range w.Bodies {
		if !yield(b.Pos, OrbitRadius(b)) {
			return
		}
	}
	if w.cfg.Sun {
		yield(mathx.Vec3{}, float64(sunFactor*w.Bodies[0].Radius))
	}
}

// sunFactor is how wide a berth the sun gets, in radii of the home planet: it is
// drawn 2.5 of them large.
const sunFactor = 2.8

// avoidOrbits removes the inward part of dir for every body whose orbit
// sphere pos is on (or inside), so a unit in transit slides around a body
// instead of entering it. Heading straight at a body's center, it turns to a
// fixed perpendicular (deterministic).
func (w *World) avoidOrbits(pos, dir mathx.Vec3) mathx.Vec3 {
	for center, r := range w.spheres {
		rel := pos.Sub(center)
		if rel.Len() > r*(1+1e-9) || dir.Dot(rel) >= 0 {
			continue
		}
		n := rel.Norm()
		t := dir.ProjectOnPlane(n)
		if t.Len() < 1e-6 {
			t = n.AnyPerp()
		}
		dir = t.Norm()
	}
	return dir
}

// outsideOrbits pushes pos out onto the orbit sphere of any body it is inside.
func (w *World) outsideOrbits(pos mathx.Vec3) mathx.Vec3 {
	for center, r := range w.spheres {
		rel := pos.Sub(center)
		if rel.Len() < r && rel != (mathx.Vec3{}) {
			pos = center.Add(rel.Norm().Scale(r))
		}
	}
	return pos
}

// arrive puts u into to's orbit above its destination and, if its def lands
// as another unit, converts it.
func (w *World) arrive(u *Unit, to *Body) {
	dir := u.transit.dest
	u.transit = transitState{}
	u.Body = to.ID
	if u.Layer == protocol.LayerOrbital {
		u.Alt = layerOrbitAltitude(to)
	}
	r, cell := surfaceRadius(to, u.Layer, dir, -1, u.Alt)
	u.Pos, u.Cell = dir.Scale(r), cell
	u.Forward = defaultForward(dir)
	if u.cargo != 0 {
		w.setDown(u, dir)
	}
	land := defs.Get(u.Def.LandsAs)
	if land == nil {
		return
	}
	u.Health = land.MaxHealth * u.Health / u.Def.MaxHealth
	u.Def, u.Layer, u.Alt = land, land.Layer, cruiseAltitude(land, to)
	r, cell = surfaceRadius(to, u.Layer, dir, -1, u.Alt)
	u.Pos, u.Cell = dir.Scale(r), cell
}
