package client

import (
	"math/rand/v2"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// GameSetup is what the setup screen (G11) asks for. cmd/game turns it into
// a sim.Config.
type GameSetup struct {
	Seed     uint64
	Size     int  // 0 small, 1 medium, 2 large (cmd/game maps it to Config.Freq)
	AIvsAI   bool // false: you vs the AI; true: the AI plays both sides, you watch
	Planets  int  // 1 or 2 (2 = the moon)
	seedText string
}

// SizeNames labels GameSetup.Size.
var SizeNames = [3]string{"Small", "Medium", "Large"}

// mainMenuScreen is one main-menu page. The menu keeps a stack of them
// (mainMenu.stack): Play pushes the setup screen, Back or Esc pops it.
type mainMenuScreen uint8

const (
	mmOff mainMenuScreen = iota // in a real game
	mmMain
	mmSetup
)

// menuAction is a button clicked this frame, run at the start of the next.
type menuAction uint8

const (
	maNone menuAction = iota
	maPlay
	maSettings
	maQuit
	maStart
	maBack
	maReturn // game over: Return to menu
)

type mainMenu struct {
	stack     []mainMenuScreen // empty = mmOff; the first entry is the root (mmMain)
	setup     GameSetup
	seedFocus bool
	action    menuAction
	ui        setupUI
}

// top is the screen showing (mmOff when the menu is closed).
func (m *mainMenu) top() mainMenuScreen {
	if len(m.stack) == 0 {
		return mmOff
	}
	return m.stack[len(m.stack)-1]
}

func (m *mainMenu) push(s mainMenuScreen) { m.stack = append(m.stack, s) }

// pop goes back one screen. The root screen stays: Back on the main menu
// does nothing (Esc never quits).
func (m *mainMenu) pop() {
	if len(m.stack) > 1 {
		m.stack = m.stack[:len(m.stack)-1]
	}
}

// reset replaces the whole stack with s (or closes the menu for mmOff).
func (m *mainMenu) reset(s mainMenuScreen) {
	m.stack = m.stack[:0]
	if s != mmOff {
		m.stack = append(m.stack, s)
	}
}

// setupUI is the widgets of the setup screen. Tab order is the field order:
// seed text, Random, World size, Players, Planets, Back, Start.
type setupUI struct {
	focus                  focusRing
	random, back, start    Button
	size, players, planets Dropdown
}

const (
	suSeed = iota
	suRandom
	suSize
	suPlayers
	suPlanets
	suBack
	suStart
	suCount
)

func newSetupUI() setupUI {
	return setupUI{
		focus:   newFocusRing(suCount),
		random:  Button{Label: "Random"},
		back:    Button{Label: "Back"},
		start:   Button{Label: "Start"},
		size:    Dropdown{Options: SizeNames[:]},
		players: Dropdown{Options: []string{"You vs AI", "AI vs AI (watch)"}},
		planets: Dropdown{Options: []string{"1", "2"}},
	}
}

func (u *setupUI) dropdowns() []*Dropdown { return []*Dropdown{&u.size, &u.players, &u.planets} }

// openDropdown is the open dropdown, or nil.
func (u *setupUI) openDropdown() *Dropdown {
	for _, d := range u.dropdowns() {
		if d.Open {
			return d
		}
	}
	return nil
}

// closeDropdowns cancels any open dropdown.
func (u *setupUI) closeDropdowns() {
	for _, d := range u.dropdowns() {
		d.Open = false
	}
}

// menuEscape is Esc (or Back) on the menu: an open dropdown closes first,
// otherwise the screen stack pops.
func (a *App) menuEscape() {
	if a.menu.ui.openDropdown() != nil {
		a.menu.ui.closeDropdowns()
		return
	}
	a.menu.pop()
	a.menu.ui.focus.Cur = -1
	a.menu.seedFocus = false
}

// menuOn reports whether the main menu or setup screen is showing.
func (a *App) menuOn() bool { return a.menu.top() != mmOff }

// returnToMenu loads the menu background world and shows the main menu
// (game-over "Return to menu" and the pause menu's "Main Menu").
func (a *App) returnToMenu() {
	if a.cfg.MenuBackground == nil {
		return
	}
	s, td := a.cfg.MenuBackground()
	a.loadGame(s, td)
	a.menu.reset(mmMain)
	a.resetMenuView()
}

// resetMenuView gives the menu the camera it has at launch (App.New): the
// whole planet at the default distance and angles, out of system view. Without
// it, returning from a match kept the match's zoom, tilt and system view.
func (a *App) resetMenuView() {
	a.sys = systemCam{}
	a.cam = NewOrbitCamera(a.bodyRadius(a.focus))
}

// menuFrame runs last frame's clicked button.
func (a *App) menuFrame() {
	act := a.menu.action
	a.menu.action = maNone
	switch act {
	case maPlay:
		a.menu.push(mmSetup)
		a.menu.ui = newSetupUI()
	case maBack:
		a.menuEscape()
	case maSettings:
		a.pause.screen = menuSettings
	case maQuit:
		a.quit = true
	case maStart:
		if a.cfg.NewGame == nil {
			return
		}
		st := a.menu.setup
		if v, err := strconv.ParseUint(st.seedText, 10, 64); err == nil {
			st.Seed = v
		}
		s, td := a.cfg.NewGame(st)
		a.loadGame(s, td)
		a.menu.reset(mmOff)
		a.FocusOwnCommander(!st.AIvsAI) // G13: spectating only centers
	case maReturn:
		a.returnToMenu()
	}
	// Closing Settings from the main menu goes back to the menu, not the pause menu.
	if a.menuOn() && a.pause.screen == menuPause {
		a.pause.screen = menuClosed
	}
	if a.menuOn() && a.menu.seedFocus {
		for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
			if c >= '0' && c <= '9' && len(a.menu.setup.seedText) < 19 {
				a.menu.setup.seedText += string(rune(c))
			}
		}
		if rl.IsKeyPressed(rl.KeyBackspace) && len(a.menu.setup.seedText) > 0 {
			t := a.menu.setup.seedText
			a.menu.setup.seedText = t[:len(t)-1]
		}
	}
}

