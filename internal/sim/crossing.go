package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Bodies that meet on their own orbits: two on one path, of which one goes around the other way
// (planetspec/against.go). Where and when is known from the start of the match, everybody sees it
// (Body.hit, as for a body that engines have sent off), and it is the end of both. Nothing
// prevents it but to push one of them away. Whoever is left then dies in the same tick, which
// is a tie.
//
// The match is to last that long from its start, not from when its players began to look for a place:
// during the landing phase the two stand still.

// findCrossings finds the bodies that meet.
func (w *World) findCrossings() {
	for i, a := range w.Bodies {
		for _, b := range w.Bodies[i+1:] {
			if a.cross == 0 && b.cross == 0 && a.against(b) {
				at := w.meetAt(a, b)
				a.cross, a.crossAt = b.ID, at
				b.cross, b.crossAt = a.ID, at
			}
		}
	}
	w.foresee()
}

// against reports whether a and b are on one path and come toward each other.
func (b *Body) against(o *Body) bool {
	p, q := b.Orbit, o.Orbit
	return p != nil && q != nil && b.Comes == 0 && o.Comes == 0 && p.Back != q.Back && p.Parent == q.Parent &&
		p.Radius == q.Radius && p.Inclination == q.Inclination && p.Node == q.Node
}

// meetAt is the first tick from now on in which a and b, for which against is true, touch.
func (w *World) meetAt(a, b *Body) uint64 {
	if a.Orbit.Back {
		a, b = b, a
	}
	o, touch := a.Orbit, a.Radius+b.Radius
	angle := func(b *Body) float64 {
		pos, _ := b.Orbit.At(w.tick) // turned back into the plane of the orbit
		c, s := mathx.Cos(o.Inclination), mathx.Sin(o.Inclination)
		return mathx.Atan2(float64(pos.Y*s)+float64(pos.Z*c), pos.X)
	}
	apart := angle(b) - angle(a)
	apart -= float64(2 * math.Pi * math.Floor(apart/(2*math.Pi)))
	close := float64(2 * mathx.Asin(min(touch/float64(2*o.Radius), 1)))
	in := float64(float64(float64(apart-close)/(4*math.Pi)) * float64(o.PeriodTicks))
	at := w.tick + uint64(max(in-2, 0))
	for range 8 { // to the tick
		p, _ := a.Orbit.At(at)
		if q, _ := b.Orbit.At(at); p.Dist(q) < touch {
			break
		}
		at++
	}
	return at
}

// holdCrossings is for a tick of the landing phase.
func (w *World) holdCrossings() {
	for _, b := range w.Bodies {
		if b.cross != 0 {
			b.Orbit.still = true
			b.crossAt++
			b.hitAt++
		}
	}
}

// startCrossings has them go on from where they stand.
func (w *World) startCrossings() {
	for _, b := range w.Bodies {
		if o := b.Orbit; b.cross != 0 && o.still {
			o.still = false
			gone := float64(2*math.Pi*float64(w.tick%o.PeriodTicks)) / float64(o.PeriodTicks)
			if o.Back {
				gone = -gone
			}
			o.Phase -= gone
			b.cross, b.crossAt = 0, 0
		}
	}
	w.findCrossings()
}

// crossing reports whether b is still going to meet the one on its path.
func (w *World) crossing(b *Body) bool {
	o := w.Body(b.cross)
	return b.cross != 0 && o != nil && !b.loose && !o.loose && !b.broken && !o.broken
}
