package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Shots (C1): straight-line projectiles that hit the first enemy in their
// path, fired from the weapon's muzzle. Target selection stays in combat.go;
// this file only turns "u fires at t" into damage.
//
//   - A shot starts at the muzzle (defs.Muzzle, muzzlePos) and is aimed once,
//     when fired, at where the target will be if it keeps its velocity (lead).
//     It never steers after that, but for a missile at an aircraft (Weapon.Homing):
//     that one turns after its target every tick (homing.go).
//   - It flies along the surface: a great-circle arc from the muzzle toward
//     the aim point, its height above the center changing linearly with
//     distance, so a long shot doesn't dip into the planet the way a straight
//     chord does (a 150-unit chord sags ~5.6 units on a 500-radius planet).
//   - Each tick it tests the stretch it just flew against the hit spheres of
//     units on the layers its weapon targets (combat grid, no all-pairs). The
//     first non-friendly unit along it takes the damage, intended target or
//     not. Friendly units and structures are passed through: no friendly fire.
//   - Terrain stops it only once it has passed its aim point: a miss whose
//     end point for the tick is under the ground (or the sea over water) is
//     spent there instead of flying on through the hill. Before the aim point
//     terrain does not block (no line-of-fire check): ordinary slopes would
//     eat most shots, and units don't yet know to move for a clear shot.
//   - A weapon with Arc lobs its shots over what stands in between, and one
//     with Splash hurts everything around the point where a shot lands, on a
//     unit or on the ground (R2b, splash).
//   - Otherwise it expires after max(weapon range, distance to the aim point)
//     + ProjectileMargin of flight.
//
// Hitscan weapons (ProjectileSpeed 0) trace the same straight line from the
// muzzle to the target at once and hit the first enemy on it.

const (
	// ProjectileMargin is how much further than its weapon's range (or its
	// aim point, if that is further) a shot flies before it expires.
	ProjectileMargin = 30.0

	// ProjectileLife is a safety cap on any shot's flight, in ticks.
	ProjectileLife = 10 * TickRate

	// HitLift places a unit's hit sphere (radius Def.Radius): its center is
	// HitLift × Radius above the unit's origin (the ground point for surface
	// units), roughly the middle of the models.
	HitLift = 0.7

	// leadIterations refines the lead: aim at where the target will be after
	// the flight time to the previous aim point.
	leadIterations = 5
)

// Projectile is a shot in flight (C1). It flies a fixed path set when it was
// fired: each tick its direction from the body center turns about Axis (by
// the angle whose cosine and sine are CosStep and SinStep) and its distance
// from the center changes by RadStep.
type Projectile struct {
	ID      protocol.ProjectileID
	Owner   protocol.PlayerID
	Shooter protocol.EntityID
	Target  protocol.EntityID // the unit it was fired at (it may hit another, or nothing)
	Body    protocol.BodyID
	Pos     mathx.Vec3 // planet-local
	Aim     mathx.Vec3 // planet-local point it was aimed at (the target's hit center, led)
	Speed   float64    // world units per second
	Damage  float64
	Age     int32          // ticks in flight
	From    *defs.Def      // what fired it: its weapon's splash, and what the client draws
	Special bool           // From's special weapon fired it (R3), not its main one
	Second  bool           // or its second one (second.go)
	Cargo   protocol.DefID // the unit it becomes where it lands (throw.go)

	Axis    mathx.Vec3 // unit normal of the great circle it flies along
	CosStep float64    // cos and sin of the angle it turns per tick about Axis
	SinStep float64
	RadStep float64    // change of |Pos| per tick
	Arc     float64    // how high it climbs above the straight path, midway to its aim point (Weapon.Arc)
	Flight  float64    // ticks of flight to the aim point, not rounded
	Life    int32      // ticks of flight left before it expires
	ToAim   int32      // ticks of flight until it reaches its aim point (terrain stops it only after that)
	Layers  uint8      // bit 1<<Layer for each layer it can hit (its weapon's Targets)
	Cell    int32      // terrain cell under it (hint for the terrain check)
	step    mathx.Vec3 // how far it flew in the last tick, for the snapshot
	Doom    int32      // ticks until an interceptor reaches it (nuke.go); 0 = none on its way

	// A missile for another body (across.go).
	To    protocol.BodyID // where it is going; 0 = it stays on Body
	Left  protocol.BodyID // and from where
	Leg   uint8           // legRise, legSpace, legFall
	Dest  mathx.Vec3      // the spot, planet-local on To
	Drift mathx.Vec3      // the motion it takes along from where it was launched, as units in transit do

	Dir mathx.Vec3 // which way a missile that steers is flying (homing.go); zero = it flies the path above
}

