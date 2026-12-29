package client

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A vanished shot bursts at its target only if it was about to reach it, and
// otherwise where its flight was taking it.
func TestShotLanding(t *testing.T) {
	s := shotInfo{step: mathx.V3(4, -2, 0)}
	from := mathx.V3(0, 100, 0)
	if got := s.landing(from, mathx.V3(3, 98, 0), 3, true); got.Dist(mathx.V3(3, 98, 0)) > 3.001 {
		t.Errorf("a hit burst at %v", got)
	}
	for _, seen := range []bool{true, false} {
		if got := s.landing(from, mathx.V3(20, 98, 0), 3, seen); got != mathx.V3(4, 98, 0) {
			t.Errorf("a miss burst at %v, want the end of its flight", got)
		}
	}
}

// crowdedFX is the effects of a battle of a thousand units: every second 80 of
// them blow up, 1,000 shots land and as many are fired.
func crowdedFX(q Quality, seconds float64) *lookFX {
	f := newLookFX(q)
	for range int(seconds * 60) {
		f.step(1.0 / 60)
		battleFrame(f)
	}
	return f
}

var fxSpot = mathx.V3(0, 500, 0)

func battleFrame(f *lookFX) {
	up := fxSpot.Norm()
	for range f.countPlain(80.0 / 60) {
		f.explode(1, fxSpot, 4, 500, up, true, 1)
	}
	for range 17 {
		f.muzzle(1, fxSpot, up, shotInfo{style: shotMortar, power: 1}, white3)
		f.hit(1, fxSpot, shotInfo{style: shotMortar, power: 1}, 500, up, white3)
	}
}

// countPlain is n, rounded up or down at random.
func (f *lookFX) countPlain(n float64) int { return int(n + f.rnd()) }

func (f *lookFX) alive(r fxRank) int {
	n := 0
	for _, p := range f.puffs {
		if p.rank == r {
			n++
		}
	}
	return n
}

// nukeReach is about what a missile's blast reaches.
const nukeReach = 165.0

// A nuclear missile, a commander and a titan go up in full however much is
// going on around them, and the units that a missile kills don't take its room.
func TestBigBlastsShowInCrowds(t *testing.T) {
	up := fxSpot.Norm()
	for _, q := range []Quality{QualityLow, QualityHigh} {
		for _, c := range []struct {
			name string
			rank fxRank
			set  func(*lookFX)
		}{
			{"missile", rankNuke, func(f *lookFX) { f.mushroom(1, fxSpot, nukeReach, 500, up) }},
			{"commander", rankBlast, func(f *lookFX) { f.blast(1, fxSpot, 130, 500, up) }},
			{"titan", rankBlast, func(f *lookFX) { f.blast(1, fxSpot, 60, 500, up) }},
		} {
			alone := newLookFX(q)
			c.set(alone)
			f := crowdedFX(q, 4)
			c.set(f)
			for range 600 {
				f.explode(1, fxSpot, 4, 500, up, true, 1)
			}
			if got, want := f.alive(c.rank), len(alone.puffs); got < want*9/10 {
				t.Errorf("%v: a %s in a big battle has %d puffs, alone %d", q, c.name, got, want)
			}
			if len(f.puffs) > f.limit {
				t.Errorf("%v: %d puffs, over the limit of %d", q, len(f.puffs), f.limit)
			}
			if i := f.brightest(1); len(i) == 0 || f.lamps[i[0]].rank != c.rank {
				t.Errorf("%v: the light of a %s is lost among those of guns", q, c.name)
			}
			for r := range numRanks {
				if f.ranks[r] != f.alive(r) {
					t.Errorf("%v: counted %d puffs of rank %d, there are %d", q, f.ranks[r], r, f.alive(r))
				}
			}
		}
	}
}

// Forty titans caught in one missile all blow up, a little thinner each.
func TestManyBlastsAtOnce(t *testing.T) {
	for _, q := range []Quality{QualityLow, QualityHigh} {
		f := crowdedFX(q, 4)
		f.mushroom(1, fxSpot, nukeReach, 500, fxSpot.Norm())
		for i := range 40 {
			was := f.ranks[rankBlast]
			f.blast(1, fxSpot, 60, 500, fxSpot.Norm())
			if got := f.ranks[rankBlast] - was; got < 3 { // its shockwave comes on top
				t.Fatalf("%v: titan %d of 40 gets only %d puffs", q, i+1, got)
			}
		}
	}
}

