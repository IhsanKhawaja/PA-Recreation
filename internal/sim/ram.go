package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Bodies out of their orbits, after the Halleys of Planetary Annihilation: Titans.
//
//   - A system says how many Planet Engines each of its bodies takes (Body.Engines), and
//     they can be built on no others. Everybody sees them from their first stone.
//   - Once as many of one side's are finished, its players can send the body into any other
//     one (CmdRam). Its way is internal/flight's. Whatever is on it stays there. Nobody can be
//     sent to it any more, missiles included, but what is on its way arrives, and who is there
//     can leave, and come and go through a teleporter.
//   - It is stopped by whoever destroys so many of the engines that too few are left, or called off
//     by its side (CmdStop). Then it goes into an orbit around the sun from where it is. In
//     the last finalTicks nothing stops it.
//   - It hits whatever gets in its way first. Both are gone, however large they are
//     (breakApart), and with them everybody there.
//   - What circled either of them goes into an orbit of its own around the sun, and so does what
//     circles a body that is sent off. Those can run into others too.
//
// Where a body is at a tick follows from the orbits and from when it was sent off, and from
// nothing that happens in between, so that ships on their way know where it will be.

// ram is a body's way into another one.
type ram struct {
	flight.Ram
	to protocol.BodyID
	by protocol.PlayerID
}

// slip is what is left of a body's motion when it comes into an orbit: it drifts out of it at
// first, and back in.
type slip struct {
	vel mathx.Vec3 // how much faster it was than the orbit
	at  uint64
}

const (
	finalTicks = 5 * TickRate // as long as a Worldbreaker's bomb falls: cracks run over both bodies
	slipFor    = 8.0          // seconds
	seeTicks   = 5            // between two looks at where the bodies will be ...
	seeFast    = 2            // ... and while one is on its way
	seeAhead   = 120 * TickRate
	seeAgain   = 20 * TickRate
	deepTouch  = 0.97 // of both radii together: how far apart the middles are in the end
)

// off is how far b is from its orbit at a tick because of s, and how fast that changes.
func (s slip) off(tick uint64) (pos, vel mathx.Vec3) {
	x := float64(float64(tick-min(tick, s.at)) * TickDT)
	if s.at == 0 || x >= slipFor {
		return pos, vel
	}
	k := 1 - x/slipFor
	return s.vel.Scale(float64(x * k * k)), s.vel.Scale(float64(k * (k - float64(2*x)/slipFor)))
}

// around is where b is on its orbit at a tick, and how fast, against what it circles. A moon that has been sent off
// has left its orbit, and soon stops there: it would be around its planet twice on the way.
func (b *Body) around(tick uint64) (pos, vel mathx.Vec3) {
	at := tick
	if b.ram != nil && b.Orbit.Parent != 0 && tick > b.ram.Start {
		sec := float64(float64(tick-b.ram.Start) * TickDT)
		pos, vel = b.Orbit.at(float64(b.ram.Start) + float64(flight.Ease(sec)*TickRate))
	} else {
		pos, vel = b.Orbit.At(at)
	}
	if b.slip.at != 0 {
		p, v := b.slip.off(tick)
		pos, vel = pos.Add(p), vel.Add(v)
	}
	return pos, vel
}

// posAt is where body i of w.Bodies is at a tick. Nothing leads back to it: a body can be sent only to
// one that is on an orbit, and so is all that that one circles.
func (w *World) posAt(i int, tick uint64) mathx.Vec3 {
	from, to := w.ends(i, tick)
	if b := w.Bodies[i]; b.ram != nil {
		return b.ram.At(from, to, b.ram.Done(float64(tick)))
	}
	return from
}

// ends is where the orbit of body i has it at a tick, and where the one is that it is on its way to.
func (w *World) ends(i int, tick uint64) (from, to mathx.Vec3) {
	b := w.Bodies[i]
	if from = b.Pos; b.Orbit != nil {
		from, _ = b.around(tick)
		if j := w.bodyIndex(b.Orbit.Parent); j >= 0 {
			from = from.Add(w.posAt(j, tick))
		}
	}
	if b.ram != nil {
		to = w.posAt(w.bodyIndex(b.ram.to), tick)
	}
	return from, to
}

// enginesOf is how many finished Planet Engines on b push for player by: its side's.
func (w *World) enginesOf(b *Body, by protocol.PlayerID) (n int) {
	for _, u := range w.Units {
		if u.Def.Engine && u.Body == b.ID && u.Built >= 1 && u.Health > 0 && w.allied(u.Owner, by) {
			n++
		}
	}
	return n
}

