package planetspec

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Version is the newest file format: 1 is a planet alone, 2 one with moons of
// its own, 3 has types of planets, knobs and orbits around any body, 4 has things placed by hand,
// 5 has more than five moons or more metal on the first planet than fitted before, 6 has more
// than one planet to start on, 7 has more than nine moons, a first planet or metal on it for more than
// eight players, names of planets, a moon turned into the first planet, equal parts, deep or shallow
// water or places on the orbits, 8 has an
// asteroid belt, or planets that engines can move or that go around the other way. A file from a newer game than this one is refused, because it would
// come out as something else.
const Version = 8

// MaxMoons is how many bodies a system can have besides the first planet
// (sim.MaxBodies - 1): 16 in all, as in Titans.
const MaxMoons = 15

// System is a designed solar system: the planet everybody can start on (Home) and
// the other bodies, called moons here whatever they circle. Its name is the first planet's.
// Without moons a match adds as many of the usual ones as the players choose.
// Two systems are the same when they are ==: Moon beyond Moons is all zero.
type System struct {
	Home  Spec
	Moon  [MaxMoons]Moon
	Moons int
	Belt  Belt // belt.go
}

// What a body that isn't the first planet can be, and where any can circle.
var (
	MoonRadiusRange = Range{150, 800}
	GasRadiusRange  = Range{500, 1000}
	MoonMetalRange  = Range{0, 60}
	OrbitRange      = Range{1000, 10000} // around another body
	SunOrbitRange   = Range{4000, 60000} // around the sun
	TiltRange       = Range{-30, 30}
)

// UsualSunOrbit is how far the usual home planet is from the sun.
const UsualSunOrbit = 12000

// sunReach is how far from the sun's middle planets keep, in radii of the first
// planet: the sun is drawn 2.5 of them large.
const sunReach = 3

// Ships fly around a body on a shell this many radii from its center, at most:
// planets have air and need a higher one than moons. Two bodies whose shells
// touch would have their satellites in each other's sky.
const (
	airShell  = 1.55
	bareShell = 1.2
)

func (s *Spec) shell() float64 {
	if s.Kind.HasAir() {
		return float64(airShell * s.Radius)
	}
	return float64(bareShell * s.Radius)
}

// System is s with no moons of its own.
func (s Spec) System() System { return System{Home: s} }

// All is the moons there are.
func (s *System) All() []Moon { return s.Moon[:min(max(s.Moons, 0), MaxMoons)] }

// Placed is how many things were placed by hand, on all bodies together.
func (s *System) Placed() int {
	n := s.Home.Stamps.Len()
	for _, m := range s.All() {
		n += m.Stamps.Len()
	}
	return n
}

// Bodies is how many bodies there are, the first planet included.
func (s *System) Bodies() int { return 1 + len(s.All()) }

// Body is body n: 1 is the first planet, then the moons.
func (s *System) Body(n int) *Spec {
	if n == 1 {
		return &s.Home
	}
	return &s.Moon[n-2]
}

// Parent is the body that body n circles, 0 for the sun.
func (s *System) Parent(n int) int {
	switch a := s.Body(n).Around; {
	case a == AroundSun, a == 0 && n == 1:
		return 0
	case a == 0:
		return 1
	default:
		return a
	}
}

// around is what to write into Around of body n so that parent is its Parent.
func around(n, parent int) int {
	switch {
	case parent == 0 && n == 1, parent == 1 && n > 1:
		return 0
	case parent == 0:
		return AroundSun
	}
	return parent
}

// OrbitOf is how far body n is from what it circles.
func (s *System) OrbitOf(n int) float64 {
	if o := s.Body(n).Orbit; o != 0 {
		return o
	}
	return UsualSunOrbit
}

// orbitRange is where s can circle what it does.
func (s *Spec) orbitRange(home bool) Range {
	if s.Around == AroundSun || home && s.Around == 0 {
		return SunOrbitRange
	}
	return OrbitRange
}

// OrbitRangeOf is where body n can circle what it does.
func (s *System) OrbitRangeOf(n int) Range { return s.Body(n).orbitRange(n == 1) }

// CanStart reports whether players can start on body n.
func (s *System) CanStart(n int) bool { return n == 1 || n > 1 && n <= s.Bodies() && s.Body(n).Start }

// SetStart says whether players can start on body n, one that isn't the first, and
// reports whether that is so now: nobody can on a gas giant.
func (s *System) SetStart(n int, on bool) bool {
	if n < 2 || n > s.Bodies() {
		return false
	}
	b := s.Body(n)
	b.Start = on && !b.Kind.Gas()
	return b.Start == on
}

