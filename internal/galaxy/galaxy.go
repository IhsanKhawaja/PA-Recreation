// Package galaxy is the war for one player: a run across a galaxy of its own, after
// Galactic War in Planetary Annihilation: Titans. One moves from star to star. A free
// one brings technology, one that is held brings a battle first, and there are few
// places to keep technology in. Three sides hold the galaxy. Each has a leader
// somewhere: with the leader falls everything else that side holds, and with the
// third the war is won. One lost battle ends it, unless the player chose otherwise.
//
// This is plain data and the file it is kept in. internal/warmatch makes the
// battles, internal/client shows all of it. The seven matches in internal/war are a
// war of their own.
package galaxy

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// Side is who holds a star. Each is a name and a color: all of them have the same
// units. What sets them apart is how their commanders like to play.
type Side struct {
	Name    string
	Color   int      // the player color it has: an index into the client's sets
	Leaders []string // one of them leads it in a war
	Styles  []uint8  // ai.Styles of its commanders
}

// How the computer plays (ai.Style; the same numbers).
const (
	balanced uint8 = iota
	rusher
	builder
	flyer
	turtle
	artillery
	swarm
	orbiter
	striker
	creeper
	expander
)

// Sides are all four. The player's own holds nothing when a war begins.
var Sides = []Side{
	{Name: "Tide", Color: 1, Leaders: []string{"Admiral Sorrel", "Captain Brine", "Marshal Skye"}, Styles: []uint8{flyer, striker, expander}},
	{Name: "Ember", Color: 2, Leaders: []string{"General Cinder", "Marshal Flint", "Captain Ash"}, Styles: []uint8{rusher, swarm, balanced}},
	{Name: "Grove", Color: 3, Leaders: []string{"Warden Thorne", "General Moss", "Marshal Briar"}, Styles: []uint8{builder, turtle, balanced}},
	{Name: "Dusk", Color: 5, Leaders: []string{"Regent Vesper", "Warden Umbra", "Admiral Night"}, Styles: []uint8{artillery, creeper, orbiter}},
}

// Nobody holds it.
const Nobody int8 = -1

// Size is how large a galaxy is.
type Size struct {
	Name  string
	Stars int
}

// Sizes are the choices, with Titans' numbers.
var Sizes = []Size{{"Small", 18}, {"Medium", 24}, {"Large", 36}, {"Epic", 54}, {"Uber", 78}}

// Level is how strong everybody else is.
type Level struct {
	Name   string
	AI     uint8   // how well they play: an ai.Level
	Income float64 // what they make, times the usual, next to where the player starts
	Ramp   float64 // more with each star further
	More   float64 // the chance of another commander, from star to star
	Quiet  float64 // minutes before they attack
	Free   int     // how many stars around the start nobody holds
	Worlds int     // the chance of more than one planet, in percent
}

// Levels are the choices. Income, Ramp and the order of the others are Titans'.
var Levels = []Level{
	{Name: "Easy", AI: 1, Income: 0.4, Ramp: 0.005, Quiet: 6, Free: 2},
	{Name: "Normal", AI: 2, Income: 0.5, Ramp: 0.01, More: 0.1, Quiet: 3, Free: 1, Worlds: 20},
	{Name: "Hard", AI: 3, Income: 0.5, Ramp: 0.01, More: 0.1, Free: 1, Worlds: 50},
	{Name: "Relentless", AI: 4, Income: 0.7, Ramp: 0.01, More: 0.3, Free: 1, Worlds: 50},
	{Name: "Absurd", AI: 0, Income: 0.8, Ramp: 0.02, More: 0.6, Free: 1, Worlds: 50},
}

// Usual is the level a player begins with.
const Usual = 1

// World is a solar system that is kept in planetspec's own format.
type World struct{ planetspec.System }

func (w World) MarshalJSON() ([]byte, error) { return w.Encode() }

func (w *World) UnmarshalJSON(b []byte) (err error) {
	w.System, err = planetspec.Decode(b)
	return err
}

// Foe is a commander of another side.
type Foe struct {
	Side   int8    `json:"side"`
	Name   string  `json:"name,omitempty"` // a leader's
	Income float64 `json:"income"`
	Style  uint8   `json:"style"`
	Quiet  float64 `json:"quiet,omitempty"`
}

