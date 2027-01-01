package planetspec

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	if err := Default().Check(); err != nil {
		t.Error(err)
	}
}

func TestCheck(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*Spec)
		want   string // part of the error; "" = fine
	}{
		"as it is":     {func(*Spec) {}, ""},
		"no name":      {func(s *Spec) { s.Name = "  " }, "no name"},
		"invisible":    {func(s *Spec) { s.Name = "\u200b" }, "no name"},
		"long name":    {func(s *Spec) { s.Name = strings.Repeat("é", MaxName+1) }, "characters"},
		"longest name": {func(s *Spec) { s.Name = strings.Repeat("é", MaxName) }, ""},
		"line break":   {func(s *Spec) { s.Name = "a\nb" }, "can't be shown"},
		"bad UTF-8":    {func(s *Spec) { s.Name = "a\xff" }, "can't be shown"},
		"too small":    {func(s *Spec) { s.Radius = 299 }, "radius"},
		"too large":    {func(s *Spec) { s.Radius = 1201 }, "radius"},
		"all water":    {func(s *Spec) { s.Water = 1 }, "water"},
		"no water":     {func(s *Spec) { s.Water = 0 }, ""},
		"not a number": {func(s *Spec) { s.Water = math.NaN() }, "water"},
		"infinite":     {func(s *Spec) { s.Relief = math.Inf(1) }, "relief"},
		"no metal":     {func(s *Spec) { s.Metal = 0 }, "metal"},
	} {
		s := Default()
		c.change(&s)
		err := s.Check()
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
		if f := s.Fit(); f.Name == Default().Name && f.Check() != nil {
			t.Errorf("%s: still wrong after Fit: %v", name, f.Check())
		}
	}
}

// The hash is part of the state hash of every match on a designed planet and
// must never change for a planet somebody saved.
func TestHash(t *testing.T) {
	const want = 0xedb8f69f0f050da9
	if got := Default().Hash(); got != want {
		t.Errorf("Default().Hash() = %#x, want %#x", got, uint64(want))
	}
	renamed := Default()
	renamed.Name = "Other"
	if renamed.Hash() != Default().Hash() {
		t.Error("the name changes the hash")
	}
	zero, minus := Default(), Default()
	zero.Water, minus.Water = 0, math.Copysign(0, -1)
	if zero.Hash() != minus.Hash() {
		t.Error("no water has two hashes")
	}
	seen := map[uint64]bool{Default().Hash(): true}
	for i, change := range []func(*Spec){func(s *Spec) { s.Seed++ }, func(s *Spec) { s.Radius++ }, func(s *Spec) { s.Water += 0.01 }, func(s *Spec) { s.Relief += 0.01 }, func(s *Spec) { s.Metal++ }, func(s *Spec) { s.Kind = Lush }, func(s *Spec) { s.Knobs.Rough = 0.1 }, func(s *Spec) { s.Knobs.Scale = 0.1 }, func(s *Spec) { s.Tilt = 3 }, func(s *Spec) { s.Around = 2 }} {
		s := Default()
		change(&s)
		if seen[s.Hash()] {
			t.Errorf("change %d leaves the hash", i)
		}
		seen[s.Hash()] = true
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "planets", "one.json")
	for range 200 { // every value comes back to the last bit
		in := func(r Range) float64 { return r.Clamp(r.Min + rand.Float64()*(r.Max-r.Min)) }
		s := Spec{Name: `Bob's "world" é`, Seed: rand.Uint64(), Radius: in(RadiusRange), Water: in(WaterRange), Relief: in(ReliefRange), Metal: int(in(MetalRange))}
		if err := s.System().Save(path); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err != nil || got != s.System() {
			t.Fatalf("saved %+v, loaded %+v, %v", s, got, err)
		}
	}
	bad := Default()
	bad.Metal = 0
	if bad.System().Save(path) == nil {
		t.Error("saved a planet without metal")
	}
	if _, err := Load(path); err != nil {
		t.Errorf("the refused save broke the file: %v", err)
	}
	if left, _ := os.ReadDir(filepath.Dir(path)); len(left) != 1 {
		t.Errorf("files left behind: %v", left)
	}
	if _, err := Load(path + "x"); !os.IsNotExist(err) {
		t.Errorf("a missing file: %v", err)
	}
	if err := os.WriteFile(path, make([]byte, maxFile+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("a huge file: %v", err)
	}
}

func TestDecodeRefuses(t *testing.T) {
	good := `{"version":1,"name":"A","seed":3,"radius":500,"water":0,"relief":0.06,"metal":24}`
	if s, err := Decode([]byte(good)); err != nil || s.Home.Water != 0 || s.Home.Seed != 3 {
		t.Errorf("%+v, %v", s, err)
	}
	for in, want := range map[string]string{
		``:   "not a planet file",
		`[]`: "not a planet file",
		`{}`: "no version",
		strings.Replace(good, `"version":1`, `"version":8`, 1): "newer version",
		`{"version":8,"radius":{"km":5}}`:                      "newer version",
		strings.Replace(good, `"water":0,`, ``, 1):             "whole planet",
		strings.Replace(good, `"metal":24`, `"metal":1`, 1):    "metal",
		strings.Replace(good, `"seed":3`, `"seed":-3`, 1):      "not a planet file",
		strings.Replace(good, `500`, `1e999`, 1):               "not a planet file",
		good + good:                                            "something follows",
	} {
		if _, err := Decode([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", in, err, want)
		}
	}
}
