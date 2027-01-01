package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Bodies that run into each other (sim/ram.go, sim/crossing.go), as the player sees and orders it: which
// engines push what, where a body will be, and what there is to say of it. ramdraw.go is the
// pointer and the picture. No raylib calls here.

// ramTouch is how deep two bodies go into each other, of both radii (sim.deepTouch), and ramRate the
// ticks of a second.
const (
	ramTouch = 0.97
	ramRate  = 20
)

// ramOrder is what the selected Planet Engines can do.
type ramOrder struct {
	body  protocol.BodyID // what they stand on, 0 = there are none
	ids   selection       // the finished ones of the player's own that are selected
	have  int             // finished ones of the player's side there
	need  int
	going bool // it is on its way already, by the player's side
	last  bool // and nothing stops it any more
}

func (o ramOrder) ready() bool { return o.body != 0 && !o.going && o.need > 0 && o.have >= o.need }

// ramOrderOf is that for a selection of me's. Engines on more than one body: the first one's.
func ramOrderOf(s *protocol.Snapshot, sel selection, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) (o ramOrder) {
	forSelected(sel, s.Units, func(u *protocol.UnitState) {
		if !catalog[u.Def].Engine || u.Built < 1 || u.Owner != me || o.body != 0 && o.body != u.Body {
			return
		}
		o.body, o.ids = u.Body, append(o.ids, u.ID)
	})
	b, ok := findBody(*s, o.body)
	if !ok || b.Gone(s.Tick) {
		return ramOrder{}
	}
	o.have, o.need = enginesOn(s, o.body, me, catalog), b.Engines
	o.going, o.last = b.Ram.To != 0, b.Ends != 0
	return o
}

// enginesOn is how many finished engines of who's side stand on body.
func enginesOn(s *protocol.Snapshot, body protocol.BodyID, who protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) (n int) {
	for i := range s.Units {
		if u := &s.Units[i]; u.Body == body && u.Built >= 1 && allied(u.Owner, who) && catalog[u.Def].Engine {
			n++
		}
	}
	return n
}

// ramButtons are the command panel's buttons for them, before the others.
func ramButtons(o ramOrder) []cmdButton {
	switch {
	case o.body == 0 || o.last:
		return nil
	case o.going:
		return []cmdButton{{label: "Stop the engines", pic: picStop, act: ActStop, kind: actStop}}
	}
	return []cmdButton{{label: ramLabel(o), pic: picRam, act: ActSpecial, kind: actSpecial, mode: modeSpecial}}
}

// ramLabel is what the button is called: with too few engines it says how many there are.
func ramLabel(o ramOrder) string {
	if o.ready() {
		return "Ram a planet"
	}
	return fmt.Sprintf("Ram: %d of %d engines", o.have, o.need)
}

// ---------------------------------------------------------------- where bodies will be

// foresight is where the bodies of a snapshot will be.
type foresight struct {
	s, was *protocol.Snapshot // now, and a tick ago
	sun    bool
	sunAt  mathx.Vec3
}

func (a *App) foresight() foresight {
	return foresight{&a.curr, &a.prev, a.homeOrbitRadius() > 0, sunPosition(a.curr)}
}

func (f foresight) find(id protocol.BodyID) *protocol.BodyState {
	if i := slices.IndexFunc(f.s.Bodies, func(b protocol.BodyState) bool { return b.ID == id }); i >= 0 {
		return &f.s.Bodies[i]
	}
	return nil
}

// body is where b will be in sec seconds.
func (f foresight) body(b *protocol.BodyState, sec float64) mathx.Vec3 {
	if b.Ram.To != 0 {
		return f.under(b).at(sec)
	}
	return f.orbit(b, sec)
}

// orbit is that on the orbit it is on.
func (f foresight) orbit(b *protocol.BodyState, sec float64) mathx.Vec3 {
	center, rel, vel := f.sunAt, b.Pos.Sub(f.sunAt), b.Vel
	if p := f.find(b.Parent); p != nil {
		center, rel, vel = f.body(p, sec), b.Pos.Sub(p.Pos), b.Vel.Sub(p.Vel)
	} else if !f.sun {
		return b.Pos
	}
	rel, _ = flight.NewCircle(rel, vel).In(sec)
	return center.Add(rel)
}

