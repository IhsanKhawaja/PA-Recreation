package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Rockets (sim/liftoff.go), as they are seen. What an Orbital Launcher makes stands packed on
// the rocket, under an open shroud that closes round it. The rocket leaves the pad on a column
// of fire and smoke, drops its boosters and the shroud on the way and falls back itself once it
// is up, as in Titans, and what it carried puts itself together (lookgen.Kit). A new rocket
// stands on the pad a moment later.
//
// Where the unit is, and how far, is the sim's (UnitState.Launch), and so is where and when the
// spent rocket lands (Snapshot.Falls, sim/rocketfall.go), which hurts who stands there: a ring on
// the ground shows the spot. Without room for it, it burns up. All the rest is a picture: boosters, the shroud and what is left of
// a rocket that was shot down harm nobody and burn up before they are down.

const (
	boostersOff = 0.52 // shares of the way up, as time, at which these drop
	shroudOff   = 0.84

	padEmpty  = 1.9 // seconds until the next rocket begins to form, and until it stands there
	padRocket = 3.8 // less than the sim waits (padClear)

	stageFall = 46.0 // world units/s²
	stageLow  = 0.3  // of the way up: what falls burns up there

	shroudOpen = 74.0 // degrees each half stands open while the payload is made
)

// liftoffs is what the client knows about rockets.
type liftoffs struct {
	pads   []padState
	stages []stage
	pose   []lookgen.Xf
}

// padState is a launcher that a rocket has left.
type padState struct {
	id   protocol.EntityID
	left uint64 // the tick
}

// stage is a piece of a rocket on its way down.
type stage struct {
	part  int // lookgen.RocketCore and so on
	body  protocol.BodyID
	owner protocol.PlayerID
	unit  protocol.EntityID // what the rocket took up, if the sim lands it
	born  uint64
	frame affine // where it was then, planet-local
	mid   mathx.Vec3
	v     mathx.Vec3
	axis  mathx.Vec3
	spin  float64 // rad/s
	low   float64 // the radius at which it is gone
	out   bool
	last  mathx.Vec3 // where it last left smoke
	land  mathx.Vec3 // where the sim has it land, planet-local; zero = it burns up
	takes float64    // seconds until then
}

// fallTime is how long a rocket falls, seconds.
func (a *App) fallTime() float64 { return protocol.FallTicks * a.tickTime() }

// LaunchClimb is how far up a rocket is t seconds after it left, 0..1 (sim's climb).
func LaunchClimb(t float64) float64 {
	x := mathx.Clamp(t*20/protocol.LiftTicks, 0, 1)
	return smoothstep(0, 1, x*(0.45+0.55*x))
}

func ofXf(x lookgen.Xf) affine { return affine{X: x.X, Y: x.Y, Z: x.Z, T: x.T} }

// isPad reports whether d launches rockets.
func isPad(id protocol.DefID) bool { return id == launcherDef }

