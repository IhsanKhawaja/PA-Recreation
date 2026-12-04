package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// alertSound is the cue for each alert kind (soft, quieter than combat).
var alertSound = [alertKinds]sfxID{alertSighted: sfxAlertInfo, alertDamage: sfxAlertWarn, alertLost: sfxAlertLost, alertCommander: sfxAlertInfo}

var alertColor = [alertKinds]rl.Color{
	alertSighted:   rl.NewColor(240, 200, 90, 255),
	alertDamage:    rl.NewColor(240, 140, 70, 255),
	alertLost:      rl.NewColor(235, 85, 70, 255),
	alertCommander: rl.NewColor(230, 110, 230, 255),
}

// noteAlerts (AL1) diffs the new snapshot, shows banners and plays the cues.
// The cue volume follows the Effects slider through a.play.
func (a *App) noteAlerts(prev, curr protocol.Snapshot) {
	if a.menuOn() {
		return
	}
	name := func(d protocol.DefID) string {
		if i, ok := a.catalog[d]; ok {
			return i.Name
		}
		return string(d)
	}
	for _, al := range a.alerts.note(prev, curr, localPlayer, name) {
		a.play(alertSound[al.Kind], 0.7)
	}
}

// drawAlerts draws the banners stacked at the top center, newest at the top
// and fading out over their last second.
func (a *App) drawAlerts() {
	const size, pad, gap, y0 = 18, 8, 4, 84
	w := rl.GetScreenWidth()
	y := int32(y0)
	for n := len(a.alerts.active) - 1; n >= 0; n-- {
		al := a.alerts.active[n]
		age := a.curr.Tick - al.At
		fade := 1.0
		if left := float64(alertLife) - float64(age); left < 20 {
			fade = max(0, left/20)
		}
		tw := rl.MeasureText(al.Text, size)
		bw, bh := tw+2*pad+10, int32(size+2*pad)
		x := (int32(w) - bw) / 2
		rl.DrawRectangle(x, y, bw, bh, rl.Fade(rl.NewColor(15, 18, 24, 255), float32(0.82*fade)))
		rl.DrawRectangle(x, y, 5, bh, rl.Fade(alertColor[al.Kind], float32(fade)))
		rl.DrawText(al.Text, x+pad+10, y+pad, size, rl.Fade(rl.RayWhite, float32(fade)))
		y += bh + gap
	}
}
