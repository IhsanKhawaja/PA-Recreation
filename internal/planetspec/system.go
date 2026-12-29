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
	"slices"
	"strings"
)

// Version is the newest file format: 1 is a planet alone, 2 one with moons of
// its own. A file from a newer game than this one is refused, because it would
// come out as something else.
const Version = 2

// MaxMoons is how many moons a system can have (sim.MaxBodies - 1).
const MaxMoons = 3

// Moon is a designed moon, or a farther world: it circles the home planet.
type Moon struct {
	Seed   uint64
	Radius float64 // world units
	Water  float64 // like a Spec's
	Relief float64
	Metal  int
	Orbit  float64 // from the home planet's center to its own, world units
	Tilt   float64 // of the orbit against the home planet's equator, degrees
}

// System is a designed home planet and its moons. Its name is the planet's.
// Without moons a match adds as many of the usual ones as the players choose.
// Two systems are the same when they are ==: Moon beyond Moons is all zero.
type System struct {
	Home  Spec
	Moon  [MaxMoons]Moon
	Moons int
}

// What a moon can be.
var (
	MoonRadiusRange = Range{150, 400}
	MoonMetalRange  = Range{0, 40}
	OrbitRange      = Range{1500, 7000}
	TiltRange       = Range{-30, 30}
)

// Ships fly around a body on a shell this many radii from its center, at most:
// planets have air and need a higher one than moons. Two bodies whose shells
// touch would have their satellites in each other's sky.
const (
	homeShell = 1.55
	moonShell = 1.2
)

// System is s with no moons of its own.
func (s Spec) System() System { return System{Home: s} }

// All is the moons there are.
func (s *System) All() []Moon { return s.Moon[:min(max(s.Moons, 0), MaxMoons)] }

// Add puts m behind the other moons and reports whether there was room.
func (s *System) Add(m Moon) bool {
	if s.Moons >= MaxMoons {
		return false
	}
	s.Moon[s.Moons] = m
	s.Moons++
	return true
}

// Remove takes moon i away. The ones after it move up.
func (s *System) Remove(i int) {
	if i < 0 || i >= s.Moons {
		return
	}
	copy(s.Moon[i:], s.Moon[i+1:])
	s.Moons--
	s.Moon[s.Moons] = Moon{}
}

// NewMoon is a moon like the usual one, on the nearest free orbit of s.
func (s System) NewMoon(seed uint64) Moon {
	m := Moon{Seed: seed, Radius: 250, Water: 0.2, Relief: 0.06, Metal: 10, Orbit: 2000, Tilt: 15}
	for _, o := range []float64{2000, 4000, 6000, 3000, 5000, 7000} {
		m.Orbit = o
		if t := s; t.Add(m) && t.checkOrbits() == nil {
			break
		}
	}
	return m
}

// Check says what is wrong with s, or nil.
func (s System) Check() error {
	if err := s.Home.Check(); err != nil {
		return err
	}
	if s.Moons < 0 || s.Moons > MaxMoons {
		return fmt.Errorf("%d moons, at most %d fit", s.Moons, MaxMoons)
	}
	for i, m := range s.All() {
		if err := inRange([]limited{{"radius", m.Radius, MoonRadiusRange}, {"water", m.Water, WaterRange}, {"relief", m.Relief, ReliefRange},
			{"metal", float64(m.Metal), MoonMetalRange}, {"orbit", m.Orbit, OrbitRange}, {"tilt", m.Tilt, TiltRange}}); err != nil {
			return fmt.Errorf("moon %d: %w", i+1, err)
		}
	}
	return s.checkOrbits()
}

// checkOrbits keeps the bodies apart, whatever the orbits' tilts.
func (s *System) checkOrbits() error {
	for i, m := range s.All() {
		if m.Orbit < homeShell*s.Home.Radius+moonShell*m.Radius {
			return fmt.Errorf("moon %d is too close to the planet: move it farther out", i+1)
		}
		for j, o := range s.All()[:i] {
			if math.Abs(m.Orbit-o.Orbit) < moonShell*(m.Radius+o.Radius) {
				return fmt.Errorf("moons %d and %d are too close together: move one of them", j+1, i+1)
			}
		}
	}
	return nil
}

// Fit is s with every number inside its range.
func (s System) Fit() System {
	s.Home = s.Home.Fit()
	s.Moons = min(max(s.Moons, 0), MaxMoons)
	for i := range s.Moon {
		m := &s.Moon[i]
		if i >= s.Moons {
			*m = Moon{}
			continue
		}
		*m = m.Fit()
	}
	return s
}

// Fit is m with every number inside its range.
func (m Moon) Fit() Moon {
	m.Radius, m.Water, m.Relief = MoonRadiusRange.Clamp(m.Radius), WaterRange.Clamp(m.Water), ReliefRange.Clamp(m.Relief)
	m.Metal = min(max(m.Metal, int(MoonMetalRange.Min)), int(MoonMetalRange.Max))
	m.Orbit, m.Tilt = OrbitRange.Clamp(m.Orbit), TiltRange.Clamp(m.Tilt)
	return m
}

// Hash identifies m like Spec.Hash does a planet.
func (m Moon) Hash() uint64 {
	m = m.Fit()
	return fold(14695981039346656037, hashSalt, m.Seed, math.Float64bits(m.Radius), math.Float64bits(m.Water), math.Float64bits(m.Relief), uint64(m.Metal),
		math.Float64bits(m.Orbit), math.Float64bits(m.Tilt))
}

// ---------------------------------------------------------------- files

// file is the JSON. Pointers tell a missing number from a zero.
type file struct {
	Version int      `json:"version"`
	Name    string   `json:"name"`
	Seed    *uint64  `json:"seed"`
	Radius  *float64 `json:"radius"`
	Water   *float64 `json:"water"`
	Relief  *float64 `json:"relief"`
	Metal   *int     `json:"metal"`

	Moons []moonFile `json:"moons,omitempty"`
}