// noteLiftoffs follows the rockets from snapshot prev to curr: which pads they left, and what
// they dropped.
func (a *App) noteLiftoffs(prev, curr protocol.Snapshot) {
	l := &a.rockets
	l.pads = slices.DeleteFunc(l.pads, func(p padState) bool {
		return curr.Tick < p.left || float64(curr.Tick-p.left)*a.tickTime() > padRocket+1
	})
	l.stages = slices.DeleteFunc(l.stages, func(s stage) bool { return s.out || curr.Tick < s.born || bodyGone(curr, s.body) })
	i := 0
	for j := range curr.Units {
		u := &curr.Units[j]
		if u.Launch == 0 {
			continue
		}
		for i < len(prev.Units) && prev.Units[i].ID < u.ID {
			i++
		}
		var was *protocol.UnitState
		if i < len(prev.Units) && prev.Units[i].ID == u.ID {
			was = &prev.Units[i]
		}
		if was == nil {
			if pad := padUnder(u, curr.Units); pad != nil && u.Launch < 0.1 {
				l.pads = slices.DeleteFunc(l.pads, func(p padState) bool { return p.id == pad.ID })
				l.pads = append(l.pads, padState{pad.ID, curr.Tick})
			}
			continue
		}
		v := u.Pos.Sub(was.Pos).Scale(1 / a.tickTime())
		crossed := func(at float64) bool { return was.Launch < at && u.Launch >= at }
		if crossed(boostersOff) {
			for k := range 4 {
				a.dropStage(u, lookgen.RocketBooster, k, v, curr.Tick)
			}
		}
		if crossed(shroudOff) {
			a.dropStage(u, lookgen.RocketShroud, 0, v, curr.Tick)
			a.dropStage(u, lookgen.RocketShroud, 1, v, curr.Tick)
		}
		if was.Launch <= 1 && u.Launch > 1 && !slices.ContainsFunc(curr.Falls, func(f protocol.FallState) bool { return f.ID == u.ID }) {
			a.dropStage(u, lookgen.RocketCore, 0, mathx.Vec3{}, curr.Tick) // no room for it to land
		}
		if a.lookOn() {
			a.look.fx.launchTick(a, u, was)
		}
	}
	for i := range curr.Falls {
		if f := &curr.Falls[i]; !slices.ContainsFunc(l.stages, func(s stage) bool { return s.unit == f.ID }) {
			a.dropRocket(f, curr)
		}
	}
	// One that was shot down: what was left of its rocket comes down in pieces.
	vanished(prev.Units, curr.Units, func(u protocol.UnitState) protocol.EntityID { return u.ID }, func(u protocol.UnitState) {
		if u.Launch == 0 || u.Launch > 1 || bodyGone(curr, u.Body) || a.fogHidden(u.Body, u.Pos, u.Owner) {
			return
		}
		a.dropStage(&u, lookgen.RocketCore, 0, mathx.Vec3{}, curr.Tick)
		if u.Launch < boostersOff {
			for k := range 4 {
				a.dropStage(&u, lookgen.RocketBooster, k, mathx.Vec3{}, curr.Tick)
			}
		}
		if a.lookOn() {
			at := a.liftLocal(u.Body, u.Pos)
			g, _ := a.ground(u.Body, at)
			a.look.fx.explode(u.Body, at.Sub(at.Norm().Scale(12)), 9, g, at.Norm(), at.Len()-g < 45, u.Owner)
		}
	})
}

// landed reports whether rocket f of the last snapshot is down in curr.
func landed(f *protocol.FallState, curr *protocol.Snapshot) bool {
	return f.Left <= 2 && !slices.ContainsFunc(curr.Falls, func(g protocol.FallState) bool { return g.ID == f.ID })
}

// underRocket reports whether u stands where a spent rocket has just landed.
func underRocket(prev, curr *protocol.Snapshot, u *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	return slices.ContainsFunc(prev.Falls, func(f protocol.FallState) bool {
		return f.Body == u.Body && landed(&f, curr) && f.To.Dist(u.Pos) < f.Reach+2*catalog[u.Def].Radius
	})
}

// padUnder is the launcher that u, just off, stands on.
func padUnder(u *protocol.UnitState, units []protocol.UnitState) *protocol.UnitState {
	var best *protocol.UnitState
	near := math.Cos(0.02)
	for i := range units {
		if p := &units[i]; isPad(p.Def) && p.Owner == u.Owner && p.Body == u.Body {
			if d := p.Pos.Norm().Dot(u.Pos.Norm()); d > near {
				best, near = p, d
			}
		}
	}
	return best
}

// rocketFrame is where the rocket under a unit at local is, in the launcher's measure.
func (a *App) rocketFrame(local, fwd mathx.Vec3) affine {
	r, up := a.catalog[launcherDef].Radius, local.Norm()
	return modelFrame(local.Sub(up.Scale(lookgen.RocketTop*r)), up, fwd, r, 1)
}

// partFrame is where rocket piece part (the k-th of its kind) hangs on a rocket at frame f;
// open is how far the shroud stands open, degrees.
func partFrame(f affine, part, k int, open float64) affine {
	switch part {
	case lookgen.RocketBooster:
		turn := rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), float64(k)*math.Pi/2)
		return f.then(translate(lookgen.BoosterAt(k)).then(turn))
	case lookgen.RocketShroud:
		if k == 1 {
			f = f.then(rotateAbout(mathx.Vec3{}, mathx.V3(0, 1, 0), math.Pi))
		}
		if open > 0 {
			f = f.then(rotateAbout(lookgen.ShroudHinge(), mathx.V3(0, 0, -1), open*math.Pi/180))
		}
	}
	return f
}

