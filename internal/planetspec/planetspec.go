// Package planetspec describes a planet somebody designed (PD-1) and the other
// bodies of its solar system (PD-3, system.go): the few numbers their terrain is
// generated from, and how they are kept as JSON.
//
// It is plain data with no raylib and no sim, so the setup screen, the
// simulation (sim.Config.Planet and Moons) and the command line tools share it.
// The same numbers always give the same planets.
package planetspec

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Kind is what type of planet a body is (PD-4).
type Kind = protocol.PlanetKind

// The kinds.
const (
	Earth   = protocol.KindEarth
	Ocean   = protocol.KindOcean
	Lush    = protocol.KindLush
	Desert  = protocol.KindDesert
	Ice     = protocol.KindIce
	Volcano = protocol.KindVolcano
	Barren  = protocol.KindMoon
	Metal   = protocol.KindMetal
	Gas     = protocol.KindGas
)

// Knobs change a landscape away from the game's usual one. Each runs from -1 to
// 1, but Craters from 0; 0 is what every planet was before there were knobs.
type Knobs struct {
	Rough    float64 // small hills against large ones: -1 smooth, 1 rugged
	Scale    float64 // how many: -1 a few large continents, 1 a lot of small ones
	Plateaus float64 // how much of the land is raised: -1 none, 1 twice the usual
	Ravines  float64 // the same for ravines
	Craters  float64 // 0 none, 1 covered in them
	Heat     float64 // -1 ice, 1 tropics; for the climate, which is only how it looks
	Wet      float64 // -1 desert, 1 rainforest
	Trees    float64 // -1 none, 1 twice the usual, rocks too
	Clumps   float64 // metal: -1 spread out one by one, 1 a few rich fields
	Depth    float64 // how far down the ground under the water is: -1 shallow, 1 deep
}

// each lists the knobs with their names in a file.
func (k *Knobs) each() []knob {
	return []knob{{"rough", &k.Rough, KnobRange}, {"scale", &k.Scale, KnobRange}, {"plateaus", &k.Plateaus, KnobRange}, {"ravines", &k.Ravines, KnobRange},
		{"craters", &k.Craters, CraterRange}, {"heat", &k.Heat, KnobRange}, {"wet", &k.Wet, KnobRange}, {"trees", &k.Trees, KnobRange}, {"clumps", &k.Clumps, KnobRange}, {depthKnob, &k.Depth, KnobRange}}
}

// depthKnob came later than the others.
const depthKnob = "depth"

type knob struct {
	name string
	v    *float64
	r    Range
}

// Spec is a designed planet: the one everybody starts on, or (as a Moon)
// another body of its system.
type Spec struct {
	Name   string  // the first planet's is the whole system's; the others have none
	Called string  // the planet's own name, "" = none
	Seed   uint64  // the terrain's own seed: the match seed changes who starts where, not the planet
	Radius float64 // world units
	Water  float64 // fraction of the surface under water, or lava
	Relief float64 // highest ground above the base radius, as a fraction of it; plateaus keep it at 0.04 or so on the flattest
	Metal  int     // metal spots
	Kind   Kind
	Knobs  Knobs
	Stamps Stamps // what was placed on it by hand (PD-5)
	Start  bool   // players can start here too (Room): for a Moon, since everybody can on the first planet
	Moved  bool   // its ground is the one that its seed gives the other sort of body: it was made as a moon and is the first planet now, or the other way around
	Parts  int    // how many equal parts it has (symmetry.go), 0 = it is as it comes

	Engines int // how many Halleys it takes to move it (belt.go), 0 = nothing does

	// Where it is.
	Around int     // what it circles: 0 = the usual (the first planet the sun, the others the first planet), AroundSun, or a body's number: 1 = the first planet, 2 = Moon[0] ...
	Orbit  float64 // from the middle of that to its own, world units; 0 for the first planet = UsualSunOrbit
	Tilt   float64 // of the orbit against the equator, degrees
	Angle  float64 // where on its orbit a match finds it, degrees, more than 0; 0 = its seed says
	Back   bool    // it goes around the other way (against.go)

}

// Moon is any body but the first planet.
type Moon = Spec

// AroundSun is Spec.Around for a body that circles the sun.
const AroundSun = -1

// Range is what a number of a Spec can be.
type Range struct{ Min, Max float64 }

func (r Range) has(v float64) bool { return v >= r.Min && v <= r.Max } // false for NaN

// Clamp is v inside r; NaN gives the lowest.
func (r Range) Clamp(v float64) float64 {
	if !(v >= r.Min) {
		return r.Min
	}
	return min(v, r.Max) + 0 // + 0 turns -0 into 0
}

// What a planet can be. Inside these every first planet has land and metal; whether
// the players' armies can reach each other is sim.CheckHome's question.
var (
	RadiusRange = Range{300, 1200} // beyond 800 is for matches of more than eight
	WaterRange  = Range{0, 0.7}
	ReliefRange = Range{0.02, 0.12}
	MetalRange  = Range{12, 400} // every player needs about twelve
	KnobRange   = Range{-1, 1}
	CraterRange = Range{0, 1}
	AngleRange  = Range{0, 360}
)

