package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Pause menu and Settings panel logic (U1). Pure: no raylib calls.
// pausemenudraw.go reads the mouse and keyboard, draws, and applies changes.
//
// Pausing is a client-side choice not to call Sim.Step (single player): the
// sim has no pause state, and the tick counter simply stops.

// ---------------------------------------------------------------- Esc priority

// escContext is what is open when Esc is pressed.
type escContext struct {
	capturing    bool // Settings > Controls is waiting for a key
	asking       bool // Settings asks what to do with changes not applied
	settingsOpen bool // the Settings panel replaces the pause menu
	paused       bool // the pause menu is open
	dialogOpen   bool // a confirmation dialog (G9 delete structures)
	submenuOpen  bool // a closable submenu (none since U2; kept for later)
	placing      bool // a structure ghost follows the cursor
	buildDrag    bool // ... and the button is held to turn it or to draw a line
	attackMode   bool // the next right-click is an attack-move
	selected     bool // something is selected
}

// escResult is what Esc does.
type escResult uint8

const (
	escOpenPause escResult = iota
	escCancelCapture
	escKeepEditing
	escCloseSettings // back to the pause menu
	escResume        // close the pause menu, the sim continues
	escCloseDialog
	escCloseSubmenu
	escCancelBuildDrag // the structure stays picked
	escCancelPlacing
	escCancelAttackMove
	escDeselect
)

// resolveEsc picks what Esc closes: the innermost open thing first, and the
// pause menu only when nothing else is open. Esc never quits the game.
func resolveEsc(c escContext) escResult {
	switch {
	case c.capturing:
		return escCancelCapture
	case c.asking:
		return escKeepEditing
	case c.settingsOpen:
		return escCloseSettings
	case c.paused:
		return escResume
	case c.dialogOpen:
		return escCloseDialog
	case c.buildDrag:
		return escCancelBuildDrag
	case c.placing:
		return escCancelPlacing
	case c.submenuOpen:
		return escCloseSubmenu
	case c.attackMode:
		return escCancelAttackMove
	case c.selected:
		return escDeselect
	}
	return escOpenPause
}

// ---------------------------------------------------------------- pause menu

// menuScreen is which overlay is shown.
type menuScreen uint8

const (
	menuClosed menuScreen = iota
	menuPause
	menuSettings
)

// pauseState is the pause menu and Settings panel UI state.
type pauseState struct {
	screen  menuScreen
	tab     settingsTab
	capture Action // Controls: waiting for a key for this action (ActNone = no)
	slider  int    // row index of the slider being dragged, -1 = none
	saved   string // what came of Save Game
	status  string // last message (saved, refused rebind, restart needed)
	draft   settingsDraft
}

func (p *pauseState) open() bool { return p.screen != menuClosed }

// asking: Settings is about to close with changes that aren't applied.
func (p *pauseState) asking() bool { return p.screen == menuSettings && p.draft.asking }

type pauseItemID uint8

const (
	pauseResume pauseItemID = iota
	pauseSettings
	pauseRestart
	pauseQuit
	pauseSave
	pauseLoad
	pauseMainMenu
	pauseAll // online: the match stands still for everybody, or goes on
)

// pauseItem is one pause menu button.
type pauseItem struct {
	id      pauseItemID
	label   string
	enabled bool
	tip     string // tooltip for disabled items
}

// pauseItems lists the pause menu buttons. Restart is disabled when the game
// was started without a restart hook, Save Game in a match that isn't noted.
func pauseItems(canRestart, canSave, canLoad bool) []pauseItem {
	restartTip := ""
	if !canRestart {
		restartTip = "not available in this game"
	}
	return []pauseItem{
		{pauseResume, "Resume", true, ""},
		{pauseSettings, "Settings", true, ""},
		{pauseRestart, "Restart Match", canRestart, restartTip},
		{pauseQuit, "Quit to Desktop", true, ""},
		{pauseSave, "Save Game", canSave, "not available in this game"},
		{pauseLoad, "Load Game", canLoad, "not available in this game"},
		{pauseMainMenu, "Main Menu", true, ""},
	}
}

