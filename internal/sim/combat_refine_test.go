package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// T15 combat refinements: target priority, sight-range engagement, kill
// attribution, eliminated players' projectiles, facing before firing.

// inSight reports whether t is within u's sight range (same measure as
// weapon range: 3D center distance, extended by t's radius).
func inSight(u, t *Unit) bool {
	r := u.Def.SightRange + t.Def.Radius
	return u.Pos.Sub(t.Pos).LenSq() <= r*r
}

// A tank with a closer enemy structure and a farther armed enemy unit in
// range shoots the armed unit; with the unit gone it falls back to the
// structure.
func TestPriorityArmedUnitOverCloserStructure(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 40, 0)) // lower ID and closer
	raider := spawn(t, w, defs.BotRaider, 2, at(w, base, -85, 0))
	if !inRange(tank, plant) || !inRange(tank, raider) {
		t.Fatal("setup: both targets should be in the tank's range")
	}
	if dp, dr := tank.Pos.Sub(plant.Pos).Len(), tank.Pos.Sub(raider.Pos).Len(); dp >= dr {
		t.Fatalf("setup: structure (%.1f) should be closer than the raider (%.1f)", dp, dr)
	}
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target != 0 }) {
		t.Fatal("tank found no target")
	}
	if tank.combat.target != raider.ID {
		t.Fatalf("tank aims at %d, want the armed raider %d (structure is %d)", tank.combat.target, raider.ID, plant.ID)
	}
	// Proof the rule can fail: with the raider gone the nearest valid target
	// (the structure) is chosen.
	w.removeUnit(raider.ID)
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target == plant.ID }) {
		t.Fatalf("tank did not fall back to the structure (target %d)", tank.combat.target)
	}
}

// Armed beats unarmed among units, regardless of distance and ID; equals go
// to the nearest.
func TestPriorityArmedOverUnarmedThenNearest(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 30, 0))
	far := spawn(t, w, defs.BotRaider, 2, at(w, base, 0, 90))
	near := spawn(t, w, defs.BotRaider, 2, at(w, base, 0, -60))
	w.buildCombatGrid()
	if got := w.acquire(tank); got != near {
		t.Fatalf("acquire = %v, want the nearer raider %d (fab %d, far raider %d)", got, near.ID, fab.ID, far.ID)
	}
	w.removeUnit(near.ID)
	w.buildCombatGrid()
	if got := w.acquire(tank); got != far {
		t.Fatalf("acquire = %v, want the remaining raider %d", got, far.ID)
	}
	w.removeUnit(far.ID)
	w.buildCombatGrid()
	if got := w.acquire(tank); got != fab {
		t.Fatalf("acquire = %v, want the fabricator %d", got, fab.ID)
	}
}

// A unit already shooting a low-priority target switches to an armed enemy
// that comes into range (at its next staggered scan).
func TestPriorityRetargetsToArmedUnit(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 60, 0))
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target == plant.ID }) {
		t.Fatal("setup: tank never targeted the structure")
	}
	scout := spawn(t, w, defs.BotRaider, 2, at(w, base, -90, 0))
	if !stepUntil(w, ScanInterval+1, func() bool { return tank.combat.target == scout.ID }) {
		t.Fatalf("tank kept shooting %d instead of the armed scout %d", tank.combat.target, scout.ID)
	}
}

// An idle tank walks to an enemy within sight (but out of weapon range),
// kills it and is idle again; an enemy beyond sight is left alone.
func TestIdleUnitEngagesWithinSight(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	near := spawn(t, w, defs.BotFabricator, 2, at(w, base, 120, 0))
	far := spawn(t, w, defs.BotFabricator, 2, at(w, base, -190, 0))
	if inRange(tank, near) || !inSight(tank, near) {
		t.Fatalf("setup: near target should be in sight but out of range (distance %.1f)", tank.Pos.Sub(near.Pos).Len())
	}
	if inSight(tank, far) {
		t.Fatal("setup: far target should be beyond sight")
	}
	start := tank.Pos
	if !stepUntil(w, 30*TickRate, gone(w, near)) {
		t.Fatalf("idle tank did not kill the enemy in sight (moved %.1f, orders %+v)", tank.Pos.Sub(start).Len(), tank.Orders)
	}
	if len(tank.Orders) != 0 {
		t.Errorf("tank should be idle after the kill: %+v", tank.Orders)
	}
	for range 10 * TickRate {
		w.Step(nil)
		if tank.combat.target == far.ID || len(tank.Orders) != 0 {
			t.Fatalf("tank went after the enemy beyond sight (orders %+v)", tank.Orders)
		}
	}
	if far.Health != far.Def.MaxHealth {
		t.Errorf("enemy beyond sight was damaged: %v", far.Health)
	}
	if moved := tank.Pos.Sub(start).Len(); moved > tank.Def.SightRange {
		t.Errorf("tank wandered %.1f from where it stood", moved)
	}
}

