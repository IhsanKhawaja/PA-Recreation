package planetspec

import (
	"math"
	"strings"
	"testing"
)

// A belt and engines come back from a file as they were, and only files with any need the
// newest version of the game.
func TestBeltFiles(t *testing.T) {
	s := stoneRain
	b, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Decode(b); err != nil || got != s {
		t.Errorf("%v: %+v, want %+v", err, got.Belt, s.Belt)
	}
	if !strings.Contains(string(b), `"version": 8,`) {
		t.Error("an older game would open it without its belt")
	}
	moved := Premade()[0]
	moved.Home.Engines = 25
	if b, err = moved.Encode(); err != nil || !strings.Contains(string(b), `"version": 8,`) {
		t.Errorf("a planet that can be moved: %v", err)
	}
	if got, _ := Decode(b); got != moved {
		t.Error("the engines are gone")
	}
}

func TestBeltNumbers(t *testing.T) {
	for name, change := range map[string]func(*System){
		"too many asteroids": func(s *System) { s.Belt.Count = MaxAsteroids + 1 },
		"none":               func(s *System) { s.Belt.Count = 0 },
		"no engines":         func(s *System) { s.Belt.Engines = 0 },
		"too often":          func(s *System) { s.Belt.Every = 1 },
		"a giant":            func(s *System) { s.Belt.Radius = 800 },
		"through a planet":   func(s *System) { s.Belt.Orbit = 12000 },
		"in the sun":         func(s *System) { s.Belt.Orbit = BeltOrbitRange.Min - 1 },
		"26 engines":         func(s *System) { s.Moon[0].Engines = 26 },
	} {
		s := stoneRain
		change(&s)
		if s.Check() == nil {
			t.Errorf("%s: nothing is wrong with it", name)
		}
		if name == "none" {
			continue
		}
		if f := s.Fit(); f.Settle(0).Check() != nil {
			t.Errorf("%s: %v once it is made to fit", name, f.Settle(0).Check())
		}
	}
	gas := Premade()[4]
	gas.Moon[0].Engines = 3
	if gas.Check() == nil {
		t.Error("a gas giant with engines")
	}
}

// Made-up systems have no belt by themselves, and their moons can be moved.
func TestMadeUpEngines(t *testing.T) {
	for seed := range uint64(200) {
		s := Generate(seed, 1+int(seed%16), int(seed%3), 2+int(seed%7))
		if s.Belt != (Belt{}) {
			t.Fatalf("seed %d has a belt", seed)
		}
		for i, m := range s.All() {
			want := 0
			if s.Parent(i+2) != 0 && !m.Kind.Gas() {
				want = MoonEngines(m.Radius)
			}
			if m.Engines != want || want != 0 && (want < 5 || want > 7) {
				t.Errorf("seed %d: body %d, radius %v, takes %d engines", seed, i+2, m.Radius, m.Engines)
			}
		}
	}
}

// What is moved next to the belt makes it give way.
func TestBeltGivesWay(t *testing.T) {
	s := stoneRain
	s.Moon[1].Orbit = 16000
	s = s.Settle(3)
	if err := s.Check(); err != nil || s.Moon[1].Orbit != 16000 {
		t.Fatalf("%v, the planet is at %v", err, s.Moon[1].Orbit)
	}
	if s = s.BeltAt(12000); s.Check() != nil || math.Abs(s.Belt.Orbit-12000) > 4000 {
		t.Errorf("%v, the belt is at %v", s.Check(), s.Belt.Orbit)
	}
}

// Every made-up system has room for a belt, clear of everything in it, and a file and a code
// give it back. Without a belt nothing is any different.
func TestBelt(t *testing.T) {
	for _, n := range []int{1, 2, 5, 10, 16} {
		for seed := range uint64(40) {
			s := Generate(seed, n, 1, 2)
			was := s
			if !s.AddBelt(4, seed) {
				t.Errorf("%d planets, seed %d: no room for a belt", n, seed)
				continue
			}
			if err := s.Check(); err != nil {
				t.Fatalf("%d planets, seed %d: %v", n, seed, err)
			}
			if s.Fit() != s || s.Settle(0) != s {
				t.Fatalf("%d planets, seed %d: the belt changes by itself", n, seed)
			}
			b, err := s.Encode()
			if err != nil || !strings.Contains(string(b), `"version": 8`) {
				t.Fatalf("file: %v\n%s", err, b)
			}
			if d, err := Decode(b); err != nil || d != s {
				t.Fatalf("the file gives back something else: %v", err)
			}
			if s.Belt = (Belt{}); s != was {
				t.Fatal("the belt changed the planets")
			}
		}
	}
}

// A planet that is moved into the belt pushes it aside, and a file with one in it is refused.
func TestBeltMakesRoom(t *testing.T) {
	s := Default().System()
	s.AddBelt(5, 1)
	m := s.NewMoon(3)
	m.Around, m.Orbit, m.Radius = AroundSun, s.Belt.Orbit+300, 500
	s.Add(m)
	if err := s.Check(); err == nil || !strings.Contains(err.Error(), "asteroid belt") {
		t.Fatalf("a planet in the belt: %v", err)
	}
	f := s.Settle(2)
	if f.Check() != nil || f.OrbitOf(2) != m.Orbit || f.Belt.Orbit == s.Belt.Orbit {
		t.Errorf("the belt didn't make room: %v, planet at %v, belt at %v", f.Check(), f.OrbitOf(2), f.Belt.Orbit)
	}
}
