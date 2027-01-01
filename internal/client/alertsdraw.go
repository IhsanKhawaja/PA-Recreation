package client

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// alertSound is the cue for each alert kind (soft, quieter than combat).
var alertSound = [alertKinds]sfxID{alertSighted: sfxAlertInfo, alertDamage: sfxAlertWarn, alertLost: sfxAlertLost, alertCommander: sfxAlertInfo, alertNuke: sfxAlertLost, alertTaken: sfxAlertInfo, alertPoint: sfxPing, alertOrbit: sfxAlertWarn, alertArmy: sfxAlertLost, alertOwnCommander: sfxAlertLost, alertReady: sfxAlertInfo, alertFleet: sfxAlertLost, alertAlly: sfxAlertInfo, alertAllyCommander: sfxAlertWarn, alertPush: sfxAlertInfo, alertOut: sfxAlertInfo, alertComing: sfxAlertWarn, alertBreaker: sfxAlertLost, alertLaunch: sfxAlertWarn, alertBounty: sfxAlertInfo, alertPact: sfxAlertInfo, alertAsteroid: sfxAlertInfo}

var alertColor = [alertKinds]rl.Color{
	alertSighted:   rl.NewColor(240, 200, 90, 255),
	alertDamage:    rl.NewColor(240, 140, 70, 255),
	alertLost:      rl.NewColor(235, 85, 70, 255),
	alertCommander: rl.NewColor(230, 110, 230, 255),
	alertNuke:      rl.NewColor(255, 60, 40, 255),
	alertTaken:     rl.NewColor(240, 200, 90, 255),
	alertPoint:     rl.NewColor(120, 220, 160, 255),
	alertOrbit:     rl.NewColor(240, 140, 70, 255),
	alertComing:    rl.NewColor(240, 140, 70, 255),
	alertArmy:      rl.NewColor(255, 60, 40, 255),
	alertBreaker:   rl.NewColor(255, 92, 30, 255),
	alertLaunch:    rl.NewColor(240, 140, 70, 255),

	alertOwnCommander: rl.NewColor(255, 60, 40, 255),
	alertFleet:        rl.NewColor(255, 60, 40, 255),
	alertReady:        rl.NewColor(120, 220, 160, 255),

	alertAlly:          rl.NewColor(240, 140, 70, 255),
	alertAllyCommander: rl.NewColor(235, 85, 70, 255),
	alertPush:          rl.NewColor(120, 220, 160, 255),
	alertOut:           rl.NewColor(230, 110, 230, 255),
	alertBounty:        rl.NewColor(120, 220, 160, 255),
	alertPact:          rl.NewColor(120, 220, 160, 255),
	alertAsteroid:      rl.NewColor(214, 190, 150, 255),
}

// noteAlerts (AL1) diffs the new snapshot, shows banners and plays the cues.
// The cue volume follows the Effects slider through a.play.
func (a *App) noteAlerts(prev, curr protocol.Snapshot) {
	if a.menuOn() || spectating(curr, localPlayer) { // an eliminated player loses everything at once
		a.alerts.expire(curr.Tick) // but still sees pings (ping.go)
		return
	}
	for _, al := range a.alerts.note(prev, curr, localPlayer, a.catalog) {
		a.play(alertSound[al.Kind], 0.7)
		if a.ownTempo() && a.tempo.calm(al.Kind) {
			a.marks.note, a.marks.bad, a.marks.end = "The match goes at 1x again: "+al.Text, false, rl.GetTime()+2*markNoteLife
		}
	}
}

// resetAlerts forgets the last match: its banners, what was seen in it and the
// rings of its last orders.
func (a *App) resetAlerts() {
	a.alerts, a.alertBoxes, a.pulses, a.points, a.ping.tiles = alertTracker{}, nil, nil, nil, nil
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
	if al.Kind == alertBounty || al.Kind == alertPact { // of no place
		return
	}
	if al.Body == 0 { // between two bodies
		if !a.sys.on {
			a.setSystemView(true)
		}
		return
	}
	if al.Kind.fight() { // Titans flies to a fight on the planet in view and cuts to everything else
		a.flyTo(al.Body, al.Pos)
		return
	}
	a.jumpTo(al.Body, al.Pos)
}

// fight reports whether k is about shooting that goes on.
func (k alertKind) fight() bool {
	switch k {
	case alertDamage, alertLost, alertArmy, alertOwnCommander, alertFleet, alertAlly, alertAllyCommander, alertPush:
		return true
	}
	return false
}

// alertBox is a banner on screen.
type alertBox struct {
	screenRect
	alert alert
}

// alertUnder is the banner at p, if any. A click there is for the banner, whatever
// units are under it.
func (a *App) alertUnder(p screenPt) (alert, bool) {
	for _, b := range a.alertBoxes {
		if b.contains(p) {
			return b.alert, true
		}
	}
	return alert{}, false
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
	alertClear     = 0.35 // how much of the shade goes while units are under it: their marks still show, and the words stay readable
	alertClearTime = 0.2  // how long that takes, seconds
)

