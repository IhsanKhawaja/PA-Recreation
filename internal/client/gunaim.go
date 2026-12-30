package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Guns that point where they shoot. The sim says which way each gun points
// (UnitState.Aim: along the path its shot sets off on), stepAim (anim.go) turns
// the model's guns there, and here a shot starts at the tip of the one it comes
// out of and joins the path the sim has it on.

// raisedRest is how far up def's guns point at rest, radians.
func raisedRest(def protocol.DefID) float64 {
	if r, ok := classicRest[def]; ok && !detailedGuns {
		return r
	}
	if d := defs.Get(def); d != nil {
		if d.Holds > 0 {
			return defs.CannonRaised
		}
		return d.Weapon.Muzzle.Raised
	}
	return 0
}

// classicRest is the same for the primitives, where theirs differ.
var classicRest = map[protocol.DefID]float64{"aa_turret": 25 * math.Pi / 180, "aa_vehicle": 30 * math.Pi / 180}

// detailedGuns says the detailed models are the ones on screen.
var detailedGuns bool

// aimLimits is how far down and up def's guns go, radians.
func aimLimits(def protocol.DefID, l protocol.Layer) (lo, hi float64) {
	if def == defs.OrbitalWarship {
		return -12 * math.Pi / 180, 89 * math.Pi / 180 // on its deck
	}
	if l == protocol.LayerAir || l == protocol.LayerOrbital {
		return -89 * math.Pi / 180, 89 * math.Pi / 180
	}
	return -35 * math.Pi / 180, 89 * math.Pi / 180
}

// maxTwist is how far the body of a unit without a turret turns to where its guns
// shoot, radians, on its legs or in the air. The rest of it follows (sim, face).
const maxTwist = 50 * math.Pi / 180

// twists reports whether m aims by turning its body: it has guns but no turret.
// One on legs turns what is above them.
func (m *model) twists() bool { return m.rig[grpBarrel].used && !m.rig[grpTurret].used }

// barrelBall is a ball around the upper half of a unit cannon's barrel, which stands
// out of the one that the whole of it is clicked by. False for everything else.
func (v *unitView) barrelBall() (at mathx.Vec3, r float64, ok bool) {
	if v.info.Holds == 0 || v.state.Built < 1 {
		return mathx.Vec3{}, 0, false
	}
	dir := v.aim
	if dir == (mathx.Vec3{}) {
		dir = v.xform.Z.Norm().Scale(math.Cos(defs.CannonRaised)).Add(v.up.Scale(math.Sin(defs.CannonRaised)))
	}
	return v.ground.Add(v.up.Scale(defs.CannonPivot)).Add(dir.Scale(0.75 * defs.CannonBarrel)), 0.4 * defs.CannonBarrel, true
}

// aimDrawn is the world direction that u's gun points in as drawn: along its
// Aim, bent like the path of its shots where aircraft are drawn lower than they
// fly (lowair.go).
func (a *App) aimDrawn(u *protocol.UnitState, aim mathx.Vec3) mathx.Vec3 {
	if u.Body != a.low.body || a.low.shown >= a.low.real || aim == (mathx.Vec3{}) {
		return aim
	}
	if u.Layer != protocol.LayerAir {
		k, ok := slices.BinarySearchFunc(a.curr.Units, u.WeaponTarget, func(v protocol.UnitState, id protocol.EntityID) int { return int(v.ID) - int(id) })
		if !ok || a.curr.Units[k].Layer != protocol.LayerAir {
			return aim
		}
	}
	from := u.Pos.Add(u.Pos.Norm().Scale(airKeep))
	d := a.lowered(u.Body, from.Add(aim.Scale(30))).Sub(a.lowered(u.Body, from))
	if d.LenSq() < 1e-9 {
		return aim
	}
	return d.Norm()
}

// aimOf is the heading (+ = right of forward) and elevation, radians, of world
// direction d in the unit frame that frame maps to world space.
func aimOf(frame affine, d mathx.Vec3) (yaw, pitch float64) {
	x, y, z := d.Dot(frame.X.Norm()), d.Dot(frame.Y.Norm()), d.Dot(frame.Z.Norm())
	return math.Atan2(x, z), math.Atan2(y, math.Hypot(x, z))
}

// gunRest is the way the guns of m's group g point at rest, raised by pitch, in
// the unit frame.
func gunRest(m *model, g partGroup, pitch float64) mathx.Vec3 {
	yaw := 0.0
	for i := range turretGroups {
		if g == turretGroups[i] || g == barrelGroups[i] {
			yaw = m.rig[turretGroups[i]].restYaw
		}
	}
	return mathx.V3(math.Sin(yaw)*math.Cos(pitch), math.Sin(pitch), math.Cos(yaw)*math.Cos(pitch))
}

// level corrects the aim, which is meant for a unit that stands upright, for
// one that rolls, banks or tilts: body is its body's transform.
func (in *animInput) level(m *model, body affine) {
	for i := range in.aimYaw {
		if i > 0 && !m.rig[turretGroups[i]].used {
			continue
		}
		yaw, pitch := in.aimYaw[i], in.raised+in.aimPitch[i]
		d := mathx.V3(math.Sin(yaw)*math.Cos(pitch), math.Sin(pitch), math.Cos(yaw)*math.Cos(pitch))
		x, y, z := d.Dot(body.X), d.Dot(body.Y), d.Dot(body.Z)
		if flat := math.Hypot(x, z); flat > 0.03 {
			in.aimYaw[i] = yaw + in.steady*wrapAngle(math.Atan2(x, z)-yaw)
			in.aimPitch[i] += in.steady * (math.Atan2(y, flat) - pitch)
		}
	}
}

