package client

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Pause menu and Settings panel: input, drawing and applying settings to the
// window (U1). The layout and rules are in pausemenu.go.

// pollKeys reads this frame's pressed keys into a.pressed. Screenshot
// captures ignore stray keys.
func (a *App) pollKeys() {
	a.pressed = a.pressed[:0]
	for k := rl.GetKeyPressed(); k != 0; k = rl.GetKeyPressed() {
		if a.cfg.ScreenshotPath == "" {
			a.pressed = append(a.pressed, k)
		}
	}
}

// demoPause opens the pause menu or a Settings tab for a screenshot
// (Config.DemoPause), a few frames in so the tick counter is past 0.
func (a *App) demoPause(frameNo int) {
	if a.cfg.ScreenshotPath == "" || a.cfg.DemoPause == "" || frameNo != 10 {
		return
	}
	a.pause.screen = menuPause
	for i, n := range tabNames {
		if strings.EqualFold(n, a.cfg.DemoPause) {
			a.pause.screen, a.pause.tab = menuSettings, settingsTab(i)
		}
	}
}

// menuKeys handles the keys that work everywhere: a pending rebind capture,
// Esc (ActMenu, resolveEsc) and next planet (ActNextBody, not while paused).
// Consumed keys are removed from a.pressed; handleInput sees the rest.
func (a *App) menuKeys() {
	rest := a.pressed[:0]
	for _, k := range a.pressed {
		if a.pause.capture != ActNone {
			a.captureKey(k)
			continue
		}
		if a.numberKey(k) { // unit groups and camera spots (bookmarks.go)
			continue
		}
		acts := a.keys.ActionsFor(k)
		if a.textFocus() && !a.pause.open() { // letters are text there, whatever they are bound to
			acts = nil
			if k == rl.KeyEscape {
				acts = []Action{ActMenu}
			}
		}
		switch {
		case slices.Contains(acts, ActMenu):
			a.escape()
		case slices.Contains(acts, ActNextBody) && !a.pause.open() && !a.menuOn(): // on the menu Tab moves widget focus
			a.setFocus(nextFocus(a.focus, a.curr))
		case slices.Contains(acts, ActCommander) && !a.pause.open() && !a.menuOn():
			a.resetView()
		default:
			rest = append(rest, k)
		}
	}
	a.pressed = rest
}

// escape applies Esc: the innermost open thing closes first (resolveEsc).
func (a *App) escape() {
	if a.menuOn() && !a.pause.open() {
		a.menuEscape() // MN-1: Esc on a menu screen goes back
		return
	}
	in := &a.input
	switch resolveEsc(escContext{
		capturing:    a.pause.capture != ActNone,
		settingsOpen: a.pause.screen == menuSettings,
		paused:       a.pause.screen == menuPause,
		dialogOpen:   in.del.open(),
		placing:      in.placing != "",
		attackMode:   in.mode() != modeNone || in.line.shown, // any armed order mode (G14), or a line being drawn (G15)
	}) {
	case escCancelCapture:
		a.pause.capture, a.pause.status = ActNone, ""
	case escCloseSettings:
		a.pause.screen, a.pause.slider = menuPause, -1
	case escResume:
		a.pause.screen = menuClosed
	case escCloseDialog:
		in.del.cancel()
	case escCancelPlacing:
		in.placing = ""
	case escCancelAttackMove:
		in.setMode(modeNone)
		if in.line.shown {
			in.dropLine()
		}
	case escOpenPause:
		a.pause.screen, a.pause.status = menuPause, ""
		in.dragging = false
	}
}

// captureKey binds the key the player pressed in Settings > Controls. Esc
// cancels the capture instead of being bound.
func (a *App) captureKey(k int32) {
	act := a.pause.capture
	a.pause.capture = ActNone
	if k == rl.KeyEscape {
		a.pause.status = ""
		return
	}
	keys := a.keys
	if err := keys.Rebind(act, k); err != nil {
		d, _ := defOf(act)
		a.pause.status = fmt.Sprintf("%s: %s not bound (%v)", d.label, keyName(k), err)
		if errors.Is(err, ErrUnknownKey) {
			a.pause.status = fmt.Sprintf("%s: that key can't be bound", d.label)
		}
		return
	}
	a.changeSettings(func(s *Settings) { s.Keys = keys.Export() })
	d, _ := defOf(act)
	a.pause.status = fmt.Sprintf("%s = %s", d.label, keyName(k))
	if c := conflictText(a.keys, act, a.defOrder); c != "" {
		a.pause.status += "  (warning: " + c + ")"
	}
}

