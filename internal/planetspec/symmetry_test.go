package planetspec

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The turns of a planet with n parts are n different ones, and two of them in a row are one
// of them again.
func TestTurns(t *testing.T) {
	at := mathx.V3(0.2, 0.5, 0.7).Norm()
	for _, n := range Parts {
		turns := Turns(n)
		if len(turns) != max(n, 1) {
			t.Fatalf("%d parts: %d turns", n, len(turns))
		}
		if turns[0].Of(at).Dist(at) != 0 {
			t.Errorf("%d parts: the first turn isn't none", n)
		}
		for i, a := range turns {
			p := a.Of(at)
			if math.Abs(p.Len()-1) > 1e-12 || a[0].Cross(a[1]).Dist(a[2]) > 1e-12 {
				t.Errorf("%d parts: turn %d stretches or mirrors", n, i)
			}
			for _, b := range turns[:i] {
				if p.Dist(b.Of(at)) < 0.05 {
					t.Errorf("%d parts: two are the same", n)
				}
			}
			for _, b := range turns {
				q, found := a.Of(b.Of(at)), false
				for _, c := range turns {
					found = found || c.Of(at).Dist(q) < 1e-9
				}
				if !found {
					t.Errorf("%d parts: two turns in a row lead elsewhere", n)
				}
			}
		}
	}
}

// What is placed in another part faces the same way there.
func TestStampInOtherParts(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, n := range Parts {
		for _, turn := range Turns(n) {
			s := randomStamp(rng)
			ahead := s.At.Add(Facing(s.At, s.Turn).Scale(0.1)).Norm()
			o := s.In(turn)
			if got := o.At.Add(Facing(o.At, o.Turn).Scale(0.1)).Norm(); got.Dist(turn.Of(ahead)) > 1e-9 {
				t.Fatalf("%d parts: %+v became %+v", n, s, o)
			}
		}
	}
}

// Worlds that were there before a planet could have names, parts, angles and deep water are
// the same ones as ever.
func TestHashesStay(t *testing.T) {
	want := []uint64{0x7ba0a9af96e7b672, 0x55df46132dc0881c, 0x1d92a5a14fcf828c, 0xf58311e69da4456c, 0xc4e54ce6a40d37a8, 0x4791dac0da6a9e23, 0xcef03876aa5513b6, 0xec79c3c94d62638d, 0xc8c781a231f51b1}
	for i, s := range append(Premade()[:8], Generate(7, 10, 1, 4)) {
		h := s.Home.Hash()
		for _, m := range s.All() {
			m.Engines = 0 // those came later too
			h = fold(h, m.HashMoon())
		}
		if h != want[i] {
			t.Errorf("%s: %#x, want %#x", s.Home.Name, h, want[i])
		}
	}
	s := Default()
	named := s
	named.Called = "Vega"
	if named.Hash() != s.Hash() {
		t.Error("a name makes another planet")
	}
	for _, change := range []func(*Spec){func(s *Spec) { s.Moved = true }, func(s *Spec) { s.Parts = 2 }, func(s *Spec) { s.Parts = 3 }, func(s *Spec) { s.Angle = 2 }, func(s *Spec) { s.Knobs.Depth = 0.1 }} {
		o := s
		change(&o)
		if o.Hash() == s.Hash() {
			t.Errorf("the hash misses a change: %+v", o)
		}
	}
}
