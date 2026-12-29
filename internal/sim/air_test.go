package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// heightAboveGround is how far u is above max(ground, sea) under it.
func heightAboveGround(w *World, u *Unit) float64 {
	pl := w.Body(u.Body).Terrain
	dir := u.Pos.Norm()
	return u.Pos.Len() - math.Max(pl.HeightAt(dir), pl.SeaLevel)
}

// G4: each air unit flies at its own def's CruiseAltitude, not a global one.
func TestAirAltitudeComesFromDefs(t *testing.T) {
	w, base := combatWorld()
	fighter := spawn(t, w, defs.AirFighter, 1, base)
	cruise := cruiseAltitude(fighter.Def, w.Body(1)) // AT1: scaled by the atmosphere
	if h := heightAboveGround(w, fighter); math.Abs(h-cruise) > 1e-6 {
		t.Fatalf("fighter %v above ground, want %v", h, cruise)
	}
	low := *defs.Get(defs.AirFighter)
	low.ID, low.CruiseAltitude = "low_fighter", 20
	u := w.SpawnUnit(&low, 1, 1, at(w, base, 40, 0))
	for range 2 * TickRate {
		w.Step(nil)
	}
	want := float64(cruise*20) / defs.AirCruise
	if h := heightAboveGround(w, u); math.Abs(h-want) > 1e-6 {
		t.Fatalf("custom def flies %v above ground, want %v (20/70 of the fighter's)", h, want)
	}
}

// A unit leaving the air factory takes off: first a run low over the ground,
// faster than it flies, then a climb on which it slows down and turns toward
// the rally point, with no jump in height or place, and up there it flies at its
// own speed again.
func TestTakeoffRunsThenClimbs(t *testing.T) {
	for _, id := range []protocol.DefID{defs.AirFighter, defs.AirBomber, defs.AirFabricator, "gunship"} {
		w, base := combatWorld()
		f := spawn(t, w, defs.AirFactory, 1, base)
		f.Rally = at(w, base, 500, 300)
		if !w.spawnFromFactory(f, defs.Get(id)) {
			t.Fatal("factory did not spawn")
		}
		u := w.Units[len(w.Units)-1]
		own := u.Def.Speed
		cruise := cruiseAltitude(u.Def, w.Body(u.Body))
		if h := heightAboveGround(w, u); h > u.Def.Radius+1e-6 {
			t.Fatalf("%s starts %v above ground, want near the ground (<= %v)", id, h, u.Def.Radius)
		}
		ahead, from := u.Forward, u.Pos.Norm()
		slowest, alt := math.Inf(1), u.Alt
		tick := 0
		for ; tick < 10*TickRate && u.Alt < cruise; tick++ {
			w.Step(nil)
			speed := u.Pos.Norm().AngleTo(from) * u.Pos.Len() * TickRate
			from = u.Pos.Norm()
			if tick < runTicks {
				if speed < 1.2*own || u.Alt != alt {
					t.Fatalf("%s, tick %d of its run: speed %v (its own is %v), height %v", id, tick, speed, own, u.Alt)
				}
				if u.Forward.Dot(ahead) < 0.99 {
					t.Fatalf("%s turned on its run", id)
				}
				continue
			}
			slowest = min(slowest, speed)
			if d := u.Alt - alt; d < 0 || d > 1.6*climbStep {
				t.Fatalf("%s, tick %d: climbed %v in a tick", id, tick, d)
			}
			if h := heightAboveGround(w, u); math.Abs(h-u.Alt) > 1e-6 {
				t.Fatalf("%s, tick %d: height %v != Alt %v", id, tick, h, u.Alt)
			}
			alt = u.Alt
		}
		if u.Alt != cruise || u.takeoff.tick != 0 {
			t.Fatalf("%s: still at %v after %d ticks, want cruise %v", id, u.Alt, tick, cruise)
		}
		if slowest > 0.6*own || slowest < 0.4*own {
			t.Errorf("%s: slowest on the climb %v, its speed is %v", id, slowest, own)
		}
		if !stepUntil(w, 40*TickRate, func() bool { return len(u.Orders) == 0 }) || u.Pos.Norm().AngleTo(f.Rally.Norm()) > 0.02 {
			t.Errorf("%s did not fly to the rally point", id)
		}
	}
}