// An engagement ends when the target leaves the sight circle around where it
// started (a faster target outruns the chase): the unit is idle again and
// does not chase that target again.
func TestEngagementEndsWhenTargetLeavesSight(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.VehicleFabricator, 2, at(w, base, 120, 0)) // speed 30 > tank 22
	start := tank.Pos
	if !stepUntil(w, ScanInterval+1, func() bool { return len(tank.Orders) > 0 }) {
		t.Fatal("tank did not engage the fabricator in sight")
	}
	if o := tank.Orders[0]; o.Kind != OrderEngage || o.Target != fab.ID {
		t.Fatalf("engagement order %+v", o)
	}
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdMove, Units: []protocol.EntityID{fab.ID}, Body: 1, Pos: at(w, base, 450, 0)}})
	if !stepUntil(w, 30*TickRate, func() bool { return len(tank.Orders) == 0 }) {
		t.Fatalf("tank chased forever (moved %.1f)", tank.Pos.Sub(start).Len())
	}
	for range 10 * TickRate {
		w.Step(nil)
		if len(tank.Orders) != 0 {
			t.Fatalf("tank re-engaged a target that left its sight: %+v", tank.Orders)
		}
	}
	if moved := tank.Pos.Sub(start).Len(); moved > tank.Def.SightRange+5 {
		t.Errorf("chase not bounded: tank moved %.1f (sight %.0f)", moved, tank.Def.SightRange)
	}
}

// An attack-moving raider diverts to kill an enemy within sight off its path
// and then finishes the attack-move; a raider on a plain move along the same
// path does not divert and leaves it alive.
func TestAttackMoveDivertsWithinSight(t *testing.T) {
	run := func(kind protocol.CommandKind) (killed bool, raiderDone bool) {
		w, base := combatWorld()
		raider := spawn(t, w, defs.BotRaider, 1, base)
		fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 120, 88))
		dest := at(w, base, 300, 0)
		w.Step([]protocol.Command{{Player: 1, Kind: kind, Units: []protocol.EntityID{raider.ID}, Body: 1, Pos: dest}})
		minD := 1e9
		for range 60 * TickRate {
			w.Step(nil)
			if w.Unit(fab.ID) != nil {
				minD = min(minD, raider.Pos.Sub(fab.Pos).Len())
			}
			if len(raider.Orders) == 0 {
				break
			}
		}
		if kind == protocol.CmdMove && minD <= raider.Def.Weapon.Range+fab.Def.Radius {
			t.Fatalf("setup: plain-move path passes within weapon range (%.1f)", minD)
		}
		if kind == protocol.CmdMove && minD > raider.Def.SightRange+fab.Def.Radius {
			t.Fatalf("setup: path never comes within sight (%.1f)", minD)
		}
		got := raider.Pos.Norm().AngleTo(dest) * w.Bodies[0].Radius
		return w.Unit(fab.ID) == nil, len(raider.Orders) == 0 && got < 5
	}
	if killed, done := run(protocol.CmdAttackMove); !killed || !done {
		t.Errorf("attack-move: killed %v, reached destination %v; want both", killed, done)
	}
	if killed, done := run(protocol.CmdMove); killed || !done {
		t.Errorf("plain move: killed %v, reached destination %v; want false, true", killed, done)
	}
}

