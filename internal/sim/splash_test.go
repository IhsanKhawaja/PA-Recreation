package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// R2b: splash damage, artillery arcs and bursts, and the counters that need
// them (docs/PA_UNITS.md, R2).

// Splash is full close to the impact, falls off to nothing at its radius and
// spares friends, the unit that took the hit, and layers the weapon can't hit.
func TestSplash(t *testing.T) {
	w, base := flatWorld()
	near := spawn(t, w, defs.VehicleTank, 2, base)
	mid := spawn(t, w, defs.VehicleTank, 2, at(w, base, 14, 0))
	far := spawn(t, w, defs.VehicleTank, 2, at(w, base, 40, 0))
	friend := spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 8))
	plane := spawn(t, w, defs.AirBomber, 2, at(w, base, 0, 0))
	wp := &defs.Weapon{Damage: 1, Range: 50, Splash: 100, SplashRadius: 16, SplashFull: 2, TargetLayers: protocol.MaskOf(protocol.LayerLand)}
	w.buildCombatGrid()
	w.splash(wp, 1, hitCenter(near), nil, 1, 1, 0)
	lost := func(u *Unit) float64 { return u.Def.MaxHealth - u.Health }
	if lost(near) != 100 {
		t.Errorf("the unit at the impact lost %v, want all 100", lost(near))
	}
	d := hitCenter(mid).Sub(hitCenter(near)).Len() - mid.Def.Radius
	if want := 100 * (16 - d) / 14; math.Abs(lost(mid)-want) > 1e-9 || want < 20 || want > 80 {
		t.Errorf("%.1f away: lost %v, want %v", d, lost(mid), want)
	}
	if lost(far) != 0 || lost(friend) != 0 || lost(plane) != 0 {
		t.Errorf("splash hurt out of range %v, a friend %v, the air %v", lost(far), lost(friend), lost(plane))
	}
	w.splash(wp, 1, hitCenter(near), near, 1, 1, 0)
	if lost(near) != 100 {
		t.Errorf("splash hit the unit that took the direct hit again (%v)", lost(near))
	}
}

// A Lobber's shell climbs, flies over an enemy standing in the way, comes
// down on its target, and hurts the enemy right next to it.
func TestLobbedShellFliesOver(t *testing.T) {
	w, base := flatWorld()
	lob := spawn(t, w, defs.BotHeavy, 1, base)
	target := spawn(t, w, defs.VehicleTank, 2, at(w, base, 130, 0))
	blocker := spawn(t, w, defs.VehicleTank, 2, at(w, base, 65, 0))
	w.buildCombatGrid()
	w.fire(lob, target)
	id, top := w.Projectiles[0].ID, 0.0
	for range 4 * TickRate {
		w.updateProjectiles()
		p := shotByID(w, id)
		if p == nil {
			break
		}
		top = math.Max(top, p.Pos.Len()-505)
	}
	if want := 0.25 * 130; math.Abs(top-want) > 8 {
		t.Errorf("the shell peaked %.1f up, want about %.1f", top, want)
	}
	if blocker.Health < blocker.Def.MaxHealth {
		t.Error("the shell hit the tank it should have flown over")
	}
	if lost := target.Def.MaxHealth - target.Health; lost != lob.Def.Weapon.Damage {
		t.Errorf("the target lost %v, want %v", lost, lob.Def.Weapon.Damage)
	}
}

// A bomber drops its whole stick of bombs a few ticks apart, then reloads.
func TestBurst(t *testing.T) {
	wp := defs.Get(defs.AirBomber).Weapon
	var left int32
	var gaps []int32
	for range wp.Burst + 1 {
		gaps = append(gaps, nextShot(&wp, &left))
	}
	gap, reload := reloadTicks(wp.BurstGap), reloadTicks(wp.Reload)
	for i, g := range gaps {
		want := gap
		if i == wp.Burst-1 {
			want = reload
		}
		if g != want {
			t.Errorf("after shot %d: %d ticks, want %d", i+1, g, want)
		}
	}
	if dps := wp.DPS(); math.Abs(dps-450/(4.25+5*0.15)) > 1e-9 {
		t.Errorf("DPS %v", dps)
	}
}