type moonFile struct {
	Seed   *uint64  `json:"seed"`
	Radius *float64 `json:"radius"`
	Water  *float64 `json:"water"`
	Relief *float64 `json:"relief"`
	Metal  *int     `json:"metal"`
	Orbit  *float64 `json:"orbit"`
	Tilt   *float64 `json:"tilt"`
}

// Encode is s as JSON. Decode gives back exactly s. A planet alone is written
// the way it always was, so older copies of the game can read it.
func (s System) Encode() ([]byte, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	h := &s.Home
	f := file{1, h.Name, &h.Seed, &h.Radius, &h.Water, &h.Relief, &h.Metal, nil}
	for i := range s.All() {
		m := &s.Moon[i]
		f.Version = 2
		f.Moons = append(f.Moons, moonFile{&m.Seed, &m.Radius, &m.Water, &m.Relief, &m.Metal, &m.Orbit, &m.Tilt})
	}
	b, err := json.MarshalIndent(f, "", "  ")
	return append(b, '\n'), err
}

// Decode reads what Encode wrote, or a file somebody made by hand. It refuses
// anything that isn't a whole, valid system.
func Decode(b []byte) (System, error) {
	var v struct {
		Version int `json:"version"`
	}
	if json.Unmarshal(b, &v) == nil && v.Version > Version {
		return System{}, errors.New("this planet was made with a newer version of the game")
	}
	var f file
	d := json.NewDecoder(bytes.NewReader(b))
	if err := d.Decode(&f); err != nil {
		return System{}, fmt.Errorf("not a planet file: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return System{}, errors.New("not a planet file: something follows the planet")
	}
	switch {
	case f.Version < 1:
		return System{}, errors.New("not a planet file: it has no version")
	case f.Seed == nil || f.Radius == nil || f.Water == nil || f.Relief == nil || f.Metal == nil:
		return System{}, errors.New("not a whole planet: it needs seed, radius, water, relief and metal")
	case len(f.Moons) > MaxMoons:
		return System{}, fmt.Errorf("%d moons, at most %d fit", len(f.Moons), MaxMoons)
	}
	s := System{Home: Spec{f.Name, *f.Seed, *f.Radius, *f.Water, *f.Relief, *f.Metal}}
	for i, m := range f.Moons {
		if m.Seed == nil || m.Radius == nil || m.Water == nil || m.Relief == nil || m.Metal == nil || m.Orbit == nil || m.Tilt == nil {
			return System{}, fmt.Errorf("moon %d isn't whole: it needs seed, radius, water, relief, metal, orbit and tilt", i+1)
		}
		s.Add(Moon{*m.Seed, *m.Radius, *m.Water, *m.Relief, *m.Metal, *m.Orbit, *m.Tilt})
	}
	return s, s.Check()
}

// maxFile is far more than a system takes.
const maxFile = 64 << 10

// Load reads the system saved at path.
func Load(path string) (System, error) {
	f, err := os.Open(path)
	if err != nil {
		return System{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return System{}, err
	}
	if len(b) > maxFile {
		return System{}, errors.New("not a planet file: it is too large")
	}
	return Decode(b)
}

// Find is the premade system called name, or the one saved at that path.
func Find(name string) (System, error) {
	for _, s := range premade {
		if strings.EqualFold(s.Home.Name, name) {
			return s, nil
		}
	}
	return Load(name)
}

// Save writes s to path, making its folder first. The file is replaced in one
// step, so a crash leaves the old system or the new one.
func (s System) Save(path string) error {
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

// ---------------------------------------------------------------- premade

// Premade are the systems that come with the game, for matches of up to four.
func Premade() []System {
	return slices.Clone(premade)
}

var premade = []System{
	{Home: Spec{Name: "Twin Moons", Seed: 11, Radius: 500, Water: 0.3, Relief: 0.06, Metal: 30}, Moons: 2, Moon: [MaxMoons]Moon{
		{Seed: 21, Radius: 220, Water: 0, Relief: 0.08, Metal: 12, Orbit: 2000, Tilt: 20},
		{Seed: 22, Radius: 220, Water: 0.3, Relief: 0.04, Metal: 12, Orbit: 3500, Tilt: -20}}},
	{Home: Spec{Name: "Great Lakes", Seed: 4, Radius: 600, Water: 0.5, Relief: 0.05, Metal: 40}, Moons: 1, Moon: [MaxMoons]Moon{
		{Seed: 31, Radius: 300, Water: 0.1, Relief: 0.06, Metal: 14, Orbit: 3000, Tilt: 10}}},
	{Home: Spec{Name: "Dry Heights", Seed: 7, Radius: 400, Water: 0.08, Relief: 0.12, Metal: 28}, Moons: 1, Moon: [MaxMoons]Moon{
		{Seed: 41, Radius: 180, Water: 0, Relief: 0.12, Metal: 8, Orbit: 1500, Tilt: 0}}},
	{Home: Spec{Name: "Four Worlds", Seed: 15, Radius: 700, Water: 0.35, Relief: 0.07, Metal: 48}, Moons: 3, Moon: [MaxMoons]Moon{
		{Seed: 51, Radius: 250, Water: 0.2, Relief: 0.06, Metal: 10, Orbit: 2250, Tilt: 15},
		{Seed: 52, Radius: 180, Water: 0, Relief: 0.1, Metal: 12, Orbit: 4250, Tilt: -15},
		{Seed: 53, Radius: 350, Water: 0.45, Relief: 0.05, Metal: 20, Orbit: 6500, Tilt: 5}}},
}