func (p *Projectile) hashInto(u64 func(uint64), f64 func(float64), vec func(mathx.Vec3)) {
	u64(uint64(p.ID)<<32 | uint64(p.Owner)<<16 | uint64(p.Body))
	u64(uint64(p.Shooter)<<32 | uint64(p.Target))
	vec(p.Pos)
	vec(p.Aim)
	f64(p.Speed)
	f64(p.Damage)
	u64(uint64(uint32(p.Age))<<32 | uint64(uint32(p.Life)))
	vec(p.Axis)
	f64(p.CosStep)
	f64(p.SinStep)
	f64(p.RadStep)
	f64(p.Arc)
	f64(p.Flight)
	u64(uint64(p.Layers)<<32 | uint64(uint32(p.Cell)))
	u64(uint64(uint32(p.ToAim)))
	if p.Special {
		u64(1)
	}
	if p.Second {
		u64(2)
	}
	for _, c := range []byte(p.Cargo) {
		u64(uint64(c))
	}
	u64(uint64(uint32(p.Doom)))
	if p.To != 0 {
		u64(uint64(p.Left)<<32 | uint64(p.To)<<8 | uint64(p.Leg))
		vec(p.Dest)
		vec(p.Drift)
	}
	if p.homes() {
		vec(p.Dir)
	}
}

// weapon is what fired p.
func (p *Projectile) weapon() *defs.Weapon {
	if p.Special {
		return &p.From.Special
	}
	if p.Second {
		return &p.From.Second
	}
	return &p.From.Weapon
}

// layerMask is the bit set of layers.
func layerMask(layers []protocol.Layer) uint8 {
	var m uint8
	for _, l := range layers {
		m |= 1 << l
	}
	return m
}

// hitCenter is the center of u's hit sphere (radius Def.Radius).
func hitCenter(u *Unit) mathx.Vec3 {
	return u.Pos.Add(u.Pos.Norm().Scale(float64(HitLift * u.Def.Radius)))
}

// sampleVelocities records how far each unit moved during the last tick
// (combat.vel, what shots lead by). It runs at the start of updateCombat, in
// ID order. Units in transit and units that just appeared or changed body
// have no velocity; it is capped at twice the unit's top speed plus climb
// rate, so a teleport (landing, spawning) is never led.
func (w *World) sampleVelocities() {
	for _, u := range w.Units {
		c := &u.combat
		if u.Body == 0 || u.Def.Speed <= 0 || c.lastPos == (mathx.Vec3{}) {
			c.vel = mathx.Vec3{}
		} else {
			c.vel = u.Pos.Sub(c.lastPos)
			if lim := float64(2 * float64((u.Def.Speed+ClimbRate)*TickDT)); c.vel.LenSq() > float64(lim*lim) {
				c.vel = mathx.Vec3{}
			}
		}
		if u.Body == 0 {
			c.lastPos = mathx.Vec3{}
		} else {
			c.lastPos = u.Pos
		}
	}
}

