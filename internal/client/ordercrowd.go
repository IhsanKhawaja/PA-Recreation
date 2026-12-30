package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The orders of a big army. A line from every unit covers the ground they cross,
// so from orderCrowd units on those that go the same way share one, from the middle
// of them to the middle of where they are going. The enemies that each of them has
// gone for by itself are left out, and markers that would lie on each other are one.

const (
	orderCrowd    = 12   // units with lines, from which on they are drawn together
	orderAbreast  = 70.0 // how far apart units may be to share a line, world units
	orderApart    = 9.0  // markers of one color closer together than this are one
	orderPackWide = 3.0  // times the width of one unit's line, at most, for one of many
	orderPacks    = 64   // more lines than this are drawn as they are
	orderDots     = 160  // the same for markers
)

// pack is legs drawn as one line.
type pack struct {
	body       protocol.BodyID
	color      rl.Color
	from, to   mathx.Vec3 // the first one's ends
	froms, tos mathx.Vec3 // everybody's, added up
	n          int
}

// leg is the line it is drawn as.
func (p *pack) leg() (from, to mathx.Vec3) {
	k := 1 / float64(p.n)
	return p.froms.Scale(k), p.tos.Scale(k)
}

// orderPacker gathers the legs and markers of one frame.
type orderPacker struct {
	packs []pack
	dots  []orderDrawn
}

func (o *orderPacker) reset() { o.packs, o.dots = o.packs[:0], o.dots[:0] }

// line takes l in, and reports whether it did.
func (o *orderPacker) line(body protocol.BodyID, l orderLeg) bool {
	for i := range o.packs {
		p := &o.packs[i]
		if p.body == body && p.color == l.color && p.from.Sub(l.from).LenSq() < orderAbreast*orderAbreast && p.to.Sub(l.to).LenSq() < orderAbreast*orderAbreast {
			p.froms, p.tos, p.n = p.froms.Add(l.from), p.tos.Add(l.to), p.n+1
			return true
		}
	}
	if len(o.packs) == orderPacks {
		return false
	}
	o.packs = append(o.packs, pack{body, l.color, l.from, l.to, l.from, l.to, 1})
	return true
}

// marker reports whether l needs one of its own.
func (o *orderPacker) marker(l orderLeg) bool {
	if l.radius > 0 {
		return true
	}
	for i := range o.dots {
		if d := &o.dots[i]; d.color == l.color && d.to.Sub(l.to).LenSq() < orderApart*orderApart {
			return false
		}
	}
	if len(o.dots) < orderDots {
		o.dots = append(o.dots, orderDrawn{to: l.to, color: l.color})
	}
	return true
}

// ordersGiven is q without the fights a unit has picked by itself.
func ordersGiven(q []protocol.OrderState) []protocol.OrderState {
	for len(q) > 0 && q[0].Kind == protocol.OrderEngage {
		q = q[1:]
	}
	return q
}
