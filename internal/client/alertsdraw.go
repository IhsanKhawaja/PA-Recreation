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
	if a.menuOn() || spectating(curr, localPlayer) { // an eliminated player loses everything at once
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

// resetAlerts forgets the last match: its banners, what was seen in it and the
// rings of its last orders.
func (a *App) resetAlerts() {
	a.alerts, a.alertBoxes, a.pulses = alertTracker{}, nil, nil
}

// clickAlert turns the camera to where al happened.
func (a *App) clickAlert(al alert) {
	if al.Body == 0 { // between two bodies
		return
	}
	a.leaveSystemView()
	if al.Body != a.focus {
		a.setFocus(al.Body)
	}
	a.cam.Dir = vec(al.Pos.Norm())
	a.cam.orthonormalize()
	a.play(sfxClick, 1)
}

// alertBox is a banner on screen.
type alertBox struct {
	screenRect
	alert alert
}

// alertUnder is the banner drawn under p, if any.
func (a *App) alertUnder(p screenPt) (alert, bool) {
	for _, b := range a.alertBoxes {
		if b.contains(p) {
			return b.alert, true
		}
	}
	return alert{}, false
}

// drawAlerts draws the banners stacked at the top center, newest at the top
// and fading out over their last second. A click on one goes there.
func (a *App) drawAlerts() {
	const size, pad, gap, y0 = 18, 8, 4, 84
	w := rl.GetScreenWidth()
	y := int32(y0)
	a.alertBoxes = a.alertBoxes[:0]
	mouse := mousePt()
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
		box := screenRect{Min: screenPt{float64(x), float64(y)}, Max: screenPt{float64(x + bw), float64(y + bh)}}
		a.alertBoxes = append(a.alertBoxes, alertBox{box, al})
		back := rl.NewColor(15, 18, 24, 255)
		if al.Body != 0 && box.contains(mouse) {
			back = rl.NewColor(50, 60, 80, 255)
		}
		rl.DrawRectangle(x, y, bw, bh, rl.Fade(back, float32(0.82*fade)))
		rl.DrawRectangle(x, y, 5, bh, rl.Fade(alertColor[al.Kind], float32(fade)))
		rl.DrawText(al.Text, x+pad+10, y+pad, size, rl.Fade(rl.RayWhite, float32(fade)))
		y += bh + gap
	}
}