// muzzlePos is where u's weapon wp fires from when shooting at the point at: its
// Muzzle offsets applied in the frame of the aim direction (horizontal; toward
// at from the turret pivot for a Turreted weapon, the body facing otherwise).
func muzzlePos(u *Unit, wp *defs.Weapon, at mathx.Vec3) mathx.Vec3 {
	m := wp.Muzzle
	if m == (defs.Muzzle{}) {
		return u.Pos
	}
	up := u.Pos.Norm()
	body := u.bodyFacing(up)
	aim := body
	pivot := u.Pos.Add(body.Scale(m.Pivot))
	if m.Aft && at.Sub(u.Pos).Dot(body) < 0 {
		pivot = u.Pos.Sub(body.Scale(m.Pivot))
	}
	if u.Def.Turreted {
		if h := at.Sub(pivot).ProjectOnPlane(up); h.LenSq() > 1e-12 {
			aim = h.Norm()
		}
	}
	right := up.Cross(aim)
	return pivot.Add(up.Scale(m.Height)).Add(aim.Scale(m.Forward)).Add(right.Scale(m.Side))
}

// leadPoint is where a shot from muzzle at speed (units/s) should aim to meet
// t if t keeps its velocity: its hit center moved on by its velocity times
// the flight time.
func leadPoint(muzzle mathx.Vec3, t *Unit, speed float64) mathx.Vec3 {
	c := hitCenter(t)
	v := t.combat.vel
	if v == (mathx.Vec3{}) {
		return c
	}
	step := float64(speed * TickDT)
	aim := c
	for range leadIterations {
		ticks := aim.Sub(muzzle).Len() / step
		aim = c.Add(v.Scale(ticks)).Norm().Scale(c.Len()) // it keeps its height, it doesn't leave on the tangent
	}
	return aim
}

// fire shoots u's weapon at t: a projectile from the muzzle, or for hitscan
// weapons (ProjectileSpeed 0) an instant trace from the muzzle to t that
// damages the first enemy on the line.
func (w *World) fire(u, t *Unit) { w.shoot(u, &u.Def.Weapon, t, hitCenter(t)) }

// shoot fires wp, one of the weapons of u's def, at unit t, or at
// the point at when t is nil (a special shot at the ground). A Stomp goes off
// under u itself.
func (w *World) shoot(u *Unit, wp *defs.Weapon, t *Unit, at mathx.Vec3) {
	special := wp == &u.Def.Special
	from := muzzlePos(u, wp, at)
	mask := uint8(wp.TargetLayers)
	if wp.Torpedo {
		mask |= torpedoMask
	}
	target := protocol.EntityID(0)
	if wp.Stomp { // straight down: it hits nothing on the way, and its splash does the rest
		at, t, mask = u.Pos, nil, 0
		if wp.SelfDestruct {
			target = u.combat.target    // so that no more go off than it takes (doomed)
			u.Health = -u.Def.MaxHealth // dies at the end of this Step, in too many pieces for a wreck
		}
	}
	if wp.ProjectileSpeed <= 0 {
		// The grid built at the start of updateCombat is current: nothing
		// has moved yet this tick.
		if hit, s := w.traceHit(u.Body, u.Owner, mask, from, at); hit != nil {
			w.hit(hit, wp.Damage, u.Owner, u.ID)
			w.splash(wp, u.Body, from.Lerp(at, s), hit, u.Owner, u.Owner, u.ID)
		}
		return
	}
	if special && u.Def.Magazine > 0 { // a missile: it goes where it was sent, over everything
		at, t, mask = w.groundAt(u.Body, at), nil, 0
		u.spend()
	}
	if d := defs.Get(wp.Throws); d != nil && d.Layer == protocol.LayerAir { // a drone: it takes off and finds its own way
		w.thrown = append(w.thrown, thrown{def: d.ID, owner: u.Owner, body: u.Body, dir: u.Pos.Norm(), at: t})
		return
	}
	if wp.Throws != "" { // a unit: over everything, and down on the ground
		at, target, mask = w.groundAt(u.Body, hitCenter(t)), t.ID, 0
		if t = nil; wp.Scatter > 0 {
			at = scatter(at, wp.Scatter, w.nextProjID+1)
		}
		at = w.groundAt(u.Body, at)
	}
	aim := at
	if t != nil {
		aim, target = leadPoint(from, t, wp.ProjectileSpeed), t.ID
	}
	if b := w.Body(u.Body); wp.Torpedo && b != nil && b.Terrain != nil { // along the water all the way
		from, aim = from.Norm().Scale(b.Terrain.SeaLevel), aim.Norm().Scale(b.Terrain.SeaLevel)
	}
	w.nextProjID++
	if wp.Scatter > 0 && wp.Throws == "" {
		aim = scatter(aim, wp.Scatter, w.nextProjID)
	}
	p := Projectile{
		ID: w.nextProjID, Owner: u.Owner, Shooter: u.ID, Target: target, Body: u.Body,
		Pos: from, Aim: aim, Speed: wp.ProjectileSpeed, Damage: wp.Damage,
		Layers: mask, Cell: u.Cell, From: u.Def, Special: special, Second: wp == &u.Def.Second, Cargo: wp.Throws,
	}
	p.plan(wp.Range)
	p.Arc = float64(wp.Arc * aim.Sub(from).Len())
	if t != nil {
		p.seek(wp, t)
	}
	w.Projectiles = append(w.Projectiles, p)
}

