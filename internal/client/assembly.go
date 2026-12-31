package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What stands in a factory: while it makes a unit, a hologram of that unit
// rises on its build pad as far as it is built, and the finished unit goes from
// the pad out through the gate instead of appearing outside.
//
// To the sim a unit in production is no entity, and a new one stands outside
// the factory from its first tick, on its way to the rally point. So leaving is
// only a picture: the unit is drawn behind its real place on the way there
// (pad, gate, and where it has been since) and catches up within a few seconds.

// buildPad is where a factory puts its units together, in its model frame.
type buildPad struct {
	at mathx.Vec3 // on the floor
	// The floor ends edge in front of the factory's middle and meets the ground
	// (over a ramp) at foot. Both 0: no floor, water or space.
	edge, foot float64
}

var buildPads = map[protocol.DefID]buildPad{
	"bot_factory":         {at: mathx.V3(0, 0.155, 0.1), edge: 0.9, foot: 1.02},
	"bot_factory_adv":     {at: mathx.V3(0, 0.16, 0.1), edge: 0.94, foot: 1.04},
	"vehicle_factory":     {at: mathx.V3(0, 0.125, 0.3), edge: 0.8, foot: 1.12},
	"vehicle_factory_adv": {at: mathx.V3(0, 0.125, 0.25), edge: 0.8, foot: 1.12},
	"air_factory":         {at: mathx.V3(0.02, 0.165, 0.16), edge: 1.0, foot: 1.08},
	"air_factory_adv":     {at: mathx.V3(0, 0.2, 0.13), edge: 1.0, foot: 1.08},
	"naval_factory":       {at: mathx.V3(0, 0, 0.3)},
	"naval_factory_adv":   {at: mathx.V3(0, 0, 0.4)},
	"orbital_launcher":    {at: mathx.V3(0, 1.96, 0)}, // on the tip of the rocket
	"orbital_factory":     {at: mathx.V3(0, 0.92, 0)},
	"unit_cannon":         {at: mathx.V3(0, 0.17, 0.8)},
	"nuke_launcher":       {at: mathx.V3(0, 1.0/16, 0)},
	"anti_nuke_launcher":  {at: mathx.V3(0, 1.0/14, 0)},
}

const (
	formTime  = 0.3  // seconds in which a finished hologram turns solid, before the unit moves
	leaveLag  = 1.7  // how long leaving takes, in times the way out at the unit's own speed
	leaveMin  = 0.7  // ... at least, seconds
	leaveMax  = 3.6  // ... and at most
	leaveRamp = 0.22 // the shares of that time in which it gets going, and falls in with its real place
	leaveTurn = 0.7  // from this share of the way on it turns to its real heading
)

// leaver is a unit on its way out of the factory that made it.
type leaver struct {
	id   protocol.EntityID
	from protocol.EntityID // the factory
	body protocol.BodyID
	born uint64 // the tick it appeared

	pad      buildPad
	size     float64    // the factory's radius
	pos, fwd mathx.Vec3 // and where it stands and faces, planet-local
	pace     float64    // the unit's own speed
	reach    float64    // its radius

	trail []mathx.Vec3 // where it has been, tick by tick
	still bool         // it is drawn on the pad: no room for the next one's hologram yet
}

// madeAt is the factory in prev that made u, new in this tick, or nil: the
// nearest that had one in the works, close enough.
func madeAt(u *protocol.UnitState, prev []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) *protocol.UnitState {
	var best *protocol.UnitState
	from, d := 0.0, catalog[u.Def]
	for i := range prev {
		f := &prev[i]
		if f.Making != u.Def || f.Owner != u.Owner || f.Body != u.Body || f.Built < 1 {
			continue
		}
		info := catalog[f.Def]
		if info.Holds > 0 { // throws them (sim/throw.go)
			continue
		}
		// Along the ground, since what is made may appear in the air or in orbit.
		far := f.Pos.AngleTo(u.Pos) * f.Pos.Len()
		if far > info.Radius+4*d.Radius+12 || best != nil && far >= from {
			continue
		}
		best, from = f, far
	}
	return best
}