// dropStage lets a piece of u's rocket go, which moves at v.
func (a *App) dropStage(u *protocol.UnitState, part, k int, v mathx.Vec3, tick uint64) {
	if !a.lookOn() || !effects.on(effLeaving) || len(a.rockets.stages) > 400 {
		return
	}
	local := a.liftLocal(u.Body, u.Pos)
	up, whole := local.Norm(), a.rocketFrame(local, u.Forward)
	f := partFrame(whole, part, k, 0)
	mid := lookgen.RocketMid(part)
	away := f.apply(mid).Sub(whole.T).ProjectOnPlane(up).Norm()
	g, _ := a.ground(u.Body, local)
	fx := a.look.fx
	s := stage{part: part, body: u.Body, owner: u.Owner, born: tick, frame: f, mid: mid, v: v,
		low: g + (local.Len()-g)*stageLow*fx.span(0.8, 1.2)}
	switch part {
	case lookgen.RocketCore: // it lets go and tips over
		side := whole.X.Norm().Scale(fx.span(-1, 1)).Add(whole.Z.Norm().Scale(fx.span(-1, 1))).Norm()
		s.v = v.Sub(up.Scale(9)).Add(side.Scale(5))
		s.axis, s.spin = up.Cross(side).Norm(), fx.span(0.5, 0.8)
	case lookgen.RocketBooster:
		s.v = v.Add(away.Scale(fx.span(15, 19)))
		s.axis, s.spin = up.Cross(away).Norm(), fx.span(1.0, 1.9)
	default:
		s.v = v.Add(away.Scale(fx.span(17, 21))).Add(up.Scale(3))
		s.axis, s.spin = up.Cross(away).Norm(), fx.span(1.6, 2.4)
	}
	if s.axis == (mathx.Vec3{}) {
		s.axis = whole.X.Norm()
	}
	s.last = f.apply(mid)
	a.rockets.stages = append(a.rockets.stages, s)
}

// dropRocket lets the spent rocket f of the sim fall.
func (a *App) dropRocket(f *protocol.FallState, curr protocol.Snapshot) {
	if !a.lookOn() || !effects.on(effLeaving) {
		return
	}
	u := protocol.UnitState{ID: f.ID, Body: f.Body, Owner: f.Owner, Pos: f.From, Forward: f.From.AnyPerp()}
	if i, ok := slices.BinarySearchFunc(curr.Units, f.ID, func(u protocol.UnitState, id protocol.EntityID) int { return cmp.Compare(u.ID, id) }); ok {
		u.Forward = curr.Units[i].Forward
	}
	n := len(a.rockets.stages)
	a.dropStage(&u, lookgen.RocketCore, 0, mathx.Vec3{}, curr.Tick)
	if len(a.rockets.stages) == n {
		return
	}
	s := &a.rockets.stages[n]
	s.unit, s.land, s.takes = f.ID, a.liftLocal(f.Body, f.To), a.fallTime()
	s.born -= min(s.born, uint64(max(protocol.FallTicks-1-f.Left, 0)))
	up := f.From.Norm()
	if side := s.land.ProjectOnPlane(up).Norm(); side != (mathx.Vec3{}) { // it tips over that way, and comes down nose first
		s.axis, s.spin = up.Cross(side).Norm(), math.Pi*0.94/a.fallTime()
	}
}

// at is where the stage is after age seconds, planet-local, and the middle of it.
func (s *stage) at(age float64) (affine, mathx.Vec3) {
	was := s.frame.apply(s.mid)
	mid := was.Add(s.v.Scale(age)).Sub(was.Norm().Scale(stageFall / 2 * age * age))
	if s.land != (mathx.Vec3{}) { // over there evenly, down faster and faster
		k := mathx.Clamp(age/s.takes, 0, 1)
		mid = was.Norm().Slerp(s.land.Norm(), k).Scale(was.Len() + (s.land.Len()-was.Len())*k*k)
	}
	turn := rotateAbout(mathx.Vec3{}, s.axis, s.spin*age)
	f := turn.then(affine{X: s.frame.X, Y: s.frame.Y, Z: s.frame.Z, T: s.frame.T.Sub(was)})
	f.T = f.T.Add(mid)
	return f, mid
}