// doomed reports whether owner's self-destructs that went off just now, for t or
// for somebody next to it, are enough to destroy t: their damage lands a moment later.
func (w *World) doomed(t *Unit, owner protocol.PlayerID) bool {
	sum := 0.0
	for i := range w.Projectiles {
		if p := &w.Projectiles[i]; p.Body == t.Body && p.Owner == owner && p.From != nil && p.From.Weapon.SelfDestruct {
			sum += splashAt(&p.From.Weapon, hitCenter(t).Sub(p.Aim).Len()-t.Def.Radius)
		}
	}
	return sum >= t.Health
}

// plan sets p's flight path from p.Pos toward p.Aim: the great circle through
// both directions, with the distance from the body center changing linearly
// along it, flown at p.Speed; and its life, max(rng, path length to the aim)
// + ProjectileMargin.
func (p *Projectile) plan(rng float64) {
	r0, r1 := p.Pos.Len(), p.Aim.Len()
	d0, d1 := p.Pos.Norm(), p.Aim.Norm()
	axis := d0.Cross(d1)
	sinA := axis.Len()
	angle := mathx.Atan2(sinA, d0.Dot(d1))
	if sinA < 1e-12 {
		axis = d0.AnyPerp().Norm() // straight up or down, or to the far side of the planet
	} else {
		axis = axis.Scale(1 / sinA)
	}
	arc := float64(angle * float64(0.5*(r0+r1)))
	dr := r1 - r0
	path := math.Sqrt(float64(arc*arc) + float64(dr*dr))
	step := float64(p.Speed * TickDT)
	p.Axis, p.CosStep, p.SinStep, p.RadStep = axis, 1, 0, 0
	if path > 1e-9 {
		n := path / step // ticks to the aim point
		p.Flight = n
		a := angle / n
		p.CosStep, p.SinStep, p.RadStep = mathx.Cos(a), mathx.Sin(a), dr/n
	}
	p.ToAim = int32(math.Ceil(path / step))
	p.Life = int32(math.Ceil((math.Max(rng, path) + ProjectileMargin) / step))
	p.Life = min(p.Life, max(ProjectileLife, p.ToAim+1))
}

// scatter moves an aim point up to r sideways (R2b), evenly spread over the
// circle. The offset is a hash of the shot's ID, so it draws nothing from the
// World's random numbers.
func scatter(aim mathx.Vec3, r float64, id protocol.ProjectileID) mathx.Vec3 {
	h := splitmix64(uint64(id))
	a := float64(2 * math.Pi * (float64(h>>32) / (1 << 32)))
	d := float64(r * math.Sqrt(float64(h&0xFFFFFFFF)/(1<<32)))
	up := aim.Norm()
	e1 := up.AnyPerp().Norm()
	e2 := up.Cross(e1)
	return aim.Add(e1.Scale(float64(d * mathx.Cos(a)))).Add(e2.Scale(float64(d * mathx.Sin(a))))
}

