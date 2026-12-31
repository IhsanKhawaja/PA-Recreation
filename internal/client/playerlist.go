package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Who plays, at the top left as in Titans: everybody's color and name, the own team
// first, and whoever is out in red. The line over it counts who is still
// in the match; a click on it leaves only that and the colors.

// playerKinds says what plays each side, for the list: "Hard AI", or "" for a person.
// A player who is missing is one nobody has told of (a demo, a lesson).
var playerKinds map[protocol.PlayerID]string

// noteKinds learns them from the match's setup. players are those of a match with other
// people, nil in one without.
func noteKinds(st GameSetup, players []netplay.Player) {
	playerKinds = map[protocol.PlayerID]string{}
	computer := func(slot int) string { return aiLevels[st.Levels[slot]].name + " AI" }
	if len(players) > 0 {
		for _, p := range players {
			playerKinds[p.ID] = ""
			if p.AI && p.Slot >= 0 && p.Slot < MaxSlots {
				playerKinds[p.ID] = computer(p.Slot)
			}
		}
		return
	}
	id := protocol.PlayerID(0)
	for i, k := range st.Slots {
		if k == SlotEmpty {
			continue
		}
		id++
		playerKinds[id] = ""
		if k == SlotAI {
			playerKinds[id] = computer(i)
		}
	}
}

// listRow is a line of the list: a team's head, or a player.
type listRow struct {
	head  string
	side  int8 // of a head: 1 = the reader's team, -1 = enemies, 0 = neither
	id    protocol.PlayerID
	name  string
	note  string // what plays it, or that it is the reader
	you   bool
	alive bool
	noteX float64

	bounty  string // what it makes more, "+25%", or "" (rules.go)
	bountyX float64
}

// playerRows are the list for me, 0 for somebody who only watches: the own team before
// the others, and the reader before their allies. Without teams there are no heads.
func playerRows(dst []listRow, s *protocol.Snapshot, me protocol.PlayerID) []listRow {
	dst = dst[:0]
	add := func(p *protocol.PlayerState) {
		r := listRow{id: p.ID, name: playerName(p.ID), alive: p.Alive, you: p.ID == me}
		kind, known := playerKinds[p.ID]
		switch {
		case r.you && playerNames[p.ID] == "":
			r.name = "You"
		case r.you:
			r.note = "you"
		case known:
			r.note = kind
		}
		if r.bounty = bountyText(p.Bounty); !r.alive {
			r.note, r.bounty = "out", ""
		}
		dst = append(dst, r)
	}
	teams, foes := false, map[uint8]bool{}
	for i := range s.Players {
		p := &s.Players[i]
		if me != 0 && allied(p.ID, me) {
			teams = teams || p.ID != me
			continue
		}
		teams = teams || foes[p.Team] && p.Team != 0
		foes[p.Team] = true
	}
	first := func(want bool) { // the reader
		for i := range s.Players {
			if p := &s.Players[i]; p.ID == me && want {
				add(p)
			}
		}
	}
	if !teams {
		first(true)
		for i := range s.Players {
			if p := &s.Players[i]; p.ID != me {
				add(p)
			}
		}
		return dst
	}
	own := uint8(0)
	if p, ok := findPlayer(*s, me); ok {
		own = p.Team
		dst = append(dst, listRow{head: "YOUR TEAM", side: 1})
		first(true)
		for i := range s.Players {
			if p := &s.Players[i]; p.ID != me && allied(p.ID, me) {
				add(p)
			}
		}
	}
	for t := uint8(0); t <= maxTeams; t++ {
		if t == own && me != 0 || !foes[t] {
			continue
		}
		h := listRow{head: fmt.Sprintf("TEAM %d", t)}
		if me != 0 {
			if h.side = -1; len(foes) == 1 {
				h.head = "ENEMIES"
			} else {
				h.head = "ENEMY " + h.head
			}
		}
		dst = append(dst, h)
		for i := range s.Players {
			if p := &s.Players[i]; p.Team == t && (me == 0 || !allied(p.ID, me)) {
				add(p)
			}
		}
	}
	return dst
}

// stillIn is how many players are in the match, of how many.
func stillIn(s *protocol.Snapshot) (in, all int) {
	for i := range s.Players {
		if s.Players[i].Alive {
			in++
		}
	}
	return in, len(s.Players)
}

// playerList is the list's state.
type playerList struct {
	small bool // only the count and the colors
	shown bool
	rows  []listRow
	box   screenRect // everything
	title screenRect // what a click folds it with
	wide  float64    // of the words
	tall  []float64  // each row's
	made  listKey    // what rows was made for
}

// listKey is what the rows depend on.
type listKey struct {
	on    bool
	me    protocol.PlayerID
	alive uint16
	n     int
	tick  uint64
	k     float64
	paid  float64 // all bounties
	away  string  // who has lost the connection (rejoin.go)
	look  protocol.PlayerID
}

