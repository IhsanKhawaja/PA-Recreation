package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// B1: builders face what they are building, turning like A3's weapon
// facing (in place when stationary, strafing when walking). A weapon target
// wins. Facing is cosmetic: build speed does not depend on it.

// faces reports whether u's body points at t within about 8°.
func faces(u, t *Unit) bool { return aimCos(u, t, u.Facing()) > 0.99 }

// A commander ordered to build a site beside it (90° off its heading, in
// reach) turns its body to face the site while it builds.
func TestCommanderFacesBuildSite(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	build(w, c, defs.EnergyPlant, at(w, base, 0, 25), false)
	site := structuresOf(w, defs.EnergyPlant)[0]
	if faces(c, site) {
		t.Fatal("setup: commander already faces the site")
	}
	if !stepUntil(w, 2*TickRate, func() bool { return faces(c, site) }) {
		t.Fatalf("commander never turned to the site (cos %.2f, building %d)", aimCos(c, site, c.Facing()), c.building)
	}
	if c.building != site.ID {
		t.Fatalf("commander faces the site but is not building it (building %d)", c.building)
	}
	if c.combat.facing != (mathx.Vec3{}) {
		t.Error("a stationary builder should turn its whole unit, not strafe")
	}
}

// A fabricator assisting the commander's site faces that shared target, and
// one assisting a producing factory faces the factory.
func TestAssistingFabricatorFacesTarget(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	fab := spawn(t, w, defs.BotFabricator, 1, at(w, base, -20, -15))
	build(w, c, defs.EnergyPlant, at(w, base, 0, 25), false)
	site := structuresOf(w, defs.EnergyPlant)[0]
	assist(w, fab, site.ID, false)
	if !stepUntil(w, 5*TickRate, func() bool { return fab.building == site.ID && faces(fab, site) && faces(c, site) }) {
		t.Fatalf("fabricator and commander never both faced the shared site (fab cos %.2f building %d)",
			aimCos(fab, site, fab.Facing()), fab.building)
	}

	f := spawn(t, w, defs.BotFactory, 1, at(w, base, -10, -60))
	queue(w, f, defs.BotHeavy, 5, false)
	fwd := f.Forward
	assist(w, fab, f.ID, false)
	if !stepUntil(w, 10*TickRate, func() bool { return fab.building == f.ID && faces(fab, f) }) {
		t.Fatalf("fabricator assisting the factory never faced it (cos %.2f building %d)", aimCos(fab, f, fab.Facing()), fab.building)
	}
	if f.Forward != fwd || f.combat.facing != (mathx.Vec3{}) {
		t.Error("a factory turned")
	}
}

// A builder walking its path while it builds (T17 builds from just beyond
// reach) strafes like an A3 bot: its body turns to the target, its heading
// stays on the path. When building stops the body swings back to the
// heading.
func TestMovingBuilderStrafesAndRelaxes(t *testing.T) {
	w, base := combatWorld()
	fab := spawn(t, w, defs.BotFabricator, 1, base)
	site := spawn(t, w, defs.EnergyPlant, 1, at(w, base, 0, 25))
	move(w, fab, at(w, base, 300, 0), false)
	w.Step(nil)
	if !fab.moving() {
		t.Fatal("setup: fabricator not moving")
	}
	heading := func() mathx.Vec3 { return fab.Forward.ProjectOnPlane(fab.Pos.Norm()).Norm() }
	for range TickRate {
		fab.combat.buildFace = site.ID // what updateConstruction would leave behind
		w.idleFacing(fab)
	}
	if fab.combat.facing == (mathx.Vec3{}) || !faces(fab, site) {
		t.Fatalf("moving builder did not strafe toward the site (cos %.2f)", aimCos(fab, site, fab.Facing()))
	}
	if d := heading().Dot(defaultForward(fab.Pos.Norm())); d < 0.95 {
		t.Errorf("heading left the path (dot %.2f)", d)
	}
	if s := strafeSpeed(fab.bodyFacing(fab.Pos.Norm()), heading()); s >= 0.9 {
		t.Errorf("strafe speed factor %.2f, want the A3 sideways slowdown", s)
	}
	fab.combat.buildFace = 0
	ok := false
	for range TickRate {
		w.idleFacing(fab)
		if fab.combat.facing == (mathx.Vec3{}) {
			ok = true
			break
		}
	}
	if !ok {
		t.Fatalf("body did not return to the heading after building stopped (facing·forward %.2f)", fab.Facing().Dot(fab.Forward))
	}
}

