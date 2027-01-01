package client

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// The war for one player in the client: how far it is, starting its matches and
// noting how they end. internal/war holds the matches, warscreen.go draws the
// screen in the main menu and warhud.go what a match shows of its mission.

// WarTarget is a building that a mission marks.
type WarTarget struct {
	ID   protocol.EntityID
	Name string
	Body protocol.BodyID
	Pos  mathx.Vec3 // planet-local
}

// WarInfo is what a match of the war says about itself.
type WarInfo struct {
	Plan    war.Plan
	Battle  *galaxy.Battle // it is a battle of the galactic war (galaxy.go), and there is no Plan
	Targets []WarTarget
	Catalog []protocol.DefInfo // the player's own units and buildings: what can be built, and what is better
}

// WarSim is a Sim that is a match of the war (cmd/game makes it).
type WarSim interface {
	Sim
	War() WarInfo
	Stands(target int) bool // it isn't destroyed yet. Asked while a Step may run
}

// warOf is the match of the war that s is, under whatever notes or replays it.
func warOf(s Sim) WarSim {
	switch s := s.(type) {
	case recorded:
		return warOf(s.Sim)
	case *replaySim:
		return warOf(s.Sim)
	case WarSim:
		return s
	}
	return nil
}

// warState is the App's part of it.
type warState struct {
	progress war.Progress
	read     bool            // from its file
	note     string          // on its screen
	off      map[string]bool // files of matches that turned out to be from another version

	sim   WarSim   // the match being played or watched, nil = that is no match of the war
	match *WarInfo // what it says
	ended bool     // and how it went is noted
	won   bool
	hud   warHUD    // warhud.go
	ui    warScreen // warscreen.go
}

// warPath is the war's file, beside the settings; "" = it isn't kept.
func (a *App) warPath() string {
	if a.cfg.SettingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.cfg.SettingsPath), "war.json")
}

// readWar loads it, once.
func (a *App) readWar() {
	w := &a.war
	if w.read {
		return
	}
	w.read, w.progress = true, war.New()
	if p := a.warPath(); p != "" {
		var err error
		if w.progress, err = war.Load(p); err != nil {
			fmt.Println("war:", err)
			w.note = "Your war couldn't be read. This is a new one, and the old file is kept."
		}
	}
}

// saveWar keeps it.
func (a *App) saveWar() {
	p := a.warPath()
	if p == "" {
		return
	}
	if err := a.war.progress.Save(p); err != nil {
		fmt.Println("war:", err)
		a.war.note = "The war couldn't be saved."
	}
}

// warSetup is the setup of plan's match, as a saved match keeps it: the map and
// who plays. Everything else follows from the plan.
func warSetup(p war.Plan) GameSetup {
	m := p.Match()
	st := defaultSetup()
	st.Seed, st.seedText = m.Seed, fmt.Sprint(m.Seed)
	st.Planets = min(m.World.Bodies(), MaxPlanets)
	world := m.World
	st.Design, st.Designed = &world, true
	st = st.withPlayers(p.Players())
	for i, t := range p.Teams() {
		st.Teams[i] = t
	}
	st.War = &p
	return st
}

// takeWar notes whether s, which is about to be played, is a match of the war, and
// takes what its player can build.
func (a *App) takeWar(s Sim) {
	w := &a.war
	w.sim, w.match, w.ended, w.won, w.hud = warOf(s), nil, false, false, warHUD{}
	defer a.takeBattle() // galaxy.go
	a.usual = nil
	list := a.defOrder
	if w.sim != nil {
		info := w.sim.War()
		w.match = &info
		w.hud.open = !watching
		a.usual = make(map[protocol.DefID]protocol.DefInfo, len(list))
		for _, d := range list {
			a.usual[d.ID] = d
		}
		list = info.Catalog
	}
	if o, ok := s.(interface{ Own() []protocol.DefInfo }); ok && w.sim == nil { // what this match has none of (defs/limits.go)
		if own := o.Own(); own != nil {
			list = own
		}
	}
	for _, d := range list {
		a.catalog[d.ID] = d
	}
}

