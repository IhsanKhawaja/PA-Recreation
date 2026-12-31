package client

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Every test uses t.TempDir(): nothing may touch the real config directory.

func TestSettingsMissingFileGivesDefaults(t *testing.T) {
	s, err := LoadSettings(filepath.Join(t.TempDir(), "nope", "settings.json"))
	if err != nil {
		t.Fatalf("missing file: %v", err)
	}
	if !reflect.DeepEqual(s, DefaultSettings()) {
		t.Errorf("missing file = %+v, want defaults", s)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orbitfall", "settings.json") // directory created by Save
	s := DefaultSettings()
	s.General.CamRotateSpeed = 2.5
	s.General.InvertZoom = true
	s.General.EdgePan = true
	s.Graphics.WindowMode = borderless
	s.Graphics.Resolution = "1920x1080"
	s.Graphics.FPSCap = 0
	s.Graphics.VSync = false
	s.Graphics.MSAA = false
	s.Graphics.Quality = "low"
	s.Audio.Music = 0.25
	s.Gameplay.HealthBars = healthBarsAlways
	s.Gameplay.OrderLines = orderLinesOff
	keys := DefaultActionMap()
	_ = keys.Rebind(ActStop, rl.KeyH)
	s.Keys = keys.Export()

	if err := SaveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("round trip:\n got %+v\nwant %+v", got, s)
	}
	if ActionMapFrom(got.Keys).Key(ActStop) != rl.KeyH {
		t.Error("rebind did not survive save/load")
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Error("temporary file left behind")
	}
}

func TestSettingsCorruptFileGivesDefaults(t *testing.T) {
	for name, body := range map[string]string{
		"garbage":   "not json at all {{{",
		"truncated": `{"general": {"cam_rotate_speed": 2`,
		"wrongtype": `{"general": "fast"}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			s, err := LoadSettings(path)
			if err == nil {
				t.Error("corrupt file: want an error to log")
			}
			if !reflect.DeepEqual(s, DefaultSettings()) {
				t.Errorf("corrupt file = %+v, want defaults", s)
			}
		})
	}
}

func TestSettingsPartialAndInvalidValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	body := `{
		"general": {"cam_rotate_speed": 99, "zoom_speed": -1},
		"graphics": {"resolution": "123x45", "fps_cap": 77, "vsync": false},
		"audio": {"master": 3},
		"gameplay": {"health_bars": "sometimes"},
		"keys": {"stop": "H", "cam_left": "W", "unknown_action": "Q"}
	}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	d := DefaultSettings()
	if s.General.CamRotateSpeed != speedRange[1] || s.General.ZoomSpeed != speedRange[0] {
		t.Errorf("speeds not clamped: %+v", s.General)
	}
	if s.General.UIScale != d.General.UIScale {
		t.Errorf("missing field lost its default: ui scale %v", s.General.UIScale)
	}
	if s.Graphics.Resolution != d.Graphics.Resolution || s.Graphics.FPSCap != d.Graphics.FPSCap || s.Graphics.VSync {
		t.Errorf("graphics = %+v", s.Graphics)
	}
	if s.Graphics.MSAA != d.Graphics.MSAA {
		t.Error("missing msaa lost its default")
	}
	if s.Audio.Master != 1 || s.Audio.Music != d.Audio.Music {
		t.Errorf("audio = %+v", s.Audio)
	}
	if s.Gameplay.HealthBars != d.Gameplay.HealthBars || s.Gameplay.OrderLines != d.Gameplay.OrderLines {
		t.Errorf("gameplay = %+v", s.Gameplay)
	}
	m := ActionMapFrom(s.Keys)
	if m.Key(ActStop) != rl.KeyH || m.Key(ActCamLeft) != rl.KeyLeft || m.Key(ActAttackMove) != rl.KeyA {
		t.Errorf("keys = %v", s.Keys)
	}
	if _, ok := s.Keys["unknown_action"]; ok {
		t.Error("unknown action kept")
	}
}

func TestResolutionSize(t *testing.T) {
	for _, r := range resolutions {
		if _, _, ok := resolutionSize(r); !ok {
			t.Errorf("resolution %q does not parse", r)
		}
	}
	if w, h, ok := resolutionSize("1920x1080"); !ok || w != 1920 || h != 1080 {
		t.Errorf("1920x1080 = %d %d %v", w, h, ok)
	}
	if _, _, ok := resolutionSize("big"); ok {
		t.Error("garbage parsed")
	}
}

// A file from before Show unit icons was a choice keeps icons at all times.
func TestOldAlwaysIconsSetting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"graphics":{"always_icons":true,"icon_distance":2}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSettings(path)
	if err != nil || s.Gameplay.UnitIcons != unitIconsAlways || s.Graphics.AlwaysIcons || s.Gameplay.IconDistance != 1 {
		t.Errorf("%+v %+v %v", s.Gameplay, s.Graphics, err)
	}
	s.Gameplay.UnitIcons = unitIconsNever // and what is chosen later stays
	if err := SaveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	if s, _ = LoadSettings(path); s.Gameplay.UnitIcons != unitIconsNever {
		t.Errorf("saved never, read %q", s.Gameplay.UnitIcons)
	}
}
