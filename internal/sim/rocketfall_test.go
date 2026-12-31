package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// away puts player 2's commander on the other side of the planet.
func away(w *World, from mathx.Vec3) {
	b, u := w.Body(1), w.Unit(w.Player(2).Commander)
	u.settle(b, from.Norm().Neg(), b.Terrain.CellAt(from.Norm().Neg()))
}

// letGo runs w until a rocket has begun to fall, and returns it as player 1 sees it.
func letGo(t *testing.T, w *World) protocol.FallState {
	t.Helper()
	if !stepUntil(w, protocol.LiftTicks+5, func() bool { return len(w.falls) > 0 }) {
		t.Fatal("no rocket fell")
	}
	s := w.SnapshotFor(1).Falls
	if len(s) != 1 || s[0].Left <= 0 || s[0].Left > protocol.FallTicks || s[0].From.Len() <= s[0].To.Len() {
		t.Fatalf("player 1 sees %+v", s)
	}
	return s[0]
}

// A spent rocket lands beside its pad when it says, and hurts the units around the spot, those of
// friend and foe, but no building, finished or not, nobody in the air, and nobody farther away.
func TestRocketLands(t *testing.T) {
	w, pad, _, _, _ := launched(t, defs.OrbitalProbe)
	b := w.Body(1)
	away(w, pad.Pos)
	f := letGo(t, w)
	if d := surfaceDist(b, f.To, pad.Pos); d < 40 || d > 130 {
		t.Errorf("it lands %.0f from its pad", d)
	}
	east := mathx.V3(0, 1, 0).Cross(f.To).Norm()
	put := func(def protocol.DefID, owner protocol.PlayerID, off float64) *Unit {
		u := spawn(t, w, def, owner, f.To.Add(east.Scale(off)))
		return u
	}
	mine, foe := put(defs.VehicleFabricator, 1, 0), put(defs.VehicleFabricator, 2, 9)
	plant, plane, far := put(defs.EnergyPlant, 1, -12), put(defs.AirFabricator, 1, 0), put(defs.VehicleFabricator, 1, 40)
	theirs, site := put(defs.EnergyPlant, 2, 22), put(defs.EnergyPlant, 1, -24)
	site.Built, site.Health = 0.01, 5 // just begun
	for range f.Left - 1 {
		w.Step(nil)
	}
	for _, u := range []*Unit{mine, foe, plant, theirs, plane, far} {
		if u.Health != u.Def.MaxHealth {
			t.Fatalf("%s has %.1f of %.1f before it landed", u.Def.ID, u.Health, u.Def.MaxHealth)
		}
	}
	w.Step(nil)
	if len(w.falls) != 0 || len(w.Snapshot().Falls) != 0 {
		t.Error("it is still falling")
	}
	if mine.Health > 0 || foe.Health > 0 {
		t.Errorf("under it: %.0f and %.0f left", mine.Health, foe.Health)
	}
	if plant.Health != plant.Def.MaxHealth || theirs.Health != theirs.Def.MaxHealth || site.Health < 5 {
		t.Errorf("buildings: %.0f and %.0f left, %.0f of one just begun", plant.Health, theirs.Health, site.Health)
	}
	if plane.Health != plane.Def.MaxHealth || far.Health != far.Def.MaxHealth {
		t.Errorf("in the air %.0f, away %.0f", plane.Health, far.Health)
	}
	if k := w.Player(1).Kills; k != 1 {
		t.Errorf("%d kills, one's own counted?", k)
	}
}

// In a base full of buildings and workers, ten rockets hurt nothing that stood there.
func TestRocketSparesItsBase(t *testing.T) {
	w, pad, _, base, _ := launched(t, defs.OrbitalProbe)
	for i := range 9 {
		x := float64(i%3)*34 + 25
		z := float64(i/3)*34 - 34
		if d := (x-60)*(x-60) + z*z; d > 30*30 {
			spawn(t, w, defs.EnergyPlant, 1, at(w, base, x, z))
			spawn(t, w, defs.VehicleFabricator, 1, at(w, base, x+12, z))
		}
	}
	queue(w, pad, defs.OrbitalProbe, 10, false)
	landed := 0
	for range 400 * TickRate {
		rich(w)
		if pad.build.def != "" {
			pad.build.progress = 1
		}
		was := len(w.falls)
		w.Step(nil)
		if len(w.falls) < was {
			landed++
		}
		if landed == 11 {
			break
		}
	}
	if landed != 11 {
		t.Fatalf("%d rockets landed", landed)
	}
	for _, u := range w.Units {
		if u.Owner == 1 && u.Health < u.Def.MaxHealth {
			t.Errorf("%s has %.0f of %.0f", u.Def.ID, u.Health, u.Def.MaxHealth)
		}
	}
}