// In a battle of a thousand units every one that dies still blows up: the
// smoke of flying wreckage once took all the room there was.
func TestEveryDeathShowsInCrowds(t *testing.T) {
	for _, q := range []Quality{QualityLow, QualityHigh} {
		f := crowdedFX(q, 4)
		shown, fires := 0, 0
		const deaths = 200
		for range deaths {
			f.step(1.0 / 60)
			battleFrame(f)
			was := len(f.puffs)
			f.explode(1, fxSpot, 4, 500, fxSpot.Norm(), true, 1)
			for i, p := range f.puffs[was:] {
				if i == 0 && p.kind == fxFlash {
					shown++
				}
				if p.kind == fxFire {
					fires++
				}
			}
		}
		if shown < deaths || q == QualityHigh && fires < 2*deaths { // Low has room for little more than the flashes
			t.Errorf("%v: of %d deaths %d flash, with %d balls of fire in all", q, deaths, shown, fires)
		}
	}
}

// Smoke, fire and marks lie over the air and the clouds, not under them.
func TestSkyDrawnBeforeSmoke(t *testing.T) {
	b, err := os.ReadFile("app.go")
	if err != nil {
		t.Fatal(err)
	}
	_, s, _ := strings.Cut(string(b), "func (a *App) draw(alpha float64) {")
	last := -1
	for _, call := range []string{"a.drawUnits()", "a.look.drawWater(", "a.queueCombat(", "a.drawSky(", "a.drawBuildBeams(", "a.drawCombat(", "a.drawSelection(", "a.drawGhosts("} {
		i := strings.Index(s, call)
		if i <= last {
			t.Errorf("%s at %d, want it after the one before at %d", call, i, last)
		}
		last = i
	}
}

// Large puffs give way when together they cover the window too often, and
// what is left covers it no more than mostLayers times.
func TestSmokeLayersBounded(t *testing.T) {
	for _, c := range []struct{ x, y, z, r, want float64 }{
		{0, 0, 10, 100, 1},        // all around the camera
		{0, 0, 10, 2.5, 0.0625},   // a quarter each way
		{10, 0, 10, 2.5, 0.03125}, // half over the edge
		{30, 0, 10, 2.5, 0},       // beside the window
		{0, 0, -10, 100, 0},       // behind
	} {
		if got := windowShare(c.x, c.y, c.z, c.r, 1, 1); got < c.want-1e-9 || got > c.want+1e-9 {
			t.Errorf("windowShare(%+v) = %v", c, got)
		}
	}
	f := newLookFX(QualityHigh)
	for _, layers := range []float64{0, 5, mostLayers, 30, 80, 400} {
		sum := 0.0
		const n = 20000
		for range n {
			sum += float64(layerShown(float32(f.rnd()), layers)) * layers / n
		}
		if layers <= mostLayers && math.Abs(sum-layers) > 1e-6 || sum > mostLayers*1.1 || layers <= 80 && sum < min(layers, mostLayers)*0.9 {
			t.Errorf("%v layers of smoke become %v", layers, sum)
		}
	}
}

// A missile kills hundreds in one tick: each still flashes on High, a third of
// them on Low, which has room for so many.
func TestMassKill(t *testing.T) {
	for q, want := range map[Quality]int{QualityLow: 200, QualityHigh: 595} {
		f := crowdedFX(q, 4)
		f.mushroom(1, fxSpot, nukeReach, 500, fxSpot.Norm())
		n := 0
		for range 600 {
			was := len(f.puffs)
			f.explode(1, fxSpot, 4, 500, fxSpot.Norm(), true, 1)
			for _, p := range f.puffs[min(was, len(f.puffs)):] {
				if p.kind == fxFlash && p.age == 0 {
					n++
					break
				}
			}
		}
		if n < want {
			t.Errorf("%v: %d of 600 flash, want %d", q, n, want)
		}
	}
}

// BenchmarkMassKill is 600 units dying in one tick of a full battle.
func BenchmarkMassKill(b *testing.B) {
	for b.Loop() {
		b.StopTimer()
		f := crowdedFX(QualityHigh, 2)
		f.mushroom(1, fxSpot, nukeReach, 500, fxSpot.Norm())
		b.StartTimer()
		for range 600 {
			f.explode(1, fxSpot, 4, 500, fxSpot.Norm(), true, 1)
		}
	}
}

// BenchmarkCrowdedFX is what the particles of a big battle cost a frame.
func BenchmarkCrowdedFX(b *testing.B) {
	f := crowdedFX(QualityHigh, 4)
	for b.Loop() {
		f.step(1.0 / 60)
		battleFrame(f)
	}
}
