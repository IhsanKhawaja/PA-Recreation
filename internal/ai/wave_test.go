package ai

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// launch adds n raiders (IDs from first) next to the base and returns their
// IDs and the AI's first command for them.
func launch(t *testing.T, sc *scene, p *Player, first protocol.EntityID, n int) ([]protocol.EntityID, protocol.Command) {
	t.Helper()
	var ids []protocol.EntityID
	for i := range n {
		id := first + protocol.EntityID(i)
		ids = append(ids, id)
		sc.add(2, id, defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	got := army(p.Think(sc.snap(0)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || !slices.Equal(got[0].Units, ids) {
		t.Fatalf("want wave %v launched, got %+v", ids, got)
	}
	for _, id := range ids {
		sc.unit(id).Orders = 1
	}
	return ids, got[0]
}

// raidersFor is how many Scrappers it takes to reach metal.
func raidersFor(metal float64) int {
	return int(math.Ceil(metal / defs.Get(defs.BotRaider).Cost.Metal))
}

// unitsFor is how many units of def make a first wave.
func unitsFor(def protocol.DefID) int {
	return int(math.Ceil(firstWaveMetal / defs.Get(def).Cost.Metal))
}

// firstWave is the number of Scrappers that launches the first wave.
var firstWave = raidersFor(firstWaveMetal)

// moves returns the move commands in cmds.
func moves(cmds []protocol.Command) []protocol.Command {
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind == protocol.CmdMove {
			out = append(out, c)
		}
	}
	return out
}

// A wave that loses most of its units to a stronger enemy walks home, and its
// survivors join the next wave. Losses alone don't turn it around: a wave
// that is winning, or has nothing in front of it, goes on.
func TestAIWaveRetreatsAndMerges(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	wave, _ := launch(t, sc, p, 10, firstWave)
	for i, id := range wave {
		sc.unit(id).Pos = sc.at(800, float64(i)*0.05)
	}
	// Below half, but nothing is there: keep going.
	half := firstWave / 2
	for _, id := range wave[:half+1] {
		sc.remove(id)
	}
	survivors := wave[half+1:]
	if got := moves(p.Think(sc.snap(20))); len(got) != 0 {
		t.Fatalf("a wave with no enemy near retreated: %+v", got)
	}
	// Tanks ahead: the survivors go home.
	for i := range 4 {
		sc.add(1, protocol.EntityID(60+i), defs.VehicleTank, sc.at(860, float64(i)*0.05), 0)
	}
	base := sc.base.Scale(sc.td.Radius)
	got := moves(p.Think(sc.snap(40)))
	if len(got) != 1 || !slices.Equal(got[0].Units, survivors) {
		t.Fatalf("want %v moved home, got %+v", survivors, got)
	}
	if d := got[0].Pos.Sub(base).Len(); d < rallyDist/2 || d > homeRadius {
		t.Fatalf("rally point %.0f from the base, want beside it (≈%v)", d, rallyDist)
	}
	for i := range 4 {
		sc.remove(protocol.EntityID(60 + i))
	}
	// They are not ordered back out while walking home.
	if got := army(p.Think(sc.snap(60))); len(got) != 0 {
		t.Fatalf("retreating units re-ordered: %+v", got)
	}
	// Home again (still finishing their move), then the next wave takes them.
	for _, id := range survivors {
		sc.unit(id).Pos = sc.at(100, 0)
	}
	p.Think(sc.snap(80))
	var next []protocol.EntityID
	for i := range raidersFor(firstWaveMetal+waveStepMetal) - len(survivors) {
		id := protocol.EntityID(100 + i)
		next = append(next, id)
		sc.add(2, id, defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	got = army(p.Think(sc.snap(100)))
	want := append(slices.Clone(survivors), next...)
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || !slices.Equal(got[0].Units, want) {
		t.Fatalf("want next wave %v including the survivors, got %+v", want, got)
	}
}

// A wave weaker than the enemy commander's defenders raids the nearest
// outlying extractor that is weakly guarded, and goes for the commander once
// nothing is left to raid. Without the defenders it attacks the commander.
func TestAIRaidsOutlyingExtractor(t *testing.T) {
	setup := func(defended bool) (*scene, *Player) {
		sc := newScene(t)
		far := math.Pi * sc.td.Radius                               // the enemy commander is at the antipode
		sc.add(1, 60, defs.MetalExtractor, sc.at(far-400, 6.25), 0) // outlying, unguarded: the raid target
		sc.add(1, 63, defs.MetalExtractor, sc.at(far-420, 0), 0)    // outlying and unguarded too, but water is in between
		sc.add(1, 61, defs.MetalExtractor, sc.at(far-100, 1), 0)    // too close to the commander
		sc.add(1, 62, defs.MetalExtractor, sc.at(far-450, 5.5), 0)  // nearer the wave, but guarded
		for i := range 12 {
			sc.add(1, protocol.EntityID(80+i), defs.VehicleTank, sc.at(far-450, 5.5+0.02*float64(i+1)), 0)
		}
		if defended {
			for i := range 24 {
				sc.add(1, protocol.EntityID(200+i), defs.VehicleTank, sc.at(far-40, float64(i)), 0)
			}
		}
		return sc, New(2, sc.td)
	}

	sc, p := setup(false)
	_, cmd := launch(t, sc, p, 10, firstWave)
	if cmd.Pos != sc.unit(1).Pos {
		t.Fatalf("undefended: want attack on the commander at %v, got %v", sc.unit(1).Pos, cmd.Pos)
	}

	sc, p = setup(true)
	wave, _ := launch(t, sc, p, 10, firstWave)
	if x, w := sc.unit(60).Pos, p.active[0]; !w.raid || w.goal != x {
		t.Fatalf("defended: want raid on extractor 60 at %v, got %+v", x, w)
	}
	// The extractor dies: nothing else is worth raiding, so the wave goes
	// for the commander (it would rather raid, but 61 doesn't qualify).
	sc.remove(60)
	sc.remove(62)
	for i := range 12 { // ... and its guards, which would break the wave
		sc.remove(protocol.EntityID(80 + i))
	}
	for i, id := range wave {
		sc.unit(id).Pos = sc.at(math.Pi*sc.td.Radius-420, 0.01*float64(i))
		sc.unit(id).Orders = 0
	}
	p.Think(sc.snap(foeMemory + reaimEvery))
	if w := p.active[0]; w.raid || w.goal != sc.unit(1).Pos {
		t.Fatalf("want the wave re-aimed at the commander, got %+v", w)
	}
}

// A serious attack on the base (enough enemies, stronger than what is home)
// recalls the wave, except units already close to the enemy commander. A
// small raid does not.
func TestAIRecallsWaveForSeriousAttack(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	wave, _ := launch(t, sc, p, 10, firstWave)
	far := math.Pi * sc.td.Radius
	sc.unit(wave[0]).Pos = sc.at(far-100, 0) // within focusDist of the enemy commander
	for i, id := range wave[1:] {
		sc.unit(id).Pos = sc.at(700, 0.1*float64(i))
	}
	for i := range seriousUnits - 1 {
		sc.add(1, protocol.EntityID(50+i), defs.VehicleTank, sc.at(150, float64(i)), 1)
	}
	if got := army(p.Think(sc.snap(20))); len(got) != 0 {
		t.Fatalf("%d attackers recalled the wave: %+v", seriousUnits-1, got)
	}
	sc.add(1, protocol.EntityID(50+seriousUnits-1), defs.VehicleTank, sc.at(150, 2.5), 1)
	cmds := p.Think(sc.snap(40))
	got := army(cmds)
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || !slices.Equal(got[0].Units, wave[1:]) {
		t.Fatalf("want %v recalled to defend, got %+v", wave[1:], got)
	}
	// The unit left behind is the whole wave now: recalled units don't count
	// as losses, so it doesn't retreat.
	if m := moves(cmds); len(m) != 0 {
		t.Fatalf("recall triggered a retreat: %+v", m)
	}
	for _, s := range p.army {
		if s.id == wave[0] && s.role != roleWave {
			t.Fatalf("unit %d near the enemy commander left the wave (role %d)", s.id, s.role)
		}
	}
}

// A wave for an enemy far away is larger than one for a close enemy, but not
// without end.
func TestAIFarWavesAreLarger(t *testing.T) {
	const income = 100.0
	usual := raidersFor(waveIncome * income)
	sc := newScene(t)
	p := New(2, sc.td)
	p.Think(sc.snap(0))
	farthest, walk := sc.base, 0.0 // the longest walk from the base
	for c, d := range p.walkTo(p.loc.Nearest(sc.base)) {
		if d > walk && !math.IsInf(d, 1) {
			farthest, walk = sc.td.Cells[c].Scale(sc.td.Radius), d
		}
	}
	game := func(far, wait bool, units int) bool {
		sc := newScene(t)
		sc.unit(1).Pos = sc.at(800, 0)
		if far {
			sc.unit(1).Pos = farthest
		}
		for i := range units {
			sc.add(2, protocol.EntityID(10+i), defs.BotRaider, sc.at(20+float64(i%20), float64(i)), 0)
		}
		p := New(2, sc.td)
		p.waves = 100 // long past the small first ones
		s := sc.snap(0)
		s.Players[1].Metal.Income = income
		if wait {
			p.Think(newScene(t).snap(0)) // the wait counts from the first look
			s.Tick = waveWait
		}
		return len(army(p.Think(s))) > 0
	}
	launches := func(far bool, units int) bool { return game(far, false, units) }
	late := func(units int) bool { return game(true, true, units) }
	if !launches(false, usual) || launches(false, usual-2) {
		t.Errorf("a wave for a close enemy isn't %d Scrappers", usual)
	}
	f := farFactor(walk)
	if f < 1.1 || f > maxFar {
		t.Fatalf("factor %.2f for a walk of %.0f", f, walk)
	}
	if launches(true, usual) || !launches(true, int(math.Ceil(float64(usual)*f))+1) {
		t.Errorf("a wave across the planet isn't %.2f times as large", f)
	}
	// Half a usual wave still leaves after waveWait, however far it goes.
	for _, half := range []struct {
		units int
		leave bool
	}{{usual/2 + 1, true}, {usual/2 - 2, false}} {
		if got := late(half.units); got != half.leave {
			t.Errorf("after waveWait, %d of %d Scrappers leave: %v", half.units, usual, got)
		}
	}
}

// How much larger a wave gets with the walk.
func TestAIFarFactor(t *testing.T) {
	for _, c := range []struct{ walk, want float64 }{
		{0, 1}, {farWalk, 1}, {farWalk + farStep/2, 1.5}, {farWalk + farStep, 2},
		{farWalk + (maxFar-1)*farStep, maxFar}, {9000, maxFar}, {math.Inf(1), 1},
	} {
		if got := farFactor(c.walk); got != c.want {
			t.Errorf("factor %.2f for a walk of %.0f, want %.2f", got, c.walk, c.want)
		}
	}
}
