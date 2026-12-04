package sim

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// combatWorld is an all-land world with no units (no commanders), and a base
// direction to place things around.
func combatWorld() (*World, mathx.Vec3) {
	w := New(DefaultConfig())
	allLand(w)
	clearUnits(w)
	return w, mathx.V3(0.3, 0.8, 0.5).Norm()
}

func spawn(t testing.TB, w *World, id protocol.DefID, owner protocol.PlayerID, dir mathx.Vec3) *Unit {
	t.Helper()
	u := w.SpawnUnit(defs.Get(id), owner, 1, dir)
	if u == nil {
		t.Fatalf("spawn %s failed", id)
	}
	return u
}

// at returns the direction a surface offset (x, y) from base, in base's
// tangent frame (x along defaultForward).
func at(w *World, base mathx.Vec3, x, y float64) mathx.Vec3 {
	d := math.Hypot(x, y)
	if d == 0 {
		return base
	}
	e1 := defaultForward(base)
	e2 := base.Cross(e1)
	dir, _ := advance(base, e1.Scale(x/d).Add(e2.Scale(y/d)), d/w.Bodies[0].Radius)
	return dir
}

func attack(w *World, u *Unit, target *Unit, appendIt bool) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdAttack, Units: []protocol.EntityID{u.ID}, Target: target.ID, Append: appendIt}})
}

func gone(w *World, u *Unit) func() bool { return func() bool { return w.Unit(u.ID) == nil } }

func TestTurretKillsBot(t *testing.T) {
	w, base := combatWorld()
	turret := spawn(t, w, defs.DefenseTurret, 1, base)
	bot := spawn(t, w, defs.BotRaider, 2, at(w, base, 100, 0))
	if !inRange(turret, bot) || inRange(bot, turret) || inSight(bot, turret) {
		t.Fatalf("setup: turret should outrange the bot and be beyond its sight (distance %.1f)", turret.Pos.Sub(bot.Pos).Len())
	}
	sawProjectile := false
	ok := stepUntil(w, 6*TickRate, func() bool {
		sawProjectile = sawProjectile || len(w.Snapshot().Projectiles) > 0
		return w.Unit(bot.ID) == nil
	})
	if !ok {
		t.Fatalf("bot survived 6 s (health %.0f)", bot.Health)
	}
	if !sawProjectile {
		t.Error("turret killed the bot without any projectile in the snapshot")
	}
	if turret.Health != turret.Def.MaxHealth {
		t.Errorf("turret took damage from an out-of-range bot: %v", turret.Health)
	}
}

// A fighter (air-only weapon) ignores a land unit in range, but does shoot an
// air unit at the same distance.
func TestAirOnlyWeaponIgnoresLand(t *testing.T) {
	w, base := combatWorld()
	fighter := spawn(t, w, defs.AirFighter, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 20, 0))
	if d := fighter.rangePos().Sub(fab.Pos).Len(); d > fighter.Def.Weapon.Range {
		t.Fatalf("setup: land target at %.1f is out of range anyway", d)
	}
	for range 5 * TickRate {
		w.Step(nil)
		if fighter.combat.target != 0 {
			t.Fatalf("fighter targeted %d", fighter.combat.target)
		}
	}
	if fab.Health != fab.Def.MaxHealth {
		t.Fatalf("land unit damaged by an air-only weapon: %v", fab.Health)
	}
	// Proof the test can fail: an enemy air unit nearby is shot.
	plane := spawn(t, w, defs.AirFabricator, 2, at(w, base, 0, 30))
	stepUntil(w, 2*TickRate, func() bool { return plane.Health < plane.Def.MaxHealth })
	if plane.Health >= plane.Def.MaxHealth {
		t.Fatal("fighter did not shoot an air unit in range")
	}
}

