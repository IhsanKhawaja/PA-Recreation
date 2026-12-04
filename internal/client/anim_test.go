package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestLegAngle(t *testing.T) {
	const r = 4.0
	full := legFullSpeed * r
	for _, c := range []struct {
		name        string
		speed, walk float64
		want        float64
		tol         float64
	}{
		{"idle", 0, 0.25, 0, 1e-12},
		{"idle any phase", 0, 0.6, 0, 1e-12},
		{"full speed, quarter cycle: left foot forward", full, 0.25, legMaxAngle, 1e-9},
		{"full speed, three quarters: left foot back", full, 0.75, -legMaxAngle, 1e-9},
		{"faster than full clamps", 3 * full, 0.25, legMaxAngle, 1e-9},
		{"half speed, half swing", full / 2, 0.25, legMaxAngle / 2, 1e-9},
		{"mid stride legs pass", full, 0.5, 0, 1e-9},
	} {
		if got := legAngle(c.speed, r, c.walk); math.Abs(got-c.want) > c.tol {
			t.Errorf("%s: legAngle = %v, want %v", c.name, got, c.want)
		}
	}
	if walkBobAt(0, r, 0.25) != 0 {
		t.Error("an idle walker bobs")
	}
	if walkBobAt(full, r, 0.25) <= 0 {
		t.Error("a walker at full speed doesn't bob mid-step")
	}
}

func TestWalkCycles(t *testing.T) {
	if walkCycles(0, 4, 1) != 0 {
		t.Error("standing still advances the walk")
	}
	// 3 radii per cycle: 12 world units/s at r=4 is one cycle per second.
	if got := walkCycles(12, 4, 1); math.Abs(got-1) > 1e-12 {
		t.Errorf("walkCycles = %v, want 1", got)
	}
	if got := walkCycles(1e6, 4, 1); got != maxWalkHz {
		t.Errorf("walkCycles not capped: %v", got)
	}
}

func TestBankAngle(t *testing.T) {
	for _, c := range []struct {
		turn, want float64
	}{
		{0, 0},
		{0.5, -bankGain * 0.5}, // right turn: right wing down (negative roll)
		{-0.5, bankGain * 0.5},
		{100, -maxBank},
		{-100, maxBank},
	} {
		if got := bankAngle(c.turn); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("bankAngle(%v) = %v, want %v", c.turn, got, c.want)
		}
	}
	// Positive roll about +Z lifts the right wing (+X): so a right turn's
	// negative roll lowers it.
	right := rotateAbout(mathx.Vec3{}, mathx.V3(0, 0, 1), bankAngle(1)).apply(mathx.V3(1, 0, 0))
	if right.Y >= 0 {
		t.Errorf("right turn: right wingtip at y=%v, want below 0", right.Y)
	}
}

func TestTurnRate(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	fwd := mathx.V3(0, 0, 1)
	rightish := mathx.V3(math.Sin(0.1), 0, math.Cos(0.1)) // turned 0.1 rad toward +X
	// In this frame right = up × fwd = (0,1,0)×(0,0,1) = (1,0,0).
	if got := turnRate(fwd, rightish, up, 0.05); math.Abs(got-2) > 1e-9 {
		t.Errorf("turnRate right = %v, want 2", got)
	}
	leftish := mathx.V3(-math.Sin(0.1), 0, math.Cos(0.1))
	if got := turnRate(fwd, leftish, up, 0.05); math.Abs(got+2) > 1e-9 {
		t.Errorf("turnRate left = %v, want -2", got)
	}
	if turnRate(fwd, fwd, up, 0.05) != 0 || turnRate(mathx.Vec3{}, fwd, up, 0.05) != 0 {
		t.Error("no turn should give 0")
	}
}

func TestUnitPhaseDesync(t *testing.T) {
	const n = 1000
	var buckets [10]int
	seen := map[float64]bool{}
	for id := protocol.EntityID(1); id <= n; id++ {
		p := unitPhase(id)
		if p < 0 || p >= 1 {
			t.Fatalf("unitPhase(%d) = %v out of [0,1)", id, p)
		}
		seen[p] = true
		buckets[int(p*10)]++
	}
	if len(seen) < n*99/100 {
		t.Errorf("only %d distinct phases for %d units", len(seen), n)
	}
	for i, b := range buckets {
		if b < n/20 || b > n/5 { // roughly uniform: 50..200 per tenth
			t.Errorf("phase tenth %d has %d of %d units", i, b, n)
		}
	}
	// Neighbors (units built back to back) must not share a phase.
	if math.Abs(unitPhase(7)-unitPhase(8)) < 0.01 {
		t.Error("consecutive IDs have nearly the same phase")
	}
}

func TestRecoilAndFlash(t *testing.T) {
	if recoilAt(0) != recoilLen || flashAt(0) != 1 {
		t.Error("full kick and flash at the shot")
	}
	if recoilAt(recoilTime) != 0 || flashAt(flashTime) != 0 || recoilAt(longAgo) != 0 {
		t.Error("kick and flash must end")
	}
	if !(recoilAt(0.05) > recoilAt(0.1)) {
		t.Error("recoil should decay")
	}
}