// camControls is this frame's camera input; nothing while a menu is open.
func (a *App) camControls(paused bool) camControls {
	if paused {
		return camControls{rotate: 1, zoom: 1, northUp: a.northUp()}
	}
	g := a.settings.General
	down := func(act Action) bool { k := a.keys.Key(act); return k != 0 && rl.IsKeyDown(k) }
	return camControls{
		left: down(ActCamLeft), right: down(ActCamRight), up: down(ActCamUp), down: down(ActCamDown),
		mouse:  true,
		rotate: g.CamRotateSpeed, zoom: g.ZoomSpeed, invertZoom: g.InvertZoom, edgePan: g.EdgePan, northUp: a.northUp(),
	}
}

// changeSettings edits the settings, applies them (bindings, window) and saves.
func (a *App) changeSettings(edit func(*Settings)) {
	old := a.settings
	edit(&a.settings)
	a.settings.normalize()
	if a.settings.Graphics.Quality != old.Graphics.Quality {
		a.trial = speedTrial{} // chosen: no need to try (firstquality.go)
	}
	a.keys = ActionMapFrom(a.settings.Keys)
	a.applyWindow(old.Graphics, a.settings.Graphics)
	if c := a.settings.Gameplay.PlayerColors; c != old.Gameplay.PlayerColors {
		a.setPlayerColors(c)
	}
	if a.cfg.SettingsPath == "" {
		return
	}
	if err := SaveSettings(a.cfg.SettingsPath, a.settings); err != nil {
		a.pause.status = "could not save settings: " + err.Error()
	}
}

// applyWindow applies the graphics settings that changed.
func (a *App) applyWindow(old, cur GraphicsSettings) {
	if cur.FPSCap != old.FPSCap {
		rl.SetTargetFPS(int32(cur.FPSCap))
	}
	if cur.VSync != old.VSync {
		if cur.VSync {
			rl.SetWindowState(rl.FlagVsyncHint)
		} else {
			rl.ClearWindowState(rl.FlagVsyncHint)
		}
	}
	if cur.Fullscreen != old.Fullscreen {
		rl.ToggleBorderlessWindowed()
	}
	if cur.Resolution != old.Resolution || (old.Fullscreen && !cur.Fullscreen) {
		if w, h, ok := resolutionSize(cur.Resolution); ok && !cur.Fullscreen {
			rl.SetWindowSize(w, h)
		}
	}
	if cur.Quality != old.Quality {
		if q, err := ParseQuality(cur.Quality); err == nil {
			a.setQuality(q)
		}
	}
	if cur.MSAA != old.MSAA {
		a.pause.status = "MSAA takes effect after restarting the game"
	}
}