// ramWay is a body's way into another one, from now on.
type ramWay struct {
	r        flight.Ram
	tick     uint64
	from, to func(sec float64) mathx.Vec3 // its old orbit, and the other one
}

// left is how many seconds it still takes.
func (w ramWay) left() float64 { return float64(w.r.End-min(w.tick, w.r.End)) / ramRate }

func (w ramWay) at(sec float64) mathx.Vec3 {
	sec = math.Min(sec, w.left())
	return w.r.At(w.from(sec), w.to(sec), w.r.Done(float64(w.tick)+sec*ramRate))
}

// under is the way that b is on.
func (f foresight) under(b *protocol.BodyState) ramWay {
	m := &b.Ram
	w := ramWay{tick: f.s.Tick, r: flight.Ram{Start: m.Start, End: m.End, Dir: m.At, Touch: m.Touch, Sun: f.sun, Turn: m.Turn, Via: m.Via, Aside: m.Aside, Over: m.Over, Pace: m.Pace}}
	to := f.find(m.To)
	if to == nil {
		to = b
	}
	w.to = func(sec float64) mathx.Vec3 { return f.orbit(to, sec) }
	// Its old orbit goes on as it did: how fast that is follows from the tick before.
	center, before := f.sunAt, mathx.Vec3{}
	p := f.find(b.Parent)
	was, ok := findBody(*f.was, b.ID)
	if ok = ok && f.s.Tick > f.was.Tick; ok {
		if before = was.Ram.From; was.Ram.To == 0 {
			before = was.Pos
		}
	}
	gone := float64(f.s.Tick-min(f.s.Tick, m.Start)) / ramRate
	slow := 1.0 // a moon leaves it
	if p != nil {
		center = p.Pos
		q, there := findBody(*f.was, p.ID)
		ok = ok && there
		before = before.Sub(q.Pos)
		slow = (flight.Ease(gone) - flight.Ease(gone-1.0/ramRate)) * ramRate
	} else {
		before = before.Sub(center)
	}
	rel, vel := m.From.Sub(center), mathx.Vec3{}
	if ok && (p != nil || f.sun) && gone > 0 {
		vel = rel.Sub(before).Scale(ramRate / (float64(f.s.Tick-f.was.Tick) * slow))
	}
	c := flight.NewCircle(rel, vel)
	w.from = func(sec float64) mathx.Vec3 {
		if p == nil {
			at, _ := c.In(sec)
			return center.Add(at)
		}
		at, _ := c.In(flight.Ease(gone+sec) - flight.Ease(gone))
		return f.body(p, sec).Add(at)
	}
	return w
}

// plan is the way that b would take to dir on to if it were sent off now.
func (f foresight) plan(b, to *protocol.BodyState, dir mathx.Vec3) ramWay {
	w := ramWay{tick: f.s.Tick, r: flight.NewRam(f.s.Tick, ramRate, b.Pos.Sub(f.sunAt), to.Pos.Sub(f.sunAt), dir, ramTouch*(b.Radius+to.Radius), f.sun)}
	w.to = func(sec float64) mathx.Vec3 { return f.orbit(to, sec) }
	w.from = func(sec float64) mathx.Vec3 { return f.orbit(b, sec) }
	if p := f.find(b.Parent); p != nil {
		if p.ID != to.ID {
			w.r = w.r.Around(b.Pos.Sub(f.sunAt), to.Pos.Sub(f.sunAt), p.Pos.Sub(f.sunAt), b.Radius+p.Radius+flight.Clear)
		}
		c := flight.NewCircle(b.Pos.Sub(p.Pos), b.Vel.Sub(p.Vel))
		w.from = func(sec float64) mathx.Vec3 { // it leaves that orbit
			rel, _ := c.In(flight.Ease(sec))
			return f.body(p, sec).Add(rel)
		}
	}
	return w
}

