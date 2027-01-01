package client

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// Settings are the player's client-side preferences (U1). They are saved as
// JSON under os.UserConfigDir()/orbitfall/settings.json and never touch the
// sim. Pure: no raylib calls (pausemenu.go applies them to the window).
type Settings struct {
	Version  int              `json:"version"`
	General  GeneralSettings  `json:"general"`
	Graphics GraphicsSettings `json:"graphics"`
	Audio    AudioSettings    `json:"audio"`
	Gameplay GameplaySettings `json:"gameplay"`
	Online   OnlineSettings   `json:"online"`
	Tutorial TutorialSettings `json:"tutorial"`
	// Keys is the action map by action name -> key name (actionmap.go).
	Keys map[string]string `json:"keys"`
	// Effects is what the player changed from the quality's own animations and
	// effects, by key -> choice (effects.go).
	Effects map[string]string `json:"effects,omitempty"`
}

// GeneralSettings: camera and UI.
type GeneralSettings struct {
	CamDragSpeed   float64 `json:"cam_drag_speed"`   // multiplier on the middle button's pull
	CamRotateSpeed float64 `json:"cam_rotate_speed"` // and on the arrow keys'
	ZoomSpeed      float64 `json:"zoom_speed"`       // multiplier on wheel zoom
	InvertZoom     bool    `json:"invert_zoom"`
	EdgePan        bool    `json:"edge_pan"`     // orbit when the cursor touches the window edge
	CamFriction    float64 `json:"cam_friction"` // how soon the view stops: 25 as in Titans, 50 = at once (camglide.go)
	UIScale        float64 `json:"ui_scale"`     // of the panels in a match
}

// GraphicsSettings: window and rendering.
type GraphicsSettings struct {
	WindowMode  string `json:"window_mode"`          // windowModes (windowmode.go)
	Fullscreen  bool   `json:"fullscreen,omitempty"` // files from before there was a WindowMode
	Resolution  string `json:"resolution"`           // windowed size, "WxH"
	VSync       bool   `json:"vsync"`
	FPSCap      int    `json:"fps_cap"`                // 0 = unlimited
	MSAA        bool   `json:"msaa"`                   // 4x; takes effect after a restart
	Quality     string `json:"quality"`                // qualityNames (graphics.go)
	AlwaysIcons bool   `json:"always_icons,omitempty"` // files from before there was a Gameplay.UnitIcons
}

// AudioSettings: volumes 0..1, scaled by the AU1 caps (master 0.5, music
// 0.25, SFX 0.35) when the game starts.
type AudioSettings struct {
	Master  float64 `json:"master"`
	Music   float64 `json:"music"`
	Effects float64 `json:"effects"`
	Alerts  float64 `json:"alerts"` // of the warnings, on top of Effects
}

// GameplaySettings: overlays.
type GameplaySettings struct {
	HealthBars string `json:"health_bars"` // healthBar* constants
	OrderLines string `json:"order_lines"` // orderLines* constants (read by V2)

	PlayerColors string `json:"player_colors"` // playerColors* constants (teamcolors.go)

	UnitIcons     string `json:"unit_icons"`     // unitIcons* constants: when units have icons on them (icondistance.go)
	MetalMarks    string `json:"metal_marks"`    // showNever, showSelected or showAlways: marks on free metal from far away (metalmarks.go)
	BuildPreviews string `json:"build_previews"` // the same: whose planned buildings are drawn (holograms.go)

	IconDistance float64 `json:"icon_distance"` // a factor on how far from the camera that is
	IconSize     float64 `json:"icon_size"`     // a factor on the icons' side
}

// OnlineSettings: matches with other people.
type OnlineSettings struct {
	Name         string `json:"name"`                    // what the others see
	MeetingPoint string `json:"meeting_point,omitempty"` // for join codes, as connect.Options.Meet takes it; "" = the public relays
}

