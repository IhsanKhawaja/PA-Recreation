package client

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// warFake is a match of the war without a world: it ends when it is told to.
type warFake struct {
	sumSim
	plan  war.Plan
	over  bool
	won   bool
	stand uint8
}

func (s *warFake) Snapshot() protocol.Snapshot {
	o := s.sumSim.Snapshot()
	o.Players[0].Team, o.Players[1].Team = 1, 2
	if o.GameOver = s.over; s.over {
		o.Winner = 2
		if s.won {
			o.Winner = 1
		}
		o.Players[2-o.Winner].Alive = false
	}
	return o
}
func (s *warFake) War() WarInfo {
	return WarInfo{Plan: s.plan, Targets: make([]WarTarget, 2), Catalog: []protocol.DefInfo{{ID: "tank", MaxHealth: 130}}}
}
func (s *warFake) Stands(i int) bool { return s.stand>>i&1 == 1 }

func warApp(t *testing.T) (*App, func() *warFake) {
	a := savesApp(t)
	a.catalog = map[protocol.DefID]protocol.DefInfo{}
	a.defOrder = []protocol.DefInfo{{ID: "tank", MaxHealth: 100}}
	var last *warFake
	make := func(st GameSetup) (Sim, []protocol.TerrainData) {
		last = &warFake{plan: *st.War, stand: 3}
		return last, nil
	}
	a.cfg.NewGame = make
	a.cfg.Replay = func(st GameSetup, _ []netplay.Player) (Sim, []protocol.TerrainData) { return make(st) }
	return a, func() *warFake { return last }
}

// begin plays the match to come, as startWar does without a window.
func (a *App) beginWar(t *testing.T) {
	t.Helper()
	p, ok := a.war.progress.Plan()
	if !ok {
		t.Fatal("there is no match to come")
	}
	if !a.war.progress.Started() {
		a.war.progress.Began = time.Now()
		a.saveWar()
	}
	st := warSetup(p)
	s, _ := a.cfg.NewGame(st)
	a.sim = a.noted(s, st)
	a.rec = a.sim.(recorded).rec
	a.takeWar(a.sim)
	a.curr = a.sim.Snapshot()
}

// A win brings the war on once, a loss doesn't, and both are on disk at once.
func TestWarIsKept(t *testing.T) {
	a, last := warApp(t)
	a.readWar()
	a.beginWar(t)
	if a.war.match == nil || a.infoOf(1, "tank").MaxHealth != 130 || a.infoOf(2, "tank").MaxHealth != 100 {
		t.Fatal("the match isn't taken for one of the war")
	}
	end := func(won bool) {
		last().over, last().won = true, won
		a.curr = a.sim.Snapshot()
		for range 3 {
			a.noteWar()
		}
	}
	fresh := func() war.Progress {
		b := &App{cfg: a.cfg}
		b.readWar()
		return b.war.progress
	}
	end(false)
	if p := fresh(); len(p.Wins) != 0 || p.Tries != 1 || !a.canRestartWar() {
		t.Errorf("after a loss: %+v", p)
	}
	a.beginWar(t)
	end(true)
	if p := fresh(); len(p.Wins) != 1 || p.Wins[0].Tries != 2 || p.Choosing() != 0 || a.canRestartWar() {
		t.Errorf("after a win: %+v", p)
	}
	a.useWar(wsPick2)
	if p := fresh(); p.Choosing() >= 0 || len(p.Picks()) != 1 || p.Picks()[0] != war.Missions[0].Picks[1] {
		t.Errorf("after the choice: %+v", p)
	}
	// Another match that isn't of the war: everything is as usual again.
	a.takeWar(&sumSim{})
	if a.war.match != nil || a.infoOf(1, "tank").MaxHealth != 100 {
		t.Error("the war's units stay")
	}
}

// canRestartWar is canRestart for a match that Config.Restart is there for.
func (a *App) canRestartWar() bool {
	a.cfg.Restart = func() Sim { return a.sim }
	defer func() { a.cfg.Restart = nil }()
	return a.canRestart()
}

// A match of the war that was left is found again, by its plan, and only while it
// is the one to come.
func TestWarMatchGoesOn(t *testing.T) {
	a, _ := warApp(t)
	a.readWar()
	a.beginWar(t)
	a.playTicks(3000)
	a.keepMatch()
	m := a.leftWarMatch()
	if m == nil || m.Ticks != 3000 {
		t.Fatalf("it isn't found: %+v", m)
	}
	st, err := m.setup()
	if err != nil || st.War == nil || st.War.Mission != 0 || st.Players() != 2 || st.System().Home.Name != war.Missions[0].World.Home.Name {
		t.Fatalf("it came back as %+v, %v", st, err)
	}
	if _, about, _ := m.words(time.Now()); about != "The war, match 1: First ground" {
		t.Errorf("listed as %q", about)
	}
	r, err := readMatch(m.file)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := a.cfg.NewGame(st)
	c := goOn(s, nil, st, r)
	if err := <-c.done; err != nil {
		t.Fatal(err)
	}
	if a.takeWar(c.sim); a.war.match == nil {
		t.Error("going on, it is no match of the war")
	}
	a.menu.reset(mmMain)
	a.openWar()
	if !a.war.usable(wsAgain) {
		t.Error("the match that was left can't be begun again")
	}
	a.useWar(wsAgain)
	if a.menu.action != maWarStart || a.war.ui.left != nil {
		t.Error("beginning again goes on with it")
	}
	a.war.progress.Level = 0
	if a.leftWarMatch() != nil {
		t.Error("found at another level")
	}
	a.war.progress.Level = war.Usual
	// One that turns out to be from another version leaves the way free.
	a.menu.reset(mmMain)
	a.openWar()
	a.startWar()
	if a.menu.top() != mmSaves {
		t.Fatal("going on doesn't play it up")
	}
	a.warMatchOff(a.menu.saves.file)
	if a.menu.top() != mmWar || a.war.ui.left != nil || a.war.note == "" {
		t.Error("the war can't go on past a match of another version")
	}
	a.war.off = nil
	p, _ := a.war.progress.Plan()
	a.war.progress.End(p, true, 5000)
	if a.leftWarMatch() != nil {
		t.Error("found although it is won")
	}
}