// noteLeaving looks for units that came out of a factory in the tick from prev
// to curr, and follows those on their way.
func (a *App) noteLeaving(prev, curr protocol.Snapshot) {
	keep := a.leavers[:0]
	for _, l := range a.leavers {
		i, ok := findUnit(curr.Units, l.id)
		if !ok || curr.Units[i].Body != l.body || curr.Units[i].Aboard != 0 || float64(curr.Tick-l.born)*a.tickTime() > formTime+leaveMax {
			continue
		}
		l.trail = append(l.trail, curr.Units[i].Pos)
		keep = append(keep, l)
	}
	a.leavers = keep
	j := 0
	var makers []protocol.UnitState
	for i := range curr.Units {
		u := &curr.Units[i]
		for j < len(prev.Units) && prev.Units[j].ID < u.ID {
			j++
		}
		if j < len(prev.Units) && prev.Units[j].ID == u.ID || u.Built < 1 || u.Body == 0 {
			continue
		}
		info := a.catalog[u.Def]
		if info.Kind != protocol.DefUnit || u.Launch > 0 || !effects.on(effLeaving) {
			continue
		}
		if makers == nil { // the few that could have made it
			makers = []protocol.UnitState{}
			for k := range prev.Units {
				if prev.Units[k].Making != "" {
					makers = append(makers, prev.Units[k])
				}
			}
		}
		if f := madeAt(u, makers, a.catalog); f != nil {
			a.leavers = append(a.leavers, leaver{
				id: u.ID, from: f.ID, body: u.Body, still: true, born: curr.Tick, pad: buildPads[f.Def], size: a.catalog[f.Def].Radius,
				pos: f.Pos, fwd: f.Forward, pace: info.Speed, reach: info.Radius, trail: []mathx.Vec3{u.Pos},
			})
		}
	}
}

// loading is a finished unit that goes down the hatch of a unit cannon.
type loading struct {
	cannon protocol.EntityID
	def    protocol.DefID
	born   uint64 // the tick it was finished
}

const (
	loadTime  = 0.5  // seconds a unit takes down the hatch, once it is solid
	loadDepth = 1.05 // how far, in times its height
)

// noteLoading looks for units that a unit cannon finished in the tick from prev
// to curr. They are no entities until they are thrown.
func (a *App) noteLoading(prev, curr protocol.Snapshot) {
	a.loadings = slices.DeleteFunc(a.loadings, func(l loading) bool {
		return curr.Tick < l.born || float64(curr.Tick-l.born)*a.tickTime() > formTime+loadTime
	})
	for i := range prev.Units {
		u := &prev.Units[i]
		if u.Making == "" || u.Made < 0.8 || a.catalog[u.Def].Holds == 0 {
			continue
		}
		if k, ok := findUnit(curr.Units, u.ID); ok && (curr.Units[k].Making != u.Making || curr.Units[k].Made < u.Made) {
			a.loadings = append(a.loadings, loading{u.ID, u.Making, curr.Tick})
		}
	}
}

// loadingOn is the unit going down cannon id's hatch.
func (a *App) loadingOn(id protocol.EntityID) (loading, bool) {
	for _, l := range a.loadings {
		if l.cannon == id {
			return l, true
		}
	}
	return loading{}, false
}

// queueLoading draws the unit that goes down the hatch of cannon v.
func (r *lookRenderer) queueLoading(a *App, v *unitView, l loading, cam mathx.Vec3, screenH, alpha float64) {
	info := a.catalog[l.def]
	u := r.unitOf(l.def, info.Chassis)
	if u == nil {
		return
	}
	age := (float64(a.curr.Tick-l.born) + alpha) * a.tickTime()
	down := mathx.Clamp((age-formTime)/loadTime, 0, 1)
	at := v.xform.apply(buildPads[v.state.Def].at).Sub(v.up.Scale(loadDepth * u.top * info.Radius * down * down))
	one := makeView(protocol.UnitState{ID: v.state.ID, Def: l.def, Owner: v.state.Owner, Layer: info.Layer, Body: v.state.Body, Built: 1}, info, at, v.local, v.xform.Z)
	if age < formTime {
		one.forming = math.Max(age/formTime, 0.01)
	}
	r.queue(&one, nil, false, cam, screenH)
}

func (a *App) tickTime() float64 { return 1 / float64(max(a.cfg.TickRate, 1)) }

