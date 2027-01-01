package planetspec

import (
	"math"
	"slices"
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
		if s.Bodies() != n || s.Parent(1) != 0 || s.Home.Radius < float64(roomFor(players)) {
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
		if far > 39000 && n <= manyBodies || far > 56000 {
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

// The orbits are evenly spread: planets keep clear of the sun and about as far apart as
// Titans has them, no step far wider than another, and a moon isn't on top of its planet.
func TestGeneratedOrbitsAreEven(t *testing.T) {
	wide := 0
	for seed := range uint64(4000) {
		n := 2 + int(seed%(MaxBodies-1))
		s := Generate(seed, n, int(seed/9%3), 2)
		var suns []float64
		for b := 1; b <= n; b++ {
			o := s.OrbitOf(b)
			if p := s.Parent(b); p == 0 {
				suns = append(suns, o)
			} else if gap := o - s.Body(p).Radius - s.Body(b).Radius; gap < 450 || gap < 1.3*s.Body(p).Radius && o > OrbitRange.Min+moonStep {
				t.Fatalf("seed %d, %d bodies: a moon %.0f above a planet of radius %.0f", seed, n, gap, s.Body(p).Radius)
			}
		}
		slices.Sort(suns)
		if least := 8500.0; n < 8 && suns[0] < least {
			t.Fatalf("seed %d, %d bodies: %v from the sun", seed, n, suns[0])
		}
		least, most := math.Inf(1), 0.0
		for i := 1; i < len(suns); i++ {
			least, most = min(least, suns[i]-suns[i-1]), max(most, suns[i]-suns[i-1])
		}
		if len(suns) > 1 && least < 3000 {
			t.Fatalf("seed %d, %d bodies: two planets pass each other %v apart", seed, n, least)
		}
		if most > 1.5*least {
			wide++
		}
	}
	if wide > 80 { // some of the fullest systems have no room for even steps
		t.Errorf("%d of 4000 systems have orbits far apart beside orbits close together", wide)
	}
}

// The same numbers give the same system on every computer: these hashes are to be the
// same wherever the tests run. They change only when the way systems are made does.
func TestGenerateIsTheSameEverywhere(t *testing.T) {
	var h uint64
	for seed := range uint64(300) {
		s := Generate(seed, 1+int(seed%10), int(seed%3), 1+int(seed%8)) // as many as there could be at first
		h = fold(h, s.Home.Hash())
		for _, m := range s.All() {
			m.Engines = 0 // the planets are what they were before there were any (belt_test.go)
			h = fold(h, m.HashMoon())
		}
		for _, r := range s.Home.Name {
			h = fold(h, uint64(r))
		}
	}
	if want := uint64(0x52516fded3c7d09d); h != want {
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
	if s := Generate(1, 99, 7, 99); s.Bodies() != MaxBodies || s.Home.Radius != 1130 {
		t.Errorf("the most there is: %d bodies, radius %v", s.Bodies(), s.Home.Radius)
	}
}
