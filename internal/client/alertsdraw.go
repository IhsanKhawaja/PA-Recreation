package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// alertSound is the cue for each alert kind (soft, quieter than combat).
var alertSound = [alertKinds]sfxID{alertSighted: sfxAlertInfo, alertDamage: sfxAlertWarn, alertLost: sfxAlertLost, alertCommander: sfxAlertInfo, alertNuke: sfxAlertLost, alertTaken: sfxAlertInfo, alertPoint: sfxAlertInfo}

var alertColor = [alertKinds]rl.Color{
	alertSighted:   rl.NewColor(240, 200, 90, 255),
	alertDamage:    rl.NewColor(240, 140, 70, 255),
	alertLost:      rl.NewColor(235, 85, 70, 255),
	alertCommander: rl.NewColor(230, 110, 230, 255),
	alertNuke:      rl.NewColor(255, 60, 40, 255),
	alertTaken:     rl.NewColor(240, 200, 90, 255),
	alertPoint:     rl.NewColor(120, 220, 160, 255),
}

// noteAlerts (AL1) diffs the new snapshot, shows banners and plays the cues.
// The cue volume follows the Effects slider through a.play.
func (a *App) noteAlerts(prev, curr protocol.Snapshot) {
	if a.menuOn() || spectating(curr, localPlayer) { // an eliminated player loses everything at once
		return
	}
	for _, al := range a.alerts.note(prev, curr, localPlayer, a.catalog) {
		a.play(alertSound[al.Kind], 0.7)
	}
}

// resetAlerts forgets the last match: its banners, what was seen in it and the
// rings of its last orders.
func (a *App) resetAlerts() {
	a.alerts, a.alertBoxes, a.pulses, a.points = alertTracker{}, nil, nil, nil
}

// lastAlert is the last-alert key: the camera goes to the newest alert, and when
// it is pressed again to the one before. It says which one that is.
func (a *App) lastAlert() {
	m := &a.marks
	al, ok := a.alerts.back(a.curr.Tick)
	m.note, m.bad, m.end = "No alerts yet", !ok, rl.GetTime()+markNoteLife
	if ok {
		m.note = al.Text
		if s := (a.curr.Tick - al.At) / 20; s >= 60 {
			m.note += fmt.Sprintf(", %d min ago", s/60)
		} else if s >= 5 {
			m.note += fmt.Sprintf(", %d s ago", s)
		}
		a.clickAlert(al)
	}
	a.play(sfxClick, 1)
}

// clickAlert turns the camera to whom al is about, or to where it happened if
// they are dead or out of sight.
func (a *App) clickAlert(al alert) {
	if u := unitWith(a.curr.Units, al.Unit); u != nil && u.Body != 0 {
		al.Body, al.Pos = u.Body, u.Pos
	}
	if al.Body == 0 { // between two bodies
		return
	}
	a.leaveSystemView()
	if al.Body != a.focus {
		a.setFocus(al.Body)
	}
	a.lookAt(al.Pos)
}

// alertBox is a banner on screen.
type alertBox struct {
	screenRect
	lamp  float64 // the beacon's side ends here
	alert alert
}

// alertUnder is the banner a click at p is for, if any. units are the ones on
// screen: where one of the player's own shows under the banner the click selects
// that, except on the beacon. An enemy's there doesn't count: a left click does
// nothing to it, and would only drop the selection.
func (a *App) alertUnder(p screenPt, units []projectedUnit) (alert, bool) {
	for _, b := range a.alertBoxes {
		if b.contains(p) {
			return b.alert, p.X < b.lamp || !ownUnder(units, p)
		}
	}
	return alert{}, false
}

// ownUnder reports whether one of the player's own units shows at p.
func ownUnder(units []projectedUnit, p screenPt) bool {
	return slices.ContainsFunc(units, func(u projectedUnit) bool {
		return u.Visible && u.Owner == localPlayer && u.Screen.dist(p) <= math.Max(u.Radius, minPickRadius)
	})
}

// unitsIn counts the units that show in r.
func unitsIn(units []projectedUnit, r screenRect) (n int) {
	for i := range units {
		if u := &units[i]; u.Visible && u.Screen.X+u.Radius > r.Min.X && u.Screen.X-u.Radius < r.Max.X && u.Screen.Y+u.Radius > r.Min.Y && u.Screen.Y-u.Radius < r.Max.Y {
			n++
		}
	}
	return n
}