// Sizes, in design pixels.
const (
	listTitle = 30.0
	listRowH  = 30.0
	listHeadH = 28.0
	listChip  = 17.0
	listText  = 25.0  // a name
	listNote  = 21.0  // and what is beside it
	listWidth = 350.0 // at most
)

// layoutPlayers places the list for this frame's input. It hangs under the lines at the
// top left (drawInfo), and the alerts come under it.
func (a *App) layoutPlayers() {
	l := &a.players
	l.shown = !a.menuOn() && !a.tut.on && !a.cfg.Clean && len(a.curr.Players) > 1
	if !l.shown {
		l.box, l.title = screenRect{}, screenRect{}
		return
	}
	hudK = a.hudScale()
	me := localPlayer
	if watching || playerKinds[me] != "" { // a computer plays that side
		me = 0
	}
	k := listKey{on: true, me: me, n: len(a.curr.Players), tick: a.curr.Tick / 100, k: hudK} // names and teams don't change, but another match has others
	for i := range a.curr.Players {
		if a.curr.Players[i].Alive {
			k.alive |= 1 << min(i, 15)
		}
		k.paid += a.curr.Players[i].Bounty
	}
	shows := a.onlineWatching()
	if shows {
		k.look, k.tick = localPlayer, a.curr.Tick/20
	}
	if a.net != nil && a.net.began && a.net.net != nil {
		for _, w := range a.net.net.Status().Away {
			k.away += fmt.Sprint(w.Player, a.net.awayNote(w.Player), " ")
		}
	}
	if k != l.made {
		l.made = k
		l.rows = playerRows(l.rows, &a.curr, me)
		for i := range l.rows {
			r := &l.rows[i]
			if r.head != "" || !r.alive {
				continue
			}
			if p, ok := findPlayer(a.curr, r.id); ok && shows {
				r.note, r.you = income(&p), r.id == localPlayer
			}
			if k.away != "" {
				if n := a.net.awayNote(r.id); n != "" {
					r.note = n
				}
			}
		}
		l.wide, l.tall = 0, l.tall[:0]
		for i := range l.rows {
			r := &l.rows[i]
			h, w := px(listRowH), 0.0
			if r.head != "" {
				h, w = px(listHeadH), float64(faceWidth(faceBold, r.head, visorSize(18)))
			} else {
				note := 0.0
				if r.note != "" {
					note = px(10) + float64(faceWidth(faceBody, r.note, visorSize(listNote)))
				}
				paid := 0.0
				if r.bounty != "" {
					paid = px(10) + float64(faceWidth(faceBold, r.bounty, visorSize(listNote)))
				}
				r.name = fitFace(faceBold, r.name, visorSize(listText), int32(px(listWidth)-note-paid))
				w = px(listChip+10) + float64(faceWidth(faceBold, r.name, visorSize(listText)))
				r.noteX = px(18) + w + px(10)
				r.bountyX = r.noteX + note // right after the name without a note
				w += note + paid
			}
			l.wide, l.tall = math.Max(l.wide, w), append(l.tall, h)
		}
	}
	x, y := px(18), infoLine(3)+px(4)
	tw := float64(faceWidth(faceBold, l.count(&a.curr), visorSize(20))) + px(26)
	l.title = boxAt(x-px(6), y, tw+px(12), px(listTitle))
	h := px(listTitle)
	if l.small {
		h += px(listRowH)
	} else {
		for _, t := range l.tall {
			h += t
		}
	}
	l.box = boxAt(0, y, math.Max(x+math.Max(l.wide, tw), px(230)), h)
}

func (l *playerList) count(s *protocol.Snapshot) string {
	in, all := stillIn(s)
	if in == all {
		return fmt.Sprintf("%d PLAYERS", all)
	}
	return fmt.Sprintf("%d OF %d PLAYERS LEFT", in, all)
}

// playersInput folds the list, or opens it, and reports whether the click was for it.
func (a *App) playersInput() bool {
	l := &a.players
	if !l.shown || !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return false
	}
	if at := mousePt(); !l.title.contains(at) {
		if r := l.rowAt(at); r != nil && a.onlineWatching() {
			a.lookAtPlayer(r.id)
			return true
		}
		return false
	}
	l.small = !l.small
	a.play(sfxClick, 1)
	a.layoutPlayers()
	return true
}

// rowAt is the player whose row is at p, or nil.
func (l *playerList) rowAt(p screenPt) *listRow {
	if l.small || !l.box.contains(p) {
		return nil
	}
	y := l.title.Min.Y + px(listTitle)
	for i := range l.rows {
		if y += l.tall[i]; p.Y < y {
			if l.rows[i].head != "" {
				return nil
			}
			return &l.rows[i]
		}
	}
	return nil
}

