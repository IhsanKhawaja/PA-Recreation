package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Combat tuning (Phase 2).
const (
	// ScanInterval is how often (in ticks) a unit without a target looks for
	// one. Scans are staggered by unit ID so they spread over the ticks. A unit
	// whose target just died or left range rescans at once.
	ScanInterval = 5

	// ChaseRepath is the minimum number of ticks between re-plans of a chase
	// move toward a moving OrderAttack target (each re-plan is one A* search).
	ChaseRepath = TickRate

	// combatCell is the edge of a target-search grid cell. A scan visits
	// ceil(reach/combatCell) cells in each direction.
	combatCell = 40.0

	// FireArcCos is the cosine of the half-angle of a mobile unit's firing
	// arc (30°): it turns toward its target at its TurnRate and fires only
	// once the target is within the arc (T15). Structures and moving
	// Turreted units fire in any direction (A3, see face).
	FireArcCos = 0.8660254037844386

	// Strafe speed (A3): a strafing unit's speed factor by the angle between
	// its body facing and its movement direction, linear in the cosine of
	// that angle: 1 walking forward, StrafeSide sideways, StrafeBack walking
	// backward.
	StrafeSide = 0.7
	StrafeBack = 0.5
)

// Target scoring (C2, see score). A candidate's score is its distance as a
// fraction of the weapon's range (the reach searched, for sight scans) plus
// these terms; the lowest score wins, ties to the lower ID.
const (
	// ScoreNotThreat is added for a target that cannot damage u's layer
	// (unarmed, unfinished, or its weapon can't hit that layer).
	ScoreNotThreat = 0.6
	// ScoreStructure is added on top for a structure that is not a threat
	// (extractors, plants, factories, sites).
	ScoreStructure = 0.3
	// ScoreWall comes on top of that for a wall: it is shot at last.
	ScoreWall = 3
	// ScoreTargetingMe is added (a bonus) for a target whose weapon is aimed at u.
	ScoreTargetingMe = -0.2
	// ScoreCommander is added (a bonus) for an enemy commander.
	ScoreCommander = -0.4
	// RetargetMargin is how much better (lower) a scan's best score must be
	// than the current target's before a unit switches, so two similar
	// targets don't trade places every scan.
	RetargetMargin = 0.1
)

// Retaliation tuning (C3).
const (
	// RetaliateTTL is how many ticks a unit remembers who hit it while it is
	// unable to act on it (busy, or ordered elsewhere) before forgetting.
	RetaliateTTL = 3 * TickRate
	// RetaliateJoin scales a friendly unit's weapon range into the radius
	// (around the victim) within which it joins in.
	RetaliateJoin = 1.5
	// RetaliateLeash scales a retaliating unit's weapon range into how far
	// from where it started it may chase the attacker (at least its sight).
	RetaliateLeash = 2.0
)

// combatState is per-unit weapon bookkeeping. Not part of the protocol.
type combatState struct {
	target      protocol.EntityID // unit the weapon is aimed at (0 = none); always valid and in range after updateCombat
	focus       protocol.EntityID // last explicitly attacked unit (C2): kept through later orders, shot whenever in range (0 = none)
	cooldown    int32             // ticks until the weapon can fire again
	burst       int32             // shots still to come in the current burst (Weapon.Burst)
	lull        int32             // ticks without a target in the middle of a burst
	dry         bool              // an aircraft without the energy for a shot; set anew every tick, so not hashed
	repath      int32             // ticks until a chase move may re-plan toward its moving target
	chaseTarget protocol.EntityID // target of the last chase move we inserted (0 = none)
	chaseFrom   mathx.Vec3        // where u was when it inserted that chase move

	// Sight engagement (T15, updateEngage).
	engage     protocol.EntityID // target of the OrderEngage we inserted and have not seen end (0 = none)
	engageFrom mathx.Vec3        // where u was when that engagement started: the center of its leash
	engageSkip protocol.EntityID // a target not to engage by sight again (it left the leash or was unreachable)
	// engageLeash (C3) is the leash radius of the current engagement around
	// engageFrom: 0 for a sight engagement (SightRange), else a retaliation's.
	engageLeash float64
	// post is the place an idle fighter guards while it is away from it for a
	// fight (intercept.go), as a rangePos; zero = it is there, or has orders.
	// homing: it is on its way back, or was.
	post   mathx.Vec3
	homing bool

	// Retaliation (C3). hitBy is who last damaged u (set by hit, consumed at
	// the start of the next updateCombat); alert is the attacker u means to
	// fight back against, forgotten after alertTTL ticks.
	hitBy    protocol.EntityID
	alert    protocol.EntityID
	alertTTL int32
	provoked int32 // ticks for which a unit told to return fire still does (firemode.go)

	special int32    // ticks until the special weapon can fire again (special.go)
	second  gunState // the second weapon (second.go)
	tried   bool     // the special shot at the front of the orders has walked toward its target already

	killedBy protocol.PlayerID // owner of the hit that took Health to <= 0 (0 = alive, or destroyed without a killer)

	// facing (A3) is the body facing of a strafing unit: a moving
	// fixed-weapon land unit that turns its body toward its target while its
	// heading (Unit.Forward) keeps following the path. Zero = the body faces
	// Forward. Tangent at Pos (re-projected before use, since movement does
	// not transport it).
	facing mathx.Vec3

	// buildFace (B1) is the entity this unit put build progress into last
	// tick (a copy of Unit.building that survives into the next tick's
	// updateCombat, which faces it; see faceBuild). 0 = not building.
	buildFace protocol.EntityID

	// lastPos and vel (C1, projectile.go sampleVelocities) are where u was at
	// the start of the previous updateCombat and how far it moved since, per
	// tick: what shooters lead it by. Zero while in transit or just spawned.
	lastPos, vel mathx.Vec3

	// aim is where the gun points (aim.go; planet-local, unit length), zero = at
	// rest, and unaimed for how many ticks it has had nothing to aim at.
	aim     mathx.Vec3
	unaimed int32
}

