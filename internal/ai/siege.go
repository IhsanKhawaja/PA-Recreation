package ai

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Sieges (AI-3). A Lobber outranges a Laser Tower, a Bulwark doesn't. A wave
// that meets turrets strong enough to hurt it takes them down from out of
// their reach: the units that outrange the turret shoot it, the others stand
// just outside its range in front of them, and only then does the wave go on.
const (
	siegeLook   = 320.0   // turrets this close to the wave's center are in its way
	siegeWorth  = 6.0     // ... if they and their neighbors are worth more than the wave's strength / this
	siegeNear   = 150.0   // turrets this close together defend each other
	siegeMargin = 8.0     // artillery is what outranges the turret by at least this much
	siegeGuns   = 2       // artillery units a siege needs
	siegeGap    = 40.0    // the other units wait this far outside the turret's range
	siegeMax    = 60 * 20 // a turret that still stands after this long is attacked by everyone (ticks)
)

// siegeTarget is the turret wave w should take down before it goes on to
// goal: the closest one to its center that is not behind it, if it is worth a
// siege and the wave has the artillery for one. A wave that waits for backup
// starts none (it would leave its stop), nor does one that has reached the
// enemy commander.
func (p *Player) siegeTarget(w *wave, power strength, center, goal mathx.Vec3) (contact, bool) {
	if w.holdAt != 0 || p.seeCmdr && dist(center, p.enemyCmdr.pos) <= focusDist {
		return contact{}, false
	}
	var best contact
	bestD := siegeLook
	seen := false
	look := func(c contact) {
		if slices.Contains(w.siegeSkip, c.id) || c.dps <= 0 || !canHit(c.def, protocol.LayerLand) {
			return
		}
		reach := defs.Get(c.def).Weapon.Range
		d := dist(c.pos, center)
		if d >= bestD || dist(c.pos, goal) > dist(center, goal)+reach {
			return
		}
		best, bestD, seen = c, d, true
	}
	for _, e := range p.enemies { // by ID: ties go to the lower ID
		if e.structure {
			look(e)
		}
	}
	for _, g := range p.ghostArms {
		look(g)
	}
	if !seen {
		return contact{}, false
	}
	var fort strength
	p.addTurrets(&fort, func(t contact) bool { return dist(t.pos, best.pos) <= siegeNear })
	if float64(siegeWorth*fort.value()) < power.value() {
		return contact{}, false
	}
	guns := 0
	for i := range p.army {
		if s := &p.army[i]; s.role == roleWave && s.wave == w.n && outranges(s.def, best.def) {
			guns++
		}
	}
	return best, guns >= siegeGuns
}

// outranges reports whether unit def can shoot turret from out of its reach.
func outranges(def, turret protocol.DefID) bool {
	d, t := defs.Get(def), defs.Get(turret)
	return canHit(def, t.Layer) && d.Weapon.Range+t.Radius >= t.Weapon.Range+d.Radius+siegeMargin
}

// siege gives wave w its orders against turret t: artillery on the turret,
// everyone else to a line just outside its range.
func (p *Player) siege(cmds []protocol.Command, w *wave, t contact, center mathx.Vec3) []protocol.Command {
	if w.siege != t.id {
		w.siege, w.siegeAt = t.id, p.tick
	}
	away := center.Sub(t.pos).ProjectOnPlane(t.pos.Norm())
	if away.Len() < 1 {
		away = p.base.Scale(p.td.Radius).Sub(t.pos).ProjectOnPlane(t.pos.Norm())
	}
	line := t.pos.Add(away.Norm().Scale(defs.Get(t.def).Weapon.Range + siegeGap)).Norm().Scale(p.td.Radius)
	_, inSight := p.enemy(t.id)
	var shoot, creep, wait []protocol.EntityID
	for i := range p.army {
		s := &p.army[i]
		if s.role != roleWave || s.wave != w.n {
			continue
		}
		switch gun := outranges(s.def, t.def); {
		case gun && inSight:
			if s.orders == 0 || s.aimID != t.id {
				s.order(roleWave, t.pos, t.id)
				shoot = append(shoot, s.id)
			}
		case gun: // a turret out of view: walk up until it is seen
			if s.orders == 0 || s.aimID != 0 || dist(s.aim, line) > reaimDist {
				s.order(roleWave, line, 0)
				creep = append(creep, s.id)
			}
		case s.aimID != 0 || dist(s.aim, line) > reaimDist:
			s.order(roleWave, line, 0)
			wait = append(wait, s.id)
		}
	}
	if len(shoot) > 0 {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttack, Units: shoot, Target: t.id})
	}
	if creep = append(creep, wait...); len(creep) > 0 {
		cmds = append(cmds, protocol.Command{Player: p.id, Kind: protocol.CmdAttackMove, Units: creep, Body: p.td.Body, Pos: line})
	}
	return cmds
}