// The air titan stands on the ground as it is built, and takes off from there.
func TestAirTitanTakesOff(t *testing.T) {
	w, base := combatWorld()
	var frame *defs.Def
	for i := range defs.All {
		if d := &defs.All[i]; d.Becomes != "" && defs.Get(d.Becomes).Layer == protocol.LayerAir {
			frame = d
		}
	}
	u := spawn(t, w, frame.ID, 1, base)
	was := u.Pos
	w.become(u)
	for i := range 10 * TickRate {
		w.Step(nil)
		if d := u.Pos.Dist(was); d > 5 {
			t.Fatalf("tick %d: it jumped by %v", i, d)
		}
		was = u.Pos
	}
	if want := cruiseAltitude(u.Def, w.Body(1)); u.Alt != want {
		t.Errorf("at %v, want %v", u.Alt, want)
	}
}

// G4: flying over the highest peak on the planet, an air unit stays its
// cruise altitude above the ground the whole way.
func TestAirClearsMountain(t *testing.T) {
	w := New(DefaultConfig())
	clearUnits(w)
	b := w.Bodies[0]
	pl := b.Terrain
	peak := pl.Cells[slices.Index(pl.Heights, slices.Max(pl.Heights))]
	start := at(w, peak, -150, 0)
	goal := at(w, peak, 150, 0)
	u := spawn(t, w, defs.AirBomber, 1, start)
	move(w, u, goal.Scale(b.Radius), false)
	minAngle := math.Pi
	for tick := 0; tick < 20*TickRate && len(u.Orders) > 0; tick++ {
		w.Step(nil)
		dir := u.Pos.Norm()
		minAngle = math.Min(minAngle, dir.AngleTo(peak))
		if clear := u.Pos.Len() - pl.HeightAt(dir); clear < u.Def.CruiseAltitude-1e-6 {
			t.Fatalf("tick %d: only %v above the ground (cruise %v)", tick, clear, u.Def.CruiseAltitude)
		}
	}
	if len(u.Orders) > 0 {
		t.Fatal("bomber did not finish crossing the mountain")
	}
	if d := float64(minAngle * b.Radius); d > 10 {
		t.Fatalf("path passed %v from the peak, test did not cross it", d)
	}
}

// G4: weapon range ignores altitude. An AA Turret hits a fighter 140 away
// horizontally (in 3D that is beyond its range of 150), and a bomber
// hits a bot 40 away horizontally from 70 up.
func TestRangeIgnoresAltitude(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.AATurret, 1, base)
	fighter := spawn(t, w, defs.AirFighter, 2, at(w, base, 140, 0))
	if d := c.Pos.Sub(fighter.Pos).Len(); d <= c.Def.Weapon.Range+fighter.Def.Radius {
		t.Fatalf("setup: fighter is within 3D range anyway (%v)", d)
	}
	if !inRange(c, fighter) {
		t.Fatal("AA turret cannot reach a fighter 140 away horizontally")
	}
	bomber := spawn(t, w, defs.AirBomber, 1, at(w, base, 0, 200))
	bot := spawn(t, w, defs.BotFabricator, 2, at(w, base, 40, 200))
	if !inRange(bomber, bot) {
		t.Fatal("bomber cannot reach a bot 40 away horizontally")
	}
	ok := stepUntil(w, 6*TickRate, func() bool { return bot.Health < bot.Def.MaxHealth })
	if !ok {
		t.Fatal("bomber never hit the bot below it")
	}
	if fighter.Health >= fighter.Def.MaxHealth {
		t.Error("AA turret never hit the fighter")
	}
}