// onlinePauseItems are the buttons in a match with other people, which goes on
// behind the menu unless somebody pauses it.
func onlinePauseItems(paused, over bool) []pauseItem {
	hold := "Pause Match"
	if paused {
		hold = "Go On"
	}
	return []pauseItem{
		{pauseResume, "Back to the Match", true, ""},
		{pauseSettings, "Settings", true, ""},
		{pauseAll, hold, !over, "the match is over"},
		{pauseMainMenu, "Leave Match", true, ""},
		{pauseQuit, "Quit to Desktop", true, ""},
	}
}

// Pause menu geometry, in pixels.
const (
	pauseBtnW   = 280
	pauseBtnH   = 40
	pauseBtnGap = 8
	pauseSepGap = 22 // extra gap before the disabled "coming soon" group
)

// pauseMenuRects lays out the items as a centered column on a sw x sh screen.
// The disabled placeholders (from pauseSave on) sit a little apart.
func pauseMenuRects(items []pauseItem, sw, sh float64) []screenRect {
	total := float64(len(items))*pauseBtnH + float64(len(items)-1)*pauseBtnGap + pauseSepGap
	x, y := sw/2-pauseBtnW/2, sh/2-total/2+20
	out := make([]screenRect, len(items))
	for i, it := range items {
		if it.id == pauseSave {
			y += pauseSepGap
		}
		out[i] = screenRect{Min: screenPt{x, y}, Max: screenPt{x + pauseBtnW, y + pauseBtnH}}
		y += pauseBtnH + pauseBtnGap
	}
	return out
}

// ---------------------------------------------------------------- settings tabs

type settingsTab uint8

const (
	tabGeneral settingsTab = iota
	tabGraphics
	tabAnimation
	tabEffects
	tabAudio
	tabControls
	tabGameplay
	numTabs
)

var tabNames = [numTabs]string{"General", "Graphics", "Animation", "Effects", "Audio", "Controls", "Gameplay"}

type settingKind uint8

const (
	kindToggle settingKind = iota
	kindChoice
	kindSlider
	kindKey
	kindInfo // nothing to press: keys that can't be rebound
)

// settingItem is one row of a Settings tab. Which fields are used depends on kind.
type settingItem struct {
	label  string
	kind   settingKind
	note   string                 // what it does, shown while the mouse is on the row
	noteOf func(*Settings) string // or one that depends

	flag func(*Settings) *bool // kindToggle

	choices []string                 // kindChoice: labels
	get     func(*Settings) int      // kindChoice: current index (-1 if none matches)
	set     func(*Settings, int)     // kindChoice: select index
	val     func(*Settings) *float64 // kindSlider
	lo, hi  float64                  // kindSlider range
	format  func(float64) string     // kindSlider value text

	action Action // kindKey
	text   string // kindInfo
}

// choiceOf builds a kindChoice item over a string field.
func choiceOf(label, note string, labels, values []string, field func(*Settings) *string) settingItem {
	return settingItem{
		label: label, kind: kindChoice, note: note, choices: labels,
		get: func(s *Settings) int { return slices.Index(values, *field(s)) },
		set: func(s *Settings, i int) { *field(s) = values[i] },
	}
}

func multiplier(v float64) string { return fmt.Sprintf("%.2fx", v) }
func percent(v float64) string    { return fmt.Sprintf("%d%%", int(v*100+0.5)) }

