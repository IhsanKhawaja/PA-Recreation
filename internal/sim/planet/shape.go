package planet

import (
	"math"
	"math/rand/v2"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What a designed planet can have that the usual one doesn't (PD-4).

// scale is what the noise coordinates are multiplied by: 1/2 to 2.
func (s Shape) scale() float64 {
	if s.Scale < 0 {
		return 1 / (1 - s.Scale)
	}
	return 1 + s.Scale
}

// gas makes pl a gas giant: a smooth ball of nothing to stand on. Its cells are
// all Water, so everything that keeps units and buildings on land refuses it.
func (pl *Planet) gas() *Planet {
	pl.SeaLevel = pl.Radius
	for i := range pl.Cells {
		pl.Heights[i], pl.Water[i] = float64(pl.Radius*0.99), true
	}
	pl.loc = geo.NewLocator(pl.Cells, pl.Neighbors, pl.Triangles)
	return pl
}

// Sails reports whether ships can be on the cells that are Water.
func (pl *Planet) Sails() bool { return pl.Kind.Sails() }

// Naval returns where ships can be (the nav naval layer): Water, but nowhere on
// lava or gas.
func (pl *Planet) Naval() []bool {
	if pl.Sails() {
		return pl.Water
	}
	return make([]bool, len(pl.Water))
}

// deckSize is about how wide the square decks of a metal planet are, world units.
const deckSize = 70.0

// deck is the middle of the square of a metal planet that d lies in. Noise read
// there instead of at d gives plateaus and trenches with straight sides.
func deck(d mathx.Vec3, radius float64) mathx.Vec3 {
	ax, ay, az := math.Abs(d.X), math.Abs(d.Y), math.Abs(d.Z)
	most := max(ax, ay, az)
	n := max(1, math.Round(float64(2*radius)/deckSize)) // squares along the edge of each side of a cube
	snap := func(v float64) float64 {
		q := math.Floor(float64((v/most+1)*0.5*n)) + 0.5
		return float64(min(q, n-0.5)/n*2) - 1
	}
	switch most {
	case ax:
		return mathx.V3(math.Copysign(1, d.X), snap(d.Y), snap(d.Z)).Norm()
	case ay:
		return mathx.V3(snap(d.X), math.Copysign(1, d.Y), snap(d.Z)).Norm()
	}
	return mathx.V3(snap(d.X), snap(d.Y), math.Copysign(1, d.Z)).Norm()
}

const (
	craterSalt   = 0x637261746572 // "crater"
	craterMost   = 90             // craters with Shape.Craters at 1, on a planet of radius 500
	craterDeep   = 0.13           // depth of a crater against its radius: walls that land units can climb
	craterRim    = 0.35           // height of its rim against its depth
	craterSmall  = 22.0           // smallest radius, world units
	craterSpread = 5.0            // the largest is this many times as wide
)

// addCraters digs craters all over pl, before it has a sea.
func addCraters(pl *Planet, seed uint64, amount float64) {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	size := pl.Radius / 500
	n := int(math.Round(float64(float64(amount*craterMost) * float64(size*size))))
	for k := range n {
		// Evenly over the ball, most of them small.
		z := float64(rng.Float64()*2) - 1
		a := float64(rng.Float64() * 2 * math.Pi)
		q := math.Sqrt(max(0, 1-float64(z*z)))
		at := mathx.V3(float64(q*mathx.Cos(a)), z, float64(q*mathx.Sin(a)))
		u := rng.Float64()
		r := float64(craterSmall * (1 + float64((craterSpread-1)*float64(u*float64(u*u)))))
		if pl.parts == nil {
			pl.bowl(at, min(r, float64(pl.Radius*0.4)), float64(r*craterDeep))
			continue
		}
		if k%pl.Parts() == 0 { // as many as without parts
			for _, t := range pl.parts.turns {
				pl.bowl(t.Of(at).Norm(), min(r, float64(pl.Radius*0.4)), float64(r*craterDeep))
			}
		}
	}
	pl.parts.even(pl.Heights)
}

// bowl digs a round crater of radius r and the given depth at at, with a rim
// around it.
func (pl *Planet) bowl(at mathx.Vec3, r, depth float64) {
	reach := float64(1.5 * r)
	near := mathx.Cos(min(reach/pl.Radius, math.Pi))
	for i, c := range pl.Cells {
		dot := c.Dot(at)
		if dot < near {
			continue
		}
		x := float64(mathx.Acos(mathx.Clamp(dot, -1, 1))*pl.Radius) / r // 0 in the middle, 1 on the rim
		rim := float64(depth * craterRim)
		if x < 1 {
			pl.Heights[i] += float64(float64(float64(x*x)*(depth+rim)) - depth)
		} else {
			f := (1.5 - x) / 0.5
			pl.Heights[i] += float64(rim * float64(f*f))
		}
	}
}