// climb is how much p's height above its straight path changes during its
// Age-th tick: a parabola that peaks Arc high midway to the aim point, is back
// on the path there, and keeps falling after it.
func (p *Projectile) climb() float64 {
	if p.Arc == 0 || p.Flight <= 0 {
		return 0
	}
	s1 := float64(p.Age) / p.Flight
	s0 := float64(p.Age-1) / p.Flight
	return float64(float64(4*p.Arc) * ((s1 - s0) - (float64(s1*s1) - float64(s0*s0))))
}

// advance returns where p is one tick further along its path (Age already
// counts that tick).
func (p *Projectile) advance() mathx.Vec3 {
	r := p.Pos.Len()
	d := p.Pos.Scale(1 / r)
	d = d.Scale(p.CosStep).Add(p.Axis.Cross(d).Scale(p.SinStep))
	d = d.ProjectOnPlane(p.Axis).Norm() // stay on the great circle despite rounding
	return d.Scale(r + p.RadStep + p.climb())
}

// updateProjectiles moves every projectile one tick in ID order (C1, see the
// top of this file). The slice stays sorted by ID.
func (w *World) updateProjectiles() {
	if len(w.Projectiles) == 0 && len(w.waves) == 0 && len(w.fallouts) == 0 {
		return
	}
	w.buildCombatGrid() // units moved and spawned since updateCombat built it
	w.updateWaves()     // shockwave.go; those that start now move from the next tick on
	w.updateFallouts()  // fallout.go
	w.updateIntercepts()
	keep := w.Projectiles[:0]
	for _, p := range w.Projectiles {
		p.Age++
		if p.Doom > 0 {
			if p.Doom--; p.Doom == 0 {
				continue // shot down, without going off
			}
		}
		if p.Leg == legSpace || p.Leg == legRise && p.Age >= p.ToAim {
			w.fly(&p)
			keep = append(keep, p)
			continue
		}
		b := w.Body(p.Body)
		if b == nil || b.Terrain == nil {
			continue
		}
		next := mathx.Vec3{}
		if p.homes() {
			next = w.guide(&p)
		} else {
			next = p.advance()
		}
		if hit, s := w.traceHit(p.Body, p.Owner, p.Layers, p.Pos, next); hit != nil {
			w.hit(hit, p.Damage, p.Owner, p.Shooter) // overkill on an already-dying unit is fine
			w.burst(&p, p.Pos.Lerp(next, s), hit)
			continue
		}
		if p.From != nil && p.weapon().Fuse > 0 {
			if at, off := w.fused(&p, next); off {
				w.burst(&p, at, nil)
				continue
			}
		}
		if t := b.Terrain; p.Layers&torpedoMask != 0 { // it runs aground
			wet := t.Water[p.Cell] // not yet when it was let go on the shore
			if p.Cell = t.CellAtFrom(next.Norm(), p.Cell); wet && !t.Water[p.Cell] {
				w.burst(&p, next, nil)
				continue
			}
		}
		if p.Age >= p.ToAim {
			if p.Layers == 0 || p.Special && p.Target == 0 { // aimed at the ground: it goes off there, even where the land falls away behind
				w.burst(&p, p.Aim, nil)
				continue
			}
			dir := next.Norm()
			t := b.Terrain
			p.Cell = t.CellAtFrom(dir, p.Cell)
			ground := t.HeightAtFrom(dir, p.Cell)
			if t.Water[p.Cell] {
				ground = math.Max(ground, t.SeaLevel)
			}
			if next.Len() < ground {
				w.burst(&p, dir.Scale(ground), nil)
				continue // a miss, into the ground (or the sea)
			}
		}
		p.step, p.Pos = next.Sub(p.Pos), next
		if p.Life--; p.Life <= 0 {
			continue // spent at max range
		}
		keep = append(keep, p)
	}
	clear(w.Projectiles[len(keep):])
	w.Projectiles = keep
}

