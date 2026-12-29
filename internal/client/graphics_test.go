package client

import (
	"math"
	"path/filepath"
	"testing"
)

func TestQualityNames(t *testing.T) {
	for _, q := range []Quality{QualityClassic, QualityLow, QualityHigh} {
		if got, err := ParseQuality(q.String()); err != nil || got != q {
			t.Errorf("ParseQuality(%q) = %v, %v", q, got, err)
		}
	}
	if _, err := ParseQuality("ultra"); err == nil {
		t.Error("an unknown quality was accepted")
	}
}

func TestQualitySetting(t *testing.T) {
	s := DefaultSettings()
	s.Graphics.Quality = "ultra"
	s.normalize()
	if s.Graphics.Quality != "high" {
		t.Errorf("an unknown quality became %q, want the default", s.Graphics.Quality)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, it := range settingItems(tabGraphics, QualityHigh) {
		if it.label == "Quality" {
			it.activate(&s, -1) // High -> Low
		}
	}
	if err := SaveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{settings: loaded}
	if q := a.startQuality(); q != QualityLow {
		t.Errorf("the saved choice opens %v, want low", q)
	}
	a.cfg.Look = "classic" // the -look flag wins
	if q := a.startQuality(); q != QualityClassic {
		t.Errorf("-look classic opens %v", q)
	}
}

// High draws about the same number of pixels whatever the window, but never
// fewer than the window has or more than 2 x 2 for each.
func TestLookScale(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want float64
	}{{640, 400, 2}, {1280, 800, 2}, {1920, 1080, 1.375}, {2560, 1440, 1}, {3840, 2160, 1}} {
		if got := lookScaleFor(c.w, c.h); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%dx%d: scale %v, want %v", c.w, c.h, got, c.want)
		}
	}
}
