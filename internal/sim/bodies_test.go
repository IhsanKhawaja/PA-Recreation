package sim

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

func moonConfig(seed uint64) Config {
	cfg := DefaultConfig()
	cfg.Seed = seed
	cfg.Moon = true
	return cfg
}

func TestMoonIsSecondBodyWithOwnTerrain(t *testing.T) {
	w := New(moonConfig(1))
	if len(w.Bodies) != 2 || w.Bodies[0].ID != 1 || w.Bodies[1].ID != MoonID {
		t.Fatalf("bodies = %d, want home (1) and moon (2)", len(w.Bodies))
	}
	home, moon := w.Body(1), w.Body(MoonID)
	if moon.Radius != home.Radius*MoonRadiusFactor || moon.Terrain == nil || moon.Nav == nil {
		t.Fatalf("moon radius %v terrain %v nav %v", moon.Radius, moon.Terrain != nil, moon.Nav != nil)
	}
	if moon.Terrain.Radius != moon.Radius || len(moon.Terrain.MetalSpots) != MoonMetalSpots {
		t.Fatalf("moon terrain radius %v, %d metal spots", moon.Terrain.Radius, len(moon.Terrain.MetalSpots))
	}
	if len(moon.Terrain.Cells) >= len(home.Terrain.Cells) {
		t.Fatalf("moon has %d cells, home %d: expected a coarser icosphere", len(moon.Terrain.Cells), len(home.Terrain.Cells))
	}
	water := float64(moon.Terrain.WaterCount()) / float64(len(moon.Terrain.Cells))
	if math.Abs(water-MoonWaterFraction) > 0.02 {
		t.Fatalf("moon water %.3f, want ~%.2f", water, MoonWaterFraction)
	}
	// Its own nav graph: a land path between two land cells of the moon.
	var land []int32
	for i, wet := range moon.Terrain.Water {
		if !wet {
			land = append(land, int32(i))
		}
	}
	from, to := land[0], land[len(land)-1]
	if moon.Nav.Reachable(protocol.LayerLand, from, to) {
		if p := moon.Nav.FindPath(protocol.LayerLand, from, to).Waypoints; len(p) == 0 || p[len(p)-1] != to {
			t.Fatalf("moon land path %v does not reach %d", p, to)
		}
	}
	// Players start on the home planet.
	for _, p := range w.Players {
		if c := w.Unit(p.Commander); c == nil || c.Body != 1 {
			t.Fatalf("player %d commander not on body 1", p.ID)
		}
	}
	// Terrain(2) is served like the home terrain.
	td, ok := w.Terrain(MoonID)
	if !ok || td.Body != MoonID || td.Radius != moon.Radius || len(td.Cells) != len(moon.Terrain.Cells) {
		t.Fatalf("Terrain(2) ok=%v body %d radius %v", ok, td.Body, td.Radius)
	}
}

// The moon has its own RNG stream: the home planet, spawns and world RNG are
// the same with and without it, and different seeds give different moons.
func TestMoonIndependentOfHomeWorld(t *testing.T) {
	with, without := New(moonConfig(3)), New(func() Config { c := moonConfig(3); c.Moon = false; return c }())
	if !reflect.DeepEqual(with.Body(1).Terrain.Heights, without.Body(1).Terrain.Heights) {
		t.Fatal("home terrain changed when the moon was added")
	}
	if !reflect.DeepEqual(with.Snapshot().Units, without.Snapshot().Units) {
		t.Fatal("spawns changed when the moon was added")
	}
	if with.Rand().Uint64() != without.Rand().Uint64() {
		t.Fatal("world RNG changed when the moon was added")
	}
	other := New(moonConfig(4))
	if reflect.DeepEqual(with.Body(MoonID).Terrain.Heights, other.Body(MoonID).Terrain.Heights) {
		t.Fatal("seeds 3 and 4 gave the same moon")
	}
	again := New(moonConfig(3))
	if !reflect.DeepEqual(with.Body(MoonID).Terrain, again.Body(MoonID).Terrain) ||
		!reflect.DeepEqual(with.Body(MoonID).Orbit, again.Body(MoonID).Orbit) {
		t.Fatal("same seed gave a different moon")
	}
}

