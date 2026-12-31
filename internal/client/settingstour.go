package client

import (
	"fmt"
	"slices"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// settingsTour (Config.SettingsTour) goes through the settings by itself, twice, and says
// how long the slowest frame took at each stop: where a hitch comes from can't be seen
// in a mean. The pointer goes along, as buttons under it look different.
type settingsTour struct {
	at    int // the stop
	left  int // frames left there
	last  time.Time
	spent time.Duration // on the settings in this frame, of all that it took
	usual []float64     // ms of the frames before the first stop
	worst float64
	own   float64
	line  []string
	keep  Settings
}

type setStop struct {
	name string
	do   func()
	at   func() screenRect // where the pointer goes
}

const (
	setWarm = 30 // frames before the first stop, and those at each
	setStay = 6
)

func (a *App) settingsStops() (out []setStop) {
	tab := func(t settingsTab, round string) {
		out = append(out, setStop{round + tabNames[t], func() { a.pause.tab, a.pause.status = t, "" },
			func() screenRect { return layoutSettings(winW(), winH(), len(settingItems(t, a.quality))).tabs[t] }})
	}
	row := func(name string, t settingsTab, edit func(*Settings)) {
		out = append(out, setStop{"change " + name, func() { a.pause.tab = t; a.editSettings(edit) }, func() screenRect {
			items := settingItems(t, a.quality)
			i := max(slices.IndexFunc(items, func(it settingItem) bool { return it.label == name }), 0)
			return layoutSettings(winW(), winH(), len(items)).rows[i]
		}})
	}
	for _, round := range []string{"first ", "again "} {
		if !a.menuOn() {
			out = append(out, setStop{round + "pause menu", func() { a.pause.screen = menuPause }, nil})
		}
		out = append(out, setStop{round + "open", func() { a.openSettings(); a.pause.tab = tabGeneral }, nil})
		for t := range numTabs {
			tab(t, round)
		}
		out = append(out, setStop{round + "close", func() { a.pause.screen = menuClosed }, nil})
	}
	out = append(out, setStop{"open", a.openSettings, nil})
	row("Camera friction", tabGeneral, func(s *Settings) { s.General.CamFriction = 10 })
	row("UI scale", tabGeneral, func(s *Settings) { s.General.UIScale = 1.1 })
	row("VSync", tabGraphics, func(s *Settings) { s.Graphics.VSync = !s.Graphics.VSync })
	row("Grass", tabGraphics, func(s *Settings) { s.Effects = map[string]string{"grass": "some"} })
	row("Shadow sharpness", tabGraphics, func(s *Settings) { s.Effects = map[string]string{"grass": "some", "shadow_size": "sharp"} })
	row("Master volume", tabAudio, func(s *Settings) { s.Audio.Master = 0.5 })
	row("Health bars", tabGameplay, func(s *Settings) { s.Gameplay.HealthBars = healthBarsAlways })
	row("Player colors", tabGameplay, func(s *Settings) { s.Gameplay.PlayerColors = playerColorSets[1] })
	apply := func() screenRect { return layoutSettings(winW(), winH(), 1).apply }
	out = append(out, setStop{"apply all of it", a.applyDraft, apply})
	one := func(name string, edit func(*Settings)) {
		out = append(out, setStop{"apply " + name, func() { a.editSettings(edit); a.applyDraft() }, apply})
	}
	one("a volume", func(s *Settings) { s.Audio.Master = 0.6 })
	one("the colors", func(s *Settings) { s.Gameplay.PlayerColors = playerColorSets[0] })
	return append(out, setStop{"close", func() { a.pause.screen = menuClosed }, nil})
}

// tourSettings is a frame of it.
func (a *App) tourSettings(frameNo int) {
	if !a.cfg.SettingsTour {
		return
	}
	t := &a.setTour
	now := time.Now()
	ms, own := now.Sub(t.last).Seconds()*1000, t.spent.Seconds()*1000
	t.last, t.spent = now, 0
	if frameNo <= setWarm {
		if frameNo > setWarm/2 {
			t.usual = append(t.usual, ms)
		}
		return
	}
	stops := a.settingsStops()
	if frameNo > setWarm+1 {
		t.worst, t.own = max(t.worst, ms), max(t.own, own)
		if t.left--; t.left > 0 {
			return
		}
		t.line = append(t.line, fmt.Sprintf("  %-22s %8.1f ms  settings %8.1f ms", stops[t.at].name, t.worst, t.own))
		t.at++
	} else {
		t.keep = a.settings
	}
	if t.at == len(stops) {
		slices.Sort(t.usual)
		fmt.Printf("settings tour  %s  %dx%d  a usual frame %.1f ms, slowest frame at each stop:\n", a.quality, rl.GetScreenWidth(), rl.GetScreenHeight(), t.usual[len(t.usual)/2])
		for _, l := range t.line {
			fmt.Println(l)
		}
		a.quit = true
		return
	}
	t.worst, t.own, t.left = 0, 0, setStay
	s := &stops[t.at]
	s.do()
	if s.at != nil {
		zoomed(func() {
			r := s.at()
			rl.SetMousePosition(int((r.Min.X+r.Max.X)/2*zoom), int((r.Min.Y+r.Max.Y)/2*zoom))
		})
	}
}

// settingsTime notes what the settings took of a frame, from from on.
func (a *App) settingsTime(from time.Time) {
	if a.cfg.SettingsTour {
		a.setTour.spent += time.Since(from)
	}
}