// alertWords splits an alert into what it is about and what happened.
func alertWords(text string) (who, what string) {
	for _, end := range []string{" under attack", " lost", " ready", " hit by a falling rocket"} {
		if w, ok := strings.CutSuffix(text, end); ok {
			return w, strings.TrimSpace(end)
		}
	}
	if head, tail, ok := strings.Cut(text, " Worldbreaker, "); ok {
		return head + " Worldbreaker", tail
	}
	if head, tail, ok := strings.Cut(text, ": "); ok {
		return tail, head
	}
	return text, ""
}

// alertPlace adds to what, the second line of al's banner, what only the present can say:
// when a missile lands, and on which planet it happens if that isn't the one on screen.
func (a *App) alertPlace(al *alert, what string) string {
	if p := missileWith(&a.curr, al.missile); p != nil {
		return landsText(p.Eta, a.cfg.TickRate)
	}
	if al.Kind == alertComing {
		if eta := firstThere(&a.curr, al.bound, localPlayer); eta > 0 {
			what += fmt.Sprintf(", %d s", (eta+a.cfg.TickRate-1)/max(a.cfg.TickRate, 1))
		}
		return what
	}
	if al.Body == 0 || len(a.curr.Bodies) < 2 || al.Body == a.focus && !a.sys.on || al.Kind == alertNuke || al.Kind == alertBreaker || al.Kind == alertLaunch || al.Kind == alertAsteroid {
		return what
	}
	return strings.TrimSpace(what + " on " + bodyLabel(al.Body, a.curr))
}

// alertLeft is where a banner from y down to foot begins: at the left edge, or beside
// the build menu or the factory panel where one of them reaches up that far.
func alertLeft(y, foot float64, pods []screenRect) float64 {
	left := 0.0
	for _, p := range pods {
		if p.Min.X <= 0 && y < p.Max.Y && foot > p.Min.Y-px(44) { // with the tabs over it
			left = max(left, p.Max.X)
		}
	}
	return left
}

// drawAlerts draws the alerts as lines of text beside a bar of light, down the left
// edge: each stays in its place, and fades out over its last second. A click on
// one goes there, also on one that was there a moment ago. One with units
// under it turns clear, and a box can be drawn from there as from anywhere.
func (a *App) drawAlerts() {
	a.alertBoxes = a.alertBoxes[:0]
	for _, al := range a.alerts.gone { // first, so before the one that has taken its place
		a.alertBoxes = append(a.alertBoxes, alertBox{screenRect: al.box, alert: al})
	}
	mouse, top := mousePt(), a.alertsTop()
	for n := range a.alerts.active {
		al := &a.alerts.active[n]
		y := top + float64(al.slot)*px(88)
		age := a.curr.Tick - al.At
		fade := 1.0
		if left := float64(alertLife) - float64(age); left < alertFade {
			fade = max(0, left/alertFade)
		}
		who, what := alertWords(al.Text)
		what = a.alertPlace(al, what)
		who = andMore(capital(who), al.more)
		size := visorSize(28)
		tw := max(float64(faceWidth(faceBold, who, size)), float64(faceWidth(faceBody, what, visorSize(23))), px(230))
		left := alertLeft(y, y+px(76), a.input.pods)
		box := boxAt(left, y, math.Ceil((px(40)+tw+px(44))/8)*8, px(76))
		al.box = box
		a.alertBoxes = append(a.alertBoxes, alertBox{box, *al})
		step := a.frameDt / alertClearTime
		if unitsIn(a.unitsOnScreen(), box) == 0 {
			step = -step
		}
		al.clear = mathx.Clamp(al.clear+step, 0, 1)
		if box.contains(mouse) {
			touch(boxAt(0, float64(100*(1+al.slot)), 0, 0)) // it slides and fades
		}
		see, hue := rl.Fade(visorText, float32(fade)), alertColor[al.Kind]
		col := rl.Fade(mixColor(hue, rl.White, 0.12), float32(fade))
		shade := glass{soft: int32(px(54)), inset: int32(px(6)), fill: 206, tint: glassInk}
		if box.contains(mouse) {
			shade.fill = 236
		}
		drawGlass(shade, boxAt(left-px(60), y+px(8), box.Max.X-left+px(12), px(60)), rl.Fade(rl.White, float32(fade*(1-alertClear*al.clear))))
		beat := float32(0.75 + 0.25*math.Cos(float64(a.curr.Tick)*0.5)) // the light beats
		visorBar(boxAt(left+px(20), y+px(12), math.Max(px(5), 3), px(52)), rl.Fade(col, beat*float32(fade)))
		x := left + px(40)
		if what == "" {
			stamp(faceBold, who, x, y+px(39), 28, see, alignLeft)
		} else {
			stamp(faceBold, who, x, y+px(27), 28, see, alignLeft)
			stamp(faceBody, strings.ToUpper(what[:1])+what[1:], x, y+px(54), 23, rl.Fade(mixColor(hue, rl.White, 0.35), float32(fade)), alignLeft)
		}
	}
}

// capital is s with a large first letter.
func capital(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// mixColor is a, t of the way to b.
func mixColor(a, b rl.Color, t float64) rl.Color {
	m := mix3([3]float64{float64(a.R), float64(a.G), float64(a.B)}, [3]float64{float64(b.R), float64(b.G), float64(b.B)}, t)
	return rl.NewColor(uint8(m[0]), uint8(m[1]), uint8(m[2]), a.A)
}