// padOf is how much of a rocket stands on launcher id, age seconds of a tick after the last
// snapshot: 0 none, 1 a whole one.
func (a *App) padOf(id protocol.EntityID, alpha float64) float64 {
	for _, p := range a.rockets.pads {
		if p.id == id {
			t := (float64(a.curr.Tick-p.left) + alpha) * a.tickTime()
			return mathx.Clamp((t-padEmpty)/(padRocket-padEmpty), 0, 1)
		}
	}
	return 1
}

// rocketLook is the models of the detailed look for all this.
type rocketLook struct {
	parts [lookgen.NumRocket]*lookUnit
	kits  map[protocol.DefID]*lookUnit
}

// load makes the entries; the meshes are made when they are first asked for.
func (k *rocketLook) load(r *lookRenderer) {
	for i := range k.parts {
		k.parts[i] = &lookUnit{def: launcherDef, make: func(lod int) *lookgen.Model { return lookgen.RocketPart(i, lod) }}
		r.order = append(r.order, k.parts[i])
	}
	k.kits = map[protocol.DefID]*lookUnit{}
}

// kitOf is the pieces of def, or nil for one that has no model.
func (r *lookRenderer) kitOf(def protocol.DefID) *lookUnit {
	if u := r.rocket.kits[def]; u != nil {
		return u
	}
	src := r.units[def]
	if src == nil {
		return nil
	}
	u := &lookUnit{def: def, kit: func(lod int) *lookgen.Kit { return lookgen.Packed(src.make, lod) }, top: src.top, bottom: src.bottom}
	r.rocket.kits[def], r.order = u, append(r.order, u)
	return u
}

// some is the finest level of u at or below lod that is ready, nil if none is; it has them made.
func (r *lookRenderer) some(u *lookUnit, lod int) *lookLOD {
	if l := r.level(u, max(lod, lookgen.LOD1)); l.ready {
		return l
	}
	for lod := range lookgen.NumLODs {
		if u.lod[lod].ready {
			return &u.lod[lod]
		}
	}
	return nil
}

// launchInk is what the unit shader needs to know of an instance (lookunits.go).
type launchInk struct {
	cut, seed, owner float32
}

// piece queues group g of level l at f, given in the world, and its shadow if the ground is
// near.
func (r *lookRenderer) piece(l *lookLOD, g int, f affine, ink launchInk, shade bool) {
	if g >= len(l.groups) {
		return
	}
	m := toMatrix(f)
	m.M3, m.M11, m.M15 = ink.cut, ink.seed, ink.owner
	lg := &l.groups[g]
	lg.mats = append(lg.mats, m)
	if shade && effects.on(effShadows) && r.casts.near.holds(&r.casts, f.T, 40) {
		lg.shadow[0] = append(lg.shadow[0], m)
	}
}

// markPads hides the rocket that belongs to a launcher's model wherever it is drawn by itself.
func (r *lookRenderer) markPads(a *App, alpha float64) {
	for i := range a.units {
		v := &a.units[i]
		if !isPad(v.state.Def) || v.state.Built < 1 || !effects.on(effLeaving) {
			continue
		}
		if v.state.Making != "" { // it will be needed
			if k := r.kitOf(v.state.Making); k != nil {
				r.some(k, lookgen.LOD1)
			}
		}
		v.pad = a.padOf(v.state.ID, alpha)
		packing := v.state.Making != "" && v.made > 0 && !v.tiny
		v.bare = (v.pad < 1 || packing) && r.rocketReady()
	}
}

func (r *lookRenderer) rocketReady() bool {
	for _, p := range r.rocket.parts {
		if r.some(p, lookgen.LOD1) == nil {
			return false
		}
	}
	return true
}

