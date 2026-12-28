package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// flatGround is a body 1 whose visible ground is a sphere of radius 500.
func flatGround(body protocol.BodyID, _ mathx.Vec3) (float64, bool) {
	if body != 1 {
		return 0, false
	}
	return 500, true
}

func shot(id protocol.ProjectileID, owner protocol.PlayerID, pos mathx.Vec3) protocol.ProjectileState {
	return protocol.ProjectileState{ID: id, Owner: owner, Body: 1, Pos: pos}
}

func TestInterpolateProjectilesByID(t *testing.T) {
	prev := []protocol.ProjectileState{
		shot(1, 1, mathx.V3(0, 0, 510)), // hits: gone from curr
		shot(2, 1, mathx.V3(0, 0, 520)),
		shot(4, 2, mathx.V3(10, 0, 520)),
	}
	curr := []protocol.ProjectileState{
		shot(2, 1, mathx.V3(10, 0, 520)),
		shot(3, 2, mathx.V3(0, 20, 520)), // fired this tick
		shot(4, 2, mathx.V3(10, 10, 520)),
	}
	got := interpolateProjectiles(prev, curr, 0.25, flatGround, nil, nil)
	if len(got) != 3 {
		t.Fatalf("got %d projectiles, want 3 (the one that hit is dropped)", len(got))
	}
	if want := mathx.V3(2.5, 0, 520); !got[0].local.ApproxEq(want, 1e-9) {
		t.Errorf("shot 2 at %v, want %v", got[0].local, want)
	}
	if want := mathx.V3(1, 0, 0); !got[0].dir.ApproxEq(want, 1e-9) {
		t.Errorf("shot 2 dir %v, want %v", got[0].dir, want)
	}
	if want := mathx.V3(0, 20, 520); !got[1].local.ApproxEq(want, 1e-9) || got[1].dir != (mathx.Vec3{}) {
		t.Errorf("new shot 3 at %v dir %v, want %v with no direction", got[1].local, got[1].dir, want)
	}
	if got[1].owner != 2 {
		t.Errorf("shot 3 owner %d, want 2", got[1].owner)
	}
	if want := mathx.V3(10, 2.5, 520); !got[2].local.ApproxEq(want, 1e-9) {
		t.Errorf("shot 4 at %v, want %v (prev ID 1 must not shift the join)", got[2].local, want)
	}
}

func TestInterpolateProjectilesLiftsBelowGround(t *testing.T) {
	// A long straight shot dips 6 units below the curve: drawn at ground + clearance.
	low := shot(1, 1, mathx.V3(0, 0, 494))
	got := interpolateProjectiles(nil, []protocol.ProjectileState{low}, 0, flatGround, nil, nil)
	if r := got[0].local.Len(); math.Abs(r-(500+projectileClearance)) > 1e-9 {
		t.Errorf("lifted radius %v, want %v", r, 500+projectileClearance)
	}
	if !got[0].local.Norm().ApproxEq(mathx.V3(0, 0, 1), 1e-12) {
		t.Errorf("lift changed direction: %v", got[0].local)
	}
	// High shots and unknown bodies are left alone.
	high := shot(2, 1, mathx.V3(0, 0, 540))
	other := protocol.ProjectileState{ID: 3, Owner: 1, Body: 7, Pos: mathx.V3(0, 0, 100)}
	got = interpolateProjectiles(nil, []protocol.ProjectileState{high, other}, 0, flatGround, nil, got[:0])
	if got[0].local != high.Pos || got[1].local != other.Pos {
		t.Errorf("unexpected lift: %v %v", got[0].local, got[1].local)
	}
}

func TestInterpolateProjectilesBodyChangeSnaps(t *testing.T) {
	prev := []protocol.ProjectileState{{ID: 1, Body: 2, Pos: mathx.V3(0, 0, 900)}}
	curr := []protocol.ProjectileState{shot(1, 1, mathx.V3(0, 0, 520))}
	got := interpolateProjectiles(prev, curr, 0.5, flatGround, nil, nil)
	if got[0].local != curr[0].Pos {
		t.Errorf("lerped across bodies: %v", got[0].local)
	}
}

