package sim

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// Armies on the move. The units one order (or one gesture, such as a line drawn on
// the ground) sends off walk side by side around corners and up ramps, each on
// its lane (nav.Lane). On an attack-move that keeps a pace (Command.Pace) the
// ones in front also wait for the rest: a ramp lets through a few at a time, and an
// army that comes out of it as a long line dies one unit at a time.

const (
	// marchSpread is how long an army may get before its front waits, in radii
	// of the disc it fills standing close together (packed).
	marchSpread = 2.0
	packed      = 1.15
	// marchShare of the army has to be within that of the front. The others
	// are not worth waiting for: stuck, or on their way from far off.
	marchShare = 0.8
	// marchSlack is over how many world units more the front slows down to a halt.
	marchSlack = 30.0
	// marchClear is how far beyond that they still walk to get out of a narrow
	// place, where they would hold up the rest.
	marchClear = 60.0
	// marchWait is how many ticks a unit stands and waits on one order at most, and
	// marchWaitEach how many more for every unit in the army.
	marchWait     = 60 * TickRate
	marchWaitEach = TickRate / 2
)

// marcher is one unit of an army, for one tick.
type marcher struct {
	u     *Unit
	army  uint64
	layer protocol.Layer // movement class: ships don't wait for tanks, and aircraft for nobody
	left  float64        // its way to the end of the army's orders
}

// gesture reports whether commands a and b, one after the other, send off one
// army: the same order for units that each get a spot of their own.
func gesture(a, b *protocol.Command) bool {
	return a.Player == b.Player && a.Kind == b.Kind && a.Body == b.Body && a.Append == b.Append &&
		(len(a.Units) == 1 && len(b.Units) == 1 || a.Pos == b.Pos)
}

// muster gives the units that command cmds[i] sends off together their place in the
// army's width (Unit.side), by where they stand, and returns the army's number, 0 for none.
func (w *World) muster(cmds []protocol.Command, i int) uint64 {
	c := &cmds[i]
	if c.Kind != protocol.CmdMove && c.Kind != protocol.CmdAttackMove {
		return 0
	}
	if i > 0 && gesture(&cmds[i-1], c) {
		return w.mustered // done with the first of them
	}
	w.mustered = 0
	w.flocks(cmds, i) // flock.go
	s := w.marchers[:0]
	mid := mathx.Vec3{}
	for j := i; j < len(cmds) && (j == i || gesture(&cmds[j-1], &cmds[j])); j++ {
		for _, id := range cmds[j].Units {
			if u := w.Unit(id); u != nil && u.Owner == c.Player && u.Def.Speed > 0 && nav.Paths(moves(u.Def)) {
				s = append(s, marcher{u: u})
				mid = mid.Add(u.Pos)
			}
		}
	}
	w.marchers = s
	if len(s) < 2 {
		return 0
	}
	up := mid.Norm()
	right := c.Pos.ProjectOnPlane(up).Cross(up)
	for k := range s {
		s[k].left = s[k].u.Pos.Dot(right)
	}
	slices.SortFunc(s, func(a, b marcher) int {
		return cmp.Or(cmp.Compare(a.left, b.left), cmp.Compare(a.u.ID, b.u.ID))
	})
	for k := range s {
		s[k].u.side = float64(k) / float64(len(s)-1)
		s[k].u.lanes = lanes(w.Body(s[k].u.Body), s[k].u, len(s))
	}
	w.mustered = w.tick<<20 | uint64(i+1)
	return w.mustered
}

// lanes is how many cells of ground an army of n units like u spreads over
// where its way turns around something.
func lanes(b *Body, u *Unit, n int) int {
	if b == nil || b.Nav == nil {
		return 0
	}
	cell := float64(b.Radius * math.Sqrt(4*math.Pi/float64(b.Nav.NumCells())))
	return min(nav.MaxLanes, int(float64(u.Def.Radius*math.Sqrt(float64(n)))/cell+0.5))
}