// rides reports whether v is drawn by queueLiftoffs instead of like any unit.
func (r *lookRenderer) rides(v *unitView) bool {
	return v.launch > 0 && effects.on(effLeaving) && r.rocketReady() && r.kitOf(v.state.Def) != nil && r.some(r.kitOf(v.state.Def), lookgen.LOD1) != nil
}

// packedIn is where a kit stands packed on a rocket at frame f (launcher measure), when the
// unit's own radius is R: the frame for its pieces, and how much smaller than full size it is.
func packedIn(f affine, k *lookgen.Kit, pad, R float64) (affine, float64) {
	s := math.Min(1, math.Min(lookgen.ShroudWide*pad/(k.Wide*R), lookgen.ShroudTall*pad/(k.Tall*R)))
	q := s * R / pad
	return f.then(scaleAffine(q, q, q, mathx.V3(0, lookgen.RocketTop, 0))).then(ofXf(k.Pack)), s
}

// queueLiftoffs adds the rockets, on their pads, in flight and falling, and what unfolds.
func (r *lookRenderer) queueLiftoffs(a *App, cam mathx.Vec3, screenH, alpha float64) {
	if !r.rocketReady() {
		return
	}
	pad := a.catalog[launcherDef].Radius
	lodAt := func(p mathx.Vec3, radius float64) int {
		return unitLOD(modelPx(radius, p.Dist(cam), screenH, 45), r.q, false)
	}
	for i := range a.units {
		v := &a.units[i]
		if v.tiny || v.state.Body == 0 {
			continue
		}
		ink := launchInk{seed: float32(unitPhase(v.state.ID)), owner: float32(2 + int(v.state.Owner)%numOwners)}
		if v.bare {
			r.queuePad(a, v, ink, lodAt(v.center, pad), pad)
			continue
		}
		if !r.rides(v) {
			continue
		}
		c := v.ground.Sub(v.at)
		f := a.rocketFrame(v.at, v.xform.Z)
		f.T = f.T.Add(c)
		lod := lodAt(v.ground, pad)
		near := v.launch < 0.45
		kit := r.kitOf(v.state.Def)
		l := r.some(kit, lod)
		k := l.kit
		R := max(v.info.Radius, 1)
		var place affine
		share := 0.0
		if v.launch <= 1 {
			r.rocketParts(f, lod, rocketInk(v.state.Owner), near, v.launch < boostersOff, v.launch < shroudOff, 0)
			if v.launch < shroudOff {
				continue // nobody sees it
			}
			place, _ = packedIn(f, k, pad, R)
		} else {
			share = v.launch - 1
			place = unpack(f, v.xform, k, pad, R, share)
		}
		a.rockets.pose = k.Pose(a.rockets.pose, share)
		for g := range l.groups {
			r.piece(l, g, place.then(ofXf(a.rockets.pose[int(l.groups[g].g)])), ink, false)
		}
	}
	for i := range a.rockets.stages {
		s := &a.rockets.stages[i]
		if s.body != a.focus || s.out {
			continue
		}
		f, _ := s.at((float64(a.curr.Tick-s.born) + alpha) * a.tickTime())
		f.T = f.T.Add(a.bodyPos(s.body, alpha))
		if l := r.some(r.rocket.parts[s.part], lodAt(f.T, pad)); l != nil {
			r.piece(l, 0, f, rocketInk(s.owner), false)
		}
	}
}

// unpack is where a unit is while it unfolds: from its packed place on the rocket it drifts to
// where it belongs, levels out and comes to its full size.
func unpack(rocket, own affine, k *lookgen.Kit, pad, R, share float64) affine {
	_, s := packedIn(rocket, k, pad, R)
	e := smoothstep(0, 0.42, share)
	size := s + (1-s)*e
	turn := ofXf(k.Pack)
	foot := turn.T
	turn.T = mathx.Vec3{}
	back := identity
	if turn.Y.Y < 0.5 { // nose up
		back = rotateAbout(mathx.Vec3{}, mathx.V3(1, 0, 0), -math.Pi/2*(1-e))
	}
	back.T = foot.Scale(1 - e)
	return own.then(scaleAffine(size, size, size, mathx.Vec3{})).then(back)
}

