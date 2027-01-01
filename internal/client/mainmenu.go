package client

import (
	"math/rand/v2"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// mainMenuScreen is one main-menu page. The menu keeps a stack of them
// (mainMenu.stack): Play pushes the setup screen, Back or Esc pops it.
type mainMenuScreen uint8

const (
	mmOff mainMenuScreen = iota // in a real game
	mmMain
	mmSetup
	mmDesign   // the planet designer (designer.go)
	mmOnline   // create or join a match (onlinemenu.go)
	mmLobby    // in one, before it starts
	mmTutorial // the list of lessons (tutorialmenu.go)
	mmSaves    // the saved matches (savesmenu.go)
	mmWar      // the war for one player (warscreen.go)
	mmGalaxy   // the galactic war (galaxyscreen.go)
	mmSystems  // the solar systems, saved and premade (systemsmenu.go)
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
	maReturn  // game over: Return to menu
	maSystems // main menu, setup and lobby: the list of solar systems
	maSysNew  // there: design a new one
	maSysEdit // or the one that is picked
	maSysUse  // or play on it
	maSysCopy // its code to the clipboard
	maSysPaste
	maUse    // designer: play on this planet
	maOnline // main menu: Multiplayer
	maCreate
	maJoin
	maReady     // lobby: a guest is ready, or not any more
	maCopy      // lobby: the join code to the clipboard
	maTutorial  // main menu: Tutorial
	maLesson    // play mainMenu.lesson
	maTutorPlay // after the last lesson: set up a match
	maNoOffer   // the main menu needn't suggest it again
	maSaves     // main menu: Saved matches
	maWar       // main menu: War
	maSeven     // from there: the seven matches
	maWarStart  // their next one
	maBattle    // the galactic war: fight for the star that is picked
	maRejoin    // back into the match that the game was closed in (rejoin.go)
	maLetGo     // that isn't wanted
	maPlayOn    // in a match: don't wait for whoever has lost the connection
	maWatch     // lobby: a guest would rather watch
)

type mainMenu struct {
	stack     []mainMenuScreen // empty = mmOff; the first entry is the root (mmMain)
	setup     GameSetup
	back      *ticket // a match to go back into, nil = none
	seedFocus bool
	action    menuAction
	ui        setupUI
	focus     focusRing  // the main menu's buttons, for the keyboard
	design    designer   // designer.go
	online    onlineUI   // onlinemenu.go
	greeted   bool       // the setup screen has been opened
	seeded    bool       // the setup has a seed of its own (freshSeed)
	notice    string     // setup: why the match can't start
	planetMap menuMap    // projection.go
	lit       [8]float32 // how bright each entry of the main menu is, 0..1
	lesson    int        // maLesson: which
	saves     savesList  // savesmenu.go
	systems   systemsUI  // systemsmenu.go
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

// menuEscape is Esc (or Back) on the menu: an open dropdown closes first,
// otherwise the screen stack pops.
func (a *App) menuEscape() {
	if d := &a.menu.design; a.menu.top() == mmDesign && (d.openList() != nil || d.entering || d.ask != nil || d.gallery.on || d.map2.hand != nil) {
		if l := d.openList(); l != nil {
			l.Open = false
		}
		d.entering, d.gallery.on, d.map2.hand = false, false, nil
		if d.ask != nil {
			d.unask()
		}
		return
	}
	if a.menu.ui.openDropdown() != nil {
		a.menu.ui.closeDropdowns()
		return
	}
	switch a.menu.top() {
	case mmOnline:
		if a.net != nil { // stop trying to join
			a.leaveOnline()
			return
		}
	case mmLobby:
		a.leaveOnline()
	case mmSaves:
		if a.leaveSaves() {
			return
		}
	case mmSystems:
		if a.menu.systems.stop() {
			return
		}
	case mmGalaxy:
		if a.galaxyBack() {
			return
		}
	}
	a.menu.pop()
	a.menuCame()
}

// menuCame is after the menu has gone back to another screen.
func (a *App) menuCame() {
	a.menu.notice = ""
	a.menu.ui.focus.Cur = -1
	a.menu.ui.systems = a.systems() // the designer may have saved some
	a.menu.seedFocus = false
	if a.menu.top() == mmSystems { // what was designed is in it now
		a.listSystems()
	}
	if a.menu.top() == mmMain {
		a.menu.design.preview.drop()
		if a.menu.design.backdrop {
			a.returnToMenu() // the battle instead of the planet
		}
	}
}

// menuOn reports whether the main menu or setup screen is showing.
func (a *App) menuOn() bool { return a.menu.top() != mmOff }

// returnToMenu loads the menu background world and shows the main menu
// (game-over "Return to menu" and the pause menu's "Main Menu").
func (a *App) returnToMenu() {
	if a.cfg.MenuBackground == nil {
		return
	}
	a.leaveOnline()
	nameOthers(nil)
	whoIs(1)
	lesson, inWar := a.tut.on, a.war.match != nil && !watching
	inBattle := inWar && a.war.match.Battle != nil
	if lesson {
		a.parkLesson()
	}
	s, td := a.cfg.MenuBackground()
	a.loadGame(s, td)
	a.menu.reset(mmMain)
	a.menu.back = a.lostMatch()
	if lesson {
		a.openLessons()
	}
	if inWar {
		a.openGalaxy()
		if !inBattle {
			a.openWar()
		}
	}
	a.resetMenuView()
}

// resetMenuView gives the menu the camera it has at launch (App.New): the
// whole planet at the default distance and angles, out of system view. Without
// it, returning from a match kept the match's zoom, tilt and system view.
func (a *App) resetMenuView() {
	a.stopCamera()
	a.sys = systemCam{}
	a.cam = NewOrbitCamera(a.bodyRadius(a.focus))
}

// menuFrame runs last frame's clicked button.
func (a *App) menuFrame() {
	a.onlineDemo()
	a.onlineFrame() // onlinemenu.go
	act := a.menu.action
	a.menu.action = maNone
	switch act {
	case maPlay:
		a.openSetup()
	case maBack:
		a.menuEscape()
	case maSettings:
		a.openSettings()
	case maQuit:
		a.quitMenu()
	case maPlayOn:
		if a.net != nil && a.net.net != nil {
			a.net.net.Pause(false)
		}
	case maOnline, maCreate, maJoin, maReady, maCopy, maRejoin, maLetGo, maWatch:
		a.answerOffer()
		a.onlineAction(act)
	case maStart:
		if a.menu.top() == mmLobby {
			a.onlineAction(act)
			break
		}
		if a.cfg.NewGame == nil {
			return
		}
		st := a.menu.setup.chosen()
		if err := a.checkMatch(st); err != nil {
			a.menu.notice = sentence(err)
			return
		}
		s, td := a.cfg.NewGame(st)
		a.loadGame(a.noted(s, st), td)
		noteKinds(st, nil)
		a.menu.reset(mmOff)
		a.resetMenuView()           // not as the designer left it
		a.startView(!st.Spectate()) // G13: spectating only centers
	case maReturn:
		a.returnToMenu()
	case maTutorial:
		a.openLessons()
	case maSaves:
		a.answerOffer()
		a.openSaves()
	case maLesson:
		a.startLesson(a.menu.lesson, false)
	case maTutorPlay:
		a.returnToMenu()
		a.menu.reset(mmMain)
		a.menu.action = maPlay
	case maWar:
		a.answerOffer()
		a.openGalaxy()
	case maSeven:
		a.openWar()
	case maBattle:
		a.startBattle()
	case maWarStart:
		a.startWar()
	case maNoOffer:
		a.answerOffer()
	case maSystems:
		a.answerOffer()
		a.openSystems()
	case maSysNew, maSysEdit, maSysUse, maSysCopy, maSysPaste:
		a.systemAction(act)
	case maUse:
		a.useDesign()
	}
	// Closing Settings from the main menu goes back to the menu, not the pause menu.
	if a.menuOn() && a.pause.screen == menuPause {
		a.pause.screen = menuClosed
	}
	switch {
	case !a.menuOn():
	case a.menu.top() == mmDesign:
		a.designFrame()
	case a.menu.top() == mmOnline:
		a.onlineTyping()
	case a.menu.top() == mmSaves:
		a.savesFrame()
	case a.menu.top() == mmSystems:
		a.takeDesign(a.menu.design.preview.poll())
		a.menu.systems.typing(typed)
	default:
		a.takeDesign(a.menu.design.preview.poll()) // one asked for just before leaving the designer
		if old := a.menu.setup.seedText; a.menu.seedFocus {
			if a.menu.setup.seedText = typed(old, maxSeedText, isDigit); a.menu.setup.seedText != old {
				a.menu.notice = ""
			}
		}
	}
}

// openSetup shows the setup screen of a match against the computer.
func (a *App) openSetup() {
	a.answerOffer()
	a.menu.push(mmSetup)
	a.freshSeed()
	a.menu.ui = newSetupUI()
	a.menu.ui.systems = a.systems()
	a.menu.notice = ""
	a.greet()
}

// freshSeed gives the first match that is set up a solar system of its own, rather than
// everybody the same one.
func (a *App) freshSeed() {
	if a.menu.seeded || a.cfg.ScreenshotPath != "" || a.cfg.SettingsPath == "" {
		return
	}
	a.menu.seeded = true
	a.menu.setup.seedText = strconv.FormatUint(rand.Uint64N(1_000_000), 10)
}

// checkMatch says why a match with st wouldn't work: the seed or the players
// may have changed since its system was designed.
func (a *App) checkMatch(st GameSetup) error {
	if _, err := st.PlayerTeams(); err != nil {
		return err
	}
	if st.System() == nil || a.cfg.PreviewPlanet == nil {
		return nil
	}
	_, err := a.cfg.PreviewPlanet(st, 1)()
	return err
}

// maxSeedText is the most digits of a seed that always fit a uint64.
const maxSeedText = 19

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// typed is s after this frame's typing: the characters ok allows, up to most
// of them, and Backspace.
func typed(s string, most int, ok func(rune) bool) string {
	t := []rune(s)
	for c := rl.GetCharPressed(); c != 0; c = rl.GetCharPressed() {
		if ok(rune(c)) && len(t) < most {
			t = append(t, rune(c))
		}
	}
	if (rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace)) && len(t) > 0 {
		t = t[:len(t)-1]
	}
	return string(t)
}

// givenName is a name field's text while it is still the one the game gave: what is
// typed takes its place, instead of standing behind it.
type givenName struct {
	at    int  // the widget with the focus last frame
	fresh bool // the field has the focus, and its text is the game's
}

// look notes which widget has the focus; name is the field's, given the game's text.
func (g *givenName) look(focus, field int, name, given string) {
	if focus != g.at {
		g.at, g.fresh = focus, focus == field && name == given
	}
}

// change is the field's text when typing made now of was.
func (g *givenName) change(was, now string) string {
	if !g.fresh || now == was {
		return now
	}
	g.fresh = false
	rest, typedMore := strings.CutPrefix(now, was)
	if !typedMore { // Backspace
		return ""
	}
	return rest
}

// loadGame swaps in a different game (new terrain too): planet meshes are
// rebuilt and every piece of per-game client state is reset.
func (a *App) loadGame(s Sim, terrain []protocol.TerrainData) {
	if a.lookOn() {
		drawLoading("Loading...")
	}
	a.dropBackdrop() // designer.go
	a.swapGame(s, terrain, func() {
		a.addPlanets(terrain)
	})
}

// swapGame puts another game in place of this one; add makes its planets.
func (a *App) swapGame(s Sim, terrain []protocol.TerrainData, add func()) {
	a.keepMatch()
	a.replay.halt()
	a.rec, a.replay, watching, onlooker = nil, nil, false, false
	switch s := s.(type) {
	case recorded:
		a.rec = s.rec
	case recordedOnline:
		a.rec = s.rec
	case *replaySim:
		a.replay, watching = s, true
	}
	a.unloadPlanets()
	a.terrain = terrain
	a.step.drop()
	a.sim = s
	a.takeWar(s) // war.go
	a.curr = a.snapshot()
	learnTeams(&a.curr)
	a.prev = a.curr
	add()
	a.restartReq = false
	a.pause.screen, a.pause.capture = menuClosed, ActNone
	a.acc, a.hudIn, a.hudLow = 0, 0, 0
	a.pending = a.pending[:0]
	a.input, a.sand, a.follow = inputState{}, sandState{}, camFollow{}
	a.ping, a.players, playerKinds = pingState{}, playerRow{}, nil
	a.marks = bookmarks{}
	a.tempo = tempo{}
	a.decals.line = linePlan{}
	a.hoverUnit = -1
	a.hoverGhost = -1
	a.combat.fx = a.combat.fx[:0]
	a.combat.shots = a.combat.shots[:0]
	a.resetAlerts()
	a.anim.reset()
	old := a.bodyRadius(a.focus)
	a.focus = initialFocus(0, a.curr, localPlayer)
	a.cam.Reframe(old, a.bodyRadius(a.focus))
	a.setFocus(a.focus)
	a.updateFog(true)
}

// menuButton draws a button and records act when it is clicked.
func (a *App) menuButton(x, y, w, h int32, label string, act menuAction, focused bool) bool {
	b := Button{R: wRect{float32(x), float32(y), float32(w), float32(h)}, Label: label}
	drawButtonW(&b, focused)
	clicked := wHot(b.R) && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	if clicked && act != maNone {
		a.menu.action = act
	}
	return clicked
}

// mainButtons are the main menu's entries, top to bottom.
var mainButtons = []struct {
	label string
	act   menuAction
}{{"Play", maPlay}, {"War", maWar}, {"Multiplayer", maOnline}, {"System creator", maSystems}, {"Saved matches", maSaves}, {"Tutorial", maTutorial}, {"Settings", maSettings}, {"Quit", maQuit}}

// mainKeys is the main menu by keyboard: Tab or the arrows move the focus,
// Enter or Space presses the button that has it.
func (m *mainMenu) mainKeys(in wInput) menuAction {
	m.focus.N = len(mainButtons)
	if in.Pressed { // back to the mouse, like the setup screen
		m.focus.Cur = -1
	}
	if in.key(wkDown) {
		in.Keys = append(in.Keys, wkTab)
	}
	if in.key(wkUp) {
		in.Keys = append(in.Keys, wkBackTab)
	}
	m.focus.Update(in)
	if m.focus.Cur >= 0 && in.key(wkEnter) {
		return mainButtons[m.focus.Cur].act
	}
	return maNone
}

// drawMainMenu draws the main menu or setup screen over the background battle.
func (a *App) drawMainMenu() {
	if a.pause.open() {
		return // Settings is drawn by drawPauseMenu
	}
	if a.menu.top() == mmDesign {
		zoomed(func() { a.drawDesigner(int32(winW()), int32(winH())) }) // designerdraw.go
		return
	}
	if a.menu.top() == mmMain {
		zoomed(warmSettings) // settingsdraft.go
		act := a.menu.mainKeys(readWInput())
		if hit := a.drawMainScreen(); hit != maNone {
			act = hit
		}
		if act != maNone {
			a.menu.action = act
		}
		return
	}
	if a.menu.top() == mmGalaxy {
		zoomed(a.drawGalaxy) // galaxyscreen.go
		return
	}
	a.drawMenuMap(a.menuDisc())
	zoomed(a.drawMenuScreen)
}

// drawMenuScreen draws the screens behind the main menu's entries.
func (a *App) drawMenuScreen() {
	sw, sh := int32(winW()), int32(winH())
	fillBox(0, 0, sw+1, sh+1, rl.NewColor(0, 6, 9, 150))
	k := hudScaleFor(float64(sw), float64(sh))
	head := map[mainMenuScreen]string{mmSetup: "New match", mmOnline: "Multiplayer", mmLobby: "Lobby", mmTutorial: "Tutorial", mmSaves: "Saved matches", mmWar: "Seven matches", mmSystems: "System creator"}[a.menu.top()]
	if a.menu.top() == mmSystems && a.matchScreen() >= 0 {
		head = "Load a system"
	}
	size, y := int32(54*k), sh/5-int32(26*k)
	if t := a.menu.top(); t == mmSetup || t == mmLobby || t == mmSystems { // their panels need the room
		size = min(size, 44)
		y = int32(setupPanel(sw, sh, t == mmLobby).Y) - size - 18
		if t == mmLobby {
			y -= 58
		}
	}
	glowText(faceWide, head, sw/2-faceWidth(faceWide, head, size)/2, y, size, lightText, rl.Fade(lightCol, 0.5), max(int32(12*k), 4))
	switch a.menu.top() {
	case mmOnline:
		a.drawOnlineScreen(sw, sh)
	case mmLobby:
		a.drawLobby(sw, sh)
	case mmTutorial:
		a.drawLessons(sw, sh)
	case mmSaves:
		a.drawSaves(sw, sh)
	case mmWar:
		a.drawWar(sw, sh)
	case mmSystems:
		a.drawSystems(sw, sh)
	default:
		a.drawSetup(sw, sh)
	}
	tourHand.draw()
}

// drawReturnToMenu draws the buttons under the end of a match: the graphs (graphs.go)
// and "Return to menu" (G11).
func (a *App) drawReturnToMenu() {
	if a.pause.open() || a.tut.on || a.graphsUp() {
		return
	}
	if _, ok := gameOverFor(a.curr, localPlayer); !ok || !a.overShown() || a.overFor < overWait+hudInTime && a.cfg.ScreenshotPath == "" {
		return
	}
	zoomed(func() {
		label := "Return to menu"
		if a.war.match != nil && !watching {
			label = "Back to the war"
		}
		x, y := int32(winW()/2), int32(winH()/2)+gameOverBand(len(a.curr.Players))/2+15
		back := a.cfg.MenuBackground != nil
		switch graphs := a.graphsOffered(); {
		case graphs && back:
			a.drawGraphsButton(x-245, y, 200)
			a.menuButton(x-35, y, 280, 44, label, maReturn, false)
		case graphs:
			a.drawGraphsButton(x-100, y, 200)
		case back:
			a.menuButton(x-140, y, 280, 44, label, maReturn, false)
		}
	})
}

// newMainMenu is the menu state for Config.MainMenu.
func newMainMenu(on bool, demo string) mainMenu {
	m := mainMenu{setup: defaultSetup(), ui: newSetupUI(), focus: newFocusRing(len(mainButtons))}
	if on {
		m.reset(mmMain)
		m.demoSetup(demo) // skirmish.go; the designer's: designer.go
	}
	return m
}