// A bomber whose target is gone before the last bomb has a whole stick again
// after the time of a reload, and not before.
func TestBurstCutShortReloads(t *testing.T) {
	w, base := flatWorld()
	b := spawn(t, w, defs.AirBomber, 1, base)
	b.combat.burst = 2 // four of six bombs dropped, then nothing left to bomb
	w.Step(nil)
	wp := &b.Def.Weapon
	for range reloadTicks(wp.Reload) - 2 {
		w.Step(nil)
	}
	if b.combat.burst != 2 {
		t.Fatalf("burst %d before the reload's time is over", b.combat.burst)
	}
	w.Step(nil)
	if b.combat.burst != 0 {
		t.Fatalf("burst %d after a reload's time", b.combat.burst)
	}
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -80, 0))
	w.Players[0].Energy.Stored = 1e5
	spawn(t, w, defs.MetalExtractor, 2, at(w, base, 10, 0))
	shots := 0
	for range 2 * TickRate {
		before := w.nextProjID
		w.Step(nil)
		shots += int(w.nextProjID - before)
	}
	if shots != wp.Burst {
		t.Errorf("%d bombs on the next target, want a full stick of %d", shots, wp.Burst)
	}
}

// A shell whose target has moved away bursts on the ground and hurts what
// stands there.
func TestMissedShellBurstsOnTheGround(t *testing.T) {
	w, base := flatWorld()
	bomber := spawn(t, w, defs.AirBomber, 1, base)
	target := spawn(t, w, defs.BotRaider, 2, at(w, base, 30, 0))
	near := spawn(t, w, defs.MetalExtractor, 2, at(w, base, 30, 12))
	w.buildCombatGrid()
	w.fire(bomber, target)
	w.removeUnit(target.ID)
	for range 3 * TickRate {
		w.updateProjectiles()
	}
	if near.Health >= near.Def.MaxHealth {
		t.Error("a bomb that missed did no splash damage where it landed")
	}
}

// Lobbers outrange Laser Towers: they take one down without being scratched.
func TestLobbersOutrangeLaserTowers(t *testing.T) {
	w, base := flatWorld()
	tower := spawn(t, w, defs.DefenseTurret, 2, base)
	var lobs []*Unit
	var ids []protocol.EntityID
	for i := range 3 {
		u := spawn(t, w, defs.BotHeavy, 1, at(w, base, 200, float64(14*(i-1))))
		lobs, ids = append(lobs, u), append(ids, u.ID)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: ids, Target: tower.ID}})
	if !stepUntil(w, 40*TickRate, gone(w, tower)) {
		t.Fatalf("the tower still has %.0f health", tower.Health)
	}
	for _, u := range lobs {
		if u.Health < u.Def.MaxHealth {
			t.Errorf("Lobber %d took damage from a tower it outranges", u.ID)
		}
	}
}

// bombRun attacks n Scrappers standing gap apart with one Anvil and returns
// how many died in its first two sticks of bombs.
func bombRun(t *testing.T, n int, gap float64) int {
	w, base := flatWorld()
	bomber := spawn(t, w, defs.AirBomber, 1, at(w, base, -60, 0))
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -90, 0))
	w.Players[0].Energy.Stored = 1e5
	var bots []protocol.EntityID
	side := int(math.Ceil(math.Sqrt(float64(n))))
	for i := range n {
		x, y := float64(i%side)-float64(side-1)/2, float64(i/side)-float64(side-1)/2
		bots = append(bots, spawn(t, w, defs.BotRaider, 2, at(w, base, x*gap, y*gap)).ID)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{bomber.ID}, Body: 1, Pos: base.Scale(505)}})
	for range 8 * TickRate {
		w.Step(nil)
	}
	dead := 0
	for _, id := range bots {
		if w.Unit(id) == nil {
			dead++
		}
	}
	return dead
}

