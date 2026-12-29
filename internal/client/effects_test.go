package client

import (
	"path/filepath"
	"testing"
)

// The table is whole: every effect has a key of its own, a tab, and presets that
// are among its choices.
func TestEffectTable(t *testing.T) {
	seen := map[string]bool{}
	for e := range numEffects {
		i := effectInfos[e]
		if i.key == "" || seen[i.key] || i.label == "" || len(i.choices) < 2 || int(i.low) >= len(i.choices) || int(i.high) >= len(i.choices) {
			t.Errorf("effect %d is badly set up: %+v", e, i)
		}
		seen[i.key] = true
		if i.tab != tabGraphics && i.tab != tabAnimation && i.tab != tabEffects {
			t.Errorf("%s is on no tab", i.key)
		}
	}
	// No choice, even one that is too large, may be outside what its level means.
	for v := range uint8(6) {
		var l effectLevels
		for e := range l {
			l[e] = v
		}
		l.particleAmount()
		_ = l.smokeLayers() + float64(l.lamps()) + l.stillPx() + float64(l.shadowSize()) + l.grass() + l.plantReach() + l.wreckPx() + l.detail() + l.smoothing()
	}
}

// The quality is the preset: it sets everything, a change of the player's stays
// beside it, and another quality takes the changes back.
func TestEffectsFollowQuality(t *testing.T) {
	s := DefaultSettings()
	row := func(tab settingsTab, label string) settingItem {
		q, _ := ParseQuality(s.Graphics.Quality)
		for _, it := range settingItems(tab, q) {
			if it.label == label {
				return it
			}
		}
		t.Fatalf("no row %q", label)
		return settingItem{}
	}
	level := func(e effectID) uint8 {
		q, _ := ParseQuality(s.Graphics.Quality)
		return levelsOf(q, s.Effects)[e]
	}
	if level(effParticles) != 2 || len(s.Effects) != 0 {
		t.Fatalf("High starts with particles at %d and changes %v", level(effParticles), s.Effects)
	}
	copied := s
	row(tabEffects, "Particles").activate(&s, 1)
	if level(effParticles) != 3 || s.Effects["particles"] != "extra" || len(copied.Effects) != 0 {
		t.Errorf("one step up: %d, %v; the copy has %v", level(effParticles), s.Effects, copied.Effects)
	}
	row(tabAnimation, "Suspension").activate(&s, 1)
	if n := row(tabAnimation, "Preset").noteOf(&s); n != "2 changes of yours" {
		t.Errorf("the preset says %q", n)
	}
	row(tabEffects, "Particles").activate(&s, -1)
	if _, still := s.Effects["particles"]; still {
		t.Error("back at the preset, and still listed as a change")
	}
	resetTab(&s, tabEffects)
	if level(effSprings) != effOff {
		t.Error("resetting Effects also reset Animation")
	}
	resetTab(&s, tabAnimation)
	if level(effSprings) != effOn {
		t.Error("resetting Animation did nothing")
	}
	row(tabEffects, "Sparks").activate(&s, 1)
	row(tabEffects, "Preset").activate(&s, -1) // High to Low
	if s.Graphics.Quality != "low" || len(s.Effects) != 0 || level(effParticles) != 1 || level(effSparks) != effOn {
		t.Errorf("on %s: changes %v, particles %d", s.Graphics.Quality, s.Effects, level(effParticles))
	}
	if it := row(tabGraphics, "Glow"); it.kind != kindInfo || it.text == "" {
		t.Error("Low offers glow, which it hasn't got")
	}
}

func TestEffectsAreSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s := DefaultSettings()
	s.Effects = map[string]string{"particles": "Few", "shadows": "nonsense", "warp": "on", "grass": "full"}
	if err := SaveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSettings(path)
	if err != nil || len(got.Effects) != 1 || got.Effects["particles"] != "few" {
		t.Errorf("came back as %v, %v", got.Effects, err)
	}
}

func TestParseEffects(t *testing.T) {
	got, err := ParseEffects("legs=swing only, shadows=OFF,")
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	if l := levelsOf(QualityHigh, got); l[effLegs] != 0 || l[effShadows] != 0 || l[effGlow] != 1 {
		t.Error("read as", l)
	}
	for _, bad := range []string{"warp=on", "shadows=maybe", "shadows"} {
		if _, err := ParseEffects(bad); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
}
