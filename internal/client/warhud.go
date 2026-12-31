package client

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// What a match of the war shows of its mission: a plate at the top right with the
// aim and how far it is, and marks on the buildings that it is about.

// warHUD is the plate's state.
type warHUD struct {
	shown bool       // this frame
	open  bool       // with what is different in this match, not only the aim
	held  bool       // the player has opened or closed it, so it stays that way
	from  uint64     // the tick after landing at which the plate was first there
	box   screenRect // where it is
	told  int        // of the clock's cues, how many the player has had
}

const (
	warWide     = 470.0 // design pixels
	warOpenFor  = 45.0  // seconds the whole plate shows at the beginning
	clockUrgent = 120.0 // seconds left that turn a clock red
)

// warClock is what is left of the mission's time in seconds, and what it runs to.
// ok is false for a mission without one, and once it has run down.
func (a *App) warClock() (left float64, what string, ok bool) {
	m := a.war.match.Plan.Match()
	if m.Minutes == 0 {
		return 0, "", false
	}
	left = m.Minutes*60 - float64(a.curr.Tick)/float64(max(a.cfg.TickRate, 1))
	what = "to hold out"
	if m.Goal == war.Targets {
		if what = "until it launches"; left <= 0 && left > -war.AimTime {
			return left + war.AimTime, "It aims at your commander: walk away!", a.targetsLeft() > 0
		}
	}
	return left, what, left > 0
}

// warCues sounds and opens the plate when the clock gets short, and again when it
// has run down on the player.
func (a *App) warCues() {
	h := &a.war.hud
	left, _, ok := a.warClock()
	if !ok || watching {
		return
	}
	at := 0
	if a.war.match.Plan.Match().Goal == war.Targets {
		if left < clockUrgent {
			at = 1
		}
		if float64(a.curr.Tick) >= a.war.match.Plan.Match().Minutes*1200 {
			at = 2
		}
	}
	if at > h.told {
		h.told, h.open, h.held = at, true, true
		a.tempo.calm(alertNuke)
		a.play(sfxAlertWarn, 1)
	}
}