// When the build ends (site finished), the builder stops facing it: its body
// is its heading again, and a move turns it along the path.
func TestFacingReturnsWhenBuildEnds(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	build(w, c, defs.EnergyPlant, at(w, base, 0, 25), false)
	site := structuresOf(w, defs.EnergyPlant)[0]
	if !stepUntil(w, 30*TickRate, func() bool { return site.Built >= 1 }) {
		t.Fatal("site never finished")
	}
	w.Step(nil)
	if c.combat.buildFace != 0 || c.building != 0 {
		t.Fatalf("finished builder still building %d", c.building)
	}
	dest := at(w, base, -200, 0) // behind its start, away from the site
	move(w, c, dest, false)
	if !stepUntil(w, 3*TickRate, func() bool {
		up := c.Pos.Norm()
		want := dest.Sub(c.Pos).ProjectOnPlane(up).Norm()
		return c.Facing().ProjectOnPlane(up).Norm().Dot(want) > 0.99
	}) {
		t.Fatal("body never turned along the new path after building")
	}
	if c.combat.facing != (mathx.Vec3{}) {
		t.Error("body still offset from the heading after building ended")
	}
}

// Combat wins over building: an armed builder with an enemy in range faces
// the enemy, not its site, and keeps building at full speed meanwhile.
func TestCombatTargetBeatsBuildTarget(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	enemy := spawn(t, w, defs.BotFabricator, 2, at(w, base, 0, -50)) // opposite side
	enemy.Health = 1e9                                               // survives the test
	build(w, c, defs.EnergyPlant, at(w, base, 0, 25), false)
	site := structuresOf(w, defs.EnergyPlant)[0]
	if !stepUntil(w, 3*TickRate, func() bool { return c.combat.target == enemy.ID && faces(c, enemy) }) {
		t.Fatalf("commander never faced the enemy (target %d, cos %.2f)", c.combat.target, aimCos(c, enemy, c.Facing()))
	}
	for range TickRate {
		w.Step(nil)
		if c.building != site.ID {
			t.Fatalf("commander stopped building while fighting (building %d)", c.building)
		}
		if faces(c, site) || !faces(c, enemy) {
			t.Fatalf("commander turned from the enemy to its site")
		}
	}
	// Enemy gone: back to the site.
	w.removeUnit(enemy.ID)
	if !stepUntil(w, 2*TickRate, func() bool { return faces(c, site) }) {
		t.Fatal("commander did not turn back to its site after the enemy was gone")
	}
}

// Facing is cosmetic for building: a site straight ahead and one straight
// behind take exactly the same number of ticks.
func TestBuildSpeedIgnoresFacing(t *testing.T) {
	ticks := func(x float64) int {
		w, base := combatWorld()
		c := spawn(t, w, defs.Commander, 1, base)
		build(w, c, defs.EnergyPlant, at(w, base, x, 0), false)
		site := structuresOf(w, defs.EnergyPlant)[0]
		n := 0
		stepUntil(w, 60*TickRate, func() bool { n++; return site.Built >= 1 })
		return n
	}
	ahead, behind := ticks(25), ticks(-25)
	if ahead != behind {
		t.Errorf("site ahead built in %d ticks, behind in %d: build speed depends on facing", ahead, behind)
	}
}

// Same inputs, same hash, with build facing in play; and buildFace is in the
// hash.
func TestBuilderFacingDeterminism(t *testing.T) {
	run := func() uint64 {
		w, base := combatWorld()
		c := spawn(t, w, defs.Commander, 1, base)
		fab := spawn(t, w, defs.BotFabricator, 1, at(w, base, -20, -15))
		build(w, c, defs.EnergyPlant, at(w, base, 0, 25), false)
		assist(w, fab, structuresOf(w, defs.EnergyPlant)[0].ID, false)
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID},
			Body: c.Body, Pos: at(w, base, 60, 30), Def: defs.MetalExtractor, Append: true}})
		for range 20 * TickRate {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hash differs: %x vs %x", a, b)
	}
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	h := w.Hash()
	c.combat.buildFace = 7
	if w.Hash() == h {
		t.Error("Hash ignores combat.buildFace")
	}
}