func TestMoonOrbitFollowsFormula(t *testing.T) {
	w := New(moonConfig(1))
	moon := w.Body(MoonID)
	o := *moon.Orbit
	if o.Parent != 1 || o.Radius != w.Body(1).Radius*MoonOrbitFactor || o.PeriodTicks != MoonPeriodTicks {
		t.Fatalf("orbit %+v", o)
	}
	start := moon.Pos
	if want, _ := o.At(0); start != want {
		t.Fatalf("tick 0 pos %v, want %v", start, want)
	}
	prev := start
	for n := uint64(1); n <= 300; n++ {
		w.Step(nil)
		want, vel := o.At(n)
		if moon.Pos != want || moon.Vel != vel {
			t.Fatalf("tick %d: pos %v vel %v, want %v %v", n, moon.Pos, moon.Vel, want, vel)
		}
		if d := moon.Pos.Len(); math.Abs(d-o.Radius) > 1e-9 {
			t.Fatalf("tick %d: distance %v, want %v", n, d, o.Radius)
		}
		// Velocity matches the motion between ticks (central difference ~ chord).
		if fd := moon.Pos.Sub(prev).Scale(TickRate); fd.Sub(vel).Len() > 0.01*vel.Len() {
			t.Fatalf("tick %d: finite-difference velocity %v vs %v", n, fd, vel)
		}
		prev = moon.Pos
	}
	if p, _ := o.At(MoonPeriodTicks); p != start {
		t.Fatalf("after one period the moon is at %v, not back at %v", p, start)
	}
	// The orbit plane is tilted: the moon leaves the home equator.
	maxY := 0.0
	for n := uint64(0); n < MoonPeriodTicks; n += 100 {
		p, _ := o.At(n)
		maxY = math.Max(maxY, math.Abs(p.Y))
	}
	if want := o.Radius * math.Sin(MoonInclination); math.Abs(maxY-want) > 0.01*o.Radius {
		t.Fatalf("max |y| %v, want ~%v", maxY, want)
	}
	// The home planet stays put.
	if w.Body(1).Pos != (mathx.Vec3{}) {
		t.Fatalf("home moved to %v", w.Body(1).Pos)
	}
}

// twinMoon makes the moon an exact copy of the (all-land) home terrain, so
// the same direction is the same planet-local position on both bodies: only
// the BodyID tells two units apart.
func twinMoon(t *testing.T) *World {
	t.Helper()
	w := New(moonConfig(1))
	allLand(w)
	clearUnits(w)
	home, moon := w.Body(1), w.Body(MoonID)
	moon.Terrain, moon.Radius, moon.Nav = home.Terrain, home.Radius, nav.FromPlanet(home.Terrain)
	return w
}

// crossBodySetup puts an armed bot and turret of each player near the same
// spot, player 1 on body 1 and player 2 on body b2.
func crossBodySetup(t *testing.T, w *World, b2 protocol.BodyID) (units []*Unit) {
	t.Helper()
	base := mathx.V3(0.3, 0.8, 0.5).Norm()
	put := func(id protocol.DefID, owner protocol.PlayerID, body protocol.BodyID, dir mathx.Vec3) {
		u := w.SpawnUnit(defs.Get(id), owner, body, dir)
		if u == nil {
			t.Fatalf("spawn %s on body %d failed", id, body)
		}
		units = append(units, u)
	}
	put(defs.BotRaider, 1, 1, base)
	put(defs.BotRaider, 2, b2, at(w, base, 3, 0)) // overlapping if on the same body
	put(defs.DefenseTurret, 1, 1, at(w, base, 0, 40))
	put(defs.DefenseTurret, 2, b2, at(w, base, 0, 40)) // same local position as player 1's turret
	return units
}

func TestUnitsOnDifferentBodiesNeverInteract(t *testing.T) {
	// Control: on the same body the same setup fights and pushes apart, so
	// the cross-body run below can fail.
	same := twinMoon(t)
	cu := crossBodySetup(t, same, 1)
	b0 := cu[1].Pos
	shot := false
	for range 60 {
		same.Step(nil)
		shot = shot || len(same.Projectiles) > 0 || cu[0].WeaponTarget() != 0
	}
	if !shot || cu[1].Pos == b0 && cu[1].Health == cu[1].Def.MaxHealth {
		t.Fatal("control: units on the same body neither fought nor separated")
	}

	w := twinMoon(t)
	us := crossBodySetup(t, w, MoonID)
	if us[3].Pos != us[2].Pos {
		t.Fatalf("setup: turrets should share a local position (%v vs %v)", us[2].Pos, us[3].Pos)
	}
	start := make([]mathx.Vec3, len(us))
	for i, u := range us {
		start[i] = u.Pos
	}
	// Player 1's bot is told to attack player 2's bot on the other body.
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{us[0].ID}, Target: us[1].ID}})
	if len(us[0].Orders) != 0 {
		t.Fatalf("attack order on a unit on another body kept: %+v", us[0].Orders)
	}
	for range 200 {
		w.Step(nil)
		if len(w.Projectiles) > 0 {
			t.Fatalf("tick %d: a projectile was fired across bodies", w.Tick())
		}
		for i, u := range us {
			if u.WeaponTarget() != 0 {
				t.Fatalf("tick %d: unit %d targets %d on another body", w.Tick(), u.ID, u.WeaponTarget())
			}
			if u.Health != u.Def.MaxHealth || u.Pos != start[i] {
				t.Fatalf("tick %d: unit %d changed (hp %v, moved %v)", w.Tick(), u.ID, u.Health, u.Pos.Sub(start[i]).Len())
			}
		}
	}
}

