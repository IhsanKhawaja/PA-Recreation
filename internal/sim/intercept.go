package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Air cover. A fighter that shoots only aircraft and stands idle guards the
// place it was left at (its post). It goes for enemy aircraft it sees, and also
// flies to friends farther away the moment an aircraft hurts them. It never
// goes far from its post, and flies back once the sky is clear, so bombers can
// neither do as they like next to it nor lead it across the planet. A fighter
// with orders keeps to them: on a patrol or an attack-move it fights what it
// meets (canEngage), as everybody does.
const (
	// InterceptJoin scales a fighter's weapon range into how far from its post
	// a friend may be for the fighter to come to its help.
	InterceptJoin = 3.0
	// InterceptLeash scales it into how far from its post it goes after
	// somebody it was called to.
	InterceptLeash = 3.5
	// postSlack is how far from its post a fighter may end up and stay.
	postSlack = 10.0
)

// intercepts reports whether u is a fighter: an aircraft that shoots nothing
// but aircraft.
func (u *Unit) intercepts() bool {
	return u.Layer == protocol.LayerAir && u.Def.Weapon.Range > 0 && u.Def.Weapon.TargetLayers == protocol.MaskOf(protocol.LayerAir)
}

// returning reports whether o is a fighter's flight back to its post.
func (o Order) returning() bool { return o.Kind == OrderAttackMove && o.Approach }

// onGuard reports whether u is a fighter without orders of its own: idle, or
// already away from its post for a fight.
func (u *Unit) onGuard() bool {
	return u.intercepts() && u.Built >= 1 && !u.launching() && u.Body != 0 && (len(u.Orders) == 0 || u.combat.post != (mathx.Vec3{}))
}

// guardPos is what an engagement of u is leashed to: the post of a fighter
// that is away from it, else where u is.
func (u *Unit) guardPos() mathx.Vec3 {
	if u.combat.post != (mathx.Vec3{}) {
		return u.combat.post
	}
	return u.rangePos()
}

// callFighters alerts v's fighters on guard to the aircraft at that has just hurt v.
func (w *World) callFighters(v, at *Unit) {
	if at.Layer != protocol.LayerAir {
		return
	}
	from := v.rangePos()
	for _, f := range w.cgrid.guards {
		if f == v || f.foe(v) || f.Body != v.Body || f.combat.alert != 0 {
			continue
		}
		r := float64(InterceptJoin * f.Def.Weapon.Range)
		if from.Sub(f.guardPos()).LenSq() <= r*r {
			w.alertUnit(f, at)
		}
	}
}

// updatePost sends a fighter whose fight is over back to its post, and
// forgets the post once it is there or has been given orders.
func (u *Unit) updatePost(busy bool) {
	c := &u.combat
	if c.post == (mathx.Vec3{}) {
		return
	}
	if len(u.Orders) > 0 {
		if k := u.Orders[0]; k.Kind != OrderEngage && !k.returning() {
			c.post, c.homing = mathx.Vec3{}, false
		}
		return
	}
	if busy {
		return
	}
	if c.homing || u.rangePos().Sub(c.post).LenSq() <= postSlack*postSlack {
		c.post, c.homing = mathx.Vec3{}, false
		return
	}
	u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderAttackMove, Body: u.Body, Pos: c.post, Group: 1, Approach: true})
	u.move = moveState{}
	c.homing = true
}

// startEngage puts an engagement of t in front of u's orders, leashed to
// leash (0 = its sight) around where u is, or around its post.
func (u *Unit) startEngage(t *Unit, leash float64) {
	c := &u.combat
	from := u.rangePos()
	if u.onGuard() {
		if leash = math.Max(leash, u.Def.SightRange); c.post == (mathx.Vec3{}) {
			c.post = from
		} else {
			leash = math.Max(leash, c.engageLeash) // called away once, it looks around there too
		}
		if from = c.post; !withinLeash(from, leash, u, t) {
			return
		}
	}
	c.homing = false
	u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderEngage, Body: u.Body, Pos: t.Pos, Target: t.ID, Group: 1})
	u.move = moveState{}
	c.engage, c.engageFrom, c.engageSkip, c.engageLeash = t.ID, from, 0, leash
	c.repath = ChaseRepath
}
