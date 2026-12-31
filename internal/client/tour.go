package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// demoTour (Config.DemoTour) goes from the main menu into a match by itself, for
// recordings: the pointer visits the entries, a match is set up and started, the
// commander lands, and the pause menu opens. Frames are 1/60 s with -record.
func (a *App) demoTour(frameNo int) {
	if !a.cfg.DemoTour {
		return
	}
	if a.cfg.DemoMenu != "" {
		a.tourSetup(frameNo) // toursetup.go
		return
	}
	sw, sh := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())
	k := float32(hudScaleFor(sw, sh))
	items := mainItems(sw, sh)
	entry := func(i int) rl.Vector2 { return rl.Vector2Add(items[i].at, rl.NewVector2(-90*k, 8*k)) }
	mid := rl.NewVector2(float32(sw/2), float32(sh*0.45))
	start := rl.NewVector2(float32(sw/2)+110, float32(sh)*0.572)
	stops := []struct {
		frame int
		at    rl.Vector2
	}{{0, mid}, {40, mid}, {70, entry(1)}, {95, entry(1)}, {115, entry(2)}, {140, entry(2)}, {165, entry(0)}, {205, entry(0)}, {250, start}, {290, start}, {340, mid}}
	for i := 1; i < len(stops); i++ {
		if from, to := stops[i-1], stops[i]; frameNo <= to.frame {
			t := mathx.Clamp(float64(frameNo-from.frame)/float64(to.frame-from.frame), 0, 1)
			p := rl.Vector2Lerp(from.at, to.at, float32(t*t*(3-2*t)))
			rl.SetMousePosition(int(p.X), int(p.Y))
			break
		}
	}
	switch frameNo {
	case 195:
		a.menu.action = maPlay
	case 285:
		a.menu.action = maStart
	case 350:
		if z, ok := landingZoneOf(a.curr.Landing, localPlayer); ok {
			a.pending = append(a.pending, landCommand(localPlayer, z.Body, z.Spot))
		}
	case 560:
		a.pause.screen = menuPause
	}
}

// demoAlert (Config.DemoAlert) moves the pointer to the newest alert and clicks it, for
// recordings.
func (a *App) demoAlert(frameNo int) {
	const travel = 45 // frames
	at := a.cfg.DemoAlert
	if at == 0 || frameNo > at || len(a.alertBoxes) == 0 {
		return
	}
	b := a.alertBoxes[len(a.alertBoxes)-1]
	from := rl.NewVector2(float32(rl.GetScreenWidth())*0.55, float32(rl.GetScreenHeight())*0.6)
	to := rl.NewVector2(float32(b.Min.X+0.6*(b.Max.X-b.Min.X)), float32((b.Min.Y+b.Max.Y)/2))
	t := mathx.Clamp(1-float64(at-frameNo)/travel, 0, 1)
	p := rl.Vector2Lerp(from, to, float32(t*t*(3-2*t)))
	rl.SetMousePosition(int(p.X), int(p.Y))
	if frameNo == at {
		a.clickAlert(b.alert)
	}
}