func (c *combatState) hashInto(u64 func(uint64), vec func(mathx.Vec3)) {
	vec(c.lastPos)
	vec(c.vel)
	vec(c.aim)
	u64(uint64(uint32(c.unaimed)))
	u64(uint64(c.target)<<32 | uint64(uint32(c.cooldown)))
	u64(uint64(c.chaseTarget)<<32 | uint64(uint32(c.repath)))
	vec(c.chaseFrom)
	u64(uint64(c.engage)<<32 | uint64(c.engageSkip))
	vec(c.engageFrom)
	u64(uint64(c.killedBy)<<32 | uint64(c.buildFace))
	vec(c.facing)
	u64(uint64(c.focus))
	u64(uint64(c.hitBy)<<32 | uint64(c.alert))
	u64(uint64(uint32(c.burst))<<32 | uint64(uint32(c.alertTTL)))
	u64(uint64(uint32(c.lull)))
	s := uint64(uint32(c.special)) << 1
	if c.tried {
		s |= 1
	}
	u64(s)
	u64(uint64(c.second.target)<<32 | uint64(uint32(c.second.cooldown)))
	u64(math.Float64bits(c.engageLeash))
	vec(c.post)
	if c.homing {
		u64(1)
	}
}

// Facing is the way u's body (and so a fixed weapon) points, tangent to the
// surface: Forward, except while strafing (A3), when the body turns toward
// the target while Forward keeps following the path. The snapshot reports
// this as UnitState.Forward.
func (u *Unit) Facing() mathx.Vec3 {
	if u.combat.facing != (mathx.Vec3{}) {
		return u.combat.facing
	}
	return u.Forward
}

// bodyFacing is u's Facing projected onto the tangent plane at up and
// normalized (a deterministic default if degenerate).
func (u *Unit) bodyFacing(up mathx.Vec3) mathx.Vec3 {
	f := u.Facing().ProjectOnPlane(up).Norm()
	if f == (mathx.Vec3{}) {
		f = defaultForward(up)
	}
	return f
}

// strafeSpeed is the speed factor for a unit whose body faces body while it
// moves along heading (both unit tangents): 1 forward, StrafeSide sideways,
// StrafeBack backward, linear in the cosine between them.
func strafeSpeed(body, heading mathx.Vec3) float64 {
	c := mathx.Clamp(body.Dot(heading), -1, 1)
	if c >= 0 {
		return StrafeSide + float64((1-StrafeSide)*c)
	}
	return StrafeSide + float64((StrafeSide-StrafeBack)*c)
}

// relaxFacing returns a strafing unit's body to its heading once it has no
// target (A3): turning at its TurnRate while it moves, at once when it has
// stopped (a stopped unit's heading is just where its body points).
func (w *World) relaxFacing(u *Unit) {
	c := &u.combat
	if c.facing == (mathx.Vec3{}) {
		return
	}
	up := u.Pos.Norm()
	if !u.moving() {
		u.Forward, c.facing = u.bodyFacing(up), mathx.Vec3{}
		return
	}
	fwd := u.Forward.ProjectOnPlane(up).Norm()
	if fwd == (mathx.Vec3{}) {
		c.facing = mathx.Vec3{}
		return
	}
	if f := turnToward(up, u.bodyFacing(up), fwd, float64(turnRate(u.Def)*TickDT)); f == fwd {
		c.facing = mathx.Vec3{}
	} else {
		c.facing = f
	}
}

// WeaponTarget returns the unit u's weapon is aimed at (0 = none). Read-only,
// for tools such as simbench's health checks.
func (u *Unit) WeaponTarget() protocol.EntityID { return u.combat.target }

// sides is a set of players, those of nobody too: bit 1 << owner.
type sides uint64

// combatEntry is one unit in the target-search grid. What a search looks at
// first is copied here, so that whoever is too far away or on the same side
// costs no look at the unit itself.
type combatEntry struct {
	u    *Unit
	pos  mathx.Vec3 // its rangePos when the grid was built
	r    float64    // its radius
	side sides      // 1 << its owner
}

// combatRun is one grid cell with somebody in it: entries from..to-1.
type combatRun struct {
	key      uint64 // gridKey(body, layer, cell)
	x, y, z  int32
	from, to int32
	sides    sides // of everybody in it
}

// combatGrid is reusable scratch for target search: every live unit, sorted
// by (gridKey, ID). Same scheme as separation (avoidance.go) but with a cell
// sized for weapon ranges rather than unit radii.
type combatGrid struct {
	entries   []combatEntry
	runs      []combatRun // by key
	maxRadius float64
	maxAlt    float64                            // highest Unit.Alt: air units are indexed at the ground point under them
	alert     [protocol.LayerOrbital + 1]float64 // farthest a mobile unit joins a fight from (alertNear)
	guards    []*Unit                            // fighters on guard, in ID order (callFighters)
	friends   [MaxPlayers + 1]sides              // per player: the sides it doesn't fight

	sort  sorter
	found []combatEntry // scratch: in ID order
}

func combatCellOf(p mathx.Vec3) (x, y, z int32) {
	return int32(math.Floor(p.X / combatCell)), int32(math.Floor(p.Y / combatCell)), int32(math.Floor(p.Z / combatCell))
}

