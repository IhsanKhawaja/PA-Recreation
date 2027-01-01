package client

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// sumSim is a Sim whose state is everything it was told.
type sumSim struct {
	tick, sum uint64
	luck      uint64 // another version of the game has another one
}

func (s *sumSim) Step(orders []protocol.Command) {
	s.tick++
	s.sum = s.sum*31 + s.tick + s.luck
	for _, c := range orders {
		s.sum = s.sum*31 + uint64(c.Target) + math.Float64bits(c.Pos.X) + uint64(len(c.Units))
	}
}
func (s *sumSim) Snapshot() protocol.Snapshot {
	return protocol.Snapshot{Tick: s.tick, Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}}}
}
func (s *sumSim) Hash() uint64 { return s.sum }

func savesApp(t *testing.T) *App {
	a := &App{}
	a.cfg.SettingsPath = filepath.Join(t.TempDir(), "settings.json")
	a.cfg.OnlineCheck = func() string { return "v1" }
	return a
}

// play steps a's match and gives some orders on the way.
func (a *App) playTicks(n int) {
	for i := range n {
		var orders []protocol.Command
		if i%7 == 0 {
			orders = []protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{3, 4}, Target: protocol.EntityID(i), Pos: mathx.Vec3{X: 0.1 + float64(i)/3}}}
		}
		a.sim.Step(orders)
	}
}

// A saved match goes on from where it was, and can be watched from the start;
// one that would go otherwise is noticed.
// A match from another version of the game is listed as one: it can be watched, not
// gone on with, and the words while watching say so.
func TestSavedByAnotherVersion(t *testing.T) {
	a := savesApp(t)
	a.sim = a.noted(&sumSim{}, defaultSetup())
	a.rec = a.sim.(recorded).rec
	a.playTicks(3000)
	if err := a.saveMatch(); err != nil {
		t.Fatal(err)
	}
	m := savedMatches(a.matchesDir())[0]
	if a.otherVersion(&m) || !m.canGoOn() {
		t.Error("its own match is a stranger's")
	}
	a.cfg.OnlineCheck = func() string { return "another" }
	m.old = a.otherVersion(&m)
	if _, _, result := m.words(time.Now()); !m.old || m.canGoOn() || !strings.HasSuffix(result, ", another version") {
		t.Errorf("listed as %q, going on: %v", result, m.canGoOn())
	}
	if s := offText(1); !strings.Contains(s, "another version") || strings.Contains(s, "0:00") {
		t.Error(s)
	}
	if s := offText(3 * sumEvery); !strings.Contains(s, "2:00") {
		t.Error(s)
	}
}

func TestSavedMatchComesBack(t *testing.T) {
	a := savesApp(t)
	st := defaultSetup()
	st.Seed, st.seedText = 7, "7"
	st.SetSlot(2, SlotAI)
	st.Teams = [MaxSlots]uint8{1, 1, 2}
	s := a.noted(&sumSim{}, st)
	a.sim, a.rec = s, s.(recorded).rec
	a.playTicks(3000)
	if err := a.saveMatch(); err != nil {
		t.Fatal(err)
	}
	want := stateOf(a.sim)
	list := savedMatches(a.matchesDir())
	if len(list) != 1 || list[0].own || list[0].Ticks != 3000 || !list[0].canGoOn() {
		t.Fatalf("the list: %+v", list)
	}
	load := func() (*recording, GameSetup) {
		t.Helper()
		r, err := readMatch(list[0].file)
		if err != nil {
			t.Fatal(err)
		}
		got, err := r.about.setup()
		if made := got.Made; made == nil || *made != *st.System() {
			t.Fatalf("the system came back as %+v", made)
		}
		got.Made = nil
		if err != nil || !reflect.DeepEqual(got, st) {
			t.Fatalf("the setup came back as %+v (%v), want %+v", got, err, st)
		}
		return r, got
	}

	r, got := load()
	c := goOn(&sumSim{}, nil, got, r)
	if err := <-c.done; err != nil {
		t.Fatal(err)
	}
	if stateOf(c.sim) != want {
		t.Error("it goes on from another state")
	}
	if !c.sim.rec.about.At.After(list[0].At) {
		t.Error("the game's own copy would take the place of the first match's")
	}
	a.sim, a.rec = c.sim, c.sim.rec
	a.playTicks(500) // and can be saved again
	if err := a.saveMatch(); err != nil || a.rec.about.Ticks != 3500 {
		t.Error("the second save:", err, a.rec.about.Ticks)
	}

	r, _ = load()
	if err := <-goOn(&sumSim{luck: 1}, nil, got, r).done; err != errOtherVersion {
		t.Error("another version of the game:", err)
	}

	r, _ = load()
	p := newReplay(&sumSim{}, r)
	for !p.over(p.tick) {
		p.Step([]protocol.Command{{Target: 99}}) // nobody can change it
	}
	if stateOf(p) != want || p.off.Load() != 0 {
		t.Error("watched, it ends otherwise")
	}
	r, _ = load()
	p = newReplay(&sumSim{luck: 1}, r)
	for !p.over(p.tick) {
		p.Step(nil)
	}
	if p.off.Load() != sumEvery {
		t.Error("another version was noticed at tick", p.off.Load())
	}
}