// settingItems lists the rows of a tab for a game drawn in quality q.
func settingItems(tab settingsTab, q Quality) []settingItem {
	switch tab {
	case tabGeneral:
		return []settingItem{
			{label: "Mouse pan speed", kind: kindSlider, note: "Dragging with the middle button", val: func(s *Settings) *float64 { return &s.General.CamDragSpeed },
				lo: speedRange[0], hi: speedRange[1], format: multiplier},
			{label: "Key pan speed", kind: kindSlider, note: "Arrow keys and screen edges", val: func(s *Settings) *float64 { return &s.General.CamRotateSpeed },
				lo: speedRange[0], hi: speedRange[1], format: multiplier},
			{label: "Zoom speed", kind: kindSlider, val: func(s *Settings) *float64 { return &s.General.ZoomSpeed },
				lo: speedRange[0], hi: speedRange[1], format: multiplier},
			{label: "Invert zoom", kind: kindToggle, flag: func(s *Settings) *bool { return &s.General.InvertZoom }},
			{label: "Edge panning", kind: kindToggle, flag: func(s *Settings) *bool { return &s.General.EdgePan }},
			{label: "Camera friction", kind: kindSlider, note: "Low: the planet spins on", val: func(s *Settings) *float64 { return &s.General.CamFriction },
				lo: frictionRange[0], hi: frictionRange[1], format: func(v float64) string { return fmt.Sprintf("%.0f", v) }},
			{label: "UI scale", kind: kindSlider, val: func(s *Settings) *float64 { return &s.General.UIScale },
				lo: uiScaleRange[0], hi: uiScaleRange[1], format: multiplier},
		}
	case tabGraphics:
		fps := make([]string, len(fpsCaps))
		for i, f := range fpsCaps {
			fps[i] = fmt.Sprint(f)
			if f == 0 {
				fps[i] = "unlimited"
			}
		}
		return append([]settingItem{
			choiceOf("Window mode", windowModeNote(), windowModeNames[:len(windowModes)], windowModes, func(s *Settings) *string { return &s.Graphics.WindowMode }),
			choiceOf("Resolution", "In a window", resolutions, resolutions, func(s *Settings) *string { return &s.Graphics.Resolution }),
			{label: "VSync", kind: kindToggle, flag: func(s *Settings) *bool { return &s.Graphics.VSync }},
			{label: "FPS cap", kind: kindChoice, choices: fps,
				get: func(s *Settings) int { return slices.Index(fpsCaps, s.Graphics.FPSCap) },
				set: func(s *Settings, i int) { s.Graphics.FPSCap = fpsCaps[i] }},
			presetItem("Quality"),
			{label: "MSAA 4x", kind: kindToggle, note: "Needs a restart", flag: func(s *Settings) *bool { return &s.Graphics.MSAA }},
		}, effectItems(tabGraphics, q)...)
	case tabAnimation, tabEffects:
		return append([]settingItem{presetItem("Preset")}, effectItems(tab, q)...)
	case tabAudio:
		vol := func(label string, f func(*Settings) *float64) settingItem {
			return settingItem{label: label, kind: kindSlider, val: f, lo: 0, hi: 1, format: percent}
		}
		return []settingItem{
			vol("Master volume", func(s *Settings) *float64 { return &s.Audio.Master }),
			vol("Music volume", func(s *Settings) *float64 { return &s.Audio.Music }),
			vol("Effects volume", func(s *Settings) *float64 { return &s.Audio.Effects }),
			vol("Warning sounds", func(s *Settings) *float64 { return &s.Audio.Alerts }),
		}
	case tabControls:
		out := make([]settingItem, len(actionDefs))
		for i, d := range actionDefs {
			out[i] = settingItem{label: d.label, kind: kindKey, action: d.act}
			if d.act == ActHoldMatch {
				out[i].note = "Also the Pause key"
			}
			if d.act == ActNorth {
				out[i].note = "Also a click on the compass"
			}
		}
		return append(out,
			settingItem{label: "Select army / idle factories", kind: kindInfo, text: "F2  /  Shift + F2"},
			settingItem{label: "Save / select a group", kind: kindInfo, text: controlName() + " + 1 to 0  /  1 to 0", note: "Twice: go there.  Ctrl + Shift: add to it"},
			settingItem{label: "Save / go to a camera spot", kind: kindInfo, text: "Shift + 1 to 0  /  " + altName() + " + 1 to 0"},
		)
	case tabGameplay:
		return []settingItem{
			choiceOf("Show unit icons", "", []string{"Always", "By distance", "Never"},
				unitIconModes, func(s *Settings) *string { return &s.Gameplay.UnitIcons }),
			{label: "Icon distance", kind: kindSlider, note: "From how far away units have icons", val: func(s *Settings) *float64 { return &s.Gameplay.IconDistance },
				lo: iconDistRange[0], hi: iconDistRange[1], format: multiplier},
			{label: "Icon size", kind: kindSlider, val: func(s *Settings) *float64 { return &s.Gameplay.IconSize },
				lo: iconSizeRange[0], hi: iconSizeRange[1], format: multiplier},
			choiceOf("Metal marks", "On free metal, from far away", []string{"Always", "With a builder selected", "Never"},
				showModes, func(s *Settings) *string { return &s.Gameplay.MetalMarks }),
			choiceOf("Build previews", "What builders have yet to build", []string{"All builders", "Selected only", "Never"},
				showModes, func(s *Settings) *string { return &s.Gameplay.BuildPreviews }),
			choiceOf("Health bars", "", []string{"Always", "Damaged only", "Selected only"},
				healthBarModes, func(s *Settings) *string { return &s.Gameplay.HealthBars }),
			choiceOf("Order lines", "", []string{"On", "Selected only", "Off"},
				orderLineModes, func(s *Settings) *string { return &s.Gameplay.OrderLines }),
			choiceOf("Player colors", "Player 3 is white, not green", []string{"Standard", "Red-green clear"},
				playerColorSets, func(s *Settings) *string { return &s.Gameplay.PlayerColors }),
		}
	}
	return nil
}