// buildCombatGrid indexes every live unit by body, layer and cell.
func (w *World) buildCombatGrid() {
	g := &w.cgrid
	g.found, g.guards, g.sort.list = g.found[:0], g.guards[:0], g.sort.list[:0]
	g.maxRadius, g.maxAlt, g.alert = 0, 0, [protocol.LayerOrbital + 1]float64{}
	for i := range g.friends {
		g.friends[i] = 1 << i
		for j := range w.Players {
			if q := w.Players[j].ID; w.allied(protocol.PlayerID(i), q) {
				g.friends[i] |= 1 << q
			}
		}
	}
	for _, u := range w.Units {
		if u.Health <= 0 {
			continue
		}
		at := u.rangePos() // indexed where range is measured from (G4)
		x, y, z := combatCellOf(at)
		g.sort.list = append(g.sort.list, keyed{key: gridKey(u.Body, u.Layer, x, y, z), i: int32(len(g.found))})
		g.found = append(g.found, combatEntry{u: u, pos: at, r: u.Def.Radius, side: 1 << u.Owner})
		g.maxRadius = math.Max(g.maxRadius, u.Def.Radius)
		g.maxAlt = math.Max(g.maxAlt, u.Alt)
		if u.Def.Speed > 0 {
			g.alert[u.Layer] = math.Max(g.alert[u.Layer], alertReach(u.Def))
		}
		if u.onGuard() {
			g.guards = append(g.guards, u)
		}
	}
	// Units are in ID order, so a stable sort by key gives (key, ID).
	g.entries, g.runs = g.entries[:0], g.runs[:0]
	for i, k := range g.sort.sorted() {
		e := g.found[k.i]
		if n := len(g.runs); n == 0 || g.runs[n-1].key != k.key {
			x, y, z := combatCellOf(e.pos)
			g.runs = append(g.runs, combatRun{key: k.key, x: x, y: y, z: z, from: int32(i)})
		}
		run := &g.runs[len(g.runs)-1]
		run.to = int32(i + 1)
		run.sides |= e.side
		g.entries = append(g.entries, e)
	}
}

// seek returns the first cell at or after from whose key is at least key,
// for a loop whose keys only grow: the next column is nearly always a few
// cells on, so it steps out from where the last one ended in doubling
// strides instead of searching the whole grid again.
func (g *combatGrid) seek(from int, key uint64) int {
	e := g.runs
	if from >= len(e) || e[from].key >= key {
		return from
	}
	lo, step := from, 1 // e[lo].key < key
	for lo+step < len(e) && e[lo+step].key < key {
		lo += step
		step *= 2
	}
	hi := min(lo+step, len(e)) // the answer is in (lo, hi]
	for lo+1 < hi {
		if m := int(uint(lo+hi) / 2); e[m].key < key {
			lo = m
		} else {
			hi = m
		}
	}
	return hi
}

// gridSlack is added to a distance beyond which a search skips somebody without
// a closer look, so that rounding never decides who is found.
const gridSlack = 1e-6

// beyond reports whether everybody in the cell is farther than r from at.
func (c *combatRun) beyond(at mathx.Vec3, r float64) bool {
	gap := func(v float64, cell int32) float64 {
		lo := float64(float64(cell) * combatCell)
		return math.Max(math.Max(lo-v, v-(lo+combatCell)), 0)
	}
	x, y, z := gap(at.X, c.x), gap(at.Y, c.y), gap(at.Z, c.z)
	r += gridSlack
	return float64(x*x)+float64(y*y)+float64(z*z) > float64(r*r)
}

// validTarget reports whether u's weapon may shoot t at all (ignoring range):
// an enemy, alive, on the same body, on a layer the weapon targets. Units in
// interplanetary transit (Body 0) are on no body: they neither shoot nor get shot.
func validTarget(u, t *Unit) bool { return canHit(u, &u.Def.Weapon, t) }

// canHit is validTarget for any of u's weapons.
func canHit(u *Unit, wp *defs.Weapon, t *Unit) bool {
	return t != nil && t != u && u.foe(t) && t.Health > 0 && t.Body == u.Body && t.Body != 0 &&
		wp.TargetLayers.Has(t.Layer) && (!t.Def.Sub || wp.Torpedo)
}

// inRange reports whether t is within u's weapon range: 3D distance between
// centers at most Range + t's radius, with air units at the ground point
// under them (rangePos, G4).
func inRange(u, t *Unit) bool { return reaches(u, &u.Def.Weapon, t) }

// reaches is inRange for any of u's weapons.
func reaches(u *Unit, wp *defs.Weapon, t *Unit) bool {
	r := wp.Range + t.Def.Radius
	return u.rangePos().Sub(t.rangePos()).LenSq() <= r*r
}

// threat reports whether t can damage u: finished, armed, and one of its weapons
// targets u's layer.
func threat(u, t *Unit) bool {
	return t.Built >= 1 && t.Def.Hits(u.Layer) && (!u.Def.Sub || t.Def.HitsSub())
}

// score rates t as a target for u, lower first (C2): t's distance from u
// (dist, as a fraction of norm, the reach searched) plus ScoreNotThreat for a
// target that can't hurt u (and ScoreStructure more for a structure),
// ScoreTargetingMe for one aimed at u, and ScoreCommander for a commander.
// Distance and priority mix: an armed threat a bit farther away beats a
// harmless fabricator close by, but only up to a point.
func score(u, t *Unit, dist, norm float64) float64 {
	s := dist / norm
	if !threat(u, t) {
		s += ScoreNotThreat
		if t.Def.Kind == protocol.DefStructure {
			s += ScoreStructure
		}
		if t.Def.Wall {
			s += ScoreWall
		}
	}
	if t.combat.target == u.ID {
		s += ScoreTargetingMe
	}
	if t.Def.ID == defs.Commander {
		s += ScoreCommander
	}
	return s
}

// targetScore is score for t at its current distance from u, normalized by
// u's weapon range (the measure a weapon-range scan uses).
func targetScore(u, t *Unit) float64 {
	return score(u, t, u.rangePos().Sub(t.rangePos()).Len(), u.Def.Weapon.Range)
}

// pick is the best target found so far by a scan.
type pick struct {
	u *Unit
	s float64 // score, lower is better
}

