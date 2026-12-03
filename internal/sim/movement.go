package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Movement tuning. Placeholders until defs grow per-unit values.
const (
	// TurnRate is how fast a unit's heading turns, in radians per second.
	// A full reversal takes π/TurnRate seconds, so turns are never instant.
	TurnRate = 2 * math.Pi

	// ArriveDist is the surface distance at which a move order counts as
	// done: the unit is placed on the target and the order is popped.
	ArriveDist = 0.5

	// BlockedGiveUp is how many consecutive ticks a unit may be blocked by
	// impassable terrain before it drops its move order (it stops at the boundary).
	BlockedGiveUp = 2 * TickRate
)

// moveState is per-unit movement bookkeeping. Not part of the protocol.
type moveState struct {
	blocked int // consecutive ticks blocked by impassable terrain
}

// updateMovement executes movement orders for one tick, in unit-ID order.
//
// Owned by Lane A (#2, #3, #4). Units with a Move or AttackMove order at the
// front steer along the great circle toward its position: the heading turns
// toward the target at TurnRate, the unit advances along its heading at up to
// Def.Speed (slower while facing away), and it is snapped to its layer's
// surface every tick. Land units never enter water cells and naval units never
// enter land cells; air ignores terrain.
func (w *World) updateMovement() {
	for _, u := range w.Units {
		if u.Def.Speed <= 0 || len(u.Orders) == 0 {
			continue
		}
		o := u.Orders[0]
		if o.Kind != OrderMove && o.Kind != OrderAttackMove {
			continue
		}
		b := w.Body(u.Body)
		if b == nil || b.Terrain == nil || o.Body != u.Body {
			u.popOrder()
			continue
		}
		if w.steer(u, b, o.Pos) {
			u.popOrder()
		}
	}
}

// popOrder removes the current order and resets movement state.
func (u *Unit) popOrder() {
	u.Orders = u.Orders[1:]
	if len(u.Orders) == 0 {
		u.Orders = nil
	}
	u.move = moveState{}
}

// steer moves u one tick toward the planet-local point target on body b.
// It reports whether the unit has arrived (or has given up because it is blocked).
func (w *World) steer(u *Unit, b *Body, target mathx.Vec3) bool {
	cur := u.Pos.Norm()
	goal := target.Norm()
	if goal == (mathx.Vec3{}) {
		return true
	}
	radius := u.Pos.Len()
	remaining := cur.AngleTo(goal) * radius // surface distance
	if remaining <= ArriveDist {
		w.place(u, b, goal, u.Forward)
		return true
	}

	// Desired heading: the great-circle direction toward the goal. Exactly
	// antipodal, every direction is a great circle; keep the current heading.
	fwd := u.Forward.ProjectOnPlane(cur).Norm()
	if fwd == (mathx.Vec3{}) {
		fwd = defaultForward(cur)
	}
	want := goal.ProjectOnPlane(cur).Norm()
	if want == (mathx.Vec3{}) {
		want = fwd
	}
	fwd = turnToward(cur, fwd, want, TurnRate*TickDT)

	// Speed falls off with heading error: full speed when facing the goal,
	// zero when facing more than 90° away (turn first, then go).
	speed := u.Def.Speed * math.Max(0, fwd.Dot(want))
	dist := math.Min(speed*TickDT, remaining)
	if dist <= 0 {
		u.Forward = fwd
		return false
	}

	next, nextFwd := advance(cur, fwd, dist/radius)
	if !w.passableStep(u, b, next) {
		// Blocked: try sliding straight toward the goal instead of along the
		// (still turning) heading, so corners do not stall a unit.
		next, nextFwd = advance(cur, want, dist/radius)
		if !w.passableStep(u, b, next) {
			u.Forward = fwd
			u.move.blocked++
			return u.move.blocked >= BlockedGiveUp
		}
	}
	u.move.blocked = 0
	w.place(u, b, next, nextFwd)
	return false
}

// passableStep reports whether u may move into direction next. Air ignores
// terrain. A unit already on an impassable cell (e.g. spawned on the shore) may
// move anywhere, so it can walk out.
func (w *World) passableStep(u *Unit, b *Body, next mathx.Vec3) bool {
	pl := b.Terrain
	var water bool
	switch u.Layer {
	case protocol.LayerLand:
		water = false
	case protocol.LayerNaval:
		water = true
	default:
		return true
	}
	if pl.Water[u.Cell] != water {
		return true
	}
	c := pl.CellAtFrom(next, u.Cell)
	return pl.Water[c] == water
}

// place puts u at direction dir on b, snapped to its layer's surface, with
// heading fwd (re-projected onto the tangent plane).
func (w *World) place(u *Unit, b *Body, dir, fwd mathx.Vec3) {
	r, cell := surfaceRadius(b, u.Layer, dir, u.Cell)
	u.Pos = dir.Scale(r)
	u.Cell = cell
	if f := fwd.ProjectOnPlane(dir).Norm(); f != (mathx.Vec3{}) {
		u.Forward = f
	}
}

// turnToward rotates the tangent heading fwd toward want about the surface
// normal up by at most maxAngle radians. Both inputs are unit tangents at up.
// When want is exactly behind, it turns in a fixed direction (deterministic).
func turnToward(up, fwd, want mathx.Vec3, maxAngle float64) mathx.Vec3 {
	angle := fwd.AngleTo(want)
	if angle <= maxAngle {
		return want
	}
	// Signed rotation about up: positive when want is counter-clockwise of fwd.
	side := up.Dot(fwd.Cross(want))
	sign := 1.0
	if side < 0 {
		sign = -1
	}
	left := up.Cross(fwd) // fwd rotated +90° about up
	a := sign * maxAngle
	return fwd.Scale(math.Cos(a)).Add(left.Scale(math.Sin(a))).Norm()
}

// advance moves the unit direction cur along the great circle with tangent
// fwd by angle radians, returning the new direction and the parallel-
// transported heading there.
func advance(cur, fwd mathx.Vec3, angle float64) (mathx.Vec3, mathx.Vec3) {
	c, s := math.Cos(angle), math.Sin(angle)
	next := cur.Scale(c).Add(fwd.Scale(s)).Norm()
	nextFwd := fwd.Scale(c).Sub(cur.Scale(s)).Norm()
	return next, nextFwd
}