// activate applies a click on a toggle or choice row: dir +1 = next choice
// (left click), -1 = previous (right click). It reports whether s changed.
func (it settingItem) activate(s *Settings, dir int) bool {
	switch it.kind {
	case kindToggle:
		p := it.flag(s)
		*p = !*p
		return true
	case kindChoice:
		n := len(it.choices)
		i := it.get(s)
		if i < 0 {
			i = 0
		} else {
			i = ((i+dir)%n + n) % n
		}
		it.set(s, i)
		return true
	}
	return false
}

// setFrac sets a slider row from a 0..1 position along its track, snapped
// to 1/20 steps of the range. It reports whether s changed.
func (it settingItem) setFrac(s *Settings, f float64) bool {
	if it.kind != kindSlider {
		return false
	}
	f = mathx.Clamp(f, 0, 1)
	steps := 20.0
	f = float64(int(f*steps+0.5)) / steps
	v := it.lo + (it.hi-it.lo)*f
	p := it.val(s)
	if *p == v {
		return false
	}
	*p = v
	return true
}

// frac is a slider row's position along its track, 0..1.
func (it settingItem) frac(s *Settings) float64 {
	if it.kind != kindSlider || it.hi <= it.lo {
		return 0
	}
	return mathx.Clamp((*it.val(s)-it.lo)/(it.hi-it.lo), 0, 1)
}

// value is the row's value text.
func (it settingItem) value(s *Settings, keys ActionMap) string {
	switch it.kind {
	case kindToggle:
		if *it.flag(s) {
			return "On"
		}
		return "Off"
	case kindChoice:
		if i := it.get(s); i >= 0 {
			return it.choices[i]
		}
		return "?"
	case kindSlider:
		return it.format(*it.val(s))
	case kindKey:
		return keyName(keys.Key(it.action))
	case kindInfo:
		return it.text
	}
	return ""
}