func TestMoveOnMoon(t *testing.T) {
	w := New(moonConfig(1))
	moon := w.Body(MoonID)
	// Two land cells of the moon in the same component, some distance apart.
	var from, to int32 = -1, -1
	for i, wet := range moon.Terrain.Water {
		if wet {
			continue
		}
		if from < 0 {
			from = int32(i)
			continue
		}
		d := moon.Terrain.Cells[from].AngleTo(moon.Terrain.Cells[i]) * moon.Radius
		if d > 60 && d < 120 && moon.Nav.Reachable(protocol.LayerLand, from, int32(i)) {
			to = int32(i)
			break
		}
	}
	if to < 0 {
		t.Fatal("setup: no reachable land cell pair on the moon")
	}
	u := w.SpawnUnit(defs.Get(defs.BotRaider), 1, MoonID, moon.Terrain.Cells[from])
	goal := moon.Terrain.Cells[to].Scale(moon.Terrain.Heights[to])
	// A move order naming the wrong body is ignored.
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: goal}})
	if len(u.Orders) != 0 {
		t.Fatal("move order for body 1 accepted by a unit on the moon")
	}
	move(w, u, goal, false)
	if !stepUntil(w, 40*TickRate, func() bool { return len(u.Orders) == 0 }) {
		t.Fatalf("bot on the moon did not arrive (still %.1f away)", u.Pos.Norm().AngleTo(goal.Norm())*moon.Radius)
	}
	if d := u.Pos.Norm().AngleTo(goal.Norm()) * moon.Radius; d > 5 {
		t.Fatalf("bot stopped %.1f from the goal", d)
	}
	if r := u.Pos.Len(); math.Abs(r-moon.Terrain.HeightAt(u.Pos)) > 1e-6 {
		t.Fatalf("bot not snapped to moon terrain: radius %v, ground %v", r, moon.Terrain.HeightAt(u.Pos))
	}
}

func TestSnapshotCarriesBothBodies(t *testing.T) {
	w := New(moonConfig(1))
	for range 10 {
		w.Step(nil)
	}
	s := w.Snapshot()
	if len(s.Bodies) != 2 {
		t.Fatalf("snapshot has %d bodies", len(s.Bodies))
	}
	for i, b := range w.Bodies {
		got := s.Bodies[i]
		if got.ID != b.ID || got.Pos != b.Pos || got.Vel != b.Vel || got.Radius != b.Radius {
			t.Fatalf("body %d state %+v, want pos %v vel %v radius %v", b.ID, got, b.Pos, b.Vel, b.Radius)
		}
	}
	if s.Bodies[1].Vel.Len() == 0 || s.Bodies[1].Pos.Len() == 0 {
		t.Fatal("moon state has no motion")
	}
}

func TestMoonDeterminism(t *testing.T) {
	run := func(moon bool) uint64 {
		cfg := moonConfig(7)
		cfg.Moon = moon
		w := New(cfg)
		var bot *Unit
		if moon {
			m := w.Body(MoonID)
			i := slices.Index(m.Terrain.Water, false)
			bot = w.SpawnUnit(defs.Get(defs.BotRaider), 1, MoonID, m.Terrain.Cells[i])
		}
		for n := range 600 {
			var cmds []protocol.Command
			if bot != nil && n == 5 {
				cmds = []protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{bot.ID}, Body: MoonID,
					Pos: at(w, bot.Pos.Norm(), 60, 20).Scale(w.Body(MoonID).Radius)}}
			}
			w.Step(cmds)
		}
		return w.Hash()
	}
	a, b, off := run(true), run(true), run(false)
	if a != b {
		t.Fatalf("moon runs differ: %x vs %x", a, b)
	}
	if a == off {
		t.Fatal("moon state is not in the state digest")
	}
}