// rocketInk is that of a player's rockets. They are all painted the same, so that nothing
// changes when one leaves its pad or lets its pieces go.
func rocketInk(owner protocol.PlayerID) launchInk {
	return launchInk{seed: float32(unitPhase(protocol.EntityID(owner))), owner: float32(2 + int(owner)%numOwners)}
}

// queuePad draws the rocket on the pad of launcher v: the next one as it forms, or the one
// that is being loaded.
func (r *lookRenderer) queuePad(a *App, v *unitView, ink launchInk, lod int, pad float64) {
	f, own := v.xform, rocketInk(v.state.Owner)
	if v.pad < 1 {
		if v.pad <= 0 {
			return
		}
		own.cut = 100 + float32(2.25*v.pad)
		for k := range 4 {
			b := own
			b.cut = 100 + float32(mathx.Clamp(2.25*v.pad-0.34, 0, 1))
			r.piece(r.some(r.rocket.parts[lookgen.RocketBooster], lod), 0, partFrame(f, lookgen.RocketBooster, k, 0), b, true)
		}
		r.piece(r.some(r.rocket.parts[lookgen.RocketCore], lod), 0, f, own, true)
		if v.state.Making == "" || v.made <= 0 {
			for k := range 2 {
				r.piece(r.some(r.rocket.parts[lookgen.RocketShroud], lod), 0, partFrame(f, lookgen.RocketShroud, k, 0), own, true)
			}
		}
		return
	}
	open := shroudOpen * smoothstep(0, 0.07, v.made) * (1 - smoothstep(0.93, 0.995, v.made))
	r.rocketParts(f, lod, own, true, true, true, open)
	kit := r.kitOf(v.state.Making)
	if kit == nil || open == 0 {
		return
	}
	l := r.some(kit, lod)
	if l == nil {
		return
	}
	k, info := l.kit, a.catalog[v.state.Making]
	place, _ := packedIn(f, k, pad, max(info.Radius, 1))
	a.rockets.pose = k.Pose(a.rockets.pose, 0)
	for g := range l.groups { // first as light, then for real, from its foot up
		lo, hi := float64(l.groups[g].low), float64(l.groups[g].high)
		if solid := (v.made - 0.6) / 0.3; solid > 0 {
			ink.cut = 0
			if solid < 1 {
				ink.cut = 100 + float32(lo+(hi-lo)*solid)
			}
		} else {
			ink.cut = holoRising + float32(lo+(hi-lo)*mathx.Clamp((v.made-0.04)/0.5, 0.01, 1))
		}
		r.piece(l, g, place.then(ofXf(a.rockets.pose[int(l.groups[g].g)])), ink, false)
	}
}

// rocketParts draws a rocket at f with what is still on it.
func (r *lookRenderer) rocketParts(f affine, lod int, ink launchInk, shade, boosters, shroud bool, open float64) {
	r.piece(r.some(r.rocket.parts[lookgen.RocketCore], lod), 0, f, ink, shade)
	if boosters {
		for k := range 4 {
			r.piece(r.some(r.rocket.parts[lookgen.RocketBooster], lod), 0, partFrame(f, lookgen.RocketBooster, k, 0), ink, shade)
		}
	}
	if shroud {
		for k := range 2 {
			r.piece(r.some(r.rocket.parts[lookgen.RocketShroud], lod), 0, partFrame(f, lookgen.RocketShroud, k, open), ink, shade)
		}
	}
}

// plainModel is the rocket of the classic look, in the launcher's measure; its tip is at 0.
var plainModel = compileModel([]modelPart{
	cyl(colLight, v(0, -1.1, 0), 0.2, 1.1),
	cone(colGlow, v(0, -1.1, 0), 0.17, 0.5).rotated(180, 0, 0),
})

// plainRocket queues the rocket under v in the classic look, and says where v is: small on top
// of it, and larger while it unfolds.
func (r *unitRenderer) plainRocket(v *unitView) affine {
	k := 0.45
	if v.launch > 1 {
		k += 0.55 * smoothstep(0, 0.6, v.launch-1)
	} else {
		r.add(plainModel, modelFrame(v.ground, v.up, v.xform.Z, 13, 1), v.state.Owner, false, nil)
	}
	return v.xform.then(scaleAffine(k, k, k, mathx.Vec3{}))
}
