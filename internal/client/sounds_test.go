package client

import (
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Every take and every piece is there, nothing else is, and the list of where
// they come from names each of them.
func TestSoundFiles(t *testing.T) {
	want := []string{}
	for id := range sfxCount {
		if soundSpecs[id].takes == 0 {
			t.Errorf("sound %d has no takes", id)
		}
		for take := range soundSpecs[id].takes {
			want = append(want, path.Base(takeFile(id, take)))
		}
	}
	for _, pieces := range musicFiles {
		for _, p := range pieces {
			want = append(want, p+".ogg")
		}
	}
	files, err := fs.ReadDir(soundFiles, "sounds")
	if err != nil {
		t.Fatal(err)
	}
	have := []string{}
	for _, f := range files {
		have = append(have, f.Name())
	}
	slices.Sort(want)
	if !slices.Equal(want, have) {
		t.Errorf("files:\n%v\nwanted:\n%v", have, want)
	}
	for _, name := range want {
		if row := "`" + strings.TrimSuffix(name, ".ogg") + "`"; !strings.Contains(soundSources, row) {
			t.Errorf("sounds/SOURCES.md doesn't say where %s comes from", row)
		}
	}
}

// The takes decode, don't clip or click, and are about as loud as the others
// of their sound.
func TestTakes(t *testing.T) {
	rl.SetTraceLogLevel(rl.LogWarning)
	for id := range sfxCount {
		s := soundSpecs[id]
		lo, hi := math.Inf(1), 0.0
		for take := range s.takes {
			name := takeFile(id, take)
			data, err := soundFiles.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			w := rl.LoadWaveFromMemory(".ogg", data, int32(len(data)))
			if w.Channels != 1 || w.FrameCount == 0 {
				t.Fatalf("%s: %d channels, %d samples", name, w.Channels, w.FrameCount)
			}
			sec := float64(w.FrameCount) / float64(w.SampleRate)
			if sec > 7.1 || id < sfxPlaced && id != sfxPing && sec > 0.7 { // a ping may ring on
				t.Errorf("%s lasts %.1f s", name, sec)
			}
			x := rl.LoadWaveSamples(w)
			peak, sum := 0.0, 0.0
			for _, v := range x {
				peak = max(peak, math.Abs(float64(v)))
				sum += float64(v) * float64(v)
			}
			if peak > 0.999 || peak < 0.01 {
				t.Errorf("%s: peak %.3f", name, peak)
			}
			if a, b := math.Abs(float64(x[0])), math.Abs(float64(x[len(x)-1])); a > 0.05*peak || b > 0.05*peak {
				t.Errorf("%s starts at %.3f and ends at %.3f of a peak of %.3f: it would click", name, a, b, peak)
			}
			loud := math.Sqrt(sum)
			lo, hi = min(lo, loud), max(hi, loud)
			rl.UnloadWaveSamples(x)
			rl.UnloadWave(w)
		}
		if hi > 5*lo {
			t.Errorf("%s: one take is %.1f times as loud as another", s.name, hi/lo)
		}
	}
}

// loadedMixer has every take, all one second long.
func loadedMixer() *mixer {
	m := newMixer(1)
	for _, l := range m.length {
		for i := range l {
			l[i] = 1
		}
	}
	return m
}

func TestMixer(t *testing.T) {
	m := loadedMixer()
	if _, _, ok := newMixer(1).ask(sfxFire, 1, 0); ok {
		t.Error("nothing is loaded yet")
	}
	if _, _, ok := m.ask(sfxFire, 0.01, 0); ok {
		t.Error("too quiet to hear")
	}
	// A thousand rifles for ten seconds: no more than the rate allows, never the
	// same take again right away, and every one of them about as often.
	last, count, takes := -1, 0, map[int]int{}
	for i := range 10_000 {
		m.now = float64(i) / 1000
		c, _, ok := m.ask(sfxFire, 1, 0)
		if !ok {
			continue
		}
		if c.take == last {
			t.Fatalf("take %d twice in a row", c.take)
		}
		if d := math.Abs(c.pitch - 1); d > soundSpecs[sfxFire].vary || c.gain > 1 || c.gain < 0.75 {
			t.Errorf("%+v", c)
		}
		last = c.take
		count++
		takes[c.take]++
	}
	if most := int(soundSpecs[sfxFire].burst + 10*soundSpecs[sfxFire].rate); count > most || count < most-5 {
		t.Errorf("%d plays, want about %d", count, most)
	}
	for take := range soundSpecs[sfxFire].takes {
		if n := takes[take]; n < count/soundSpecs[sfxFire].takes/2 {
			t.Errorf("take %d was heard %d times of %d", take, n, count)
		}
	}
	// Everything at once: the voices are full, and a loud one still finds room.
	m = loadedMixer()
	for id := range sfxCount {
		for range 3 {
			m.ask(id, 0.3, 0)
		}
	}
	if len(m.voices) != maxVoices {
		t.Errorf("%d voices, want %d", len(m.voices), maxVoices)
	}
	m.budget[sfxNuke] = 1
	if _, stop, ok := m.ask(sfxNuke, 1, 0); !ok || stop == nil || len(m.voices) != maxVoices {
		t.Errorf("the nuke: %v %v", ok, stop)
	}
}

func TestHeardFrom(t *testing.T) {
	m := loadedMixer()
	if id, g := m.heardFrom(sfxCannon, 1, 100, 500); id != sfxCannon || g < 0.9 {
		t.Errorf("close by: %d at %.2f", id, g)
	}
	if id, g := m.heardFrom(sfxCannon, 1, 1600, 500); id != sfxFarFire || g > 0.5 {
		t.Errorf("far away: %d at %.2f", id, g)
	}
	if id, _ := m.heardFrom(sfxFire, 1, 1600, 500); id != sfxFire {
		t.Errorf("a small gun has no rumble, got %d", id)
	}
	if distanceGain(0, 100) != 1 || distanceGain(1000, 100) >= distanceGain(100, 100) {
		t.Error("gain must fall with distance")
	}
}

func TestConductor(t *testing.T) {
	c := newConductor(1)
	run := func(sec float64, shots int) {
		for range int(sec * 20) {
			c.fight(shots, 0)
			c.step(0.05)
		}
	}
	run(10, 0)
	if d := c.decks[moodCalm]; c.mood != moodCalm || d.level != 1 || d.piece < 0 || c.decks[moodBattle].level != 0 {
		t.Fatalf("peace: %+v", c)
	}
	calm := c.decks[moodCalm].piece
	run(1, 1) // a shot or two
	run(5, 0)
	if c.mood != moodCalm {
		t.Error("a skirmish isn't a battle")
	}
	run(30, 8)
	if d := c.decks[moodBattle]; c.mood != moodBattle || d.level != 1 || d.piece < 0 || c.decks[moodCalm].level != 0 {
		t.Fatalf("battle: %+v", c)
	}
	run(8, 0) // a lull
	if c.mood != moodBattle {
		t.Error("the music must not flap")
	}
	run(60, 0)
	if c.mood != moodCalm || c.decks[moodCalm].piece != calm {
		t.Errorf("peace again: mood %d, piece %d, want the one that was broken off, %d", c.mood, c.decks[moodCalm].piece, calm)
	}
	// All pieces before one comes again, and none twice in a row.
	last, n := -1, len(musicFiles[moodBattle])
	for round := range 20 {
		seen := map[int]bool{}
		for range n {
			p := c.nextPiece(moodBattle)
			if p == last && round > 0 || seen[p] && round > 0 {
				t.Fatalf("round %d: piece %d again", round, p)
			}
			last, seen[p] = p, true
		}
		if round == 0 { // the deck was already begun
			for len(c.decks[moodBattle].order) > 1 {
				last = c.nextPiece(moodBattle)
			}
		}
	}
	c.ended(moodCalm)
	if d := c.decks[moodCalm]; d.piece != -1 || d.pause < 5 {
		t.Errorf("after a calm piece: %+v", d)
	}
}

func TestTouchSound(t *testing.T) {
	a, b := touchState{true, boxAt(100, 100, 200, 40)}, touchState{true, boxAt(100, 150, 200, 40)}
	slid := touchState{true, boxAt(103, 100, 200, 40)}
	const none = sfxCount
	var s touchSound
	for i, c := range []struct {
		now            touchState
		moved, pressed bool
		dt             float64
		want           sfxID
	}{
		{touchState{}, true, false, 1, none},
		{a, true, false, 0.02, sfxHover},
		{a, true, false, 0.02, none},
		{slid, true, false, 0.02, none},
		{b, true, false, 0.02, sfxHover},
		{b, false, true, 0.02, sfxClick},
		{a, true, false, 0.02, none}, // the click opened another menu under the cursor
		{touchState{}, true, false, 0.2, none},
		{b, true, false, 0.02, sfxHover},
		{touchState{}, true, true, 0.02, none}, // a click beside the buttons
		{a, false, false, 0.2, none},           // it opened under a resting mouse
	} {
		id, ok := s.next(c.now, c.moved, c.pressed, c.dt)
		if !ok {
			id = none
		}
		if id != c.want {
			t.Errorf("step %d: %d, want %d", i, id, c.want)
		}
	}
}
