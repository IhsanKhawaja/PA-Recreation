package client

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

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
			a.openSettings()
			a.pause.tab = settingsTab(i)
		}
	}
}

// menuKeys handles the keys that work everywhere: a pending rebind capture,
// Esc (ActMenu, resolveEsc) and next kind or planet (ActNextBody, not while paused).
// Consumed keys are removed from a.pressed; handleInput sees the rest.
func (a *App) menuKeys() {
	in := &a.input
	rest := a.pressed[:0]
	for _, k := range a.pressed {
		if a.pause.capture != ActNone {
			a.captureKey(k)
			continue
		}
		if a.pause.asking() && (k == rl.KeyEnter || k == rl.KeyKpEnter) {
			a.answerAsk(askApply)
			continue
		}
		if a.chatKey(k) {
			continue
		}
		if a.graphsKey(k) { // graphs.go
			continue
		}
		if a.numberKey(k) || a.armyKey(k) { // unit groups and camera spots (bookmarks.go), selecting by type (armykeys.go)
			continue
		}
		acts := a.keys.ActionsFor(k)
		if a.textFocus() && !a.pause.open() { // letters are text there, whatever they are bound to
			acts = nil
			if k == rl.KeyEscape {
				acts = []Action{ActMenu}
			}
		}
		if a.tempoKey(k, acts) { // tempo.go
			continue
		}
		switch {
		case slices.Contains(acts, ActMenu):
			a.escape()
		case slices.Contains(acts, ActNextBody) && !a.pause.open() && !a.menuOn(): // on the menu Tab moves widget focus
			if !ctrlDown() && a.nextKind(shiftDown()) {
				break
			}
			a.stopCamera()
			a.setFocus(nextFocus(a.focus, a.curr))
		case slices.Contains(acts, ActIdleBuilders) && a.sys.on && !a.pause.open() && !a.menuOn() && !spectating(a.curr, localPlayer):
			a.pick(pickIdleBuilders, false)
		case slices.Contains(acts, ActCommander) && !a.pause.open() && !a.menuOn():
			a.resetView()
			a.lessonDid(didHome)
		case slices.Equal(acts, []Action{ActLastAlert}) && !a.pause.open() && !a.menuOn() && !in.del.open(): // whatever else a player has put on the key comes first
			a.lastAlert()
		case slices.Equal(acts, []Action{ActNorth}) && !a.pause.open() && !a.menuOn():
			a.turnNorth()
		case slices.Equal(acts, []Action{ActFollow}) && !a.pause.open() && !a.menuOn() && !in.del.open():
			a.followKey()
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
	if a.graphsUp() {
		a.graphsOn = false
		return
	}
	if a.ping.armed && !a.pause.open() {
		a.ping.armed = false
		return
	}
	if a.ram.on && !a.pause.open() {
		a.ram.on = false
		return
	}
	in := &a.input
	switch resolveEsc(escContext{
		capturing:    a.pause.capture != ActNone,
		asking:       a.pause.asking(),
		settingsOpen: a.pause.screen == menuSettings,
		paused:       a.pause.screen == menuPause,
		dialogOpen:   in.del.open(),
		placing:      in.placing != "",
		buildDrag:    in.build.on,
		attackMode:   in.mode() != modeNone || in.line.shown, // any armed order mode (G14), or a line being drawn (G15)
		selected:     len(in.sel) > 0 && !a.sys.on,           // the system view doesn't show it
	}) {
	case escCancelCapture:
		a.pause.capture, a.pause.status = ActNone, ""
	case escCloseSettings:
		a.closeSettings()
	case escKeepEditing:
		a.answerAsk(askStay)
	case escResume:
		a.pause.screen = menuClosed
	case escCloseDialog:
		in.del.cancel()
	case escCancelBuildDrag:
		in.dropBuildDrag()
	case escCancelPlacing:
		in.placing = ""
	case escCancelAttackMove:
		in.setMode(modeNone)
		if in.line.shown {
			in.dropLine()
		}
	case escDeselect:
		in.sel, in.dragging = nil, false
	case escOpenPause:
		a.pause.screen, a.pause.status, a.pause.saved = menuPause, "", ""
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
	keys := a.pause.draft.keys
	if err := keys.Rebind(act, k); err != nil {
		d, _ := defOf(act)
		a.pause.status = fmt.Sprintf("%s: %s not bound (%v)", d.label, keyName(k), err)
		if errors.Is(err, ErrUnknownKey) {
			a.pause.status = fmt.Sprintf("%s: that key can't be bound", d.label)
		}
		return
	}
	a.editSettings(func(s *Settings) { s.Keys = keys.Export() })
	d, _ := defOf(act)
	a.pause.status = fmt.Sprintf("%s = %s", d.label, keyName(k))
	if c := conflictText(a.pause.draft.keys, act, a.defOrder); c != "" {
		a.pause.status += "  (warning: " + c + ")"
	}
}

// camControls is this frame's camera input; nothing while a menu is open.
func (a *App) camControls(paused bool) camControls {
	if paused {
		return camControls{drag: 1, rotate: 1, zoom: 1, friction: a.settings.General.CamFriction}
	}
	g := a.settings.General
	down := func(act Action) bool { k := a.keys.Key(act); return k != 0 && rl.IsKeyDown(k) }
	return camControls{
		left: down(ActCamLeft) || camHand.left, right: down(ActCamRight) || camHand.right, up: down(ActCamUp) || camHand.up, down: down(ActCamDown) || camHand.down,
		mouse:  !a.mini.over && !a.mini.held, // the map has its own use for the wheel
		drag:   g.CamDragSpeed,
		rotate: g.CamRotateSpeed, zoom: g.ZoomSpeed, invertZoom: g.InvertZoom, edgePan: g.EdgePan,
		friction: g.CamFriction, turn: ctrlDown(), roll: eitherDown(rl.KeyLeftAlt, rl.KeyRightAlt),
	}
}

// changeSettings edits the settings, applies them (bindings, window) and saves. The panel's
// own changes come here through applyDraft (settingsdraft.go).
func (a *App) changeSettings(edit func(*Settings)) {
	old := a.settings
	edit(&a.settings)
	a.settings.normalize()
	if a.settings.Graphics.Quality != old.Graphics.Quality {
		a.trial = speedTrial{} // chosen: no need to try (firstquality.go)
	}
	a.keys = ActionMapFrom(a.settings.Keys)
	if c := a.settings.Gameplay.PlayerColors; c != old.Gameplay.PlayerColors {
		a.setPlayerColors(c)
	}
	a.applyWindow(old.Graphics, a.settings.Graphics)
	a.applyEffects()
	if a.pause.screen == menuSettings {
		a.pause.draft.follow(&old, &a.settings)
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
	setWindowMode(old.WindowMode, cur.WindowMode) // windowmode.go
	if cur.Resolution != old.Resolution || cur.WindowMode != old.WindowMode {
		if w, h, ok := resolutionSize(cur.Resolution); ok && cur.WindowMode == windowed {
			rl.SetWindowSize(w, h)
		}
	}
	if cur.Quality != old.Quality {
		if q, err := ParseQuality(cur.Quality); err == nil {
			a.setQuality(q)
		}
	}
	if cur.MSAA != old.MSAA {
		a.pause.status = "Restart the game to apply MSAA"
	}
}

// slideTo moves the slider of item it, whose row is r, to the cursor at x.
func (a *App) slideTo(it settingItem, r screenRect, x float64) {
	f := (x - r.Min.X) / (r.Max.X - r.Min.X)
	if probe := a.pause.draft.s; it.setFrac(&probe, f) { // only when the value moves
		a.editSettings(func(s *Settings) { it.setFrac(s, f) })
	}
}

// pauseInput handles the mouse while the pause menu or Settings is open.
func (a *App) pauseInput() {
	mouse := mousePt()
	sw, sh := winW(), winH()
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
			a.openSettings()
		case pauseRestart:
			a.restartReq = true // Run restarts after input, then closes the menu
		case pauseQuit:
			a.quit = true
		case pauseAll:
			if a.net != nil {
				a.net.net.Pause(a.net.net.Status().Paused == "")
			}
		case pauseSave:
			a.pause.saved = "Saved"
			if a.saveMatch() != nil {
				a.pause.saved = "The match couldn't be saved"
			}
		case pauseLoad:
			a.pause.screen = menuClosed
			a.returnToMenu() // the match is kept (keepMatch)
			a.openSaves()
		case pauseMainMenu:
			a.pause.screen = menuClosed
			a.returnToMenu() // mainmenu.go (G11)
		}
	case menuSettings:
		if a.pause.asking() {
			_, answers := layoutAsk(sw, sh)
			if i := hitRow(answers[:], mouse); i >= 0 && left {
				a.answerAsk(askChoice(i))
			}
			return
		}
		items := settingItems(a.pause.tab, a.draftQuality())
		l := layoutSettings(sw, sh, len(items))
		if a.pause.slider >= 0 {
			if a.pause.slider < len(items) && rl.IsMouseButtonDown(rl.MouseButtonLeft) {
				a.slideTo(items[a.pause.slider], l.rows[a.pause.slider], mouse.X)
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
			a.closeSettings()
			return
		}
		if l.apply.contains(mouse) && left {
			a.pause.capture = ActNone
			a.applyDraft()
			return
		}
		if l.reset.contains(mouse) && left {
			tab := a.pause.tab
			a.pause.capture, a.pause.status = ActNone, ""
			a.editSettings(func(s *Settings) { resetTab(s, tab) })
			return
		}
		i := hitRow(l.rows, mouse)
		if i < 0 {
			return
		}
		it := items[i]
		switch it.kind {
		case kindToggle, kindChoice:
			a.pause.status = ""
			a.editSettings(func(s *Settings) { it.activate(s, dir) })
		case kindSlider:
			if left { // at once, not in the next frame: by then a short click is over
				a.pause.slider, a.pause.status = i, ""
				a.slideTo(it, l.rows[i], mouse.X)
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

var menuShade = rl.NewColor(0, 0, 0, 150)

// drawCentered draws text centered in r.
func drawCentered(r screenRect, f face, text string, size int32, col rl.Color) {
	textMid(f, text, int32((r.Min.X+r.Max.X)/2), int32((r.Min.Y+r.Max.Y)/2)-size*47/100, size, col)
}

// drawPauseMenu draws the pause menu or Settings panel over everything.
func (a *App) drawPauseMenu() {
	if !a.pause.open() {
		return
	}
	defer a.settingsTime(time.Now())
	sw, sh := winW(), winH()
	fillBox(0, 0, int32(sw)+1, int32(sh)+1, menuShade)
	touched.on = false // what lies under the menu can't be used
	if a.pause.screen == menuSettings {
		a.drawSettings(sw, sh)
		if a.pause.asking() {
			a.drawAsk(sw, sh)
		}
		return
	}
	defer warmSettings()
	mouse := mousePt()
	items := a.pauseItems()
	rects := pauseMenuRects(items, sw, sh)
	title := screenRect{Min: screenPt{0, rects[0].Min.Y - 90}, Max: screenPt{sw, rects[0].Min.Y - 40}}
	played := int(a.curr.Tick) / max(a.cfg.TickRate, 1)
	head, line := "PAUSED", fmt.Sprintf("%d:%02d", played/60, played%60)
	if a.net != nil {
		head, line = a.net.pauseHead()
	}
	last := rects[len(rects)-1]
	back := screenRect{Min: screenPt{rects[0].Min.X - 90, title.Min.Y - 34}, Max: screenPt{last.Max.X + 90, last.Max.Y + 48}}
	if w := float64(measureText(line, 17)) + 80; w > back.Max.X-back.Min.X {
		back.Min.X, back.Max.X = math.Round(sw/2-w/2), math.Round(sw/2+w/2)
	}
	visorPane(back, rl.White)
	drawCentered(title, faceBold, head, 48, rl.White)
	sub := screenRect{Min: screenPt{0, title.Max.Y}, Max: screenPt{sw, title.Max.Y + 24}}
	if a.pause.saved != "" {
		drawCentered(sub, faceBody, a.pause.saved, 17, visorWarm)
	} else {
		drawCentered(sub, faceBody, line, 17, visorDim)
	}
	tip := ""
	for i, it := range items {
		r := rects[i]
		hot := r.contains(mouse)
		if !it.enabled && hot {
			tip = it.tip
		}
		uiButton(r, it.label, 21, keyState{hot: hot, off: !it.enabled})
	}
	if tip != "" {
		w := measureText(tip, 16)
		x, y := int32(mouse.X)+20, int32(mouse.Y)+14
		visorPane(boxAt(float64(x-12), float64(y-8), float64(w+24), 32), rl.White)
		drawText(tip, x, y, 16, visorText)
	}
}

// drawSettings draws the tabbed Settings panel.
func (a *App) drawSettings(sw, sh float64) {
	mouse := mousePt()
	d, q := &a.pause.draft, a.draftQuality()
	items := settingItems(a.pause.tab, q)
	l := layoutSettings(sw, sh, len(items))
	uiPanel(l.panel)
	accent := visorWarm
	if inMenus {
		accent = lightCol
		faceText(faceWide, "Settings", int32(l.panel.Min.X)+setPad+4, int32(l.panel.Min.Y)+16, 24, lightCol)
	} else {
		faceText(faceBold, "SETTINGS", int32(l.panel.Min.X)+setPad+4, int32(l.panel.Min.Y)+15, 28, rl.White)
	}

	for i, r := range l.tabs {
		uiButton(r, tabNames[i], 18, keyState{hot: r.contains(mouse), on: settingsTab(i) == a.pause.tab})
		if d.tabs[i] {
			fillCircle(rl.NewVector2(float32(r.Max.X)-8, float32(r.Min.Y)+8), 3.5, visorWarm)
		}
	}

	labelX := int32(l.panel.Min.X) + setPad + 4
	small, foot := rowText(l), ""
	for i, it := range items {
		r := l.rows[i]
		mid := int32((r.Min.Y + r.Max.Y) / 2)
		line := func(s string, x, size int32, col rl.Color) { drawText(s, x, mid-size*47/100, size, col) }
		value, label := it.value(&d.s, d.keys), uiText(false)
		if value != it.value(&a.settings, a.keys) { // waits to be applied
			label = visorWarm
		}
		line(it.label, labelX, small, label)
		switch it.kind {
		case kindSlider:
			if r.contains(mouse) {
				touch(r)
			}
			uiTrack(r.Min.X, float64(mid), r.Max.X-r.Min.X, it.frac(&d.s), false)
			line(value, int32(r.Max.X)+18, small, uiText(false))
		case kindInfo:
			line(value, int32(r.Min.X)+8, small, uiText(true))
		default:
			st := keyState{hot: r.contains(mouse)}
			if it.kind == kindKey && a.pause.capture == it.action {
				st.on, value = true, "press a key..."
			}
			uiButton(r, value, small, st)
		}
		noteX := int32(r.Max.X) + 16
		if it.kind == kindSlider {
			noteX += 74
		}
		if (screenRect{Min: screenPt{l.panel.Min.X, r.Min.Y}, Max: screenPt{l.panel.Max.X, r.Max.Y}}).contains(mouse) {
			if foot = it.note; it.noteOf != nil {
				foot = it.noteOf(&d.s)
			}
		}
		if it.kind == kindKey {
			if c := conflictText(d.keys, it.action, a.defOrder); c != "" {
				line(fitText(c, min(16, small), int32(l.panel.Max.X)-noteX-setPad), noteX, min(16, small), visorWarn)
			}
		}
	}

	footY := int32(l.back.Min.Y) - settingsFootH + 6
	if a.pause.status != "" {
		foot = a.pause.status
	}
	drawText(fitText(foot, 16, setPanelW-2*setPad), labelX, footY, 16, accent)
	uiButton(l.back, "Back", 18, keyState{hot: l.back.contains(mouse)})
	uiButton(l.apply, "Apply changes", 18, keyState{hot: l.apply.contains(mouse), on: d.changed, off: !d.changed})
	uiButton(l.reset, resetLabel(a.pause.tab), 18, keyState{hot: l.reset.contains(mouse)})
}