func (p *pick) offer(t *Unit, s float64) {
	if p.u == nil || s < p.s || s == p.s && t.ID < p.u.ID {
		*p = pick{u: t, s: s}
	}
}

// withinSight reports whether t is within u's sight range of the point from
// (measured like weapon range: 3D distance to t's rangePos, plus t's radius).
// from is a rangePos too.
func withinSight(from mathx.Vec3, u, t *Unit) bool {
	r := u.Def.SightRange + t.Def.Radius
	return from.Sub(t.rangePos()).LenSq() <= r*r
}

// acquire returns the best valid enemy in u's weapon range (see score),
// or nil.
func (w *World) acquire(u *Unit) *Unit {
	t, _ := w.scan(u, &u.Def.Weapon, false, 0)
	return t
}

// scan searches the combat grid around u. It returns the best enemy in range of
// its weapon wp and, when sight is set, the best valid enemy within sight
// range other than skip (for engagement). Only grid cells within reach are
// visited, one seek per (target layer, x, y) column, so the cost is bounded by
// the reach, not the number of units.
func (w *World) scan(u *Unit, wp *defs.Weapon, sight bool, skip protocol.EntityID) (inRng, inSight *Unit) {
	g := &w.cgrid
	reach := wp.Range
	if sight {
		reach = math.Max(reach, u.Def.SightRange)
	}
	n := int32(math.Ceil((reach + g.maxRadius) / combatCell))
	from := u.rangePos()
	cx, cy, cz := combatCellOf(from)
	far := wp.Range > u.Def.Vision()
	friends := g.friends[u.Owner]
	var rng, sig pick
	for _, layer := range wp.TargetLayers.Layers() {
		j := 0
		for dx := -n; dx <= n; dx++ {
			for dy := -n; dy <= n; dy++ {
				lo := gridKey(u.Body, layer, cx+dx, cy+dy, cz-n)
				hi := gridKey(u.Body, layer, cx+dx, cy+dy, cz+n)
				for j = g.seek(j, lo); j < len(g.runs) && g.runs[j].key <= hi; j++ {
					run := &g.runs[j]
					if run.sides&^friends == 0 || run.beyond(from, reach+g.maxRadius) {
						continue
					}
					for i := run.from; i < run.to; i++ {
						e := &g.entries[i]
						if e.side&friends != 0 {
							continue
						}
						d := from.Sub(e.pos).LenSq()
						if r := reach + e.r; d > float64(r*r) {
							continue
						}
						t := e.u
						if !canHit(u, wp, t) || (far || t.Def.Hidden || t.Def.Sub) && !w.spotted(u, t) {
							continue
						}
						if r := wp.Range + t.Def.Radius; d <= r*r {
							rng.offer(t, score(u, t, math.Sqrt(d), wp.Range))
						}
						if sight && t.ID != skip && withinSight(from, u, t) {
							sig.offer(t, score(u, t, math.Sqrt(d), reach))
						}
					}
				}
			}
		}
	}
	return rng.u, sig.u
}

// reloadTicks is the weapon's reload time in whole ticks (at least 1).
func reloadTicks(reload float64) int32 {
	return int32(max(1, math.Round(float64(reload*TickRate))))
}

// nextShot is how many ticks after a shot the weapon fires again: its burst
// gap while a burst (left shots to come) is under way, else its reload.
func nextShot(wp *defs.Weapon, left *int32) int32 {
	if *left == 0 {
		*left = int32(max(wp.Burst, 1))
	}
	if *left--; *left > 0 {
		return reloadTicks(wp.BurstGap)
	}
	return reloadTicks(wp.Reload)
}