// findUnit finds id in units, which are sorted by ID.
func findUnit(units []protocol.UnitState, id protocol.EntityID) (int, bool) {
	lo, hi := 0, len(units)
	for lo < hi {
		if m := int(uint(lo+hi) / 2); units[m].ID < id { // the library's search would copy each one it looks at
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo, lo < len(units) && units[lo].ID == id
}

// frame is the factory's model frame, planet-local, on ground at.
func (l *leaver) frame(at mathx.Vec3) affine { return modelFrame(at, l.pos.Norm(), l.fwd, l.size, 1) }

// way is the way out as a line: the pad, the gate where the unit doesn't come
// out right in front of it, where it has been, and where it is now.
func (l *leaver) way(at, now mathx.Vec3) []mathx.Vec3 {
	f := l.frame(at)
	way := make([]mathx.Vec3, 0, len(l.trail)+3)
	way = append(way, f.apply(l.pad.at))
	gate := f.apply(mathx.V3(0, 0, 1)).Add(f.Z.Norm().Scale(l.reach))
	if out := l.trail[0].Sub(l.pos).ProjectOnPlane(l.pos.Norm()).Norm(); out.Dot(f.Z.Norm()) < 0.9 {
		way = append(way, gate)
	}
	way = append(way, l.trail[0])
	if n := len(l.trail); n > 1 { // the last is where it is at the end of this tick
		way = append(way, l.trail[1:n-1]...)
	}
	return append(way, now)
}

// lasts is how long leaving takes once the unit is solid, for a way out of
// the given length.
func (l *leaver) lasts(length float64) float64 {
	return mathx.Clamp(leaveLag*length/math.Max(l.pace, 1), leaveMin, leaveMax)
}

// wayOut is how much of its way a unit has covered after the share t of the
// time (0..1), and how fast that grows: it gets going, keeps its pace and falls
// in at the end.
func wayOut(t float64) (done, rate float64) {
	const top = 1 / (1 - leaveRamp)
	switch t = mathx.Clamp(t, 0, 1); {
	case t < leaveRamp:
		return top * t * t / (2 * leaveRamp), top * t / leaveRamp
	case t > 1-leaveRamp:
		d, r := wayOut(1 - t)
		return 1 - d, r
	}
	return top * (t - leaveRamp/2), top
}

// along is the point the given distance along line way, and the way it goes there.
func along(way []mathx.Vec3, dist float64) (at, dir mathx.Vec3) {
	for i := 0; i+1 < len(way); i++ {
		step := way[i+1].Sub(way[i])
		n := step.Len()
		if n < 1e-9 {
			continue
		}
		dir = step.Scale(1 / n)
		if dist <= n {
			return way[i].Add(dir.Scale(math.Max(dist, 0))), dir
		}
		dist -= n
	}
	return way[len(way)-1], dir
}

func lengthOf(way []mathx.Vec3) (n float64) {
	for i := 0; i+1 < len(way); i++ {
		n += way[i].Dist(way[i+1])
	}
	return n
}

// drawLeaving moves the units that are leaving a factory to where they are
// drawn, age seconds after they appeared (interpolateUnits). Each view's local
// position is still the real one.
func (a *App) drawLeaving(views []unitView, alpha float64) {
	keep := a.leavers[:0]
	for _, l := range a.leavers {
		i := findView(views, l.id)
		if i < 0 {
			keep = append(keep, l) // a moment out of sight
			continue
		}
		if a.leave(&views[i], &l, (float64(a.curr.Tick-l.born)+alpha)*a.tickTime(), alpha) {
			keep = append(keep, l)
		}
	}
	a.leavers = keep
}

// leave places v, age seconds after it appeared; it reports false once it has caught up with itself.
func (a *App) leave(v *unitView, l *leaver, age, alpha float64) bool {
	origin := a.bodyPos(l.body, alpha)
	now, site := v.ground.Sub(origin), a.liftLocal(l.body, l.pos)
	way := l.way(site, now)
	if v.info.Layer == protocol.LayerAir {
		for i := 1; i < len(way)-1; i++ {
			way[i] = a.lowered(l.body, way[i]) // as now is
		}
	}
	lasts := l.lasts(site.Dist(l.trail[0]))
	t := (age - formTime) / lasts
	if t >= 1 {
		return false
	}
	done, rate := wayOut(t)
	length := lengthOf(way)
	at, dir := along(way, done*length)
	if v.info.Layer == protocol.LayerLand || v.info.Layer == protocol.LayerNaval {
		at = a.onFloor(l, site, at)
	}
	up := at.Norm()
	fwd := dir.ProjectOnPlane(up)
	if fwd.LenSq() < 0.05 || v.info.Layer == protocol.LayerOrbital { // straight up
		fwd = l.fwd.ProjectOnPlane(up)
	}
	fwd = fwd.Norm()
	if own := v.xform.Z.ProjectOnPlane(up).Norm(); done > leaveTurn && own != (mathx.Vec3{}) {
		if mix := fwd.Lerp(own, (done-leaveTurn)/(1-leaveTurn)); mix.LenSq() > 1e-6 {
			fwd = mix.Norm()
		}
	}
	l.still = done*length < 1.6*l.reach
	drawn := makeView(v.state, v.info, origin.Add(at), at, fwd)
	v.center, v.local, v.xform, v.ground, v.up = drawn.center, drawn.local, drawn.xform, drawn.ground, drawn.up
	v.speed, v.turn, v.climb, v.backward = done*v.speed, done*v.turn, done*v.climb, v.backward && t > 0.5
	v.vel, v.inside = v.vel.Scale(done), true
	if t > 0 {
		v.speed += rate * length / lasts
		v.vel = v.vel.Add(dir.Scale(rate * length / lasts))
		v.climb += rate * length / lasts * dir.Dot(up)
	}
	if age < formTime {
		v.forming = math.Max(age/formTime, 0.01)
	}
	return true
}

// onFloor puts at, which is on its way out of l's factory at site, onto the
// factory's floor, its ramp or the ground.
func (a *App) onFloor(l *leaver, site, at mathx.Vec3) mathx.Vec3 {
	dir, up := at.Norm(), l.pos.Norm()
	r := at.Len()
	if g, ok := a.ground(l.body, dir); ok {
		r = g
	}
	out := at.Sub(site).ProjectOnPlane(up).Len() / math.Max(l.size, 1)
	if l.pad.foot == 0 || out >= l.pad.foot {
		return dir.Scale(r)
	}
	floor := site.Add(up.Scale(l.pad.at.Y*l.size)).Dot(up) / dir.Dot(up)
	return dir.Scale(floor + (r-floor)*smoothstep(l.pad.edge, l.pad.foot, out))
}

// making is what factory view v has on its pad: the frame to draw def's model
// in, and how much of it is there. ok is false for nothing.
func (a *App) making(v *unitView) (info protocol.DefInfo, frame affine, ok bool) {
	s := &v.state
	if !effects.on(effHolograms) || s.Making == "" || v.made <= 0 || s.Built < 1 || s.Ammo > 0 {
		return info, frame, false
	}
	for i := range a.leavers {
		if a.leavers[i].from == s.ID && a.leavers[i].still {
			return info, frame, false
		}
	}
	if _, busy := a.loadingOn(s.ID); busy {
		return info, frame, false
	}
	pad, known := buildPads[s.Def]
	info = a.catalog[s.Making]
	if !known || info.Radius <= 0 {
		return info, frame, false
	}
	return info, modelFrame(v.xform.apply(pad.at), v.up, v.xform.Z, info.Radius, 1), true
}

// holoTop is where on its pad the hologram in factory v ends just now, in
// world space: what the build beams work on.
func (a *App) holoTop(v *unitView) (mathx.Vec3, bool) {
	info, frame, ok := a.making(v)
	if !ok {
		return mathx.Vec3{}, false
	}
	if v.bare { // it is made on the rocket (liftoff.go)
		return v.xform.apply(mathx.V3(0, lookgen.RocketTop+0.8*lookgen.ShroudTall*v.made, 0)), true
	}
	m := modelOf(info.ID, info.Chassis)
	lo, hi := m.lo.Y, m.hi.Y
	if a.lookOn() {
		if u := a.look.unitOf(info.ID, info.Chassis); u != nil {
			lo, hi = u.bottom, u.top
		}
	}
	return frame.apply(mathx.V3(0, lo+(hi-lo)*v.made, 0)), true
}

// queueMaking adds every factory's hologram to the detailed look's batches.
func (r *lookRenderer) queueMaking(a *App, cam mathx.Vec3, screenH, alpha float64) {
	for i := range a.units {
		v := &a.units[i]
		if v.tiny {
			continue
		}
		if v.info.Holds > 0 {
			if l, ok := a.loadingOn(v.state.ID); ok {
				r.queueLoading(a, v, l, cam, screenH, alpha)
			}
		}
		info, frame, ok := a.making(v)
		if !ok || v.bare {
			continue
		}
		u := r.unitOf(info.ID, info.Chassis)
		if u == nil {
			continue
		}
		l := r.level(u, unitLOD(modelPx(info.Radius, v.center.Dist(cam), screenH, 45), r.q, false))
		cut := float32(holoRising + u.bottom + (u.top-u.bottom)*v.made)
		owner, seed := float32(2+int(v.state.Owner)%numOwners), float32(unitPhase(v.state.ID))
		st := r.stance(u, &unitView{xform: frame, state: protocol.UnitState{Built: 1}}, nil, 0, false)
		for g := range l.groups {
			lg := &l.groups[g]
			u.each(lg.g, frame, nil, st, func(f affine) {
				m := toMatrix(f)
				m.M3, m.M11, m.M15 = cut, seed, owner
				lg.mats = append(lg.mats, m)
			})
		}
	}
}

// holoRising marks a hologram that shows up to a height, for the unit shader
// (lookunits.go lists the other marks).
const holoRising = 300

var makingHolos holoBatch

// drawMaking is queueMaking for the classic look, whose units grow as they are
// built. Call it with the other see-through things.
func (a *App) drawMaking() {
	if a.lookOn() {
		return
	}
	makingHolos.reset()
	for i := range a.units {
		v := &a.units[i]
		if v.tiny || v.state.Making == "" {
			continue
		}
		if info, frame, ok := a.making(v); ok {
			frame.Y = frame.Y.Scale(math.Max(v.made, 0.02))
			makingHolos.add(modelOf(info.ID, info.Chassis), frame)
		}
	}
	makingHolos.flush(a.unitR)
}