// startRam is CmdRam for u, one of the engines. All of them together get the same order; the
// first one carries it out.
func (w *World) startRam(u *Unit, c protocol.Command) {
	b, to := w.Body(u.Body), w.Body(c.Body)
	if !u.Def.Engine || b == nil || to == nil || b == to || b.Engines <= 0 || b.ram != nil || to.ram != nil ||
		b.Ends != 0 || to.Ends != 0 || c.Pos.Norm() == (mathx.Vec3{}) || w.enginesOf(b, u.Owner) < b.Engines {
		return
	}
	for _, m := range w.Bodies {
		if m.Orbit != nil && m.Orbit.Parent == b.ID && m.ram == nil {
			w.settleBody(m)
		}
	}
	if b.Orbit == nil {
		b.Orbit = w.orbitFrom(b.Pos)
	}
	b.ram = &ram{to: to.ID, by: u.Owner, Ram: flight.NewRam(w.tick, TickRate, b.Pos, to.Pos, c.Pos,
		float64(deepTouch*(b.Radius+to.Radius)), w.cfg.Sun)}
	if p := w.Body(b.Orbit.Parent); p != nil && p != to {
		b.ram.Ram = b.ram.Around(b.Pos, to.Pos, p.Pos, b.Radius+p.Radius+flight.Clear)
	}
	b.ram.Push, b.ram.Face = w.pushOf(b, u.Owner), b.faceSince(w.tick)
	b.loose, b.mover = true, u.Owner
	w.newWays()
}

// pushOf is which way the engines of by's side push b: away from where most of them stand together.
func (w *World) pushOf(b *Body, by protocol.PlayerID) mathx.Vec3 {
	var ups []mathx.Vec3
	for _, u := range w.Units {
		if u.Def.Engine && u.Body == b.ID && u.Built >= 1 && u.Health > 0 && w.allied(u.Owner, by) {
			ups = append(ups, u.Pos.Norm())
		}
	}
	var best mathx.Vec3
	most := 0
	for _, a := range ups {
		var sum mathx.Vec3
		n := 0
		for _, o := range ups {
			if a.Dot(o) > 0.35 {
				sum, n = sum.Add(o), n+1
			}
		}
		if n > most {
			best, most = sum, n
		}
	}
	return best.Norm().Neg()
}

// facing is how body i is turned now: along its way with its engines behind it, and after one was called off on
// its way back to how it always was.
func (w *World) facing(i int) mathx.Quat {
	b := w.Bodies[i]
	if r := b.ram; r != nil {
		from, to := w.ends(i, w.tick)
		j, before := w.bodyIndex(r.to), max(w.tick, 1)-1
		moves := w.posAt(i, w.tick+1).Sub(w.posAt(j, w.tick+1)).Sub(w.posAt(i, before).Sub(w.posAt(j, before)))
		if w.tick >= r.End {
			moves = mathx.Vec3{}
		}
		return r.Facing(from, to, r.Done(float64(w.tick)), moves)
	}
	return b.faceSince(w.tick)
}

// faceSince is that for a body that isn't on its way anywhere.
func (b *Body) faceSince(tick uint64) mathx.Quat {
	x := float64(float64(tick-min(tick, b.slip.at))*TickDT) / slipFor
	if b.slip.at == 0 || x >= 1 || b.face.Still() {
		return mathx.Quat{}
	}
	return b.face.To(mathx.Quat{}, float64(float64(x*x)*(3-float64(2*x))))
}

// stopRam calls b's way off for a player of the side that sent it.
func (w *World) stopRam(b *Body, by protocol.PlayerID) {
	if b != nil && b.ram != nil && b.Ends == 0 && w.allied(b.ram.by, by) {
		w.settleBody(b)
		w.newWays()
	}
}

// settleBody puts b into an orbit around the sun from where it is. Without a sun it stays there.
func (w *World) settleBody(b *Body) {
	vel := b.Vel
	b.face = w.facing(slices.Index(w.Bodies, b))
	b.ram, b.slip, b.loose = nil, slip{at: max(w.tick, 1)}, true
	if b.Orbit = w.orbitFrom(b.Pos); w.cfg.Sun {
		_, v := b.Orbit.At(w.tick)
		b.slip = slip{vel: vel.Sub(v), at: max(w.tick, 1)}
	}
}