// Surface-only weapons (tank, turret) never target or hit air, even directly
// overhead, but do shoot a land unit next to it.
func TestLandWeaponNeverHitsAir(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	turret := spawn(t, w, defs.DefenseTurret, 1, at(w, base, -15, 0))
	plane := spawn(t, w, defs.AirFabricator, 2, at(w, base, 5, 0))
	if !inRange(tank, plane) || !inRange(turret, plane) {
		t.Fatal("setup: plane should be within weapon range")
	}
	check := func() {
		for _, p := range w.Projectiles {
			if p.Target == plane.ID {
				t.Fatalf("projectile %d aimed at an air unit", p.ID)
			}
		}
	}
	for range 5 * TickRate {
		w.Step(nil)
		check()
	}
	if plane.Health != plane.Def.MaxHealth {
		t.Fatalf("air unit damaged by surface weapons: %v", plane.Health)
	}
	// Proof: a land unit just as close gets shot.
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 10, 10))
	stepUntil(w, 3*TickRate, func() bool { check(); return fab.Health < fab.Def.MaxHealth })
	if fab.Health >= fab.Def.MaxHealth {
		t.Fatal("surface weapons did not shoot a land unit in range")
	}
}

// An attack-moving unit stops at weapon range when it meets an enemy, holds
// until the enemy is dead, then carries on to its destination.
func TestAttackMoveStopsToFightThenResumes(t *testing.T) {
	w, base := combatWorld()
	raider := spawn(t, w, defs.BotRaider, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 150, 0))
	dest := at(w, base, 300, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{raider.ID}, Body: 1, Pos: dest}})
	if len(raider.Orders) != 1 || raider.Orders[0].Kind != OrderAttackMove {
		t.Fatalf("attack-move not accepted: %+v", raider.Orders)
	}
	if !stepUntil(w, 15*TickRate, func() bool { return raider.combat.target == fab.ID }) {
		t.Fatal("raider never engaged the fabricator on its way")
	}
	d := raider.Pos.Sub(fab.Pos).Len()
	if d > raider.Def.Weapon.Range+fab.Def.Radius || d < raider.Def.Weapon.Range/2 {
		t.Errorf("engaged at distance %.1f, want just inside range %.0f", d, raider.Def.Weapon.Range)
	}
	held := raider.Pos
	for range TickRate {
		w.Step(nil)
		if w.Unit(fab.ID) == nil {
			break
		}
		if raider.Pos.Sub(held).Len() > 0.01 {
			t.Fatalf("raider kept moving while engaged (moved %.2f)", raider.Pos.Sub(held).Len())
		}
	}
	if len(raider.Orders) != 1 || raider.Orders[0].Kind != OrderAttackMove {
		t.Fatalf("engaging dropped the attack-move: %+v", raider.Orders)
	}
	if !stepUntil(w, 30*TickRate, gone(w, fab)) {
		t.Fatalf("fabricator survived (health %.0f)", fab.Health)
	}
	if !stepUntil(w, 30*TickRate, func() bool { return len(raider.Orders) == 0 }) {
		t.Fatal("raider did not finish its attack-move after the fight")
	}
	if got := raider.Pos.Norm().AngleTo(dest) * w.Bodies[0].Radius; got > 5 {
		t.Errorf("raider stopped %.1f from its destination", got)
	}
}

// OrderAttack on an out-of-range target chases it, re-planning when it moves,
// and kills it.
func TestAttackOrderChasesTarget(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 300, 0))
	start, fabStart := tank.Pos, fab.Pos
	if inRange(tank, fab) {
		t.Fatal("setup: target should start out of range")
	}
	attack(w, tank, fab, false)
	if !tank.isChase() || tank.Orders[1].Kind != OrderAttack || tank.Orders[1].Target != fab.ID {
		t.Fatalf("attack order should chase: %+v", tank.Orders)
	}
	// The target runs further away; the chase must follow.
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdMove, Units: []protocol.EntityID{fab.ID}, Body: 1, Pos: at(w, base, 420, 0)}})
	replanned := false
	if !stepUntil(w, 60*TickRate, func() bool {
		if tank.isChase() && tank.Orders[0].Pos.Sub(fabStart).Len() > 50 {
			replanned = true
		}
		return w.Unit(fab.ID) == nil
	}) {
		t.Fatalf("target survived the chase (tank moved %.0f, health %.0f, orders %+v)",
			tank.Pos.Sub(start).Len(), fab.Health, tank.Orders)
	}
	if !replanned {
		t.Error("chase never re-planned toward the moving target")
	}
	if moved := tank.Pos.Sub(start).Len(); moved < 200 {
		t.Errorf("tank only moved %.0f; it should have chased", moved)
	}
	if len(tank.Orders) != 0 {
		t.Errorf("orders left after the kill: %+v", tank.Orders)
	}
}

