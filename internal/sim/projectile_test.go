package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// flatWorld is combatWorld on a perfectly round all-land planet (ground at
// radius 505), so shot geometry doesn't depend on hills.
func flatWorld() (*World, mathx.Vec3) {
	w, base := combatWorld()
	pl := w.Bodies[0].Terrain
	for i := range pl.Heights {
		pl.Heights[i] = 505
	}
	return w, base
}

// shotByID returns the projectile with id, or nil once it has hit or expired.
func shotByID(w *World, id protocol.ProjectileID) *Projectile {
	for i := range w.Projectiles {
		if w.Projectiles[i].ID == id {
			return &w.Projectiles[i]
		}
	}
	return nil
}

// firstShot steps until a projectile exists (at most max ticks) and returns its ID.
func firstShot(t *testing.T, w *World, max int) protocol.ProjectileID {
	t.Helper()
	if !stepUntil(w, max, func() bool { return len(w.Projectiles) > 0 }) {
		t.Fatal("no shot was fired")
	}
	return w.Projectiles[0].ID
}

// A shot starts at the turret's barrel tip (its Muzzle: 6.3 up, 7.5 toward
// the target), not at the turret's base.
func TestShotSpawnsAtMuzzle(t *testing.T) {
	w, base := flatWorld()
	turret := spawn(t, w, defs.DefenseTurret, 1, base)
	bot := spawn(t, w, defs.BotFabricator, 2, at(w, base, 100, 0))
	w.buildCombatGrid()
	w.fire(turret, bot)
	if len(w.Projectiles) != 1 {
		t.Fatalf("want 1 projectile, got %d", len(w.Projectiles))
	}
	p := w.Projectiles[0]
	up := turret.Pos.Norm()
	toward := bot.Pos.Sub(turret.Pos).ProjectOnPlane(up).Norm()
	m := turret.Def.Weapon.Muzzle
	want := turret.Pos.Add(up.Scale(m.Height)).Add(toward.Scale(m.Forward))
	if !p.Pos.ApproxEq(want, 1e-9) {
		t.Fatalf("shot spawned at %v, want the muzzle %v", p.Pos, want)
	}
	if h := p.Pos.Len() - turret.Pos.Len(); h < 6 {
		t.Errorf("shot spawned %.2f above the turret's base, want the turret head (~6.3)", h)
	}

	// The commander fires from its right arm: offset to the right of its
	// facing, not from its center.
	cmd := spawn(t, w, defs.Commander, 1, at(w, base, -100, 0))
	w.buildCombatGrid()
	w.fire(cmd, bot)
	q := w.Projectiles[1].Pos
	cup := cmd.Pos.Norm()
	right := cup.Cross(cmd.bodyFacing(cup))
	if side := q.Sub(cmd.Pos).Dot(right); math.Abs(side-cmd.Def.Weapon.Muzzle.Side) > 1e-9 {
		t.Errorf("commander shot %.2f to the right of its center, want the arm gun at %.2f", side, cmd.Def.Weapon.Muzzle.Side)
	}
}

// Shots are led, not homed: a target that keeps its velocity is hit, one
// that turns back after the shot is fired is missed.
func TestShotLeadsButDoesNotHome(t *testing.T) {
	for _, dodge := range []bool{false, true} {
		w, base := flatWorld()
		tank := spawn(t, w, defs.VehicleTank, 1, base)
		fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 85, -60))
		far, back := at(w, base, 85, 200), at(w, base, 85, -200)
		move(w, fab, far, false)
		id := firstShot(t, w, 3*TickRate)
		if dodge {
			move(w, fab, back, false)
		}
		stepUntil(w, 2*TickRate, func() bool { return shotByID(w, id) == nil })
		if shotByID(w, id) != nil {
			t.Fatal("shot still flying after 2 s")
		}
		hit := fab.Health < fab.Def.MaxHealth
		if hit == dodge {
			t.Errorf("dodge=%v: target hit=%v (health %.0f); a led shot should hit a steady target and miss one that turns back", dodge, hit, fab.Health)
		}
		_ = tank
	}
}

// The first enemy along the line takes the shot, even if it wasn't the
// target; a friendly unit in the same spot is passed through.
func TestShotHitsFirstEnemyPassesFriends(t *testing.T) {
	for _, friendly := range []bool{false, true} {
		w, base := flatWorld()
		turret := spawn(t, w, defs.DefenseTurret, 1, base)
		raider := spawn(t, w, defs.BotRaider, 2, at(w, base, 100, 0)) // armed: the turret's preferred target
		owner := protocol.PlayerID(2)
		if friendly {
			owner = 1
		}
		blocker := spawn(t, w, defs.BotFabricator, owner, at(w, base, 55, 0))
		id := firstShot(t, w, 2*TickRate)
		if p := shotByID(w, id); p.Target != raider.ID {
			t.Fatalf("turret fired at %d, want the raider %d", p.Target, raider.ID)
		}
		stepUntil(w, 2*TickRate, func() bool { return shotByID(w, id) == nil })
		blocked := blocker.Health < blocker.Def.MaxHealth
		raiderHit := raider.Health < raider.Def.MaxHealth
		if friendly && (blocked || !raiderHit) {
			t.Errorf("friendly in the way: friendly hit=%v, raider hit=%v; want the shot to pass through to the raider", blocked, raiderHit)
		}
		if !friendly && (!blocked || raiderHit) {
			t.Errorf("enemy in the way: blocker hit=%v, raider hit=%v; want the blocker to take the shot", blocked, raiderHit)
		}
		_ = turret
	}
}

