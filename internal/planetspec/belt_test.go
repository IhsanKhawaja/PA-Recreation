package planetspec

import (
	"strings"
	"testing"
)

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

// What a planet needs to be moved is in its file.
func TestEngines(t *testing.T) {
	s := Premade()[0]
	s.Body(2).Engines = 3
	b, err := s.Encode()
	if d, err2 := Decode(b); err != nil || err2 != nil || d != s {
		t.Fatalf("the file gives back something else: %v %v", err, err2)
	}
	gas := s.Moon[0].Typical(Gas)
	if gas.Engines != 0 {
		t.Error("a gas giant can be moved")
	}
}
