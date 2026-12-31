package client

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The tutorial in the main menu: the list of lessons, and the card that offers
// them to somebody who starts the game for the first time.

// lessonList is the list's widgets: one row per lesson, and Back.
type lessonList struct {
	focus focusRing
	rows  []wRect
	back  Button
}

// openLessons shows the list, on the lesson to play next.
func (a *App) openLessons() {
	if a.cfg.Lesson == nil {
		return
	}
	if a.menu.top() != mmTutorial {
		a.menu.push(mmTutorial)
	}
	a.tut.list = lessonList{focus: newFocusRing(len(lessons) + 1), back: Button{Label: "Back"}}
	a.tut.list.focus.Cur = nextLesson(a.settings.Tutorial.Done, a.tut.run)
}

// nextLesson is the lesson to suggest: the one the player has left, or the first
// that isn't done.
func nextLesson(done []string, left *lessonRun) int {
	if left != nil {
		return left.n
	}
	for i := range lessons {
		if !slices.Contains(done, lessons[i].id) {
			return i
		}
	}
	return 0
}

// update runs one frame of the list's input: the row picked (-1 = none), or Back.
func (l *lessonList) update(in wInput) (row int, back bool) {
	row = -1
	if in.key(wkDown) {
		in.Keys = append(in.Keys, wkTab)
	}
	if in.key(wkUp) {
		in.Keys = append(in.Keys, wkBackTab)
	}
	l.focus.Update(in)
	for i, r := range l.rows {
		if r.contains(in.MouseX, in.MouseY) && in.Pressed {
			row = i
		}
	}
	if row < 0 && l.focus.Cur >= 0 && l.focus.Cur < len(l.rows) && in.key(wkEnter) {
		row = l.focus.Cur
	}
	return row, l.back.Update(in, l.focus.Cur == len(l.rows)).Fired
}

// layout places the list on a sw × sh screen.
func (l *lessonList) layout(sw, sh int32) (panel wRect) {
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	w, h, gap, pad := 860*k, 70*k, 10*k, 26*k
	panel = wRect{float32(sw)/2 - w/2, float32(sh)/5 + 84*k, w, 2*pad + float32(len(lessons))*(h+gap) - gap}
	l.rows = l.rows[:0]
	for i := range lessons {
		l.rows = append(l.rows, wRect{panel.X + pad, panel.Y + pad + float32(i)*(h+gap), w - 2*pad, h})
	}
	l.back.R = wRect{float32(sw)/2 - 140, panel.Y + panel.H + 20*k, 280, max(56*k, 40)}
	return panel
}

// drawLessons updates and draws the list.
func (a *App) drawLessons(sw, sh int32) {
	l := &a.tut.list
	panel := l.layout(sw, sh)
	row, back := l.update(readWInput())
	if row >= 0 {
		a.menu.action, a.menu.lesson = maLesson, row
	} else if back {
		a.menu.action = maBack
	}
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	drawMenuPanel(panel)
	next := nextLesson(a.settings.Tutorial.Done, a.tut.run)
	for i, r := range l.rows {
		done := slices.Contains(a.settings.Tutorial.Done, lessons[i].id)
		hot := wHot(r)
		uiKey(r.screen(), keyState{hot: hot, focus: l.focus.Cur == i})
		mid := r.Y + r.H/2
		c := rl.NewVector2(r.X+52*k, mid)
		if done {
			glowDot(c, 34*k, rl.Fade(lightCol, 0.35))
			drawTick(c, 22*k, lightCol)
		} else {
			edge := float32(0.45)
			if i == next {
				edge = 1
				glowDot(c, 38*k, rl.Fade(lightCol, 0.4))
			}
			softRing(c, 22*k, 1.6, rl.Fade(lightCol, edge))
			textMid(faceWide, fmt.Sprint(i+1), int32(c.X), int32(mid)-int32(22*k)*47/100, max(int32(22*k), 12), lightText)
		}
		big, small := max(int32(27*k), 15), max(int32(23*k), 14)
		faceText(faceWide, lessons[i].title, int32(r.X+100*k), int32(mid)-big*47/100, big, lightText)
		note, col := fmt.Sprintf("%d min", lessons[i].minutes), lightDim
		if run := a.tut.run; run != nil && run.n == i {
			at, of := run.place()
			note, col = fmt.Sprintf("Step %d of %d", at, of), lightCol
		}
		textRight(faceBody, note, int32(r.X+r.W-26*k), int32(mid)-small*47/100, small, col)
	}
	drawButtonW(&l.back, l.focus.Cur == len(l.rows))
}

// place is the step at hand as the player counts them.
func (r *lessonRun) place() (at, of int) {
	for i, s := range r.lesson().steps {
		if s.given && i != r.step {
			continue
		}
		of++
		if i <= r.step {
			at = of
		}
	}
	return at, of
}

// ---------------------------------------------------------------- the offer

// answerOffer stops the main menu from suggesting the tutorial.
func (a *App) answerOffer() {
	if a.settings.Tutorial.Offer {
		a.changeSettings(func(s *Settings) { s.Tutorial.Offer = false })
	}
}

// offerRects are the card and its two buttons, with room for lines of text under its title.
func offerRects(sw, sh float32, lines int) (card, yes, no wRect) {
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	w, h := 600*k, (172+32*float32(lines))*k
	card = wRect{sw - w - 56*k, sh - h - 88*k, w, h}
	bw, bh := (w-3*30*k)/2, 58*k
	yes = wRect{card.X + 30*k, card.Y + h - bh - 28*k, bw, bh}
	no = yes
	no.X += bw + 30*k
	return card, yes, no
}

// drawOffer draws the card on the main menu, and returns what was pressed.
func (a *App) drawOffer() menuAction {
	if !a.settings.Tutorial.Offer || a.cfg.Lesson == nil {
		return maNone
	}
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	card, yes, no := offerRects(sw, sh, 0)
	drawMenuPanel(card)
	faceText(faceWide, "New here?", int32(card.X+30*k), int32(card.Y+30*k), max(int32(28*k), 16), lightCol)
	pressed := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	act := maNone
	for i, b := range []wRect{yes, no} {
		hot := wHot(b)
		uiButton(b.screen(), [2]string{"Tutorial", "Not now"}[i], max(int32(24*k), 15), keyState{hot: hot, focus: i == 0})
		if hot && pressed {
			act = [2]menuAction{maLesson, maNoOffer}[i]
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) && a.menu.focus.Cur < 0 { // Tutorial is lit, unless the keyboard is on an entry
		act = maLesson
	}
	if act == maLesson {
		a.menu.lesson = 0
	}
	return act
}

// demoLists opens one of these screens for a screenshot (Config.DemoMenu): "tutorial" (the
// lessons), "saves" (the saved matches), "main-new" (the main menu with the offer) or
// "lesson" (the second lesson).
func (a *App) demoLists(demo string) {
	switch demo {
	case "tutorial":
		a.openLessons()
	case "saves":
		a.openSaves()
	case "main-new":
		a.settings.Tutorial.Offer = true
	case "lesson":
		a.menu.action, a.menu.lesson = maLesson, 1
	}
}