// orbitFrom is the orbit around the sun of something that is at pos now, and without a sun one on
// which it stays there.
func (w *World) orbitFrom(pos mathx.Vec3) *Orbit {
	// The plane that it is highest in right now: the one that leans the least.
	flat := math.Sqrt(float64(pos.X*pos.X) + float64(pos.Z*pos.Z))
	far := pos.Len()
	o := &Orbit{Radius: far, PeriodTicks: 1 << 50, Inclination: mathx.Atan2(pos.Y, flat), Node: mathx.Atan2(pos.X, pos.Z), Phase: math.Pi / 2}
	if w.cfg.Sun {
		o.PeriodTicks = max(uint64(math.Round(float64(far*sunYear))), 1)
		o.Phase -= float64(2*math.Pi*float64(w.tick%o.PeriodTicks)) / float64(o.PeriodTicks)
	}
	return o
}

// newWays works out again what follows from the ways of the bodies, after one of them has changed.
func (w *World) newWays() {
	w.ahead = bodyForecast{}
	w.foresee()
	for _, u := range w.Units {
		if u.transit.to != 0 && u.Health > 0 && w.Body(u.transit.to) != nil {
			u.transit.due = w.forecast(u)
		}
	}
}

// foresee looks ahead for what each body that has left its orbit runs into, if all goes on
// as it is: all the way of one that was sent off, seeAhead for the others.
func (w *World) foresee() {
	last, fast := uint64(0), uint64(0)  // fast: until when one is on its way
	over := make([]bool, len(w.Bodies)) // they have met something, or aren't there
	for i, b := range w.Bodies {
		b.hit, b.hitAt = 0, 0
		if over[i] = b.broken; w.crossing(b) {
			b.hit, b.hitAt = b.cross, b.crossAt
		}
		if b.loose && !b.broken {
			last = max(last, w.tick+seeAhead)
			if b.ram != nil {
				last, fast = max(last, b.ram.End+seeTicks), max(fast, b.ram.End+seeTicks)
			}
		}
	}
	meet := func(i, j int, p []bodyPlace, tick uint64) bool {
		a, b := w.Bodies[i], w.Bodies[j]
		if b.cross != 0 && !b.loose && b.hit == b.cross && tick >= b.crossAt {
			return false // it isn't there any more
		}
		return i != j && !over[j] && tick >= b.Comes && p[i].pos.Dist(p[j].pos) < a.Radius+b.Radius
	}
	var now, near []bodyPlace
	step := uint64(seeTicks)
	for t := w.tick + 1; t <= last; t += step {
		if step = seeTicks; t <= fast {
			step = seeFast
		}
		now = w.placeBodies(now[:0], t, false)
		for i, b := range w.Bodies {
			if !b.loose || over[i] {
				continue
			}
			for j, o := range w.Bodies {
				if !meet(i, j, now, t) {
					continue
				}
				at := t
				for s := max(t-min(t, seeTicks), w.tick) + 1; s < t; s++ { // the first tick of them
					if near = w.placeBodies(near[:0], s, false); meet(i, j, near, s) {
						at = s
						break
					}
				}
				b.hit, b.hitAt, over[i], over[j] = o.ID, at, true, true
				if w.crossing(o) { // that one it won't meet
					if p := w.Body(o.cross); p.hit == o.ID {
						p.hit, p.hitAt = 0, 0
					}
					o.hit = 0
				}
				if o.loose || o.hit == 0 && o.cross != 0 {
					o.hit, o.hitAt = b.ID, at
				}
				break
			}
		}
	}
}

// updateRams stops what has lost its engines, looks ahead now and then, and settles the end of bodies that are
// about to run into each other.
func (w *World) updateRams() {
	some, changed := false, false
	for _, b := range w.Bodies {
		if b.broken || !b.loose && !w.crossing(b) {
			continue
		}
		some = true
		if b.ram != nil && b.Ends == 0 && (w.enginesOf(b, b.ram.by) < b.Engines || w.Body(b.ram.to) == nil) {
			w.settleBody(b)
			changed = true
		}
	}
	switch {
	case !some:
		return
	case changed:
		w.newWays()
	case w.tick%seeAgain == 0:
		w.foresee()
	}
	for _, b := range w.Bodies {
		if b.hit == 0 || b.broken || b.hitAt > w.tick+1+finalTicks {
			continue
		}
		at := max(b.hitAt, w.tick+1)
		for _, x := range [2]*Body{b, w.Body(b.hit)} {
			if x != nil && (x.Ends == 0 || x.Ends > at) {
				x.Ends, x.endedBy = at, b.mover
			}
		}
	}
}

