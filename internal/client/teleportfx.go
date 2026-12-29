package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Teleporters: the light in an open one (UnitState.Open), and a flash at both
// ends when a unit goes through. The snapshot does not say that a unit went
// through; it is seen from its position.

// leapDist is how far (world units) a unit can't get in one tick on its own:
// the fastest aircraft moves a tenth of it.
const leapDist = 60.0

// leapt reports whether a unit that was at from a tick ago and is at to, on
// the same body, was put there instead of moving.
func leapt(from, to mathx.Vec3) bool { return to.Sub(from).LenSq() > leapDist*leapDist }

// gatePass is one unit going through a teleporter.
type gatePass struct {
	id               protocol.EntityID
	fromBody, toBody protocol.BodyID
	from, to         mathx.Vec3 // planet-local
	radius           float64
	owner            protocol.PlayerID
}

// passed reports whether the unit that was p a tick ago and is u now went
// through a teleporter in between. The radius is left to the caller.
func passed(p, u *protocol.UnitState) (gatePass, bool) {
	if u.Layer != protocol.LayerLand || p.Body == 0 || u.Body == 0 || p.Body == u.Body && !leapt(p.Pos, u.Pos) {
		return gatePass{}, false
	}
	return gatePass{id: u.ID, fromBody: p.Body, toBody: u.Body, from: p.Pos, to: u.Pos, owner: u.Owner}, true
}

// gatePasses appends to out every unit that went through a teleporter between
// two snapshots' units (both sorted by ID).
func gatePasses(prev, curr []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, out []gatePass) []gatePass {
	j := 0
	for i := range curr {
		u := &curr[i]
		for j < len(prev) && prev[j].ID < u.ID {
			j++
		}
		if j >= len(prev) || prev[j].ID != u.ID {
			continue
		}
		if p, ok := passed(&prev[j], u); ok {
			p.radius = radiusOf(catalog, u.Def)
			out = append(out, p)
		}
	}
	return out
}

// wentThrough reports whether somebody else's u, gone from now, most likely
// left through their open teleporter: it stood in one, in good health.
func wentThrough(u *protocol.UnitState, now []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	if u.Owner == localPlayer || u.Layer != protocol.LayerLand || u.Built < 1 || u.Health <= 0.5*u.MaxHealth {
		return false
	}
	for i := range now {
		g := &now[i]
		if g.Open && g.Owner == u.Owner && g.Body == u.Body && g.Pos.Dist(u.Pos) < radiusOf(catalog, g.Def)+radiusOf(catalog, u.Def) {
			return true
		}
	}
	return false
}

// noteGates flashes both ends of every pass in the last tick, where they are
// in sight.
func (a *App) noteGates() {
	c := &a.combat
	c.passes = gatePasses(a.prev.Units, a.curr.Units, a.catalog, c.passes[:0])
	for _, p := range c.passes {
		for _, end := range [2]struct {
			body protocol.BodyID
			at   mathx.Vec3
		}{{p.fromBody, p.from}, {p.toBody, p.to}} {
			if a.fogHidden(end.body, end.at, p.owner) {
				continue
			}
			mid := end.at.Add(end.at.Norm().Scale(p.radius * 0.7))
			if a.lookOn() {
				a.look.fx.pass(end.body, mid, p.radius)
			} else {
				c.fx = append(c.fx, effect{body: end.body, local: mid, size: p.radius * 1.8, life: deathLife})
			}
		}
	}
}

// pass is the flash of a unit of radius r going through a teleporter at p.
func (f *lookFX) pass(body protocol.BodyID, p mathx.Vec3, r float64) {
	up := p.Norm()
	f.add(puff{kind: fxFlash, body: body, p: p, s0: r * 2, s1: r * 2.8, life: 0.2, col: colIon, a: 0.4})
	f.add(puff{kind: fxGlow, body: body, p: p, s0: r * 2.4, s1: r * 1.6, life: 0.45, col: colIon, a: 0.3})
	f.light(lamp{body: body, p: p.Add(up.Scale(r * 0.5)), col: [3]float32{4, 9, 15}, reach: r * 6, life: 0.4})
	for range f.count(14) {
		d := f.ball()
		f.add(puff{kind: fxGlow, body: body, p: p.Add(d.Scale(r * 0.7)), v: d.Scale(r * 2.2).Add(up.Scale(r * 0.8)), s0: r * 0.16, s1: r * 0.05, life: f.span(0.35, 0.9), drag: 2, col: colIon, a: 0.9})
	}
}