// updateCombat runs once per tick before movement, in unit-ID order:
// executes attack orders (chasing out-of-range targets), picks each armed
// unit's target, starts and ends sight engagements, and fires weapons that
// are ready.
//
// Targeting rules:
//   - OrderAttack: the ordered target, if in range; otherwise the unit chases
//     it (an OrderMove with Target set is inserted in front) and meanwhile
//     auto-targets whatever else is in range.
//   - Focus (C2): the target of u's last attack order stays u's focus after
//     the order is replaced (by a move, attack-move, build...). Whenever the
//     focus is in range u shoots it, so it keeps firing at it while walking
//     past (within its arc, see Facing below). Stop or a new attack order
//     replace it; its death or leaving u's team's vision clears it.
//   - Everything else (idle, moving, building, attack-moving, or focus out of
//     range): the best valid enemy in range by score (distance mixed with
//     threat, targeting-me and commander priority, lowest ID on ties). A
//     target is kept while it stays valid and in range, but a unit aiming at
//     something that can't hurt it rescans every ScanInterval ticks and
//     switches if the best score beats it by RetargetMargin. A bomber on its
//     passes, always nearing something else, switches only to a threat.
//   - Sight (T15): an idle non-builder or an attack-moving unit with nothing
//     in range walks toward the best enemy within its SightRange (an
//     OrderEngage inserted in front; see updateEngage).
//   - OrderAttackMove units hold position while they have a target
//     (updateMovement skips them) and move on when it is gone. Aircraft also
//     move on, and start no fight, while there is no energy for a shot, instead of
//     hanging over the enemy with nothing to drop (holds). Units on a
//     plain OrderMove keep moving and fire on the way; they never divert.
//   - Bombers (defs.Passes) don't hold: with a target they fly
//     over it, turn and come back (flyPass, air.go), firing when it is ahead.
//   - Facing (face, A3): a stationary mobile unit turns its whole body to
//     its target and fires only within its firing arc. While moving, a
//     Turreted unit fires in any direction (its hull follows its path); a
//     fixed-weapon land unit strafes (its body turns to the target while it
//     keeps walking its path, slower when not facing forward, and fires
//     within the arc); other fixed-weapon units (air, orbital fighters)
//     cannot strafe and fire only when the target is within the arc of
//     their heading.
//   - Building (B1): a mobile builder with no weapon target faces what it is
//     building, turning the same way (faceBuild). A weapon target wins.
func (w *World) updateCombat() {
	w.sampleVelocities()
	w.buildCombatGrid()
	w.updateRetaliation()
	for _, u := range w.Units {
		c := &u.combat
		c.dry = u.Layer == protocol.LayerAir && !w.canPay(u.Owner, &u.Def.Weapon)
		if c.cooldown > 0 {
			c.cooldown--
		}
		if c.repath > 0 {
			c.repath--
		}
		if c.provoked > 0 {
			c.provoked--
		}
		if u.Health <= 0 {
			continue // dies at the end of this Step
		}
		aiming := false // turning to fire the special weapon (special.go)
		if u.Def.Special.Range > 0 {
			aiming = w.updateSpecial(u)
		}
		if u.Def.Second.Range > 0 {
			w.updateSecond(u)
		}
		forced := w.updateAttackOrder(u)
		if u.Def.Weapon.Range <= 0 || u.Built < 1 {
			c.target = 0
			w.idleFacing(u)
			continue
		}
		var seen *Unit // best enemy within sight, when this tick looked for one
		if forced != nil {
			c.target = forced.ID
		} else if !u.mayFire() {
			c.target, c.alert = 0, 0
		} else if f := w.focusTarget(u); f != nil && inRange(u, f) {
			c.target = f.ID
		} else if u.Def.Trigger {
			c.target, c.alert = 0, 0
			if w.worthIt(u) { // fallout.go
				u.detonate()
				continue
			}
		} else {
			scanTick := (w.tick+uint64(u.ID))%ScanInterval == 0
			lost := false
			var cur *Unit
			if c.target != 0 {
				if cur = w.Unit(c.target); !validTarget(u, cur) || !inRange(u, cur) || outranges(u) && !w.spotted(u, cur) {
					c.target, cur, lost = 0, nil, true
				}
			}
			upgrade := cur != nil && scanTick && !threat(u, cur)
			if cur == nil && (lost || scanTick) || upgrade {
				sight := cur == nil && scanTick && canEngage(u)
				t, s := w.scan(u, &u.Def.Weapon, sight, c.engageSkip)
				if t != nil && (cur == nil || (!u.passing() || threat(u, t)) && targetScore(u, t)+RetargetMargin < targetScore(u, cur)) {
					c.target = t.ID
				}
				seen = s
			}
		}
		leash := 0.0
		if c.alert != 0 {
			seen, leash = w.retaliate(u, seen)
		}
		w.updateEngage(u, seen, leash)
		if c.target != 0 {
			c.lull = 0
		}
		if c.target == 0 {
			if c.burst > 0 { // a burst cut short goes on where it stopped, or starts afresh once the time for a reload has passed
				if c.lull++; c.lull >= reloadTicks(u.Def.Weapon.Reload) {
					c.burst, c.lull = 0, 0
				}
			}
			if !aiming {
				u.restAim()
				w.idleFacing(u)
			}
		} else if aiming {
			continue
		} else if facing, aimed := w.face(u, w.Unit(c.target)), w.track(u, w.Unit(c.target)); facing && aimed && c.cooldown == 0 && w.goesOff(u) && w.pay(u.Owner, &u.Def.Weapon) {
			w.fire(u, w.Unit(c.target))
			c.cooldown = nextShot(&u.Def.Weapon, &c.burst)
		}
	}
}

// goesOff holds back a unit that would blow itself up (SelfDestruct): on a plain
// move it passes everything but the target it was last ordered to attack, and
// it saves itself when others have just gone off for the same target.
func (w *World) goesOff(u *Unit) bool {
	if !u.Def.Weapon.SelfDestruct {
		return true
	}
	if len(u.Orders) > 0 && u.Orders[0].Kind == OrderMove && u.combat.target != u.combat.focus {
		return false
	}
	return !w.doomed(w.Unit(u.combat.target), u.Owner)
}

// focusTarget returns u's focus target (C2) while it is still a valid target
// that u's team can see (fog, G7), clearing the focus otherwise. Range is the
// caller's business: an out-of-range focus is kept and shot once it is back
// in range. Auto-acquire ignores fog where a weapon's range is no more than
// its unit sees (the others: spotted, radar.go), but a remembered target is tracked at any distance,
// so it must not follow a unit its team has lost sight of.
func (w *World) focusTarget(u *Unit) *Unit {
	c := &u.combat
	if c.focus == 0 {
		return nil
	}
	t := w.Unit(c.focus)
	if !validTarget(u, t) || !w.unitVisibleTo(u.Owner, t) {
		c.focus = 0
		return nil
	}
	return t
}

// canEngage reports whether u may walk toward an enemy it sees: a mobile
// unit with a sight range that is idle (and not a builder: commanders and
// fabricators stay put; nor told to hold its position) or attack-moving. Plain moves, builds and attack
// orders never divert. An engagement already under way is OrderEngage, so
// it doesn't start another.
func canEngage(u *Unit) bool {
	if u.Def.Speed <= 0 || u.Def.SightRange <= 0 || u.Def.Trigger || !u.mayFire() {
		return false
	}
	if len(u.Orders) == 0 {
		return len(u.Def.Builds) == 0 && !u.hold
	}
	return u.Orders[0].Kind == OrderAttackMove
}