// MaxName is the longest name, in characters.
const MaxName = 24

// Default is the planet the designer starts from: the game's usual one.
func Default() Spec {
	return Spec{Name: "My planet", Seed: 1, Radius: 500, Water: 0.35, Relief: 0.06, Metal: 24}
}

// Typical is s turned into a planet of kind k, with the water, heights and
// climate that go with it. Its seed, size, metal and place stay, as far as such
// a planet can have them.
func (s Spec) Typical(k Kind) Spec {
	clumps := s.Knobs.Clumps
	s.Kind, s.Knobs = k, Knobs{}
	switch k {
	case Earth:
		s.Water, s.Relief = 0.35, 0.06
	case Ocean:
		s.Water, s.Relief, s.Knobs = 0.6, 0.05, Knobs{Scale: 0.2, Heat: 0.3, Wet: 0.2}
	case Lush:
		s.Water, s.Relief, s.Knobs = 0.3, 0.06, Knobs{Rough: 0.1, Trees: 0.4}
	case Desert:
		s.Water, s.Relief, s.Knobs = 0.04, 0.07, Knobs{Ravines: 0.6, Plateaus: 0.2}
	case Ice:
		s.Water, s.Relief, s.Knobs = 0.3, 0.07, Knobs{Rough: 0.2}
	case Volcano:
		s.Water, s.Relief, s.Knobs = 0.25, 0.09, Knobs{Rough: 0.3, Ravines: 0.3}
	case Barren:
		s.Water, s.Relief, s.Knobs = 0, 0.06, Knobs{Craters: 0.5}
	case Metal:
		s.Water, s.Relief, s.Knobs = 0, 0.02, Knobs{Rough: -1, Plateaus: 0.5, Ravines: 0.5}
	case Gas:
		s.Water, s.Relief, s.Metal = 0, ReliefRange.Min, 0
	}
	s.Knobs.Clumps = clumps
	if k == Gas {
		s.Knobs, s.Stamps, s.Start, s.Parts, s.Engines = Knobs{}, "", false, 0, 0
	}
	return s
}

// Check says what is wrong with s as a first planet, or nil.
func (s Spec) Check() error {
	if !strings.ContainsFunc(s.Name, func(r rune) bool { return unicode.IsGraphic(r) && !unicode.IsSpace(r) }) {
		return errors.New("the planet has no name")
	}
	if err := checkName(s.Name); err != nil {
		return err
	}
	if s.Kind.Gas() {
		return errors.New("nobody can land on a gas giant: start on another planet")
	}
	return s.checkNumbers(true)
}

// checkName says why name, if it is one, can't be shown.
func checkName(name string) error {
	if n := utf8.RuneCountInString(name); n > MaxName {
		return fmt.Errorf("the name has %d characters, at most %d fit", n, MaxName)
	}
	if !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
		return errors.New("the name has characters that can't be shown")
	}
	return nil
}

// startLand is how much land a player needs for a start, square world units: about
// what each of eight has on the smallest first planet.
const startLand = 300_000

// MostStarts is how many players a planet can have room for: all that a match can have.
const MostStarts = mostPlayers

// Room is how many players can start on s, by the ground it has. It is 0 where nobody can.
// The ground itself can turn out to have less.
func (s *Spec) Room() int {
	if s.Kind.Gas() {
		return 0
	}
	land := float64(float64(float64(4*math.Pi*s.Radius)*s.Radius) * (1 - s.Water))
	return min(max(int(land/startLand), 1), MostStarts)
}

// limits is what the numbers of a body can be. home is the first planet.
func (s Spec) limits(home bool) (radius, metal Range) {
	switch {
	case s.Kind.Gas():
		return GasRadiusRange, Range{0, 0}
	case home:
		return RadiusRange, MetalRange
	}
	return MoonRadiusRange, MoonMetalRange
}

func (s Spec) checkNumbers(home bool) error {
	if s.Kind >= protocol.NumKinds {
		return errors.New("a planet of a type that this game doesn't have")
	}
	radius, metal := s.limits(home)
	fs := []limited{{"radius", s.Radius, radius}, {"water", s.Water, WaterRange}, {"relief", s.Relief, ReliefRange}, {"metal", float64(s.Metal), metal}, {"tilt", s.Tilt, TiltRange}, {"angle", s.Angle, AngleRange}}
	for _, k := range s.Knobs.each() {
		fs = append(fs, limited{k.name, *k.v, k.r})
	}
	if err := inRange(fs); err != nil {
		return err
	}
	if err := checkName(s.Called); err != nil {
		return err
	}
	if !slices.Contains(Parts, s.Parts) || s.Parts != 0 && s.Kind.Gas() {
		return fmt.Errorf("a planet can't have %d equal parts", s.Parts)
	}
	if s.Engines != 0 && (s.Kind.Gas() || !EngineRange.has(float64(s.Engines))) {
		return fmt.Errorf("%d engines can't move a planet, want %v to %v, and none for a gas giant", s.Engines, EngineRange.Min, EngineRange.Max)
	}
	if s.Start && (home || s.Kind.Gas()) {
		return errors.New("a planet is marked as a place to start that can't be")
	}
	return s.Stamps.check(s.Kind)
}

