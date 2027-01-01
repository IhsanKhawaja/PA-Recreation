package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Shockwaves: what a big explosion does to everybody around it, friends too. A
// nuclear missile makes one where it lands, and a unit with a Blast where it
// dies. Its front runs out over the ground at waveSpeed (or Blast.Speed), and hurts each unit
// and structure once, in the tick it gets to its hit sphere. The damage stays
// almost the same for most of the way and falls away steeply at the end
// (waveForce).
//
// Distances run along the ground and not through it, so on a small moon the
// wave goes around the curve, and it needs longer to get up to what flies.
// Someone who drives into the wave is hit when they meet the front. Nothing
// outruns it, but the front may run out before it catches up. What appears
// behind the front, out of a factory or a teleporter, has missed it.

// waveSpeed is how fast the front runs, units per second: faster than any unit.
const waveSpeed = 120.0

// blastSpeed is how fast the front of what d leaves runs.
func blastSpeed(d *defs.Def) float64 {
	if d != nil && d.Blast.Speed > 0 {
		return d.Blast.Speed
	}
	return waveSpeed
}

// groundWave are the layers a death explosion on the ground or in the air reaches:
// everything but orbit. One up there reaches nothing else.
var groundWave = protocol.MaskOf(protocol.LayerLand, protocol.LayerNaval, protocol.LayerAir)

// shockwave is one that is under way.
type shockwave struct {
	id      protocol.WaveID
	from    *defs.Def // what blew up, or launched the missile
	body    protocol.BodyID
	at      mathx.Vec3 // planet-local
	damage  float64
	reach   float64
	front   float64 // how far out it is
	layers  protocol.LayerMask
	owner   protocol.PlayerID // gets the kills
	shooter protocol.EntityID
	struck  []protocol.EntityID // who had it, sorted
	seen    uint64              // bit 1<<player for each player who gets to see it
}

func (s *shockwave) hashInto(u64 func(uint64), f64 func(float64), vec func(mathx.Vec3)) {
	u64(uint64(s.id)<<32 | uint64(s.owner)<<16 | uint64(s.body))
	u64(uint64(s.shooter)<<32 | uint64(s.layers))
	vec(s.at)
	f64(s.damage)
	f64(s.reach)
	f64(s.front)
	u64(s.seen)
	u64(uint64(len(s.struck)))
	for _, id := range s.struck {
		u64(uint64(id))
	}
}

// waveForce is the share of its damage a wave still does at x of its reach (0..1):
// 1 - x^16. That is 97% at 80% of the way, 93% at 85%, 81% at 90%, 56% at 95%
// and nothing at the end.
func waveForce(x float64) float64 {
	if x >= 1 {
		return 0
	}
	x = max(x, 0)
	x = float64(x * x)
	x = float64(x * x)
	x = float64(x * x)
	return 1 - float64(x*x)
}

// explode starts a wave. A missile's is seen by everybody, like the missile
// itself; any other by its owner's team, by who sees the spot, and by those it hits.
func (w *World) explode(s shockwave, everybody bool) {
	b := w.Body(s.body)
	if s.damage <= 0 || s.reach <= 0 || b == nil {
		return
	}
	cell := int32(-1)
	if b.Terrain != nil {
		cell = b.Terrain.CellAt(s.at)
	}
	for i := range w.Players {
		if p := w.Players[i].ID; everybody || w.allied(p, s.owner) || w.CellVisible(p, s.body, cell) {
			s.seen |= 1 << p
		}
	}
	w.nextWaveID++
	s.id = w.nextWaveID
	w.waves = append(w.waves, s)
}

// explodeUnit is u's death explosion.
func (w *World) explodeUnit(u *Unit) {
	s := shockwave{from: u.Def, body: u.Body, at: hitCenter(u), damage: u.Def.Blast.Damage, reach: u.Def.Blast.Radius,
		layers: groundWave, owner: u.Owner, shooter: u.ID}
	if u.Layer == protocol.LayerOrbital {
		s.layers = protocol.MaskOf(protocol.LayerOrbital)
	}
	w.explode(s, u.Def.Fallout.Damage > 0) // nobody misses a beam up into the sky
	w.radiate(u)                           // fallout.go
}