// updateEngage starts and ends sight engagements (T15). seen is the best
// enemy within sight if this tick scanned for one (only when u has no target
// and canEngage).
//
// An engagement is an OrderEngage inserted in front of u's orders (none, or
// the attack-move), moving toward the target and re-planned like a chase. It
// ends, popping the order so u returns to idle or continues its attack-move:
//   - when u has a target in weapon range (it stops to fight; an idle or
//     attack-moving unit holds while it has a target),
//   - when the target is gone or no longer valid,
//   - when the target leaves the sight circle around where the engagement
//     started (the leash: u never chases further than about SightRange), and
//     that target is then not engaged by sight again,
//   - when movement finishes the order short of range (the target is
//     unreachable for u's layer) or a command replaces it; that target is
//     not engaged by sight again either, so an unreachable enemy costs at
//     most one path search. Aircraft reach everything, so they skip nobody.
//
// An idle fighter goes back to where it was afterwards (intercept.go).
func (w *World) updateEngage(u *Unit, seen *Unit, leash float64) {
	c := &u.combat
	cur := len(u.Orders) > 0 && u.Orders[0].Kind == OrderEngage
	if c.engage != 0 && !cur {
		c.engageSkip, c.engage = c.engage, 0
	}
	if u.Layer == protocol.LayerAir {
		c.engageSkip = 0 // nothing is out of reach for good up there, and bombers come back
	}
	if cur {
		o := &u.Orders[0]
		t := w.Unit(o.Target)
		switch {
		case c.target != 0 || !validTarget(u, t) || !u.mayFire(): // a unit that only returns fire gives up when nothing has hit it for a while
			u.popOrder()
			c.engage = 0
			if u.mayFire() && t != nil && t.ID != c.target && u.onGuard() {
				c.alert, c.alertTTL = t.ID, RetaliateTTL // met another one on the way: this one is next
			}
		case !withinLeash(c.engageFrom, c.engageLeash, u, t):
			u.popOrder()
			c.engage, c.engageSkip = 0, t.ID
		case c.repath == 0 && o.Pos.Sub(t.Pos).Len() > u.Def.Weapon.Range/2:
			o.Pos = t.Pos
			u.move = moveState{}
			c.repath = ChaseRepath
		}
		return
	}
	u.updatePost(seen != nil || c.target != 0)
	if seen == nil || c.target != 0 || c.dry {
		return // nothing seen, or something already in range to shoot, or nothing to shoot with
	}
	u.startEngage(seen, leash)
}

// withinLeash reports whether t is within an engagement's leash around from:
// leash (0 = u's SightRange), measured like weapon range.
func withinLeash(from mathx.Vec3, leash float64, u, t *Unit) bool {
	if leash <= 0 {
		return withinSight(from, u, t)
	}
	r := leash + t.Def.Radius
	return from.Sub(t.rangePos()).LenSq() <= r*r
}

// hit applies damage (see damage) from shooter and records the shooter as
// t's last attacker for retaliation (C3). Shooter 0 records nothing.
func (w *World) hit(t *Unit, amount float64, by protocol.PlayerID, shooter protocol.EntityID) {
	w.damage(t, amount, by)
	if shooter != 0 && t.Health > 0 {
		t.combat.hitBy = shooter
	}
}

// updateRetaliation (C3) turns the hits recorded since last tick into
// alerts, in unit-ID order. A unit hit by an enemy it is not already
// fighting remembers it (alert); idle or attack-moving friendly combat units
// within RetaliateJoin x their weapon range (at least their sight) of the
// victim, found through the combat grid, are alerted too. The first alert
// wins, so ties go to the lowest ID. retaliate acts on an alert.
//
// Fog (G7): alerted units may act on an attacker their team cannot see: the
// attack is itself the reveal. The engagement chases the attacker's true
// position, bounded by the leash (RetaliateLeash x range, at least sight)
// around where the chase began and by RetaliateTTL. A hit tells the victim
// the shooter is within weapon range, so no shot-origin search is needed.
func (w *World) updateRetaliation() {
	var done []protocol.EntityID // attackers already broadcast this tick
	for _, v := range w.Units {
		a := v.combat.hitBy
		if a == 0 {
			continue
		}
		v.combat.hitBy = 0
		at := w.Unit(a)
		if at == nil || at.Health <= 0 || !v.foe(at) || v.Health <= 0 {
			continue
		}
		v.provoke()
		w.alertUnit(v, at)
		if slices.Contains(done, a) {
			continue
		}
		done = append(done, a)
		w.alertNear(v, at)
		w.callFighters(v, at)
	}
}

// alertUnit makes u remember attacker at, unless u already has an alert, is
// already fighting it, or cannot shoot it.
func (w *World) alertUnit(u, at *Unit) {
	c := &u.combat
	if c.alert != 0 || c.target == at.ID || u.Def.Weapon.Range <= 0 || u.Built < 1 || !u.mayFire() || !validTarget(u, at) {
		return
	}
	c.alert, c.alertTTL = at.ID, RetaliateTTL
}

// alertReach is how far from a hurt friend a unit of def d joins its fight.
func alertReach(d *defs.Def) float64 {
	return math.Max(d.SightRange, float64(RetaliateJoin*d.Weapon.Range))
}

// alertNear alerts the friendly units that can engage around victim v.
func (w *World) alertNear(v, at *Unit) {
	g := &w.cgrid
	from := v.rangePos()
	cx, cy, cz := combatCellOf(from)
	friends := g.friends[v.Owner]
	for layer := protocol.LayerLand; layer <= protocol.LayerOrbital; layer++ {
		if g.alert[layer] == 0 {
			continue // nobody there who could help
		}
		n := int32(math.Ceil((g.alert[layer] + g.maxRadius) / combatCell))
		reach := float64((g.alert[layer] + gridSlack) * (g.alert[layer] + gridSlack))
		j := 0
		for dx := -n; dx <= n; dx++ {
			for dy := -n; dy <= n; dy++ {
				lo := gridKey(v.Body, layer, cx+dx, cy+dy, cz-n)
				hi := gridKey(v.Body, layer, cx+dx, cy+dy, cz+n)
				for j = g.seek(j, lo); j < len(g.runs) && g.runs[j].key <= hi; j++ {
					run := &g.runs[j]
					if run.sides&friends == 0 || run.beyond(from, g.alert[layer]) {
						continue
					}
					for i := run.from; i < run.to; i++ {
						e := &g.entries[i]
						if e.side&friends == 0 || from.Sub(e.pos).LenSq() > reach {
							continue
						}
						u := e.u
						if u == v || u.foe(v) || u.Health <= 0 || !canEngage(u) || u.Def.Weapon.Range <= 0 {
							continue
						}
						r := alertReach(u.Def)
						if from.Sub(u.rangePos()).LenSq() <= r*r {
							w.alertUnit(u, at)
						}
					}
				}
			}
		}
	}
}