// TutorialSettings: how far the player is with it (tutorial.go).
type TutorialSettings struct {
	Done  []string `json:"done,omitempty"`  // the lessons that are finished
	Offer bool     `json:"offer,omitempty"` // the main menu suggests it: a new player who hasn't answered yet
}

// Health bar modes.
const (
	healthBarsDamaged  = "damaged"  // damaged or selected units (the pre-U1 behavior)
	healthBarsAlways   = "always"   // every unit
	healthBarsSelected = "selected" // selected units only
)

// Order line modes (V2 reads this).
const (
	orderLinesOn       = "on"
	orderLinesSelected = "selected"
	orderLinesOff      = "off"
	unitIconsAlways    = "always"
	unitIconsDistance  = "distance"
	unitIconsNever     = "never"
	showAlways         = "always"
	showSelected       = "selected"
	showNever          = "never"
)

const settingsVersion = 1

// Choice lists for the settings UI and normalization. The first entry of a
// string list is not necessarily the default: see DefaultSettings.
var (
	healthBarModes  = []string{healthBarsAlways, healthBarsDamaged, healthBarsSelected}
	unitIconModes   = []string{unitIconsAlways, unitIconsDistance, unitIconsNever}
	showModes       = []string{showAlways, showSelected, showNever}
	orderLineModes  = []string{orderLinesOn, orderLinesSelected, orderLinesOff}
	resolutions     = []string{"1280x800", "1440x900", "1600x1000", "1920x1080", "2560x1440"}
	fpsCaps         = []int{30, 60, 120, 144, 240, 0}
	speedRange      = [2]float64{0.25, 3}
	frictionRange   = [2]float64{1, frictionFull}
	uiScaleRange    = [2]float64{0.75, 1.25}
	defaultSettings = Settings{
		Version:  settingsVersion,
		General:  GeneralSettings{CamDragSpeed: 1, CamRotateSpeed: 1, ZoomSpeed: 1, CamFriction: frictionUsed, UIScale: 1},
		Graphics: GraphicsSettings{WindowMode: windowed, Resolution: "1280x800", VSync: true, FPSCap: 60, MSAA: true, Quality: QualityHigh.String()},
		Audio:    AudioSettings{Master: 0.8, Music: 0.6, Effects: 0.8, Alerts: 1},
		Gameplay: GameplaySettings{HealthBars: healthBarsDamaged, OrderLines: orderLinesSelected, PlayerColors: playerColorsStandard, UnitIcons: unitIconsDistance, MetalMarks: showAlways, BuildPreviews: showSelected, IconDistance: 1, IconSize: 1},
		Online:   OnlineSettings{Name: "Player"},
	}
)

// DefaultSettings returns the defaults, with the default key bindings.
func DefaultSettings() Settings {
	s := defaultSettings
	s.Keys = DefaultActionMap().Export()
	return s
}