// limited is a number and what it can be.
type limited struct {
	name string
	v    float64
	r    Range
}

func inRange(fs []limited) error {
	for _, f := range fs {
		if !f.r.has(f.v) {
			return fmt.Errorf("%s is %v, want %v to %v", f.name, f.v, f.r.Min, f.r.Max)
		}
	}
	return nil
}

// Fit is s, a first planet, with every number inside its range.
func (s Spec) Fit() Spec { return s.fit(true) }

// FitMoon is Fit for any other body.
func (s Spec) FitMoon() Spec { return s.fit(false) }

func (s Spec) fit(home bool) Spec {
	if s.Kind >= protocol.NumKinds || home && s.Kind.Gas() {
		s.Kind = Earth
	}
	radius, metal := s.limits(home)
	s.Radius, s.Water, s.Relief = radius.Clamp(s.Radius), WaterRange.Clamp(s.Water), ReliefRange.Clamp(s.Relief)
	s.Metal = min(max(s.Metal, int(metal.Min)), int(metal.Max))
	for _, k := range s.Knobs.each() {
		if math.IsNaN(*k.v) {
			*k.v = 0
		}
		*k.v = k.r.Clamp(*k.v)
	}
	s.Stamps = s.Stamps.fit(s.Kind)
	s.Start = s.Start && !home && !s.Kind.Gas()
	if s.Engines = min(max(s.Engines, 0), int(EngineRange.Max)); s.Kind.Gas() {
		s.Engines = 0
	}
	s.Tilt, s.Angle = TiltRange.Clamp(s.Tilt), AngleRange.Clamp(s.Angle)
	if !slices.Contains(Parts, s.Parts) || s.Kind.Gas() {
		s.Parts = 0
	}
	if checkName(s.Called) != nil {
		s.Called = ""
	}
	if home && s.Orbit == 0 {
		return s
	}
	s.Orbit = s.orbitRange(home).Clamp(s.Orbit)
	return s
}

// hashSalt begins every Hash. It stays when Version changes, so saved planets
// keep their hash.
const hashSalt = 1

// Hash identifies a first planet: two Specs have the same hash when they give the
// same planet, so the names don't count. It is the same on every computer.
func (s Spec) Hash() uint64 {
	s = s.Fit()
	h := s.hashLand()
	if s.Kind != Earth || s.Around != 0 || s.Orbit != 0 || s.Tilt != 0 {
		h = fold(h, uint64(s.Kind), uint64(int64(s.Around)), math.Float64bits(s.Orbit), math.Float64bits(s.Tilt))
	}
	return s.hashMore(h)
}

// HashMoon is Hash for any other body.
func (s Spec) HashMoon() uint64 {
	s = s.FitMoon()
	h := fold(s.hashLand(), math.Float64bits(s.Orbit), math.Float64bits(s.Tilt))
	if s.Kind != Barren || s.Around != 0 {
		h = fold(h, uint64(s.Kind), uint64(int64(s.Around)))
	}
	return s.hashMore(h)
}

func (s *Spec) hashLand() uint64 {
	return fold(14695981039346656037, hashSalt, s.Seed, math.Float64bits(s.Radius), math.Float64bits(s.Water), math.Float64bits(s.Relief), uint64(s.Metal))
}

// hashMore adds what planets didn't always have, where s has any of it.
func (s *Spec) hashMore(h uint64) uint64 {
	if s.Knobs != (Knobs{}) {
		h = fold(h, 0x6b6e6f6273) // "knobs"
		for _, k := range s.Knobs.each() {
			if k.name != depthKnob || *k.v != 0 {
				h = fold(h, math.Float64bits(*k.v+0))
			}
		}
	}
	if s.Moved {
		h = fold(h, 0x6d6f766564) // "moved"
	}
	if s.Parts != 0 {
		h = fold(h, 0x7061727473, uint64(s.Parts)) // "parts"
	}
	if s.Angle != 0 {
		h = fold(h, 0x616e676c65, math.Float64bits(s.Angle)) // "angle"
	}
	if s.Engines != 0 {
		h = fold(h, 0x656e67696e65, uint64(s.Engines)) // "engine"
	}
	if s.Back {
		h = fold(h, 0x6261636b) // "back"
	}
	if s.Start {
		h = fold(h, 0x7374617274) // "start"
	}
	if s.Stamps != "" {
		h = fold(h, 0x7374616d7073) // "stamps"
		for i := range len(s.Stamps) {
			h = fold(h, uint64(s.Stamps[i]))
		}
	}
	return h
}

// fold adds vs to an FNV-1a hash.
func fold(h uint64, vs ...uint64) uint64 {
	for _, v := range vs {
		for range 8 {
			h = (h ^ v&0xff) * 1099511628211
			v >>= 8
		}
	}
	return h
}
