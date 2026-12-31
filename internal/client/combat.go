package client

import (
	"cmp"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Combat visuals, pure part (no raylib): projectile interpolation, health and
// build bars, and client-only death/impact effects. combatdraw.go draws them.

// ---------------------------------------------------------------- projectiles

// projectileClearance is how far above the visible ground a projectile is
// always drawn. Sim shots fly in straight lines between unit centers, so long
// shots dip a few units under the planet's curve; the client lifts them.
const projectileClearance = 2.0

// projectileView is one projectile as drawn this frame.
type projectileView struct {
	owner protocol.PlayerID
	body  protocol.BodyID
	local mathx.Vec3 // planet-local, lifted above the ground
	dir   mathx.Vec3 // unit travel direction; zero for a shot fired this tick
}

// groundFunc returns the visible ground radius (max(terrain, sea level)) of a
// body under the planet-local direction dir; ok is false for an unknown body.
type groundFunc func(body protocol.BodyID, dir mathx.Vec3) (r float64, ok bool)

// targetFunc returns the planet-local position (on body) of the unit a
// projectile is homing on, as drawn this frame; ok is false if it is gone or
// on another body.
type targetFunc func(id protocol.EntityID, body protocol.BodyID) (local mathx.Vec3, ok bool)

// interpolateProjectiles lerps each projectile in curr from its position in
// prev by ID (both slices are sorted by ID). A projectile only in curr was
// fired this tick: it comes from where its Step says, or without one is drawn
// where it is, pointed at its Target (via target, which may be nil) so it reads
// as a streak from its first frame;
// one only in prev has hit and is not drawn. Every position is lifted to at
// least projectileClearance above the ground.
func interpolateProjectiles(prev, curr []protocol.ProjectileState, alpha float64, ground groundFunc, target targetFunc, out []projectileView) []projectileView {
	j := 0
	for _, p := range curr {
		for j < len(prev) && prev[j].ID < p.ID {
			j++
		}
		v := projectileView{owner: p.Owner, body: p.Body, local: p.Pos}
		if j < len(prev) && prev[j].ID == p.ID && prev[j].Body == p.Body {
			v.local = prev[j].Pos.Lerp(p.Pos, alpha)
			if d := p.Pos.Sub(prev[j].Pos); d.LenSq() > 1e-12 {
				v.dir = d.Norm()
			}
		} else if p.Step != (mathx.Vec3{}) { // fired this tick
			v.local, v.dir = p.Pos.Sub(p.Step.Scale(1-alpha)), p.Step.Norm()
		} else if target != nil && p.Target != 0 {
			if t, ok := target(p.Target, p.Body); ok {
				if d := t.Sub(p.Pos); d.LenSq() > 1e-12 {
					v.dir = d.Norm()
				}
			}
		}
		if g, ok := ground(p.Body, v.local); ok {
			v.local = liftAbove(v.local, g+projectileClearance)
		}
		out = append(out, v)
	}
	return out
}

// liftAbove returns local moved out along its up vector so that it is at
// least minR from the body center.
func liftAbove(local mathx.Vec3, minR float64) mathx.Vec3 {
	r := local.Len()
	if r >= minR || r < 1e-9 {
		return local
	}
	return local.Scale(minR / r)
}

// Projectile shape: the radius-1 sphere mesh stretched along the travel
// direction into a streak whose head is the projectile's position.
const (
	projectileRadius  = 1.6 // cross-section radius
	projectileHalfLen = 6.0 // half the streak's length
)

// projectileTransform maps the unit sphere mesh to a streak with its tip at
// world position pos, trailing back from dir (a round blob centered on pos
// when dir is zero).
func projectileTransform(pos, dir mathx.Vec3) affine {
	if dir.LenSq() < 1e-12 {
		r := projectileRadius * 1.3
		return scaleAffine(r, r, r, pos)
	}
	f := dir.Norm()
	r := f.AnyPerp().Norm()
	u := f.Cross(r)
	return affine{
		X: r.Scale(projectileRadius), Y: u.Scale(projectileRadius), Z: f.Scale(projectileHalfLen),
		T: pos.Sub(f.Scale(projectileHalfLen)),
	}
}

// ---------------------------------------------------------------- bars

// barFraction is v/max clamped to 0..1; a non-positive max counts as full.
func barFraction(v, maxV float64) float64 {
	if maxV <= 0 {
		return 1
	}
	return mathx.Clamp(v/maxV, 0, 1)
}

// rgb is an 8-bit color, converted to rl.Color by the draw code.
type rgb struct{ R, G, B uint8 }

var (
	barRed    = rgb{230, 50, 40}
	barYellow = rgb{240, 210, 50}
	barGreen  = rgb{70, 220, 80}
	barBuild  = rgb{90, 170, 255}
)

// healthColor fades green (full) through yellow (half) to red (empty).
func healthColor(f float64) rgb {
	f = mathx.Clamp(f, 0, 1)
	if f >= 0.5 {
		return lerpRGB(barYellow, barGreen, (f-0.5)*2)
	}
	return lerpRGB(barRed, barYellow, f*2)
}

func lerpRGB(a, b rgb, t float64) rgb {
	l := func(x, y uint8) uint8 { return byteOf(float64(x) + (float64(y)-float64(x))*t) }
	return rgb{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B)}
}

