package client

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// battleFake is a battle without a world: it ends when it is told to.
type battleFake struct {
	warFake
	battle galaxy.Battle
}

func (s *battleFake) War() WarInfo {
	return WarInfo{Battle: &s.battle, Catalog: []protocol.DefInfo{{ID: "tank", MaxHealth: 130}}}
}

func galaxyApp(t *testing.T) (*App, func() *battleFake) {
	a := savesApp(t)
	a.catalog = map[protocol.DefID]protocol.DefInfo{}
	a.defOrder = []protocol.DefInfo{{ID: "tank", MaxHealth: 100}}
	a.settings = DefaultSettings()
	var last *battleFake
	make := func(st GameSetup) (Sim, []protocol.TerrainData) {
		last = &battleFake{battle: *st.Battle}
		return last, nil
	}
	a.cfg.NewGame = make
	a.cfg.Replay = func(st GameSetup, _ []netplay.Player) (Sim, []protocol.TerrainData) { return make(st) }
	a.menu.reset(mmMain)
	a.openGalaxy()
	a.galaxy.usual.Seed = 77
	t.Cleanup(func() { teamColors, playerNames = teamColorSet(playerColorsStandard), nil })
	return a, func() *battleFake { return last }
}

// frame runs one frame of the screen as drawGalaxy does, without a window.
func (a *App) galaxyFrame(in wInput, frame float64) {
	g := &a.galaxy
	g.layout(1280, 800)
	if g.ui.page == gpSetup {
		a.useGalaxy(galaxyUse{g.updateSetup(in), -1, -1, -1})
	} else {
		a.useGalaxy(g.update(in, frame))
		a.flyOn(frame)
	}
	g.layout(1280, 800)
}

func (a *App) galaxyClick(x, y float32) {
	a.galaxyFrame(wInput{MouseX: x, MouseY: y, Pressed: true, Down: true}, 0.02)
	a.galaxyFrame(wInput{MouseX: x, MouseY: y, Released: true}, 0.02)
}

func (a *App) galaxyHit(r wRect) { a.galaxyClick(r.X+r.W/2, r.Y+r.H/2) }

// fightOut plays the battle that the screen has asked for, as startBattle does without a
// window, to its end.
func (a *App) fightOut(t *testing.T, last func() *battleFake, won bool) {
	t.Helper()
	g := &a.galaxy
	b, ok := g.book.War.Battle(g.ui.pick)
	if !ok || a.menu.action != maBattle {
		t.Fatal("there is no battle to fight")
	}
	a.menu.action = maNone
	st := battleSetup(b)
	s, _ := a.cfg.NewGame(st)
	a.sim = a.noted(s, st)
	a.rec = a.sim.(recorded).rec
	a.takeWar(a.sim)
	last().over, last().won = true, won
	a.curr = a.sim.Snapshot()
	for range 3 {
		a.noteWar()
	}
	a.menu.reset(mmMain)
	a.openGalaxy()
	a.galaxyFrame(wInput{}, 0.02)
}

