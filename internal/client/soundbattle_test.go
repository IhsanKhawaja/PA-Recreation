package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// heardIn counts what is heard of a battle in so many seconds, seen from
// alt planet radii above it.
func heardIn(t *testing.T, kind string, side int, alt, seconds float64) (cues []cue, most int, a *App) {
	t.Helper()
	k, err := horde.Find(kind)
	if err != nil {
		t.Fatal(err)
	}
	cfg := sim.DefaultConfig()
	k.Adjust(&cfg)
	b, err := horde.Stage(sim.New(cfg), k, side)
	if err != nil {
		t.Fatal(err)
	}
	a = audible()
	a.curr = b.Snapshot()
	radius := a.bodyRadius(1)
	a.cam = NewOrbitCamera(radius)
	a.cam.Dist = radius * (1 + alt)
	a.cam.Dir = vec(b.Center)
	const frame = 1.0 / 60
	for i := range int(seconds * 60) {
		if i%(60/sim.TickRate) == 0 {
			prev := a.curr
			b.Step(nil)
			a.curr = b.Snapshot()
			a.audioSnapshot(prev, a.curr)
		}
		a.audio.mix.now += frame
		a.audio.band.step(frame)
		for _, l := range a.audio.due() {
			if c, _, ok := a.audio.mix.ask(l.id, l.gain, l.pan); ok {
				cues = append(cues, c)
			}
		}
		most = max(most, len(a.audio.mix.voices))
	}
	return cues, most, a
}

// In a big battle there is always something to hear, never more than the
// voices there are, no take right after itself, and the battle music.
func TestBattleSounds(t *testing.T) {
	const seconds = 20
	cues, most, a := heardIn(t, "tiny", 150, 0.5, seconds)
	last, kinds, takes := map[sfxID]int{}, map[sfxID]int{}, map[[2]int]int{}
	for _, c := range cues {
		if n, ok := last[c.id]; ok && n == c.take {
			t.Fatalf("%s: take %d twice in a row", soundSpecs[c.id].name, c.take+1)
		}
		last[c.id] = c.take
		kinds[c.id]++
		takes[[2]int{int(c.id), c.take}]++
	}
	often := 0
	for _, n := range takes {
		often = max(often, n)
	}
	t.Logf("%d sounds of %d kinds and %d takes in %d s, at most %d at once, one take at most %d times", len(cues), len(kinds), len(takes), seconds, most, often)
	if len(cues) < 5*seconds || len(cues) > 30*seconds || most > maxVoices || len(kinds) < 4 || len(takes) < 20 {
		t.Error("too little, too much or too much of the same")
	}
	if a.audio.band.mood != moodBattle {
		t.Errorf("heat %.1f: no battle music", a.audio.band.heat)
	}
}