// A dead unit is removed at the end of the tick, and other units' attack
// orders (and chase moves) on it are dropped, leaving their other orders.
func TestDeadUnitRemovedAndOrdersCleared(t *testing.T) {
	w, base := combatWorld()
	tankA := spawn(t, w, defs.VehicleTank, 1, base)
	tankB := spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 15))
	raider := spawn(t, w, defs.BotRaider, 1, at(w, base, -200, 0))
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 40, 0))
	fab.Health = 1

	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{tankA.ID, tankB.ID}, Target: fab.ID},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{raider.ID}, Body: 1, Pos: at(w, base, -300, 0)},
		{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{raider.ID}, Target: fab.ID, Append: true},
	})
	if len(raider.Orders) != 2 || raider.Orders[1].Kind != OrderAttack {
		t.Fatalf("setup: raider orders %+v", raider.Orders)
	}
	if !stepUntil(w, 3*TickRate, gone(w, fab)) {
		t.Fatal("fabricator not killed")
	}
	if slices.Contains(w.Units, fab) {
		t.Fatal("dead unit still in World.Units")
	}
	for _, u := range w.Units {
		for _, o := range u.Orders {
			if o.Target == fab.ID {
				t.Errorf("unit %d still has an order on the dead unit: %+v", u.ID, o)
			}
		}
		if u.combat.target == fab.ID {
			t.Errorf("unit %d still aims at the dead unit", u.ID)
		}
	}
	if len(raider.Orders) != 1 || raider.Orders[0].Kind != OrderMove {
		t.Errorf("raider should keep its move order: %+v", raider.Orders)
	}
	for _, s := range w.Snapshot().Units {
		if s.ID == fab.ID {
			t.Error("dead unit in snapshot")
		}
	}
}

// A dead commander is removed cleanly and the sim keeps running (game over is
// a separate task).
func TestDeadCommanderRemoved(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 1)
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, c.Pos.Norm(), 50, 0))
	c.Health = 50
	if !stepUntil(w, 5*TickRate, gone(w, c)) {
		t.Fatalf("commander survived (health %.0f)", c.Health)
	}
	if tank.Health >= tank.Def.MaxHealth {
		t.Error("the commander should have shot back before dying")
	}
	for range 5 * TickRate {
		w.Step(nil)
	}
	if w.Unit(w.Players[1].Commander) != nil {
		t.Error("dead commander came back")
	}
	_ = w.Snapshot()
}

// Structures under construction can be damaged and destroyed.
func TestConstructionSiteCanBeKilled(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	site := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 80, 0))
	site.Built, site.Health = 0, 1
	if !inRange(tank, site) {
		t.Fatal("setup: site should be in range")
	}
	if !stepUntil(w, 3*TickRate, gone(w, site)) {
		t.Fatal("construction site not destroyed")
	}
	if tank.combat.target != 0 {
		t.Errorf("tank still aims at %d", tank.combat.target)
	}
}