// retaliate (C3) acts on u's alert after its target selection. It returns the
// enemy u should now engage (replacing seen) and the engagement's leash. The
// alert is dropped when u has a target (if the attacker was in range the
// normal scan has already weighed it by score), the attacker is gone, or the
// time ran out. A unit that cannot chase (a plain move or other order, a
// builder, a structure) keeps it until it expires, so retaliation never
// overrides an order: such units only shoot back what is in range, as always.
// The chase starts only if the attacker is within the leash of u's position.
func (w *World) retaliate(u *Unit, seen *Unit) (*Unit, float64) {
	c := &u.combat
	a := w.Unit(c.alert)
	if c.target != 0 && c.target != c.alert && validTarget(u, a) && u.onGuard() {
		return seen, 0 // one after the other (intercept.go)
	}
	c.alertTTL--
	if c.target != 0 || c.alertTTL <= 0 || !validTarget(u, a) {
		c.alert = 0
		return seen, 0
	}
	if seen != nil || !canEngage(u) || len(u.Orders) > 0 && u.Orders[0].Kind == OrderEngage {
		return seen, 0
	}
	c.alert = 0
	leash := math.Max(u.Def.SightRange, float64(RetaliateLeash*u.Def.Weapon.Range))
	if u.onGuard() {
		leash = math.Max(leash, float64(InterceptLeash*u.Def.Weapon.Range))
	}
	if !withinLeash(u.guardPos(), leash, u, a) {
		return seen, 0
	}
	return a, leash
}

// face aims u at its target t for this tick and reports whether t is within
// its firing arc (FireArcCos). Structures, moving Turreted units and tanks with
// a turret are always in the arc (track turns the gun, and a parked hull stays); any other unit turns its body with turnBody (A3).
func (w *World) face(u, t *Unit) bool {
	if u.Def.Speed <= 0 {
		return true
	}
	if u.Def.Turreted && (u.moving() || u.steady() && u.Def.Layer == protocol.LayerLand) || u.Def.Weapon.Stomp {
		return true
	}
	return turnBody(u, t.Pos, t.Def.Radius)
}

// idleFacing points a unit that has no weapon target (B1): toward what it is
// building if it is building (faceBuild), otherwise back toward its heading
// (relaxFacing).
func (w *World) idleFacing(u *Unit) {
	if !w.faceBuild(u) {
		w.relaxFacing(u)
	}
}

// faceBuild turns a mobile builder's body toward the entity it put build
// progress into last tick (combat.buildFace: a construction site, or a
// factory it assists, whose center stands in for the unit in production;
// the sim has no separate factory build point) and reports whether u is
// building. The turn is the one used for weapon targets (turnBody), minus
// the Turreted shortcut since the build nozzle is on the body: a stationary
// builder turns in place, a land builder still walking its path (T17 builds
// from just beyond reach) strafes at the A3 speed factors, and an air
// builder turns only while it hovers (air cannot strafe). Facing is cosmetic
// for building: progress never depends on it. A weapon target wins
// (updateCombat calls this only when u has none): shooting needs the arc,
// building doesn't.
func (w *World) faceBuild(u *Unit) bool {
	if u.combat.buildFace == 0 || u.Def.Speed <= 0 {
		return false
	}
	t := w.Unit(u.combat.buildFace)
	if t == nil || t.ID == u.ID || t.Body != u.Body {
		return false
	}
	turnBody(u, t.Pos, t.Def.Radius)
	return true
}

// turnBody turns mobile unit u's body one tick toward point p (the center of
// something of radius r) and reports whether p is then within its firing arc
// (FireArcCos). A point almost straight above or below (horizontal distance
// within the two radii) is always in the arc and turns nothing. Otherwise
// (A3):
//   - stationary: the whole unit turns toward p at its TurnRate;
//   - moving land unit on legs: it strafes, turning only its body (combat.facing)
//     toward p; its heading keeps following the path and steer slows it by
//     strafeSpeed;
//   - any other moving unit: it cannot strafe and does not turn off its
//     path; p must already be within the arc of its heading. Attack-moving,
//     engaging and chasing all point it at its target anyway.
func turnBody(u *Unit, p mathx.Vec3, r float64) bool {
	moving := u.moving()
	up := u.Pos.Norm()
	h := p.Sub(u.Pos).ProjectOnPlane(up)
	if rr := u.Def.Radius + r; h.LenSq() <= rr*rr {
		return true
	}
	want := h.Norm()
	step := float64(turnRate(u.Def) * TickDT)
	switch {
	case !moving:
		fwd := u.turnHull(up, u.bodyFacing(up), want)
		u.Forward, u.combat.facing = fwd, mathx.Vec3{}
		return fwd.Dot(want) >= FireArcCos
	case u.Def.Layer == protocol.LayerLand && !u.steady():
		body := turnToward(up, u.bodyFacing(up), want, step)
		u.combat.facing = body
		return body.Dot(want) >= FireArcCos
	default:
		fwd := u.Forward.ProjectOnPlane(up).Norm()
		return fwd.Dot(want) >= FireArcCos
	}
}

// isChase reports whether u's current order is a chase move we inserted in
// front of an OrderAttack on the same target.
func (u *Unit) isChase() bool {
	if len(u.Orders) < 2 {
		return false
	}
	o, next := u.Orders[0], u.Orders[1]
	return o.Kind == OrderMove && o.Target != 0 && next.Kind == OrderAttack && next.Target == o.Target
}

