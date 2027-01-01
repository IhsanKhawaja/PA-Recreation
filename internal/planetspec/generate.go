package planetspec

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
)

// Solar systems made up by the game, for a match on "so many planets": from the
// setup screen, -planets and simbench. The numbers are drawn in whole steps, and the
// few that are worked out are rounded, so that every computer gets the same ones.

// MaxBodies is the most planets and moons a system can have.
const MaxBodies = 1 + MaxMoons

// mostPlayers is how many players Generate can make room for on the first planet.
const mostPlayers = 32

// firstRadius is how large the planet everybody starts on is, by the size that is
// asked for, and at least for so many players. None has a radius at which the
// ground gets metal in clusters of six: a spec's metal is counted in spots, and what
// a player needs is clusters (clusterSpots).
var (
	firstRadius = [3]int{480, 600, 750}
)

// roomFor is the radius that gives so many players room: 50 more for each up to eight, and
// from there on 18, which keeps what each of them has at about 400,000 square units of land.
func roomFor(players int) int {
	switch {
	case players <= 2:
		return 0
	case players <= 8:
		return 300 + 50*players
	}
	r := 700 + 18*(players-8)
	if r > 780 { // none between: there the ground would have clusters of six (clusterSpots)
		r = max(r, 810)
	}
	return (r + 5) / 10 * 10
}

// Generate is a new solar system for a match: planets bodies in all, 1 to MaxBodies,
// around one sun. size is how large the planet everybody starts on is (0 small, 1
// medium, 2 large); more players get more ground and metal. The same numbers give the
// same system on every computer.
//
// The second body is always a moon of the first planet, so that the first step to
// another one is a short one. The others are planets of their own, some with moons, and
// with four bodies or more there can be a gas giant.
func Generate(seed uint64, planets, size, players int) System {
	planets, size, players = min(max(planets, 1), MaxBodies), min(max(size, 0), 2), min(max(players, 1), mostPlayers)
	g := maker{rand.New(rand.NewPCG(seed, 0x706C616E65747321))} // "planets!"
	s := g.first(size, players).System()
	parents := g.family(planets)
	for n := 2; n <= planets; n++ {
		s.Add(Moon{})
		s.Body(n).Around = around(n, parents[n].around)
	}
	s.Home.Around = around(1, parents[1].around)
	order := g.order(parents[:planets+1])
	for i, n := range order { // each kind of planet where it belongs: fire near the sun, ice far from it
		zone := 1
		if i < parents[0].inside {
			zone = 0
		} else if i > parents[0].inside {
			zone = 2
		}
		if n > 1 {
			g.planet(s.Body(n), parents[n], zone)
		}
		for m := 2; m <= planets; m++ {
			if parents[m].around == n {
				g.planet(s.Body(m), parents[m], zone)
			}
		}
	}
	g.lay(&s, order)
	return s.nearFirst().Movable().withBelt(seed)
}

// maker draws what a system is made of.
type maker struct{ *rand.Rand }

func (g maker) between(lo, hi int) int { return lo + g.IntN(hi-lo+1) }

// steps is a number between lo and hi hundredths, in steps of five.
func (g maker) steps(lo, hi int) float64 { return float64(g.between(lo/5, hi/5)*5) / 100 }

func (g maker) chance(percent int) bool { return g.IntN(100) < percent }

// pick is one of kinds, those that are in it twice twice as often.
func (g maker) pick(kinds ...Kind) Kind { return kinds[g.IntN(len(kinds))] }

// manyBodies is how many bodies fit into a system as far across as Titans' usually are.
const manyBodies = 10

// clusterSpots is how many metal spots a cluster has on a planet of this radius
// (planet.ClusterSizeFor at the usual cells per radius).
func clusterSpots(radius int) int {
	if radius > 610 {
		return 4
	}
	return 3
}

// first is the planet everybody starts on.
func (g maker) first(size, players int) Spec {
	r := max(firstRadius[size]+10*g.between(-2, 2), roomFor(players))
	s := Spec{Name: g.name(), Seed: g.Uint64N(1_000_000), Radius: float64(r)}
	s = s.Typical(g.pick(Earth, Earth, Earth, Lush, Lush, Lush, Desert, Desert, Ice, Volcano, Volcano, Barren))
	// Armies have to reach each other: less water than such a planet can have, and
	// not too many small continents.
	switch s.Kind {
	case Earth, Lush, Ice:
		s.Water = g.steps(10, 25)
	case Volcano:
		s.Water = g.steps(10, 20)
	}
	g.vary(&s)
	clusters := max(3*players, 8+2*size) + g.between(0, 2)
	s.Metal = clusters * clusterSpots(r)
	return s
}

