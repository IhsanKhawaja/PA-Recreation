package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Chat in a match with other people (NET-3). Enter opens a
// line to write in, Enter sends it, Tab switches between allies and everybody.
// Showing a place is in ping.go.

// chatLine is the line being written.
type chatLine struct {
	on   bool
	all  bool // to everybody, not only allies
	text string
}

const (
	chatTime = 14 // seconds a line of chat stays
	newsMost = 6  // lines of it and news at once
)

// hasAllies reports whether anybody else in the match is on the local team.
func hasAllies(s *protocol.Snapshot) bool { return alliesOf(s, localPlayer) }

// alliesOf reports whether anybody else is on player me's.
func alliesOf(s *protocol.Snapshot, me protocol.PlayerID) bool {
	for _, p := range s.Players {
		if p.ID != me && allied(p.ID, me) {
			return true
		}
	}
	return false
}

// hasMates is hasAllies, or that others play the local army too (shared.go).
func hasMates(s *protocol.Snapshot) bool { return partners() > 0 || hasAllies(s) }

// canChat reports whether a line can be written now. While landing Enter picks
// the spot.
func (a *App) canChat() bool {
	_, online := a.onlineSim()
	return online && a.net.broke == "" && !a.curr.Landing.On && !a.pause.open() && !a.input.del.open()
}

// chatKey takes key k if it is for the chat or a ping.
func (a *App) chatKey(k int32) bool {
	if !a.canChat() {
		return a.pingKey(k)
	}
	c := &a.net.chat
	enter := k == rl.KeyEnter || k == rl.KeyKpEnter
	if !c.on {
		switch {
		case enter && !a.curr.GameOver:
			*c, a.ping.armed = chatLine{on: true, all: watching || !hasMates(&a.curr)}, false
		default:
			return a.pingKey(k)
		}
		return true
	}
	switch {
	case enter:
		a.net.net.Say(netplay.Say{Text: c.text, Allies: !c.all})
		*c = chatLine{}
	case k == rl.KeyEscape:
		*c = chatLine{}
	case k == rl.KeyTab:
		c.all = !c.all || watching || !hasMates(&a.curr)
	}
	return true // the rest is text, or nothing
}

// chatFrame takes what is typed this frame and what the others have said.
func (a *App) chatFrame() {
	if c := &a.net.chat; c.on {
		if !a.canChat() {
			*c = chatLine{}
		} else {
			c.text = typed(c.text, netplay.MaxText, func(r rune) bool { return r >= ' ' && r <= 'ÿ' && r != 127 })
		}
	}
	if s := a.net; !s.toldKeys && !a.curr.Landing.On && a.canPing() {
		s.toldKeys = true
		// Not G: the commander is selected now, and there G picks the AA Turret (letterBuilds).
		s.tell(newsLine{text: keyName(a.keys.Key(ActPoint)) + ": ping   Enter: chat", left: 2 * newsTime})
	}
	for _, s := range a.net.net.Said() {
		a.hear(s)
	}
	a.pointFrame()
}

// hear shows what somebody said, if it is for this player.
func (a *App) hear(s netplay.Say) {
	mine := s.Player == localPerson && !watching && !s.Watch
	s.Player = netplay.ArmyOf(people, s.Player)
	out := s.Body != 0 && spectating(a.curr, localPlayer) // whoever is out sees every ping, as in Titans
	if s.Allies && !allied(s.Player, localPlayer) && !out {
		return
	}
	if s.Body != 0 {
		a.showPoint(s, mine) // ping.go
		return
	}
	col := teamColors[int(s.Player)%len(teamColors)]
	who := s.Name
	if s.Allies {
		who += " (allies)"
	}
	if s.Watch {
		who, col = who+" (watching)", rl.White
	}
	a.net.tell(newsLine{text: who + ": " + s.Text, left: chatTime, col: mixColor(col, rl.White, 0.45)})
	if !mine {
		a.play(sfxAlertInfo, 0.5)
	}
}

// tell shows a line, and lets the oldest go when there are too many.
func (s *session) tell(n newsLine) {
	s.news = append(s.news, n)
	if d := len(s.news) - newsMost; d > 0 {
		s.news = s.news[d:]
	}
}

// drawChat draws the line being written, its top at y.
func (a *App) drawChat(sw, y int32) {
	c := &a.net.chat
	if !c.on {
		return
	}
	to := "To allies"
	if c.all {
		to = "To everybody"
	}
	if watching {
		to = "To watchers"
	}
	const w, toW = 660, 150
	x := sw/2 - w/2
	visorPane(boxAt(float64(x-14), float64(y), w+28, 64), rl.White)
	drawText(to, x+4, y+22, 20, visorWarm)
	hint := ""
	if hasMates(&a.curr) && !watching {
		hint = "Tab: allies / everybody"
	}
	if c.text != "" {
		hint = ""
	}
	r := wRect{float32(x + toW), float32(y + 8), w - toW, 48}
	drawField(r, c.text, hint, true, a.frameNo)
	if hint != "" {
		drawText(hint, int32(r.X)+26, y+22, 20, rl.Fade(uiText(true), 0.7))
	}
}