// loadGame swaps in a different game (new terrain too): planet meshes are
// rebuilt and every piece of per-game client state is reset.
func (a *App) loadGame(s Sim, terrain []protocol.TerrainData) {
	for _, pm := range a.planets {
		pm.unload()
	}
	a.planets = a.planets[:0]
	a.terrain = terrain
	a.sim = s
	a.curr = a.snapshot()
	a.prev = a.curr
	for _, td := range a.terrain {
		moon := len(a.curr.Bodies) > 0 && td.Body != a.curr.Bodies[0].ID
		a.planets = append(a.planets, newPlanetMesh(td, a.light, moon, a.tileOutlines()))
	}
	a.restartReq = false
	a.pause.screen, a.pause.capture = menuClosed, ActNone
	a.acc = 0
	a.pending = a.pending[:0]
	a.input = inputState{}
	a.hoverUnit = -1
	a.hoverGhost = -1
	a.combat.fx = a.combat.fx[:0]
	a.combat.shots = a.combat.shots[:0]
	a.anim.reset()
	old := a.bodyRadius(a.focus)
	a.focus = initialFocus(0, a.curr, localPlayer)
	a.cam.Reframe(old, a.bodyRadius(a.focus))
	a.setFocus(a.focus)
	a.updateFog(true)
}

// menuButton draws a button and records act when it is clicked.
func (a *App) menuButton(x, y, w, h int32, label string, act menuAction) bool {
	r := rl.NewRectangle(float32(x), float32(y), float32(w), float32(h))
	hot := rl.CheckCollisionPointRec(rl.GetMousePosition(), r)
	bg := rl.NewColor(20, 26, 44, 220)
	if hot {
		bg = rl.NewColor(50, 70, 120, 235)
	}
	rl.DrawRectangleRec(r, bg)
	rl.DrawRectangleLinesEx(r, 1, rl.NewColor(120, 150, 220, 255))
	rl.DrawText(label, x+w/2-rl.MeasureText(label, 22)/2, y+h/2-11, 22, rl.RayWhite)
	clicked := hot && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	if clicked && act != maNone {
		a.menu.action = act
	}
	return clicked
}

// drawMainMenu draws the main menu or setup screen over the background battle.
func (a *App) drawMainMenu() {
	if a.pause.open() {
		return // Settings is drawn by drawPauseMenu
	}
	sw, sh := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	rl.DrawRectangle(0, 0, sw, sh, rl.NewColor(0, 0, 0, 70))
	cx := sw / 2
	title := "ORBITFALL"
	rl.DrawText(title, cx-rl.MeasureText(title, 80)/2, sh/5, 80, rl.NewColor(230, 236, 255, 255))
	bw, bh := int32(280), int32(48)
	y := sh/5 + 140
	if a.menu.top() == mmMain {
		for _, b := range []struct {
			l string
			a menuAction
		}{{"Play", maPlay}, {"Settings", maSettings}, {"Quit", maQuit}} {
			a.menuButton(cx-bw/2, y, bw, bh, b.l, b.a)
			y += bh + 14
		}
		return
	}
	a.drawSetup(cx, y, bw, bh)
}

