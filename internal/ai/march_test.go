package ai

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// marchScene is a scene whose enemy commander stands far away on a cell the
// AI's units can walk to, and the first wave on its way there.
func marchScene(t *testing.T) (*scene, *Player, []protocol.EntityID) {
	t.Helper()
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0)) // fills p.walk
	best := int32(-1)
	for c, d := range p.walk {
		if !math.IsInf(d, 1) && d > 1400 && (best < 0 || d < p.walk[best]) {
			best = int32(c)
		}
	}
	if best < 0 {
		t.Fatal("no land cell 1400 from the base")
	}
	sc.unit(1).Pos = sc.td.Cells[best].Scale(sc.td.Radius)
	p = New(2, sc.td)
	wave, _ := launch(t, sc, p, 10, firstWave)
	if len(p.active) != 1 || len(p.active[0].stops) < 2 {
		t.Fatalf("want a wave with at least two stops, got %+v", p.active)
	}
	return sc, p, wave
}

// put moves units to pos, spread a little.
func (sc *scene) put(ids []protocol.EntityID, pos mathx.Vec3, orders int) {
	for i, id := range ids {
		u := sc.unit(id)
		u.Pos = pos.Add(sc.base.AnyPerp().Scale(float64(i))).Norm().Scale(sc.td.Radius)
		u.Orders = orders
	}
}

// The stops of a route lie on walkable land, in walking order from the base,
// a leg apart, and the last one is musterDist before the goal.
func TestAIRouteStops(t *testing.T) {
	sc, p, _ := marchScene(t)
	w := p.active[0]
	if w.goal != sc.unit(1).Pos {
		t.Fatalf("route leads to %v, want the enemy commander at %v", w.goal, sc.unit(1).Pos)
	}
	walk := p.walkTo(p.loc.Nearest(w.goal.Norm()))
	left := func(pos mathx.Vec3) float64 { return walk[p.loc.Nearest(pos.Norm())] }
	if first := left(sc.base) - left(w.stops[0]); first < legLength/2-40 || first > legLength*3/2+40 {
		t.Errorf("the first leg is %.0f, want about %v", first, legLength)
	}
	for i, s := range w.stops {
		if want := musterDist + legLength*float64(len(w.stops)-1-i); math.Abs(left(s)-want) > 40 {
			t.Errorf("stop %d is %.0f before the goal, want %v", i, left(s), want)
		}
	}
}

// Survivors standing a little off their stop don't wait there forever: they
// are sent on to it or count as arrived (a wave used to stall between the
// two, see the review of AI-2).
func TestAIWaveNeverStalls(t *testing.T) {
	sc, p, wave := marchScene(t)
	p.active[0].size = 300 // a horde that lost nearly everyone on the way
	stop := p.active[0].stops[0]
	side := stop.Norm().AnyPerp().Scale(170)
	sc.put(wave, stop.Add(side), 0)
	got := army(p.Think(sc.snap(reaimEvery)))
	if p.active[0].stop == 0 && (len(got) != 1 || !slices.Equal(got[0].Units, wave)) {
		t.Fatalf("idle units off their stop got no orders: %+v", got)
	}
}

// A wave that waits for backup stays at its stop when its target moves.
func TestAIWaitingWaveKeepsItsStop(t *testing.T) {
	sc, p, wave := marchScene(t)
	w := &p.active[0]
	w.stop = len(w.stops) - 1
	sc.put(wave, w.stops[w.stop], 0)
	for i := range 30 {
		sc.add(1, protocol.EntityID(500+i), defs.VehicleTank, w.goal, 0)
	}
	// The AI has seen them: put one scout next to the enemy commander.
	sc.add(2, 900, defs.VehicleAA, w.goal, 1)
	p.Think(sc.snap(reaimEvery))
	if p.active[0].holdAt == 0 {
		t.Fatalf("want the wave to wait for backup, got %+v", p.active[0])
	}
	stop := p.active[0].stops[p.active[0].stop]
	sideways := stop.Cross(sc.unit(1).Pos).Norm().Scale(275)
	sc.unit(1).Pos = sc.unit(1).Pos.Add(sideways).Norm().Scale(sc.td.Radius)
	got := army(p.Think(sc.snap(2 * reaimEvery)))
	if p.active[0].holdAt == 0 || len(got) != 0 {
		t.Fatalf("the waiting wave left its stop: %+v, %+v", p.active[0], got)
	}
}

