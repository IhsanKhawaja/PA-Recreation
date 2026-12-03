package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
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

	// ProjectileLife is how many ticks a projectile may fly before it expires
	// without hitting (a safety net; real shots land in about a second).
	ProjectileLife = 10 * TickRate

	// combatCell is the edge of a target-search grid cell. A scan visits
	// ceil(reach/combatCell) cells in each direction.
	combatCell = 40.0
)

// combatState is per-unit weapon bookkeeping. Not part of the protocol.
type combatState struct {
	target      protocol.EntityID // unit the weapon is aimed at (0 = none); always valid and in range after updateCombat
	cooldown    int32             // ticks until the weapon can fire again
	repath      int32             // ticks until a chase move may re-plan toward its moving target
	chaseTarget protocol.EntityID // target of the last chase move we inserted (0 = none)
	chaseFrom   mathx.Vec3        // where u was when it inserted that chase move
}

func (c *combatState) hashInto(u64 func(uint64), vec func(mathx.Vec3)) {
	u64(uint64(c.target)<<32 | uint64(uint32(c.cooldown)))
	u64(uint64(c.chaseTarget)<<32 | uint64(uint32(c.repath)))
	vec(c.chaseFrom)
}

// WeaponTarget returns the unit u's weapon is aimed at (0 = none). Read-only,
// for tools such as simbench's health checks.
func (u *Unit) WeaponTarget() protocol.EntityID { return u.combat.target }

// Projectile is a shot in flight. It homes on Target and damages it on
// arrival; if Target is gone it flies on to the last place it saw it and
// expires there without effect.
type Projectile struct {
	ID      protocol.ProjectileID
	Owner   protocol.PlayerID
	Shooter protocol.EntityID
	Target  protocol.EntityID
	Body    protocol.BodyID
	Pos     mathx.Vec3 // planet-local
	Aim     mathx.Vec3 // planet-local: Target's position last tick it existed
	Speed   float64    // world units per second
	Damage  float64
	Age     int32 // ticks in flight
}

// combatEntry is one unit in the target-search grid.
type combatEntry struct {
	key uint64 // gridKey(body, layer, cell)
	u   *Unit
}

// combatGrid is reusable scratch for target search: every live unit, sorted
// by (gridKey, ID). Same scheme as separation (avoidance.go) but with a cell
// sized for weapon ranges rather than unit radii.
type combatGrid struct {
	entries   []combatEntry
	maxRadius float64
}

func combatCellOf(p mathx.Vec3) (x, y, z int32) {
	return int32(math.Floor(p.X / combatCell)), int32(math.Floor(p.Y / combatCell)), int32(math.Floor(p.Z / combatCell))
}

// buildCombatGrid indexes every live unit by body, layer and cell.
func (w *World) buildCombatGrid() {
	g := &w.cgrid
	g.entries = g.entries[:0]
	g.maxRadius = 0
	for _, u := range w.Units {
		if u.Health <= 0 {
			continue
		}
		x, y, z := combatCellOf(u.Pos)
		g.entries = append(g.entries, combatEntry{key: gridKey(u.Body, u.Layer, x, y, z), u: u})
		g.maxRadius = math.Max(g.maxRadius, u.Def.Radius)
	}
	// Units are in ID order, so a stable sort by key gives (key, ID).
	slices.SortStableFunc(g.entries, func(a, b combatEntry) int { return cmp.Compare(a.key, b.key) })
}

// validTarget reports whether u's weapon may shoot t at all (ignoring range):
// an enemy, alive, on the same body, on a layer the weapon targets. Units in
// interplanetary transit (Body 0) are on no body: they neither shoot nor get shot.
func validTarget(u, t *Unit) bool {
	return t != nil && t != u && t.Owner != u.Owner && t.Health > 0 && t.Body == u.Body && t.Body != 0 &&
		slices.Contains(u.Def.Weapon.Targets, t.Layer)
}

// inRange reports whether t is within u's weapon range: 3D distance between
// centers at most Range + t's radius.
func inRange(u, t *Unit) bool {
	r := u.Def.Weapon.Range + t.Def.Radius
	return u.Pos.Sub(t.Pos).LenSq() <= r*r
}

// acquire returns the nearest valid enemy in u's weapon range, or nil. Ties
// in distance go to the lower ID. Only grid cells within reach are visited,
// one binary search per (target layer, x, y) column.
func (w *World) acquire(u *Unit) *Unit {
	g := &w.cgrid
	wp := &u.Def.Weapon
	n := int32(math.Ceil((wp.Range + g.maxRadius) / combatCell))
	cx, cy, cz := combatCellOf(u.Pos)
	var best *Unit
	bestD := math.Inf(1)
	for li, layer := range wp.Targets {
		if slices.Contains(wp.Targets[:li], layer) {
			continue // duplicate entry
		}
		for dx := -n; dx <= n; dx++ {
			for dy := -n; dy <= n; dy++ {
				lo := gridKey(u.Body, layer, cx+dx, cy+dy, cz-n)
				hi := gridKey(u.Body, layer, cx+dx, cy+dy, cz+n)
				j, _ := slices.BinarySearchFunc(g.entries, lo, func(e combatEntry, k uint64) int { return cmp.Compare(e.key, k) })
				for ; j < len(g.entries) && g.entries[j].key <= hi; j++ {
					t := g.entries[j].u
					if !validTarget(u, t) || !inRange(u, t) {
						continue
					}
					d := u.Pos.Sub(t.Pos).LenSq()
					if d < bestD || d == bestD && t.ID < best.ID {
						best, bestD = t, d
					}
				}
			}
		}
	}
	return best
}

