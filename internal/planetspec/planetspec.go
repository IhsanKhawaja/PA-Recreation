// Package planetspec describes a planet somebody designed (PD-1): the few
// numbers its terrain is generated from, and how they are kept as JSON.
//
// It is plain data with no raylib and no sim, so the setup screen, the
// simulation (sim.Config.Planet) and the command line tools share it. The same
// Spec always gives the same planet.
package planetspec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Version is the file format. A planet saved by a newer game than this one
// is refused, because it would come out as a different planet.
const Version = 1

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
	for _, f := range []struct {
		name string
		v    float64
		r    Range
	}{{"radius", s.Radius, RadiusRange}, {"water", s.Water, WaterRange}, {"relief", s.Relief, ReliefRange}, {"metal", float64(s.Metal), MetalRange}} {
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
	h := uint64(14695981039346656037) // FNV-1a
	for _, v := range []uint64{hashSalt, s.Seed, math.Float64bits(s.Radius), math.Float64bits(s.Water), math.Float64bits(s.Relief), uint64(s.Metal)} {
		for range 8 {
			h = (h ^ v&0xff) * 1099511628211
			v >>= 8
		}
	}
	return h
}

// file is the JSON. Pointers tell a missing number from a zero.
type file struct {
	Version int      `json:"version"`
	Name    string   `json:"name"`
	Seed    *uint64  `json:"seed"`
	Radius  *float64 `json:"radius"`
	Water   *float64 `json:"water"`
	Relief  *float64 `json:"relief"`
	Metal   *int     `json:"metal"`
}

// Encode is s as JSON. Decode gives back exactly s.
func (s Spec) Encode() ([]byte, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(file{Version, s.Name, &s.Seed, &s.Radius, &s.Water, &s.Relief, &s.Metal}, "", "  ")
	return append(b, '\n'), err
}

// Decode reads what Encode wrote, or a file somebody made by hand. It refuses
// anything that isn't a whole, valid planet.
func Decode(b []byte) (Spec, error) {
	var v struct {
		Version int `json:"version"`
	}
	if json.Unmarshal(b, &v) == nil && v.Version > Version {
		return Spec{}, errors.New("this planet was made with a newer version of the game")
	}
	var f file
	d := json.NewDecoder(bytes.NewReader(b))
	if err := d.Decode(&f); err != nil {
		return Spec{}, fmt.Errorf("not a planet file: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return Spec{}, errors.New("not a planet file: something follows the planet")
	}
	switch {
	case f.Version < 1:
		return Spec{}, errors.New("not a planet file: it has no version")
	case f.Seed == nil || f.Radius == nil || f.Water == nil || f.Relief == nil || f.Metal == nil:
		return Spec{}, errors.New("not a whole planet: it needs seed, radius, water, relief and metal")
	}
	s := Spec{f.Name, *f.Seed, *f.Radius, *f.Water, *f.Relief, *f.Metal}
	return s, s.Check()
}

// maxFile is far more than a planet takes.
const maxFile = 64 << 10

// Load reads the planet saved at path.
func Load(path string) (Spec, error) {
	f, err := os.Open(path)
	if err != nil {
		return Spec{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return Spec{}, err
	}
	if len(b) > maxFile {
		return Spec{}, errors.New("not a planet file: it is too large")
	}
	return Decode(b)
}

// Save writes s to path, making its folder first. The file is replaced in one
// step, so a crash leaves the old planet or the new one.
func (s Spec) Save(path string) error {
	b, err := s.Encode()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	t, err := os.CreateTemp(dir, ".planet-*")
	if err != nil {
		return err
	}
	_, err = t.Write(b)
	err = errors.Join(err, t.Chmod(0o644), t.Sync(), t.Close())
	if err == nil {
		err = os.Rename(t.Name(), path)
	}
	if err != nil {
		os.Remove(t.Name())
	}
	return err
}