// drawSetup is the setup screen: the widgets of a.menu.ui laid out from y,
// updated from this frame's input, then drawn (open dropdown lists last).
func (a *App) drawSetup(cx, y, bw, bh int32) {
	st := &a.menu.setup
	u := &a.menu.ui
	if u.focus.N == 0 {
		*u = newSetupUI()
	}
	in := readWInput()
	lx := cx - 260
	rowRect := func() wRect { return wRect{float32(cx - 60), float32(y), 320, float32(bh)} }

	// Layout (the rows are drawn below as it goes).
	seedR := wRect{float32(cx - 60), float32(y), 200, float32(bh)}
	u.random.R = wRect{float32(cx + 150), float32(y), 110, float32(bh)}
	y += bh + 14
	u.size.R = rowRect()
	y += bh + 14
	u.players.R = rowRect()
	y += bh + 14
	u.planets.R = rowRect()
	y += bh + 30
	u.back.R = wRect{float32(cx - bw - 10), float32(y), float32(bw), float32(bh)}
	u.start.R = wRect{float32(cx + 10), float32(y), float32(bw), float32(bh)}

	// Widgets mirror GameSetup.
	u.size.Sel = st.Size
	u.players.Sel = 0
	if st.AIvsAI {
		u.players.Sel = 1
	}
	u.planets.Sel = st.Planets - 1

	// An open dropdown owns the mouse and the keys; the others see nothing.
	modal := u.openDropdown()
	if modal == nil {
		u.focus.Update(in)
		if in.Pressed {
			u.focus.Cur = -1 // a click on a widget focuses it below
			if seedR.contains(in.MouseX, in.MouseY) {
				u.focus.Cur = suSeed
			}
		}
	}
	idle := in.noMouse()
	idle.Keys = nil
	input := func(w *Dropdown) wInput {
		if modal != nil && modal != w {
			return idle
		}
		return in
	}
	ctl := func() wInput {
		if modal != nil {
			return idle
		}
		return in
	}
	foc := func(i int) bool { return u.focus.Cur == i }
	for i, d := range []*Dropdown{&u.size, &u.players, &u.planets} {
		r := d.Update(input(d), foc(suSize+i))
		if r.Clicked {
			u.focus.Cur = suSize + i
		}
	}
	if r := u.random.Update(ctl(), foc(suRandom)); r.Fired {
		st.seedText = strconv.FormatUint(rand.Uint64N(1_000_000), 10)
		u.focus.Cur = suRandom
	}
	if r := u.back.Update(ctl(), foc(suBack)); r.Fired {
		a.menu.action = maBack
	}
	if r := u.start.Update(ctl(), foc(suStart)); r.Fired {
		a.menu.action = maStart
	}
	st.Size = u.size.Sel
	st.AIvsAI = u.players.Sel == 1
	st.Planets = u.planets.Sel + 1
	a.menu.seedFocus = u.focus.Cur == suSeed

	// Draw.
	y0 := int32(seedR.Y)
	for i, l := range []string{"Seed", "World size", "Players", "Planets"} {
		rl.DrawText(l, lx, y0+int32(i)*(bh+14)+13, 22, rl.LightGray)
	}
	rl.DrawRectangleRec(seedR.rl(), rl.NewColor(10, 14, 26, 230))
	rl.DrawRectangleLinesEx(seedR.rl(), 1, wBorderFor(a.menu.seedFocus))
	rl.DrawText(st.seedText, cx-50, y0+13, 22, rl.RayWhite)
	drawButtonW(&u.random, foc(suRandom))
	drawDropdown(&u.size, foc(suSize))
	drawDropdown(&u.players, foc(suPlayers))
	drawDropdown(&u.planets, foc(suPlanets))
	drawButtonW(&u.back, foc(suBack))
	drawButtonW(&u.start, foc(suStart))
	for _, d := range u.dropdowns() {
		drawDropdownList(d)
	}
}

// drawReturnToMenu draws the game-over "Return to menu" button (G11).
func (a *App) drawReturnToMenu() {
	if a.cfg.MenuBackground == nil || a.pause.open() {
		return
	}
	if _, ok := gameOverFor(a.curr, localPlayer); !ok {
		return
	}
	sw, sh := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	a.menuButton(sw/2-140, sh/2+gameOverBandH/2+15, 280, 44, "Return to menu", maReturn)
}

// newMainMenu is the menu state for Config.MainMenu.
func newMainMenu(on bool, demo string) mainMenu {
	m := mainMenu{setup: GameSetup{Seed: 1, Size: 1, Planets: 2, seedText: "1"}, ui: newSetupUI()}
	if on {
		m.reset(mmMain)
		if demo == "setup" || demo == "setup-open" {
			m.push(mmSetup)
		}
		if demo == "setup-open" {
			m.ui.size.Open, m.ui.size.Cursor = true, m.setup.Size
		}
	}
	return m
}