// gunTip is the end of one of v's guns this frame, in world space, and the way
// it points. A fixed one is a tube or a lens in the hull that has no way of its own.
type gunTip struct {
	at, dir mathx.Vec3
	fixed   bool
}

// tipsOf appends the ends of the guns v fires its main weapon with to out:
// all that point the way it aims, or if none does what is fixed in its hull.
func (a *App) tipsOf(v *unitView, out []gunTip) []gunTip {
	m := v.model
	pose := func(g partGroup) affine {
		if v.animated {
			return v.xform.then(v.pose.group[g])
		}
		return v.xform
	}
	rest := raisedRest(v.state.Def)
	add := func(g partGroup, p mathx.Vec3) {
		f := pose(g)
		out = append(out, gunTip{f.apply(p), f.applyDir(gunRest(m, g, rest)).Norm(), !m.rig[g].used || g == grpBody})
	}
	if a.lookOn() {
		if u := a.look.unitOf(v.state.Def, v.info.Chassis); u != nil {
			for _, k := range u.muzzles {
				add(lookGroups[k.Group], k.P)
			}
		}
	} else {
		for i, p := range m.parts {
			if p.group.isBarrel() {
				add(p.group, m.local[i].apply(mathx.V3(0, 1, 0)))
			}
		}
	}
	best := -1.0
	for _, t := range out {
		if !t.fixed {
			best = max(best, t.dir.Dot(v.aim))
		}
	}
	hull := best < 0.8 && slices.ContainsFunc(out, func(t gunTip) bool { return t.fixed })
	return slices.DeleteFunc(out, func(t gunTip) bool { return t.fixed != hull || !hull && t.dir.Dot(v.aim) < best-0.01 })
}

// shotStart is a shot on its way from the gun it left to the path the sim has
// it on.
type shotStart struct {
	id   protocol.ProjectileID
	off  mathx.Vec3 // from where the sim has it start to the gun
	from uint64     // the tick after which it left
	time float64    // for how many ticks it is still off its path
}

const (
	// joinShare is how much of its way a shot goes sideways at most while it
	// joins its path, and joinMax how long it takes at most, in ticks.
	joinShare = 0.3
	joinMax   = 16
	// flashDist is how far from the camera guns still flash.
	flashDist = 420
)

// placeShots works out where this frame's shots are drawn.
func (a *App) placeShots(alpha float64) {
	c := &a.combat
	c.shots = interpolateProjectiles(a.prev.Projectiles, a.curr.Projectiles, alpha, a.ground, a.unitLocal, c.shots[:0])
	a.lowerShots(c.shots)
	a.crossBodies(c.shots, alpha)
	a.joinShots(alpha)
}

// joinShots has new shots leave the gun they come out of. Both lists are in ID
// order.
func (a *App) joinShots(alpha float64) {
	c := &a.combat
	if a.curr.Tick < c.lastTick { // another match
		c.starts, c.lastShot = c.starts[:0], 0
	}
	c.lastTick = a.curr.Tick
	next, j := c.next[:0], 0
	for i := range a.curr.Projectiles {
		p := &a.curr.Projectiles[i]
		for j < len(c.starts) && c.starts[j].id < p.ID {
			j++
		}
		var s shotStart
		switch {
		case j < len(c.starts) && c.starts[j].id == p.ID:
			s = c.starts[j]
		case p.ID > c.lastShot:
			c.lastShot = p.ID
			var ok bool
			if s, ok = a.startShot(p); !ok {
				continue
			}
		default:
			continue
		}
		t := (float64(a.curr.Tick-s.from) - 1 + alpha) / s.time
		if t >= 1 {
			continue
		}
		next = append(next, s)
		v := &c.shots[i]
		v.local = v.local.Add(s.off.Scale(1 - t*t*(3-2*t)))
		if v.dir != (mathx.Vec3{}) {
			if d := v.dir.Scale(p.Step.Len()).Add(s.off.Scale(-6 * t * (1 - t) / s.time)); d.LenSq() > 1e-9 {
				v.dir = d.Norm()
			}
		}
	}
	c.starts, c.next = next, c.starts
}

// startShot finds the gun that p, a new shot, comes out of, and has it flash.
func (a *App) startShot(p *protocol.ProjectileState) (shotStart, bool) {
	k, ok := a.viewOf(p.Shooter)
	if !ok || p.Second || p.To != 0 || p.Cargo != "" && a.units[k].info.Holds > 0 {
		return shotStart{}, false
	}
	v := &a.units[k]
	if v.state.Body != p.Body || v.model == nil {
		return shotStart{}, false
	}
	a.combat.tips = a.tipsOf(v, a.combat.tips[:0])
	if len(a.combat.tips) == 0 {
		return shotStart{}, false
	}
	tip := a.combat.tips[int(p.ID)%len(a.combat.tips)]
	center := v.center.Sub(v.local) // the body's
	at := tip.at.Sub(center)
	from := p.Pos.Sub(p.Step)
	if a.shotInAir(p) {
		from = a.lowered(p.Body, from)
	}
	if g, ok := a.ground(p.Body, from); ok {
		from = liftAbove(from, g+projectileClearance)
	}
	if a.lookOn() && !v.off && !v.tiny && v.center.Dist(mvec(a.camera3D().Position)) < flashDist {
		s, known := a.look.fx.shots[p.ID]
		if !known {
			s = a.styleOf(p.From)
		}
		a.look.fx.muzzle(p.Body, at, tip.dir, s, teamLight(p.Owner))
	}
	off := at.Sub(from)
	s := shotStart{id: p.ID, off: off, from: a.curr.Tick - 1}
	if step := p.Step.Len(); step > 0 {
		s.time = min(off.Len()/(joinShare*step), joinMax)
	}
	return s, s.time > 0.05
}
