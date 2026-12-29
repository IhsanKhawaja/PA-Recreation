package planetspec

import (
	"math/rand/v2"
	"path/filepath"
	"strings"
	"testing"
)

func anySystem() System {
	in := func(r Range) float64 { return r.Clamp(r.Min + rand.Float64()*(r.Max-r.Min)) }
	for {
		s := System{Home: Spec{Name: "Any", Seed: rand.Uint64(), Radius: in(RadiusRange), Water: in(WaterRange), Relief: in(ReliefRange), Metal: int(in(MetalRange))}}
		for range rand.IntN(MaxMoons + 1) {
			s.Add(Moon{rand.Uint64(), in(MoonRadiusRange), in(WaterRange), in(ReliefRange), int(in(MoonMetalRange)), in(OrbitRange), in(TiltRange)})
		}
		if s.Check() == nil {
			return s
		}
	}
}

func TestSystemRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	seen := [MaxMoons + 1]bool{}
	for range 300 {
		s := anySystem()
		seen[s.Moons] = true
		if err := s.Save(path); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err != nil || got != s {
			t.Fatalf("saved %+v, loaded %+v, %v", s, got, err)
		}
		if s.Fit() != s {
			t.Fatalf("Fit changes a system that fits: %+v", s)
		}
	}
	if seen != [MaxMoons + 1]bool{true, true, true, true} {
		t.Fatalf("not every number of moons was tried: %v", seen)
	}
}

func TestSystemEditing(t *testing.T) {
	s := Default().System()
	for i := range MaxMoons {
		if !s.Add(s.NewMoon(uint64(i))) {
			t.Fatal("no room")
		}
		if err := s.Check(); err != nil { // each new one finds a free orbit
			t.Fatalf("%d moons: %v", s.Moons, err)
		}
	}
	if s.Add(Moon{}) || len(s.All()) != MaxMoons {
		t.Error("room for a fourth moon")
	}
	want := s.Moon[2]
	s.Remove(1)
	if s.Moons != 2 || s.Moon[1] != want || s.Moon[2] != (Moon{}) {
		t.Errorf("after removing the second: %+v", s)
	}
	s.Remove(7)
	s.Remove(-1)
	if s.Moons != 2 {
		t.Error("removed a moon that isn't there")
	}
}

func TestSystemCheck(t *testing.T) {
	base := Premade()[0]
	for name, c := range map[string]struct {
		change func(*System)
		want   string
	}{
		"as it is":  {func(*System) {}, ""},
		"home":      {func(s *System) { s.Home.Radius = 1 }, "radius"},
		"moon":      {func(s *System) { s.Moon[1].Radius = 900 }, "moon 2: radius"},
		"tilt":      {func(s *System) { s.Moon[0].Tilt = 90 }, "moon 1: tilt"},
		"no metal":  {func(s *System) { s.Moon[0].Metal = 0 }, ""},
		"too close": {func(s *System) { s.Home.Radius, s.Moon[0].Radius, s.Moon[0].Orbit = 800, 400, 1700 }, "moon 1 is too close to the planet"},
		"crossing":  {func(s *System) { s.Moon[1].Orbit = s.Moon[0].Orbit + 300 }, "moons 1 and 2 are too close together"},
		"count":     {func(s *System) { s.Moons = 4 }, "at most 3"},
	} {
		s := base
		c.change(&s)
		err := s.Check()
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// Planets saved before there were moons still open, and a planet alone is
// still saved so that they would open.
func TestOldFiles(t *testing.T) {
	s, err := Decode([]byte(`{"version":1,"name":"A","seed":3,"radius":500,"water":0,"relief":0.06,"metal":24}`))
	if err != nil || s.Moons != 0 {
		t.Fatalf("%+v, %v", s, err)
	}
	b, _ := s.Encode()
	if !strings.Contains(string(b), `"version": 1`) || strings.Contains(string(b), "moons") {
		t.Errorf("a planet alone became %s", b)
	}
	b, _ = Premade()[0].Encode()
	if !strings.Contains(string(b), `"version": 2`) {
		t.Errorf("a system with moons became %s", b)
	}
	for in, want := range map[string]string{
		strings.Replace(string(b), `"tilt"`, `"tlit"`, 1):            "moon 1 isn't whole",
		strings.Replace(string(b), `"orbit": 2000`, `"orbit": 9`, 1): "moon 1: orbit",
	} {
		if _, err := Decode([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, want %q", err, want)
		}
	}
}

func TestPremade(t *testing.T) {
	names := map[string]bool{}
	for _, s := range Premade() {
		if err := s.Check(); err != nil {
			t.Errorf("%s: %v", s.Home.Name, err)
		}
		if names[s.Home.Name] || s.Fit() != s {
			t.Errorf("%s is there twice or doesn't fit", s.Home.Name)
		}
		names[s.Home.Name] = true
	}
}