// secondsText is t as minutes and seconds, a second that has begun counted whole.
func secondsText(t float64) string {
	s := int(math.Ceil(t))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// warInput handles a click on the plate. It reports whether there was one.
func (a *App) warInput() bool {
	h := &a.war.hud
	if a.war.match == nil || !h.shown || !rl.IsMouseButtonPressed(rl.MouseButtonLeft) || !h.box.contains(mousePt()) {
		return false
	}
	h.open, h.held = !h.open, true
	a.play(sfxClick, 1)
	return true
}

// drawWarPanel draws the plate and notes where it is.
func (a *App) drawWarPanel() {
	h := &a.war.hud
	h.shown = false
	if a.war.match == nil || a.pause.open() || a.curr.GameOver {
		return
	}
	h.shown = true
	if a.curr.Landing.On || h.from == 0 {
		h.from = a.curr.Tick + 1
	}
	if !h.held && float64(a.curr.Tick)-float64(h.from) > warOpenFor*float64(a.cfg.TickRate) {
		h.open = false
	}
	a.warCues()
	plan := a.war.match.Plan
	m := plan.Match()
	wide, pad := px(warWide), px(26)
	x0, y0 := float64(rl.GetScreenWidth())-wide, px(lessonTop)
	if a.curr.Landing.On {
		y0 = px(78) + 120 // below the landing's own plate, which reaches this far to the side in a small window
	}
	x, w := x0+pad+px(8), wide-2*pad-px(14)
	text := func(s string) []piece { return []piece{{text: s}} }

	const vAim, vText = 29.0, 25.0
	left, what, clock := a.warClock()
	yAim := y0 + px(50)
	hAim := flow(text(m.Aim), 0, 0, w, vAim, visorText, false)
	y := yAim + hAim + px(6)
	yClock := y
	if clock {
		y += px(48)
	}
	yTargets := y
	if m.Goal == war.Targets && len(a.war.match.Targets) > 1 {
		y += px(30)*float64(len(a.war.match.Targets)) + px(4)
	}
	yText := y + px(4)
	about := m.Story + " " + m.Rule
	if h.open {
		y = yText + flow(text(about), 0, 0, w, vText, visorDim, false)
	}
	h.box = screenRect{Min: screenPt{x0, y0}, Max: screenPt{x0 + wide + px(10), y + px(16)}}
	visorSheet(h.box)
	stamp(faceBold, fmt.Sprintf("MATCH %d OF %d   %s", plan.Mission+1, len(war.Missions), strings.ToUpper(m.Title)), x+px(8), y0+px(27), 21, visorWarm, alignLeft)
	hot := h.box.contains(mousePt())
	col := visorDim
	if hot {
		touch(h.box)
		col = rl.White
	}
	stamp(faceBold, pickS(h.open, "Less", "More"), x+w, y0+px(27), 21, col, alignRight)
	flow(text(m.Aim), x, yAim, w, vAim, visorText, true)
	if clock {
		c := visorGood
		if left < clockUrgent == (m.Goal == war.Targets) {
			c = visorWarm
		}
		if left < clockUrgent && m.Goal == war.Targets {
			c = visorWarn
		}
		size := visorSize(38)
		t := secondsText(left)
		shadowText(faceBold, t, int32(x), int32(yClock), size, c)
		shadowText(faceBody, what, int32(x)+faceWidth(faceBold, t, size)+int32(px(12)), int32(yClock+px(11)), visorSize(24), visorDim)
	}
	if m.Goal == war.Targets && len(a.war.match.Targets) > 1 {
		for i, t := range a.war.match.Targets {
			at := yTargets + float64(i)*px(30)
			c := rl.NewVector2(float32(x+px(11)), float32(at+px(12)))
			col := visorDim
			if a.war.sim.Stands(i) {
				softRing(c, float32(px(8)), 1.6, visorWarm)
				col = visorText
			} else {
				drawTick(c, float32(px(9)), visorGood)
			}
			shadowText(faceBody, t.Name, int32(x+px(30)), int32(at), visorSize(24), col)
		}
	}
	if h.open {
		flow(text(about), x, yText, w, vText, visorDim, true)
	}
}

func pickS(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

// ---------------------------------------------------------------- the marks

var warDecals decalBatch

// drawWarGround paints a ring around each target on the planet in view (3D pass).
func (a *App) drawWarGround(alpha float64) {
	if a.war.match == nil || a.curr.GameOver {
		return
	}
	b := &warDecals
	b.reset()
	cam := a.camView().Pos
	for i, t := range a.war.match.Targets {
		if t.Body != a.focus || !a.war.sim.Stands(i) {
			continue
		}
		origin := a.bodyPos(t.Body, alpha)
		b.ring(a.surfaceOf(t.Body), origin, t.Pos, 27, decalWidth(cam.Dist(origin.Add(t.Pos)), 3, 0.8), 56, visorWarm)
	}
	b.draw(cam)
}

// drawWarMarks names the targets that are on the screen, and points the way to
// those that aren't while the plate is open (2D pass).
func (a *App) drawWarMarks() {
	if a.war.match == nil || a.curr.GameOver || a.pause.open() || a.sys.on {
		return
	}
	away := false
	for i, t := range a.war.match.Targets {
		if t.Body != a.focus || !a.war.sim.Stands(i) {
			continue
		}
		p := pointer{kind: ptGround, body: t.Body, pos: t.Pos}
		at, ok := a.lessonPlace(t.Body, t.Pos.Add(t.Pos.Norm().Scale(20)))
		if ok {
			s := px(9)
			at.Y -= px(24)
			c := rl.NewVector2(float32(at.X), float32(at.Y))
			rl.DrawPoly(c, 4, float32(s)+2.5, 0, rl.NewColor(0, 0, 0, 170))
			rl.DrawPoly(c, 4, float32(s), 0, visorWarm)
			size := visorSize(25)
			w := faceWidth(faceBold, t.Name, size)
			x, y := int32(at.X)-w/2, int32(at.Y-s)-size-int32(px(8))
			visorNote(boxAt(float64(x), float64(y), float64(w), float64(size)), rl.White) // over lava too
			shadowText(faceBold, t.Name, x, y, size, visorWarm)
		} else if a.war.hud.open && !away && !a.curr.Landing.On {
			a.drawAwayArrow(p, t.Name)
			away = true
		}
	}
}
