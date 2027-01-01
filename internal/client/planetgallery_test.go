package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// A planet is saved by itself from one system, found in the gallery of another, put into it
// with its ground, and deleted with two clicks.
func TestPlanetGallery(t *testing.T) {
	dir := t.TempDir()
	d := openTestDesigner(dir)
	d.sys.Home.Called, d.sys.Home.Water, d.sys.Home.Parts = "Evenwood", 0.21, 3
	d.sys.Home.Stamps = d.sys.Home.Stamps.With(planetspec.Stamp{Tool: planetspec.Trees, At: placeAt(1, 0), Size: 40, Level: 1})
	d.layout(1280, 800)
	for range 2 { // the second time it is there already
		d.update(clickAt(d.keep.R))
		if got := savedPlanets(planetsDir(dir)); len(got) != 1 || got[0].title != "Evenwood" || d.bad {
			t.Fatalf("saved %d planets, %q", len(got), d.note)
		}
	}
	d.sys.Home.Water = 0.4 // another planet, though it has the same name
	d.update(clickAt(d.keep.R))
	if got := savedPlanets(planetsDir(dir)); len(got) != 2 {
		t.Fatalf("saved %d planets, %q", len(got), d.note)
	}
	if got, bad := savedSystems(dir); len(got) != 0 || bad != 0 {
		t.Errorf("the planets are in the list of systems: %d, %d", len(got), bad)
	}

	d = openTestDesigner(dir)
	d.layout(1280, 800)
	d.update(clickAt(d.bodies[1].R)) // the +
	g := &d.gallery
	if !g.on {
		t.Fatal("no gallery")
	}
	lay := func() { g.layout(d.layout(1280, 800).panel, 1280, 800) }
	lay()
	if len(g.cards) != len(designKinds) {
		t.Errorf("%d types", len(g.cards))
	}
	for _, c := range g.cards {
		s := planetspec.Spec{Name: "x", Seed: 1, Radius: 500, Water: 0.3, Relief: 0.06, Metal: 20}.System()
		if !s.Add(c.spec) || s.Settle(2).Check() != nil {
			t.Errorf("%s can't be added: %v", c.title, s.Settle(2).Check())
		}
	}
	g.update(clickAt(g.pages[galMine].R))
	lay()
	i := slices.IndexFunc(g.cards, func(c galleryCard) bool { return c.title == "Evenwood" })
	if i < 0 || len(g.cards) != 2 {
		t.Fatalf("my planets: %+v", g.cards)
	}
	pick, byKey := g.update(clickAt(g.card(i)))
	if pick == nil || byKey || pick.spec.Water != 0.21 || pick.spec.Parts != 3 || pick.spec.Stamps.Len() != 1 {
		t.Fatalf("picked %+v", pick)
	}
	d.take(pick.spec)
	if d.map2.hand == nil || g.on || d.tab != tabOrbit {
		t.Error("it isn't in the hand")
	}

	g.open(dir)
	lay()
	g.update(clickAt(g.deleteKey(i)))
	if len(g.cards) != 2 || g.ask != i+1 {
		t.Error("one click deletes a planet")
	}
	g.update(clickAt(g.deleteKey(i)))
	if got := savedPlanets(planetsDir(dir)); len(got) != 1 || len(g.cards) != 1 {
		t.Errorf("%d left, %d shown", len(got), len(g.cards))
	}

	// With the keys: down to a card of the systems, and Enter.
	g.turn(galSystems)
	lay()
	for _, k := range []wKey{wkDown, wkRight, wkDown} {
		g.update(keys(k))
	}
	pick, byKey = g.update(keys(wkEnter))
	if pick == nil || !byKey || g.at != 1+g.cols {
		t.Fatalf("the keys are on card %d of %d", g.at, len(g.cards))
	}
	had := d.sys.Bodies()
	if d.addAnywhere(pick.spec); d.sys.Bodies() != had+1 || d.sys.Check() != nil {
		t.Errorf("%d planets, %v", d.sys.Bodies(), d.sys.Check())
	}
	if g.update(wInput{Pressed: true, MouseX: 1275, MouseY: 795}); g.on {
		t.Error("a click beside it doesn't close it")
	}
}

// It fits every window, and no card lies outside it.
func TestGalleryLayout(t *testing.T) {
	for _, size := range [][2]int32{{1200, 720}, {1280, 800}, {1920, 1080}} {
		d := openTestDesigner("")
		g := &d.gallery
		g.open("")
		g.turn(galSystems)
		g.layout(d.layout(size[0], size[1]).panel, size[0], size[1])
		if p := g.panel; p.X+p.W > float32(size[0]) || p.Y+p.H > float32(size[1]) || g.rows < 2 || g.cols < 2 {
			t.Errorf("%v: %+v, %d by %d", size, p, g.cols, g.rows)
		}
		g.scroll(1000)
		for i := range g.cards {
			if r := g.card(i); r.H > 0 && (r.Y < g.grid.Y || r.Y+r.H > g.grid.Y+g.grid.H || r.X+r.W > g.grid.X+g.grid.W) {
				t.Errorf("%v: card %d is at %+v in %+v", size, i, r, g.grid)
			}
		}
		if g.card(len(g.cards)-1).H == 0 {
			t.Errorf("%v: the last card can't be reached", size)
		}
	}
}
