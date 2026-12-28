package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Missiles (R8): the one standing in its launcher, the one in flight and what
// it does where it lands.

const (
	nukeReach = 150.0 // how far the blast reaches (the def's splash radius)
	nukeLow   = 25.0  // one that is gone higher up than this was shot down
)

// isNuke reports whether p is a missile launched on orders.
func isNuke(p *protocol.ProjectileState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	return p.Special && catalog[p.From].Magazine > 0
}

// missilesReady is how many missiles the player's launchers ids hold.
func (a *App) missilesReady(ids []protocol.EntityID) (n int) {
	forSelected(ids, a.curr.Units, func(u *protocol.UnitState) { n += u.Ammo })
	return n
}

// missileFrame is where a missile of radius r is drawn, nose along dir, with its
// tail at foot.
func missileFrame(foot, dir mathx.Vec3, r float64) affine {
	return modelFrame(foot, dir, dir.AnyPerp(), r, 1)
}

// drawNukes draws the missiles in flight, and those of the player's own that
// stand ready in their launchers (3D pass).
func (a *App) drawNukes(alpha float64) {
	put := func(launcher protocol.DefID, foot, dir mathx.Vec3, owner protocol.PlayerID) {
		m, ok := a.catalog[a.catalog[launcher].Builds[0]]
		if !ok {
			return
		}
		frame := missileFrame(foot, dir, m.Radius)
		tint := teamColors[int(owner)%len(teamColors)]
		if !a.lookOn() || !a.look.drawNow(m.ID, m.Chassis, frame, tint, false) {
			a.unitR.drawModel(m.ID, m.Chassis, frame, tint, false, 255)
		}
	}
	for i, s := range a.combat.shots {
		if p := &a.curr.Projectiles[i]; isNuke(p, a.catalog) {
			dir := s.dir
			if dir == (mathx.Vec3{}) {
				dir = s.local.Norm()
			}
			put(p.From, a.bodyPos(s.body, alpha).Add(s.local).Sub(dir.Scale(nukeHalf)), dir, p.Owner)
		}
	}
	for i := range a.units {
		if v := &a.units[i]; v.state.Ammo > 0 && v.info.SpecialRange > 0 && !v.off && v.state.Body != 0 {
			put(v.state.Def, v.ground.Add(v.up.Scale(1)), v.up, v.state.Owner)
		}
	}
}

// nukeHalf is half the missile's length, from its position to its tail.
const nukeHalf = 12.0

// nukeFlame is the engine of missile s: a long flame and a thick trail.
func (f *lookFX) nukeFlame(id protocol.ProjectileID, s projectileView, w, dir mathx.Vec3, dt float64) {
	tail := dir.Scale(-nukeHalf)
	f.now(fxShot, w.Add(tail).Sub(dir.Scale(9)), dir.Scale(9), 2.6, colHot, 1, 0, 0)
	f.now(fxGlow, w.Add(tail), dir, 16, colFireLight, 0.8, 0, 0)
	if dt <= 0 {
		return
	}
	at := s.local.Add(tail)
	from, ok := f.trail[id]
	f.trail[id] = at
	if gap := at.Dist(from); ok && gap < 60 {
		for t := 0.0; t < gap; t += 2.2 {
			p := from.Lerp(at, t/gap)
			f.add(puff{kind: fxFire, body: s.body, p: p, v: dir.Scale(-8), s0: 1.6, s1: 3, life: f.span(0.25, 0.45), drag: 1, col: white3, a: 0.9})
			f.add(puff{kind: fxSmoke, body: s.body, p: p, v: f.ball(), s0: 2.2, s1: f.span(5, 8), life: f.span(3, 5), age: -0.2, drag: 1, col: colSteam, a: 0.5})
		}
	}
}

// nukeColor marks the ground a missile being aimed will destroy.
var nukeColor = rl.NewColor(255, 70, 50, 235)

// mushroom is a missile going off: a flash, a wall of dust running out to
// reach, and a cloud that climbs on its stem and stands for a while.
func (f *lookFX) mushroom(body protocol.BodyID, p mathx.Vec3, reach, floor float64, slope mathx.Vec3) {
	up := p.Norm()
	g := up.Scale(floor + 0.5)
	c := up.Scale(floor + reach*0.12)
	f.light(lamp{body: body, p: up.Scale(floor + reach*0.4), col: [3]float32{160, 110, 60}, reach: reach * 3, life: 3.5})
	f.add(puff{kind: fxFlash, body: body, p: c, s0: reach * 1.6, s1: reach * 2.6, life: 0.6, col: white3, a: 1})
	f.add(puff{kind: fxGlow, body: body, p: c, s0: reach * 2.4, s1: reach * 1.6, life: 3, col: colFireLight, a: 0.9})
	f.add(puff{kind: fxRing, body: body, p: g, axis: slope, s0: reach * 0.1, s1: reach * 1.1, life: 1.6, a: 1})
	f.add(puff{kind: fxRing, body: body, p: g, axis: slope, s0: reach * 0.05, s1: reach * 0.7, life: 2.2, age: -0.2, a: 1})
	f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.2), axis: slope, s0: reach * 0.75, s1: reach * 0.75, life: 90, a: 1})
	side := up.AnyPerp().Norm()
	out := func() mathx.Vec3 { return rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side) }
	for range f.count(110) { // dust, running outward
		d := out()
		f.add(puff{kind: fxSmoke, body: body, p: g.Add(d.Scale(reach * f.span(0.08, 0.25))), v: d.Scale(reach * f.span(0.45, 0.75)).Add(up.Scale(f.span(2, 8))),
			s0: reach * 0.06, s1: reach * f.span(0.12, 0.2), life: f.span(2.5, 5), drag: 0.8, col: colDust, a: 0.6, floor: floor})
	}
	const rise = 0.17            // of reach, per second, until it stands
	for i := range f.count(90) { // the stem
		h := float64(i%30) / 30
		q := up.Scale(floor + reach*0.75*h*f.rnd()).Add(out().Scale(reach * f.span(0, 0.09)))
		f.add(puff{kind: fxSmoke, body: body, p: q, v: up.Scale(reach * rise * f.span(0.3, 0.9)), s0: reach * 0.09, s1: reach * f.span(0.14, 0.22),
			life: f.span(6, 11), age: -0.1 - 0.7*h, drag: 0.25, col: colSmokeDark, a: 0.75, floor: floor})
	}
	for range f.count(130) { // the cap: a rolling ring of fire that turns to smoke
		d := out()
		r := reach * f.span(0.04, 0.3)
		q := c.Add(d.Scale(r * 0.4)).Add(up.Scale(reach * f.span(0, 0.1)))
		v := d.Scale(r * 0.55).Add(up.Scale(reach * (0.62 - 0.55*r/reach)))
		f.add(puff{kind: fxFire, body: body, p: q, v: v, s0: reach * 0.08, s1: reach * f.span(0.16, 0.26), life: f.span(1.6, 3), age: -f.rnd() * 0.3, drag: 0.8, col: white3, a: 1, floor: floor})
		f.add(puff{kind: fxSmoke, body: body, p: q.Add(v.Scale(0.45)), v: v.Scale(0.68), s0: reach * 0.12, s1: reach * f.span(0.24, 0.36), life: f.span(6, 11), age: -0.9 - f.rnd()*0.6, drag: 0.75, col: colSmokeDark, a: 0.8, floor: floor})
	}
}