// battle sets up two armies of n units each facing each other, attack-moving
// through one another.
func battle(t testing.TB, n int) *World {
	w, base := combatWorld()
	kinds := []protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.BotHeavy, defs.VehicleScout, defs.AirFighter}
	side := int(math.Ceil(math.Sqrt(float64(n))))
	var ids [3][]protocol.EntityID
	for p := protocol.PlayerID(1); p <= 2; p++ {
		sign := float64(2*int(p) - 3) // -1, +1
		for i := range n {
			x := sign * (60 + float64(i/side)*12)
			y := (float64(i%side) - float64(side)/2) * 12
			u := spawn(t, w, kinds[i%len(kinds)], p, at(w, base, x, y))
			ids[p] = append(ids[p], u.ID)
		}
	}
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdAttackMove, Units: ids[1], Body: 1, Pos: at(w, base, 250, 0)},
		{Player: 2, Kind: protocol.CmdAttackMove, Units: ids[2], Body: 1, Pos: at(w, base, -250, 0)},
	})
	return w
}

func TestCombatDeterminism(t *testing.T) {
	run := func() (uint64, int, bool) {
		w := battle(t, 30)
		sawProjectiles := false
		for range 600 {
			w.Step(nil)
			sawProjectiles = sawProjectiles || len(w.Projectiles) > 0
		}
		return w.Hash(), len(w.Units), sawProjectiles
	}
	h1, n1, p1 := run()
	h2, n2, _ := run()
	if h1 != h2 || n1 != n2 {
		t.Fatalf("same battle diverged: %x (%d units) vs %x (%d units)", h1, n1, h2, n2)
	}
	if n1 >= 60 || !p1 {
		t.Fatalf("battle had no effect (%d of 60 units left, projectiles %v)", n1, p1)
	}

	// The hash covers projectiles and weapon state.
	w := battle(t, 30)
	stepUntil(w, 200, func() bool { return len(w.Projectiles) > 0 })
	if len(w.Projectiles) == 0 {
		t.Fatal("no projectiles to test the hash with")
	}
	h := w.Hash()
	w.Projectiles[0].Pos.X += 1e-9
	if w.Hash() == h {
		t.Error("projectile position not in the hash")
	}
	w.Projectiles[0].Pos.X -= 1e-9
	w.Units[0].combat.cooldown++
	if w.Hash() == h {
		t.Error("weapon cooldown not in the hash")
	}
}

func TestSnapshotProjectiles(t *testing.T) {
	w, base := combatWorld()
	turret := spawn(t, w, defs.DefenseTurret, 1, base)
	bot := spawn(t, w, defs.BotFabricator, 2, at(w, base, 100, 0))
	stepUntil(w, ScanInterval, func() bool { return len(w.Projectiles) > 0 }) // scans are staggered
	s := w.Snapshot()
	if len(s.Projectiles) != 1 {
		t.Fatalf("want 1 projectile after the first shot, got %+v", s.Projectiles)
	}
	p := s.Projectiles[0]
	if p.Owner != turret.Owner || p.Body != 1 || p.Target != bot.ID || p.ID == 0 {
		t.Errorf("projectile state %+v", p)
	}
	if d0, d := turret.Pos.Sub(bot.Pos).Len(), p.Pos.Sub(bot.Pos).Len(); d >= d0 {
		t.Errorf("projectile did not move toward its target (%.1f -> %.1f)", d0, d)
	}
	w.Projectiles[0].Pos.X = 12345 // snapshots share no memory with the World
	if s.Projectiles[0].Pos.X == 12345 {
		t.Error("snapshot aliases World.Projectiles")
	}
}

// BenchmarkBattle500 runs 250 vs 250 mixed units attack-moving through each
// other; each op is 200 ticks of a fresh battle. Reports ms per tick (mean
// and worst).
func BenchmarkBattle500(b *testing.B) {
	const ticks = 200
	var total, worst time.Duration
	left := 0
	for b.Loop() {
		b.StopTimer()
		w := battle(b, 250)
		b.StartTimer()
		for range ticks {
			t0 := time.Now()
			w.Step(nil)
			dt := time.Since(t0)
			total += dt
			worst = max(worst, dt)
		}
		left = len(w.Units)
	}
	b.ReportMetric(float64(left), "units-left")
	b.ReportMetric(float64(total.Microseconds())/1000/float64(b.N*ticks), "ms/tick")
	b.ReportMetric(float64(worst.Microseconds())/1000, "worst-ms/tick")
}