func TestInterpolateProjectilesAimsNewShotsAtTarget(t *testing.T) {
	// Unit 5 is on body 1 at (100, 0, 520); unit 6 is on body 2; unit 7 is gone.
	target := func(id protocol.EntityID, body protocol.BodyID) (mathx.Vec3, bool) {
		switch {
		case id == 5 && body == 1:
			return mathx.V3(100, 0, 520), true
		case id == 6 && body == 2:
			return mathx.V3(0, 0, 900), true
		}
		return mathx.Vec3{}, false
	}
	aimed := func(id protocol.ProjectileID, tgt protocol.EntityID) protocol.ProjectileState {
		p := shot(id, 1, mathx.V3(0, 0, 520))
		p.Target = tgt
		return p
	}
	prev := []protocol.ProjectileState{shot(1, 1, mathx.V3(0, 10, 520))}
	curr := []protocol.ProjectileState{
		aimed(1, 5), // in flight: direction from motion, not the target
		aimed(2, 5), // new: aimed at unit 5
		aimed(3, 6), // new, target on another body: no direction
		aimed(4, 7), // new, target gone: no direction
		aimed(5, 0), // new, no target
	}
	got := interpolateProjectiles(prev, curr, 0.5, flatGround, target, nil)
	if want := mathx.V3(0, -1, 0); !got[0].dir.ApproxEq(want, 1e-9) {
		t.Errorf("in-flight shot dir %v, want %v (from motion)", got[0].dir, want)
	}
	if want := mathx.V3(1, 0, 0); !got[1].dir.ApproxEq(want, 1e-9) {
		t.Errorf("new shot dir %v, want %v (toward its target)", got[1].dir, want)
	}
	for _, g := range got[2:] {
		if g.dir != (mathx.Vec3{}) {
			t.Errorf("new shot without a usable target got dir %v", g.dir)
		}
	}
	if got[1].local != curr[1].Pos {
		t.Errorf("aiming moved the shot: %v", got[1].local)
	}
}

func TestBarsCulled(t *testing.T) {
	const r = 500.0
	up := mathx.V3(0, 0, 1)
	cases := []struct {
		name     string
		toCam    mathx.Vec3
		selected bool
		want     bool
	}{
		{"facing the camera, default zoom", mathx.V3(0, 0, 1100), false, false},
		{"near the limb", mathx.V3(1000, 0, 100), false, true},
		{"near the limb, selected", mathx.V3(1000, 0, 100), true, false},
		{"zoomed far out", mathx.V3(0, 0, 2500), false, true},
		{"zoomed far out, selected", mathx.V3(0, 0, 2500), true, false},
		{"oblique but readable", mathx.V3(800, 0, 800), false, false},
	}
	for _, c := range cases {
		if got := barsCulled(up, c.toCam, r, c.selected); got != c.want {
			t.Errorf("%s: culled %v, want %v", c.name, got, c.want)
		}
	}
}

func TestProjectileTransformTipAtPos(t *testing.T) {
	pos, dir := mathx.V3(1, 2, 3), mathx.V3(0, 0, 2)
	xf := projectileTransform(pos, dir)
	// The mesh is a unit sphere: its +Z pole is the streak's tip, -Z its tail.
	if tip := xf.apply(mathx.V3(0, 0, 1)); !tip.ApproxEq(pos, 1e-9) {
		t.Errorf("tip %v, want %v", tip, pos)
	}
	if tail := xf.apply(mathx.V3(0, 0, -1)); !tail.ApproxEq(pos.Sub(mathx.V3(0, 0, 2*projectileHalfLen)), 1e-9) {
		t.Errorf("tail %v", tail)
	}
	if w := xf.applyDir(mathx.V3(1, 0, 0)).Len(); math.Abs(w-projectileRadius) > 1e-9 {
		t.Errorf("width axis %v, want %v", w, projectileRadius)
	}
	blob := projectileTransform(pos, mathx.Vec3{})
	if blob.T != pos {
		t.Errorf("blob centered at %v, want %v", blob.T, pos)
	}
}