// vary makes s differ from others of its kind.
func (g maker) vary(s *Spec) {
	k := &s.Knobs
	add := func(v *float64, lo, hi int) {
		*v = KnobRange.Clamp((math.Round(float64(*v*100)) + float64(5*g.between(lo/5, hi/5))) / 100)
	}
	switch s.Kind {
	case Gas:
		k.Heat = [3]float64{-0.8, 0, 0.3}[g.IntN(3)]
		return
	case Metal: // decks and trenches: nothing of a landscape
		return
	case Barren:
		k.Craters = g.steps(20, 80)
	default:
		add(&k.Heat, -20, 20)
		add(&k.Wet, -20, 20)
		add(&k.Trees, -20, 20)
	}
	add(&k.Rough, -20, 20)
	add(&k.Scale, -20, 20)
	add(&k.Plateaus, -20, 20)
	add(&k.Ravines, -20, 20)
	s.Relief = (math.Round(float64(s.Relief*100)) + float64(g.between(-1, 1))) / 100
}

// place is what the family has a body for.
type place struct {
	around int  // the body it circles, 0 the sun
	gas    bool // a gas giant
	inside int  // of the sun: how many of its planets are closer to it than the first
}

// family decides what circles what, for n bodies. In the result, 0 is the sun.
func (g maker) family(n int) [MaxBodies + 1]place {
	var f [MaxBodies + 1]place
	if n > 1 {
		f[2].around = 1
	}
	var moons [MaxBodies + 1]int
	moons[1] = 1
	giants := 0
	if n >= 4 && g.chance(55) {
		giants++
	}
	if n >= 8 && g.chance(35) {
		giants++
	}
	suns := []int{1} // what circles the sun
	for b := 3; b <= n; b++ {
		if giants > 0 {
			giants--
			f[b].gas = true
			suns = append(suns, b)
			continue
		}
		// A moon of something that has room for one, or a planet: about as many of each.
		var room []int
		for _, p := range suns {
			most := 1
			if p == 1 || f[p].gas {
				most = 2 + b/8
			}
			if b > manyBodies { // the last ones are moons rather than planets
				if most++; p == 1 {
					most = 4 // it can be large, and then a fifth would be too far out
				}
			}
			if moons[p] < most {
				room = append(room, p)
			}
		}
		if len(room) > 0 && (len(suns) >= 6 || b > manyBodies && len(suns) >= 5 || g.chance(45)) {
			p := room[g.IntN(len(room))]
			f[b].around = p
			moons[p]++
		} else {
			suns = append(suns, b)
		}
	}
	if len(suns) > 1 {
		f[0].inside = g.IntN(min(len(suns), 3))
	}
	return f
}

// order lists the planets of the sun from the inside out. Gas giants are the
// outer ones.
func (g maker) order(f []place) []int {
	var near, giants []int
	for b := 2; b < len(f); b++ {
		if f[b].around == 0 && !f[b].gas {
			near = append(near, b)
		} else if f[b].gas {
			giants = append(giants, b)
		}
	}
	f[0].inside = min(f[0].inside, len(near))
	out := append(append(append([]int{}, near[:f[0].inside]...), 1), near[f[0].inside:]...)
	for _, b := range giants { // behind the first planet, with room for an ice world farther out
		at := f[0].inside + 1 + g.IntN(len(out)-f[0].inside)
		out = append(out[:at], append([]int{b}, out[at:]...)...)
	}
	return out
}

// planet fills in b, a body that isn't the first: zone 0 is closer to the sun than
// that one, 1 with it, 2 farther out.
func (g maker) planet(b *Spec, p place, zone int) {
	b.Seed = g.Uint64N(1_000_000)
	moon := p.around != 0
	kind := Gas
	switch {
	case p.gas:
	case moon && zone == 0:
		kind = g.pick(Barren, Barren, Metal, Volcano)
	case moon && zone == 1:
		kind = g.pick(Barren, Barren, Barren, Metal, Ice, Desert)
	case moon:
		kind = g.pick(Barren, Barren, Metal, Ice, Ice, Volcano, Lush)
	case zone == 0:
		kind = g.pick(Volcano, Volcano, Desert, Desert, Metal, Barren)
	default:
		kind = g.pick(Ice, Ice, Ocean, Ocean, Earth, Lush, Desert, Metal)
	}
	*b = Spec{Seed: b.Seed, Around: b.Around}.Typical(kind)
	switch {
	case kind.Gas():
		b.Radius = float64(10 * g.between(75, 95))
	case moon:
		b.Radius = float64(10 * g.between(18, 28))
	default:
		b.Radius = float64(10 * g.between(30, 48))
	}
	if kind == Ocean { // with land to build on
		b.Water = g.steps(40, 55)
	}
	g.vary(b)
	if !kind.Gas() { // metal goes with the ground there is
		b.Metal = int(b.Radius/50+0.5)*2 + 2*g.between(0, 2)
		if kind == Metal {
			b.Metal += b.Metal / 2
		}
	}
	if moon {
		b.Tilt = float64(5 * g.between(-4, 4))
	} else {
		b.Tilt = float64(g.between(-5, 5))
	}
}