// unitsOnScreen is this frame's projected units; none while they aren't what is on screen.
func (a *App) unitsOnScreen() []projectedUnit {
	if a.sys.on || len(a.input.projected) != len(a.units) {
		return nil
	}
	return a.input.projected
}

const (
	alertClear     = 0.72 // how much of a plate goes while units are under it
	alertClearTime = 0.2  // how long that takes, seconds
)

// alertWords splits an alert into what it is about and what happened.
func alertWords(text string) (who, what string) {
	for _, end := range []string{" under attack", " lost"} {
		if w, ok := strings.CutSuffix(text, end); ok {
			return w, strings.TrimSpace(end)
		}
	}
	if head, tail, ok := strings.Cut(text, ": "); ok {
		return tail, head
	}
	return text, ""
}

// drawAlerts draws the alerts as warning plates with a beacon, down the left
// edge: each stays in its place, and fades out over its last second. A click on
// one goes there, also on one that was there a moment ago. A plate with units
// under it turns clear, and clicks on the player's own ones there and boxes drawn
// from there are not the alert's (alertUnder, handleInput).
func (a *App) drawAlerts() {
	a.alertBoxes = a.alertBoxes[:0]
	for _, al := range a.alerts.gone { // first, so before the one that has taken its place
		a.alertBoxes = append(a.alertBoxes, alertBox{screenRect: al.box, alert: al})
	}
	mouse := mousePt()
	for n := range a.alerts.active {
		al := &a.alerts.active[n]
		y := px(132) + float64(al.slot)*px(88)
		age := a.curr.Tick - al.At
		fade := 1.0
		if left := float64(alertLife) - float64(age); left < 20 {
			fade = max(0, left/20)
		}
		who, what := alertWords(al.Text)
		who = strings.ToUpper(who)
		size := armorSize(28)
		tw := max(float64(faceWidth(faceBold, who, size)), float64(faceWidth(faceBody, what, armorSize(23))), px(230))
		box := boxAt(0, y, math.Ceil((px(94)+tw+px(44))/8)*8, px(76))
		al.box = box
		a.alertBoxes = append(a.alertBoxes, alertBox{box, px(90), *al})
		step := a.frameDt / alertClearTime
		if unitsIn(a.unitsOnScreen(), box) == 0 {
			step = -step
		}
		al.clear = mathx.Clamp(al.clear+step, 0, 1)
		p := paintDark
		if al.Body != 0 && box.contains(mouse) {
			p = paintSteel
			touch(boxAt(0, float64(100*(1+al.slot)), 0, 0)) // it slides and fades
		}
		see := rl.Fade(rl.White, float32(fade))
		col := rl.Fade(alertColor[al.Kind], float32(fade))
		armorPlate(boxAt(-px(10), y, box.Max.X+px(10), px(76)), shapeRight, p, 26, 12, rl.Fade(rl.White, float32(fade*(1-alertClear*al.clear))))
		c := rl.NewVector2(float32(px(48)), float32(y+px(38)))
		beat := float32(0.75 + 0.25*math.Cos(float64(age)*0.5)) // the beacon turns
		glowDot(c, float32(px(84)), rl.Fade(col, 0.55*beat*float32(fade)))
		rl.DrawCircleV(c, float32(px(24)), rl.Fade(rl.NewColor(18, 21, 25, 255), float32(fade)))
		rl.DrawCircleV(c, float32(px(18)), col)
		glowDot(rl.NewVector2(c.X-float32(px(5)), c.Y-float32(px(6))), float32(px(15)), rl.Fade(rl.White, 0.9*beat*float32(fade)))
		x := px(94)
		if what == "" {
			stamp(faceBold, who, x, y+px(39), 28, see, alignLeft)
		} else {
			stamp(faceBold, who, x, y+px(27), 28, see, alignLeft)
			stamp(faceBody, strings.ToUpper(what[:1])+what[1:], x, y+px(54), 23, rl.Fade(mixColor(alertColor[al.Kind], rl.White, 0.35), float32(fade)), alignLeft)
		}
	}
}

// mixColor is a, t of the way to b.
func mixColor(a, b rl.Color, t float64) rl.Color {
	m := mix3([3]float64{float64(a.R), float64(a.G), float64(a.B)}, [3]float64{float64(b.R), float64(b.G), float64(b.B)}, t)
	return rl.NewColor(uint8(m[0]), uint8(m[1]), uint8(m[2]), a.A)
}