// listGap keeps the shade of an alert off the list's last line.
func listGap() float64 { return px(38) }

// alertsTop is where the first alert goes: under the list.
func (a *App) alertsTop() float64 {
	if !a.players.shown {
		return px(132)
	}
	return math.Max(px(132), a.players.box.Max.Y+listGap())
}

var listOut = rl.NewColor(255, 104, 92, 255)

// drawPlayers draws the list.
func (a *App) drawPlayers() {
	l := &a.players
	if !l.shown {
		return
	}
	visorShade(screenRect{Min: screenPt{-px(60), l.box.Min.Y + px(20)}, Max: screenPt{math.Ceil(l.box.Max.X/32)*32 - px(20), l.box.Max.Y - px(14)}})
	x, y := px(18), l.title.Min.Y
	hot := l.title.contains(mousePt())
	col := visorDim
	if hot {
		touch(l.title)
		col = visorText
	}
	w := stamp(faceBold, l.count(&a.curr), x, y+px(listTitle)/2, 20, col, alignLeft)
	c, k := rl.NewVector2(float32(x+w+px(14)), float32(y+px(listTitle)/2)), float32(px(5))
	if l.small { // it opens, or folds
		softLine([]rl.Vector2{{X: c.X - k/2, Y: c.Y - k}, {X: c.X + k/2, Y: c.Y}, {X: c.X - k/2, Y: c.Y + k}}, hairline(), col, nil)
	} else {
		softLine([]rl.Vector2{{X: c.X - k, Y: c.Y - k/2}, {X: c.X, Y: c.Y + k/2}, {X: c.X + k, Y: c.Y - k/2}}, hairline(), col, nil)
	}
	y += px(listTitle)
	if l.small {
		at := x
		for i := range l.rows {
			if r := &l.rows[i]; r.head == "" {
				playerChip(at, y+px(listRowH)/2, r)
				at += px(listChip + 8)
			} else if i > 0 {
				at += px(10)
			}
		}
		return
	}
	// All squares, then all words of one size: the graphics card gets each kind at once.
	rows := func(draw func(r *listRow, mid float64)) {
		at := y
		for i := range l.rows {
			draw(&l.rows[i], at+l.tall[i]/2)
			at += l.tall[i]
		}
	}
	words := func(f face, s string, x, mid, size float64, col rl.Color) {
		n := visorSize(size)
		shadowText(f, s, int32(math.Round(x)), int32(math.Round(mid-0.47*float64(n))), n, col)
	}
	rows(func(r *listRow, mid float64) {
		if r.head == "" {
			playerChip(x, mid, r)
		}
	})
	rows(func(r *listRow, mid float64) {
		if r.head != "" {
			words(faceBold, r.head, x, mid+px(2), 18, [3]rl.Color{visorWarn, visorDim, visorGood}[r.side+1])
		}
	})
	rows(func(r *listRow, mid float64) {
		if col := visorText; r.head == "" {
			if !r.alive {
				col = listOut
			}
			words(faceBold, r.name, x+px(listChip+10), mid, listText, col)
		}
	})
	rows(func(r *listRow, mid float64) {
		if col := visorDim; r.note != "" {
			if !r.alive {
				col = rl.Fade(listOut, 0.8)
			}
			words(faceBody, r.note, r.noteX, mid, listNote, col)
		}
	})
	rows(func(r *listRow, mid float64) {
		if r.bounty != "" {
			words(faceBold, r.bounty, r.bountyX, mid, listNote, visorGood)
		}
	})
}

// playerChip is r's color as a square, from x on around the height y: with a frame of
// light for the reader, as in the lobby, and dim with a cross for who is out.
func playerChip(x, y float64, r *listRow) {
	col := teamColors[int(r.id)%len(teamColors)]
	s := math.Round(px(listChip))
	at := rl.NewRectangle(float32(math.Round(x)), float32(math.Round(y-s/2)), float32(s), float32(s))
	grown := func(by float32) rl.Rectangle {
		return rl.NewRectangle(at.X-by, at.Y-by, at.Width+2*by, at.Height+2*by)
	}
	fillRect(grown(1), rl.NewColor(3, 11, 17, 200))
	if !r.alive { // still in their color, for what is left of theirs
		fillRect(at, rl.Fade(col, 0.6))
		in, ink := float32(2), rl.NewColor(3, 11, 17, 255)
		softLine([]rl.Vector2{{X: at.X + in, Y: at.Y + in}, {X: at.X + at.Width - in, Y: at.Y + at.Height - in}}, 2, ink, nil)
		softLine([]rl.Vector2{{X: at.X + in, Y: at.Y + at.Height - in}, {X: at.X + at.Width - in, Y: at.Y + in}}, 2, ink, nil)
		return
	}
	fillRect(at, col)
	if r.you {
		strokeRect(grown(3), 1.5, rl.White)
	}
}
