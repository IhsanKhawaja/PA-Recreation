package sim

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// spotTaken is a unit's place on the ground that nobody else can have.
type spotTaken struct {
	at mathx.Vec3 // direction
	r  float64
}

const (
	fewSpots = 48  // up to so many taken, looking through all of them is quickest
	wideSpot = 2.0 // what is this many times as large as the unit to place is kept apart
)

// spots finds out whether a place is still free among those taken, many times over: for a
// unit of radius r on a planet of radius body.
type spots struct {
	r, body float64
	wide    []spotTaken              // looked through one by one: buildings, or everything if it is little
	cells   map[[3]int32][]spotTaken // the rest, by where it is, in cubes that reach as far as two units do
	cube    float64
}

func newSpots(taken []spotTaken, r, body float64) spots {
	s := spots{r: r, body: body, wide: taken}
	if len(taken) <= fewSpots {
		return s
	}
	s.wide, s.cells = nil, map[[3]int32][]spotTaken{}
	s.cube = float64((1+wideSpot)*r/body*(1+1e-6)) + 1e-9 // the chord is shorter than the arc
	for _, t := range taken {
		if t.r > float64(wideSpot*r) {
			s.wide = append(s.wide, t)
		} else {
			c := s.cell(t.at)
			s.cells[c] = append(s.cells[c], t)
		}
	}
	return s
}

func (s *spots) cell(at mathx.Vec3) [3]int32 {
	return [3]int32{int32(math.Floor(at.X / s.cube)), int32(math.Floor(at.Y / s.cube)), int32(math.Floor(at.Z / s.cube))}
}

// free reports whether nobody has the ground at dir.
func (s *spots) free(dir mathx.Vec3) bool {
	last, near := math.Inf(-1), 0.0 // most are as large as the one before
	hits := func(taken []spotTaken) bool {
		for i := range taken {
			t := &taken[i]
			if t.r != last {
				last, near = t.r, mathx.Cos((t.r+s.r)/s.body)
			}
			if dir.Dot(t.at) > near {
				return true
			}
		}
		return false
	}
	if hits(s.wide) {
		return false
	}
	if s.cells == nil {
		return true
	}
	c := s.cell(dir)
	for x := c[0] - 1; x <= c[0]+1; x++ {
		for y := c[1] - 1; y <= c[1]+1; y++ {
			for z := c[2] - 1; z <= c[2]+1; z++ {
				if hits(s.cells[[3]int32{x, y, z}]) {
					return false
				}
			}
		}
	}
	return true
}
