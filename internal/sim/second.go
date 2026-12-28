package sim

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// Second weapons (defs.Def.Second): a weapon that works beside the main one and
// all by itself, like the commander's anti-air missiles. It picks its own target
// (scan, the same scoring as for the main weapon), keeps it while it is in
// range, and fires in every direction, so the unit doesn't turn for it and goes
// on with whatever it is doing. No order reaches it.

// gunState is a second weapon's bookkeeping.
type gunState struct {
	target   protocol.EntityID // the unit it is aimed at, 0 = none
	cooldown int32             // ticks until it can fire again
}

// updateSecond aims and fires u's second weapon.
func (w *World) updateSecond(u *Unit) {
	g, wp := &u.combat.second, &u.Def.Second
	if g.cooldown > 0 {
		g.cooldown--
	}
	if u.Built < 1 || u.InTransit() {
		g.target = 0
		return
	}
	t := w.Unit(g.target)
	if lost := g.target != 0; !canHit(u, wp, t) || !reaches(u, wp, t) {
		g.target, t = 0, nil
		if lost || (w.tick+uint64(u.ID))%ScanInterval == 0 {
			t, _ = w.scan(u, wp, false, 0)
		}
	}
	if t == nil {
		return
	}
	g.target = t.ID
	if g.cooldown == 0 && w.pay(u.Owner, wp) {
		w.shoot(u, wp, t, hitCenter(t))
		g.cooldown = reloadTicks(wp.Reload)
	}
}
