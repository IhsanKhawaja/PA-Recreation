package client

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// The galactic war in the client: its file, starting battles and noting how they end.
// internal/galaxy has its rules, galaxyscreen.go the map and galaxydraw.go what it
// looks like. A battle is a match of the war like those in war.go, with a
// galaxy.Battle in place of a war.Plan.

// galaxyState is the App's part of it.
type galaxyState struct {
	book    galaxy.Book
	read    bool        // from its file
	note    string      // on its screen
	usual   galaxy.Plan // what the next war is set up as
	ui      galaxyScreen
	dressed bool // the players have the colors and names of a battle's sides
}

// galaxyPath is the war's file, beside the settings; "" = it isn't kept.
func (a *App) galaxyPath() string {
	if a.cfg.SettingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.cfg.SettingsPath), "galaxy.json")
}

// readGalaxy loads it, once.
func (a *App) readGalaxy() {
	g := &a.galaxy
	if g.read {
		return
	}
	g.read, g.book = true, galaxy.NewBook()
	g.usual = galaxy.Plan{Seed: rand.Uint64N(1_000_000), Level: galaxy.Usual, Loadout: galaxy.Loadouts[0].ID}
	if p := a.galaxyPath(); p != "" {
		var err error
		if g.book, err = galaxy.Load(p); err != nil {
			fmt.Println("war:", err)
			g.note = "Your war couldn't be read. Its file is kept."
		}
	}
	if w := g.book.War; w != nil { // the next one begins like the last
		g.usual = galaxy.Plan{Seed: g.usual.Seed, Size: w.Size, Level: w.Level, Side: w.Side, Again: w.Again, Loadout: w.Loadout}
	}
}

// saveGalaxy keeps it.
func (a *App) saveGalaxy() {
	p := a.galaxyPath()
	if p == "" {
		return
	}
	if err := a.galaxy.book.Save(p); err != nil {
		fmt.Println("war:", err)
		a.galaxy.note = "The war couldn't be saved."
	}
}

// battleSetup is the setup of b, as a saved match keeps it: the map and who plays.
// Everything else follows from b.
func battleSetup(b galaxy.Battle) GameSetup {
	st := defaultSetup()
	st.Seed, st.seedText = b.Seed, fmt.Sprint(b.Seed)
	st.Planets = min(b.World.Bodies(), MaxPlanets)
	world := b.World.System
	st.Design, st.Designed = &world, true
	st = st.withPlayers(b.Players())
	for i, t := range b.Teams() {
		st.Teams[i] = t
	}
	st.Battle = &b
	return st
}

// battleOf is the battle that is played or watched, or nil.
func (a *App) battleOf() *galaxy.Battle {
	if a.war.match == nil {
		return nil
	}
	return a.war.match.Battle
}

// onlyOnce reports whether what is played can't begin again: where a lost battle ends
// the war, and wherever a battle is over, because the map goes on from there.
func (a *App) onlyOnce() bool {
	b := a.battleOf()
	if b == nil {
		return false
	}
	w := a.galaxy.book.War
	return w == nil || !w.Again || a.war.ended
}

// takeBattle gives the players the colors and names of their sides when a battle begins,
// and the usual ones back after it.
func (a *App) takeBattle() {
	g, b := &a.galaxy, a.battleOf()
	if b == nil && !g.dressed {
		return
	}
	if g.dressed = b != nil; b != nil {
		playerNames = battleNames(b)
	} else {
		playerNames = nil
	}
	a.setPlayerColors(a.settings.Gameplay.PlayerColors)
}

// battleColors is set with each player of a battle in the color of its side: those of one
// side in shades of it.
func (a *App) battleColors(set []rl.Color) []rl.Color {
	b := a.battleOf()
	if b == nil {
		return set
	}
	out := append([]rl.Color(nil), set...)
	seen := map[int8]int{}
	put := func(i int, side int8) {
		c := set[galaxy.Sides[side].Color]
		switch seen[side] {
		case 1:
			c = mixColor(c, rl.White, 0.45)
		case 2:
			c = mixColor(c, rl.Black, 0.4)
		case 3:
			c = mixColor(c, rl.White, 0.7)
		}
		seen[side]++
		if i < len(out) {
			out[i] = c
		}
	}
	put(1, b.Side)
	for i, f := range b.Foes {
		put(2+i, f.Side)
	}
	for i := range b.Allies() {
		put(2+len(b.Foes)+i, b.Side)
	}
	return out
}

// noteBattle notes how the battle went, once it is decided.
func (a *App) noteBattle() {
	w := &a.war
	a.readGalaxy()
	if a.galaxy.book.End(*w.match.Battle, w.won, a.curr.Tick) {
		a.saveGalaxy()
	}
	a.keepMatch() // now, or the last copy of it would be offered to go on with
}

// startBattle fights for the star that is picked, or goes on with the battle there that
// was left.
func (a *App) startBattle() {
	g := &a.galaxy
	g.note = ""
	if g.book.War == nil || a.cfg.NewGame == nil {
		return
	}
	b, ok := g.book.War.Battle(g.ui.pick)
	if !ok {
		return
	}
	if m := g.ui.left; m != nil {
		a.openSaves() // the page that plays one up to where it was left
		a.useSaved(m, 0)
		return
	}
	st := battleSetup(b)
	s, td := a.cfg.NewGame(st)
	a.loadGame(a.noted(s, st), td)
	noteKinds(st, nil)
	a.menu.reset(mmOff)
	a.resetMenuView()
	a.startView(true)
}

// leftBattle is the newest saved match of the battle for star i, if there is one that can
// go on.
func (a *App) leftBattle(i int) *savedMatch {
	w := a.galaxy.book.War
	if w == nil || a.cfg.Replay == nil {
		return nil
	}
	b, ok := w.Battle(i)
	if !ok {
		return nil
	}
	for _, m := range savedMatches(a.matchesDir()) {
		if m.At.Before(w.Began) || a.otherVersion(&m) || !m.canGoOn() || a.war.off[m.file] {
			continue
		}
		if st, err := m.setup(); err == nil && st.Battle != nil && st.Battle.Key() == b.Key() {
			return &m
		}
	}
	return nil
}

// beginGalaxy begins the war that the page before it has set up.
func (a *App) beginGalaxy() {
	g := &a.galaxy
	if !g.book.Has(g.usual.Loadout) {
		return
	}
	g.book.War = galaxy.Begin(g.usual, g.book.Open, time.Now())
	g.usual.Seed = rand.Uint64N(1_000_000)
	a.saveGalaxy()
	a.openGalaxy()
}

// battleNames is what the players of b are called: a leader by name, the others by side.
func battleNames(b *galaxy.Battle) map[protocol.PlayerID]string {
	out := map[protocol.PlayerID]string{}
	for i, f := range b.Foes {
		n := f.Name
		if n == "" {
			if n = galaxy.Sides[f.Side].Name; len(b.Foes) > 1 {
				n = fmt.Sprintf("%s %d", n, i+1)
			}
		}
		out[protocol.PlayerID(2+i)] = n
	}
	for i := range b.Allies() {
		n := "Ally"
		if b.Allies() > 1 {
			n = fmt.Sprintf("Ally %d", i+1)
		}
		out[protocol.PlayerID(2+len(b.Foes)+i)] = n
	}
	return out
}
