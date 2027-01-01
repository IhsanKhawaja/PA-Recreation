package client

import (
	"math"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// The belt is added, changed, taken away and brought back with its buttons and sliders, and
// each of that is one change.
func TestDesignerBelt(t *testing.T) {
	d := openTestDesigner(t.TempDir())
	d.addAnywhere(typePlanet(planetspec.Ice, 3))
	d.remember()
	d.sys.Home.Name = "Belted"
	d.update(wInput{})
	d.update(clickAt(d.save.R))
	d.layout(1280, 800)
	none := d.sys
	d.update(clickAt(d.beltB.R))
	d.layout(1280, 800)
	if !d.sys.Belt.Is() || !d.onBelt() || d.sys.Check() != nil || !d.unsaved() {
		t.Fatalf("added %+v, on it: %v, %v", d.sys.Belt, d.onBelt(), d.sys.Check())
	}
	if s, bad := d.status(); bad || s != making && s != "The last one comes after 25:00" {
		t.Errorf("status %q", s)
	}
	if got := beltAbout(d.sys.Belt); got != "The last one comes after 25:00" {
		t.Errorf("about %q", got)
	}
	added := d.sys
	if d.undo(); d.sys != none || d.onBelt() {
		t.Error("undo leaves the belt")
	}
	if d.redo(); d.sys != added {
		t.Error("redo brings back another belt")
	}
	d.update(clickAt(d.beltB.R)) // it is there: nothing is added, it is only picked
	d.layout(1280, 800)
	if d.sys != added || !d.onBelt() {
		t.Fatal("the button changes the belt that is there")
	}
	for i := slBeltCount; i <= slBeltOrbit; i++ {
		s := &designSliders[i]
		if !d.shown(dsSliders + i) {
			t.Fatalf("no slider for %s", s.label)
		}
		before, r := d.sys, d.slider[i].R
		for _, end := range []struct{ x, to float64 }{{float64(r.X + r.W - 0.01), s.r.Max}, {float64(r.X), s.r.Min}} {
			d.update(wInput{MouseX: float32(end.x), MouseY: r.Y + 5, Down: true, Pressed: true})
			d.update(wInput{})
			if got := s.get(d); got != end.to && i != slBeltOrbit {
				t.Errorf("%s at an end is %v, want %v", s.label, got, end.to)
			}
			if err := d.sys.Check(); err != nil {
				t.Errorf("%s at %v: %v", s.label, end.to, err)
			}
			if d.sys != before {
				d.undo()
			}
			if d.sys != before || !d.onBelt() {
				t.Errorf("%s: undo leads to %+v", s.label, d.sys.Belt)
			}
			d.layout(1280, 800)
		}
		d.focus.Cur = dsSliders + i
		was := s.get(d)
		dir, key := 1.0, wkRight
		if was+s.step > s.r.Max {
			dir, key = -1, wkLeft
		}
		d.update(keys(key))
		if got := s.get(d); got != was+dir*s.step {
			t.Errorf("%s: a step from %v gives %v", s.label, was, got)
		}
		d.undo()
	}
	typed := func(i int, text string) float64 {
		d.layout(1280, 800)
		d.update(clickAt(d.value[i]))
		d.typing(putText(text))
		d.update(keys(wkEnter))
		return designSliders[i].get(d)
	}
	for text, want := range map[string]float64{"10": 600, "2:30": 150, ":45": 45, "1:5": 65, "0.5": 30, "999": 3600} {
		if got := typed(slBeltFirst, text); got != want {
			t.Errorf("typing %q gives %v seconds, want %v", text, got, want)
		}
	}
	if got := typed(slBeltCount, "1:30"); got != 6 {
		t.Errorf("typing a time gives %v asteroids", got)
	}
	d.focus.Cur = -1
	d.update(clickAt(d.save.R))
	if got, err := planetspec.Load(d.path); err != nil || got != d.sys || d.unsaved() {
		t.Errorf("saved %+v, %v", got.Belt, err)
	}
	code, err := d.sys.Code()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := planetspec.FromCode(code); err != nil || got != d.sys {
		t.Errorf("its code is for %+v, %v", got.Belt, err)
	}
	d.update(clickAt(d.remove.R))
	d.layout(1280, 800)
	if d.sys.Belt.Is() || d.onBelt() || d.sys.Bodies() != 2 || !d.unsaved() {
		t.Errorf("after Remove: %+v", d.sys)
	}
	d.update(clickAt(d.beltB.R))
	d.layout(1280, 800)
	d.update(clickAt(d.bodies[1].R))
	d.layout(1280, 800)
	if d.onBelt() || d.body != 1 || !d.shown(dsCalled) || !d.sys.Belt.Is() {
		t.Error("a planet's button doesn't lead back to it")
	}
	d.sys.Home.Name = "Keeps it"
	if d.madeUp(); d.sys.Check() != nil || d.onBelt() {
		t.Errorf("another system: %v", d.sys.Check())
	}
}

// The keys take the belt past a planet that is in its way.
func TestBeltStepsPastPlanets(t *testing.T) {
	d := openTestDesigner("")
	d.pickBelt()
	d.sys = d.sys.BeltAt(5000)
	from := d.sys.Belt.Orbit
	if from > 12000 {
		t.Fatalf("no room inside the planet's orbit: %v", from)
	}
	d.layout(1280, 800)
	d.focus.Cur = dsSliders + slBeltOrbit
	for range 80 {
		was := d.sys.Belt.Orbit
		if d.update(keys(wkRight)); d.sys.Belt.Orbit <= was || d.sys.Check() != nil {
			t.Fatalf("stuck at %v: %v", was, d.sys.Check())
		}
	}
	for range 200 {
		d.update(keys(wkLeft))
	}
	if d.sys.Belt.Orbit != from {
		t.Errorf("back at %v, want %v", d.sys.Belt.Orbit, from)
	}
}

// Engines belong to one body, and none to a gas giant. They don't make it another planet
// to draw.
func TestDesignerEngines(t *testing.T) {
	d := openTestDesigner("")
	d.addAnywhere(typePlanet(planetspec.Barren, 5))
	d.addAnywhere(typePlanet(planetspec.Gas, 6))
	d.remember()
	d.update(clickAt(d.tabs[tabOrbit].R))
	d.layout(1280, 800)
	if d.shown(dsSliders + slEngines) {
		t.Error("a gas giant has engines")
	}
	d.update(clickAt(d.bodies[1].R))
	d.layout(1280, 800)
	s, was := &designSliders[slEngines], d.sys
	if !d.shown(dsSliders+slEngines) || s.show(s.get(d)) != "Can't be moved" {
		t.Fatalf("a moon without: %q", s.show(s.get(d)))
	}
	r := d.slider[slEngines].R
	d.update(wInput{MouseX: r.X + r.W - 0.01, MouseY: r.Y + 5, Down: true, Pressed: true})
	d.update(wInput{})
	if d.sys.Moon[0].Engines != 25 || d.sys.Home.Engines != 0 || s.show(25) != "25" || d.sys.Check() != nil {
		t.Errorf("at the end: %+v, %v", d.sys.Moon[0], d.sys.Check())
	}
	if nowhere(d.sys.Moon[0]) != nowhere(was.Moon[0]) {
		t.Error("the planet is made again")
	}
	if d.undo(); d.sys != was {
		t.Error("undo leaves the engines")
	}
}

// The belt can be picked on the map and dragged, one drag is one change, it stays clear of
// the planets, and they of it.
func TestChartBelt(t *testing.T) {
	d := chartDesigner(beltDemo())
	c, was := &d.map2, d.sys
	out := func(r, deg float64) place2 {
		sin, cos := math.Sincos(deg * math.Pi / 180)
		return place2{r * cos, r * sin}
	}
	clear := func() float64 { // where no planet is, as seen from the sun
		at := c.spots(&d.sys)
		best, most := 0.0, 0.0
		for deg := 0.0; deg < 360; deg += 5 {
			near := math.Inf(1)
			for n := 1; n <= d.sys.Bodies(); n++ {
				near = math.Min(near, at[n].to(out(d.sys.Belt.Orbit, deg)))
			}
			if near > most {
				best, most = deg, near
			}
		}
		return best
	}()
	move := func(from, to float64) {
		p := out(from, clear)
		d.mouse(p, chartHand{pressed: true, down: true})
		for i := 1; i <= 8; i++ {
			d.mouse(out(from+(to-from)*float64(i)/8, clear), chartHand{down: true})
			if err := d.sys.Check(); err != nil {
				t.Fatalf("on the way from %v to %v: %v", from, to, err)
			}
		}
		d.mouse(out(to, clear), chartHand{})
		c.frame(&d.sys, -1)
	}
	d.mouse(out(was.Belt.Orbit, clear), chartHand{})
	if c.over != chartBelt {
		t.Fatalf("the mouse on the belt is over %d", c.over)
	}
	move(was.Belt.Orbit, was.Belt.Orbit)
	if d.sys != was || !d.onBelt() {
		t.Errorf("a click changes it, or doesn't pick it: %v", d.onBelt())
	}
	move(was.Belt.Orbit, 30000) // over planet 3
	if got := d.sys.Belt.Orbit; math.Abs(got-30000) > 300 || !d.onBelt() {
		t.Errorf("dragged to %v", got)
	}
	if b := d.sys; b.OrbitOf(3) != was.OrbitOf(3) || b.Home != was.Home {
		t.Error("the planets moved")
	}
	if d.undo(); d.sys != was || len(d.past) != 0 {
		t.Error("a drag isn't one change")
	}
	c.frame(&d.sys, -1)
	move(was.Belt.Orbit, was.OrbitOf(3)) // onto it
	if off := math.Abs(d.sys.Belt.Orbit - was.OrbitOf(3)); off < planetspec.BeltWidth || off > 3000 {
		t.Errorf("dropped on planet 3 it is %v away", off)
	}
	d.undo()
	c.frame(&d.sys, -1)
	before := d.sys.Belt
	d.drag(3, out(before.Orbit, clear)) // and the planet onto the belt
	if d.sys.Check() != nil || d.sys.Belt != before || d.onBelt() || d.body != 2 {
		t.Errorf("planet 3 on the belt: %v, belt at %v", d.sys.Check(), d.sys.Belt.Orbit)
	}
}

// On every map the belt lies between the planets that it lies between, and touches none.
func TestBeltOnMaps(t *testing.T) {
	belts := 0
	for seed := range uint64(150) {
		s := planetspec.Generate(seed, 3+int(seed)%(planetspec.MaxBodies-2), 1, 2)
		if seed < 3 {
			s = beltDemo()
			s = s.BeltAt([]float64{5000, 16000, 40000}[seed])
		}
		if !s.Belt.Is() {
			continue
		}
		belts++
		d := chartDesigner(s)
		c := &d.map2
		at := c.spots(&s)
		for n := 1; n <= s.Bodies(); n++ { // the large one is to scale
			if gap := math.Abs(at[n].to(place2{})-s.Belt.Orbit) - planetspec.BeltWidth; gap < 0 {
				t.Errorf("seed %d: planet %d is in the belt", seed, n)
			}
		}
		if r := (s.Belt.Orbit + planetspec.BeltWidth) * c.scale; r > float64(min(c.area.W, c.area.H))/2 {
			t.Errorf("seed %d: the belt doesn't fit the map", seed)
		}
		box := wRect{0, 0, designMap, designMap}
		bodies, belt := d.orbitMapBelt(box)
		if belt.ring <= 0 || belt.half < 1 {
			t.Fatalf("seed %d: %+v", seed, belt)
		}
		for n := 1; n <= s.Bodies(); n++ {
			b := bodies[n]
			far := rl.Vector2Distance(b.at, belt.mid)
			if s.Bodies() <= mapMany && far+b.r > belt.ring-belt.half && far-b.r < belt.ring+belt.half {
				t.Errorf("seed %d: planet %d is in the belt on the small map", seed, n)
			}
			if !slices.ContainsFunc(belt.holes, func(h mapBody) bool { return rl.Vector2Distance(h.at, b.at)+b.r <= h.r }) {
				t.Errorf("seed %d: there can be stones on planet %d", seed, n)
			}
			if s.Parent(n) == 0 && (s.OrbitOf(n) > s.Belt.Orbit) != (far > belt.ring) {
				t.Errorf("seed %d: planet %d is on the other side of the belt", seed, n)
			}
		}
		seen := 0
		for deg := range 360 {
			sin, cos := math.Sincos(float64(deg) * math.Pi / 180)
			p := rl.NewVector2(belt.mid.X+belt.ring*float32(cos), belt.mid.Y+belt.ring*float32(sin))
			if box.contains(p.X, p.Y) && !slices.ContainsFunc(belt.holes, func(h mapBody) bool { return rl.Vector2Distance(h.at, p) < h.r }) {
				seen++
			}
		}
		if seen < 60 {
			t.Errorf("seed %d: %d degrees of the belt are on the small map", seed, seen)
		}
	}
	if belts < 20 {
		t.Errorf("only %d belts", belts)
	}
}

// The same belt has the same stones, and a larger picture of it only more of them.
func TestBeltStones(t *testing.T) {
	var sides [12]int
	for i := range 240 {
		s := stoneOf(7, i)
		if s != stoneOf(7, i) || s.off < -1 || s.off > 1 || s.size < 0 || s.size > 1 {
			t.Fatalf("stone %d: %+v", i, s)
		}
		sides[int(s.turn/(2*math.Pi)*12)%12]++
	}
	for i, n := range sides {
		if n < 14 || n > 26 {
			t.Errorf("%d of 240 stones are in part %d of 12", n, i)
		}
	}
	if stoneOf(7, 1) == stoneOf(8, 1) {
		t.Error("two belts look the same")
	}
}

// The belt's controls are on the panel and cover nothing, however many planets there are.
func TestBeltLayout(t *testing.T) {
	d := openTestDesigner("")
	for {
		d.pickBelt()
		if !d.onBelt() {
			t.Fatalf("%d planets: %s", d.sys.Bodies(), d.note)
		}
		d.show()
		for _, belt := range []bool{true, false} {
			d.belt = belt
			for _, size := range [][2]int32{{1280, 720}, {1280, 800}, {1828, 1028}} {
				l := d.layout(size[0], size[1])
				parts := map[int]wRect{dsUndo: d.undoB.R, dsRedo: d.redoB.R, dsName: d.name, dsOther: d.other.R, dsBelt: d.beltB.R, dsRemove: d.remove.R, dsSave: d.save.R, dsBack: d.back.R, dsUse: d.use.R}
				for i, b := range d.bodies {
					parts[dsBodies+i] = b.R
				}
				for i := range d.slider {
					parts[dsSliders+i], parts[dsCount+dsSliders+i] = d.slider[i].R, d.value[i]
				}
				for i := range parts {
					if !d.shown(i % dsCount) {
						delete(parts, i)
					}
				}
				for i, r := range parts {
					if r.X < l.panel.X || r.X+r.W > l.panel.X+l.panel.W || r.Y < max(l.panel.Y, 0) || r.Y+r.H > l.panel.Y+l.panel.H || i%dsCount < dsSave && r.Y+r.H > l.status || r.W < 21 {
						t.Errorf("%d planets, %v: control %d is at %+v", d.sys.Bodies(), size, i, r)
					}
					for j, o := range parts {
						if j < i && r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
							t.Errorf("%d planets, %v: controls %d and %d overlap", d.sys.Bodies(), size, j, i)
						}
					}
				}
			}
		}
		if d.sys.Moons == planetspec.MaxMoons {
			break
		}
		d.addAnywhere(typePlanet(planetspec.Barren, uint64(d.sys.Moons)))
	}
	d.pickBelt()
	seen := map[int]bool{}
	for d.focus.Cur = -1; len(seen) < dsCount; { // Tab reaches what is there and nothing else
		if d.update(keys(wkTab)); seen[d.focus.Cur] {
			break
		}
		if seen[d.focus.Cur] = true; !d.shown(d.focus.Cur) {
			t.Fatalf("Tab went to %d, which isn't there", d.focus.Cur)
		}
	}
	for i := range dsCount {
		if d.shown(i) && !seen[i] {
			t.Errorf("Tab doesn't reach %d", i)
		}
	}
}

// The lists say that there is one.
func TestBeltInLists(t *testing.T) {
	s := beltDemo()
	if got := planetCount(&s); got != "3 planets, belt" {
		t.Error(got)
	}
	if got := asteroidCount(s.Belt); !strings.HasPrefix(got, "8 ") {
		t.Error(got)
	}
	s.Belt = planetspec.Belt{}
	if got := planetCount(&s); got != "3 planets" {
		t.Error(got)
	}
}