// infoOf is what def is like as owner has it.
func (a *App) infoOf(owner protocol.PlayerID, def protocol.DefID) protocol.DefInfo {
	if a.usual != nil && owner != localPlayer {
		if d, ok := a.usual[def]; ok {
			return d
		}
	}
	return a.catalog[def]
}

// noteWar notes how the match of the war went, once it is decided. It is called
// every frame.
func (a *App) noteWar() {
	w := &a.war
	if w.match == nil || w.ended || watching || !a.curr.GameOver {
		return
	}
	b, _ := gameOverFor(a.curr, localPlayer)
	w.ended, w.won = true, b.title == "VICTORY"
	if w.match.Battle != nil {
		a.noteBattle() // galaxy.go
		return
	}
	a.readWar()
	if w.progress.End(w.match.Plan, w.won, a.curr.Tick) {
		a.saveWar()
	}
	a.keepMatch() // now, or the last copy of the match under way would be offered to go on with
}

// startWar plays the match to come, or goes on with the one that was left.
func (a *App) startWar() {
	w := &a.war
	w.note = ""
	p, ok := w.progress.Plan()
	if !ok || a.cfg.NewGame == nil {
		return
	}
	if m := w.ui.left; m != nil {
		a.openSaves() // the page that plays one up to where it was left
		a.useSaved(m, 0)
		return
	}
	if !w.progress.Started() {
		w.progress.Began = time.Now()
		a.saveWar()
	}
	st := warSetup(p)
	s, td := a.cfg.NewGame(st)
	a.loadGame(a.noted(s, st), td)
	noteKinds(st, nil)
	a.menu.reset(mmOff)
	a.resetMenuView()
	a.startView(true)
}

// leftWarMatch is the newest saved match of the war that is the one to come, and
// can go on. nil if there is none.
func (a *App) leftWarMatch() *savedMatch {
	p, ok := a.war.progress.Plan()
	if !ok || a.cfg.Replay == nil {
		return nil
	}
	for _, m := range savedMatches(a.matchesDir()) {
		if m.At.Before(a.war.progress.Began) || a.otherVersion(&m) || !m.canGoOn() || a.war.off[m.file] {
			continue
		}
		if st, err := m.setup(); err == nil && st.War != nil && samePlan(*st.War, p) {
			return &m
		}
	}
	return nil
}

// warMatchOff notes that the match in file can't go on, which only shows on
// playing it up to where it was left, and goes back to the war if the player came
// from there: the match can be started again.
func (a *App) warMatchOff(file string) {
	w := &a.war
	if w.off == nil {
		w.off = map[string]bool{}
	}
	w.off[file] = true
	if n := len(a.menu.stack); n > 1 && a.menu.stack[n-2] == mmWar {
		a.menu.pop()
		a.openWar()
		w.note = "That match is from another version of the game. Start it again."
	}
	if n := len(a.menu.stack); n > 1 && a.menu.stack[n-2] == mmGalaxy {
		a.menu.pop()
		a.openGalaxy()
		a.galaxy.note = "That battle is from another version of the game. Fight it again."
	}
}

func samePlan(p, q war.Plan) bool {
	return p.Mission == q.Mission && p.Level == q.Level && slices.Equal(p.Picks, q.Picks)
}

// newWar forgets the one there is.
func (a *App) newWar() {
	l := a.war.progress.Level
	a.war.progress = war.New()
	a.war.progress.Level = l
	if p := a.warPath(); p != "" {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			fmt.Println("war:", err)
		}
	}
}

// warVerdict is what the panel at the end says instead of that a commander fell.
func (a *App) warVerdict(b gameOverBanner, tick uint64) gameOverBanner {
	w := &a.war
	if w.match == nil || w.match.Battle != nil {
		return b
	}
	m := w.match.Plan.Match()
	if b.title == "VICTORY" && (m.Goal == war.Hold && float64(tick) >= m.Minutes*1200 || m.Goal == war.Targets && a.targetsLeft() == 0) {
		b.sub = m.Won + " after " + clockText(tick)
	}
	return b
}

// targetsLeft is how many of the marked buildings still stand. The player is told
// at once, in sight or not.
func (a *App) targetsLeft() (n int) {
	w := &a.war
	if w.match == nil {
		return 0
	}
	for i := range w.match.Targets {
		if w.sim.Stands(i) {
			n++
		}
	}
	return n
}
