package planetspec

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Symmetry: a planet of equal parts, so that every player has the same ground, the same
// metal and the same ways to the others. Titans' system designer can mirror a planet for the
// same reason. Here the parts are turned onto each other instead, in the ways that leave the
// mesh of cells as it is: that makes them equal to the last cell. Those are some of the turns
// of an icosahedron, which the mesh is made from.

// Parts are the numbers of equal parts that a planet can have, 0 for one that is as it comes.
var Parts = []int{0, 2, 3, 4, 6, 12}

// Turn is a turn around the middle of a planet, as the rows of its matrix.
type Turn [3]mathx.Vec3

// Of is where t takes v.
func (t Turn) Of(v mathx.Vec3) mathx.Vec3 { return mathx.V3(t[0].Dot(v), t[1].Dot(v), t[2].Dot(v)) }

// halfTurn is the one around axis, which has length 1.
func halfTurn(axis mathx.Vec3) Turn {
	row := func(a float64, one mathx.Vec3) mathx.Vec3 { return axis.Scale(float64(2 * a)).Sub(one) }
	return Turn{row(axis.X, mathx.V3(1, 0, 0)), row(axis.Y, mathx.V3(0, 1, 0)), row(axis.Z, mathx.V3(0, 0, 1))}
}

// Turns are those that take each of parts equal parts to the first, that one's own, which
// changes nothing, at the beginning. Together they are every way to put one on another.
func Turns(parts int) []Turn {
	none := Turn{mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1)}
	aroundX, aroundY := halfTurn(mathx.V3(1, 0, 0)), halfTurn(mathx.V3(0, 1, 0))
	third := Turn{mathx.V3(0, 0, 1), mathx.V3(1, 0, 0), mathx.V3(0, 1, 0)} // around (1, 1, 1): each axis goes to the next
	var from []Turn
	switch parts {
	case 2:
		from = []Turn{aroundY} // the poles stay, so both parts have the same climate
	case 3:
		from = []Turn{third}
	case 4:
		from = []Turn{aroundY, aroundX}
	case 6:
		gold := (1 + math.Sqrt(5)) / 2
		from = []Turn{third, halfTurn(mathx.V3(-1/gold, gold, -1).Scale(0.5))}
	case 12:
		from = []Turn{third, aroundY}
	default:
		return []Turn{none}
	}
	out := []Turn{none}
	for i := 0; i < len(out); i++ { // one after the other, until nothing new comes
		for _, f := range from {
			next := f.after(out[i])
			if !slices.ContainsFunc(out, func(t Turn) bool {
				return t[0].Dist(next[0])+t[1].Dist(next[1])+t[2].Dist(next[2]) < 0.01
			}) {
				out = append(out, next)
			}
		}
	}
	return out
}

// after is first u, then t.
func (t Turn) after(u Turn) Turn {
	col := [3]mathx.Vec3{mathx.V3(u[0].X, u[1].X, u[2].X), mathx.V3(u[0].Y, u[1].Y, u[2].Y), mathx.V3(u[0].Z, u[1].Z, u[2].Z)}
	var out Turn
	for i, r := range t {
		out[i] = mathx.V3(r.Dot(col[0]), r.Dot(col[1]), r.Dot(col[2]))
	}
	return out
}

// Facing is the direction along the ground at at that is turn clockwise from north.
func Facing(at mathx.Vec3, turn float64) mathx.Vec3 {
	north := northAt(at)
	return north.Scale(mathx.Cos(turn)).Add(north.Cross(at).Scale(mathx.Sin(turn)))
}

// TurnTo is how far to, seen from at, is clockwise from north.
func TurnTo(at, to mathx.Vec3) float64 {
	north := northAt(at)
	to = to.ProjectOnPlane(at)
	return mathx.Atan2(to.Dot(north.Cross(at)), to.Dot(north))
}

func northAt(at mathx.Vec3) mathx.Vec3 {
	north := mathx.V3(0, 1, 0).ProjectOnPlane(at)
	if north.Len() < 1e-6 {
		north = at.AnyPerp()
	}
	return north.Norm()
}

// In is s in another part of the planet, where t takes it.
func (s Stamp) In(t Turn) Stamp {
	to := t.Of(Facing(s.At, s.Turn))
	s.At = t.Of(s.At).Norm()
	s.Turn = TurnTo(s.At, to)
	return s
}
