package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// The creator's Belt page makes a belt, changes it and takes it away again, and the mouse
// moves it on the map.
func TestDesignerBelt(t *testing.T) {
	d := openTestDesigner("")
	d.update(clickAt(d.tabs[tabOrbit].R))
	d.layout(1280, 800)
	d.update(clickAt(d.tabs[tabBelt].R))
	if d.tab != tabBelt || d.shown(dsSliders+slBeltSize) || !d.shown(dsSliders+slBeltCount) {
		t.Fatalf("page %v", d.tab)
	}
	was := d.sys
	d.slide(slBeltCount, d.sys, 4)
	if b := d.sys.Belt; b.Count != 4 || b.Every == 0 || b.Engines != 3 || d.sys.Check() != nil || !d.shown(dsSliders+slBeltSize) {
		t.Fatalf("belt %+v: %v", b, d.sys.Check())
	}
	for i, v := range map[int]float64{slBeltFirst: 480, slBeltEvery: 150, slBeltSize: 200, slBeltPush: 3} {
		d.slide(i, d.sys, v)
		if got := designSliders[i].get(d); got != v {
			t.Errorf("slider %d is %v, want %v", i, got, v)
		}
	}
	if got := beltAbout(&d.sys.Belt); got != "4 asteroids, the last one after 15:30" {
		t.Error(got)
	}
	d.slide(slBeltOrbit, d.sys, d.sys.OrbitOf(1)) // where planet 1 is
	if err := d.sys.Check(); err != nil {
		t.Error(err)
	}

	c := &d.map2
	c.area = wRect{600, 0, 680, 800}
	c.frame(&d.sys, -1)
	d.tab = tabOrbit
	at, to := c.toScreen(place2{0, -d.sys.Belt.Orbit}), c.toScreen(place2{0, -d.sys.Belt.Orbit - 3000})
	d.chartInput(chartHand{x: at.X, y: at.Y, pressed: true, down: true, free: true})
	from := d.sys.Belt.Orbit
	d.chartInput(chartHand{x: to.X, y: to.Y, down: true, free: true})
	d.chartInput(chartHand{x: to.X, y: to.Y, free: true})
	if off := d.sys.Belt.Orbit - from; math.Abs(off-3000) > 250 || d.tab != tabBelt || c.belt {
		t.Errorf("dragged by 3000 the belt went %v", off)
	}
	d.slide(slBeltCount, d.sys, 0)
	if d.sys != was {
		t.Errorf("without asteroids there is still %+v", d.sys.Belt)
	}
	d.slide(slEngines, d.sys, 5)
	if d.sys.Home.Engines != 5 || d.sys.Check() != nil {
		t.Errorf("engines %d: %v", d.sys.Home.Engines, d.sys.Check())
	}
}

// A new system has a belt only when it is asked for, and the other computers and a saved match
// get the same one.
func TestSetupBelt(t *testing.T) {
	st := defaultSetup()
	plain := *st.System()
	if plain.Belt != (planetspec.Belt{}) {
		t.Fatalf("the usual match has a belt: %+v", plain.Belt)
	}
	for i, c := range beltChoices {
		st.Belt = i
		s := *st.System()
		if s.Belt.Count != c.count || s.Check() != nil {
			t.Errorf("%s: %+v, %v", c.name, s.Belt, s.Check())
		}
		if s.Belt = (planetspec.Belt{}); s != plain {
			t.Errorf("%s: another system", c.name)
		}
		raw, err := encodeMatch(st)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := decodeMatch(raw); err != nil || got.Belt != i || *got.System() != *st.System() {
			t.Errorf("%s: came as %+v, %v", c.name, got.System().Belt, err)
		}
	}
	u := newSetupUI()
	u.show(&st)
	if !u.has(&st, suBelt) {
		t.Error("no list of asteroids")
	}
	st.Design, st.Designed = &plain, true
	if u.has(&st, suBelt) {
		t.Error("a designed system has its own belt")
	}
}