// waveDist is how far a wave from at has to run to t's hit sphere: the way over
// the ground, and up or down.
func waveDist(at mathx.Vec3, t *Unit) float64 {
	c := hitCenter(t)
	r0, r1 := at.Len(), c.Len()
	arc := float64(float64(0.5*(r0+r1)) * mathx.Atan2(at.Cross(c).Len(), at.Dot(c)))
	return math.Sqrt(float64(arc*arc)+float64((r1-r0)*(r1-r0))) - t.Def.Radius
}

// updateWaves moves every wave on by one tick and hurts who its front has come
// to. The combat grid has to be up to date.
func (w *World) updateWaves() {
	keep := w.waves[:0]
	for _, s := range w.waves {
		was := s.front
		s.front = min(was+float64(blastSpeed(s.from)*TickDT), s.reach)
		had := len(s.struck)
		w.around(s.body, s.at, s.front, s.layers, 0, func(t *Unit) {
			if hitCenter(t).Sub(s.at).Len()-t.Def.Radius > s.front {
				return // the straight line is the shorter one, and quicker to work out
			}
			if _, ok := slices.BinarySearch(s.struck[:had], t.ID); ok {
				return
			}
			d := waveDist(s.at, t)
			if d > s.front || was > 0 && d < was-float64(2*float64((t.Def.Speed+ClimbRate)*TickDT)) {
				return // not yet, or it wasn't there when the front came by
			}
			s.struck = append(s.struck, t.ID)
			for i := range w.Players {
				if p := w.Players[i].ID; w.allied(p, t.Owner) {
					s.seen |= 1 << p
				}
			}
			if dmg := float64(s.damage * waveForce(d/s.reach)); dmg > 0 {
				w.hit(t, dmg, s.owner, s.shooter)
			}
		})
		if len(s.struck) > had {
			slices.Sort(s.struck)
		}
		if s.front < s.reach {
			keep = append(keep, s)
		}
	}
	clear(w.waves[len(keep):])
	w.waves = keep
}

// updateBlasts sets off the death explosion (Def.Blast) of every unit that died
// this tick, before removeDead takes them away. It hurts everyone near, friends
// too, on purpose: PA spares them since 2025, Ihsan wants them hurt. A unit
// whose wave kills another one with a Blast sets that one off as well.
func (w *World) updateBlasts() {
	for _, u := range w.Units {
		if u.Health <= 0 && !u.taken && u.Def.Blast.Damage > 0 && u.Body != 0 && u.Built >= 1 {
			w.explodeUnit(u)
		}
	}
}

// waveComing reports whether waves are on their way to all the commanders of a player who
// is still in the game.
func (w *World) waveComing() bool {
	for i := range w.Players {
		p := &w.Players[i]
		left, hit := 0, 0
		if p.Alive {
			w.reign(p, func(u *Unit) {
				if u.Health <= 0 {
					return
				}
				if left++; w.waveTo(u) {
					hit++
				}
			})
		}
		if left > 0 && hit == left {
			return true
		}
	}
	return false
}

// waveTo reports whether a wave is on its way to u.
func (w *World) waveTo(u *Unit) bool {
	for j := range w.waves {
		s := &w.waves[j]
		if _, had := slices.BinarySearch(s.struck, u.ID); had || s.body != u.Body || !s.layers.Has(u.Layer) {
			continue
		}
		if d := waveDist(s.at, u); d < s.reach && d >= s.front {
			return true
		}
	}
	return false
}

// waveStates is what viewer sees of the waves.
func (w *World) waveStates(viewer protocol.PlayerID) []protocol.WaveState {
	var out []protocol.WaveState
	for i := range w.waves {
		if s := &w.waves[i]; viewer == 0 || s.seen&(1<<viewer) != 0 {
			out = append(out, protocol.WaveState{ID: s.id, From: s.from.ID, Body: s.body, Pos: s.at, Front: s.front, Reach: s.reach, Force: waveForce(s.front / s.reach)})
		}
	}
	return out
}
