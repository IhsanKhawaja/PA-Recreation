package planetspec

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCode(t *testing.T) {
	longest := 0
	for range 200 {
		s := anySystem()
		code, err := s.Code()
		if err != nil {
			t.Fatal(err)
		}
		longest = max(longest, len(code))
		if got, err := FromCode(code); err != nil || got != s {
			t.Fatalf("came back as %+v, %v", got, err)
		}
		half := len(code) / 2
		if got, err := FromCode("try this one: `" + code[:half] + "\r\n" + code[half:] + "` it's good"); err != nil || got != s {
			t.Fatalf("in the middle of a message: %v", err)
		}
		if _, err := FromCode(code[:len(code)-9]); err == nil {
			t.Fatal("a code that is cut off still works")
		}
	}
	t.Logf("longest: %d letters", longest)
	s := Premade()[0]
	if code, _ := s.Code(); len(code) > 400 {
		t.Errorf("a small system takes %d letters", len(code))
	}
	for _, in := range []string{"", "hello", codeStart, codeStart + "!!", codeStart + "abcdefgh", strings.Repeat("x", MaxCode+1)} {
		if _, err := FromCode(in); err == nil {
			t.Errorf("%.20q is a system", in)
		}
	}
}

func TestPlanetByItself(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "p.json")
	for _, sys := range append(Premade(), anySystem(), anySystem()) {
		for n := 1; n <= sys.Bodies(); n++ {
			sys.Body(n).Called = "Mine"
			s := sys.Alone(n)
			if err := s.SavePlanet(path); err != nil {
				t.Fatal(err)
			}
			got, err := LoadPlanet(path)
			if err != nil || got != s || got.Moved != (n == 1) != sys.Body(n).Moved {
				t.Fatalf("%+v became %+v, %v", s, got, err)
			}
			if got.Start || got.Around != 0 || got.Name != "" {
				t.Errorf("it kept its place: %+v", got)
			}
		}
	}
	s := Default()
	if s.SavePlanet(path) == nil {
		t.Error("saved without a name")
	}
	if _, err := Load(path); err == nil {
		t.Error("a planet opens as a system")
	}
	if err := Premade()[0].Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPlanet(path); err == nil {
		t.Error("a system opens as a planet")
	}
}
