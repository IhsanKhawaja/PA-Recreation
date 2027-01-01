package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// chartDesigner is a designer with its map laid out, as drawSystemMap does it.
func chartDesigner(s planetspec.System) *designer {
	d := openTestDesigner("")
	d.set(s, "")
	d.tab = tabOrbit
	d.map2.area = wRect{480, 12, 800, 780}
	d.map2.frame(&d.sys, -1)
	return d
}

// mouse is a frame of the mouse over place p of the map.
func (d *designer) mouse(p place2, h chartHand) {
	at := d.map2.toScreen(p)
	h.x, h.y, h.free = at.X, at.Y, true
	if h.now == 0 { // no double click
		h.now = d.map2.at + 1
	}
	d.chartInput(h)
	d.remember()
}

// drag takes body n to p in some steps.
func (d *designer) drag(n int, p place2) {
	from := d.map2.spots(&d.sys)[n]
	d.mouse(from, chartHand{pressed: true, down: true})
	for i := 1; i <= 8; i++ {
		k := float64(i) / 8
		d.mouse(place2{from.x + (p.x-from.x)*k, from.z + (p.z-from.z)*k}, chartHand{down: true})
	}
	d.mouse(p, chartHand{})
}

// Every planet of every kind of system is inside the map, and can be clicked.
func TestChartShowsEverything(t *testing.T) {
	all := planetspec.Premade()
	for seed := range uint64(40) {
		all = append(all, planetspec.Generate(seed, 2+int(seed)%(planetspec.MaxBodies-1), int(seed)%3, 2))
	}
	for i, s := range all {
		d := chartDesigner(s)
		c := &d.map2
		for n, p := range c.spots(&d.sys) {
			if n == 0 || n > d.sys.Bodies() {
				continue
			}
			at, r := c.toScreen(p), c.dot(&d.sys, n)
			if at.X-r < c.area.X || at.X+r > c.area.X+c.area.W || at.Y-r < c.area.Y || at.Y+r > c.area.Y+c.area.H {
				t.Errorf("system %d: planet %d is outside the map", i, n)
			}
			if got := c.hit(&d.sys, at.X, at.Y); got != n {
				// One may lie in front of another where their places meet, but not for good:
				// closer up each has its own.
				c.closer(&d.sys, n)
				c.frame(&d.sys, -1)
				at = c.toScreen(c.spots(&d.sys)[n])
				if got = c.hit(&d.sys, at.X, at.Y); got != n {
					t.Errorf("system %d: a click on planet %d finds %d, also closer up", i, n, got)
				}
				c.zoom = 0
				c.frame(&d.sys, -1)
			}
		}
	}
}

// A planet goes where it is dragged, circles what it is dropped beside, and nothing ever
// collides. One drag is one change.
func TestChartDrag(t *testing.T) {
	s := planetspec.Generate(3, 6, 1, 2)
	d := chartDesigner(s)
	was := d.sys
	p := d.map2.spots(&d.sys)[1]
	d.drag(1, place2{-p.z * 1.2, p.x * 1.2}) // a quarter around, and farther out
	if err := d.sys.Check(); err != nil {
		t.Fatal(err)
	}
	if got, want := d.sys.OrbitOf(1)/was.OrbitOf(1), 1.2; math.Abs(got-want) > 0.15 || d.sys.Parent(1) != 0 {
		t.Errorf("planet 1 is %v times as far out around %d", got, d.sys.Parent(1))
	}
	turned := math.Mod(d.map2.angleOf(&d.sys, 1)-d.map2.angleOf(&was, 1)+720, 360)
	if math.Abs(turned-90) > 2 {
		t.Errorf("it went %v degrees around", turned)
	}
	if d.undo(); d.sys != was || len(d.past) != 0 {
		t.Error("a drag isn't one change")
	}

	d = chartDesigner(planetspec.Premade()[6]) // a desert with a metal moon, a water world, a gas giant
	c := &d.map2
	at := c.spots(&d.sys)
	d.drag(3, place2{at[4].x + 3000, at[4].z})
	if d.sys.Parent(3) != 4 || d.sys.Check() != nil {
		t.Errorf("dropped beside the giant, planet 3 circles %d: %v", d.sys.Parent(3), d.sys.Check())
	}
	c.frame(&d.sys, -1)
	at = c.spots(&d.sys)
	d.drag(3, place2{at[4].x * 0.1, at[4].z*0.1 - d.sys.OrbitOf(4)*0.6})
	if d.sys.Parent(3) != 0 || d.sys.Check() != nil {
		t.Errorf("taken away, planet 3 circles %d: %v", d.sys.Parent(3), d.sys.Check())
	}
	// Dropped between two that leave no room, it goes to the nearest free orbit, and they stay.
	c.frame(&d.sys, -1)
	before3 := d.sys
	at = c.spots(&d.sys)
	d.drag(3, place2{-at[1].x * 1.1, 0})
	if d.sys.OrbitOf(1) != before3.OrbitOf(1) || d.sys.OrbitOf(4) != before3.OrbitOf(4) || d.sys.Check() != nil || d.sys.OrbitOf(3) == before3.OrbitOf(3) {
		t.Errorf("others moved: %v %v %v", d.sys.OrbitOf(1), d.sys.OrbitOf(3), d.sys.OrbitOf(4))
	}
	// Dropped on its own moon, a planet stays around the sun.
	at = c.spots(&d.sys)
	if d.drag(1, at[2]); d.sys.Parent(1) != 0 || d.sys.Check() != nil {
		t.Errorf("planet 1 circles %d: %v", d.sys.Parent(1), d.sys.Check())
	}
	// A click without moving changes nothing but what is picked.
	before := d.sys
	d.drag(4, c.spots(&d.sys)[4])
	if d.sys != before || d.body != 3 {
		t.Errorf("a click on planet 4: looking at %d, changed: %v", d.body+1, d.sys != before)
	}
}