// meets is what b hits on way w and after how many seconds: what it was sent to, or what comes in between.
func (f foresight) meets(b, to *protocol.BodyState, w ramWay) (protocol.BodyID, float64) {
	const step = 0.1
	for sec := step; sec < w.left(); sec += step {
		at := w.at(sec)
		for i := range f.s.Bodies {
			o := &f.s.Bodies[i]
			if o.ID == b.ID || o.ID == to.ID || o.Parent == b.ID || o.Gone(f.s.Tick+uint64(sec*ramRate)) {
				continue
			}
			if at.Dist(f.body(o, sec)) < b.Radius+o.Radius {
				return o.ID, sec
			}
		}
	}
	return to.ID, w.left()
}

// ---------------------------------------------------------------- what there is to say

// bodyTitle is how a sentence begins that is about body id.
func bodyTitle(id protocol.BodyID, s *protocol.Snapshot) string {
	on := bodyLabel(id, *s)
	return strings.ToUpper(on[:1]) + on[1:]
}

// ramHint is what the pointer says while a body is being aimed, and whether a click sends it off. to is
// what the pointer is on, 0 for none, hits what the body would hit, in sec seconds.
func ramHint(s *protocol.Snapshot, from, to, hits protocol.BodyID, sec float64, me protocol.PlayerID) (text string, ok bool) {
	t, _ := findBody(*s, to)
	switch {
	case to == 0:
		return "Ram which planet?", false
	case to == from:
		return "That is the one that moves", false
	case t.Ram.To != 0:
		return bodyTitle(to, s) + " is on its way itself", false
	}
	text = fmt.Sprintf("Ram %s in %s", bodyLabel(to, *s), breakClock(int(sec*ramRate)))
	if hits != to {
		text = fmt.Sprintf("%s is in the way: hit in %s", bodyTitle(hits, s), breakClock(int(sec*ramRate)))
	}
	if u, there := findCommander(*s, me); there && (u.Body == hits || u.Body == from) {
		text += ", with your commander there"
	}
	return text, true
}

// ramLines are the lines at the top about bodies that run into others, the one that is the nearest first, and
// about the engines that are being built.
func ramLines(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) (out []topLine) {
	told := map[protocol.BodyID]bool{} // lookup only
	for i := range s.Bodies {
		b := &s.Bodies[i]
		if b.Hit == 0 || b.Gone(s.Tick) || told[b.ID] && b.Ram.To == 0 || b.Crossing && b.ID > b.Hit {
			continue
		}
		if o, ok := findBody(*s, b.Hit); !ok || b.Ram.To == 0 && o.Ram.To != 0 {
			continue // the other one's line says it
		}
		told[b.Hit] = true
		left := int(b.HitAt - min(s.Tick, b.HitAt))
		l := topLine{left: left, urgent: true, hostile: true, alert: alert{Kind: alertBreaker, Body: b.ID, Pos: mathx.V3(0, 1, 0)}}
		if b.Crossing {
			l.text = fmt.Sprintf("%s and %s collide in %s", bodyTitle(b.ID, s), bodyLabel(b.Hit, *s), breakClock(left))
			l.urgent = left < 5*60*breakTicks
		} else {
			l.text = fmt.Sprintf("%s hits %s in %s", bodyTitle(b.ID, s), bodyLabel(b.Hit, *s), breakClock(left))
			l.hostile = b.Ram.By == 0 || hostile(b.Ram.By, me)
			if b.Ram.To != 0 {
				l.alert.Pos = engineSite(s, b.ID, catalog)
				l.done = float64(s.Tick-min(s.Tick, b.Ram.Start)) / math.Max(float64(b.HitAt-min(b.HitAt, b.Ram.Start)), 1)
			}
		}
		out = append(out, l)
	}
	slices.SortStableFunc(out, func(a, b topLine) int { return a.left - b.left })
	if !slices.ContainsFunc(s.Bodies, func(b protocol.BodyState) bool { return b.Engines > 0 }) {
		return out
	}
	var sites []*protocol.UnitState // engines that are being built, the farthest of each body
	for i := range s.Units {
		u := &s.Units[i]
		if u.Built >= 1 || u.Body == 0 || !catalog[u.Def].Engine {
			continue
		}
		if k := slices.IndexFunc(sites, func(o *protocol.UnitState) bool { return o.Body == u.Body }); k < 0 {
			sites = append(sites, u)
		} else if u.Built > sites[k].Built {
			sites[k] = u
		}
	}
	for _, u := range sites {
		b, ok := findBody(*s, u.Body)
		if !ok || b.Ram.To != 0 || b.Gone(s.Tick) {
			continue
		}
		text := fmt.Sprintf("%s on %s: %.0f%% built", engineOwner(u.Owner, me), bodyLabel(b.ID, *s), math.Floor(100*u.Built))
		if b.Engines > 1 {
			text += fmt.Sprintf(", %d of %d ready", enginesOn(s, b.ID, u.Owner, catalog), b.Engines)
		}
		out = append(out, topLine{text: text, done: u.Built, hostile: hostile(u.Owner, me),
			alert: alert{Kind: alertBreaker, Body: b.ID, Pos: u.Pos, Unit: u.ID}})
	}
	return out
}