// unitBars says which bars a unit shows. A structure (or unit) under
// construction always shows its build progress. The health bar follows the
// Settings > Gameplay mode (U1): healthBarsDamaged (default) shows it when
// the unit is selected or damaged, healthBarsAlways on every unit, and
// healthBarsSelected only on selected units. Health grows with build progress while
// building (sim/build.go), so a construction site counts as damaged only when
// its health is below what its progress gives it.
func unitBars(u protocol.UnitState, selected bool, mode string) (health, build bool) {
	build = u.Built < 1
	full := u.MaxHealth
	if build {
		full = u.MaxHealth * mathx.Clamp(u.Built, 0, 1)
	}
	damaged := u.MaxHealth > 0 && u.Health < full-0.5
	switch mode {
	case healthBarsAlways:
		return u.MaxHealth > 0, build
	case healthBarsSelected:
		return selected, build
	}
	return selected || damaged, build
}

// healthBarFraction is the health fraction shown in the bar.
func healthBarFraction(u protocol.UnitState) float64 { return barFraction(u.Health, u.MaxHealth) }

// Bar culling: bars of units seen edge-on near the planet's limb, or far from
// the camera, pile up into unreadable blobs, so they are hidden unless the
// unit is selected.
const (
	// barMinFacing is the smallest cosine between a unit's surface normal and
	// its direction to the camera that still shows bars (0.25 = ~75 degrees).
	barMinFacing = 0.25
	// barMaxDist is the camera-to-unit distance, in body radii, past which
	// bars are hidden. The default camera sees the near side between 2.2 and
	// 3.0 radii away, so this only kicks in when zoomed out.
	barMaxDist = 3.6
)

// barsCulled reports whether a unit's bars are hidden. normal is its unit
// surface normal, toCam the vector from it to the camera, bodyRadius its
// body's radius.
func barsCulled(normal, toCam mathx.Vec3, bodyRadius float64, selected bool) bool {
	if selected {
		return false
	}
	d := toCam.Len()
	if d < 1e-9 {
		return false
	}
	return normal.Dot(toCam)/d < barMinFacing || d > barMaxDist*bodyRadius
}

// barWidth is the on-screen width of a unit's bars for a projected radius in
// pixels, clamped so far-away units stay readable and close ones not huge.
func barWidth(projRadius float64) float64 { return mathx.Clamp(2.2*projRadius, 16, 48) }

// ---------------------------------------------------------------- effects

// effect is a short client-only flash: a unit dying or a projectile hitting.
type effect struct {
	body  protocol.BodyID
	local mathx.Vec3 // planet-local center
	size  float64    // final radius
	life  float64    // seconds
	age   float64    // seconds
	death bool       // unit death (bigger, orange) vs projectile impact
}

// maxEffects bounds the effect list so a huge battle can't stall drawing.
const maxEffects = 256

// Effect sizes and lifetimes.
const (
	deathLife  = 0.6
	impactLife = 0.25
	impactSize = 2.5
)

// vanished calls fn for every element of prev whose ID is not in curr. Both
// slices are sorted by ID.
func vanished[T any, K cmp.Ordered](prev, curr []T, id func(*T) K, fn func(T)) {
	j := 0
	for i := range prev {
		k := id(&prev[i])
		for j < len(curr) && id(&curr[j]) < k {
			j++
		}
		if j < len(curr) && id(&curr[j]) == k {
			continue
		}
		fn(prev[i])
	}
}