// A whole war with the mouse alone: set up, every star by clicks on the map, every card
// and every place given up, to the end. What is on disk is the same at every step.
func TestGalaxyByMouse(t *testing.T) {
	a, last := galaxyApp(t)
	g := &a.galaxy
	if g.ui.page != gpSetup {
		t.Fatal("there is a war already")
	}
	a.galaxyFrame(wInput{}, 0.02)
	a.galaxyHit(g.ui.rows[grLevel].at[0])
	a.galaxyHit(g.ui.rows[grSide].at[2])
	a.galaxyHit(g.ui.kits[3]) // locked
	if g.usual.Level != 0 || g.usual.Side != 2 || g.usual.Loadout != "armor" {
		t.Fatalf("set up as %+v", g.usual)
	}
	a.galaxyHit(g.ui.buttons[gwGo].R)
	w := g.book.War
	if w == nil || w.Level != 0 || w.Side != 2 || g.ui.page != gpMap {
		t.Fatal("no war begins")
	}
	dice := rand.New(rand.NewPCG(1, 1))
	gave := false
	for step := 0; g.ui.page != gpOver; step++ {
		if step > 300 {
			t.Fatal("it doesn't end")
		}
		b := &App{cfg: a.cfg}
		b.readGalaxy()
		if x, _ := json.Marshal(b.galaxy.book); string(x) != marshal(t, g.book) {
			t.Fatal("what is on disk is another war")
		}
		if g.ui.page == gpOffer {
			i := dice.IntN(len(w.Offer))
			id, full := w.Offer[i], w.Full(w.Offer[i])
			a.galaxyHit(g.ui.cards[i])
			if full {
				if g.ui.want != id {
					t.Fatal("it isn't asked what to give up")
				}
				had := slices.Clone(w.Techs)
				a.galaxyHit(g.ui.places[1])
				if slices.Contains(w.Techs, had[1]) || !slices.Contains(w.Techs, id) {
					t.Fatalf("%v from %v for %s", w.Techs, had, id)
				}
				gave = true
			}
			if g.ui.page == gpOffer {
				t.Fatal("the card does nothing")
			}
			continue
		}
		var ways []int
		for i := range w.Stars {
			if w.Open(i) && !w.Stars[i].Seen {
				ways = append(ways, i)
			}
		}
		i := ways[dice.IntN(len(ways))]
		p := g.ui.star(w, i)
		a.galaxyClick(p.X, p.Y)
		if g.ui.pick != i {
			t.Fatalf("a click on star %d picks %d", i, g.ui.pick)
		}
		a.galaxyHit(g.ui.buttons[gwGo].R)
		if len(g.ui.fly) == 0 {
			t.Fatal("nobody sets out")
		}
		for range 200 {
			if len(g.ui.fly) > 0 {
				a.galaxyFrame(wInput{}, 0.05)
			}
		}
		if w.Stars[i].Side != galaxy.Nobody {
			a.fightOut(t, last, true)
		}
	}
	if w.State != galaxy.Won || len(g.book.Open) != 4 || !gave {
		t.Errorf("state %d, loadouts %v, gave up %v", w.State, g.book.Open, gave)
	}
	a.galaxyHit(g.ui.buttons[gwGo].R)
	if g.ui.page != gpSetup {
		t.Error("there is no way to another war")
	}
}

