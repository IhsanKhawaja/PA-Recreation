package sim

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// Fire orders (CmdFire), as in Planetary Annihilation: at will, return fire, or
// hold fire. They decide what a unit does by itself, with both of its
// weapons; it still shoots at what it is ordered to attack, and special weapons
// only ever fire on orders.

// provokedFor is how many ticks a unit told to return fire goes on shooting
// after the last hit. PA's number isn't known (ASKS).
const provokedFor = 6 * TickRate

// mayFire reports whether u shoots and goes for enemies by itself now.
func (u *Unit) mayFire() bool {
	if u.launching() {
		return false
	}
	return u.fire == protocol.FireAtWill || u.fire == protocol.ReturnFire && u.combat.provoked > 0
}

// provoke notes that an enemy has hit u.
func (u *Unit) provoke() {
	if u.fire == protocol.ReturnFire {
		u.combat.provoked = provokedFor
	}
}