// A wave waits at a stop until most of it is there (or stopWait), then all
// of it walks on to the next one.
func TestAIWaveGathersAtStops(t *testing.T) {
	sc, p, wave := marchScene(t)
	stops := p.active[0].stops
	sc.put(wave[:3], stops[0], 0)
	sc.put(wave[3:], stops[0].Add(sc.base.Scale(sc.td.Radius)).Scale(0.5), 1)
	tick := uint64(reaimEvery)
	if got := army(p.Think(sc.snap(tick))); len(got) != 0 {
		t.Fatalf("the first units at the stop didn't wait: %+v", got)
	}
	sc.put(wave, stops[0], 0)
	tick += reaimEvery
	got := army(p.Think(sc.snap(tick)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != stops[1] || !slices.Equal(got[0].Units, wave) {
		t.Fatalf("want the gathered wave sent to stop 1 at %v, got %+v", stops[1], got)
	}
	// The stragglers never come: go on after stopWait.
	sc.put(wave[:len(wave)/2], stops[1], 0)
	for _, id := range wave[len(wave)/2:] {
		sc.unit(id).Orders = 1
	}
	tick += reaimEvery
	p.Think(sc.snap(tick))
	if p.active[0].stop != 1 {
		t.Fatalf("half a wave went on to stop %d without waiting", p.active[0].stop)
	}
	tick += stopWait
	p.Think(sc.snap(tick))
	if p.active[0].stop != 2 {
		t.Fatalf("the wave still waits at stop %d after stopWait", p.active[0].stop)
	}
}

// A wave that knows of a stronger enemy ahead waits at its stop, the next
// wave joins it there, and once together they are strong enough they go on.
func TestAIWaveWaitsForTheNext(t *testing.T) {
	sc, p, wave := marchScene(t)
	stops := p.active[0].stops
	sc.put(wave, stops[0], 0)
	n := len(wave)*2/3 + 1 // as many enemies: too strong for one wave, not for two
	var foes []protocol.EntityID
	for i := range n {
		id := protocol.EntityID(500 + i)
		foes = append(foes, id)
		sc.add(1, id, defs.BotRaider, mathx.Vec3{}, 0)
	}
	sc.put(foes, stops[1], 0)
	// Twice the damage each, so n of them outmatch the wave.
	for _, id := range foes {
		sc.unit(id).Health *= 3
	}
	tick := uint64(reaimEvery)
	p.Think(sc.snap(tick))
	if w := p.active[0]; w.stop != 0 || w.holdAt == 0 {
		t.Fatalf("want the outgunned wave to wait at stop 0, got %+v", w)
	}
	// Out of sight, the enemies are remembered.
	for _, id := range foes {
		sc.remove(id)
	}
	tick += reaimEvery
	p.Think(sc.snap(tick))
	if w := p.active[0]; w.stop != 0 {
		t.Fatal("the wave forgot the enemies it saw 5 s ago")
	}
	// A second, larger wave comes up and joins.
	var second []protocol.EntityID
	for i := range 3 * len(wave) {
		id := protocol.EntityID(700 + i)
		second = append(second, id)
		sc.add(2, id, defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	tick += ThinkEvery
	p.Think(sc.snap(tick))
	if len(p.active) != 2 {
		t.Fatalf("want a second wave launched, got %+v", p.active)
	}
	sc.put(second, stops[0], 0)
	for range 3 {
		tick += ThinkEvery
		p.Think(sc.snap(tick))
	}
	if len(p.active) != 1 || p.active[0].stop != 1 || p.active[0].size != len(wave)+len(second) {
		t.Fatalf("want one joined wave of %d on its way to stop 1, got %+v", len(wave)+len(second), p.active)
	}
}

// The memory of enemy units: kept for foeMemory while out of view, dropped
// at once when the AI looks at the spot and finds it empty.
func TestAIRemembersFoes(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	spot := sc.at(700, 0)
	sc.add(2, 10, defs.BotRaider, sc.at(620, 0), 0)
	sc.add(1, 60, defs.VehicleTank, spot, 0)
	p.Think(sc.snap(0))
	want := strength{}
	want.add(defs.Get(defs.VehicleTank).MaxHealth, dpsOf(defs.Get(defs.VehicleTank)))
	if got := p.foesNear(spot, 50); got != want {
		t.Fatalf("a tank in view counts %+v, want %+v", got, want)
	}
	sc.remove(60)
	sc.unit(10).Pos = sc.at(20, 0) // out of view now
	p.Think(sc.snap(20))
	if got := p.foesNear(spot, 50); got != want {
		t.Fatalf("a tank out of view counts %+v, want %+v", got, want)
	}
	p.Think(sc.snap(foeMemory + 20))
	if got := p.foesNear(spot, 50); got.value() != 0 {
		t.Fatalf("still remembered after foeMemory: %+v", got)
	}
	sc.add(1, 61, defs.VehicleTank, spot, 0)
	sc.unit(10).Pos = sc.at(620, 0)
	p.Think(sc.snap(foeMemory + 40))
	sc.remove(61)
	p.Think(sc.snap(foeMemory + 60))
	if got := p.foesNear(spot, 50); got.value() != 0 {
		t.Fatalf("the spot is in view and empty, but %+v is remembered there", got)
	}
}
