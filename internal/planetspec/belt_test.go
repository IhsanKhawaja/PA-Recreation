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

// Made-up systems have a belt about every other time, clear of every planet, and small moons can be
// moved. With one or two planets there is none.
func TestMadeUpBelts(t *testing.T) {
	with := 0
	for seed := range uint64(400) {
		n := 3 + int(seed%8)
		s := Generate(seed, n, int(seed%3), 2+int(seed%7))
		if err := s.Check(); err != nil {
			t.Fatal(err)
		}
		if s.Belt.Is() {
			with++
			if near := math.Abs(s.Belt.Orbit - s.OrbitOf(1)); s.Parent(1) == 0 && near > 20000 {
				t.Errorf("seed %d: the belt is %v from the first planet", seed, near)
			}
		}
		for i, m := range s.All() {
			if want := s.Parent(i+2) != 0 && m.Radius < MovedByFew && !m.Kind.Gas(); (m.Engines != 0) != want {
				t.Errorf("seed %d: body %d, radius %v, takes %d engines", seed, i+2, m.Radius, m.Engines)
			}
		}
		if Generate(seed, 2, 1, 2).Belt.Is() {
			t.Error("a belt in a system of two")
		}
	}
	if with < 160 || with > 240 {
		t.Errorf("%d of 400 systems have a belt", with)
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
