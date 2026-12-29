package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Special weapons and energy per shot (R3, R4).
//
// A def's Special weapon (the commander's Uber Cannon) fires only when told to,
// as in Planetary Annihilation: CmdSpecial names an enemy or a point on the
// ground, and each order is one shot. The order goes in front of what the unit
// was doing, which it then carries on with. The unit walks into range if it has
// to, and waits there while the weapon reloads or the energy is missing. Its
// main weapon works on through all of it.
//
// A weapon with EnergyPerShot takes that much out of its owner's stored energy
// the moment it fires, and doesn't fire without it. Units shoot in ID order, so
// when several weapons want the last energy the lowest ID gets it. The economy
// step that follows sees the smaller storage, and may throttle builds for it.

// pay takes wp's energy and metal for one shot out of owner's storage and reports whether
// there was enough.
func (w *World) pay(owner protocol.PlayerID, wp *defs.Weapon) bool {
	if wp.EnergyPerShot <= 0 && wp.MetalPerShot <= 0 {
		return true
	}
	p := w.player(owner)
	if p == nil || p.Energy.Stored < wp.EnergyPerShot || p.Metal.Stored < wp.MetalPerShot {
		return false
	}
	p.Metal.Stored -= wp.MetalPerShot
	p.Energy.Stored -= wp.EnergyPerShot
	p.shotEnergy += wp.EnergyPerShot
	return true
}

// canPay reports whether owner has the energy for a shot of wp.
func (w *World) canPay(owner protocol.PlayerID, wp *defs.Weapon) bool {
	if wp.EnergyPerShot <= 0 {
		return true
	}
	p := w.player(owner)
	return p != nil && p.Energy.Stored >= wp.EnergyPerShot
}

// shotRateTicks is how many ticks the weapon-energy rate is averaged over, so
// that single big shots read as a steady number.
const shotRateTicks = 5 * TickRate

// updateShotRates folds the energy each player's weapons used this tick into
// the average the resource bar shows (protocol.Resource.Weapons).
func (w *World) updateShotRates() {
	for i := range w.Players {
		p := &w.Players[i]
		p.shotRate += (float64(p.shotEnergy*TickRate) - p.shotRate) / shotRateTicks
		p.shotEnergy = 0
	}
}

// orderSpecial puts a shot of u's special weapon in front of its orders (or at
// the back with Append). A second order replaces a shot still waiting.
func (w *World) orderSpecial(u *Unit, c protocol.Command) {
	if u.Def.Special.Range <= 0 || u.Built < 1 || u.Def.Magazine > 0 && u.Ammo == 0 {
		return
	}
	if u.Def.Magazine > 0 && u.missile().Interplanetary {
		w.launchAcross(u, c)
		return
	}
	at := u.Body
	if c.Append {
		at, _ = w.endOf(u)
	}
	o := Order{Kind: OrderSpecial, Body: at, Pos: c.Pos}
	if t := w.Unit(c.Target); c.Target != 0 {
		if at != u.Body || t == nil || !canHit(u, &u.Def.Special, t) {
			return
		}
		o.Target, o.Pos = t.ID, t.Pos
	} else if c.Body != at || c.Pos.LenSq() < 1 {
		return
	}
	if c.Append && u.Def.Magazine == 0 {
		u.Orders = append(u.Orders, o)
		return
	}
	u.dropSpecial()
	u.Orders = slices.Insert(u.Orders, 0, o)
	u.move = moveState{}
}

// dropSpecial removes a special shot at the front of u's orders, and the
// approach in front of it.
func (u *Unit) dropSpecial() {
	if len(u.Orders) > 1 && u.Orders[0].Approach && u.Orders[1].Kind == OrderSpecial {
		u.popOrder()
	}
	if len(u.Orders) > 0 && u.Orders[0].Kind == OrderSpecial {
		u.popOrder()
	}
	u.combat.tried = false
}

