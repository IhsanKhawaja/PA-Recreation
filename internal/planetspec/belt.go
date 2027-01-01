package planetspec

import (
	"errors"
	"fmt"
	"math"
)

// An asteroid belt, and the engines that push bodies out of their orbits, after
// Planetary Annihilation: Titans: a system can have a belt around its sun, out of which
// asteroids come one after the other, at times that whoever made the system sets. Players
// land on one, build a Halley there and send it into a planet, which is the end of both.
// Moons and planets can be moved too, where the system says with how many engines.

// Belt is the asteroid belt of a system. The zero value is none.
type Belt struct {
	Count   int     // how many asteroids come out of it, 0 = there is no belt
	Orbit   float64 // from the sun to its middle
	First   int     // seconds from the start of the match until the first one
	Every   int     // and from each to the next
	Radius  float64 // of an asteroid
	Metal   int     // metal spots on each
	Engines int     // Halleys it takes to move one
	Seed    uint64  // what they look like, and where on the belt they come out
}

// MaxAsteroids is how many can come out of a belt.
const MaxAsteroids = 12

// What a belt can be.
var (
	BeltOrbitRange = Range{5000, 52000}
	BeltFirstRange = Range{0, 3600}
	BeltEveryRange = Range{15, 1800}
	AsteroidRange  = Range{100, 250}
	AsteroidMetal  = Range{0, 12}
	EngineRange    = Range{1, 25} // Titans' system designer has no more either
	BeltCountRange = Range{0, MaxAsteroids}
	usualBeltOrbit = 16000.0
)

// How many engines a body takes where nobody says (Ihsan's numbers): three for an asteroid, and for a moon
// five to seven by its size.
const AsteroidEngines = 3

// MoonEngines is how many a moon of that radius takes.
func MoonEngines(radius float64) int {
	switch {
	case radius < 200:
		return 5
	case radius < 250:
		return 6
	}
	return 7
}

// BeltWidth is how far the rocks of a belt are from its middle, at most.
const BeltWidth = 1300

// beltRoom is how far planets, with everything that circles them, keep from the middle of a belt.
const beltRoom = BeltWidth + 200

// NewBelt is the belt that the designer begins with: the first asteroid in the eleventh minute, for
// matches take about 20.
func NewBelt(seed uint64) Belt {
	return Belt{Count: 6, Orbit: usualBeltOrbit, First: 600, Every: 180, Radius: 150, Metal: 6, Engines: AsteroidEngines, Seed: seed}
}

// Is reports whether there is a belt.
func (b Belt) Is() bool { return b.Count > 0 }

func (b Belt) limits() []limited {
	return []limited{{"asteroids", float64(b.Count), BeltCountRange}, {"orbit", b.Orbit, BeltOrbitRange}, {"first", float64(b.First), BeltFirstRange},
		{"every", float64(b.Every), BeltEveryRange}, {"radius", b.Radius, AsteroidRange}, {"metal", float64(b.Metal), AsteroidMetal}, {"engines", float64(b.Engines), EngineRange}}
}

func (b Belt) check() error {
	if !b.Is() {
		if b != (Belt{}) {
			return errors.New("the asteroid belt has no asteroids")
		}
		return nil
	}
	if err := inRange(b.limits()); err != nil {
		return fmt.Errorf("asteroid belt: %w", err)
	}
	return nil
}

// Fit is b with every number inside its range.
func (b Belt) Fit() Belt {
	if b.Count <= 0 {
		return Belt{}
	}
	whole := func(v int, r Range) int { return min(max(v, int(r.Min)), int(r.Max)) }
	b.Count, b.First, b.Every = whole(b.Count, BeltCountRange), whole(b.First, BeltFirstRange), whole(b.Every, BeltEveryRange)
	b.Metal, b.Engines = whole(b.Metal, AsteroidMetal), whole(b.Engines, EngineRange)
	b.Orbit, b.Radius = BeltOrbitRange.Clamp(b.Orbit), AsteroidRange.Clamp(b.Radius)
	return b
}

// Hash is 0 without a belt.
func (b Belt) Hash() uint64 {
	if b = b.Fit(); !b.Is() {
		return 0
	}
	return fold(14695981039346656037, 0x62656c74, uint64(b.Count), math.Float64bits(b.Orbit), uint64(b.First), uint64(b.Every),
		math.Float64bits(b.Radius), uint64(b.Metal), uint64(b.Engines), b.Seed) // "belt"
}

// Comes is how many seconds into the match asteroid i comes out, from 0.
func (b Belt) Comes(i int) int { return b.First + i*b.Every }

// checkBelt keeps what circles the sun out of the belt.
func (s *System) checkBelt() error {
	if !s.Belt.Is() {
		return nil
	}
	if s.Belt.Orbit < float64(sunReach*s.Home.Radius)+beltRoom {
		return errors.New("the asteroid belt is too close to the sun: move it farther out")
	}
	for n := 1; n <= s.Bodies(); n++ {
		if s.Parent(n) == 0 && math.Abs(s.OrbitOf(n)-s.Belt.Orbit) < s.reach(n)+beltRoom {
			return fmt.Errorf("the asteroid belt runs through %s: move one of them", s.called(n))
		}
	}
	return nil
}

// BeltAt is s with its belt at orbit, or as near to that as there is room for it.
func (s System) BeltAt(orbit float64) System {
	if !s.Belt.Is() {
		return s
	}
	from := float64(math.Round(BeltOrbitRange.Clamp(orbit)/orbitStep) * orbitStep)
	for off := 0.0; off <= BeltOrbitRange.Max; off += orbitStep {
		for _, o := range [2]float64{from + off, from - off} {
			if s.Belt.Orbit = BeltOrbitRange.Clamp(o); s.Belt.Orbit == o && s.checkBelt() == nil {
				return s
			}
		}
	}
	s.Belt.Orbit = from // there is none: Check says so
	return s
}

// Movable is s as the game makes it movable where nobody says: all moons with ground to build on, and no planets.
func (s System) Movable() System {
	for i := range s.All() {
		if m := &s.Moon[i]; !m.Kind.Gas() && s.Parent(i+2) != 0 {
			m.Engines = MoonEngines(m.Radius)
		}
	}
	return s
}

// AddBelt gives s the usual belt with count asteroids, on the free orbit nearest to a little way outside the
// first planet's, and reports whether there is one. Made-up systems have none until somebody asks for it.
func (s *System) AddBelt(count int, seed uint64) bool {
	top := 1
	for s.Parent(top) != 0 {
		top = s.Parent(top)
	}
	t := *s
	t.Belt = NewBelt(seed)
	t.Belt.Count = count
	if t = t.BeltAt(float64(1.6 * s.OrbitOf(top))); t.Check() != nil {
		return false
	}
	*s = t
	return true
}