// identityPose reports whether every group transform is the identity and
// no effect is active.
func identityPose(p *animPose, m *model) bool {
	for g := range numGroups {
		if m.rig[g].used && !affineEq(p.group[g], identity) {
			return false
		}
	}
	return !p.kick && !p.puls && p.flash == 0
}

func affineEq(a, b affine) bool {
	const e = 1e-9
	return a.X.ApproxEq(b.X, e) && a.Y.ApproxEq(b.Y, e) && a.Z.ApproxEq(b.Z, e) && a.T.ApproxEq(b.T, e)
}

func TestIdleUnitsStandStill(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	for _, id := range []protocol.DefID{defs.BotRaider, defs.Commander, defs.BotHeavy, defs.VehicleTank, defs.VehicleScout} {
		m := models[id]
		in := animInput{motion: motionOf(cat[id], m), radius: cat[id].Radius, clock: 12.3, phase: 0.4, walk: 0.3, fired: longAgo}
		var p animPose
		computePose(m, in, &p)
		if !identityPose(&p, m) {
			t.Errorf("%s: idle land unit is animated", id)
		}
		in.speed = 4 * cat[id].Radius
		in.accel = 10
		computePose(m, in, &p)
		if identityPose(&p, m) {
			t.Errorf("%s: moving unit is not animated", id)
		}
	}
}

func TestMotionKinds(t *testing.T) {
	for _, c := range []struct {
		id   protocol.DefID
		want motionKind
	}{
		{defs.Commander, motionWalker}, {defs.BotFabricator, motionWalker},
		{defs.VehicleTank, motionVehicle}, {defs.NavalFrigate, motionNaval},
		{defs.AirFighter, motionAir}, {defs.AirFabricator, motionAir},
		{defs.BotFactory, motionNone}, {defs.OrbitalFighter, motionNone},
	} {
		if got := motionOf(*defInfo(c.id), models[c.id]); got != c.want {
			t.Errorf("%s: motion %d, want %d", c.id, got, c.want)
		}
	}
}

func defInfo(id protocol.DefID) *protocol.DefInfo {
	for _, d := range defs.Catalog() {
		if d.ID == id {
			return &d
		}
	}
	return nil
}

// A2 reuses the turret and barrel groups: every model with a gun on a
// turret has both, with the barrels under the turret's pivot.
func TestTurretGroups(t *testing.T) {
	for _, id := range []protocol.DefID{defs.VehicleTank, defs.VehicleScout, defs.NavalFrigate, defs.NavalDestroyer, defs.DefenseTurret} {
		m := models[id]
		if !m.rig[grpTurret].used || !m.rig[grpBarrel].used {
			t.Errorf("%s: turret %v barrel %v, want both", id, m.rig[grpTurret].used, m.rig[grpBarrel].used)
			continue
		}
		if a := m.rig[grpTurret].axis; !a.ApproxEq(mathx.V3(0, 1, 0), 1e-12) {
			t.Errorf("%s: turret yaw axis %v", id, a)
		}
		if math.Abs(m.rig[grpTurret].restYaw) > 1e-9 {
			t.Errorf("%s: front turret rests at yaw %v, want 0", id, m.rig[grpTurret].restYaw)
		}
	}
	d := models[defs.NavalDestroyer]
	if !d.rig[grpTurret2].used || math.Abs(math.Abs(d.rig[grpTurret2].restYaw)-math.Pi) > 1e-9 {
		t.Errorf("destroyer aft turret: used %v rest %v, want facing back", d.rig[grpTurret2].used, d.rig[grpTurret2].restYaw)
	}
	// The hook: aiming 90° right swings the tank's barrel tip to +X.
	m := models[defs.VehicleTank]
	var p animPose
	computePose(m, animInput{radius: 6, fired: longAgo, aiming: true, aimYaw: [2]float64{math.Pi / 2}}, &p)
	for i, part := range m.parts {
		if part.group == grpBarrel {
			tip := p.group[grpBarrel].apply(m.local[i].apply(mathx.V3(0, 1, 0)))
			if tip.X < 0.5 || math.Abs(tip.Z-m.rig[grpTurret].pivot.Z) > 0.2 {
				t.Errorf("aimed right, barrel tip at %v", tip)
			}
		}
	}
}

// Walkers have both legs; builders' arm groups carry their nozzles; rotors
// exist where something spins.
func TestRigGroups(t *testing.T) {
	for _, d := range defs.All {
		m := models[d.ID]
		if d.Layer == protocol.LayerLand && d.Kind == protocol.DefUnit && d.Chassis == protocol.ChassisSphere {
			if !m.rig[grpLegL].used || !m.rig[grpLegR].used {
				t.Errorf("%s: a bot without both legs", d.ID)
			}
		}
	}
	if !models[defs.AirFabricator].rig[grpRotor].used {
		t.Error("the drone has no rotors")
	}
	for _, id := range []protocol.DefID{defs.Commander, defs.BotFabricator, defs.VehicleFabricator, defs.NavalFabricator, defs.BotFactory, defs.VehicleFactory, defs.NavalFactory} {
		if !models[id].rig[grpArm].used {
			t.Errorf("%s: no arm group", id)
		}
	}
}

