package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Chat and showing places in a match with other people (NET-3). Enter opens a
// line to write in, Enter sends it, Tab switches between allies and everybody.
// Slash shows allies the place under the mouse.

// chatLine is the line being written.
type chatLine struct {
	on   bool
	all  bool // to everybody, not only allies
	text string
}

const (
	chatTime = 14     // seconds a line of chat stays
	newsMost = 6      // lines of it and news at once
	pointFor = 5 * 20 // ticks a shown place keeps pulsing
	pointGap = 14     // ticks between two of its rings
)

// pointed is a place somebody shows.
type pointed struct {
	body        protocol.BodyID
	pos         mathx.Vec3
	col         rl.Color
	next, until uint64 // tick of the next ring, and of the end
}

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

// canChat reports whether a line can be written now. While landing Enter picks
// the spot.
func (a *App) canChat() bool {
	_, online := a.onlineSim()
	return online && a.net.broke == "" && !a.curr.Landing.On && !a.pause.open() && !a.input.del.open()
}

// chatKey takes key k if it is for the chat or shows a place.
func (a *App) chatKey(k int32) bool {
	if !a.canChat() {
		return false
	}
	c := &a.net.chat
	enter := k == rl.KeyEnter || k == rl.KeyKpEnter
	if !c.on {
		switch {
		case enter && !a.curr.GameOver:
			*c = chatLine{on: true, all: !hasAllies(&a.curr)}
		case a.keys.Bound(ActPoint, k):
			a.point()
		default:
			return false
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
		c.all = !c.all || !hasAllies(&a.curr)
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
	for _, s := range a.net.net.Said() {
		a.hear(s)
	}
	kept := a.points[:0]
	for _, p := range a.points {
		if a.curr.Tick >= p.next {
			a.pulses = append(a.pulses, clickPulse{body: p.body, pos: p.pos, col: p.col, left: pulseLife})
			p.next = a.curr.Tick + pointGap
		}
		if a.curr.Tick < p.until {
			kept = append(kept, p)
		}
	}
	a.points = kept
}

// point shows allies the place under the mouse.
func (a *App) point() {
	switch {
	case !hasAllies(&a.curr):
		a.net.tell(newsLine{text: "You have no allies to show a place to.", left: newsTime})
	case a.hover.ok && !a.sys.on:
		a.net.net.Say(netplay.Say{Allies: true, Body: a.hover.planet.body, Pos: a.hover.local})
	}
}

// hear shows what somebody said, if it is for this player.
func (a *App) hear(s netplay.Say) {
	if s.Allies && !allied(s.Player, localPlayer) {
		return
	}
	col := teamColors[int(s.Player)%len(teamColors)]
	if s.Body != 0 {
		if _, ok := findBody(a.curr, s.Body); !ok {
			return
		}
		a.points = append(a.points, pointed{body: s.Body, pos: s.Pos, col: col, next: a.curr.Tick, until: a.curr.Tick + pointFor})
		if s.Player != localPlayer {
			a.alerts.add(alert{Kind: alertPoint, Text: "Here: " + s.Name, At: a.curr.Tick, Body: s.Body, Pos: s.Pos})
			a.play(alertSound[alertPoint], 0.7)
		}
		return
	}
	who := s.Name
	if s.Allies {
		who += " (allies)"
	}
	a.net.tell(newsLine{text: who + ": " + s.Text, left: chatTime, col: mixColor(col, rl.White, 0.45)})
	if s.Player != localPlayer {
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
	const w, toW = 660, 150
	x := sw/2 - w/2
	armorPlate(boxAt(float64(x-14), float64(y), w+28, 64), shapeCut, paintDark, 12, 10, rl.White)
	drawText(to, x+4, y+22, 20, rl.NewColor(255, 214, 120, 255))
	hint := "Enter sends, Esc takes it back"
	if hasAllies(&a.curr) {
		hint = "Tab: allies or everybody"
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
