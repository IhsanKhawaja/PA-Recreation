package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// What a match with other people shows while it runs: who has left, why it
// stands still, and that it is over when the connection is.

// canRestart reports whether this match can begin again: not one with others.
func (a *App) canRestart() bool {
	return (a.cfg.Restart != nil || a.tut.on) && a.net == nil && !watching && !a.war.won // a match of the war is won once
}

// pauseItems are the pause menu's buttons for this match.
func (a *App) pauseItems() []pauseItem {
	if s := a.net; s != nil {
		return onlinePauseItems(s.net.Status().Paused != "", a.curr.GameOver || s.broke != "")
	}
	items := pauseItems(a.canRestart(), a.rec != nil && !a.curr.Landing.On && a.matchesDir() != "", a.cfg.Replay != nil && !a.tut.on)
	if a.tut.on {
		for i := range items {
			switch items[i].id {
			case pauseRestart:
				items[i].label = "Restart Lesson"
			case pauseMainMenu:
				items[i].label = "Leave Lesson"
			}
		}
	}
	return items
}

// pauseHead is the pause menu's title and the line under it.
func (s *session) pauseHead(key string) (head, line string) {
	switch {
	case s.net.Status().Paused != "":
		return "PAUSED", pausedBy(s.net.Status().Paused) + " paused the match for everybody"
	case s.host != nil:
		return "MENU", hostLeaves(s.host.Heir()) + "  " + key + ": back"
	}
	return "MENU", "The match goes on. Your army is lost when you leave.  " + key + ": back"
}

// hostLeaves is what happens when the host leaves now: whose computer takes
// over, and who can't go along.
func hostLeaves(heir string, without []string) string {
	switch {
	case heir == "":
		return "The match goes on. Your army is lost when you leave."
	case len(without) > 0:
		return "When you leave, " + heir + "'s computer keeps the match going, but it can't reach " + listed(without) + "."
	}
	return "When you leave, your army is lost and " + heir + "'s computer keeps the match going."
}

// drawOnline draws the banners.
func (a *App) drawOnline() {
	s := a.net
	if s == nil || !s.began {
		return
	}
	sw, sh := int32(winW()), int32(winH())
	y := int32(px(112))
	if a.curr.Landing.On {
		y = int32(px(78)) + 124 // under its banner
	}
	line := func(text string, size int32, col rl.Color) {
		w := measureText(text, size)
		visorNote(boxAt(float64(sw/2-w/2-26), float64(y), float64(w+52), float64(size+20)), rl.White)
		drawText(text, sw/2-w/2, y+10, size, col)
		y += size + 26
	}
	_, over := gameOverFor(a.curr, localPlayer)
	why := s.waitingFor()
	if a.exactTiming() && s.net.Status().Paused == "" {
		why = "" // a recording is slow, and everybody waits for it
	}
	switch {
	case s.broke != "" && !over:
		rl.DrawRectangle(0, 0, sw+1, sh+1, rl.NewColor(0, 0, 0, 120))
		y = sh/2 - 60
		line(s.broke, 26, rl.RayWhite)
		if a.cfg.MenuBackground != nil && !a.pause.open() {
			a.menuButton(sw/2-140, y+10, 280, 44, "Return to menu", maReturn, false)
		}
		return
	case why != "" && s.broke == "" && !a.curr.GameOver:
		if s.net.Status().Paused != "" {
			why += "  " + keyName(a.keys.Key(ActMenu)) + ": menu"
		}
		line(why, 22, visorWarm)
	}
	for _, n := range s.news {
		col := n.col
		if col.A == 0 {
			col = rl.RayWhite
		}
		line(n.text, 20, col)
	}
	a.drawChat(sw, y)
}