func TestFindShooters(t *testing.T) {
	prev := protocol.Snapshot{
		Units: []protocol.UnitState{
			{ID: 1, Owner: 1, Body: 1, Pos: mathx.V3(0, 0, 500)},
			{ID: 2, Owner: 1, Body: 1, Pos: mathx.V3(40, 0, 500)},
			{ID: 3, Owner: 2, Body: 1, Pos: mathx.V3(41, 0, 500)},
		},
		Projectiles: []protocol.ProjectileState{{ID: 5, Owner: 2, Body: 1, Pos: mathx.V3(30, 0, 500)}},
	}
	curr := protocol.Snapshot{Projectiles: []protocol.ProjectileState{
		{ID: 5, Owner: 2, Body: 1, Pos: mathx.V3(25, 0, 500)},  // already in flight: ignored
		{ID: 6, Owner: 1, Body: 1, Pos: mathx.V3(46, 0, 500)},  // unit 2 (unit 3 is closer but an enemy)
		{ID: 7, Owner: 1, Body: 1, Pos: mathx.V3(-3, 0, 500)},  // unit 1
		{ID: 8, Owner: 1, Body: 1, Pos: mathx.V3(400, 0, 500)}, // nobody near
	}}
	got := findShooters(prev, curr, nil)
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("shooters %v, want [1 2]", got)
	}
}

func TestAnimStateUpdate(t *testing.T) {
	info := *defInfo(defs.BotRaider)
	view := func(id protocol.EntityID, speed float64) unitView {
		v := makeView(protocol.UnitState{ID: id, Def: info.ID, Built: 1}, info, mathx.V3(0, 500, 0), mathx.V3(0, 500, 0), mathx.V3(0, 0, 1))
		v.speed = speed
		return v
	}
	var s animState
	views := []unitView{view(1, 0), view(2, 30)}
	s.shooters = []protocol.EntityID{2}
	for range 30 {
		s.update(views, 1.0/60)
		s.shooters = s.shooters[:0]
	}
	if len(s.units) != 2 || s.units[0].id != 1 || s.units[1].id != 2 {
		t.Fatalf("state %+v", s.units)
	}
	if s.units[0].walk != 0 || s.units[0].speed != 0 {
		t.Errorf("idle unit walks: %+v", s.units[0])
	}
	if s.units[1].walk == 0 || s.units[1].speed < 20 {
		t.Errorf("moving unit doesn't walk: %+v", s.units[1])
	}
	if f := s.units[1].fired; math.Abs(f-29.0/60) > 1e-9 {
		t.Errorf("fired %v, want 29 frames ago", f)
	}
	if !identityPose(&views[0].pose, views[0].model) {
		t.Error("idle raider is posed")
	}
	// A unit that leaves drops out of the state.
	s.update(views[1:], 1.0/60)
	if len(s.units) != 1 || s.units[0].id != 2 {
		t.Errorf("after removal: %+v", s.units)
	}
}

// BenchmarkAnimUpdate is the per-frame CPU cost of animating 500 moving
// units (state update + poses), without drawing.
func BenchmarkAnimUpdate(b *testing.B) {
	ids := []protocol.DefID{defs.Commander, defs.BotRaider, defs.VehicleTank, defs.AirFighter, defs.AirFabricator, defs.NavalDestroyer, defs.BotFactory}
	views := make([]unitView, 500)
	for i := range views {
		info := *defInfo(ids[i%len(ids)])
		u := protocol.UnitState{ID: protocol.EntityID(i + 1), Def: info.ID, Built: 1, Building: protocol.EntityID(i % 2)}
		views[i] = makeView(u, info, mathx.V3(0, 500, 0), mathx.V3(0, 500, 0), mathx.V3(0, 0, 1))
		views[i].speed, views[i].turn = 20, 0.3
	}
	var s animState
	b.ResetTimer()
	for range b.N {
		s.update(views, 1.0/60)
	}
}

func TestAnimStep(t *testing.T) {
	for _, c := range []struct {
		frame  float64
		paused bool
		want   float64
	}{
		{1.0 / 60, false, 1.0 / 60},
		{0.1, false, maxAnimStep},
		{2.5, false, maxAnimStep}, // a stall
		{-0.01, false, 0},
		{1.0 / 60, true, 0},
		{2.5, true, 0},
	} {
		if got := animStep(c.frame, c.paused); got != c.want {
			t.Errorf("animStep(%v, %v) = %v, want %v", c.frame, c.paused, got, c.want)
		}
	}
}