func TestBarFraction(t *testing.T) {
	for _, c := range []struct{ v, m, want float64 }{
		{50, 100, 0.5}, {150, 100, 1}, {-5, 100, 0}, {3, 0, 1}, {100, 100, 1},
	} {
		if got := barFraction(c.v, c.m); got != c.want {
			t.Errorf("barFraction(%v, %v) = %v, want %v", c.v, c.m, got, c.want)
		}
	}
}

func TestHealthColor(t *testing.T) {
	if got := healthColor(1); got != barGreen {
		t.Errorf("full = %v, want green %v", got, barGreen)
	}
	if got := healthColor(0.5); got != barYellow {
		t.Errorf("half = %v, want yellow %v", got, barYellow)
	}
	if got := healthColor(0); got != barRed {
		t.Errorf("empty = %v, want red %v", got, barRed)
	}
	if got := healthColor(-1); got != barRed {
		t.Errorf("below 0 = %v, want red", got)
	}
	// Green falls steadily as health drops below half.
	if a, b := healthColor(0.4), healthColor(0.1); !(a.G > b.G) {
		t.Errorf("G at 0.4 (%d) should exceed G at 0.1 (%d)", a.G, b.G)
	}
}

func TestUnitBars(t *testing.T) {
	u := func(h, maxH, built float64) protocol.UnitState {
		return protocol.UnitState{Health: h, MaxHealth: maxH, Built: built}
	}
	for _, c := range []struct {
		name          string
		u             protocol.UnitState
		selected      bool
		health, build bool
	}{
		{"healthy", u(100, 100, 1), false, false, false},
		{"healthy selected", u(100, 100, 1), true, true, false},
		{"damaged", u(60, 100, 1), false, true, false},
		{"building, health on track", u(41, 100, 0.4), false, false, true},
		{"building, damaged", u(20, 100, 0.4), false, true, true},
		{"building, selected", u(41, 100, 0.4), true, true, true},
		{"no max health", u(0, 0, 1), false, false, false},
	} {
		h, b := unitBars(c.u, c.selected, healthBarsDamaged)
		if h != c.health || b != c.build {
			t.Errorf("%s: health %v build %v, want %v %v", c.name, h, b, c.health, c.build)
		}
	}
	// The other Settings > Gameplay modes.
	healthy, damaged := u(100, 100, 1), u(60, 100, 1)
	if h, _ := unitBars(healthy, false, healthBarsAlways); !h {
		t.Error("always: healthy unit has no bar")
	}
	if h, _ := unitBars(u(0, 0, 1), false, healthBarsAlways); h {
		t.Error("always: unit without max health has a bar")
	}
	if h, _ := unitBars(damaged, false, healthBarsSelected); h {
		t.Error("selected only: damaged unselected unit has a bar")
	}
	if h, _ := unitBars(healthy, true, healthBarsSelected); !h {
		t.Error("selected only: selected unit has no bar")
	}
	if _, b := unitBars(u(41, 100, 0.4), false, healthBarsSelected); !b {
		t.Error("build progress must show in every mode")
	}
}

func TestBarWidthClamped(t *testing.T) {
	if barWidth(0) != 16 || barWidth(1000) != 48 || barWidth(10) != 22 {
		t.Errorf("barWidth: %v %v %v", barWidth(0), barWidth(1000), barWidth(10))
	}
}