// No rocket hurts the launcher it came from: not in a base packed with buildings, where it burns
// up instead of landing, nor if it should come down right on the pad.
func TestRocketSparesItsLauncher(t *testing.T) {
	w, pad, _, base, _ := launched(t, defs.OrbitalProbe)
	away(w, pad.Pos)
	for x := -7; x <= 7; x++ {
		for z := -7; z <= 7; z++ {
			if x*x+z*z >= 4 {
				w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, 1, at(w, base, 60+22*float64(x), 22*float64(z)))
			}
		}
	}
	queue(w, pad, defs.OrbitalProbe, 5, false)
	up := 0
	for n := len(w.Units); up < 5; {
		rich(w)
		if pad.build.def != "" {
			pad.build.progress = 1
		}
		if w.Step(nil); len(w.Units) > n {
			n, up = len(w.Units), up+1
		}
		if len(w.falls) > 0 {
			t.Fatal("a rocket lands in a base without room")
		}
		if w.Tick() > 400*TickRate {
			t.Fatalf("%d rockets left", up)
		}
	}
	for range protocol.LiftTicks + protocol.FallTicks + 5 {
		w.Step(nil)
	}
	for _, u := range w.Units {
		if u.Owner == 1 && u.Health < u.Def.MaxHealth {
			t.Errorf("%s has %.0f of %.0f", u.Def.ID, u.Health, u.Def.MaxHealth)
		}
	}

	other := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 18))
	w.falls = append(w.falls, rocketFall{id: 1 << 30, owner: 1, body: 1, from: pad.Pos.Scale(1.3), to: pad.Pos, left: 1})
	was := other.Health
	w.Step(nil)
	if pad.Health != pad.Def.MaxHealth || other.Health >= was || len(w.falls) != 0 {
		t.Errorf("right on the pad: the launcher has %.0f, the tank beside it %.0f of %.0f", pad.Health, other.Health, was)
	}
}

// A rocket keeps off the way of its side's units and off its buildings, and picks the next spot; that of an enemy it doesn't avoid.
func TestRocketKeepsClear(t *testing.T) {
	spot := func(prepare func(w *World, to mathx.Vec3)) mathx.Vec3 {
		w, pad, u, _, _ := launched(t, defs.OrbitalProbe)
		away(w, pad.Pos)
		to, _ := w.fallSpot(u, w.Body(1))
		if prepare != nil {
			prepare(w, to)
		}
		to, _ = w.fallSpot(u, w.Body(1))
		return to
	}
	plain := spot(nil)
	east := mathx.V3(0, 1, 0).Cross(plain).Norm()
	for _, c := range []struct {
		name  string
		moves bool
		put   func(w *World, to mathx.Vec3)
	}{
		{"a building", true, func(w *World, to mathx.Vec3) { spawn(t, w, defs.EnergyPlant, 1, to) }},
		{"a tank on its way", true, func(w *World, to mathx.Vec3) {
			v := spawn(t, w, defs.VehicleTank, 1, to.Scale(w.Body(1).Radius).Add(east.Scale(-35)))
			v.combat.vel = east.Scale(v.Def.Speed * TickDT)
		}},
		{"an enemy", false, func(w *World, to mathx.Vec3) { spawn(t, w, defs.VehicleTank, 2, to) }},
	} {
		if moved := spot(c.put) != plain; moved != c.moves {
			t.Errorf("%s: moved %v", c.name, moved)
		}
	}
}

// The owner always sees a rocket fall, and an enemy only when it sees the pad or the spot.
func TestRocketFallSeen(t *testing.T) {
	w, pad, _, _, _ := launched(t, defs.OrbitalProbe)
	away(w, pad.Pos)
	f := letGo(t, w)
	if s := w.SnapshotFor(2).Falls; len(s) != 0 {
		t.Errorf("player 2, far away, sees %+v", s)
	}
	spawn(t, w, defs.VehicleTank, 2, f.To)
	for range 10 {
		w.Step(nil)
	}
	if s := w.SnapshotFor(2).Falls; len(s) != 1 || s[0].To != f.To {
		t.Errorf("player 2, there, sees %+v", s)
	}
}
