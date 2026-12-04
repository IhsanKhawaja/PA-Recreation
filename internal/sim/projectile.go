package sim

import (
	"cmp"
	"math"
	"slices"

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
//     It never steers after that.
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
	leadIterations = 2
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
	Age     int32 // ticks in flight

	Axis    mathx.Vec3 // unit normal of the great circle it flies along
	CosStep float64    // cos and sin of the angle it turns per tick about Axis
	SinStep float64
	RadStep float64 // change of |Pos| per tick
	Life    int32   // ticks of flight left before it expires
	ToAim   int32   // ticks of flight until it reaches its aim point (terrain stops it only after that)
	Layers  uint8   // bit 1<<Layer for each layer it can hit (its weapon's Targets)
	Cell    int32   // terrain cell under it (hint for the terrain check)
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
	u64(uint64(p.Layers)<<32 | uint64(uint32(p.Cell)))
	u64(uint64(uint32(p.ToAim)))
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

// muzzlePos is where u's weapon fires from when shooting at t: the def's
// Muzzle offsets applied in the frame of the aim direction (horizontal; toward
// t from the turret pivot for a Turreted weapon, the body facing otherwise).
func muzzlePos(u, t *Unit) mathx.Vec3 {
	m := u.Def.Weapon.Muzzle
	if m == (defs.Muzzle{}) {
		return u.Pos
	}
	up := u.Pos.Norm()
	body := u.bodyFacing(up)
	aim := body
	pivot := u.Pos.Add(body.Scale(m.Pivot))
	if u.Def.Turreted {
		if h := hitCenter(t).Sub(pivot).ProjectOnPlane(up); h.LenSq() > 1e-12 {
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
		aim = c.Add(v.Scale(ticks))
	}
	return aim
}

// fire shoots u's weapon at t: a projectile from the muzzle, or for hitscan
// weapons (ProjectileSpeed 0) an instant trace from the muzzle to t that
// damages the first enemy on the line.
func (w *World) fire(u, t *Unit) {
	wp := &u.Def.Weapon
	from := muzzlePos(u, t)
	mask := uint8(wp.TargetLayers)
	if wp.ProjectileSpeed <= 0 {
		// The grid built at the start of updateCombat is current: nothing
		// has moved yet this tick.
		if hit, _ := w.traceHit(u.Body, u.Owner, mask, from, hitCenter(t)); hit != nil {
			w.hit(hit, wp.Damage, u.Owner, u.ID)
		}
		return
	}
	aim := leadPoint(from, t, wp.ProjectileSpeed)
	w.nextProjID++
	p := Projectile{
		ID: w.nextProjID, Owner: u.Owner, Shooter: u.ID, Target: t.ID, Body: u.Body,
		Pos: from, Aim: aim, Speed: wp.ProjectileSpeed, Damage: wp.Damage,
		Layers: mask, Cell: u.Cell,
	}
	p.plan(wp.Range)
	w.Projectiles = append(w.Projectiles, p)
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
		axis, angle = d0.AnyPerp(), 0 // straight up or down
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
		a := angle / n
		p.CosStep, p.SinStep, p.RadStep = mathx.Cos(a), mathx.Sin(a), dr/n
	}
	p.ToAim = int32(math.Ceil(path / step))
	p.Life = int32(math.Ceil((math.Max(rng, path) + ProjectileMargin) / step))
	p.Life = min(p.Life, ProjectileLife)
}

// advance returns where p is one tick further along its path.
func (p *Projectile) advance() mathx.Vec3 {
	r := p.Pos.Len()
	d := p.Pos.Scale(1 / r)
	d = d.Scale(p.CosStep).Add(p.Axis.Cross(d).Scale(p.SinStep))
	d = d.ProjectOnPlane(p.Axis).Norm() // stay on the great circle despite rounding
	return d.Scale(r + p.RadStep)
}

// updateProjectiles moves every projectile one tick in ID order (C1, see the
// top of this file). The slice stays sorted by ID.
func (w *World) updateProjectiles() {
	if len(w.Projectiles) == 0 {
		return
	}
	w.buildCombatGrid() // units moved and spawned since updateCombat built it
	keep := w.Projectiles[:0]
	for _, p := range w.Projectiles {
		p.Age++
		b := w.Body(p.Body)
		if b == nil || b.Terrain == nil {
			continue
		}
		next := p.advance()
		if hit, _ := w.traceHit(p.Body, p.Owner, p.Layers, p.Pos, next); hit != nil {
			w.hit(hit, p.Damage, p.Owner, p.Shooter) // overkill on an already-dying unit is fine
			continue
		}
		if p.Age >= p.ToAim {
			dir := next.Norm()
			t := b.Terrain
			p.Cell = t.CellAtFrom(dir, p.Cell)
			ground := t.HeightAtFrom(dir, p.Cell)
			if t.Water[p.Cell] {
				ground = math.Max(ground, t.SeaLevel)
			}
			if next.Len() < ground {
				continue // a miss, into the ground (or the sea)
			}
		}
		p.Pos = next
		if p.Life--; p.Life <= 0 {
			continue // spent at max range
		}
		keep = append(keep, p)
	}
	clear(w.Projectiles[len(keep):])
	w.Projectiles = keep
}

// traceHit returns the first unit along the segment a→b (planet-local, on
// body) that a shot by owner can hit: alive, not owner's, on a layer in mask,
// with the segment passing through its hit sphere. s is where along the
// segment (0..1) it enters; ties go to the lower ID. It searches only the
// combat grid cells near the segment.
func (w *World) traceHit(body protocol.BodyID, owner protocol.PlayerID, mask uint8, a, b mathx.Vec3) (*Unit, float64) {
	g := &w.cgrid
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
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				kLo := gridKey(body, layer, x, y, z0)
				kHi := gridKey(body, layer, x, y, z1)
				j, _ := slices.BinarySearchFunc(g.entries, kLo, func(e combatEntry, k uint64) int { return cmp.Compare(e.key, k) })
				for ; j < len(g.entries) && g.entries[j].key <= kHi; j++ {
					t := g.entries[j].u
					if t.Health <= 0 || t.Owner == owner || t.Body != body {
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