// Star is one place on the map.
type Star struct {
	Name  string  `json:"name"`
	X     float64 `json:"x"` // 0 to 1 from left to right
	Y     float64 `json:"y"` // 0 to Tall from top to bottom
	Links []int   `json:"links"`
	Far   int     `json:"far"`  // how many steps it is from the start
	Side  int8    `json:"side"` // who holds it
	Boss  bool    `json:"boss,omitempty"`
	Seen  bool    `json:"seen,omitempty"` // the player has been there, and it is free
	Foes  []Foe   `json:"foes,omitempty"`
	World World   `json:"world"`
}

// Tall is how tall the map is, when it is 1 wide.
const Tall = 0.52

var _ json.Marshaler = World{}

// room is how many players a world has ground for besides those who hold it: the
// player and the allies that technology can bring.
const room = 3

// mostFoes is how many commanders can hold one star.
const mostFoes = 4

// chart makes the stars of a war.
func chart(seed uint64, size, level int, side int8) []Star {
	g := rand.New(rand.NewPCG(seed, 0x67616C617879)) // "galaxy"
	n, l := Sizes[size].Stars, Levels[level]
	stars := scatter(g, n)
	link(g, stars)
	// The player starts at the rim, on the left: the war goes from there to the right.
	start := 0
	for i := range stars {
		if edge(stars[i]) > edge(stars[start]) {
			start = i
		}
	}
	stars[0], stars[start] = stars[start], stars[0]
	relink(stars, 0, start)
	for i, d := range steps(stars, 0) {
		stars[i].Far = d
	}
	bosses, near := leaders(g, stars)
	var sides []int8
	for i := range Sides {
		if int8(i) != side {
			sides = append(sides, int8(i))
		}
	}
	g.Shuffle(len(sides), func(i, j int) { sides[i], sides[j] = sides[j], sides[i] })
	used := map[string]bool{}
	for i := range stars {
		s := &stars[i]
		s.Side, s.Boss = Nobody, slices.Contains(bosses, i)
		free := s.Far <= l.Free || g.IntN(100) < 10
		if s.Boss || i > 0 && !free {
			hold := 0
			for k := range bosses {
				if near[k][i] < near[hold][i] {
					hold = k
				}
			}
			s.Side = sides[hold]
		}
		if s.Side != Nobody {
			s.Foes = foes(g, l, s)
		}
		s.World = world(g, l, s)
		name := s.World.Home.Name
		for used[name] {
			name = planetspec.Generate(g.Uint64(), 1, 0, 2).Home.Name
		}
		used[name], s.Name = true, name
		s.World.Home.Name = name
	}
	stars[0].Seen = true
	return stars
}

// leaders chooses the stars of the three leaders, and says how far every star is from
// each: far from the start and from each other, and none with much less around it than
// the others.
func leaders(g *rand.Rand, stars []Star) (at []int, near [][]int) {
	var far []int // the farther half
	for i := range stars {
		far = append(far, i)
	}
	slices.SortStableFunc(far, func(i, j int) int { return stars[j].Far - stars[i].Far })
	far = far[:max(len(far)*3/5, 6)]
	const n = 3
	most := math.Inf(-1)
	for range 400 {
		g.Shuffle(len(far), func(i, j int) { far[i], far[j] = far[j], far[i] })
		var d [n][]int
		least, apart := len(stars), len(stars)
		for k := range d {
			d[k] = steps(stars, far[k])
			least = min(least, stars[far[k]].Far)
			for o := range k {
				apart = min(apart, d[o][far[k]])
			}
		}
		var around [n]int
		for i := range stars {
			hold := 0
			for k := range d {
				if d[k][i] < d[hold][i] {
					hold = k
				}
			}
			around[hold]++
		}
		room := float64(min(around[0], around[1], around[2])) / float64(len(stars)) // a third is the best
		if v := float64(min(least, 2*apart)) + 1.2*float64(apart) + 12*room; v > most {
			most, at, near = v, slices.Clone(far[:n]), slices.Clone(d[:])
		}
	}
	return at, near
}

// edge is how far s is out at the left of the map.
func edge(s Star) float64 { return -s.X + 0.25*math.Abs(s.Y/Tall-0.5) }