// Starts is how many planets players can start on.
func (s *System) Starts() int {
	n := 0
	for b := 1; b <= s.Bodies(); b++ {
		if s.CanStart(b) {
			n++
		}
	}
	return n
}

// Within reports whether body n is other, or circles it, or circles something that does.
func (s *System) Within(n, other int) bool {
	for range MaxMoons + 1 {
		if n == other {
			return true
		}
		if n < 1 || n > s.Bodies() {
			return false
		}
		n = s.Parent(n)
	}
	return false
}

// Add puts m behind the other moons and reports whether there was room.
func (s *System) Add(m Moon) bool {
	if s.Moons >= MaxMoons {
		return false
	}
	s.Moon[s.Moons] = m
	s.Moons++
	return true
}

// Remove takes moon i away. The ones after it move up, and what circled it
// circles what it did.
func (s *System) Remove(i int) {
	if i < 0 || i >= s.Moons {
		return
	}
	n := i + 2
	var parents [MaxMoons + 2]int
	for b := 1; b <= s.Bodies(); b++ {
		if parents[b] = s.Parent(b); parents[b] == n {
			parents[b] = s.Parent(n)
			s.Body(b).Orbit = s.Moon[i].Orbit
		}
	}
	copy(s.Moon[i:], s.Moon[i+1:])
	s.Moons--
	s.Moon[s.Moons] = Moon{}
	for b := 1; b <= s.Bodies(); b++ {
		was := b
		if b >= n {
			was++
		}
		p := parents[was]
		if p > n {
			p--
		}
		s.Body(b).Around = around(b, p)
	}
	*s = s.Settle(0)
}

// SetParent has body n circle parent (0 = the sun), on the nearest free orbit. It
// reports whether it can: not itself, nor what circles it.
func (s *System) SetParent(n, parent int) bool {
	if n < 1 || n > s.Bodies() || parent < 0 || parent > s.Bodies() || parent > 0 && s.Within(parent, n) {
		return false
	}
	if s.Parent(n) == parent {
		return true
	}
	b := s.Body(n)
	b.Around = around(n, parent)
	b.Orbit = OrbitRange.Min
	if parent == 0 {
		b.Orbit = UsualSunOrbit
	}
	*s = s.Settle(n)
	return true
}

// StartOn makes moon i the first planet, where everybody starts, and the first
// planet that moon. Where they are and the system's name stay.
func (s *System) StartOn(i int) bool {
	if i < 0 || i >= s.Moons || s.Moon[i].Kind.Gas() {
		return false
	}
	n := i + 2
	swap := func(b int) int {
		switch b {
		case 1:
			return n
		case n:
			return 1
		}
		return b
	}
	var parents [MaxMoons + 2]int
	for b := 1; b <= s.Bodies(); b++ {
		parents[swap(b)] = swap(s.Parent(b))
	}
	s.Home.Orbit = s.OrbitOf(1)
	s.Home, s.Moon[i] = s.Moon[i], s.Home
	s.Home.Name, s.Moon[i].Name = s.Moon[i].Name, s.Home.Name
	s.Home.Start = false                                            // that goes without saying
	s.Home.Moved, s.Moon[i].Moved = !s.Home.Moved, !s.Moon[i].Moved // and each keeps its ground
	for b := 1; b <= s.Bodies(); b++ {
		s.Body(b).Around = around(b, parents[b])
	}
	s.Home.Radius, s.Home.Metal = RadiusRange.Clamp(s.Home.Radius), min(max(s.Home.Metal, int(MetalRange.Min)), int(MetalRange.Max))
	s.Moon[i].Metal = min(s.Moon[i].Metal, int(MoonMetalRange.Max)) // it was the first planet, which can have more
	*s = s.Settle(0)
	return true
}