// engineOwner is how a line begins that is about a Planet Engine of owner's.
func engineOwner(owner, me protocol.PlayerID) string {
	switch {
	case owner == me:
		return "Your Planet Engine"
	case hostile(owner, me):
		return "Enemy Planet Engine"
	}
	return "Allied Planet Engine"
}

// engineSite is where the engines on body stand, a direction.
func engineSite(s *protocol.Snapshot, body protocol.BodyID, catalog map[protocol.DefID]protocol.DefInfo) mathx.Vec3 {
	for i := range s.Units {
		if u := &s.Units[i]; u.Body == body && catalog[u.Def].Engine {
			return u.Pos
		}
	}
	return mathx.V3(0, 1, 0)
}

// rams raises what everybody hears of bodies that are sent off, stopped, or about to meet, and of
// asteroids that come out of the belt.
func (t *alertTracker) rams(prev, curr *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	for i := range curr.Bodies {
		b := &curr.Bodies[i]
		was, ok := findBody(*prev, b.ID)
		if !ok || b.Gone(curr.Tick) {
			continue
		}
		if b.Comes != 0 && prev.Tick < b.Comes { // curr.Tick isn't: it is there
			raise(alertAsteroid, bodyTitle(b.ID, curr)+" is in reach", protocol.UnitState{Body: b.ID, Pos: mathx.V3(0, 1, 0)})
		}
		at := protocol.UnitState{Body: b.ID, Pos: mathx.V3(0, 1, 0)}
		if b.Ram.To != 0 || was.Ram.To != 0 {
			at.Pos = engineSite(curr, b.ID, catalog)
		}
		in := func(s *protocol.BodyState, tick uint64) int { return int(s.HitAt - min(tick, s.HitAt)) }
		switch {
		case b.Ram.To != 0 && was.Ram.To == 0:
			who := "Enemy engines push "
			if b.Ram.By == me {
				who = "Your engines push "
			} else if !hostile(b.Ram.By, me) {
				who = "Allied engines push "
			}
			to := b.Hit
			if to == 0 {
				to = b.Ram.To
			}
			raise(alertBreaker, fmt.Sprintf("%s%s into %s", who, bodyLabel(b.ID, *curr), bodyLabel(to, *curr)), at)
		case b.Ram.To == 0 && was.Ram.To != 0 && b.Ends == 0:
			raise(alertBreaker, fmt.Sprintf("%s has stopped: %s is safe", bodyTitle(b.ID, curr), bodyLabel(was.Ram.To, *curr)), at)
		case b.Hit != 0 && was.Hit == b.Hit && (b.Ram.To != 0 || b.Crossing && b.ID < b.Hit):
			for _, m := range [2]int{5, 1} {
				if n := m * 60 * breakTicks; in(&was, prev.Tick) > n && in(b, curr.Tick) <= n && (m == 1 || b.Crossing) {
					text := "one minute"
					if m > 1 {
						text = fmt.Sprintf("%d minutes", m)
					}
					raise(alertBreaker, fmt.Sprintf("%s until %s and %s collide", strings.ToUpper(text[:1])+text[1:], bodyLabel(b.ID, *curr), bodyLabel(b.Hit, *curr)), at)
				}
			}
		}
	}
}