// normalize replaces out-of-range or unknown values with defaults and
// clamps numbers, so a hand-edited file can't break the client.
func (s *Settings) normalize() {
	d := DefaultSettings()
	s.Version = settingsVersion
	clamp := func(v *float64, lo, hi, def float64) {
		switch {
		case *v != *v: // NaN
			*v = def
		case *v < lo:
			*v = lo
		case *v > hi:
			*v = hi
		}
	}
	clamp(&s.General.CamRotateSpeed, speedRange[0], speedRange[1], d.General.CamRotateSpeed)
	clamp(&s.General.ZoomSpeed, speedRange[0], speedRange[1], d.General.ZoomSpeed)
	clamp(&s.General.CamFriction, frictionRange[0], frictionRange[1], d.General.CamFriction)
	clamp(&s.General.CamDragSpeed, speedRange[0], speedRange[1], d.General.CamDragSpeed)
	clamp(&s.General.UIScale, uiScaleRange[0], uiScaleRange[1], d.General.UIScale)
	clamp(&s.Gameplay.IconDistance, iconDistRange[0], iconDistRange[1], d.Gameplay.IconDistance)
	clamp(&s.Gameplay.IconSize, iconSizeRange[0], iconSizeRange[1], d.Gameplay.IconSize)
	clamp(&s.Audio.Master, 0, 1, d.Audio.Master)
	clamp(&s.Audio.Music, 0, 1, d.Audio.Music)
	clamp(&s.Audio.Effects, 0, 1, d.Audio.Effects)
	clamp(&s.Audio.Alerts, 0, 1, d.Audio.Alerts)
	s.Graphics.WindowMode = windowModeOf(s.Graphics.WindowMode, s.Graphics.Fullscreen)
	s.Graphics.Fullscreen = false
	if !slices.Contains(resolutions, s.Graphics.Resolution) {
		s.Graphics.Resolution = d.Graphics.Resolution
	}
	if !slices.Contains(fpsCaps, s.Graphics.FPSCap) {
		s.Graphics.FPSCap = d.Graphics.FPSCap
	}
	if !slices.Contains(qualityNames, s.Graphics.Quality) {
		s.Graphics.Quality = d.Graphics.Quality
	}
	q, _ := ParseQuality(s.Graphics.Quality)
	s.Effects = cleanEffects(s.Effects, q)
	if !slices.Contains(healthBarModes, s.Gameplay.HealthBars) {
		s.Gameplay.HealthBars = d.Gameplay.HealthBars
	}
	if s.Graphics.AlwaysIcons {
		s.Gameplay.UnitIcons, s.Graphics.AlwaysIcons = unitIconsAlways, false
	}
	if !slices.Contains(unitIconModes, s.Gameplay.UnitIcons) {
		s.Gameplay.UnitIcons = d.Gameplay.UnitIcons
	}
	if !slices.Contains(orderLineModes, s.Gameplay.OrderLines) {
		s.Gameplay.OrderLines = d.Gameplay.OrderLines
	}
	if !slices.Contains(showModes, s.Gameplay.MetalMarks) {
		s.Gameplay.MetalMarks = d.Gameplay.MetalMarks
	}
	if !slices.Contains(showModes, s.Gameplay.BuildPreviews) {
		s.Gameplay.BuildPreviews = d.Gameplay.BuildPreviews
	}
	if !slices.Contains(playerColorSets, s.Gameplay.PlayerColors) {
		s.Gameplay.PlayerColors = d.Gameplay.PlayerColors
	}
	var done []string // in the lessons' order, once each
	for i := range lessons {
		if slices.Contains(s.Tutorial.Done, lessons[i].id) {
			done = append(done, lessons[i].id)
		}
	}
	s.Tutorial.Done = done
	s.Online.Name = netplay.CleanName(s.Online.Name)
	// Round-trip the keys through the action map: unknown names drop out,
	// missing or invalid ones get their defaults.
	s.Keys = ActionMapFrom(s.Keys).Export()
}

// resolutionSize parses "WxH".
func resolutionSize(r string) (w, h int, ok bool) {
	if _, err := fmt.Sscanf(r, "%dx%d", &w, &h); err != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

// DefaultSettingsPath is os.UserConfigDir()/orbitfall/settings.json.
func DefaultSettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "orbitfall", "settings.json"), nil
}

// LoadSettings reads settings from path. A missing file gives the defaults
// and no error. A corrupt file gives the defaults and an error describing
// it (the caller logs it; the next save overwrites the file). Fields missing
// from the file keep their defaults.
func LoadSettings(path string) (Settings, error) {
	s := DefaultSettings()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	loaded := s
	loaded.Keys = nil               // the file's keys merge over the defaults in normalize
	loaded.Graphics.WindowMode = "" // an older file only says whether it was full screen
	if err := json.Unmarshal(data, &loaded); err != nil {
		return s, fmt.Errorf("settings %s: %w (using defaults)", path, err)
	}
	loaded.normalize()
	return loaded, nil
}

// SaveSettings writes s to path as indented JSON, creating the directory. It
// writes a temporary file and renames it, so a crash never leaves half a file.
func SaveSettings(path string, s Settings) error {
	s.normalize()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