// updateSpecial carries out a special shot at the front of u's orders and
// reports whether u is turning to fire it this tick, which its main weapon
// must not turn it away from.
func (w *World) updateSpecial(u *Unit) bool {
	c := &u.combat
	if c.special > 0 {
		c.special--
	}
	walking := len(u.Orders) > 1 && u.Orders[0].Approach && u.Orders[1].Kind == OrderSpecial
	if !walking && (len(u.Orders) == 0 || u.Orders[0].Kind != OrderSpecial) {
		c.tried = false
		if len(u.Orders) > 0 && u.Orders[0].Approach && (len(u.Orders) < 2 || u.Orders[1].Kind != OrderReclaim && u.Orders[1].Kind != OrderRepair) { // its target died on the way (removeDead)
			u.popOrder()
		}
		return false
	}
	i := 0
	if walking {
		i = 1
	}
	wp, o := &u.Def.Special, u.Orders[i]
	reach, to := wp.Range, o.Pos
	var t *Unit
	if o.Target != 0 {
		if t = w.Unit(o.Target); t == nil || !canHit(u, wp, t) || !w.unitVisibleTo(u.Owner, t) {
			u.dropSpecial()
			return false
		}
		reach, to = reach+t.Def.Radius, t.rangePos()
	} else {
		to = w.groundAt(u.Body, to)
	}
	if u.rangePos().Sub(to).Len() > reach {
		switch {
		case walking:
			if c.repath == 0 && u.Orders[0].Pos.Sub(to).Len() > wp.Range/2 {
				u.Orders[0].Pos, u.move, c.repath = to, moveState{}, ChaseRepath
			}
		case u.Def.Speed <= 0 || c.tried && u.Pos.Sub(c.chaseFrom).Len() < 1:
			u.dropSpecial() // it can't get any closer
		default:
			u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: to, Group: 1, Approach: true})
			u.move, c.repath, c.tried, c.chaseFrom = moveState{}, ChaseRepath, true, u.Pos
		}
		return false
	}
	c.tried = false
	if walking {
		u.popOrder()
	}
	if p := w.player(u.Owner); c.special > 0 || p == nil || p.Energy.Stored < wp.EnergyPerShot {
		return false // reloading, or waiting for energy: the main weapon works on
	}
	r := 0.0
	if t != nil {
		r = t.Def.Radius
	}
	facing := u.Def.Turreted || u.Def.Speed <= 0 || turnBody(u, to, r)
	if t != nil {
		to = hitCenter(t)
	}
	c.aim, c.unaimed = w.launch(u, wp, t, to), 0
	if !facing {
		return true
	}
	if !w.pay(u.Owner, wp) {
		return false
	}
	w.shoot(u, wp, t, to)
	c.special = reloadTicks(wp.Reload)
	u.dropSpecial()
	return true
}

// groundAt is the point on body's surface (ground or sea) below p.
func (w *World) groundAt(body protocol.BodyID, p mathx.Vec3) mathx.Vec3 {
	b := w.Body(body)
	if b == nil || b.Terrain == nil {
		return p
	}
	dir := p.Norm()
	t := b.Terrain
	c := t.CellAt(dir)
	r := t.HeightAtFrom(dir, c)
	if t.Water[c] {
		r = max(r, t.SeaLevel)
	}
	return dir.Scale(r)
}

// updateBlasts sets off the death explosion (Def.Blast) of every unit that died
// this tick, before removeDead takes them away. It hurts everyone near, friends
// too, on purpose: PA spares them since 2025, Ihsan wants them hurt. A unit it
// kills that has a blast of its own goes off as well.
func (w *World) updateBlasts() {
	indexed := false
	for again := true; again; {
		again = false
		for _, u := range w.Units {
			if u.Health > 0 || u.Def.Blast.Damage <= 0 || u.combat.blown || u.Body == 0 || u.Built < 1 {
				continue
			}
			if !indexed {
				w.buildCombatGrid() // units moved since updateCombat built it
				indexed = true
			}
			u.combat.blown = true
			again = true
			bl := &u.Def.Blast
			layers := blastLayers
			if u.Layer == protocol.LayerOrbital {
				layers = protocol.MaskOf(protocol.LayerOrbital)
			}
			w.splash(&defs.Weapon{Splash: bl.Damage, SplashRadius: bl.Radius, SplashFull: bl.Full, TargetLayers: layers, Deep: true},
				u.Body, hitCenter(u), u, 0, u.Owner, u.ID)
		}
	}
}

// blastLayers: death explosions reach everything but orbit. Those up there reach
// nothing else.
var blastLayers = protocol.MaskOf(protocol.LayerLand, protocol.LayerNaval, protocol.LayerAir)