// pauseInput handles the mouse while the pause menu or Settings is open.
func (a *App) pauseInput() {
	mouse := mousePt()
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	left, right := rl.IsMouseButtonPressed(rl.MouseButtonLeft), rl.IsMouseButtonPressed(rl.MouseButtonRight)
	switch a.pause.screen {
	case menuPause:
		if !left {
			return
		}
		items := a.pauseItems()
		i := hitRow(pauseMenuRects(items, sw, sh), mouse)
		if i < 0 || !items[i].enabled {
			return
		}
		switch items[i].id {
		case pauseResume:
			a.pause.screen = menuClosed
		case pauseSettings:
			a.pause.screen, a.pause.status = menuSettings, ""
		case pauseRestart:
			a.restartReq = true // Run restarts after input, then closes the menu
		case pauseQuit:
			a.quit = true
		case pauseAll:
			if a.net != nil {
				a.net.net.Pause(a.net.net.Status().Paused == "")
			}
		case pauseMainMenu:
			a.pause.screen = menuClosed
			a.returnToMenu() // mainmenu.go (G11)
		}
	case menuSettings:
		items := settingItems(a.pause.tab)
		l := layoutSettings(sw, sh, len(items))
		if a.pause.slider >= 0 {
			if a.pause.slider < len(items) && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
				it, r := items[a.pause.slider], l.rows[a.pause.slider]
				f := (mouse.X - r.Min.X) / (r.Max.X - r.Min.X)
				if probe := a.settings; it.setFrac(&probe, f) { // save only when the value moves
					a.changeSettings(func(s *Settings) { it.setFrac(s, f) })
				}
			} else {
				a.pause.slider = -1
			}
		}
		if !left && !right {
			return
		}
		dir := 1
		if right {
			dir = -1
		}
		if t := hitRow(l.tabs, mouse); t >= 0 && left {
			a.pause.tab, a.pause.capture, a.pause.slider, a.pause.status = settingsTab(t), ActNone, -1, ""
			return
		}
		if l.back.contains(mouse) && left {
			a.pause.screen, a.pause.capture, a.pause.slider = menuPause, ActNone, -1
			return
		}
		if l.reset.contains(mouse) && left {
			tab := a.pause.tab
			a.pause.capture = ActNone
			a.changeSettings(func(s *Settings) { resetTab(s, tab) })
			if a.pause.status == "" || tab != tabGraphics {
				a.pause.status = tabNames[tab] + " reset to defaults"
			}
			return
		}
		i := hitRow(l.rows, mouse)
		if i < 0 {
			return
		}
		it := items[i]
		switch it.kind {
		case kindToggle, kindChoice:
			a.changeSettings(func(s *Settings) { it.activate(s, dir) })
		case kindSlider:
			if left {
				a.pause.slider = i
			}
		case kindKey:
			if left {
				d, _ := defOf(it.action)
				a.pause.capture = it.action
				a.pause.status = fmt.Sprintf("press a key for %s (Esc cancels)", d.label)
			}
		}
	}
}

var (
	menuShade    = rl.NewColor(0, 0, 0, 150)
	menuPanel    = rl.NewColor(14, 18, 30, 240)
	menuBorder   = rl.NewColor(90, 120, 170, 255)
	menuDisabled = rl.NewColor(30, 34, 44, 220)
	menuDimText  = rl.NewColor(120, 125, 140, 255)
	menuAccent   = rl.NewColor(120, 200, 255, 255)
)

func drawRect(r screenRect, col rl.Color) {
	rl.DrawRectangle(int32(r.Min.X), int32(r.Min.Y), int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y), col)
}

func drawRectLines(r screenRect, col rl.Color) {
	rl.DrawRectangleLines(int32(r.Min.X), int32(r.Min.Y), int32(r.Max.X-r.Min.X), int32(r.Max.Y-r.Min.Y), col)
}

// drawCentered draws text centered in r.
func drawCentered(r screenRect, text string, size int32, col rl.Color) {
	w := rl.MeasureText(text, size)
	rl.DrawText(text, int32((r.Min.X+r.Max.X)/2)-w/2, int32((r.Min.Y+r.Max.Y)/2)-size/2, size, col)
}

// drawPauseMenu draws the pause menu or Settings panel over everything.
func (a *App) drawPauseMenu() {
	if !a.pause.open() {
		return
	}
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	rl.DrawRectangle(0, 0, int32(sw), int32(sh), menuShade)
	if a.pause.screen == menuSettings {
		a.drawSettings(sw, sh)
		return
	}
	mouse := mousePt()
	items := a.pauseItems()
	rects := pauseMenuRects(items, sw, sh)
	title := screenRect{Min: screenPt{0, rects[0].Min.Y - 90}, Max: screenPt{sw, rects[0].Min.Y - 40}}
	head, line := "PAUSED", fmt.Sprintf("tick %d  -  %s: resume", a.curr.Tick, keyName(a.keys.Key(ActMenu)))
	if a.net != nil {
		head, line = a.net.pauseHead(keyName(a.keys.Key(ActMenu)))
	}
	drawCentered(title, head, 48, rl.RayWhite)
	sub := screenRect{Min: screenPt{0, title.Max.Y}, Max: screenPt{sw, title.Max.Y + 24}}
	drawCentered(sub, line, 16, menuDimText)
	tip := ""
	for i, it := range items {
		r := rects[i]
		bg, fg := panelBG, rl.RayWhite
		switch {
		case !it.enabled:
			bg, fg = menuDisabled, menuDimText
			if r.contains(mouse) {
				tip = it.tip
			}
		case r.contains(mouse):
			bg = panelHover
		}
		drawRect(r, bg)
		drawRectLines(r, menuBorder)
		drawCentered(r, it.label, 20, fg)
	}
	if tip != "" {
		w := rl.MeasureText(tip, 16)
		x, y := int32(mouse.X)+16, int32(mouse.Y)+12
		rl.DrawRectangle(x-6, y-4, w+12, 24, menuPanel)
		rl.DrawRectangleLines(x-6, y-4, w+12, 24, menuBorder)
		rl.DrawText(tip, x, y, 16, rl.RayWhite)
	}
}