// What the orbits are rounded to, and the room that everything on them gets. A moon hangs
// about as far off as the usual one, and the next ones follow in even steps. The planets keep
// clear of the sun's glare, on orbits about as far apart from each other, as far out as
// Titans' system designer lets them be (13,400 to 37,500).
const (
	moonStep = 50
	sunStep  = 250

	firstMoon = 340 // hundredths of its planet's radius to the first moon's orbit
	nextMoon  = 145 // and from each to the next
	moonRoom  = 300 // between the skies of two moons, or a moon's and its planet's, at least

	sunFirst = 10000 // the innermost planet's orbit
	sunLeast = 7000  // the same in a full system, while that makes enough room
	sunLast  = 37500 // the outermost one's, about
	sunFar   = 52000 // the same with more than manyBodies
	sunNext  = 4500  // from one orbit to the next, at least while there is room for it
	sunRoom  = 1000  // between what circles one planet and what circles the next
	sunEven  = 80    // percent of the widest step that the others have at least
	sunWiden = 5     // percent by which each step is wider than the one before
)

// lay puts everything on its orbit, from the inside out. order is the planets around the sun.
func (g maker) lay(s *System, order []int) {
	up := func(v float64, step int) int { // to the next whole step
		n := int(v) / step
		if float64(n*step) < v {
			n++
		}
		return n * step
	}
	for _, p := range order {
		r, out := int(s.Body(p).Radius), s.Body(p).shell()
		for n, k := 2, 0; n <= s.Bodies(); n++ {
			if s.Parent(n) != p {
				continue
			}
			own := s.Body(n).shell()
			at := float64(r*(firstMoon+k*nextMoon+g.between(-10, 10))) / 100
			s.Body(n).Orbit = float64(up(max(OrbitRange.Min, at, out+own+moonRoom), moonStep))
			out = s.Body(n).Orbit + own
			k++
		}
	}
	first := up(max(SunOrbitRange.Min, float64(sunGlow*s.Home.Radius)+s.reach(order[0])), sunStep) // the closest it can be
	need, step, most := make([]int, len(order)), make([]int, len(order)), sunNext
	for i := 1; i < len(order); i++ {
		need[i] = up(s.reach(order[i-1])+s.reach(order[i])+sunRoom, sunStep)
		most = max(most, need[i]*sunEven/100)
	}
	at := max(first, sunFirst+sunStep*g.between(-4, 4))
	spare, sum := 0, at // spare is how much of the steps can go
	for i := 1; i < len(order); i++ {
		step[i] = max(need[i], most*(100+sunWiden*(i-1)+g.between(-3, 3))/100)
		spare += step[i] - need[i]
		sum += step[i]
	}
	last := sunLast
	if s.Bodies() > manyBodies {
		last = sunFar
	}
	over := sum - last // of a full system: closer to the sun, and closer together
	in := func(least int) {
		n := max(0, min(over, at-max(first, least)))
		at, over = at-n, over-n
	}
	if in(sunLeast); over > 0 && spare > 0 {
		k := min(over, spare)
		for i := 1; i < len(order); i++ {
			step[i] -= (step[i] - need[i]) * k / spare
		}
		over -= k
	}
	in(first)
	for i, p := range order {
		at += step[i]
		s.Body(p).Orbit = float64(up(float64(at), sunStep))
		at = int(s.Body(p).Orbit)
	}
}

// sunGlow is how far from the sun's middle the innermost planet keeps at least, in radii
// of the first planet: twice the sun's own radius.
const sunGlow = 5.0

// nearFirst numbers the bodies by how far they are from the first planet: its moons,
// then the other planets, each followed by its own moons. The computer players
// settle them in this order.
func (s System) nearFirst() System {
	home := s.OrbitOf(1)
	var planets []int
	for n := 2; n <= s.Bodies(); n++ {
		if s.Parent(n) == 0 {
			planets = append(planets, n)
		}
	}
	slices.SortStableFunc(planets, func(a, b int) int {
		return cmp.Compare(math.Abs(s.OrbitOf(a)-home), math.Abs(s.OrbitOf(b)-home))
	})
	out := System{Home: s.Home}
	for _, p := range append([]int{1}, planets...) {
		if p > 1 {
			out.Add(*s.Body(p))
		}
		now := out.Bodies()
		for n := 2; n <= s.Bodies(); n++ {
			if s.Parent(n) == p {
				m := *s.Body(n)
				out.Add(m)
				out.Body(out.Bodies()).Around = around(out.Bodies(), now)
			}
		}
	}
	return out
}

// Parts of names. Any of each, one after the other, can be said.
var (
	nameStart = []string{"Ar", "Bel", "Cal", "Dor", "El", "Fen", "Gal", "Hel", "Ith", "Jor", "Kar", "Lun", "Mar", "Nor", "Or", "Pell", "Quor", "Ros", "Sel", "Tal", "Ul", "Vel", "Wyn", "Xan", "Yor", "Zeph"}
	nameMid   = []string{"a", "e", "i", "o", "a", "e", "ia", "an", "en", "ar", "or"}
	nameEnd   = []string{"dia", "don", "ris", "thea", "lia", "vos", "mir", "tara", "ria", "dor", "mos", "len", "ka", "veth", "ra", "zar"}
	nameLast  = []string{" Prime", " Reach", " Major", " Minor"}
)

func (g maker) name() string {
	of := func(l []string) string { return l[g.IntN(len(l))] }
	name := of(nameStart) + of(nameMid) + of(nameEnd)
	if g.chance(20) {
		name += of(nameLast)
	}
	return name
}
