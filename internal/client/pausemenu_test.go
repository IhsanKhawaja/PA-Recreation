package client

import (
	"testing"
)

func TestResolveEsc(t *testing.T) {
	tests := []struct {
		name string
		c    escContext
		want escResult
	}{
		{"nothing open opens the pause menu", escContext{}, escOpenPause},
		{"a selection goes first, the pause menu comes with the next Esc", escContext{selected: true}, escDeselect},
		{"the armed order before the selection", escContext{selected: true, attackMode: true}, escCancelAttackMove},
		{"paused with a selection: Esc resumes", escContext{selected: true, paused: true}, escResume},
		{"attack-move mode cancels first", escContext{attackMode: true}, escCancelAttackMove},
		{"placement before attack-move", escContext{placing: true, attackMode: true}, escCancelPlacing},
		{"a building being turned before the pick itself", escContext{placing: true, buildDrag: true}, escCancelBuildDrag},
		{"submenu before attack-move", escContext{submenuOpen: true, attackMode: true}, escCloseSubmenu},
		{"placement before submenu", escContext{placing: true, submenuOpen: true}, escCancelPlacing},
		{"dialog before placement", escContext{dialogOpen: true, placing: true}, escCloseDialog},
		{"paused: Esc resumes", escContext{paused: true, placing: true}, escResume},
		{"settings go back to the pause menu", escContext{paused: true, settingsOpen: true}, escCloseSettings},
		{"the question about changes goes first", escContext{paused: true, settingsOpen: true, asking: true}, escKeepEditing},
		{"key capture cancels first", escContext{paused: true, settingsOpen: true, capturing: true}, escCancelCapture},
	}
	for _, tt := range tests {
		if got := resolveEsc(tt.c); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestPauseItems(t *testing.T) {
	items := pauseItems(true, true, true)
	want := []string{"Resume", "Settings", "Restart Match", "Quit to Desktop", "Save Game", "Load Game", "Main Menu"}
	if len(items) != len(want) {
		t.Fatalf("%d items, want %d", len(items), len(want))
	}
	for i, it := range items {
		if it.label != want[i] {
			t.Errorf("item %d = %q, want %q", i, it.label, want[i])
		}
		if !it.enabled {
			t.Errorf("%s is off", it.label)
		}
	}
	for i, it := range pauseItems(false, false, false) {
		if off := i == 2 || i == 4 || i == 5; it.enabled == off || off && it.tip == "" {
			t.Errorf("%s with no hooks: enabled %v, tooltip %q", it.label, it.enabled, it.tip)
		}
	}
	rects := pauseMenuRects(items, 1280, 800)
	for i := 1; i < len(rects); i++ {
		if rects[i].Min.Y < rects[i-1].Max.Y {
			t.Errorf("buttons %d and %d overlap", i-1, i)
		}
	}
	if rects[0].Min.Y < 0 || rects[len(rects)-1].Max.Y > 800 {
		t.Error("menu off screen")
	}
}

func TestSettingItemsCoverEveryTab(t *testing.T) {
	s := DefaultSettings()
	keys := DefaultActionMap()
	for tab := range numTabs {
		items := settingItems(tab, QualityHigh)
		if len(items) == 0 {
			t.Errorf("tab %s is empty", tabNames[tab])
		}
		l := layoutSettings(1280, 800, len(items))
		if last := l.rows[len(l.rows)-1]; last.Max.Y > l.back.Min.Y-settingsFootH {
			t.Errorf("tab %s rows run into the buttons", tabNames[tab])
		}
		for _, it := range items {
			if it.value(&s, keys) == "" || it.value(&s, keys) == "?" {
				t.Errorf("%s / %s has no value text", tabNames[tab], it.label)
			}
		}
	}
	n := 0
	for _, it := range settingItems(tabControls, QualityHigh) {
		if it.kind == kindKey {
			n++
		}
	}
	if n != len(actionDefs) {
		t.Errorf("controls tab lists %d keybinds, want all %d", n, len(actionDefs))
	}
}

func TestSettingItemActivate(t *testing.T) {
	s := DefaultSettings()
	gp := settingItems(tabGameplay, QualityHigh)
	hb := gp[5] // after the icons, the metal marks and the previews
	if hb.value(&s, ActionMap{}) != "Damaged only" {
		t.Fatalf("default health bars = %q", hb.value(&s, ActionMap{}))
	}
	hb.activate(&s, 1)
	if s.Gameplay.HealthBars != healthBarsSelected {
		t.Errorf("next = %q", s.Gameplay.HealthBars)
	}
	hb.activate(&s, 1) // wraps
	if s.Gameplay.HealthBars != healthBarsAlways {
		t.Errorf("wrap = %q", s.Gameplay.HealthBars)
	}
	hb.activate(&s, -1) // backwards wraps
	if s.Gameplay.HealthBars != healthBarsSelected {
		t.Errorf("previous = %q", s.Gameplay.HealthBars)
	}

	gen := settingItems(tabGeneral, QualityHigh)
	gen[3].activate(&s, 1) // invert zoom
	if !s.General.InvertZoom {
		t.Error("toggle did not flip")
	}
	if !gen[0].setFrac(&s, 1) || s.General.CamDragSpeed != speedRange[1] {
		t.Errorf("slider max = %v", s.General.CamDragSpeed)
	}
	if gen[0].setFrac(&s, 1.4) {
		t.Error("clamped slider reported a change")
	}
	gen[0].setFrac(&s, 0)
	if s.General.CamDragSpeed != speedRange[0] || gen[0].frac(&s) != 0 {
		t.Errorf("slider min = %v", s.General.CamDragSpeed)
	}

	g := settingItems(tabGraphics, QualityHigh)
	g[0].activate(&s, 1)
	if s.Graphics.WindowMode != borderless || g[0].value(&s, ActionMap{}) != "Borderless windowed" {
		t.Error("window mode did not switch to borderless")
	}
	g[3].activate(&s, -1) // FPS cap 60 -> 30
	if s.Graphics.FPSCap != 30 {
		t.Errorf("fps cap = %d", s.Graphics.FPSCap)
	}
}

func TestEdgeDirs(t *testing.T) {
	const w, h = 1280, 800
	cases := []struct {
		p      screenPt
		dx, dy int
	}{
		{screenPt{640, 400}, 0, 0},
		{screenPt{2, 400}, -1, 0},
		{screenPt{1278, 400}, 1, 0},
		{screenPt{640, 1}, 0, -1},
		{screenPt{640, 799}, 0, 1},
		{screenPt{0, 0}, -1, -1},
		{screenPt{-50, 400}, 0, 0}, // outside the window: no pan
	}
	for _, c := range cases {
		if dx, dy := edgeDirs(c.p, w, h); dx != c.dx || dy != c.dy {
			t.Errorf("edgeDirs(%v) = %d,%d want %d,%d", c.p, dx, dy, c.dx, c.dy)
		}
	}
}

func TestResetTab(t *testing.T) {
	s := DefaultSettings()
	s.General.InvertZoom = true
	s.Audio.Master = 0.1
	keys := DefaultActionMap()
	_ = keys.Rebind(ActStop, keys.Key(ActAttackMove))
	s.Keys = keys.Export()
	resetTab(&s, tabControls)
	if ActionMapFrom(s.Keys) != DefaultActionMap() {
		t.Error("controls reset kept a rebind")
	}
	if !s.General.InvertZoom || s.Audio.Master != 0.1 {
		t.Error("controls reset touched other tabs")
	}
	resetTab(&s, tabGeneral)
	if s.General.InvertZoom {
		t.Error("general reset kept invert zoom")
	}
}

func TestPauseMainMenuEnabled(t *testing.T) {
	for _, it := range pauseItems(false, false, false) {
		if it.id == pauseMainMenu {
			if !it.enabled {
				t.Fatal("Main Menu should be enabled")
			}
			return
		}
	}
	t.Fatal("no Main Menu item")
}
