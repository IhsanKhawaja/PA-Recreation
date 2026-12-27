package client

import (
	"fmt"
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

// mainMenuScreen is which main-menu page is shown.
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
	screen    mainMenuScreen
	setup     GameSetup
	seedFocus bool
	action    menuAction
}

// menuOn reports whether the main menu or setup screen is showing.
func (a *App) menuOn() bool { return a.menu.screen != mmOff }

// returnToMenu loads the menu background world and shows the main menu
// (game-over "Return to menu" and the pause menu's "Main Menu").
func (a *App) returnToMenu() {
	if a.cfg.MenuBackground == nil {
		return
	}
	s, td := a.cfg.MenuBackground()
	a.loadGame(s, td)
	a.menu.screen = mmMain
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
		a.menu.screen = mmSetup
	case maBack:
		a.menu.screen = mmMain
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
		a.menu.screen = mmOff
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
	if a.menu.screen == mmMain {
		for _, b := range []struct {
			l string
			a menuAction
		}{{"Play", maPlay}, {"Settings", maSettings}, {"Quit", maQuit}} {
			a.menuButton(cx-bw/2, y, bw, bh, b.l, b.a)
			y += bh + 14
		}
		return
	}
	st := &a.menu.setup
	lx := cx - 260
	row := func(label string) {
		rl.DrawText(label, lx, y+13, 22, rl.LightGray)
	}
	// Seed: a text field and a Random button.
	row("Seed")
	fr := rl.NewRectangle(float32(cx-60), float32(y), 200, float32(bh))
	rl.DrawRectangleRec(fr, rl.NewColor(10, 14, 26, 230))
	col := rl.NewColor(120, 150, 220, 255)
	if a.menu.seedFocus {
		col = rl.Yellow
	}
	rl.DrawRectangleLinesEx(fr, 1, col)
	rl.DrawText(st.seedText, cx-50, y+13, 22, rl.RayWhite)
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		a.menu.seedFocus = rl.CheckCollisionPointRec(rl.GetMousePosition(), fr)
	}
	if a.menuButton(cx+150, y, 110, bh, "Random", maNone) {
		st.seedText = strconv.FormatUint(rand.Uint64N(1_000_000), 10)
	}
	y += bh + 14
	row("World size")
	if a.menuButton(cx-60, y, 320, bh, SizeNames[st.Size], maNone) {
		st.Size = (st.Size + 1) % len(SizeNames)
	}
	y += bh + 14
	row("Players")
	mode := "You vs AI"
	if st.AIvsAI {
		mode = "AI vs AI (watch)"
	}
	if a.menuButton(cx-60, y, 320, bh, mode, maNone) {
		st.AIvsAI = !st.AIvsAI
	}
	y += bh + 14
	row("Planets")
	if a.menuButton(cx-60, y, 320, bh, fmt.Sprintf("%d", st.Planets), maNone) {
		st.Planets = 3 - st.Planets
	}
	y += bh + 30
	a.menuButton(cx-bw-10, y, bw, bh, "Back", maBack)
	a.menuButton(cx+10, y, bw, bh, "Start", maStart)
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
	m := mainMenu{setup: GameSetup{Seed: 1, Size: 1, Planets: 2, seedText: "1"}}
	if on {
		m.screen = mmMain
		if demo == "setup" || demo == "setup-open" {
			m.screen = mmSetup
		}
	}
	return m
}