func marshal(t *testing.T, v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// By keyboard, and with a lost battle at the end of it.
func TestGalaxyByKeys(t *testing.T) {
	a, last := galaxyApp(t)
	g := &a.galaxy
	press := func(k ...wKey) { a.galaxyFrame(wInput{Keys: k}, 0.05) }
	press(wkTab)
	press(wkRight) // medium
	press(wkTab)
	press(wkRight)
	if g.usual.Size != 1 || g.usual.Level != 2 {
		t.Fatalf("set up as %+v", g.usual)
	}
	press(wkEnter)
	w := g.book.War
	fought := 0
	for step := 0; w.State == galaxy.Going && step < 2000; step++ {
		if g.ui.page == gpOffer {
			press(wkTab)
			press(wkEnter)
			continue
		}
		press(wkTab)
		if len(g.ui.fly) == 0 && a.menu.action == maNone {
			press(wkEnter)
		}
		if a.menu.action == maBattle {
			fought++
			a.fightOut(t, last, fought < 3)
		}
	}
	if w.State != galaxy.Lost || w.Battles != 2 || g.ui.page != gpOver {
		t.Fatalf("%d battles won, state %d", w.Battles, w.State)
	}
	if a.canRestartWar() {
		t.Error("the battle that lost the war can be played again")
	}
	press(wkEnter)
	if g.ui.page != gpSetup || a.galaxyBack() {
		t.Error("the lost war is still there")
	}
}

// Everybody has the color and the name of their side in a battle, and the usual ones after.
func TestBattleColors(t *testing.T) {
	a, _ := galaxyApp(t)
	usual := teamColorSet(playerColorsStandard)
	w := galaxy.Begin(galaxy.Plan{Seed: 5, Level: 4, Side: 3, Loadout: "general"}, nil, time.Now())
	i := w.Leader(1)
	s := w.Stars[i]
	b := galaxy.Battle{Side: 3, Foes: s.Foes, World: s.World, Name: s.Name, Techs: []string{galaxy.Ally}}
	a.takeWar(&battleFake{battle: b})
	n := len(b.Foes)
	if teamColors[1] != usual[5] || teamColors[2] != usual[2] || n < 2 || teamColors[3] == teamColors[2] || teamColors[2+n] == teamColors[1] {
		t.Errorf("the colors are %v", teamColors)
	}
	if playerNames[2] != b.Foes[0].Name || playerNames[3] != "Ember 2" || playerNames[protocol.PlayerID(2+n)] != "Ally" {
		t.Errorf("the names are %v", playerNames)
	}
	a.takeWar(&sumSim{})
	if !slices.EqualFunc(teamColors, usual, func(x, y rl.Color) bool { return x == y }) || playerNames != nil {
		t.Error("they stay after it")
	}
}

// A battle that was left is found again, and only for the star and the technology it was
// fought with.
func TestBattleGoesOn(t *testing.T) {
	a, _ := galaxyApp(t)
	g := &a.galaxy
	a.beginGalaxy()
	w := g.book.War
	for len(w.Offer) > 0 || w.Stars[g.ui.pick].Side == galaxy.Nobody {
		if len(w.Offer) > 0 {
			w.Leave()
		} else {
			w.Go(g.ui.pick)
		}
		a.openGalaxy()
	}
	b, ok := w.Battle(g.ui.pick)
	if !ok {
		t.Fatal("there is no battle")
	}
	st := battleSetup(b)
	s, _ := a.cfg.NewGame(st)
	a.sim = a.noted(s, st)
	a.rec = a.sim.(recorded).rec
	a.takeWar(a.sim)
	a.curr = a.sim.Snapshot()
	a.playTicks(3000)
	a.keepMatch()
	a.openGalaxy()
	if g.ui.left == nil || g.goes() != "Go on from 2:30" {
		t.Fatalf("it isn't found: %q", g.goes())
	}
	back, err := g.ui.left.setup()
	if err != nil || back.Battle == nil || marshal(t, back.Battle) != marshal(t, &b) || back.Players() != b.Players() {
		t.Fatalf("it comes back as %+v, %v", back.Battle, err)
	}
	if _, about, _ := g.ui.left.words(time.Now()); about != "The war: "+b.Name {
		t.Errorf("listed as %q", about)
	}
	a.startBattle()
	if a.menu.top() != mmSaves {
		t.Fatal("going on doesn't play it up")
	}
	a.warMatchOff(a.menu.saves.file)
	if a.menu.top() != mmGalaxy || g.ui.left != nil || g.note == "" {
		t.Error("the war can't go on past a battle of another version")
	}
	a.war.off = nil
	w.Techs = append(w.Techs, "drills")
	if a.leftBattle(g.ui.pick) != nil {
		t.Error("found although there is more technology now")
	}
}

// Nobody can send a battle that can't be, and nobody can host one.
func TestBattleSetupIsChecked(t *testing.T) {
	w := galaxy.Begin(galaxy.Plan{Seed: 5, Loadout: "armor"}, nil, time.Now())
	s := w.Stars[w.Leader(1)]
	b := galaxy.Battle{War: "x", Star: 3, Foes: s.Foes, World: s.World, Name: s.Name, Techs: []string{"vehicles"}}
	raw, err := encodeMatch(battleSetup(b))
	if err != nil {
		t.Fatal(err)
	}
	if st, err := decodeMatch(raw); err != nil || st.Battle == nil || st.Battle.Key() != b.Key() {
		t.Errorf("%+v, %v", st.Battle, err)
	}
	if _, err := hostedMatch(raw); err == nil {
		t.Error("somebody can host a battle of the war")
	}
	b.Techs = []string{"everything"}
	raw, err = encodeMatch(battleSetup(b))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeMatch(raw); err == nil {
		t.Error("took a technology that isn't there")
	}
}

// Nothing of the screen is over the edge or over something else, in any window.
func TestGalaxyLayout(t *testing.T) {
	a, _ := galaxyApp(t)
	g := &a.galaxy
	check := func(page string, sw, sh float32, rs ...wRect) {
		t.Helper()
		for i, r := range rs {
			if r.X < 0 || r.Y < 0 || r.X+r.W > sw || r.Y+r.H > sh || r.W < 20 || r.H < 18 {
				t.Errorf("%s in %vx%v: %d is %+v", page, sw, sh, i, r)
			}
			for j, o := range rs[:i] {
				if r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
					t.Errorf("%s in %vx%v: %d %+v and %d %+v are on each other", page, sw, sh, j, o, i, r)
				}
			}
		}
	}
	sizes := [][2]float32{{1280, 720}, {1280, 800}, {1920, 1080}, {2560, 1440}, {1463, 914}, {1280, 960}}
	for _, s := range sizes {
		g.layout(s[0], s[1])
		u := &g.ui
		rs := slices.Concat(u.kits, []wRect{u.buttons[gwBack].R, u.buttons[gwGo].R, u.buttons[gwSeven].R, u.buttons[gwRoll].R})
		for _, r := range u.rows {
			rs = append(rs, r.at...)
		}
		check("setup", s[0], s[1], rs...)
	}
	a.beginGalaxy()
	g.book.War.Banks = galaxy.MostPlaces - 4
	for _, s := range sizes {
		g.ui.page = gpMap
		g.layout(s[0], s[1])
		u := &g.ui
		check("map", s[0], s[1], slices.Concat(u.places, []wRect{u.area, u.panel, u.buttons[gwBack].R, u.buttons[gwNew].R})...)
		if g := u.buttons[gwGo].R; g.Y+g.H > u.panel.Y+u.panel.H {
			t.Error("the button is under its panel")
		}
		g.ui.page = gpOffer
		g.layout(s[0], s[1])
		check("offer", s[0], s[1], slices.Concat(u.places, u.cards[:], []wRect{u.panel, u.buttons[gwLeave].R})...)
	}
}