// Builders (the commander) don't wander off to fight when idle; they still
// shoot what is in range.
func TestIdleBuilderDoesNotEngage(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 120, 0))
	if inRange(c, fab) || !inSight(c, fab) {
		t.Fatal("setup: target should be in sight but out of range")
	}
	for range 5 * TickRate {
		w.Step(nil)
		if len(c.Orders) != 0 {
			t.Fatalf("idle commander engaged: %+v", c.Orders)
		}
	}
	// Proof: an armed non-builder in the same spot does engage.
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	if !stepUntil(w, ScanInterval+1, func() bool { return len(tank.Orders) > 0 }) {
		t.Fatal("idle tank did not engage the same target")
	}
}

// Kills are credited to the shooter's owner, for projectile and hitscan
// weapons, and show in the snapshot.
func TestKillAttribution(t *testing.T) {
	w, base := combatWorld()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, 60, 0))
	if tank.Def.Weapon.ProjectileSpeed <= 0 {
		t.Fatal("setup: tank should fire projectiles")
	}
	if !stepUntil(w, 20*TickRate, gone(w, fab)) {
		t.Fatal("fabricator survived")
	}
	if k1, k2, l2 := w.Players[0].Kills, w.Players[1].Kills, w.Players[1].Lost; k1 != 1 || k2 != 0 || l2 != 1 {
		t.Fatalf("after projectile kill: p1 kills %d, p2 kills %d, p2 lost %d; want 1, 0, 1", k1, k2, l2)
	}

	fighter := spawn(t, w, defs.AirFighter, 2, at(w, base, -200, 0))
	plane := spawn(t, w, defs.AirFabricator, 1, at(w, base, -200, 30))
	if fighter.Def.Weapon.ProjectileSpeed != 0 {
		t.Fatal("setup: fighter should be hitscan")
	}
	if !stepUntil(w, 20*TickRate, gone(w, plane)) {
		t.Fatal("air fabricator survived the fighter")
	}
	if k1, k2 := w.Players[0].Kills, w.Players[1].Kills; k1 != 1 || k2 != 1 {
		t.Fatalf("after hitscan kill: p1 kills %d, p2 kills %d; want 1, 1", k1, k2)
	}
	s := w.Snapshot()
	if s.Players[0].Kills != 1 || s.Players[1].Kills != 1 {
		t.Errorf("snapshot kills %d, %d; want 1, 1", s.Players[0].Kills, s.Players[1].Kills)
	}
}

// Only the lethal hit counts: overkill from a second shooter, and units
// destroyed by elimination, credit nobody.
func TestKillCreditsLethalHitOnly(t *testing.T) {
	w, base := combatWorld()
	u := spawn(t, w, defs.BotFabricator, 2, base)
	w.damage(u, u.Health/2, 1)
	if u.combat.killedBy != 0 {
		t.Fatalf("non-lethal hit recorded a killer: %d", u.combat.killedBy)
	}
	w.damage(u, u.Health, 1)
	w.damage(u, 100, 3) // overkill by someone else
	if u.combat.killedBy != 1 {
		t.Fatalf("killer %d, want 1 (the lethal hit)", u.combat.killedBy)
	}
	w.Step(nil)
	if w.Players[0].Kills != 1 {
		t.Fatalf("p1 kills %d, want 1", w.Players[0].Kills)
	}

	g := gameWorld(t)
	spawn(t, g, defs.BotRaider, 2, cmdr(g, 2).Pos.Norm())
	g.damage(cmdr(g, 2), cmdr(g, 2).Health, 1)
	g.Step(nil)
	if over, _, _ := g.GameOver(); !over {
		t.Fatal("setup: game should be over")
	}
	if k, l := g.Players[0].Kills, g.Players[1].Lost; k != 1 || l != 2 {
		t.Errorf("elimination: p1 kills %d, p2 lost %d; want 1 (the commander only), 2", k, l)
	}
}

