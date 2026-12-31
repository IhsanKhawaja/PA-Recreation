package client

import (
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func draftApp(t *testing.T) *App {
	a := &App{settings: DefaultSettings(), quality: QualityHigh}
	a.cfg.SettingsPath = filepath.Join(t.TempDir(), "settings.json")
	a.keys = ActionMapFrom(a.settings.Keys)
	was, colors := effects, teamColors
	t.Cleanup(func() { effects, teamColors = was, colors })
	a.openSettings()
	return a
}

// Changes on every tab wait for one press, and that press puts them all to use.
func TestSettingsWaitForApply(t *testing.T) {
	a := draftApp(t)
	glow := settingItems(tabGraphics, QualityHigh)
	for _, it := range glow {
		if it.label == "Glow" {
			a.editSettings(func(s *Settings) { it.activate(s, 1) })
		}
	}
	a.editSettings(func(s *Settings) { s.General.InvertZoom = true })
	a.editSettings(func(s *Settings) { s.Audio.Master = 0.1 })
	a.editSettings(func(s *Settings) { s.Gameplay.PlayerColors, s.Gameplay.IconSize = playerColorsClear, 1.5 })
	a.pause.capture = ActStop
	a.captureKey(rl.KeyJ)

	if g := a.settings; g.General.InvertZoom || g.Audio.Master == 0.1 || len(g.Effects) > 0 || g.Gameplay.PlayerColors == playerColorsClear || g.Gameplay.IconSize != 1 || a.keys.Key(ActStop) == rl.KeyJ {
		t.Fatalf("a change took effect by itself: %+v", g)
	}
	if want := [numTabs]bool{tabGeneral: true, tabGraphics: true, tabAudio: true, tabControls: true, tabGameplay: true}; a.pause.draft.tabs != want {
		t.Errorf("tabs with changes: %v, want %v", a.pause.draft.tabs, want)
	}
	if s, _ := LoadSettings(a.cfg.SettingsPath); s.General.InvertZoom {
		t.Error("saved before it was applied")
	}

	a.applyDraft()
	g := a.settings
	if !g.General.InvertZoom || g.Audio.Master != 0.1 || g.Gameplay.IconSize != 1.5 || g.Effects["glow"] != "off" || a.keys.Key(ActStop) != rl.KeyJ || teamColors[3] != teamColorSet(playerColorsClear)[3] {
		t.Errorf("one press didn't apply everything: %+v", g)
	}
	if effects.on(effGlow) {
		t.Error("the glow is still drawn")
	}
	if a.pause.draft.changed || a.pause.screen != menuSettings {
		t.Error("after applying, the panel stays and nothing waits")
	}
	if s, _ := LoadSettings(a.cfg.SettingsPath); !s.General.InvertZoom || s.Audio.Master != 0.1 {
		t.Error("not saved")
	}
}

func TestSettingsChangedBackDontWait(t *testing.T) {
	a := draftApp(t)
	a.editSettings(func(s *Settings) { s.Graphics.Quality = "low" })
	if !a.pause.draft.changed || a.draftQuality() != QualityLow {
		t.Error("the rows are those of the quality picked")
	}
	a.editSettings(func(s *Settings) { s.Graphics.Quality = "high" })
	if a.pause.draft.changed {
		t.Error("nothing is different, and it still waits")
	}
	if a.closeSettings(); a.pause.screen != menuPause {
		t.Error("asked about nothing")
	}
}

// Leaving with changes asks, by the button and by Esc.
func TestLeavingSettingsWithChanges(t *testing.T) {
	leave := func() *App {
		a := draftApp(t)
		a.editSettings(func(s *Settings) { s.General.EdgePan = true })
		a.escape()
		if !a.pause.asking() || a.settings.General.EdgePan {
			t.Fatal("Esc with a change waiting should ask")
		}
		return a
	}
	a := leave()
	a.escape()
	if a.pause.asking() || a.pause.screen != menuSettings || !a.pause.draft.changed {
		t.Error("Esc on the question goes on editing")
	}
	a = leave()
	a.answerAsk(askDiscard)
	if a.pause.screen != menuPause || a.settings.General.EdgePan {
		t.Error("discard leaves things as they were")
	}
	if a.openSettings(); a.pause.draft.changed || a.pause.draft.s.General.EdgePan {
		t.Error("a discarded change came back")
	}
	a = leave()
	a.answerAsk(askApply)
	if a.pause.screen != menuPause || !a.settings.General.EdgePan {
		t.Error("apply applies, and leaves")
	}
}

// The first launch may pick the quality while the panel is open: that is no change of
// the player's, and theirs stay.
func TestDraftFollowsTheFirstLaunch(t *testing.T) {
	a := draftApp(t)
	a.editSettings(func(s *Settings) { s.General.EdgePan = true })
	old := a.settings
	a.settings.Graphics.Quality = "low"
	a.pause.draft.follow(&old, &a.settings)
	if d := a.pause.draft; d.s.Graphics.Quality != "low" || d.tabs[tabGraphics] || !d.tabs[tabGeneral] {
		t.Errorf("quality %q, tabs %v", d.s.Graphics.Quality, d.tabs)
	}
}

func TestSettingsButtonsApart(t *testing.T) {
	l := layoutSettings(1280, 800, 4)
	if l.back.Max.X >= l.apply.Min.X || l.apply.Max.X >= l.reset.Min.X {
		t.Error("the buttons at the foot overlap")
	}
	box, answers := layoutAsk(1280, 800)
	for i, r := range answers {
		if r.Min.X < box.Min.X || r.Max.X > box.Max.X || i > 0 && r.Min.X <= answers[i-1].Max.X {
			t.Errorf("answer %d is out of place", i)
		}
	}
}
