package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

// Where new units wait. Every unit a factory builds gets a free spot of its own:
// around the factory's rally point, or in rows in front of the factory if it has none, with
// a way out between them. Without that, all of them stood at the exit or pushed for the
// same point.

const (
	rallySpots = 400 // spots tried around a rally point, nearest first
	exitRows   = 12  // rows in front of a factory
	exitSide   = 4   // spots in a row on each side of the way out
	exitClear  = 12.0
	spotGap    = 1.0 // room between two units, world units
)

// spotTaken is a unit's place on the ground that nobody else can have.
type spotTaken struct {
	at mathx.Vec3 // direction
	r  float64
}

// rallySpot is the place near rally for a new unit of d from factory f: rally
// itself, or the nearest free ground around it.
func (w *World) rallySpot(f *Unit, d *defs.Def, rally mathx.Vec3) mathx.Vec3 {
	b := w.Body(f.Body)
	at := rally.Norm()
	step := float64(2*d.Room()) + spotGap
	taken := w.spotsNear(f, d, at, float64(step*math.Sqrt(rallySpots)))
	goal := b.Terrain.CellAt(at)
	if nav.Paths(moves(d)) && b.Nav != nil && !b.Nav.Passable(moves(d), goal) {
		return rally
	}
	ahead := defaultForward(at)
	left := at.Cross(ahead)
	for k := range rallySpots {
		// A sunflower's seeds: evenly spread, farther out one by one.
		a, r := float64(float64(k)*2.399963229728653), float64(step*math.Sqrt(float64(k)))
		dir, _ := advance(at, ahead.Scale(mathx.Cos(a)).Add(left.Scale(mathx.Sin(a))), r/b.Radius)
		if free(taken, dir, d.Room(), b.Radius) && w.canWait(b, d, dir, goal) {
			if k == 0 {
				return rally
			}
			return dir.Scale(rally.Len())
		}
	}
	return rally
}

// exitSpot is a free place in the rows in front of factory f for a new unit of
// d that came out at dir from, zero if there is none.
func (w *World) exitSpot(f *Unit, d *defs.Def, from mathx.Vec3) mathx.Vec3 {
	b := w.Body(f.Body)
	up := f.Pos.Norm()
	ahead := from.ProjectOnPlane(up).Norm() // it may have come out at the side
	if ahead == (mathx.Vec3{}) || !nav.Paths(moves(d)) || b.Nav == nil {
		return mathx.Vec3{}
	}
	left := up.Cross(ahead)
	step := float64(2*d.Radius) + spotGap
	first := f.Def.Radius + float64(3*d.Radius) + exitClear
	taken := w.spotsNear(f, d, up, first+float64(step*(exitRows+exitSide)))
	goal := b.Terrain.CellAt(from)
	for row := range exitRows {
		for k := range 2 * exitSide {
			side := float64(k/2 + 1)
			if k%2 == 1 {
				side = -side
			}
			x, y := first+float64(step*float64(row)), float64(step*side)
			dir := up.Scale(b.Radius).Add(ahead.Scale(x)).Add(left.Scale(y)).Norm()
			if free(taken, dir, d.Radius, b.Radius) && w.canWait(b, d, dir, goal) {
				return dir.Scale(b.Radius)
			}
		}
	}
	return mathx.Vec3{}
}

// canWait reports whether a unit of d can walk to dir from cell goal.
func (w *World) canWait(b *Body, d *defs.Def, dir mathx.Vec3, goal int32) bool {
	return !nav.Paths(moves(d)) || b.Nav == nil || b.Nav.Reachable(moves(d), b.Terrain.CellAt(dir), goal)
}

// spotsNear lists the places taken within r of dir on f's planet: where units on
// d's layer stand or are to end up, and structures with some room to get by. Enemies count
// only once f's owner sees them, or a spot left out would give them away.
func (w *World) spotsNear(f *Unit, d *defs.Def, dir mathx.Vec3, r float64) []spotTaken {
	near := mathx.Cos(math.Min(math.Pi, r/w.Body(f.Body).Radius))
	var out []spotTaken
	for _, u := range w.Units {
		if u.Body != f.Body || u.Layer != d.Layer {
			continue
		}
		if !w.unitVisibleTo(f.Owner, u) {
			continue
		}
		at, size := u.Pos.Norm(), u.Def.Room()
		if u.Def.Speed <= 0 {
			if !solidLayer(d.Layer) {
				continue
			}
			size += d.Radius
		} else if n := len(u.plans()); n > 0 {
			o := &u.plans()[n-1]
			if o.Kind != OrderMove || o.Body != u.Body {
				continue // it won't stay
			}
			at = o.Pos.Norm()
		}
		if at.Dot(dir) > near {
			out = append(out, spotTaken{at, size})
		}
	}
	return out
}

// free reports whether nobody has the ground for a unit of radius r at dir.
func free(taken []spotTaken, dir mathx.Vec3, r, body float64) bool {
	for _, t := range taken {
		if dir.Dot(t.at) > mathx.Cos((t.r+r)/body) {
			return false
		}
	}
	return true
}