// scatter puts n stars on the map, in an oval, none close to another.
func scatter(g *rand.Rand, n int) []Star {
	stars := make([]Star, 0, n)
	for len(stars) < n {
		var best Star
		most := -1.0
		for range 24 { // the one of a few that is farthest from all
			a, r := g.Float64()*2*math.Pi, math.Sqrt(g.Float64())
			s := Star{X: 0.5 + 0.47*r*math.Cos(a), Y: Tall * (0.5 + 0.46*r*math.Sin(a))}
			least := math.Inf(1)
			for _, o := range stars {
				least = min(least, math.Hypot(s.X-o.X, s.Y-o.Y))
			}
			if least > most {
				best, most = s, least
			}
		}
		best.X, best.Y = math.Round(best.X*1e4)/1e4, math.Round(best.Y*1e4)/1e4
		stars = append(stars, best)
	}
	return stars
}

// link joins stars that are next to each other: where no third one is closer to both,
// which leaves none out and crosses no lines, and a few more, so that there is a
// choice of ways.
func link(g *rand.Rand, stars []Star) {
	d := func(i, j int) float64 { return math.Hypot(stars[i].X-stars[j].X, stars[i].Y-stars[j].Y) }
	for i := range stars {
		for j := i + 1; j < len(stars); j++ {
			near, between := true, true
			for k := range stars {
				if k == i || k == j {
					continue
				}
				near = near && max(d(i, k), d(j, k)) >= d(i, j)
				between = between && d(i, k)*d(i, k)+d(j, k)*d(j, k) >= d(i, j)*d(i, j)
			}
			if near || between && g.IntN(100) < 40 {
				stars[i].Links, stars[j].Links = append(stars[i].Links, j), append(stars[j].Links, i)
			}
		}
	}
	for i := range stars {
		slices.Sort(stars[i].Links)
	}
}

// relink is for after stars a and b have changed places.
func relink(stars []Star, a, b int) {
	for i := range stars {
		for k, j := range stars[i].Links {
			if j == a {
				stars[i].Links[k] = b
			} else if j == b {
				stars[i].Links[k] = a
			}
		}
		slices.Sort(stars[i].Links)
	}
}

// steps is how many links every star is from star at.
func steps(stars []Star, at int) []int {
	out := make([]int, len(stars))
	for i := range out {
		out[i] = -1
	}
	out[at] = 0
	for todo := []int{at}; len(todo) > 0; todo = todo[1:] {
		for _, j := range stars[todo[0]].Links {
			if out[j] < 0 {
				out[j] = out[todo[0]] + 1
				todo = append(todo, j)
			}
		}
	}
	return out
}

// foes are the commanders that hold s.
func foes(g *rand.Rand, l Level, s *Star) []Foe {
	side := Sides[s.Side]
	n := 1
	for s.Far > 2 && n < mostFoes-1 && g.Float64() < l.More {
		n++
	}
	income := l.Income + l.Ramp*float64(s.Far)
	if s.Boss {
		income *= 1.15
		if l.More > 0 {
			n++
		}
	}
	var out []Foe
	for i := range n {
		f := Foe{Side: s.Side, Income: math.Round(income*1000) / 1000, Style: side.Styles[g.IntN(len(side.Styles))], Quiet: l.Quiet}
		if s.Boss && i == 0 {
			f.Name = side.Leaders[g.IntN(len(side.Leaders))]
		} else if i > 0 {
			f.Income = math.Round(income*700) / 1000 // several together make more than one, but not that much
		}
		out = append(out, f)
	}
	return out
}

// world is the solar system of s.
func world(g *rand.Rand, l Level, s *Star) World {
	planets, size := 1, 0
	if g.IntN(100) < l.Worlds {
		planets = 2 + g.IntN(min(max(s.Far, 1), 3))
	}
	if s.Far > 3 {
		size = g.IntN(2)
	}
	if s.Boss {
		size, planets = 1, max(planets, pick(l.Worlds > 0, 2, 1))
	}
	sys := planetspec.Generate(g.Uint64(), planets, size, len(s.Foes)+room)
	if n := asteroids(&sys, s); n > 0 {
		sys.AddBelt(n, sys.Home.Seed)
	}
	return World{sys}
}

// asteroids is how many come in the belt of s: from the third step on, every third system that
// has several planets has one.
func asteroids(sys *planetspec.System, s *Star) int {
	switch {
	case s.Far < 3 || sys.Bodies() < 2 || sys.Home.Seed%3 != 0:
		return 0
	case s.Boss:
		return 5
	}
	return 3
}

func pick(yes bool, a, b int) int {
	if yes {
		return a
	}
	return b
}