// drawSettings draws the tabbed Settings panel.
func (a *App) drawSettings(sw, sh float64) {
	mouse := mousePt()
	items := settingItems(a.pause.tab)
	l := layoutSettings(sw, sh, len(items))
	drawRect(l.panel, menuPanel)
	drawRectLines(l.panel, menuBorder)
	rl.DrawText("SETTINGS", int32(l.panel.Min.X)+setPad, int32(l.panel.Min.Y)+16, 28, rl.RayWhite)

	for i, r := range l.tabs {
		bg := panelBG
		switch {
		case settingsTab(i) == a.pause.tab:
			bg = panelActive
		case r.contains(mouse):
			bg = panelHover
		}
		drawRect(r, bg)
		drawCentered(r, tabNames[i], 18, rl.RayWhite)
	}

	labelX := int32(l.panel.Min.X) + setPad
	for i, it := range items {
		r := l.rows[i]
		y := int32((r.Min.Y+r.Max.Y)/2) - 18 // the texts start 9 below
		rl.DrawText(it.label, labelX, y+9, 18, rl.RayWhite)
		value := it.value(&a.settings, a.keys)
		switch it.kind {
		case kindSlider:
			track := screenRect{Min: screenPt{r.Min.X, r.Min.Y + 15}, Max: screenPt{r.Max.X, r.Min.Y + 21}}
			drawRect(track, panelBG)
			fill := track
			fill.Max.X = track.Min.X + (track.Max.X-track.Min.X)*it.frac(&a.settings)
			drawRect(fill, menuAccent)
			kx := int32(fill.Max.X)
			rl.DrawRectangle(kx-4, int32(r.Min.Y)+8, 8, 20, rl.RayWhite)
			rl.DrawText(value, int32(r.Max.X)+12, y+9, 18, rl.RayWhite)
		case kindInfo:
			rl.DrawText(value, int32(r.Min.X)+8, y+9, 18, menuDimText)
		default:
			bg := panelBG
			if r.contains(mouse) {
				bg = panelHover
			}
			if it.kind == kindKey && a.pause.capture == it.action {
				bg, value = panelActive, "press a key..."
			}
			drawRect(r, bg)
			drawRectLines(r, menuBorder)
			drawCentered(r, value, 18, rl.RayWhite)
		}
		noteX := int32(r.Max.X) + 12
		if it.kind == kindSlider {
			noteX += 70
		}
		note, noteCol := it.note, menuDimText
		if it.kind == kindKey {
			if c := conflictText(a.keys, it.action, a.defOrder); c != "" {
				note, noteCol = c, warnCol
			}
		}
		if note != "" {
			rl.DrawText(fitText(note, 16, int32(l.panel.Max.X)-noteX-setPad), noteX, y+10, 16, noteCol)
		}
	}

	footY := int32(l.back.Min.Y) - settingsFootH + 6
	foot := ""
	switch a.pause.tab {
	case tabControls:
		foot = "Click a key to rebind it. Build and factory letters come from each unit's hotkey."
	case tabGeneral:
		foot = "Letter keys never move the camera: they are reserved for hotkeys."
	}
	if a.pause.status != "" {
		foot = a.pause.status
	}
	rl.DrawText(fitText(foot, 16, setPanelW-2*setPad), labelX, footY, 16, menuAccent)

	for _, b := range []struct {
		r     screenRect
		label string
	}{{l.back, "Back"}, {l.reset, resetLabel(a.pause.tab)}} {
		bg := panelBG
		if b.r.contains(mouse) {
			bg = panelHover
		}
		drawRect(b.r, bg)
		drawRectLines(b.r, menuBorder)
		drawCentered(b.r, b.label, 18, rl.RayWhite)
	}
}
