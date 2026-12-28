// Package planetspec describes a planet somebody designed (PD-1) and the moons
// around it (PD-3, system.go): the few numbers their terrain is generated from,
// and how they are kept as JSON.
//
// It is plain data with no raylib and no sim, so the setup screen, the
// simulation (sim.Config.Planet and Moons) and the command line tools share it.
// The same numbers always give the same planets.
package planetspec

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Spec is a designed home planet.
type Spec struct {
	Name   string
	Seed   uint64  // the terrain's own seed: the match seed changes who starts where, not the planet
	Radius float64 // world units
	Water  float64 // fraction of the surface under water
	Relief float64 // highest ground above the base radius, as a fraction of it; plateaus keep it at 0.04 or so on the flattest
	Metal  int     // metal spots
}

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

// What a planet can be. Inside these every planet has land and metal; whether
// the players' armies can reach each other is sim.CheckHome's question.
var (
	RadiusRange = Range{300, 800}
	WaterRange  = Range{0, 0.7}
	ReliefRange = Range{0.02, 0.12}
	MetalRange  = Range{12, 60}
)

// MaxName is the longest name, in characters.
const MaxName = 24

// Default is the planet the designer starts from: the game's usual one.
func Default() Spec {
	return Spec{Name: "My planet", Seed: 1, Radius: 500, Water: 0.35, Relief: 0.06, Metal: 24}
}

// Check says what is wrong with s, or nil.
func (s Spec) Check() error {
	switch n := utf8.RuneCountInString(s.Name); {
	case !strings.ContainsFunc(s.Name, func(r rune) bool { return unicode.IsGraphic(r) && !unicode.IsSpace(r) }):
		return errors.New("the planet has no name")
	case n > MaxName:
		return fmt.Errorf("the name has %d characters, at most %d fit", n, MaxName)
	case !utf8.ValidString(s.Name) || strings.ContainsFunc(s.Name, unicode.IsControl):
		return errors.New("the name has characters that can't be shown")
	}
	return inRange([]limited{{"radius", s.Radius, RadiusRange}, {"water", s.Water, WaterRange}, {"relief", s.Relief, ReliefRange}, {"metal", float64(s.Metal), MetalRange}})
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

// Fit is s with every number inside its range.
func (s Spec) Fit() Spec {
	s.Radius, s.Water, s.Relief = RadiusRange.Clamp(s.Radius), WaterRange.Clamp(s.Water), ReliefRange.Clamp(s.Relief)
	s.Metal = min(max(s.Metal, int(MetalRange.Min)), int(MetalRange.Max))
	return s
}

// hashSalt begins every Hash. It stays when Version changes, so saved planets
// keep their hash.
const hashSalt = 1

// Hash identifies the planet: two Specs have the same hash when they give the
// same terrain, so the name doesn't count. It is the same on every computer.
func (s Spec) Hash() uint64 {
	s = s.Fit()
	return fold(14695981039346656037, hashSalt, s.Seed, math.Float64bits(s.Radius), math.Float64bits(s.Water), math.Float64bits(s.Relief), uint64(s.Metal))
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