// reloadTicks is the weapon's reload time in whole ticks (at least 1).
func reloadTicks(reload float64) int32 {
	return int32(max(1, math.Round(float64(reload*TickRate))))
}

// updateCombat runs once per tick before movement, in unit-ID order:
// executes attack orders (chasing out-of-range targets), picks each armed
// unit's target, and fires weapons that are ready.
//
// Targeting rules:
//   - OrderAttack: the ordered target, if in range; otherwise the unit chases
//     it (an OrderMove with Target set is inserted in front) and meanwhile
//     auto-targets whatever else is in range.
//   - Everything else (idle, moving, building, attack-moving): the nearest
//     valid enemy in range. A target is kept while it stays valid and in range.
//   - OrderAttackMove units hold position while they have a target
//     (updateMovement skips them) and move on when it is gone. Units on a
//     plain OrderMove keep moving and fire on the way.
func (w *World) updateCombat() {
	w.buildCombatGrid()
	for _, u := range w.Units {
		c := &u.combat
		if c.cooldown > 0 {
			c.cooldown--
		}
		if c.repath > 0 {
			c.repath--
		}
		if u.Health <= 0 {
			continue // dies at the end of this Step
		}
		forced := w.updateAttackOrder(u)
		if u.Def.Weapon.Range <= 0 || u.Built < 1 {
			c.target = 0
			continue
		}
		if forced != nil {
			c.target = forced.ID
		} else {
			lost := false
			if c.target != 0 {
				if t := w.Unit(c.target); !validTarget(u, t) || !inRange(u, t) {
					c.target, lost = 0, true
				}
			}
			if c.target == 0 && (lost || (w.tick+uint64(u.ID))%ScanInterval == 0) {
				if t := w.acquire(u); t != nil {
					c.target = t.ID
				}
			}
		}
		if c.target != 0 && c.cooldown == 0 {
			w.fire(u, w.Unit(c.target))
			c.cooldown = reloadTicks(u.Def.Weapon.Reload)
		}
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

// fire shoots u's weapon at t: a projectile, or instant damage for hitscan
// weapons (ProjectileSpeed 0).
func (w *World) fire(u, t *Unit) {
	wp := &u.Def.Weapon
	if wp.ProjectileSpeed <= 0 {
		t.Health -= wp.Damage
		return
	}
	w.nextProjID++
	w.Projectiles = append(w.Projectiles, Projectile{
		ID: w.nextProjID, Owner: u.Owner, Shooter: u.ID, Target: t.ID, Body: u.Body,
		Pos: u.Pos, Aim: t.Pos, Speed: wp.ProjectileSpeed, Damage: wp.Damage,
	})
}

// updateProjectiles moves every projectile one tick in ID order. A projectile
// homes in a straight line (planet-local, ignoring terrain) on its target's
// current position and damages it on arrival. Projectiles whose target is
// gone fly to its last position and vanish. The slice stays sorted by ID.
func (w *World) updateProjectiles() {
	keep := w.Projectiles[:0]
	for _, p := range w.Projectiles {
		p.Age++
		t := w.Unit(p.Target)
		if t != nil && t.Body != p.Body {
			t = nil
		}
		if t != nil {
			p.Aim = t.Pos
		}
		step := float64(p.Speed * TickDT)
		d := p.Aim.Sub(p.Pos)
		dist := d.Len()
		if dist <= step {
			if t != nil {
				t.Health -= p.Damage // overkill on an already-dying unit is fine
			}
			continue
		}
		if p.Age >= ProjectileLife {
			continue
		}
		p.Pos = p.Pos.Add(d.Scale(step / dist))
		keep = append(keep, p)
	}
	clear(w.Projectiles[len(keep):])
	w.Projectiles = keep
}

// removeDead deletes every unit with Health <= 0, at the end of Step, and
// drops what referred to them: other units' attack orders and chase moves
// on them, and weapon targets. Build orders on a destroyed construction site
// are ended by updateBuildOrder next tick (it already handles a missing
// target). Projectiles on the way fizzle (updateProjectiles). A dead
// commander is removed like any unit; updateGameOver (gameover.go) then
// eliminates its owner.
func (w *World) removeDead() {
	dead := w.deadScratch[:0]
	for _, u := range w.Units {
		if u.Health <= 0 {
			dead = append(dead, u.ID) // Units is sorted, so dead is too
			w.countLoss(u.Owner)
		}
	}
	w.deadScratch = dead
	if len(dead) == 0 {
		return
	}
	w.Units = slices.DeleteFunc(w.Units, func(u *Unit) bool { return u.Health <= 0 })
	isDead := func(id protocol.EntityID) bool {
		_, ok := slices.BinarySearch(dead, id)
		return id != 0 && ok
	}
	for _, u := range w.Units {
		for i := 0; i < len(u.Orders); {
			o := u.Orders[i]
			if (o.Kind == OrderAttack || o.Kind == OrderMove && o.Target != 0) && isDead(o.Target) {
				u.Orders = slices.Delete(u.Orders, i, i+1)
				if i == 0 {
					u.move = moveState{}
				}
				continue
			}
			i++
		}
		if len(u.Orders) == 0 {
			u.Orders = nil
		}
		if isDead(u.combat.target) {
			u.combat.target = 0
		}
		if isDead(u.combat.chaseTarget) {
			u.combat.chaseTarget = 0
		}
	}
}
