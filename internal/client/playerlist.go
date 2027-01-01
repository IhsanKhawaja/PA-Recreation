package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Who plays: a row of boxes in the players' colors at the top left, the own team first and
// a gap between teams. Whoever is out is crossed out. The name comes up under the cursor,
// and a click takes the camera to that player's commander, as far as the reader has seen it.

// playerKinds says what plays each side, for the boxes: "Hard AI", or "" for a person.
// A player who is missing is one nobody has told of (a demo, a lesson).
var playerKinds map[protocol.PlayerID]string

// noteKinds learns them from the match's setup. players are those of a match with other
// people, nil in one without.
func noteKinds(st GameSetup, players []netplay.Player) {
	playerKinds = map[protocol.PlayerID]string{}
	computer := func(slot int) string { return aiLevels[st.Levels[slot]].name + " AI" }
	if len(players) > 0 {
		for _, p := range players {
			id := netplay.ArmyOf(players, p.ID)
			playerKinds[id] = ""
			if p.AI && p.Slot >= 0 && p.Slot < MaxSlots {
				playerKinds[id] = computer(p.Slot)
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

// playerBox is one player's.
type playerBox struct {
	gap   bool // the first of another team
	id    protocol.PlayerID
	name  string
	note  string // what plays it, that it is out, or for how long it has been away
	you   bool
	alive bool
	away  bool // the connection is gone (rejoin.go)
	r     screenRect
	pact  pactState // and the mark for it under the box (pacts.go)
	mark  screenRect
}

// playerBoxes are those for me, 0 for somebody who only watches: the own team before the
// others, and the reader before their allies.
func playerBoxes(dst []playerBox, s *protocol.Snapshot, me protocol.PlayerID) []playerBox {
	dst = dst[:0]
	add := func(p *protocol.PlayerState, gap bool) {
		b := playerBox{gap: gap && len(dst) > 0, id: p.ID, name: playerName(p.ID), alive: p.Alive, you: p.ID == me}
		if b.you && playerNames[p.ID] == "" {
			b.name = "You"
		} else if !b.you {
			b.note = playerKinds[p.ID]
			if strings.HasPrefix(b.name, "AI ") {
				b.note = strings.TrimSuffix(b.note, " AI")
			}
		}
		if n := kingsLeft(p); n > 0 {
			b.note = fmt.Sprintf("%d %s", n, plural(n, "commander"))
		}
		if n := bountyText(p.Bounty); n != "" {
			b.note = strings.TrimSpace(b.note + "  " + n)
		}
		if !b.alive {
			b.note = "out"
		}
		dst = append(dst, b)
	}
	for i := range s.Players {
		if p := &s.Players[i]; me != 0 && p.ID == me {
			add(p, false)
		}
	}
	for i := range s.Players {
		if p := &s.Players[i]; me != 0 && p.ID != me && allied(p.ID, me) {
			add(p, false)
		}
	}
	first := true
	for t := uint8(0); t <= maxTeams; t++ { // 0 are those without one
		gap := true
		for i := range s.Players {
			p := &s.Players[i]
			if p.Team != t || me != 0 && allied(p.ID, me) {
				continue
			}
			add(p, gap && (t != 0 || first))
			gap, first = false, false
		}
	}
	return dst
}

// playerRow is the row's state.
type playerRow struct {
	shown bool
	boxes []playerBox
	all   screenRect // everything
	seen  map[protocol.PlayerID]sighting
	tick  uint64 // of the last look for commanders

	ending protocol.PlayerID // whose alliance one more click ends, until endBy
	endBy  float64
}

// sighting is where somebody's commander was when the reader last saw it.
type sighting struct {
	body protocol.BodyID
	pos  mathx.Vec3
	tick uint64
}

// Sizes, in design pixels.
const (
	boxSide  = 36.0
	boxApart = 9.0
	teamGap  = 16.0 // on top of that
	boxLeft  = 18.0
	boxTop   = 12.0
)

// placeBoxes puts them side by side and returns what they cover. Where they would get to
// the gauges in the middle of a screen that is screenW wide, first the gaps get smaller,
// then the boxes. More than eight players get more rows before the boxes get very small.
func placeBoxes(boxes []playerBox, screenW float64) screenRect {
	if len(boxes) > oneRow {
		return placeRows(boxes, screenW)
	}
	n, gaps := float64(len(boxes)), 0.0
	for i := range boxes {
		if boxes[i].gap {
			gaps++
		}
	}
	x, y, side := px(boxLeft), px(boxTop), px(boxSide)
	room := resourceBarRects(screenW)[0].Min.X - px(70) - x // clear of the shade around the gauges
	between, k := (n-1)*px(boxApart)+gaps*px(teamGap), 1.0
	if between > 0 && n*side+between > room {
		k = mathx.Clamp((room-n*side)/between, 0.25, 1)
		side = math.Max(math.Floor(math.Min(side, (room-k*between)/n)), 8)
	}
	at := x
	for i := range boxes {
		if boxes[i].gap {
			at += k * px(teamGap)
		}
		boxes[i].r = boxAt(math.Floor(at), y, side, side)
		at += side + k*px(boxApart)
	}
	return screenRect{Min: screenPt{x, y}, Max: screenPt{at - k*px(boxApart), y + side}}
}

const (
	oneRow   = 8    // so many boxes always stay in one
	rowApart = 8.0  // between two rows
	rowsHigh = 84.0 // all of them together
)

// placeRows is placeBoxes for many players: in as few rows as leave the boxes a good size, a
// team that is as long as a row in one of its own.
func placeRows(boxes []playerBox, screenW float64) screenRect {
	x, y := px(boxLeft), px(boxTop)
	room := resourceBarRects(screenW)[0].Min.X - px(70) - x // clear of the shade around the gauges
	marked := slices.ContainsFunc(boxes, func(b playerBox) bool { return b.pact != pactNever })
	step := func(side float64) float64 { // from one row to the next
		if marked {
			return side + px(rowApart) + px(pactApart) + pactHigh(side)
		}
		return side + px(rowApart)
	}
	flow := func(side, between float64, place bool) (rows int, all screenRect) {
		at, row := 0.0, 0
		all = screenRect{Min: screenPt{x, y}, Max: screenPt{x, y}}
		for i := range boxes {
			if boxes[i].gap && at > 0 {
				left := 1
				for left < len(boxes)-i && !boxes[i+left].gap {
					left++
				}
				if need := float64(left)*(side+between) - between; at+2*between+need > room && need > room/2 && (need <= room || at > room/4) {
					at, row = 0, row+1
				} else {
					at += 2 * between
				}
			}
			if at > 0 && at+side > room {
				at, row = 0, row+1
			}
			r := boxAt(math.Floor(x+at), math.Floor(y+float64(row)*step(side)), side, side)
			if place {
				boxes[i].r = r
			}
			all.Max = screenPt{math.Max(all.Max.X, r.Max.X), r.Max.Y}
			at += side + between
		}
		return row + 1, all
	}
	best, most := 0.0, 0
	for rows := 1; rows <= 4; rows++ {
		side := math.Floor(math.Min(px(boxSide), (px(rowsHigh)-float64(rows-1)*px(rowApart))/float64(rows)))
		for ; side > best*1.15; side-- { // another row has to be worth it
			if n, _ := flow(side, math.Max(side*0.2, 3), false); n <= rows {
				best, most = side, rows
				break
			}
		}
	}
	if most == 0 { // a very narrow screen
		best = 8
	}
	_, all := flow(best, math.Max(best*0.2, 3), true)
	return all
}

// layoutPlayers places the boxes for this frame's input.
func (a *App) layoutPlayers() {
	l := &a.players
	l.shown = !a.menuOn() && !a.tut.on && !a.cfg.Clean && len(a.curr.Players) > 1
	if !l.shown {
		l.boxes, l.all, boxesLower = l.boxes[:0], screenRect{}, 0
		return
	}
	l.look(&a.curr)
	hudK = a.hudScale()
	me := localPlayer
	if watching || playerKinds[me] != "" { // a computer plays that side
		me = 0
	}
	l.boxes = playerBoxes(l.boxes, &a.curr, me)
	for i := range l.boxes {
		b := &l.boxes[i]
		if !b.alive {
			continue
		}
		if p, ok := findPlayer(a.curr, b.id); ok && a.onlineWatching() {
			b.note, b.you = income(&p), b.id == localPlayer
		}
		if a.net != nil && a.net.began && a.net.net != nil {
			if n := a.net.awayNote(b.id); n != "" {
				b.note, b.away = n, true
			}
		}
	}
	l.notePacts(&a.curr, me)
	l.all = placeBoxes(l.boxes, float64(rl.GetScreenWidth()))
	l.placePacts()
	boxesLower = math.Max(0, l.all.Max.Y-px(boxTop+boxSide))
}

// look remembers where the commanders are that the snapshot shows: only those the reader sees.
func (l *playerRow) look(s *protocol.Snapshot) {
	if l.seen == nil {
		l.seen = map[protocol.PlayerID]sighting{}
	}
	if s.Tick == l.tick {
		return
	}
	l.tick = s.Tick
	for i := range s.Units {
		if u := &s.Units[i]; u.Def == commanderDef && u.Body != 0 {
			l.seen[u.Owner] = sighting{u.Body, u.Pos, s.Tick}
		}
	}
}

// boxAt is the player whose box is at p, or nil.
func (l *playerRow) boxAt(p screenPt) *playerBox {
	for i := range l.boxes {
		if l.boxes[i].r.contains(p) {
			return &l.boxes[i]
		}
	}
	return nil
}

// playersInput takes a click on a box, and reports whether there was one.
func (a *App) playersInput() bool {
	l := &a.players
	if !l.shown || !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return false
	}
	if b := l.pactAt(mousePt()); b != nil {
		a.pactClick(b)
		return true
	}
	b := l.boxAt(mousePt())
	if b == nil {
		return false
	}
	if a.onlineWatching() {
		localPlayer = b.id // the gauges show theirs
	}
	if b.alive && !a.curr.Landing.On {
		a.toCommander(b)
	}
	return true
}

// toCommander goes to b's commander. An enemy's that nobody of the reader's sees now is
// not given away: the camera goes to where they saw it last, or stays.
func (a *App) toCommander(b *playerBox) {
	if u, ok := findCommander(a.curr, b.id); ok {
		a.jumpTo(u.Body, u.Pos)
		return
	}
	at, ok := a.players.seen[b.id]
	note := b.name + ": commander not found yet"
	if ok = ok && !bodyGone(a.curr, at.body); ok {
		a.jumpTo(at.body, at.pos)
		note = b.name + ": last seen " + agoText((a.curr.Tick-at.tick)/uint64(max(a.cfg.TickRate, 1)))
	}
	if b.id != localPlayer {
		a.marks.note, a.marks.bad, a.marks.end = note, !ok, rl.GetTime()+markNoteLife
	}
}

// agoText is "just now", "40 s ago" or "3 min ago".
func agoText(s uint64) string {
	switch {
	case s < 5:
		return "just now"
	case s < 60:
		return fmt.Sprintf("%d s ago", s)
	}
	return fmt.Sprintf("%d min ago", s/60)
}

// alertsTop is where the first alert goes: under the lines at the top left (drawInfo).
func (a *App) alertsTop() float64 { return math.Max(px(132), infoLine(infoLines)+px(4)) }

// drawPlayers draws the boxes, and the name of the one under the cursor.
func (a *App) drawPlayers() {
	l := &a.players
	if !l.shown {
		return
	}
	visorShade(screenRect{Min: screenPt{-px(60), -px(60)}, Max: screenPt{math.Ceil(l.all.Max.X/32)*32 - px(20), l.all.Max.Y + pactDrop - px(20)}})
	on := l.boxAt(mousePt())
	for i := range l.boxes {
		drawPlayerBox(&l.boxes[i], &l.boxes[i] == on)
	}
	mark := l.pactAt(mousePt())
	for i := range l.boxes {
		if b := &l.boxes[i]; b.pact != pactNever {
			drawPact(b, b == mark)
		}
	}
	if mark != nil {
		touch(mark.mark)
		tip := *mark
		tip.name, tip.note = playerName(mark.id), l.pactTip(mark)
		a.playerTag(&tip, mark.mark)
		return
	}
	if on == nil {
		if note := a.behindNote(); note != "" { // watchers.go
			stamp(faceBold, note, px(boxLeft), l.all.Max.Y+pactDrop+px(26), 27, visorText, alignLeft)
		}
		return
	}
	touch(on.r)
	a.playerTag(on, screenRect{Min: on.r.Min, Max: screenPt{on.r.Max.X, on.r.Max.Y + pactDrop}})
}

// playerTag is a plate under r with what there is to say about b.
func (a *App) playerTag(on *playerBox, r screenRect) {
	name, note := visorSize(25), visorSize(21)
	w, nw := float64(faceWidth(faceBold, on.name, name)), 0.0
	if on.note != "" {
		nw = px(10) + float64(faceWidth(faceBody, on.note, note))
	}
	tag := boxAt(math.Max(px(8), (r.Min.X+r.Max.X)/2-(w+nw)/2-px(14)), r.Max.Y+px(12), w+nw+px(28), px(38))
	visorPane(tag, rl.White)
	mid := (tag.Min.Y + tag.Max.Y) / 2
	stamp(faceBold, on.name, tag.Min.X+px(14), mid, 25, visorText, alignLeft)
	col := visorDim
	if !on.alive {
		col = visorWarn
	}
	stamp(faceBody, on.note, tag.Min.X+px(24)+w, mid, 21, col, alignLeft)
}

// drawPlayerBox draws b: with a frame of light for the reader, crossed out when it is out
// of the match, and coming and going while its player is away.
func drawPlayerBox(b *playerBox, hot bool) {
	col := teamColors[int(b.id)%len(teamColors)]
	at := rl.NewRectangle(float32(b.r.Min.X), float32(b.r.Min.Y), float32(b.r.Max.X-b.r.Min.X), float32(b.r.Max.Y-b.r.Min.Y))
	grown := func(by float32) rl.Rectangle {
		return rl.NewRectangle(at.X-by, at.Y-by, at.Width+2*by, at.Height+2*by)
	}
	ink := rl.NewColor(3, 11, 17, 255)
	fillRect(grown(2), rl.Fade(ink, 0.8))
	switch {
	case !b.alive:
		fillRect(at, rl.Fade(col, 0.45))
		in, w := at.Width*0.2, max(at.Width*0.13, 2)
		for _, k := range []struct {
			w   float32
			col rl.Color
		}{{w + 2.5, ink}, {w, visorText}} {
			softLine([]rl.Vector2{{X: at.X + in, Y: at.Y + in}, {X: at.X + at.Width - in, Y: at.Y + at.Height - in}}, k.w, k.col, nil)
			softLine([]rl.Vector2{{X: at.X + in, Y: at.Y + at.Height - in}, {X: at.X + at.Width - in, Y: at.Y + in}}, k.w, k.col, nil)
		}
	case b.away:
		fillRect(at, rl.Fade(col, 0.45+0.3*float32(math.Sin(rl.GetTime()*4))))
	default:
		fillRect(at, col)
	}
	if hot {
		strokeRect(at, 2, rl.White)
	} else if b.you {
		strokeRect(grown(3), 2, rl.White)
	}
}