// conflictText is the warning for a key row that shares its key with other
// actions, or its letter with something a menu builds (the menu's comes first,
// except before the pause menu's) ("" if none).
func conflictText(keys ActionMap, a Action, catalog []protocol.DefInfo) string {
	var names []string
	for _, o := range keys.ConflictsWith(a) {
		d, _ := defOf(o)
		names = append(names, d.label)
	}
	if k := keys.Key(a); isLetter(k) && a != ActConfirm && a != ActHold && a != ActPing { // which only act where no menu has the letter
		letter := keyRune(k)
		for _, d := range catalog {
			if a == ActRepeat && !factoryBuilds(d.ID, catalog) || a == ActReclaim && !builderBuilds(d.ID, catalog) { // they only act on factories and on builders
				continue
			}
			if d.Hotkey != "" && []rune(d.Hotkey)[0] == letter && (a != ActSpecial || d.Hotkey != specialLetter && besideSpecial(d.ID, catalog)) {
				names = append(names, "building "+d.Name)
				break // one is enough to see why
			}
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "conflicts with " + strings.Join(names, ", ")
}

// factoryBuilds reports whether a structure builds id, builderBuilds whether a unit does.
func factoryBuilds(id protocol.DefID, catalog []protocol.DefInfo) bool {
	return builtBy(protocol.DefStructure, id, catalog)
}

func builderBuilds(id protocol.DefID, catalog []protocol.DefInfo) bool {
	return builtBy(protocol.DefUnit, id, catalog)
}

func builtBy(kind protocol.DefKind, id protocol.DefID, catalog []protocol.DefInfo) bool {
	return slices.ContainsFunc(catalog, func(d protocol.DefInfo) bool { return d.Kind == kind && slices.Contains(d.Builds, id) })
}

// besideSpecial reports whether something with a special weapon builds id. What
// only others build may have the special weapon's key, and beside one builderMenu
// leaves that key out.
func besideSpecial(id protocol.DefID, catalog []protocol.DefInfo) bool {
	return slices.ContainsFunc(catalog, func(d protocol.DefInfo) bool {
		return d.SpecialRange > 0 && slices.Contains(d.Builds, id)
	})
}

// resetTab restores one tab's defaults (Controls: every key binding).
func resetTab(s *Settings, tab settingsTab) {
	d := DefaultSettings()
	switch tab {
	case tabGeneral:
		s.General = d.General
	case tabGraphics:
		if s.Graphics.Quality != d.Graphics.Quality {
			s.Effects = nil // it brings its own
		}
		s.Graphics = d.Graphics
		resetEffects(s, tab)
	case tabAnimation, tabEffects:
		resetEffects(s, tab)
	case tabAudio:
		s.Audio = d.Audio
	case tabControls:
		s.Keys = d.Keys
	case tabGameplay:
		s.Gameplay = d.Gameplay
	}
}

// ---------------------------------------------------------------- settings layout

// Settings panel geometry, in pixels.
const (
	setPanelW     = 700
	setPanelH     = 740 // 19 Controls rows
	setTabH       = 34
	setRowH       = 32
	setRowGap     = 4
	setBtnW       = 180
	setBtnH       = 36
	setPad        = 20
	setLabelW     = 300 // label column; the value widget starts after it
	settingsFootH = 40  // status / hint line above the buttons
	setWidgetW    = 200 // value widget (button or slider track)
)

// settingsLayout is the Settings panel's clickable areas for one frame.
type settingsLayout struct {
	panel screenRect
	tabs  []screenRect // one per settingsTab
	rows  []screenRect // value widget of each row of the current tab
	back  screenRect
	apply screenRect
	reset screenRect
}

// layoutSettings places the panel centered on a sw x sh screen with nRows rows.
func layoutSettings(sw, sh float64, nRows int) settingsLayout {
	x0, y0 := sw/2-setPanelW/2, sh/2-setPanelH/2
	l := settingsLayout{panel: screenRect{Min: screenPt{x0, y0}, Max: screenPt{x0 + setPanelW, y0 + setPanelH}}}
	tabW := (setPanelW - 2*setPad) / float64(numTabs)
	ty := y0 + 52
	for i := range int(numTabs) {
		x := x0 + setPad + float64(i)*tabW
		l.tabs = append(l.tabs, screenRect{Min: screenPt{x + 2, ty}, Max: screenPt{x + tabW - 2, ty + setTabH}})
	}
	ry := ty + setTabH + 18
	wx := x0 + setPad + setLabelW
	by := y0 + setPanelH - setPad - setBtnH
	// A long tab (Controls) closes its rows up to stay clear of the buttons.
	pitch := math.Min(setRowH+setRowGap, (by-settingsFootH-ry)/math.Max(float64(nRows), 1))
	h := math.Min(setRowH, pitch-2)
	for i := range nRows {
		y := ry + float64(i)*pitch
		l.rows = append(l.rows, screenRect{Min: screenPt{wx, y}, Max: screenPt{wx + setWidgetW, y + h}})
	}
	l.back = screenRect{Min: screenPt{x0 + setPad, by}, Max: screenPt{x0 + setPad + setBtnW, by + setBtnH}}
	l.apply = boxAt(sw/2-setBtnW/2, by, setBtnW, setBtnH)
	rx := x0 + setPanelW - setPad - setBtnW
	l.reset = screenRect{Min: screenPt{rx, by}, Max: screenPt{rx + setBtnW, by + setBtnH}}
	return l
}

// resetLabel is the reset button's text for a tab.
func resetLabel(tab settingsTab) string {
	if tab == tabControls {
		return "Reset to defaults"
	}
	return "Reset tab"
}
