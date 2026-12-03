package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// T18: structures are solid for land and naval units. A unit may overlap a
// structure by up to SolidOverlap of its own radius (soft, separation pushes
// it out), but a step never ends deeper than that and deeper than it started.

// depthIn is how far u is inside structure s's footprint, as a fraction of
// their combined radii (0 = touching, < 0 = apart), by surface distance.
func depthIn(w *World, u, s *Unit) float64 {
	sum := u.Def.Radius + s.Def.Radius
	return (sum - surfaceDist(w.Body(u.Body), u.Pos, s.Pos)) / sum
}

// coreDepth is how far u's center is inside the distance it may not get
// closer than to s (solidDist), in world units (≤ 0 = outside).
func coreDepth(w *World, u, s *Unit) float64 {
	return solidDist(u, s) - surfaceDist(w.Body(u.Body), u.Pos, s.Pos)
}

// solidScene is an all-land planet with no units, centered on (0, 0, 1).
func solidScene() (*World, mathx.Vec3, float64) {
	w := New(DefaultConfig())
	allLand(w)
	clearUnits(w)
	return w, mathx.V3(0, 0, 1), w.Bodies[0].Terrain.Radius
}

// checkSolid fails if u ends a tick inside any structure's solid core deeper
// than at the previous tick (prev, updated in place).
func checkSolid(t *testing.T, w *World, u *Unit, structs []*Unit, prev map[protocol.EntityID][]float64) {
	t.Helper()
	p := prev[u.ID]
	if p == nil {
		p = make([]float64, len(structs))
		for i, s := range structs {
			p[i] = coreDepth(w, u, s)
		}
		prev[u.ID] = p
		return
	}
	for i, s := range structs {
		d := coreDepth(w, u, s)
		if d > 1e-6 && d > p[i]+1e-6 {
			t.Fatalf("tick %d: unit %d went %.3f → %.3f deep into structure %d", w.Tick(), u.ID, p[i], d, s.ID)
		}
		p[i] = d
	}
}

// The T17 finding: a commander walled in by a ring of 12 overlapping turrets
// walked straight through it. Now it must never end a tick inside a turret,
// and it must give the order up (there is no way out) instead of pressing on.
func TestCommanderCannotWalkThroughTurretRing(t *testing.T) {
	w, center, radius := solidScene()
	tur := defs.Get(defs.DefenseTurret)
	var ring []*Unit
	for k := range 12 {
		a := float64(k) * 2 * math.Pi / 12
		ring = append(ring, w.SpawnUnit(tur, 1, 1, offset(center, radius, 22*math.Cos(a), 22*math.Sin(a))))
	}
	c := w.SpawnUnit(defs.Get(defs.Commander), 1, 1, center)
	target := offset(center, radius, 120, 10)
	move(w, c, target.Scale(radius), false)
	prev := map[protocol.EntityID][]float64{}
	checkSolid(t, w, c, ring, prev)
	for range 30 * TickRate {
		w.Step(nil)
		checkInvariants(t, w, c)
		checkSolid(t, w, c, ring, prev)
		if len(c.Orders) == 0 {
			break
		}
	}
	if d := surfaceDist(w.Body(1), c.Pos, center.Scale(radius)); d > 22 {
		t.Fatalf("commander got %.1f from the ring center (ring radius 22): it passed through", d)
	}
	if len(c.Orders) != 0 {
		t.Fatalf("commander still pressing on after 30 s: %+v", c.Orders)
	}
}