// gate is the light in an open teleporter, dist from the camera.
func (f *lookFX) gate(a *App, v *unitView, dist, dt float64) {
	if v.info.Layer == protocol.LayerOrbital {
		f.skyGate(a, v, dt)
		return
	}
	at, axis := gateMiddle(v)
	R := v.info.Radius
	t := a.anim.clock + 20*unitPhase(v.state.ID)
	f.now(fxGate, at, axis, R*lookgen.GateR*1.03, colIon, 1, t, 0)
	if dist > 420 {
		return
	}
	body, c := v.state.Body, v.center.Sub(v.local) // the body's center
	if len(f.lamps) < maxLamps {                   // explosions come first
		f.light(lamp{body: body, p: at.Sub(c), col: [3]float32{4, 8, 13}, reach: R * 2.2, life: 1e-3}) // for this frame
	}
	tip := func(x float64) mathx.Vec3 { return v.xform.apply(mathx.V3(x, gateTipY, 0)) }
	if f.rnd() < 0.6 { // a spark between the horns
		l, r := tip(-gateTipX), tip(gateTipX)
		half := r.Sub(l).Scale(0.5)
		f.now(fxShot, l.Add(half), half, R*0.02*(1+f.rnd()), colIon, float32(f.span(0.3, 1)), 0, 0)
	}
	if f.rnd() < 7*dt*f.amount { // motes drifting out on both sides
		q := f.ball().Scale(R * lookgen.GateR * 0.9).ProjectOnPlane(axis)
		s := axis.Scale(R * f.span(-0.35, 0.35))
		f.add(puff{kind: fxGlow, body: body, p: at.Add(q).Sub(c), v: s, s0: R * 0.025, s1: R * 0.01, life: f.span(0.7, 1.6), col: colIon, a: 0.9})
	}
}

// skyGate is the light below an open Corona: a shaft down to where units come
// out.
func (f *lookFX) skyGate(a *App, v *unitView, dt float64) {
	c := v.center.Sub(v.local) // the body's center
	R := v.info.Radius
	foot := a.surfaceOf(v.state.Body)
	if foot == nil {
		return
	}
	ground, _, ok := foot(v.up)
	if !ok {
		return
	}
	low, top := ground.Len(), v.local.Len()
	mid := v.up.Scale((low + top) / 2)
	f.now(fxShot, c.Add(mid), v.up.Scale((top-low)/2), R*0.16, colIon, 0.35, 0, 0)
	f.now(fxShot, c.Add(mid), v.up.Scale((top-low)/2), R*0.05, colIon, 0.9, 0, 0)
	if f.rnd() < 14*dt*f.amount {
		q := f.ball().Scale(R * 0.5).ProjectOnPlane(v.up)
		f.add(puff{kind: fxGlow, body: v.state.Body, p: v.up.Scale(low + 2).Add(q), v: v.up.Scale(R * f.span(0.5, 1.4)), s0: R * 0.05, s1: R * 0.01, life: f.span(0.7, 1.6), col: colIon, a: 0.9})
	}
}

// The tips of the gate's horns, in model units (lookgen.Teleporter).
const gateTipX, gateTipY = 0.17, 1.58

// gateMiddle is the middle of a teleporter's opening and the way through it,
// in world space.
func gateMiddle(v *unitView) (at, axis mathx.Vec3) {
	return v.xform.apply(mathx.V3(0, lookgen.GateY, 0)), v.xform.Z.Norm()
}

// drawGates is the same light in the classic look: a glowing disc.
func (a *App) drawGates() {
	for i := range a.units {
		v := &a.units[i]
		if !v.state.Open || v.info.Layer == protocol.LayerOrbital || v.off || v.tiny || v.state.Body == 0 || v.state.Built < 1 {
			continue
		}
		at, axis := gateMiddle(v)
		r := v.info.Radius * lookgen.GateR
		pulse := 0.5 + 0.5*wave(a.anim.clock, 0.6, unitPhase(v.state.ID))
		for k := range 3 { // brighter toward the middle, with a slow pulse
			d := axis.Scale(0.15 * float64(k+1))
			q := float32(r * (1 - 0.3*float64(k)))
			rl.DrawCylinderEx(vec(at.Sub(d)), vec(at.Add(d)), q, q, 24, rl.NewColor(110, 230, 255, byteOf(95+45*pulse)))
		}
	}
}
