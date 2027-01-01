package planetspec

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func randomStamp(rng *rand.Rand) Stamp {
	t := Tool(1 + rng.IntN(int(numTools)-1))
	r := t.Sizes()
	return Stamp{Tool: t, Style: uint8(rng.IntN(int(maxStyle[t]) + 1)), At: mathx.V3(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()).Norm(),
		Size: r.Min + rng.Float64()*(r.Max-r.Min), Level: rng.Float64()*2 - 1, Turn: rng.Float64() * 2 * math.Pi}
}

// A stamp comes out of the string as it went in, but for the rounding, and
// what comes out goes in again to the same bytes.
func TestStampsPack(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	at := []mathx.Vec3{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}, mathx.V3(1, 0, -1).Norm()}
	for i := range 20000 {
		s := randomStamp(rng)
		if i < len(at) {
			s.At = at[i]
		}
		e := Stamps("").With(s)
		got := e.At(0)
		turn := math.Mod(math.Abs(got.Turn-s.Turn), 2*math.Pi)
		if got.Tool != s.Tool || got.Style != s.Style || got.At.Dist(s.At)*800 > 0.06 || math.Abs(got.Size-s.Size) > 0.5 || math.Abs(got.Level-s.Level) > 0.0051 || min(turn, 2*math.Pi-turn) > 0.013 {
			t.Fatalf("%+v came out as %+v", s, got)
		}
		if math.Abs(got.At.Len()-1) > 1e-12 {
			t.Fatalf("%+v isn't a direction", got.At)
		}
		if again := Stamps("").With(got); again != e {
			t.Fatalf("%x became %x", e, again)
		}
		if err := e.check(Earth); err != nil {
			t.Fatalf("%+v: %v", got, err)
		}
	}
	var e Stamps
	for range 5 {
		e = e.With(randomStamp(rng))
	}
	if g := e.Without(2); g.Len() != 4 || g.At(1) != e.At(1) || g.At(2) != e.At(3) {
		t.Error("Without took another one")
	}
}

// The largest system there can be fits a file and the message to the other
// players (netplay's 32 KB), and comes back the same.
func TestStampsInFiles(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	s := Default().System()
	for s.Add(s.NewMoon(999_999)) {
	}
	s = s.Settle(0)
	plain := s
	for n := 1; n <= s.Bodies(); n++ {
		for k := range s.Body(n).Knobs.each() {
			*s.Body(n).Knobs.each()[k].v = 0.123
		}
		s.Body(n).Called, s.Body(n).Parts, s.Body(n).Angle = "Twenty-four letters long", 12, 123.45
		for range MaxAllStamps / s.Bodies() {
			s.Body(n).Stamps = s.Body(n).Stamps.With(randomStamp(rng))
		}
	}
	b, err := s.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 26<<10 {
		t.Errorf("%d bytes", len(b))
	}
	if got, err := Decode(b); err != nil || got != s {
		t.Errorf("came back otherwise: %v", err)
	}
	if !strings.Contains(string(b), `"version": 7`) { // of its many moons and the depth of its seas (TestNewestFiles has the others)
		t.Error("an older game would open it without what was placed")
	}
	if s.Home.Hash() == plain.Home.Hash() || s.Moon[0].HashMoon() == plain.Moon[0].HashMoon() {
		t.Error("the hash misses what was placed")
	}
	more := s
	for range MaxAllStamps%s.Bodies() + 3 {
		more.Home.Stamps = more.Home.Stamps.With(randomStamp(rng))
	}
	if more.Check() == nil {
		t.Error("more than fit in a system")
	}
	for what, e := range map[string]Stamps{"cut off": s.Home.Stamps[:12], "no tool": "\x00abcdefg", "a tool to come": "\xf0abcdefg", "too small": Stamps([]byte{0x10, 0, 0, 0, 0, 3, 0, 0}),
		"a style there isn't": Stamps([]byte{0x15, 0, 0, 0, 0, 100, 0, 0}), "too many": Stamps(strings.Repeat(string(s.Home.Stamps[:8]), MaxStamps+1)), "level": Stamps([]byte{0x10, 0, 0, 0, 0, 100, 0x80, 0})} {
		bad := plain
		bad.Home.Stamps = e
		if bad.Check() == nil {
			t.Errorf("%s: nothing said", what)
		}
		if err := bad.Fit().Check(); err != nil {
			t.Errorf("%s: %v after Fit", what, err)
		}
	}
	gas := s.Moon[0].Typical(Gas)
	if gas.Stamps != "" {
		t.Error("a gas giant kept what was placed")
	}
}

func TestAround(t *testing.T) {
	at := mathx.V3(0.3, 0.5, -0.8).Norm()
	for _, n := range []int{1, 2, 4} {
		all := Around(at, n)
		if len(all) != n || all[0] != at {
			t.Fatalf("%d copies: %v", n, all)
		}
		for i, p := range all {
			if math.Abs(p.Len()-1) > 1e-12 || p.Y != at.Y {
				t.Errorf("copy %d is at %v", i, p)
			}
			for _, o := range all[:i] {
				if p.Dist(o) < 0.5 {
					t.Errorf("copies %v and %v", p, o)
				}
			}
		}
	}
}