// Zooming keeps what is under the cursor there, and the map never leaves the screen.
func TestGalaxyZoom(t *testing.T) {
	a, _ := galaxyApp(t)
	a.beginGalaxy()
	g := &a.galaxy
	g.layout(1280, 800)
	u := &g.ui
	p := u.at(0.6, 0.3)
	u.zoomAt(p.X, p.Y, 4)
	if q := u.at(0.6, 0.3); rl.Vector2Distance(p, q) > 0.5 {
		t.Errorf("what was at %v is at %v", p, q)
	}
	w := g.book.War
	pick := u.pick
	a.galaxyFrame(wInput{MouseX: 300, MouseY: 300, Pressed: true, Down: true}, 0.02)
	x := u.x
	a.galaxyFrame(wInput{MouseX: 340, MouseY: 300, Down: true}, 0.02)
	a.galaxyFrame(wInput{MouseX: 340, MouseY: 300, Released: true}, 0.02)
	if u.x >= x || u.pick != pick || w.At != 0 {
		t.Error("a drag doesn't move the map, or picks something")
	}
	u.zoomAt(p.X, p.Y, -50)
	if u.zoom != 1 || u.x != 0.5 {
		t.Errorf("all the way out it is at %v, %v times", u.x, u.zoom)
	}
}
