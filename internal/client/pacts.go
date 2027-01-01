package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Alliances made during a match (sim/alliances.go), a rule of the lobby's. Under the box of each
// other person is a mark, two rings: a click asks for an alliance, takes that back, or
// says yes to one who has asked. Once there is one the rings are linked, and two clicks end it. Computers never
// answer, so they have none.

// pactState is how things are between the reader and another player.
type pactState uint8

const (
	pactNever   pactState = iota // there is no mark
	pactNone                     // nobody has asked
	pactOffered                  // the reader has
	pactAsked                    // the other one has
	pactAllied
)

// pactTips are what a click does.
var pactTips = [...]string{pactNone: "Offer an alliance", pactOffered: "Offered. Take it back", pactAsked: "Accept the alliance", pactAllied: "End the alliance"}

const pactAgain = "Click again to end it"

// pactSure is for how many seconds the second click counts.
const pactSure = 3.0

// Sizes, in design pixels.
const (
	pactH     = 30.0 // a mark's height, under the boxes
	pactApart = 8.0
)

// pactWith is how things are between me and id in s. kinds says who is a computer.
func pactWith(s *protocol.Snapshot, me, id protocol.PlayerID, kinds map[protocol.PlayerID]string) pactState {
	p, ok := findPlayer(*s, me)
	q, found := findPlayer(*s, id)
	bit := uint64(1) << id
	switch {
	case !s.Alliances || s.GameOver || me == id || !ok || !found || !p.Alive || !q.Alive || kinds[id] != "":
		return pactNever
	case p.Allies&bit != 0:
		return pactAllied
	case p.Asked&bit != 0:
		return pactAsked
	case p.Offers&bit != 0:
		return pactOffered
	}
	return pactNone
}

// pactCommand is what a click on the mark of id orders.
func pactCommand(me, id protocol.PlayerID, st pactState) protocol.Command {
	c := protocol.Command{Player: me, Kind: protocol.CmdAlly, Target: protocol.EntityID(id)}
	if st == pactNone || st == pactAsked {
		c.Count = 1
	}
	return c
}

// pactNews raises who asks for an alliance, who has become an ally, and whose alliance is over.
func pactNews(prev, curr *protocol.Snapshot, me protocol.PlayerID, raise func(alertKind, string, protocol.UnitState)) {
	was, _ := findPlayer(*prev, me)
	is, ok := findPlayer(*curr, me)
	if !ok || !curr.Alliances || curr.GameOver || !is.Alive {
		return
	}
	for _, p := range curr.Players {
		bit := uint64(1) << p.ID
		switch {
		case p.ID == me || !p.Alive:
		case is.Allies&^was.Allies&bit != 0:
			raise(alertPact, "Allied with "+playerName(p.ID), protocol.UnitState{})
		case was.Allies&^is.Allies&bit != 0:
			raise(alertPact, "The alliance with "+playerName(p.ID)+" is over", protocol.UnitState{})
		case is.Asked&^was.Asked&bit != 0:
			raise(alertPact, playerName(p.ID)+" offers an alliance", protocol.UnitState{})
		}
	}
}

// pactDrop is how far the lines under the boxes move down for the marks.
var pactDrop float64

// notePacts learns which boxes have a mark, and how things are with them. me is 0 for who doesn't play.
func (l *playerRow) notePacts(s *protocol.Snapshot, me protocol.PlayerID) {
	for i := range l.boxes {
		b := &l.boxes[i]
		if b.pact = pactNever; me != 0 {
			b.pact = pactWith(s, me, b.id, playerKinds)
		}
	}
}

// pactHigh is a mark's height under a box that is side wide: with many players both are smaller.
func pactHigh(side float64) float64 { return math.Min(px(pactH), side*pactH/boxSide) }

// placePacts puts the marks under the boxes that have one.
func (l *playerRow) placePacts() {
	pactDrop = 0
	for i := range l.boxes {
		b := &l.boxes[i]
		if b.pact == pactNever {
			continue
		}
		side := b.r.Max.X - b.r.Min.X
		b.mark = boxAt(b.r.Min.X, b.r.Max.Y+px(pactApart), side, pactHigh(side))
		pactDrop = max(pactDrop, b.mark.Max.Y-l.all.Max.Y)
	}
}

// pactAt is the box whose mark is at p, or nil.
func (l *playerRow) pactAt(p screenPt) *playerBox {
	for i := range l.boxes {
		if b := &l.boxes[i]; b.pact != pactNever && b.mark.contains(p) {
			return b
		}
	}
	return nil
}

// pactClick is a click on b's mark. Ending an alliance takes two.
func (a *App) pactClick(b *playerBox) {
	l, now := &a.players, rl.GetTime()
	if b.pact == pactAllied && !(l.ending == b.id && now < l.endBy) {
		l.ending, l.endBy = b.id, now+pactSure
		return
	}
	l.ending = 0
	a.pending = append(a.pending, pactCommand(localPlayer, b.id, b.pact))
}

// pactTip is what the mark of b says under the cursor.
func (l *playerRow) pactTip(b *playerBox) string {
	if b.pact == pactAllied && l.ending == b.id && rl.GetTime() < l.endBy {
		return pactAgain
	}
	return pactTips[b.pact]
}

// drawPact draws b's mark: two rings, apart until there is an alliance.
func drawPact(b *playerBox, hot bool) {
	col := rl.Fade(visorIce, 0.55)
	switch b.pact {
	case pactOffered:
		col = visorIce
	case pactAsked: // it wants an answer
		col = rl.Fade(visorWarm, 0.6+0.4*float32(math.Sin(rl.GetTime()*5)))
	case pactAllied:
		col = selectColor
	}
	if hot {
		col = rl.White
	}
	c := rl.NewVector2(float32(b.mark.Min.X+b.mark.Max.X)/2, float32(b.mark.Min.Y+b.mark.Max.Y)/2)
	r := float32(px(7.5)) * float32((b.mark.Max.Y-b.mark.Min.Y)/px(pactH))
	off := r * 1.25
	if b.pact == pactAllied {
		off = r * 0.62
	}
	w := max(float32(px(3)), 1.5)
	for _, k := range [2]float32{-off, off} {
		if b.pact == pactAsked && k < 0 || b.pact == pactOffered && k > 0 { // the one who has said yes is full
			fillCircle(rl.NewVector2(c.X-k, c.Y), r*0.55, col)
		}
		ringAt(rl.NewVector2(c.X+k, c.Y), r, w, col)
	}
}

// ringAt draws a smooth ring.
func ringAt(c rl.Vector2, r, w float32, col rl.Color) {
	var pts [33]rl.Vector2
	for i := range pts {
		s, k := math.Sincos(float64(i) * 2 * math.Pi / float64(len(pts)-1))
		pts[i] = rl.NewVector2(c.X+r*float32(k), c.Y+r*float32(s))
	}
	softLine(pts[:], w, col, nil)
}