// doorways are the few of now that others can disappear into: what something else is
// upgraded to, open teleporters and transports. leftWhole and upgradedOver need no
// more, and when a thousand die at once they are asked a thousand times.
func doorways(now []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []protocol.UnitState {
	out := []protocol.UnitState{}
	var def protocol.DefID
	door := false
	for i := range now {
		u := &now[i]
		if i == 0 || u.Def != def {
			def = u.Def
			d := catalog[def]
			door = d.Upgrades != "" || d.Carries > 0
		}
		if door || u.Open {
			out = append(out, *u)
		}
	}
	return out
}

// doorways is that for the units of snapshot s, worked out once.
func (a *App) doorways(s *protocol.Snapshot) []protocol.UnitState {
	if d := &a.doors; d.list == nil || d.of != unitsKey(s.Units) || d.tick != s.Tick {
		d.of, d.tick, d.list = unitsKey(s.Units), s.Tick, doorways(s.Units, a.catalog)
	}
	return a.doors.list
}

// doorList is App.doorways' answer, and to which question.
type doorList struct {
	of   *protocol.UnitState
	tick uint64
	list []protocol.UnitState
}

// unitsKey tells one snapshot's units from another's.
func unitsKey(units []protocol.UnitState) *protocol.UnitState {
	if len(units) == 0 {
		return nil
	}
	return &units[0]
}

// spawnEffects appends a death flash for every unit and an impact flash for
// every projectile that is in prev but not in curr. radius returns a unit's
// drawn radius (from the catalog); ground lifts impacts like projectiles.
func spawnEffects(prev, curr protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo, ground groundFunc, fx []effect) []effect {
	return spawnEffectsSeen(prev, curr, catalog, ground, nil, nil, nil, fx)
}

// upgradedOver reports whether u vanished because something it can be upgraded to
// was finished on top of it: no explosion then.
func upgradedOver(u *protocol.UnitState, now []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	for i := range now {
		if n := &now[i]; n.Built >= 1 && n.Owner == u.Owner && n.Body == u.Body && catalog[n.Def].Upgrades == u.Def && n.Pos.Dist(u.Pos) < 2 {
			return true
		}
	}
	return false
}

// leftWhole reports whether u, gone from now, went in one piece: an upgrade took
// its place, or somebody else's ship came out over a planet where nobody looks, or their unit
// went through their teleporter or aboard their transport, where it is out of sight (one's own stay in the
// snapshot).
func leftWhole(u *protocol.UnitState, now []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	return travels(u) || upgradedOver(u, now, catalog) || wentThrough(u, now, catalog) || liftedOff(u, now, catalog)
}

// spawnEffectsSeen is spawnEffects under fog of war (G7): a unit or
// projectile that vanished where hidden(body, pos, owner) is true may just
// have left sight, so it gets no flash. nil hidden = nothing is hidden.
// unitAt and shotAt say where things are drawn (lowair.go); nil = where they are.
func spawnEffectsSeen(prev, curr protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo, ground groundFunc,
	hidden func(protocol.BodyID, mathx.Vec3, protocol.PlayerID) bool,
	unitAt func(*protocol.UnitState) mathx.Vec3, shotAt func(*protocol.ProjectileState) mathx.Vec3, fx []effect) []effect {
	if unitAt == nil {
		unitAt = func(u *protocol.UnitState) mathx.Vec3 { return u.Pos }
	}
	if shotAt == nil {
		shotAt = func(p *protocol.ProjectileState) mathx.Vec3 { return p.Pos }
	}
	var doors []protocol.UnitState
	vanished(prev.Units, curr.Units, func(u *protocol.UnitState) protocol.EntityID { return u.ID }, func(u protocol.UnitState) {
		if doors == nil {
			doors = doorways(curr.Units, catalog)
		}
		if hidden != nil && hidden(u.Body, u.Pos, u.Owner) || leftWhole(&u, doors, catalog) {
			return
		}
		r, blast := radiusOf(catalog, u.Def), catalog[u.Def].BlastRadius
		at, up := unitAt(&u), u.Pos.Norm()
		fx = append(fx, effect{body: u.Body, local: at.Add(up.Scale(r)), size: r * 2, life: deathLife, death: true})
		if blast > 0 {
			fx = append(fx, effect{body: u.Body, local: at, size: blast * 0.6, life: 2 * deathLife, death: true})
		}
	})
	vanished(prev.Projectiles, curr.Projectiles, func(p *protocol.ProjectileState) protocol.ProjectileID { return p.ID }, func(p protocol.ProjectileState) {
		nuke := isNuke(&p, catalog)
		if hidden != nil && hidden(p.Body, p.Pos, p.Owner) && !nuke {
			return
		}
		local := shotAt(&p)
		if g, ok := ground(p.Body, local); ok {
			local = liftAbove(local, g+projectileClearance)
		}
		fx = append(fx, effect{body: p.Body, local: local, size: max(impactSize, 0.8*p.Splash), life: impactLife})
		if g, ok := ground(p.Body, p.Pos); nuke && ok && p.Pos.Len()-g < nukeLow {
			fx = append(fx, effect{body: p.Body, local: local, size: p.Splash, life: 5 * deathLife, death: true})
		}
	})
	if over := len(fx) - maxEffects; over > 0 {
		fx = append(fx[:0], fx[over:]...) // keep the newest
	}
	return fx
}

// ageEffects advances every effect by dt seconds and drops finished ones, in place.
func ageEffects(fx []effect, dt float64) []effect {
	out := fx[:0]
	for _, e := range fx {
		e.age += dt
		if e.age < e.life {
			out = append(out, e)
		}
	}
	return out
}

// t is the effect's progress 0..1.
func (e effect) t() float64 { return mathx.Clamp(e.age/e.life, 0, 1) }

// radiusNow is the effect's radius this frame: it grows quickly, then holds.
func (e effect) radiusNow() float64 { return e.size * (0.3 + 0.7*math.Sqrt(e.t())) }

// alphaNow is the effect's opacity 0..1 this frame: it fades out.
func (e effect) alphaNow() float64 { return 1 - e.t() }