// The last copy of a match that is lost isn't offered any more.
func TestLostWarMatchIsOver(t *testing.T) {
	a, last := warApp(t)
	a.readWar()
	a.beginWar(t)
	a.playTicks(2 * keepEvery)
	a.keepAlong()
	<-a.keeping
	if a.leftWarMatch() == nil {
		t.Fatal("there is no copy to begin with")
	}
	last().over = true
	a.curr = a.sim.Snapshot()
	a.noteWar()
	if m := a.leftWarMatch(); m != nil {
		t.Errorf("a lost match can go on from %d", m.Ticks)
	}
}

// A setup of the war is only its plan: nobody can send another one, and nobody
// can host it.
func TestWarSetupIsChecked(t *testing.T) {
	p := war.Plan{Mission: 2, Level: 2, Picks: []string{"hands", "treads"}}
	raw, err := encodeMatch(warSetup(p))
	if err != nil {
		t.Fatal(err)
	}
	st, err := decodeMatch(raw)
	if err != nil || st.War == nil || !samePlan(*st.War, p) || st.Seed != war.Missions[2].Seed {
		t.Errorf("%+v, %v", st, err)
	}
	if _, err := hostedMatch(raw); err == nil {
		t.Error("somebody can host a match of the war")
	}
	for _, s := range []string{`{"Planets":2,"War":{"Mission":9}}`, `{"Planets":2,"War":{"Mission":1}}`, `{"Planets":2,"War":{"Mission":1,"Picks":["yards"]}}`} {
		if _, err := decodeMatch(json.RawMessage(s)); err == nil {
			t.Error("took", s)
		}
	}
}

// The screen by keyboard and by mouse.
func TestWarScreen(t *testing.T) {
	a, _ := warApp(t)
	a.menu.reset(mmMain)
	a.openWar()
	w := &a.war
	u := &w.ui
	for _, size := range [][2]int32{{1280, 800}, {1920, 1080}, {2560, 1440}, {1024, 640}} {
		_, about, have := u.layout(size[0], size[1])
		for _, r := range []wRect{about, have, u.back.R, u.start.R, u.picks[0], u.picks[1]} {
			if r.X < 0 || r.Y < 0 || r.X+r.W > float32(size[0]) || r.Y+r.H > float32(size[1]) || r.H < 20 {
				t.Errorf("%v: %+v", size, r)
			}
		}
		if u.fresh.R.X+u.fresh.R.W > u.again.R.X || u.again.R.X+u.again.R.W > u.start.R.X {
			t.Errorf("%v: buttons over each other", size)
		}
	}
	u.layout(1920, 1080)
	press := func(k wKey) int { return w.update(wInput{Keys: []wKey{k}}, 0.01) }
	if got := press(wkEnter); got != wsStart {
		t.Errorf("Enter gives %d, want Start", got)
	}
	press(wkRight)
	if u.show != 1 {
		t.Error("right doesn't show the next match")
	}
	click := func(r wRect) int {
		x, y := r.X+r.W/2, r.Y+r.H/2
		return max(w.update(wInput{MouseX: x, MouseY: y, Pressed: true, Down: true}, 0.01), w.update(wInput{MouseX: x, MouseY: y, Released: true}, 0.01))
	}
	if click(u.nodes[4]); u.show != 4 {
		t.Error("a click on a world doesn't show it")
	}
	if got := click(u.level.R); got != wsLevel {
		t.Errorf("a click on the level gives %d", got)
	}
	if got := click(u.fresh.R); got == wsNew {
		t.Error("a war that hasn't begun can be started over")
	}
	p, _ := w.progress.Plan()
	w.progress.Began = time.Now()
	w.progress.End(p, true, 5000)
	if got := click(u.start.R); got == wsStart {
		t.Error("the next match can start without a choice")
	}
	if got := click(u.picks[1]); got != wsPick2 {
		t.Errorf("a click on the second upgrade gives %d", got)
	}
	a.useWar(wsPick2)
	u.layout(1920, 1080)
	a.useWar(wsNew)
	if len(w.progress.Wins) != 1 {
		t.Error("New war doesn't ask")
	}
	a.useWar(wsNew)
	if w.progress.Started() || len(w.progress.Wins) != 0 {
		t.Error("New war does nothing")
	}
}

// The words at the end say what the match was won with.
func TestWarVerdict(t *testing.T) {
	a, last := warApp(t)
	a.readWar()
	a.war.progress.Wins = []war.Win{{Mission: "ground", Pick: "hands"}}
	a.beginWar(t)
	last().over, last().won = true, true
	a.curr = a.sim.Snapshot()
	b, _ := gameOverFor(a.curr, 1)
	if got := a.warVerdict(b, 12*1200).sub; got != "You held out, and the enemy gave up after 12:00" {
		t.Error(got)
	}
	if got := a.warVerdict(b, 5*1200).sub; got != b.sub {
		t.Error(got)
	}
}