// burst is p landing at the planet-local point at: its splash, if its weapon
// has any. direct is the unit it hit, or nil for the ground.
func (w *World) burst(p *Projectile, at mathx.Vec3, direct *Unit) {
	if p.Cargo != "" {
		w.thrown = append(w.thrown, thrown{def: p.Cargo, owner: p.Owner, body: p.Body, dir: at.Norm()})
		return
	}
	if p.From != nil {
		if wp := p.weapon(); p.nuke() {
			w.explode(shockwave{from: p.From, body: p.Body, at: at, damage: wp.Splash, reach: wp.SplashRadius, layers: wp.TargetLayers, owner: p.Owner, shooter: p.Shooter}, true)
		} else {
			w.splash(wp, p.Body, at, direct, p.Owner, p.Owner, p.Shooter)
		}
	}
}

// splash (R2b) hurts every unit around at that isn't spare's (0 spares nobody),
// on by's behalf, on the layers wp targets,
// except direct, which took the hit itself: wp.Splash within SplashFull of its
// hit sphere, falling off linearly to nothing at SplashRadius. Big explosions
// send out a wave instead (shockwave.go).
func (w *World) splash(wp *defs.Weapon, body protocol.BodyID, at mathx.Vec3, direct *Unit, spare, by protocol.PlayerID, shooter protocol.EntityID) {
	if wp.Splash <= 0 {
		return
	}
	skip := sides(0)
	if spare != 0 {
		skip = w.cgrid.friends[spare]
	}
	w.around(body, at, wp.SplashRadius, wp.TargetLayers, skip, func(t *Unit) {
		if t.Def.Sub && !wp.Torpedo && !wp.Deep || t == direct || spare != 0 && w.allied(t.Owner, spare) {
			return
		}
		if dmg := splashAt(wp, hitCenter(t).Sub(at).Len()-t.Def.Radius); dmg > 0 {
			w.hit(t, dmg, by, shooter)
		}
	})
}

// around calls fn for every living unit on layers whose hit sphere may be within
// r of at, and for some that are farther away. It leaves out the sides in skip. Like traceHit it searches only the
// combat grid cells nearby, so its cost depends on how many units stand there and
// not on the size of the armies.
func (w *World) around(body protocol.BodyID, at mathx.Vec3, r float64, layers protocol.LayerMask, skip sides, fn func(*Unit)) {
	g := &w.cgrid
	for layer := protocol.LayerLand; layer <= protocol.LayerOrbital; layer++ {
		if !layers.Has(layer) {
			continue
		}
		up := 0.0
		if layer == protocol.LayerAir || layer == protocol.LayerOrbital {
			up = g.maxAlt
		}
		pad := r + float64((2+HitLift)*g.maxRadius) + up
		x0, y0, z0 := combatCellOf(at.Sub(mathx.V3(pad, pad, pad)))
		x1, y1, z1 := combatCellOf(at.Add(mathx.V3(pad, pad, pad)))
		j := 0
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				lo, hi := gridKey(body, layer, x, y, z0), gridKey(body, layer, x, y, z1)
				for j = g.seek(j, lo); j < len(g.runs) && g.runs[j].key <= hi; j++ {
					run := &g.runs[j]
					if run.sides&^skip == 0 || run.beyond(at, pad) {
						continue
					}
					for i := run.from; i < run.to; i++ {
						e := &g.entries[i]
						reach := r + float64((1+HitLift)*e.r) + up + gridSlack
						if e.side&skip != 0 || at.Sub(e.pos).LenSq() > float64(reach*reach) {
							continue
						}
						if t := e.u; t.Health > 0 && t.Body == body {
							fn(t)
						}
					}
				}
			}
		}
	}
}