// What is in the hand is put down by a click, and let go of by the other button.
func TestChartPutsDown(t *testing.T) {
	d := chartDesigner(planetspec.Spec{Name: "One", Seed: 1, Radius: 500, Water: 0.3, Relief: 0.06, Metal: 20}.System())
	d.take(typePlanet(planetspec.Gas, 4))
	far := place2{0, -30000}
	if d.mouse(far, chartHand{panPressed: true, panDown: true}); d.map2.hand != nil || d.sys.Moons != 0 {
		t.Fatal("the right button doesn't let go of it")
	}
	d.mouse(far, chartHand{})
	d.take(typePlanet(planetspec.Gas, 4))
	d.mouse(far, chartHand{pressed: true, down: true})
	if d.map2.hand != nil || d.sys.Bodies() != 2 || d.body != 1 || d.sys.Parent(2) != 0 || d.sys.Check() != nil {
		t.Fatalf("put down: %d planets, looking at %d, %v", d.sys.Bodies(), d.body, d.sys.Check())
	}
	if a := d.sys.Moon[0].Angle; math.Abs(a-270) > 1 || math.Abs(d.sys.OrbitOf(2)-30000) > 300 {
		t.Errorf("it is at %v degrees, %v out", a, d.sys.OrbitOf(2))
	}
	d.mouse(far, chartHand{})
	// Until there is no room, wherever they go.
	for i := 0; d.sys.Moons < planetspec.MaxMoons; i++ {
		had := d.sys.Moons
		d.take(typePlanet(planetspec.Barren, uint64(i)))
		d.mouse(place2{float64(4000 * i), 9000}, chartHand{pressed: true, down: true})
		d.mouse(place2{}, chartHand{})
		if d.sys.Moons != had+1 || d.sys.Check() != nil {
			t.Fatalf("planet %d: %v", i, d.sys.Check())
		}
	}
	d.take(typePlanet(planetspec.Barren, 1))
	if s, n := d.putDown(place2{}); n != 0 || s != d.sys {
		t.Error("an eleventh planet fits")
	}
}

// The wheel keeps what is under the mouse, and a double click looks closer and back.
func TestChartZoom(t *testing.T) {
	d := chartDesigner(planetspec.Premade()[6])
	c := &d.map2
	p := c.spots(&d.sys)[3]
	at := c.toScreen(p)
	d.chartInput(chartHand{x: at.X, y: at.Y, free: true, wheel: 1})
	c.frame(&d.sys, -1)
	if now := c.toScreen(p); math.Abs(float64(now.X-at.X))+math.Abs(float64(now.Y-at.Y)) > 1.5 {
		t.Errorf("the planet under the mouse went from %v to %v", at, now)
	}
	twice := func(now float64) {
		for i := range 2 {
			p := c.spots(&d.sys)[1]
			d.mouse(p, chartHand{pressed: true, down: true, now: now + 0.1*float64(i)})
			d.mouse(p, chartHand{now: now + 0.1*float64(i) + 0.05})
		}
		c.frame(&d.sys, -1)
	}
	if twice(1); c.zoom < 2 {
		t.Errorf("a double click looks %v times closer", c.zoom)
	}
	if twice(5); c.zoom != 1 {
		t.Errorf("the next one leaves it at %v", c.zoom)
	}
	c.zoom = 5
	for i := range 2 { // beside everything
		d.mouse(place2{1500, 1500}, chartHand{pressed: true, down: true, now: 9 + 0.1*float64(i)})
		d.mouse(place2{1500, 1500}, chartHand{now: 9.05 + 0.1*float64(i)})
	}
	if c.zoom != 1 {
		t.Errorf("a double click on nothing leaves it at %v", c.zoom)
	}
}