// inArmy is the order that has u marching with an army that keeps together, nil if none:
// the one it walks on, or the one that waits behind a fight it got into.
func (u *Unit) inArmy() (o *Order, fighting bool) {
	if len(u.Orders) == 0 || u.Def.Speed <= 0 {
		return nil, false
	}
	o = &u.Orders[0]
	if o.Kind == OrderEngage && len(u.Orders) > 1 {
		o, fighting = &u.Orders[1], true
	}
	if o.Kind != OrderAttackMove || o.March == 0 || o.Pace <= 0 || o.Body != u.Body || !nav.Paths(moves(u.Def)) {
		return nil, false
	}
	return o, fighting || u.combat.target != 0
}

// updateMarch sets how far each unit is ahead of where the front of its army should be
// (Unit.ahead). Nobody waits once a part of the army fights: that part needs the rest.
func (w *World) updateMarch() {
	s := w.marchers[:0]
	w.battles = w.battles[:0]
	for _, u := range w.Units {
		u.ahead = 0
		o, fighting := u.inArmy()
		if o == nil {
			continue
		}
		if fighting {
			w.battles = append(w.battles, o.March)
		}
		s = append(s, marcher{u, o.March, moves(u.Def), w.wayLeft(u)})
	}
	w.marchers = s
	if len(s) == 0 {
		return
	}
	slices.Sort(w.battles)
	slices.SortFunc(s, func(a, b marcher) int {
		return cmp.Or(cmp.Compare(a.army, b.army), cmp.Compare(a.layer, b.layer), cmp.Compare(a.left, b.left), cmp.Compare(a.u.ID, b.u.ID))
	})
	for i := 0; i < len(s); {
		j, area := i, 0.0
		for ; j < len(s) && s[j].army == s[i].army && s[j].layer == s[i].layer; j++ {
			area += float64(s[j].u.Def.Radius * s[j].u.Def.Radius)
		}
		if _, busy := slices.BinarySearch(w.battles, s[i].army); !busy && j-i > 1 {
			rear := s[i+int(float64(marchShare*float64(j-i-1)))].left
			front := rear - float64(marchSpread*packed*math.Sqrt(area))
			for _, m := range s[i:j] {
				if m.left >= front {
					break
				}
				if m.left > front-marchClear && w.tight(m.u) {
					continue
				}
				if m.u.move.waited < marchWait+marchWaitEach*(j-i) {
					m.u.ahead = front - m.left
				}
			}
		}
		i = j
	}
}

// wayLeft is how far u still has to go on its army's orders.
func (w *World) wayLeft(u *Unit) float64 {
	b := w.Body(u.Body)
	k := 0
	if u.Orders[0].Kind == OrderEngage {
		k = 1
	}
	cur, sum := u.Pos.Norm(), 0.0
	if m := &u.move; k == 0 && m.planned && m.next < len(m.path) {
		sum = cur.AngleTo(m.path[m.next]) + m.after
	} else {
		sum = cur.AngleTo(u.Orders[k].Pos.Norm())
	}
	for i := k + 1; i < len(u.Orders) && u.Orders[i].March == u.Orders[k].March && u.Orders[i].Body == u.Body; i++ {
		sum += u.Orders[i-1].Pos.Norm().AngleTo(u.Orders[i].Pos.Norm())
	}
	return float64(sum * b.Radius)
}

// waits is the share of its speed a unit ahead of its army walks on with.
func (u *Unit) waits() float64 { return max(0, 1-u.ahead/marchSlack) }

// tight reports whether u stands in a narrow place or next to one, where it would be in the way.
func (w *World) tight(u *Unit) bool {
	b := w.Body(u.Body)
	l := moves(u.Def)
	for _, a := range b.Terrain.Neighbors[u.Cell] {
		if !b.Nav.Passable(l, a) {
			return true
		}
		for _, c := range b.Terrain.Neighbors[a] {
			if !b.Nav.Passable(l, c) {
				return true
			}
		}
	}
	return false
}
