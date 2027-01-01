package planetspec

import (
	"errors"
	"fmt"
	"math"
)

// Belt is the asteroid belt of a system: a band of rocks around the sun, out of which one
// asteroid after the other comes into reach. They are small bodies like any other from then on,
// with metal and room for engines. Count 0 is no belt.
type Belt struct {
	Count   int     // how many come in a match
	Orbit   float64 // the middle of the band
	First   float64 // minutes until the first one
	Every   float64 // and from each to the next
	Radius  float64
	Metal   int
	Engines int // how many engines one takes to move
	Seed    uint64
}

// What a belt can be.
var (
	BeltCountRange  = Range{0, 8}
	BeltFirstRange  = Range{1, 40}
	BeltEveryRange  = Range{1, 20}
	BeltRadiusRange = Range{150, 250}
	BeltMetalRange  = Range{0, 20}
	EnginesRange    = Range{0, 25}
)

// BeltRoom is how far to each side of its middle a belt keeps clear of planets: the rocks go
// 1,300 out, and an asteroid is not to come into a planet's sky.
const BeltRoom = 1500

// UsualBelt is a belt of count asteroids, without a place yet.
func UsualBelt(count int, seed uint64) Belt {
	return Belt{Count: count, First: 12, Every: 4, Radius: 150, Metal: 6, Engines: 1, Seed: seed}
}

// AddBelt gives s a usual belt with count asteroids on the best free orbit, and reports whether
// there was one.
func (s *System) AddBelt(count int, seed uint64) bool {
	b := UsualBelt(count, seed)
	o, ok := s.freeBelt(float64(1.6 * s.sunOrbitOf(1)))
	if !ok {
		return false
	}
	b.Orbit = o
	s.Belt = b
	return true
}

// sunOrbitOf is how far from the sun body n's family is.
func (s *System) sunOrbitOf(n int) float64 {
	for s.Parent(n) != 0 {
		n = s.Parent(n)
	}
	return s.OrbitOf(n)
}

// beltClash is the body whose family is in the way of a belt at o, 0 for none.
func (s *System) beltClash(o float64) int {
	for n := 1; n <= s.Bodies(); n++ {
		if s.Parent(n) == 0 && math.Abs(s.OrbitOf(n)-o) < s.reach(n)+BeltRoom {
			return n
		}
	}
	return 0
}

// freeBelt is the free orbit for a belt that is nearest to o, and whether there is one.
func (s *System) freeBelt(o float64) (float64, bool) {
	least := math.Max(SunOrbitRange.Min, float64(sunReach*s.Home.Radius)+BeltRoom)
	for off := 0.0; off < SunOrbitRange.Max; off += 250 {
		for _, at := range [2]float64{o + off, o - off} {
			if at = float64(math.Round(at/250) * 250); at >= least && at <= SunOrbitRange.Max && s.beltClash(at) == 0 {
				return at, true
			}
		}
	}
	return o, false
}

func (s *System) checkBelt() error {
	b := &s.Belt
	if b.Count == 0 {
		if *b != (Belt{}) {
			return errors.New("a belt without asteroids says more than that")
		}
		return nil
	}
	if err := inRange([]limited{{"the belt's asteroids", float64(b.Count), BeltCountRange}, {"the belt's orbit", b.Orbit, SunOrbitRange}, {"the belt's first asteroid", b.First, BeltFirstRange},
		{"the belt's time between asteroids", b.Every, BeltEveryRange}, {"the belt's asteroid radius", b.Radius, BeltRadiusRange}, {"the belt's metal", float64(b.Metal), BeltMetalRange}, {"the belt's engines", float64(b.Engines), EnginesRange}}); err != nil {
		return err
	}
	if b.Orbit < float64(sunReach*s.Home.Radius)+BeltRoom {
		return errors.New("the asteroid belt is too close to the sun: move it farther out")
	}
	if n := s.beltClash(b.Orbit); n > 0 {
		return fmt.Errorf("%s is too close to the asteroid belt: move one of them", s.called(n))
	}
	return nil
}

// fitBelt is the belt with every number inside its range.
func (b Belt) fitBelt() Belt {
	b.Count = int(BeltCountRange.Clamp(float64(b.Count)))
	if b.Count == 0 {
		return Belt{}
	}
	b.Orbit, b.First, b.Every, b.Radius = SunOrbitRange.Clamp(b.Orbit), BeltFirstRange.Clamp(b.First), BeltEveryRange.Clamp(b.Every), BeltRadiusRange.Clamp(b.Radius)
	b.Metal, b.Engines = int(BeltMetalRange.Clamp(float64(b.Metal))), int(EnginesRange.Clamp(float64(b.Engines)))
	return b
}

// settleBelt moves the belt out of the way of the planets, as little as it can.
func (s *System) settleBelt() {
	if s.Belt.Count > 0 && (s.beltClash(s.Belt.Orbit) > 0 || s.Belt.Orbit < float64(sunReach*s.Home.Radius)+BeltRoom) {
		if o, ok := s.freeBelt(s.Belt.Orbit); ok {
			s.Belt.Orbit = o
		}
	}
}

// MoveBelt is s with the belt as near to orbit as the planets let it.
func (s System) MoveBelt(orbit float64) System {
	if s.Belt.Count > 0 {
		s.Belt.Orbit = orbit
		s.settleBelt()
	}
	return s
}
