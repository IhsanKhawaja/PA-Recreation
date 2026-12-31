package planetspec

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

// Every system that is made up is one that can be played in, with as many bodies as were
// asked for, a moon close to the first planet, and no more than a journey of a few minutes across.
func TestGenerate(t *testing.T) {
	names, kinds := map[string]bool{}, map[Kind]int{}
	giants := [3]int{}
	for seed := range uint64(6000) {
		n, size, players := 1+int(seed%MaxBodies), int(seed/10%3), 1+int(seed/30%mostPlayers)
		s := Generate(seed, n, size, players)
		fail := func(why string, v ...any) {
			t.Helper()
			t.Fatalf("seed %d, %d bodies, size %d, %d players: "+why+": %+v", append(append([]any{seed, n, size, players}, v...), s)...)
		}
		if err := s.Check(); err != nil {
			fail("%v", err)
		}
		if s.Fit() != s || s.Settle(0) != s {
			fail("something had to be put right")
		}
		if s.Bodies() != n || s.Parent(1) != 0 || s.Home.Radius < float64(roomFor[players]) {
			fail("not what was asked for")
		}
		if name := s.Home.Name; utf8.RuneCountInString(name) < 5 || strings.TrimSpace(name) != name {
			fail("called %q", name)
		}
		names[s.Home.Name] = true
		kinds[s.Home.Kind]++
		if clusters := s.Home.Metal / clusterSpots(int(s.Home.Radius)); clusters < max(3*players, 8) {
			fail("metal for %d clusters", clusters)
		}
		if n > 1 && (s.Parent(2) != 1 || s.OrbitOf(2) > 3.6*s.Home.Radius) {
			fail("the second body isn't a moon close by")
		}
		gas, far := 0, 0.0
		for b := 2; b <= n; b++ {
			kinds[s.Body(b).Kind]++
			if s.Body(b).Kind.Gas() {
				gas++
				if s.Parent(b) != 0 {
					fail("a gas giant is a moon")
				}
			}
			if p := s.Parent(b); p > 1 && p >= b {
				fail("a moon comes before its planet")
			}
			if s.Parent(b) == 0 {
				far = max(far, s.OrbitOf(b))
			}
		}
		if gas > 2 || gas > 0 && n < 4 || gas > 1 && n < 8 {
			fail("%d gas giants", gas)
		}
		if n >= 8 {
			giants[gas]++
		}
		if far > 30000 {
			fail("%v from the sun", far)
		}
	}
	if len(names) < 3000 {
		t.Errorf("only %d names", len(names))
	}
	for k := Earth; k <= Gas; k++ {
		if kinds[k] < 200 {
			t.Errorf("%d planets of type %v in 6000 systems", kinds[k], k)
		}
	}
	if giants[0] == 0 || giants[1] == 0 || giants[2] == 0 {
		t.Errorf("gas giants in the large systems: %v", giants)
	}
}

// The same numbers give the same system on every computer: these hashes are to be the
// same wherever the tests run. They change only when the way systems are made does.
func TestGenerateIsTheSameEverywhere(t *testing.T) {
	var h uint64
	for seed := range uint64(300) {
		s := Generate(seed, 1+int(seed%MaxBodies), int(seed%3), 1+int(seed%mostPlayers))
		h = fold(h, s.Home.Hash())
		for _, m := range s.All() {
			h = fold(h, m.HashMoon())
		}
		for _, r := range s.Home.Name {
			h = fold(h, uint64(r))
		}
	}
	if want := uint64(0x6469d77257a865e7); h != want {
		t.Errorf("the hash is %#x, want %#x", h, want)
	}
	if a, b := Generate(1, 5, 1, 2), Generate(2, 5, 1, 2); a == b {
		t.Error("two seeds give the same system")
	}
	for _, b := range []System{Generate(1, 0, -1, 0), Generate(1, 99, 7, 99)} { // out of range: the nearest
		if b.Check() != nil {
			t.Errorf("%v", b.Check())
		}
	}
	if s := Generate(1, 99, 7, 99); s.Bodies() != MaxBodies || math.Abs(s.Home.Radius-750) > 20 {
		t.Errorf("the most there is: %d bodies, radius %v", s.Bodies(), s.Home.Radius)
	}
}