// Anvils devastate clumped ground units, and far less so spread ones.
func TestAnvilsDevastateClumps(t *testing.T) {
	tight, loose := bombRun(t, 16, 6.5), bombRun(t, 16, 30)
	t.Logf("one Anvil, two sticks of bombs: %d of 16 packed Scrappers dead, %d of 16 spread out", tight, loose)
	if tight < 6 || tight < 2*loose {
		t.Errorf("%d packed and %d spread-out Scrappers died; bombs should punish clumps", tight, loose)
	}
}

// Kites beat Anvils: equal metal, and the Anvils can't shoot back.
func TestKitesBeatAnvils(t *testing.T) {
	w, base := flatWorld()
	var kites, bombers []*Unit
	for i := range 3 { // 660 metal
		kites = append(kites, spawn(t, w, defs.AirFighter, 1, at(w, base, 0, float64(15*(i-1)))))
	}
	for i := range 2 { // 640 metal
		bombers = append(bombers, spawn(t, w, defs.AirBomber, 2, at(w, base, 90, float64(20*i-10))))
	}
	if !stepUntil(w, 8*TickRate, func() bool { return w.Unit(bombers[0].ID) == nil && w.Unit(bombers[1].ID) == nil }) {
		t.Fatal("Anvils survived 8 s against Kites")
	}
	for _, k := range kites {
		if k.Health < k.Def.MaxHealth {
			t.Error("a Kite took damage from an Anvil")
		}
	}
}

// Scatter moves an aim point sideways by at most its radius, a different way
// for each shot.
func TestScatter(t *testing.T) {
	aim := mathx.V3(0, 505, 0)
	var sum mathx.Vec3
	for id := protocol.ProjectileID(1); id <= 400; id++ {
		off := scatter(aim, 6, id).Sub(aim)
		if off.Len() > 6+1e-9 || math.Abs(off.Y) > 1e-9 {
			t.Fatalf("shot %d landed %v from its aim point", id, off)
		}
		sum = sum.Add(off)
	}
	if sum.Scale(1.0/400).Len() > 0.6 {
		t.Errorf("shots lean to one side: mean offset %v", sum.Scale(1.0/400))
	}
}

// BenchmarkSplash is one stick's bomb landing in a crowd of 1000.
func BenchmarkSplash(b *testing.B) {
	w, base := flatWorld()
	for i := range 1000 {
		spawn(b, w, defs.BotRaider, 2, at(w, base, float64(i%32)*7, float64(i/32)*7)).Health = 1e12
	}
	w.buildCombatGrid()
	wp, c := &defs.Get(defs.AirBomber).Weapon, at(w, base, 110, 110).Scale(505)
	for b.Loop() {
		w.splash(wp, 1, c, nil, 1, 1, 0)
	}
}

// Walking bombs next to each other don't all go off at the same crowd: the ones that the
// first blasts leave nothing for go on.
func TestBombsDontWasteEachOther(t *testing.T) {
	w, base := flatWorld()
	for i := range 6 { // a row of bots, one before each bomb
		spawn(t, w, defs.BotRaider, 2, at(w, base, 30, float64(i)*6-15)).Def = quiet(defs.BotRaider)
	}
	var bombs []*Unit
	for i := range 6 {
		bombs = append(bombs, spawn(t, w, defs.BotBomb, 1, at(w, base, 0, float64(i)*6-15)))
	}
	var cmds []protocol.Command
	for i, b := range bombs {
		cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{b.ID}, Body: 1, Pos: at(w, base, 40, float64(i)*6-15)})
	}
	w.Step(cmds)
	for range 5 * TickRate {
		w.Step(nil)
	}
	left := 0
	for _, b := range bombs {
		if w.Unit(b.ID) != nil {
			left++
		}
	}
	for _, u := range w.Units {
		if u.Owner == 2 && u.Def.ID == defs.BotRaider {
			t.Errorf("one of the enemies is left with %v health", u.Health)
		}
	}
	if left < 3 {
		t.Errorf("only %d of 6 bombs are left", left)
	}
}

// quiet is def without its gun.
func quiet(id protocol.DefID) *defs.Def {
	d := *defs.Get(id)
	d.Weapon = defs.Weapon{}
	return &d
}