// The game keeps every match once, the newest ten of them, and none that was
// hardly played.
func TestMatchesAreKept(t *testing.T) {
	a := savesApp(t)
	start := time.Now().Add(-time.Hour)
	for i := range keepOwn + 3 {
		s := a.noted(&sumSim{}, defaultSetup())
		a.sim, a.rec = s, s.(recorded).rec
		a.rec.about.At = start.Add(time.Duration(i) * time.Minute)
		a.playTicks(keepFrom + i)
		a.keepMatch()
		a.keepMatch()
		a.playTicks(5)
		a.keepMatch() // over the last one
	}
	s := a.noted(&sumSim{}, defaultSetup())
	a.sim, a.rec = s, s.(recorded).rec
	a.playTicks(keepFrom - 1)
	a.keepMatch()
	list := savedMatches(a.matchesDir())
	if len(list) != keepOwn || !list[0].own || list[0].Ticks != keepFrom+keepOwn+2+5 {
		t.Errorf("%d kept, the newest: %+v", len(list), list[0])
	}
	if files, _ := os.ReadDir(a.matchesDir()); len(files) != keepOwn {
		t.Errorf("%d files", len(files))
	}
}

// Orders no match would take over the network aren't taken from a file either.
func TestOddOrdersInAFile(t *testing.T) {
	a := savesApp(t)
	for i, c := range []protocol.Command{
		{Player: 1, Kind: protocol.CmdMove, Pos: mathx.Vec3{X: 1e300}}, {Player: MaxSlots + 1, Kind: protocol.CmdMove}, {Player: 1, Kind: 250},
		{Player: 1, Kind: protocol.CmdPatrol, Radius: -5}, {Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{3, 3}},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{3, 4}, Pos: mathx.Vec3{X: 500.1}}, // a good one
	} {
		s := a.noted(&sumSim{}, defaultSetup())
		a.sim, a.rec = s, s.(recorded).rec
		a.playTicks(3)
		a.rec.turns = append(a.rec.turns, savedTurn{Tick: 2, Orders: []protocol.Command{c}})
		if err := a.saveMatch(); err != nil {
			t.Fatal(err)
		}
		if _, err := readMatch(savedMatches(a.matchesDir())[0].file); (err == nil) != (i == 5) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

// Whatever lies in the folder, the list and the loader only say no.
func TestBrokenMatchFiles(t *testing.T) {
	a := savesApp(t)
	s := a.noted(&sumSim{}, defaultSetup())
	a.sim, a.rec = s, s.(recorded).rec
	a.playTicks(100)
	if err := a.saveMatch(); err != nil {
		t.Fatal(err)
	}
	path := savedMatches(a.matchesDir())[0].file
	good, _ := os.ReadFile(path)
	line := strings.IndexByte(string(good), '\n')
	for _, bad := range []string{"", "{}\n", "x", string(good[:line]), string(good[:line+20]), string(good[:len(good)-9]),
		strings.Replace(string(good), `"Ticks":100`, `"Ticks":3`, 1), strings.Replace(string(good), `"Slots":[1,2`, `"Slots":[0,2`, 1),
		strings.Replace(string(good), `"You":1`, `"You":7`, 1), strings.Repeat("x", 1<<20)} {
		if bad == string(good) {
			t.Fatal("nothing broken")
		}
		os.WriteFile(path, []byte(bad), 0o644)
		if _, err := readMatch(path); err == nil {
			t.Errorf("read %.80q", bad)
		}
	}
}

func TestSavedMatchWords(t *testing.T) {
	st := defaultSetup()
	raw, _ := encodeMatch(st)
	now := time.Date(2026, 12, 29, 8, 0, 0, 0, time.Local)
	m := savedMatch{Saved: now, Match: raw, Slots: st.Slots, You: 1, Ticks: 1200*12 + 20*34, own: true, Over: true, Won: true}
	if a, b, c := m.words(now); a != "Dec 29, 8:00 AM" || b != "Against the AI on "+st.System().Home.Name || c != "Won after 12:34" {
		t.Error(a, b, c)
	}
	m.Players = []netplay.Player{{ID: 1, Name: "Ann"}, {ID: 2, Name: "Bo"}, {ID: 3, AI: true, Name: "AI"}}
	m.Won, m.own = false, false
	if a, b, c := m.words(now); a != "Dec 29, 8:00 AM  (saved)" || b != "With Bo and AI on "+st.System().Home.Name || c != "Lost after 12:34" {
		t.Error(a, b, c)
	}
	if m.canGoOn() {
		t.Error("a match with others can go on alone")
	}
}

// The list by mouse and keyboard, at the sizes in Settings.
func TestSavesList(t *testing.T) {
	st := defaultSetup()
	raw, _ := encodeMatch(st)
	l := savesList{focus: newFocusRing(savesRows*rowKeys + 3), ask: -1}
	for i := range savesRows + 1 {
		l.all = append(l.all, savedMatch{Match: raw, Slots: st.Slots, You: 1, Ticks: 9, Over: i%2 == 0})
	}
	for _, res := range resolutions {
		w, h, _ := resolutionSize(res)
		p := l.layout(int32(w), int32(h))
		if p.X < 0 || l.back.R.Y+l.back.R.H > float32(h) {
			t.Errorf("%s: off the screen", res)
		}
		if k := l.keys[0].R; k.X < p.X || k.W < 60 {
			t.Errorf("%s: button %+v", res, k)
		}
	}
	press := func(b *Button) (int, int, bool) { return l.update(click(b.R.X+3, b.R.Y+3), 0.01) }
	if row, key, _ := press(&l.keys[1*rowKeys]); row != 1 || key != 0 {
		t.Error("Go on in row 2:", row, key)
	}
	if row, _, _ := press(&l.keys[0]); row != -1 {
		t.Error("a match that is over goes on")
	}
	press(&l.older)
	if l.page != 1 {
		t.Error("page", l.page)
	}
	if row, _, _ := press(&l.keys[1*rowKeys+1]); row != -1 {
		t.Error("a row that isn't there")
	}
	press(&l.older)
	press(&l.newer)
	if l.page != 0 {
		t.Error("page", l.page)
	}
	l.focus.Cur = -1
	l.update(keys(wkTab), 0.01)
	if row, key, _ := l.update(keys(wkEnter), 0.01); row != 0 || key != 1 { // row 1 is over, so Watch comes first
		t.Error("Tab, Enter:", row, key)
	}
	if _, _, back := press(&l.back); !back {
		t.Error("Back")
	}
}