// updateAttackOrder executes u's current OrderAttack (and the chase move in
// front of it, if any). It returns the ordered target when it is in range, so
// the weapon fires at it; otherwise nil.
func (w *World) updateAttackOrder(u *Unit) *Unit {
	if len(u.Orders) == 0 {
		return nil
	}
	w.updateSweep(u)
	if len(u.Orders) == 0 {
		return nil
	}
	chase := u.isChase()
	if u.Orders[0].Kind != OrderAttack && !chase {
		return nil
	}
	o := &u.Orders[0]
	t := w.Unit(o.Target)
	if u.Built < 1 || !validTarget(u, t) {
		// Unarmed, wrong layer, gone or not an enemy: drop the order.
		if chase {
			u.popOrder()
		}
		u.popOrder()
		u.combat.chaseTarget = 0
		return nil
	}
	u.combat.focus = t.ID // the last thing u was told to attack (C2)
	if inRange(u, t) {
		if chase {
			u.popOrder() // close enough: stop and shoot
		}
		u.combat.chaseTarget = 0
		return t
	}
	mobile := u.Def.Speed > 0
	switch {
	case !mobile:
		u.popOrder() // a structure cannot close the distance
	case chase:
		// Re-plan toward a target that has moved well away from where we
		// were heading, at most once per ChaseRepath ticks.
		if u.combat.repath == 0 && o.Pos.Sub(t.Pos).Len() > u.Def.Weapon.Range/2 {
			o.Pos = t.Pos
			u.move = moveState{}
			u.combat.repath = ChaseRepath
		}
	case u.combat.chaseTarget == t.ID && u.Pos.Sub(u.combat.chaseFrom).Len() < 1:
		// The last chase move got us nowhere (target unreachable for our
		// layer): give up rather than plan the same path forever.
		u.popOrder()
		u.combat.chaseTarget = 0
	default:
		u.Orders = slices.Insert(u.Orders, 0, Order{Kind: OrderMove, Body: u.Body, Pos: t.Pos, Target: t.ID, Group: 1})
		u.move = moveState{}
		u.combat.chaseTarget, u.combat.chaseFrom = t.ID, u.Pos
		u.combat.repath = ChaseRepath
	}
	return nil
}

// damage applies amount to t on behalf of player by. The hit that takes t's
// Health from above 0 to 0 or below records by as the killer (T15);
// overkill on an already-dying unit changes nothing. removeDead credits the
// kill.
func (w *World) damage(t *Unit, amount float64, by protocol.PlayerID) {
	if t.Health > 0 && t.Health-amount <= 0 {
		t.combat.killedBy = by
	}
	t.Health -= amount
	w.noteFoe(t.Owner, by) // rules.go
}

// removeDead deletes every unit with Health <= 0, at the end of Step, and
// drops what referred to them: other units' attack orders, chase moves and
// engagements on them, and weapon targets. Each death counts as a loss for
// its owner and, if a hit killed it, a kill for the shooter's owner. Build orders on a destroyed construction site
// are ended by updateBuildOrder next tick (it already handles a missing
// target). Projectiles fired at them fly on (they never home, projectile.go). A dead
// commander is removed like any unit; updateGameOver (gameover.go) then
// eliminates its owner.
func (w *World) removeDead() {
	w.loseCargo() // transport.go
	dead := w.deadScratch[:0]
	for _, u := range w.Units {
		if u.Health <= 0 {
			dead = append(dead, u.ID) // Units is sorted, so dead is too
			w.noteLost(u)
			w.noteSlayer(u) // rules.go
			if u.Def.Lifetime == 0 || u.combat.killedBy != 0 {
				w.countLoss(u.Owner)
			}
			w.countKill(u.combat.killedBy, u.Owner)
			w.forgetGhost(u)
			if !w.deleting && !u.taken { // a structure its owner deletes leaves nothing: no refund (G9)
				w.leaveWreck(u)
			}
		}
	}
	w.deadScratch = dead
	if len(dead) == 0 {
		return
	}
	w.sortWrecks()
	w.Units = slices.DeleteFunc(w.Units, func(u *Unit) bool { return u.Health <= 0 })
	isDead := func(id protocol.EntityID) bool {
		_, ok := slices.BinarySearch(dead, id)
		return id != 0 && ok
	}
	for _, u := range w.Units {
		for i := 0; i < len(u.Orders); {
			o := u.Orders[i]
			if o.Kind == OrderTeleport && isDead(o.Target) { // what comes behind it is for the other side
				u.cutOrders(i)
				break
			}
			if (o.Kind == OrderAttack || o.Kind == OrderEngage || o.Kind == OrderSpecial || o.Kind == OrderMove && o.Target != 0) && isDead(o.Target) {
				if i > 0 && o.Kind == OrderSpecial && u.Orders[i-1].Approach { // and the walk to it
					i--
					u.Orders = slices.Delete(u.Orders, i, i+1)
				}
				u.Orders = slices.Delete(u.Orders, i, i+1)
				if i == 0 {
					u.move = moveState{}
				}
				continue
			}
			i++
		}
		u.dropStranded()
		if isDead(u.gate.link) {
			u.gate.link, u.gate.open = 0, false
		}
		if isDead(u.combat.target) {
			u.combat.target = 0
		}
		if isDead(u.combat.second.target) {
			u.combat.second.target = 0
		}
		if isDead(u.combat.focus) {
			u.combat.focus = 0
		}
		if isDead(u.combat.chaseTarget) {
			u.combat.chaseTarget = 0
		}
		if isDead(u.combat.engage) {
			u.combat.engage = 0 // its OrderEngage was dropped above: the target died, not unreachable
		}
		if isDead(u.combat.engageSkip) {
			u.combat.engageSkip = 0
		}
	}
}