// NewMoon is a moon like the usual one, on the nearest free orbit of s. When none
// is free, the others have to make room for it (Settle).
func (s System) NewMoon(seed uint64) Moon {
	m := Moon{Kind: Barren, Seed: seed, Radius: 250, Water: 0.2, Relief: 0.06, Metal: 10, Orbit: 2000, Tilt: 15}
	for _, o := range []float64{2000, 4000, 6000, 3000, 5000, 7000, 8000, 9000, 10000} {
		t, at := s, m
		if at.Orbit = o; t.Add(at) && t.checkOrbits() == nil {
			return at
		}
	}
	for o := 24000.0; o <= SunOrbitRange.Max; o += 2000 { // that is full
		t, at := s, m
		if at.Around, at.Orbit = AroundSun, o; t.Add(at) && t.checkOrbits() == nil {
			return at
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
	for i := range s.All() {
		if err := s.Moon[i].checkNumbers(false); err != nil {
			return fmt.Errorf("planet %d: %w", i+2, err)
		}
	}
	if err := s.Belt.check(); err != nil {
		return err
	}
	if n := s.Placed(); n > MaxAllStamps {
		return fmt.Errorf("%d things are placed in the whole system, at most %d fit", n, MaxAllStamps)
	}
	for n := 1; n <= s.Bodies(); n++ {
		b := s.Body(n)
		if b.Around < AroundSun || b.Around > s.Bodies() || !s.Within(n, 0) || b.Around != around(n, s.Parent(n)) {
			return fmt.Errorf("%s circles nothing there is", s.called(n))
		}
		if o := s.OrbitOf(n); !s.OrbitRangeOf(n).has(o) {
			r := s.OrbitRangeOf(n)
			return fmt.Errorf("%s: orbit is %v, want %v to %v", s.called(n), o, r.Min, r.Max)
		}
	}
	if err := s.checkOrbits(); err != nil {
		return err
	}
	return s.checkBelt()
}

// called is body n in a sentence: the number it has in a match.
func (s *System) called(n int) string { return fmt.Sprintf("planet %d", n) }

// reach is how far from the middle of body n anything of it or of what circles
// it can be, whatever the tilts of the orbits.
func (s *System) reach(n int) float64 {
	r := s.Body(n).shell()
	for c := 1; c <= s.Bodies(); c++ {
		if c != n && s.Parent(c) == n {
			r = math.Max(r, s.OrbitOf(c)+s.reach(c))
		}
	}
	return r
}

// closest is the smallest orbit that body n can have around what it circles.
func (s *System) closest(n int) float64 {
	p := s.Parent(n)
	if p == 0 {
		return float64(sunReach*s.Home.Radius) + s.reach(n)
	}
	return s.Body(p).shell() + s.reach(n)
}

// checkOrbits keeps the bodies apart, whatever the orbits' tilts. Everything of
// one body stays within its reach, and no two reaches around the same body touch.
func (s *System) checkOrbits() error {
	for n := 1; n <= s.Bodies(); n++ {
		o := s.OrbitOf(n)
		if o < s.closest(n) {
			if s.Parent(n) == 0 {
				return fmt.Errorf("%s is too close to the sun: move it farther out", s.called(n))
			}
			return fmt.Errorf("%s is too close to what it circles: move it farther out", s.called(n))
		}
		for m := 1; m < n; m++ {
			if s.Parent(m) == s.Parent(n) && !s.meet(m, n) && math.Abs(o-s.OrbitOf(m)) < s.reach(m)+s.reach(n) {
				return fmt.Errorf("%s and %s are too close together: move one of them", s.called(m), s.called(n))
			}
			if s.meet(m, n) {
				if t, _ := s.Meets(n); t == 0 {
					return fmt.Errorf("%s and %s begin on top of each other: change an angle", s.called(m), s.called(n))
				}
			}
		}
	}
	return s.checkBelt()
}

// orbitStep is what the orbits that Settle picks are rounded to.
const orbitStep = 50

// Settle moves bodies that are too close together apart, as little as it can and
// farther out where that is the choice. Body keep (0 = none) stays where it is, if there is room for it
// there. A belt goes where the planets leave room for it. When everything doesn't fit, Check still says so.
func (s System) Settle(keep int) System {
	t := s.settle(keep)
	if keep != 0 && t.checkOrbits() != nil {
		t = s.settle(0)
	}
	return t
}

// Beside is s with body n on the free orbit nearest to the one that it has, in steps of step
// and no farther than most away, and everything else where it is. It reports whether there is one.
func (s System) Beside(n int, step, most float64) (System, bool) {
	from, can := s.OrbitOf(n), s.OrbitRangeOf(n)
	for off := 0.0; off <= most; off += step {
		for _, o := range [2]float64{from + off, from - off} {
			if can.Clamp(o) != o {
				continue
			}
			if s.SetOrbit(n, o); s.checkOrbits() == nil {
				return s, true
			}
		}
	}
	return s, false
}

func (s System) settle(keep int) System {
	// The innermost first: how far a body reaches depends on what circles it.
	for depth := MaxMoons + 1; depth >= 0; depth-- {
		for p := 0; p <= s.Bodies(); p++ {
			if s.depth(p) == depth {
				s.settleAround(p, keep)
			}
		}
	}
	return s.BeltAt(s.Belt.Orbit)
}

// depth is how many bodies are between n and the sun, which has none.
func (s *System) depth(n int) int {
	d := 0
	for ; n > 0 && d <= MaxMoons; n = s.Parent(n) {
		d++
	}
	return d
}

// settleAround is Settle for what circles p.
func (s *System) settleAround(p, keep int) {
	var kids []int
	var with [MaxMoons + 2]int // who shares its path, and goes where it goes
	for n := 1; n <= s.Bodies(); n++ {
		if s.Parent(n) != p {
			continue
		}
		if m := s.Against(n); m > 0 && (m == keep || m < n && n != keep) {
			with[m] = n
			continue
		}
		kids = append(kids, n)
	}
	if len(kids) == 0 {
		return
	}
	reach := func(n int) float64 {
		if m := with[n]; m > 0 {
			return math.Max(s.reach(n), s.reach(m))
		}
		return s.reach(n)
	}
	closest := func(n int) float64 { return s.closest(n) - s.reach(n) + reach(n) }
	slices.SortStableFunc(kids, func(a, b int) int { return cmp.Compare(s.OrbitOf(a), s.OrbitOf(b)) })
	ceil := func(v float64) float64 { return float64(math.Ceil(v/orbitStep) * orbitStep) }
	set := func(n int, o float64) {
		if o != s.OrbitOf(n) {
			if s.Body(n).Orbit = o; with[n] > 0 {
				s.Body(with[n]).Orbit = o
			}
		}
	}
	low := func(i int) float64 { // the closest that kid i can be, with those before it where they are
		l := math.Max(closest(kids[i]), s.OrbitRangeOf(kids[i]).Min)
		if i > 0 {
			l = math.Max(l, s.OrbitOf(kids[i-1])+reach(kids[i-1])+reach(kids[i]))
		}
		return l
	}
	at := slices.Index(kids, keep)
	if at > 0 { // the ones inside its orbit make room for it, inward, or else it can't stay
		need := closest(kids[0])
		for i := 1; i <= at; i++ {
			need += reach(kids[i-1]) + reach(kids[i])
		}
		for need > s.OrbitOf(keep) && at > 0 { // too little: the one next to it goes outside
			kids[at-1], kids[at] = kids[at], kids[at-1]
			at--
			need = closest(kids[0])
			for i := 1; i <= at; i++ {
				need += reach(kids[i-1]) + reach(kids[i])
			}
		}
		for i := at - 1; i >= 0; i-- {
			if most := s.OrbitOf(kids[i+1]) - reach(kids[i+1]) - reach(kids[i]); s.OrbitOf(kids[i]) > most {
				set(kids[i], float64(math.Floor(most/orbitStep)*orbitStep))
			}
		}
	}
	for i, n := range kids {
		if l := low(i); s.OrbitOf(n) < l {
			set(n, ceil(l))
		}
	}
	// Too far out: back in, from the outside.
	for i := len(kids) - 1; i >= 0; i-- {
		n := kids[i]
		most := s.OrbitRangeOf(n).Max
		if i+1 < len(kids) {
			most = math.Min(most, s.OrbitOf(kids[i+1])-reach(kids[i+1])-reach(n))
		}
		if s.OrbitOf(n) > most {
			set(n, float64(math.Floor(most/orbitStep)*orbitStep))
		}
	}
}

// Fit is s with every number inside its range.
func (s System) Fit() System {
	s.Home = s.Home.Fit()
	s.Moons = min(max(s.Moons, 0), MaxMoons)
	for i := range s.Moon {
		if i >= s.Moons {
			s.Moon[i] = Moon{}
		}
	}
	for n := 1; n <= s.Bodies(); n++ {
		if b := s.Body(n); b.Around < AroundSun || b.Around > s.Bodies() || !s.Within(n, 0) {
			b.Around = 0
		}
		s.Body(n).Around = around(n, s.Parent(n))
	}
	for i := range s.All() {
		s.Moon[i] = s.Moon[i].FitMoon()
	}
	s.Belt = s.Belt.Fit()
	return s
}

// ---------------------------------------------------------------- files

// file is the JSON. Pointers tell a missing number from a zero.
type file struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
	bodyFile
	Moons []bodyFile `json:"moons,omitempty"`
	Belt  *beltFile  `json:"belt,omitempty"`
}

// beltFile is the belt. All of it has to be there.
type beltFile struct {
	Asteroids int     `json:"asteroids"`
	Orbit     float64 `json:"orbit"`
	First     int     `json:"first"`
	Every     int     `json:"every"`
	Radius    float64 `json:"radius"`
	Metal     int     `json:"metal"`
	Engines   int     `json:"engines"`
	Seed      uint64  `json:"seed"`
}

// bodyFile is one body. What came with version 3 is left out where it is as
// usual.
type bodyFile struct {
	Type   string             `json:"type,omitempty"` // Earth for the first planet, Barren for the others
	Seed   *uint64            `json:"seed"`
	Radius *float64           `json:"radius"`
	Water  *float64           `json:"water"`
	Relief *float64           `json:"relief"`
	Metal  *int               `json:"metal"`
	Orbit  *float64           `json:"orbit,omitempty"`
	Tilt   *float64           `json:"tilt,omitempty"`
	Around string             `json:"around,omitempty"` // "sun" or a body's number
	Knobs  map[string]float64 `json:"knobs,omitempty"`
	Stamps string             `json:"stamps,omitempty"`
	Start  bool               `json:"start,omitempty"` // players can start here too
	Called string             `json:"called,omitempty"`
	Moved  bool               `json:"moved,omitempty"`
	Parts  int                `json:"parts,omitempty"`
	Angle  float64            `json:"angle,omitempty"`
	Back   bool               `json:"back,omitempty"`

	Engines int `json:"engines,omitempty"`
}

// usualKind is the kind of a body that doesn't say: what all of them were
// before there were kinds.
func usualKind(home bool) Kind {
	if home {
		return Earth
	}
	return Barren
}

// encode is body n for a file, and whether it needs version 3.
func (s *System) encode(n int) (bodyFile, bool) {
	b := s.Body(n)
	home := n == 1
	f := bodyFile{Seed: &b.Seed, Radius: &b.Radius, Water: &b.Water, Relief: &b.Relief, Metal: &b.Metal}
	if !home || b.Orbit != 0 || b.Tilt != 0 {
		f.Orbit, f.Tilt = &b.Orbit, &b.Tilt
	}
	more := home && f.Orbit != nil
	if b.Kind != usualKind(home) {
		f.Type, more = b.Kind.String(), true
	}
	if b.Around != 0 {
		f.Around, more = "sun", true
		if b.Around != AroundSun {
			f.Around = strconv.Itoa(b.Around)
		}
	}
	for _, k := range b.Knobs.each() {
		if *k.v != 0 {
			if f.Knobs == nil {
				f.Knobs = map[string]float64{}
			}
			f.Knobs[k.name], more = *k.v, true
		}
	}
	f.Stamps, f.Start = b.Stamps.text(), b.Start
	f.Called, f.Moved, f.Parts, f.Angle, f.Back = b.Called, b.Moved, b.Parts, b.Angle, b.Back
	f.Engines = b.Engines
	if !home { // what a moon could be in version 2
		more = more || b.Radius > 400 || b.Metal > 40 || b.Orbit < 1500 || b.Orbit > 7000
	}
	return f, more
}

func (f *bodyFile) decode(home bool) (Spec, error) {
	if f.Seed == nil || f.Radius == nil || f.Water == nil || f.Relief == nil || f.Metal == nil || !home && (f.Orbit == nil || f.Tilt == nil) {
		return Spec{}, errMissing
	}
	b := Spec{Seed: *f.Seed, Radius: *f.Radius, Water: *f.Water, Relief: *f.Relief, Metal: *f.Metal, Kind: usualKind(home), Start: f.Start,
		Called: f.Called, Moved: f.Moved, Parts: f.Parts, Angle: f.Angle, Back: f.Back, Engines: f.Engines}
	if f.Orbit != nil {
		b.Orbit = *f.Orbit
	}
	if f.Tilt != nil {
		b.Tilt = *f.Tilt
	}
	if f.Type != "" {
		k, ok := protocol.KindOf(f.Type)
		if !ok {
			return Spec{}, fmt.Errorf("there is no type of planet called %q", f.Type)
		}
		b.Kind = k
	}
	switch f.Around {
	case "":
	case "sun":
		b.Around = AroundSun
	default:
		n, err := strconv.Atoi(f.Around)
		if err != nil || n < 1 {
			return Spec{}, fmt.Errorf("nothing can circle %q", f.Around)
		}
		b.Around = n
	}
	for name := range f.Knobs {
		if !slices.ContainsFunc(b.Knobs.each(), func(k knob) bool { return k.name == name }) {
			return Spec{}, fmt.Errorf("there is no knob called %q", name)
		}
	}
	for _, k := range b.Knobs.each() {
		*k.v = f.Knobs[k.name]
	}
	var err error
	b.Stamps, err = stampsOf(f.Stamps)
	return b, err
}

var errNewer = errors.New("this planet was made with a newer version of the game")

var errMissing = errors.New("something is missing")

// Encode is s as JSON. Decode gives back exactly s. A system that needs nothing
// newer is written the way it always was, so older copies of the game can read it.
func (s System) Encode() ([]byte, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	f := file{Version: 1, Name: s.Home.Name}
	if s.Moons > 0 {
		f.Version = 2
	}
	if s.Moons > 3 {
		f.Version = 3
	}
	if s.Moons > 5 || s.Home.Metal > 60 {
		f.Version = 5
	}
	for n := 1; n <= s.Bodies(); n++ {
		b, more := s.encode(n)
		if more {
			f.Version = max(f.Version, 3)
		}
		if b.Stamps != "" {
			f.Version = max(f.Version, 4)
		}
		if b.Start {
			f.Version = max(f.Version, 6)
		}
		if b.Called != "" || b.Moved || b.Parts != 0 || b.Angle != 0 || b.Knobs[depthKnob] != 0 {
			f.Version = max(f.Version, 7)
		}
		if b.Back {
			f.Version = 8
		}
		if n == 1 {
			f.bodyFile = b
		} else {
			f.Moons = append(f.Moons, b)
		}
	}
	if s.Moons > 9 || s.Home.Radius > 800 || s.Home.Metal > 120 {
		f.Version = max(f.Version, 7)
	}
	if b := s.Belt; b.Is() {
		f.Version = 8
		f.Belt = &beltFile{b.Count, b.Orbit, b.First, b.Every, b.Radius, b.Metal, b.Engines, b.Seed}
	}
	for n := 1; n <= s.Bodies(); n++ {
		if s.Body(n).Engines != 0 {
			f.Version = 8
		}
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
		return System{}, errNewer
	}
	var f file
	d := json.NewDecoder(bytes.NewReader(b))
	if err := d.Decode(&f); err != nil {
		return System{}, fmt.Errorf("not a planet file: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return System{}, errors.New("not a planet file: something follows the planet")
	}
	if f.Version < 1 {
		return System{}, errors.New("not a planet file: it has no version")
	}
	if len(f.Moons) > MaxMoons {
		return System{}, fmt.Errorf("%d moons, at most %d fit", len(f.Moons), MaxMoons)
	}
	home, err := f.decode(true)
	if err != nil {
		if err == errMissing {
			err = errors.New("not a whole planet: it needs seed, radius, water, relief and metal")
		}
		return System{}, err
	}
	home.Name = f.Name
	s := System{Home: home}
	for i := range f.Moons {
		m, err := f.Moons[i].decode(false)
		if err == errMissing {
			err = errors.New("it isn't whole: it needs seed, radius, water, relief, metal, orbit and tilt")
		}
		if err != nil {
			return System{}, fmt.Errorf("planet %d: %w", i+2, err)
		}
		s.Add(m)
	}
	if b := f.Belt; b != nil {
		s.Belt = Belt{Count: b.Asteroids, Orbit: b.Orbit, First: b.First, Every: b.Every, Radius: b.Radius, Metal: b.Metal, Engines: b.Engines, Seed: b.Seed}
	}
	for n := 1; n <= s.Bodies(); n++ { // "around": "1" says no more than leaving it out
		if b := s.Body(n); b.Around == 1 && n > 1 {
			b.Around = 0
		}
	}
	return s, s.Check()
}

// maxFile is far more than a system takes.
const maxFile = 64 << 10

// Load reads the system saved at path.
func Load(path string) (System, error) {
	b, err := readFile(path)
	if err != nil {
		return System{}, err
	}
	return Decode(b)
}

func readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err == nil && len(b) > maxFile {
		err = errors.New("not a planet file: it is too large")
	}
	return b, err
}

// Find is the premade system called name, or the one saved at that path.
func Find(name string) (System, error) {
	for _, s := range Premade() {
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
	return replaceFile(path, b)
}

func replaceFile(path string, b []byte) error {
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

// Premade are the systems that come with the game:
// new ones go last, since the first is what tests and pictures use.
func Premade() []System {
	return append(slices.Clone(premade), fourForts(), stoneRain, collisionCourse())
}

// collisionCourse is two planets alike on one path, coming toward each other: they meet after
// 15 minutes, and whoever is still on them is gone. Players start on both.
func collisionCourse() System {
	a := Spec{Name: "Collision Course", Called: "Castor", Seed: 12, Radius: 500, Water: 0.2, Relief: 0.06, Metal: 36, Kind: Lush, Knobs: Knobs{Rough: 0.1, Trees: 0.3}, Orbit: 24250, Angle: 90}
	b := a
	b.Name, b.Called, b.Around, b.Angle, b.Back = "", "Pollux", AroundSun, 270, true
	b.Start, b.Moved = true, true // the same ground as the first
	s := a.System()
	s.Add(b)
	return s
}

// stoneRain has a belt and a small moon that two engines move: what Halleys are for.
var stoneRain = System{Home: Spec{Name: "Stone Rain", Seed: 9, Radius: 520, Water: 0.15, Relief: 0.06, Metal: 36, Kind: Earth}, Moons: 2, Moon: [MaxMoons]Moon{
	{Kind: Barren, Seed: 101, Radius: 190, Relief: 0.07, Metal: 8, Knobs: Knobs{Craters: 0.7}, Orbit: 1900, Tilt: 10, Engines: 2},
	{Kind: Desert, Seed: 102, Radius: 430, Water: 0.04, Relief: 0.07, Metal: 24, Knobs: Knobs{Ravines: 0.4, Plateaus: 0.2}, Around: AroundSun, Orbit: 20000, Tilt: 3}},
	Belt: Belt{Count: 8, Orbit: 16000, First: 300, Every: 150, Radius: 150, Metal: 6, Engines: 1, Seed: 7}}

// fourForts has a platform for every player to start on, with the same metal
// around each: what the Place page of the designer is for.
func fourForts() System {
	s := System{Home: Spec{Name: "Four Forts", Seed: 2, Radius: 600, Water: 0.2, Relief: 0.06, Metal: 24, Kind: Earth, Knobs: Knobs{Trees: 0.2}}, Moons: 1, Moon: [MaxMoons]Moon{
		{Kind: Metal, Seed: 91, Radius: 260, Relief: 0.02, Metal: 30, Knobs: Knobs{Rough: -1, Plateaus: 0.5, Ravines: 0.5}, Orbit: 2600, Tilt: 10}}}
	at := mathx.V3(0.94, 0.3, 0).Norm()
	north := mathx.V3(0, 1, 0).ProjectOnPlane(at).Norm()
	east := north.Cross(at)
	place := func(x, z float64, t Stamp) {
		t.At = at.Add(east.Scale(x / s.Home.Radius)).Add(north.Scale(z / s.Home.Radius)).Norm()
		for _, p := range Around(t.At, 4) {
			t.At = p
			s.Home.Stamps = s.Home.Stamps.With(t)
		}
	}
	place(0, 0, Stamp{Tool: Flatten, Size: 200, Level: 1})
	place(0, 0, Stamp{Tool: Hill, Size: 200, Level: 0.12})
	place(0, 0, Stamp{Tool: Platform, Style: Ramps4, Size: 95, Level: -0.55})
	place(0, 0, Stamp{Tool: Landing, Size: 40})
	for _, m := range [][2]float64{{-55, 55}, {55, 55}, {55, -55}, {-55, -55}} {
		place(m[0], m[1], Stamp{Tool: Deposit, Size: 20})
		place(float64(2.6*m[0]), float64(2.6*m[1]), Stamp{Tool: Trees, Size: 45, Level: 0.6})
	}
	place(230, 60, Stamp{Tool: Platform, Style: PlateRound | Ramps2, Size: 45, Level: -0.3})
	place(230, 60, Stamp{Tool: Deposit, Size: 20})
	return s
}

var premade = []System{
	{Home: Spec{Name: "Twin Moons", Seed: 11, Radius: 500, Water: 0.3, Relief: 0.06, Metal: 30}, Moons: 2, Moon: [MaxMoons]Moon{
		{Kind: Barren, Seed: 21, Radius: 220, Water: 0, Relief: 0.08, Metal: 12, Orbit: 2000, Tilt: 20},
		{Kind: Barren, Seed: 22, Radius: 220, Water: 0.3, Relief: 0.04, Metal: 12, Orbit: 3500, Tilt: -20}}},
	{Home: Spec{Name: "Great Lakes", Seed: 4, Radius: 600, Water: 0.5, Relief: 0.05, Metal: 40}, Moons: 1, Moon: [MaxMoons]Moon{
		{Kind: Barren, Seed: 31, Radius: 300, Water: 0.1, Relief: 0.06, Metal: 14, Orbit: 3000, Tilt: 10}}},
	{Home: Spec{Name: "Dry Heights", Seed: 7, Radius: 400, Water: 0.08, Relief: 0.12, Metal: 28}, Moons: 1, Moon: [MaxMoons]Moon{
		{Kind: Barren, Seed: 41, Radius: 180, Water: 0, Relief: 0.12, Metal: 8, Orbit: 1500, Tilt: 0}}},
	{Home: Spec{Name: "Four Worlds", Seed: 15, Radius: 700, Water: 0.35, Relief: 0.07, Metal: 48}, Moons: 3, Moon: [MaxMoons]Moon{
		{Kind: Barren, Seed: 51, Radius: 250, Water: 0.2, Relief: 0.06, Metal: 10, Orbit: 2250, Tilt: 15},
		{Kind: Barren, Seed: 52, Radius: 180, Water: 0, Relief: 0.1, Metal: 12, Orbit: 4250, Tilt: -15},
		{Kind: Barren, Seed: 53, Radius: 350, Water: 0.45, Relief: 0.05, Metal: 20, Orbit: 6500, Tilt: 5}}},
	{Home: Spec{Name: "Giant's Garden", Seed: 1, Radius: 450, Water: 0.3, Relief: 0.06, Metal: 30, Kind: Lush, Knobs: Knobs{Trees: 0.4}, Around: 2, Orbit: 3000, Tilt: 12}, Moons: 3, Moon: [MaxMoons]Moon{
		{Kind: Gas, Seed: 61, Radius: 900, Relief: 0.02, Around: AroundSun, Orbit: 14000, Tilt: 0},
		{Kind: Ice, Seed: 62, Radius: 300, Water: 0.25, Relief: 0.07, Metal: 16, Knobs: Knobs{Rough: 0.2}, Around: 2, Orbit: 5000, Tilt: -10},
		{Kind: Volcano, Seed: 63, Radius: 250, Water: 0.3, Relief: 0.09, Metal: 22, Knobs: Knobs{Rough: 0.3, Ravines: 0.3}, Around: 2, Orbit: 7000, Tilt: 20}}},
	{Home: Spec{Name: "Fire and Ice", Seed: 1, Radius: 550, Water: 0.25, Relief: 0.09, Metal: 40, Kind: Volcano, Knobs: Knobs{Rough: 0.3, Ravines: 0.3}}, Moons: 2, Moon: [MaxMoons]Moon{
		{Kind: Barren, Seed: 71, Radius: 200, Relief: 0.06, Metal: 10, Knobs: Knobs{Craters: 0.6}, Orbit: 2000, Tilt: 15},
		{Kind: Ice, Seed: 72, Radius: 500, Water: 0.3, Relief: 0.07, Metal: 30, Knobs: Knobs{Rough: 0.2}, Around: AroundSun, Orbit: 18000, Tilt: 5}}},
	{Home: Spec{Name: "Desert Outpost", Seed: 1, Radius: 500, Water: 0.04, Relief: 0.07, Metal: 34, Kind: Desert, Knobs: Knobs{Ravines: 0.6, Plateaus: 0.2}}, Moons: 3, Moon: [MaxMoons]Moon{
		{Kind: Metal, Seed: 81, Radius: 300, Relief: 0.02, Metal: 40, Knobs: Knobs{Rough: -1, Plateaus: 0.5, Ravines: 0.5}, Orbit: 2500, Tilt: 10},
		{Kind: Ocean, Seed: 82, Radius: 550, Water: 0.6, Relief: 0.05, Metal: 30, Knobs: Knobs{Scale: 0.2, Heat: 0.3, Wet: 0.2}, Around: AroundSun, Orbit: 19000, Tilt: -5},
		{Kind: Gas, Seed: 83, Radius: 800, Relief: 0.02, Knobs: Knobs{Heat: -0.8}, Around: AroundSun, Orbit: 26000, Tilt: 4}}},
}