// A shot that hits nothing flies max(range, distance to its aim) +
// ProjectileMargin, then expires, following the surface at its height.
func TestShotExpiresAtMaxRange(t *testing.T) {
	w, base := flatWorld()
	const r, rng, speed = 600.0, 80.0, 100.0 // far above any ground
	start := base.Scale(r)
	aim := at(w, base, 50, 0).Scale(r)
	p := Projectile{ID: 1, Owner: 1, Body: 1, Pos: start, Aim: aim, Speed: speed, Damage: 1, Layers: layerMask([]protocol.Layer{protocol.LayerLand})}
	p.plan(rng)
	w.Projectiles = append(w.Projectiles, p)
	w.nextProjID = 1
	step := speed * TickDT
	ticks := 0
	for len(w.Projectiles) > 0 && ticks < ProjectileLife {
		w.updateProjectiles()
		ticks++
		if len(w.Projectiles) > 0 {
			if d := math.Abs(w.Projectiles[0].Pos.Len() - r); d > 1e-6 {
				t.Fatalf("tick %d: shot left its height by %v (it should follow the surface)", ticks, d)
			}
		}
	}
	flown := float64(ticks) * step
	if want := rng + ProjectileMargin; flown < want || flown > want+step {
		t.Errorf("shot expired after %.1f units, want %.1f (within one step of %.1f)", flown, want, step)
	}
}

// A surface-only weapon's shot passes under an enemy aircraft on its line; a
// weapon that targets air hits it.
func TestLandShotIgnoresAirInPath(t *testing.T) {
	w, base := flatWorld()
	plane := spawn(t, w, defs.AirFabricator, 2, at(w, base, 50, 0))
	w.buildCombatGrid()
	c := hitCenter(plane)
	side := defaultForward(c.Norm())
	a, b := c.Sub(side.Scale(20)), c.Add(side.Scale(20))
	if hit, _ := w.traceHit(1, 1, uint8(defs.Get(defs.VehicleTank).Weapon.TargetLayers), a, b); hit != nil {
		t.Fatalf("tank shot hit %d (%s) in the air", hit.ID, hit.Def.ID)
	}
	if hit, _ := w.traceHit(1, 1, uint8(defs.Get(defs.NavalFrigate).Weapon.TargetLayers), a, b); hit != plane {
		t.Fatalf("frigate shot (targets air) hit %v, want the plane", hit)
	}
	if hit, _ := w.traceHit(1, 2, uint8(defs.Get(defs.NavalFrigate).Weapon.TargetLayers), a, b); hit != nil {
		t.Fatalf("the plane's own team hit it: %v", hit)
	}

	// End to end: a tank shooting a land unit under the plane's path never
	// damages the plane.
	spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 90, 0))
	stepUntil(w, 5*TickRate, func() bool { return fab.Health < fab.Def.MaxHealth })
	if fab.Health >= fab.Def.MaxHealth {
		t.Fatal("tank never hit the land unit")
	}
	if plane.Health != plane.Def.MaxHealth {
		t.Errorf("land-only shots damaged an aircraft: %v", plane.Health)
	}
}

// Hitscan weapons hit the first enemy on the line too.
func TestHitscanHitsFirstEnemyOnLine(t *testing.T) {
	w, base := flatWorld()
	fighter := spawn(t, w, defs.AirFighter, 1, base)
	near := spawn(t, w, defs.AirFabricator, 2, at(w, base, 30, 0))
	far := spawn(t, w, defs.AirBomber, 2, at(w, base, 60, 0))
	w.buildCombatGrid()
	w.fire(fighter, far)
	if near.Health >= near.Def.MaxHealth || far.Health != far.Def.MaxHealth {
		t.Errorf("hitscan at the far bomber: near %.0f/%.0f, far %.0f/%.0f; want the nearer enemy hit", near.Health, near.Def.MaxHealth, far.Health, far.Def.MaxHealth)
	}
}

// Identical runs give identical hashes, and the new projectile and velocity
// state is in the hash.
func TestProjectileDeterminism(t *testing.T) {
	run := func() []uint64 {
		w, base := combatWorld()
		for i := range 6 {
			spawn(t, w, defs.VehicleTank, 1, at(w, base, float64(i*12), 0))
			spawn(t, w, defs.BotRaider, 2, at(w, base, float64(i*12), 110))
		}
		var hs []uint64
		for range 15 * TickRate {
			w.Step(nil)
			hs = append(hs, w.Hash())
		}
		return hs
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("tick %d: hashes differ", i)
		}
	}

	w, base := flatWorld()
	spawn(t, w, defs.DefenseTurret, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 100, 0))
	firstShot(t, w, 2*TickRate)
	for name, poke := range map[string]func(){
		"Life":    func() { w.Projectiles[0].Life++ },
		"ToAim":   func() { w.Projectiles[0].ToAim++ },
		"RadStep": func() { w.Projectiles[0].RadStep += 1e-9 },
		"Axis":    func() { w.Projectiles[0].Axis.X += 1e-9 },
		"vel":     func() { fab.combat.vel.X += 1e-9 },
	} {
		save := *fab
		saveP := w.Projectiles[0]
		h := w.Hash()
		poke()
		if w.Hash() == h {
			t.Errorf("%s is not in Hash()", name)
		}
		*fab, w.Projectiles[0] = save, saveP
	}
}
