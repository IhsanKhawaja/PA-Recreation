package planetspec

import (
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func anyIn(r Range) float64 { return r.Clamp(r.Min + rand.Float64()*(r.Max-r.Min)) }

func anyBody(home bool) Spec {
	b := Spec{Seed: rand.Uint64(), Water: anyIn(WaterRange), Relief: anyIn(ReliefRange), Kind: Kind(rand.IntN(int(protocol.NumKinds))), Tilt: anyIn(TiltRange)}
	if home && b.Kind.Gas() {
		b.Kind = Lush
	}
	radius, metal := b.limits(home)
	b.Radius, b.Metal = anyIn(radius), int(anyIn(metal))
	if rand.IntN(2) == 0 {
		b.Called, b.Angle = "Vega IV", anyIn(AngleRange)
	}
	if !b.Kind.Gas() {
		b.Parts = Parts[rand.IntN(len(Parts))]
	}
	for _, k := range b.Knobs.each() {
		if rand.IntN(2) == 0 {
			*k.v = anyIn(k.r)
		}
	}
	return b
}

// anySystem is a valid system of any kind.
func anySystem() System {
	for {
		s := System{Home: anyBody(true)}
		s.Home.Name = "Any"
		for range rand.IntN(MaxMoons + 1) {
			m := anyBody(false)
			m.Orbit = anyIn(OrbitRange)
			s.Add(m)
			if rand.IntN(2) == 0 {
				s.SetParent(s.Bodies(), rand.IntN(s.Bodies()))
			}
		}
		if rand.IntN(3) == 0 {
			s.SetParent(1, rand.IntN(s.Bodies()+1))
		}
		if s = s.Settle(0); s.Check() == nil {
			return s
		}
	}
}

func TestSystemRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	seen := [MaxMoons + 1]bool{}
	for i := 0; i < 400 || i < 20000 && slices.Contains(seen[:], false); i++ { // full ones are rare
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
	if slices.Contains(seen[:], false) {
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
		t.Error("room for one too many")
	}
	want := s.Moon[2]
	s.Remove(1)
	if s.Moons != MaxMoons-1 || s.Moon[1] != want || s.Moon[MaxMoons-1] != (Moon{}) {
		t.Errorf("after removing the second: %+v", s)
	}
	s.Remove(MaxMoons)
	s.Remove(-1)
	if s.Moons != MaxMoons-1 {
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
		"moon":      {func(s *System) { s.Moon[1].Radius = 900 }, "planet 3: radius"},
		"tilt":      {func(s *System) { s.Moon[0].Tilt = 90 }, "planet 2: tilt"},
		"no metal":  {func(s *System) { s.Moon[0].Metal = 0 }, ""},
		"too close": {func(s *System) { s.Home.Radius, s.Moon[0].Radius, s.Moon[0].Orbit = 800, 400, 1700 }, "planet 2 is too close to what it circles"},
		"crossing":  {func(s *System) { s.Moon[1].Orbit = s.Moon[0].Orbit + 300 }, "planet 2 and planet 3 are too close together"},
		"count":     {func(s *System) { s.Moons = MaxMoons + 1 }, "at most 15"},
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
		strings.Replace(string(b), `"tilt"`, `"tlit"`, 1):            "planet 2: it isn't whole",
		strings.Replace(string(b), `"orbit": 2000`, `"orbit": 9`, 1): "planet 2: orbit",
	} {
		if _, err := Decode([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v, want %q", err, want)
		}
	}
}

// What older games can't have is saved as something that they say is from a newer one;
// everything else stays as it was, and what comes after this game is refused.
func TestNewestFiles(t *testing.T) {
	version := func(s System) string {
		b, err := s.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := Decode(b); err != nil || got != s {
			t.Errorf("it is read as %+v, %v", got, err)
		}
		return strings.TrimSpace(strings.SplitN(string(b), "\n", 3)[1])
	}
	s := Default().System()
	for i := range MaxMoons {
		s.Add(s.NewMoon(uint64(i)))
		want := `"version": 3,`
		if s.Moons <= 3 {
			want = `"version": 2,`
			if s.Moon[i].Orbit > 7000 {
				t.Fatal("the test needs a system that fits version 2")
			}
		} else if s.Moons > 9 {
			want = `"version": 7,`
		} else if s.Moons > 5 {
			want = `"version": 5,`
		}
		if got := version(s); got != want {
			t.Errorf("%d moons: %s, want %s", s.Moons, got, want)
		}
	}
	for s.Moons > 9 {
		s.Remove(s.Moons - 1)
	}
	stamped := s
	stamped.Home.Stamps = stamped.Home.Stamps.With(Stamp{Tool: Hill, At: mathx.V3(1, 0, 0), Size: 40, Level: 0.5})
	if got := version(stamped); got != `"version": 5,` {
		t.Errorf("many moons and something placed: %s", got)
	}
	stamped.Moons, stamped.Moon = 0, [MaxMoons]Moon{}
	if got := version(stamped); got != `"version": 4,` {
		t.Errorf("something placed: %s", got)
	}
	rich := Default().System()
	rich.Home.Metal = 60
	if got := version(rich); got != `"version": 1,` {
		t.Errorf("60 metal spots: %s", got)
	}
	rich.Home.Metal = 61
	if got := version(rich); got != `"version": 5,` {
		t.Errorf("61 metal spots: %s", got)
	}
	rich.Home.Metal = 120
	if got := version(rich); got != `"version": 5,` {
		t.Errorf("120 metal spots: %s", got)
	}
	large := Default().System()
	large.Home.Radius = 801
	if got := version(large); got != `"version": 7,` {
		t.Errorf("a first planet of more than 800: %s", got)
	}
	starts := Default().System()
	starts.Add(starts.NewMoon(1))
	if !starts.SetStart(2, true) || starts.Starts() != 2 {
		t.Fatal("a moon that can't be started on")
	}
	if got := version(starts); got != `"version": 6,` {
		t.Errorf("two planets to start on: %s", got)
	}
	for name, change := range map[string]func(*Spec){
		"a name":        func(s *Spec) { s.Called = "Vega" },
		"another place": func(s *Spec) { s.Moved = true },
		"equal parts":   func(s *Spec) { s.Parts = 4 },
		"an angle":      func(s *Spec) { s.Angle = 90 },
		"deep water":    func(s *Spec) { s.Knobs.Depth = 0.5 },
	} {
		for n := 1; n <= 2; n++ {
			s := Premade()[1]
			change(s.Body(n))
			if got := version(s); got != `"version": 7,` {
				t.Errorf("planet %d with %s: %s", n, name, got)
			}
		}
	}
	b, _ := s.Encode()
	if _, err := Decode([]byte(strings.Replace(string(b), `"version": 5`, `"version": 8`, 1))); err == nil || !strings.Contains(err.Error(), "newer version") {
		t.Errorf("a file from a newer game: %v", err)
	}
}

// Players can start on every planet with ground, and on more ground more of them.
func TestStarts(t *testing.T) {
	s := Premade()[4] // Giant's Garden
	if s.SetStart(1, true) || s.SetStart(9, true) || s.SetStart(2, true) || !s.CanStart(1) || s.CanStart(2) || s.Starts() != 1 {
		t.Fatalf("planet 1, one that isn't there or a gas giant can be marked: %d starts", s.Starts())
	}
	if !s.SetStart(3, true) || !s.CanStart(3) || s.Check() != nil || s.Fit() != s {
		t.Fatalf("an ice world can't be marked: %v", s.Check())
	}
	if h := s; !h.StartOn(1) || h.Home.Start || h.Check() != nil {
		t.Errorf("made the first planet, it is still marked: %v", h.Check())
	}
	gas := s
	*gas.Body(3) = gas.Body(3).Typical(Gas)
	if gas.CanStart(3) {
		t.Error("turned into a gas giant, it is still a place to start")
	}
	for _, c := range []struct {
		radius, water float64
		want          int
	}{{180, 0, 1}, {250, 0, 2}, {250, 0.5, 1}, {350, 0.3, 3}, {480, 0.3, 6}, {800, 0, 26}, {1200, 0, 32}} {
		if got := (&Spec{Radius: c.radius, Water: c.water}).Room(); got != c.want {
			t.Errorf("radius %v, water %v: room for %d, want %d", c.radius, c.water, got, c.want)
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

// Systems saved before there were types of planets are what they were, to the
// hash, and are saved so that older games can still read them.
func TestSystemsBeforeKinds(t *testing.T) {
	old := `{"version":2,"name":"A","seed":3,"radius":500,"water":0.1,"relief":0.06,"metal":24,"moons":[
		{"seed":21,"radius":220,"water":0,"relief":0.08,"metal":12,"orbit":2000,"tilt":20}]}`
	s, err := Decode([]byte(old))
	if err != nil || s.Home.Kind != Earth || s.Moon[0].Kind != Barren || s.Parent(2) != 1 || s.Parent(1) != 0 {
		t.Fatalf("%+v, %v", s, err)
	}
	if h, m := s.Home.Hash(), s.Moon[0].HashMoon(); h != 0x8115c0ed9718b659 || m != 0x3bfd1294b551a9ef {
		t.Errorf("the hashes are %#x and %#x", h, m)
	}
	b, _ := s.Encode()
	if !strings.Contains(string(b), `"version": 2`) || strings.Contains(string(b), "type") {
		t.Errorf("saved as %s", b)
	}
	s.Moon[0].Kind = Lush
	if b, _ = s.Encode(); !strings.Contains(string(b), `"version": 3`) || !strings.Contains(string(b), `"type": "lush"`) {
		t.Errorf("saved as %s", b)
	}
}

// apart checks that no two bodies ever touch, at many moments of every orbit.
func apart(t *testing.T, s *System) {
	t.Helper()
	for range 40 {
		var at [MaxMoons + 2][3]float64
		var place func(n int) [3]float64
		var done [MaxMoons + 2]bool
		done[0] = true
		place = func(n int) [3]float64 {
			if !done[n] {
				p := place(s.Parent(n))
				a, i, o := rand.Float64()*2*math.Pi, s.Body(n).Tilt*math.Pi/180, s.OrbitOf(n)
				at[n], done[n] = [3]float64{p[0] + o*math.Cos(a), p[1] + o*math.Sin(a)*math.Sin(i), p[2] + o*math.Sin(a)*math.Cos(i)}, true
			}
			return at[n]
		}
		for a := 1; a <= s.Bodies(); a++ {
			for b := 0; b < a; b++ {
				p, q, r := place(a), place(b), 2.5*s.Home.Radius
				if b > 0 {
					r = s.Body(b).Radius
				}
				if d := math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2]); d < s.Body(a).Radius+r {
					t.Fatalf("%d and %d touch in %+v", a, b, s)
				}
			}
		}
	}
}

// Whatever is changed, Settle finds room for everything, and nothing touches.
func TestSettle(t *testing.T) {
	failed, moved := 0, 0
	for range 3000 {
		s := anySystem()
		apart(t, &s)
		if s.Settle(0) != s {
			t.Fatalf("a system with room for everything changes: %+v", s)
		}
		n := 1 + rand.IntN(s.Bodies())
		b := s.Body(n)
		if n > 1 && rand.IntN(2) == 0 {
			b.Radius = anyIn(MoonRadiusRange)
			if b.Kind.Gas() {
				b.Radius = GasRadiusRange.Max
			}
		}
		r := s.OrbitRangeOf(n)
		b.Orbit = anyIn(r)
		want := b.Orbit
		g := s.Settle(n)
		if g.Check() != nil {
			failed++ // nine giants around one planet don't fit
			continue
		}
		apart(t, &g)
		if g.OrbitOf(n) != want {
			moved++
		}
	}
	if failed > 300 {
		t.Errorf("%d of 3000 changes left no room", failed)
	}
	if moved > 1200 {
		t.Errorf("%d of 3000 bodies didn't stay where they were put", moved)
	}
}

// Bodies can circle each other in any order but in a ring.
func TestParents(t *testing.T) {
	s := Default().System()
	for i := range 3 {
		s.Add(s.NewMoon(uint64(i)))
	}
	if !s.SetParent(3, 2) || !s.SetParent(4, 3) || s.Parent(3) != 2 || s.Parent(4) != 3 || s.Check() != nil {
		t.Fatalf("a moon's moon's moon: %+v, %v", s, s.Check())
	}
	if s.SetParent(2, 4) || s.SetParent(2, 2) || s.SetParent(9, 1) || s.SetParent(1, 9) {
		t.Error("a planet circles itself")
	}
	if !s.SetParent(2, 0) || !s.SetParent(1, 2) || s.Parent(1) != 2 || s.Check() != nil {
		t.Errorf("the first planet as a moon: %+v, %v", s, s.Check())
	}
	before := s
	if !s.StartOn(1) || s.Parent(3) != 2 || s.Parent(1) != 2 || s.Parent(4) != 1 || s.Home.Seed != before.Moon[1].Seed || s.Home.Name != "My planet" || s.Check() != nil {
		t.Errorf("starting on the third: %+v, %v", s, s.Check())
	}
	s = before
	s.Remove(0) // what circled it circles the sun now
	if s.Moons != 2 || s.Parent(1) != 0 || s.Parent(2) != 0 || s.Parent(3) != 2 || s.Check() != nil {
		t.Errorf("without the second: %+v, %v", s, s.Check())
	}
	s.Moon[0] = s.Moon[0].Typical(Gas).FitMoon()
	if s = s.Settle(0); s.StartOn(0) || s.Check() != nil {
		t.Errorf("starting on a gas giant: %v", s.Check())
	}
	rich := Default().System() // a first planet can have more metal than any other
	rich.Home.Metal = int(MetalRange.Max)
	rich.Add(rich.NewMoon(1))
	if !rich.StartOn(0) || rich.Check() != nil {
		t.Errorf("starting on the second of a rich one: %v", rich.Check())
	}
	s.Home.Kind = Gas
	if err := s.Check(); err == nil || !strings.Contains(err.Error(), "gas giant") {
		t.Errorf("starting on a gas giant: %v", err)
	}
	for _, c := range []struct{ in, want string }{
		{`"around":"7"`, "circles nothing"}, {`"around":"2"`, "circles nothing"}, {`"around":"x"`, "nothing can circle"},
		{`"type":"cheese"`, "no type of planet"}, {`"knobs":{"cheese":1}`, "no knob"}, {`"knobs":{"rough":4}`, "rough is 4"},
	} {
		f := `{"version":3,"name":"A","seed":3,"radius":500,"water":0,"relief":0.06,"metal":24,"moons":[{` + c.in + `,"seed":1,"radius":200,"water":0,"relief":0.06,"metal":4,"orbit":2000,"tilt":0}]}`
		if _, err := Decode([]byte(f)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.in, err)
		}
	}
}

// Every type of planet, with the numbers that go with it, is one a system can have.
func TestTypical(t *testing.T) {
	for k := Kind(0); k < protocol.NumKinds; k++ {
		s := Default().System()
		s.Add(s.NewMoon(1).Typical(k).FitMoon())
		if s = s.Settle(0); s.Check() != nil || s.Moon[0].Kind != k {
			t.Errorf("%v: %v", k, s.Check())
		}
		if h := Default().Typical(k); !k.Gas() && (h.Fit() != h || h.Kind != k) {
			t.Errorf("%v doesn't fit a first planet: %+v", k, h)
		}
		if got, ok := protocol.KindOf(k.String()); !ok || got != k {
			t.Errorf("%v has no name", k)
		}
	}
}