func TestSpawnEffectsForVanished(t *testing.T) {
	prev := protocol.Snapshot{
		Units: []protocol.UnitState{
			{ID: 1, Def: "a", Body: 1, Pos: mathx.V3(0, 0, 500)},
			{ID: 2, Def: "b", Body: 1, Pos: mathx.V3(500, 0, 0)}, // dies
			{ID: 3, Def: "a", Body: 1, Pos: mathx.V3(0, 500, 0)},
		},
		Projectiles: []protocol.ProjectileState{shot(5, 1, mathx.V3(0, 0, 490)), shot(6, 1, mathx.V3(0, 0, 520))},
	}
	curr := protocol.Snapshot{
		Units:       []protocol.UnitState{prev.Units[0], prev.Units[2], {ID: 4, Def: "a", Body: 1, Pos: mathx.V3(0, 0, 500)}},
		Projectiles: []protocol.ProjectileState{prev.Projectiles[1]},
	}
	size := func(d protocol.DefID) (radius, blast float64) {
		if d == "b" {
			return 6, 0
		}
		return 3, 0
	}
	fx := spawnEffects(prev, curr, size, flatGround, nil)
	if len(fx) != 2 {
		t.Fatalf("got %d effects, want 2 (one death, one impact): %+v", len(fx), fx)
	}
	d, hit := fx[0], fx[1]
	if !d.death || d.size != 12 || !d.local.ApproxEq(mathx.V3(506, 0, 0), 1e-9) {
		t.Errorf("death effect %+v", d)
	}
	if hit.death || hit.size != impactSize || math.Abs(hit.local.Len()-(500+projectileClearance)) > 1e-9 {
		t.Errorf("impact effect %+v (should be lifted above ground)", hit)
	}
	// Nothing vanished: nothing spawns.
	if fx := spawnEffects(curr, curr, size, flatGround, nil); len(fx) != 0 {
		t.Errorf("unchanged snapshot spawned %d effects", len(fx))
	}
}

// A commander's death shows how far its explosion reaches.
func TestSpawnEffectsBlast(t *testing.T) {
	size := func(protocol.DefID) (radius, blast float64) { return 5, 100 }
	prev := protocol.Snapshot{Units: []protocol.UnitState{{ID: 1, Def: "commander", Body: 1, Pos: mathx.V3(500, 0, 0)}}}
	fx := spawnEffects(prev, protocol.Snapshot{}, size, flatGround, nil)
	if len(fx) != 2 || !fx[1].death || fx[1].size != 60 {
		t.Fatalf("want a death and a blast of 60, got %+v", fx)
	}
}

func TestSpawnEffectsCapped(t *testing.T) {
	var prev protocol.Snapshot
	for i := range maxEffects + 50 {
		prev.Projectiles = append(prev.Projectiles, shot(protocol.ProjectileID(i+1), 1, mathx.V3(0, 0, 520)))
	}
	fx := spawnEffects(prev, protocol.Snapshot{}, func(protocol.DefID) (float64, float64) { return 1, 0 }, flatGround, nil)
	if len(fx) != maxEffects {
		t.Errorf("got %d effects, want cap %d", len(fx), maxEffects)
	}
}

func TestAgeEffects(t *testing.T) {
	fx := []effect{{life: 0.25}, {life: 0.6, death: true}}
	fx = ageEffects(fx, 0.2)
	if len(fx) != 2 || math.Abs(fx[0].alphaNow()-0.2) > 1e-9 {
		t.Fatalf("after 0.2 s: %+v", fx)
	}
	if r0, r1 := (effect{size: 10, life: 1}).radiusNow(), (effect{size: 10, life: 1, age: 1}).radiusNow(); r0 != 3 || r1 != 10 {
		t.Errorf("radius grows 3 -> 10, got %v -> %v", r0, r1)
	}
	fx = ageEffects(fx, 0.1)
	if len(fx) != 1 || !fx[0].death {
		t.Fatalf("after 0.3 s the impact should be gone: %+v", fx)
	}
	fx = ageEffects(fx, 1)
	if len(fx) != 0 {
		t.Errorf("after 1.3 s: %+v", fx)
	}
}