// A unit spawned by a factory whose exit is covered by another structure
// (here a turret placed right in front of it, the spawn point between the
// turret's center and the factory) gets out without ever going deeper in, and
// reaches the factory's rally point beyond the turret.
func TestFactorySpawnGetsOutOfStructure(t *testing.T) {
	w, center, radius := solidScene()
	fac := w.SpawnUnit(defs.Get(defs.VehicleFactory), 1, 1, center)
	up := fac.Pos.Norm()
	fwd := fac.Forward
	tur := defs.Get(defs.DefenseTurret)
	tPos, _ := advance(up, fwd, (fac.Def.Radius+defs.Get(defs.VehicleTank).Radius+7)/radius)
	turret := w.SpawnUnit(tur, 1, 1, tPos)
	rally, _ := advance(up, fwd, (fac.Def.Radius+90)/radius)
	fac.Rally = rally.Scale(radius)
	tank := defs.Get(defs.VehicleTank)
	if !w.spawnFromFactory(fac, tank) {
		t.Fatal("test setup: spawn failed")
	}
	u := w.Units[len(w.Units)-1]
	structs := []*Unit{fac, turret}
	if d := depthIn(w, u, turret); d <= SeparationSlack {
		t.Fatalf("test setup: spawned unit not inside the turret (depth %.3f)", d)
	}
	prev := map[protocol.EntityID][]float64{}
	checkSolid(t, w, u, structs, prev)
	for range 20 * TickRate {
		w.Step(nil)
		checkInvariants(t, w, u)
		checkSolid(t, w, u, structs, prev)
		if len(u.Orders) == 0 {
			break
		}
	}
	if d := depthIn(w, u, turret); d > SeparationSlack {
		t.Fatalf("unit still %.3f deep in the turret", d)
	}
	if d := surfaceDist(w.Body(1), u.Pos, fac.Rally); len(u.Orders) > 0 || d > 10 {
		t.Fatalf("unit %.1f from the rally point with orders %+v", d, u.Orders)
	}
}

// An idle unit that a structure was placed on top of is pushed out, never in.
func TestIdleUnitPushedOutOfStructure(t *testing.T) {
	w, center, radius := solidScene()
	plant := w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, 1, center)
	u := w.SpawnUnit(defs.Get(defs.BotRaider), 1, 1, offset(center, radius, 3, 1))
	prev := map[protocol.EntityID][]float64{}
	checkSolid(t, w, u, []*Unit{plant}, prev)
	for range 5 * TickRate {
		w.Step(nil)
		checkSolid(t, w, u, []*Unit{plant}, prev)
	}
	// Separation stops pushing within the slack band (measured in its own
	// tangent plane), so allow a little more than the band here.
	if d := depthIn(w, u, plant); d > 2*SeparationSlack {
		t.Fatalf("idle unit still %.3f deep in the plant", d)
	}
}

// A crowd of 30 tanks ordered straight through a factory flows around it:
// no tank ever ends a tick inside the factory, and they all arrive.
func TestCrowdFlowsAroundStructure(t *testing.T) {
	w, center, radius := solidScene()
	fac := w.SpawnUnit(defs.Get(defs.BotFactory), 1, 1, center)
	tank := defs.Get(defs.VehicleTank)
	var ids []protocol.EntityID
	var tanks []*Unit
	for i := range 6 {
		for j := range 5 {
			u := w.SpawnUnit(tank, 1, 1, offset(center, radius, -70-float64(i)*12, float64(j-2)*12))
			ids = append(ids, u.ID)
			tanks = append(tanks, u)
		}
	}
	target := offset(center, radius, 90, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: ids, Body: 1, Pos: target.Scale(radius)}})
	prev := map[protocol.EntityID][]float64{}
	for _, u := range tanks {
		checkSolid(t, w, u, []*Unit{fac}, prev)
	}
	for range 60 * TickRate {
		w.Step(nil)
		busy := 0
		for _, u := range tanks {
			checkSolid(t, w, u, []*Unit{fac}, prev)
			if len(u.Orders) > 0 {
				busy++
			}
		}
		if busy == 0 {
			break
		}
	}
	for _, u := range tanks {
		if d := surfaceDist(w.Body(1), u.Pos, target); len(u.Orders) > 0 || d > 60 {
			t.Fatalf("tank %d ended %.1f from the target with orders %+v", u.ID, d, u.Orders)
		}
	}
}

// Air units ignore structures: a fighter flies straight over a factory.
func TestAirIgnoresStructures(t *testing.T) {
	w, center, radius := solidScene()
	w.SpawnUnit(defs.Get(defs.BotFactory), 1, 1, center)
	f := w.SpawnUnit(defs.Get(defs.AirFighter), 1, 1, offset(center, radius, -40, 0))
	move(w, f, offset(center, radius, 40, 0).Scale(radius), false)
	minD := math.Inf(1)
	for range 5 * TickRate {
		w.Step(nil)
		minD = math.Min(minD, surfaceDist(w.Body(1), f.Pos, center))
	}
	if minD > 2 {
		t.Fatalf("fighter passed %.1f from the factory center, want straight over it", minD)
	}
}