// When a player is eliminated its projectiles in flight are removed, so they
// can no longer hurt anyone.
func TestEliminatedPlayersProjectilesDropped(t *testing.T) {
	w := gameWorld(t)
	c1, c2 := cmdr(w, 1), cmdr(w, 2)
	victim := spawn(t, w, defs.VehicleTank, 1, at(w, c1.Pos.Norm(), 300, 0))
	spawn(t, w, defs.VehicleTank, 2, at(w, victim.Pos.Norm(), 95, 0))
	owned := func(p protocol.PlayerID) int {
		n := 0
		for _, pr := range w.Projectiles {
			if pr.Owner == p {
				n++
			}
		}
		return n
	}
	if !stepUntil(w, 3*TickRate, func() bool { return owned(1) > 0 && owned(2) > 0 }) {
		t.Fatalf("setup: want projectiles from both players (p1 %d, p2 %d)", owned(1), owned(2))
	}
	c2.Health = 0
	w.Step(nil)
	if n := owned(2); n != 0 {
		t.Fatalf("eliminated player still has %d projectiles in flight", n)
	}
	hp := victim.Health
	for range 2 * TickRate {
		w.Step(nil)
	}
	if victim.Health < hp {
		t.Errorf("victim took damage after the shooter's owner was eliminated: %.0f -> %.0f", hp, victim.Health)
	}
	if !w.Players[0].Alive {
		t.Error("player 1 eliminated")
	}
}

// A stationary unit without a turret turns to face its target before firing; it does not fire
// while the target is outside its firing arc.
func TestTurnsToFaceBeforeFiring(t *testing.T) {
	w, base := combatWorld()
	bot := spawn(t, w, defs.BotRaider, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 2, at(w, base, -60, 0)) // behind: Forward is +x
	facing := func() float64 {
		up := bot.Pos.Norm()
		return bot.Forward.ProjectOnPlane(up).Norm().Dot(fab.Pos.Sub(bot.Pos).ProjectOnPlane(up).Norm())
	}
	if f := facing(); f > -0.9 {
		t.Fatalf("setup: target should be behind the bot (facing %.2f)", f)
	}
	fired := false
	for range 2 * TickRate {
		w.Step(nil)
		if len(w.Projectiles) > 0 {
			fired = true
			break
		}
		if bot.combat.cooldown != 0 {
			t.Fatal("cooldown started without a shot")
		}
	}
	if !fired {
		t.Fatalf("bot never fired (facing %.2f, target %d)", facing(), bot.combat.target)
	}
	if f := facing(); f < FireArcCos-1e-9 {
		t.Errorf("fired while facing %.2f away from the target (want >= %.2f)", f, FireArcCos)
	}
}

// Same engagement scenario twice gives the same state; new state is hashed.
func TestCombatRefineDeterminism(t *testing.T) {
	setup := func() *World {
		w, base := combatWorld()
		for i := range 12 {
			spawn(t, w, defs.VehicleTank, 1, at(w, base, float64(i%4)*12, float64(i/4)*12))
			spawn(t, w, defs.BotRaider, 2, at(w, base, 160+float64(i%4)*12, float64(i/4)*12))
		}
		return w
	}
	run := func() (uint64, int, int) {
		w := setup()
		for range 900 {
			w.Step(nil)
		}
		return w.Hash(), w.Players[0].Kills, w.Players[1].Kills
	}
	h1, k1, j1 := run()
	h2, k2, j2 := run()
	if h1 != h2 || k1 != k2 || j1 != j2 {
		t.Fatalf("diverged: %x %d/%d vs %x %d/%d", h1, k1, j1, h2, k2, j2)
	}
	if k1+j1 == 0 {
		t.Fatal("idle armies within sight of each other never fought")
	}

	w := setup()
	stepUntil(w, 200, func() bool {
		for _, u := range w.Units {
			if len(u.Orders) > 0 && u.Orders[0].Kind == OrderEngage {
				return true
			}
		}
		return false
	})
	var eng *Unit
	for _, u := range w.Units {
		if len(u.Orders) > 0 && u.Orders[0].Kind == OrderEngage {
			eng = u
			break
		}
	}
	if eng == nil {
		t.Fatal("no unit engaged")
	}
	h := w.Hash()
	eng.combat.engageFrom.X += 1e-9
	if w.Hash() == h {
		t.Error("engagement origin not in the state digest")
	}
	eng.combat.engageFrom.X -= 1e-9
	w.Players[0].Kills++
	if w.Hash() == h {
		t.Error("kills not in the state digest")
	}
}
