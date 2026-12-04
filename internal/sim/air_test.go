package sim

import (
	"math"
	"slices"
	"testing"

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

// G4: a unit leaving the air factory starts near the ground and climbs to
// cruise altitude, changing height by at most climbStep per tick (no
// teleporting), while flying to the rally point.
func TestAirTakeoffClimbsSmoothly(t *testing.T) {
	w, base := combatWorld()
	f := spawn(t, w, defs.AirFactory, 1, base)
	f.Rally = at(w, base, 200, 0)
	if !w.spawnFromFactory(f, defs.Get(defs.AirFighter)) {
		t.Fatal("factory did not spawn")
	}
	u := w.Units[len(w.Units)-1]
	cruise := cruiseAltitude(u.Def, w.Body(u.Body))
	prev := heightAboveGround(w, u)
	if prev > u.Def.Radius+1e-6 {
		t.Fatalf("new fighter starts %v above ground, want near the ground (<= %v)", prev, u.Def.Radius)
	}
	ticks := 0
	for ; ticks < 10*TickRate && u.Alt < cruise; ticks++ {
		w.Step(nil)
		h := heightAboveGround(w, u)
		if d := math.Abs(h - prev); d > climbStep+1e-6 {
			t.Fatalf("tick %d: height above ground jumped %v (max %v per tick)", ticks, d, climbStep)
		}
		if math.Abs(h-u.Alt) > 1e-6 {
			t.Fatalf("tick %d: drawn height %v != Alt %v", ticks, h, u.Alt)
		}
		prev = h
	}
	if u.Alt != cruise {
		t.Fatalf("still at %v after %d ticks, want cruise %v", u.Alt, ticks, cruise)
	}
	if want := int(math.Ceil((cruise - u.Def.Radius) / climbStep)); ticks != want {
		t.Errorf("climb took %d ticks, want %d", ticks, want)
	}
	if u.Pos.Norm().AngleTo(base) < 1e-3 || len(u.Orders) == 0 && u.Pos.Norm().AngleTo(f.Rally.Norm()) > 0.02 {
		t.Error("fighter did not fly toward the rally point while climbing")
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

// G4: weapon range ignores altitude. A commander hits a fighter 70 away
// horizontally (70 up; 3D that is ~99, beyond 80 + radius), and a bomber
// hits a bot 40 away horizontally from 70 up.
func TestRangeIgnoresAltitude(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	fighter := spawn(t, w, defs.AirFighter, 2, at(w, base, 70, 0))
	if d := c.Pos.Sub(fighter.Pos).Len(); d <= c.Def.Weapon.Range+fighter.Def.Radius {
		t.Fatalf("setup: fighter is within 3D range anyway (%v)", d)
	}
	if !inRange(c, fighter) {
		t.Fatal("commander cannot reach a fighter 70 away horizontally")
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
		t.Error("commander never hit the fighter")
	}
}