// splashAt is wp's splash damage d away from the point of impact.
func splashAt(wp *defs.Weapon, d float64) float64 {
	switch {
	case d >= wp.SplashRadius:
		return 0
	case d <= wp.SplashFull:
		return wp.Splash
	}
	return float64(wp.Splash * ((wp.SplashRadius - d) / (wp.SplashRadius - wp.SplashFull)))
}

// torpedoMask is set in a torpedo's layer mask (LayerNone's bit, which no unit is on).
const torpedoMask uint8 = 1 << protocol.LayerNone

// traceHit returns the first unit along the segment a→b (planet-local, on
// body) that a shot by owner can hit: alive, not owner's, on a layer in mask,
// with the segment passing through its hit sphere. s is where along the
// segment (0..1) it enters; ties go to the lower ID. It searches only the
// combat grid cells near the segment.
func (w *World) traceHit(body protocol.BodyID, owner protocol.PlayerID, mask uint8, a, b mathx.Vec3) (*Unit, float64) {
	g := &w.cgrid
	friends := g.friends[owner]
	lo := mathx.V3(math.Min(a.X, b.X), math.Min(a.Y, b.Y), math.Min(a.Z, b.Z))
	hi := mathx.V3(math.Max(a.X, b.X), math.Max(a.Y, b.Y), math.Max(a.Z, b.Z))
	d := b.Sub(a)
	dd := d.LenSq()
	var best *Unit
	bestS := 0.0
	for layer := protocol.LayerLand; layer <= protocol.LayerOrbital; layer++ {
		if mask&(1<<layer) == 0 {
			continue
		}
		// A unit's grid cell holds its rangePos: its hit center is within
		// (1+HitLift)·Radius of it, plus Alt for air and orbital.
		pad := float64((1 + HitLift) * g.maxRadius)
		if layer == protocol.LayerAir || layer == protocol.LayerOrbital {
			pad += g.maxAlt
		}
		x0, y0, z0 := combatCellOf(lo.Sub(mathx.V3(pad, pad, pad)))
		x1, y1, z1 := combatCellOf(hi.Add(mathx.V3(pad, pad, pad)))
		j := 0
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				kLo := gridKey(body, layer, x, y, z0)
				kHi := gridKey(body, layer, x, y, z1)
				for j = g.seek(j, kLo); j < len(g.runs) && g.runs[j].key <= kHi; j++ {
					run := &g.runs[j]
					if run.sides&^friends == 0 {
						continue
					}
					for i := run.from; i < run.to; i++ {
						e := &g.entries[i]
						if e.side&friends != 0 {
							continue
						}
						t := e.u
						if t.Health <= 0 || w.allied(t.Owner, owner) || t.Body != body || t.Def.Hidden && !w.findsMine(owner, t) || t.Def.Sub && mask&torpedoMask == 0 {
							continue
						}
						s, ok := segmentSphere(a, d, dd, hitCenter(t), t.Def.Radius)
						if ok && (best == nil || s < bestS || s == bestS && t.ID < best.ID) {
							best, bestS = t, s
						}
					}
				}
			}
		}
	}
	return best, bestS
}

// segmentSphere reports whether the segment a + s·d (s in 0..1, dd = |d|²)
// meets the sphere (c, r), and the first such s (0 if a is inside).
func segmentSphere(a, d mathx.Vec3, dd float64, c mathx.Vec3, r float64) (float64, bool) {
	f := a.Sub(c)
	cc := f.LenSq() - float64(r*r)
	if cc <= 0 {
		return 0, true
	}
	if dd == 0 {
		return 0, false
	}
	bb := f.Dot(d)
	if bb >= 0 {
		return 0, false // moving away from the center
	}
	disc := float64(bb*bb) - float64(dd*cc)
	if disc < 0 {
		return 0, false
	}
	s := (-bb - math.Sqrt(disc)) / dd
	return s, s <= 1
}