// collide is for b, which breaks apart now: if it has run into another body, its rubble stays with
// that one's, and what circled it goes its own way.
func (w *World) collide(b *Body) {
	met := b.hit != 0 && b.hitAt <= w.tick+1
	for _, o := range w.Bodies {
		met = met || o.hit == b.ID && o.hitAt <= w.tick+1
	}
	if !met {
		return
	}
	for _, m := range w.Bodies {
		if m.Orbit != nil && m.Orbit.Parent == b.ID && m.ram == nil && !m.broken && m.Ends == 0 {
			w.settleBody(m)
		}
	}
	o := w.anyBody(b.hit)
	if o == nil || b.ram != nil && b.ram.to == o.ID || o.ram != nil {
		return
	}
	apart, face := b.Pos.Sub(o.Pos), w.facing(slices.Index(w.Bodies, b))
	b.ram = &ram{to: o.ID, by: b.mover, Ram: flight.NewRam(w.tick, 0, b.Pos, o.Pos, apart, apart.Len(), false)}
	b.ram.Face = face
}

// ---------------------------------------------------------------- asteroids

// asteroidSalt is for the asteroids' random numbers.
const asteroidSalt = 0x726F636B // "rock"

// golden is the golden angle: one place after the other that far around the belt, none come close.
const golden = 2.399963229728653

// newAsteroid is asteroid i, from 0, of cfg's belt. It is made with everything else and isn't there before
// its time has come.
func newAsteroid(cfg Config, i int) *Body {
	belt := cfg.Belt.Fit()
	m := planetspec.Moon{Kind: planetspec.Barren, Seed: belt.Seed + uint64(i)*0x9E3779B97F4A7C15, Radius: belt.Radius,
		Relief: 0.12, Metal: belt.Metal, Knobs: planetspec.Knobs{Rough: 0.8, Scale: -0.4, Plateaus: -1, Ravines: -1, Craters: 0.9, Clumps: -0.5},
		Around: planetspec.AroundSun, Orbit: belt.Orbit}
	rng := rand.New(rand.NewPCG(m.Seed^asteroidSalt, belt.Seed))
	t := planet.Generate(rng, groundOf(&m, cfg.Cliffs))
	look := lookOf(&m)
	look.Asteroid = true
	return &Body{
		ID:      protocol.BodyID(cfg.planets() + 1 + i),
		Name:    fmt.Sprintf("Asteroid %d", i+1),
		Radius:  m.Radius,
		Terrain: t,
		Nav:     nav.FromPlanet(t),
		Look:    look,
		Orbit:   designedOrbit(&m, 0, float64(belt.Seed%360)+float64(float64(i)*golden)),
		Engines: belt.Engines,
		Comes:   uint64(belt.Comes(i)*TickRate) + 1,
	}
}

// waitForLanding puts the asteroids off for as long as the landing phase took.
func (w *World) waitForLanding() {
	for _, b := range w.Bodies {
		if b.Comes != 0 {
			b.Comes += w.tick
		}
	}
}

// hashRam is what Hash has of b beside what every body always had.
func (b *Body) hashRam(u64 func(uint64), f64 func(float64)) {
	if b.Engines != 0 || b.Comes != 0 {
		u64(uint64(b.Engines) | 1<<36)
		u64(b.Comes)
	}
	if b.cross != 0 {
		u64(uint64(b.cross)<<8 | 2)
		u64(b.crossAt)
	}
	if !b.loose {
		return
	}
	vec := func(v mathx.Vec3) { f64(v.X); f64(v.Y); f64(v.Z) }
	u64(uint64(b.hit)<<16 | uint64(b.mover)<<8 | 1)
	u64(b.hitAt)
	if o := b.Orbit; o != nil {
		u64(uint64(o.Parent))
		f64(o.Radius)
		u64(o.PeriodTicks)
		f64(o.Phase)
		f64(o.Inclination)
		f64(o.Node)
	}
	vec(b.slip.vel)
	u64(b.slip.at)
	if r := b.ram; r != nil {
		u64(uint64(r.to)<<8 | uint64(r.by))
		u64(r.Start)
		u64(r.End)
		vec(r.Dir)
		f64(r.Touch)
		f64(r.Turn)
		vec(r.Via)
		vec(r.Aside)
		f64(r.Over)
		vec(r.Push)
	}
}
