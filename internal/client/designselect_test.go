package client

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What was placed in every part of a planet is picked with a click, and moved, changed,
// copied and deleted in all of them at once.
func TestDesignerSelect(t *testing.T) {
	d := openTestDesigner("")
	d.sys.Home.Parts = 4
	h := placer{d, t}
	d.remember()
	h.take(planetspec.Platform)
	at, to := placeAt(0.4, 0.3), placeAt(0.7, 0.2)
	h.stroke(at)
	all := func() []planetspec.Stamp { return d.spec().Stamps.All() }
	// even reports whether the stamps are one in each part, from the place of one of them.
	even := func(s planetspec.Stamp) bool {
		for _, turn := range planetspec.Turns(4) {
			found := false
			for _, o := range all() {
				found = found || o.At.Dist(turn.Of(s.At)) < 0.01 && o.Size == s.Size && o.Level == s.Level && o.Style == s.Style
			}
			if !found {
				return false
			}
		}
		return d.sys.Check() == nil
	}
	if len(all()) != 4 || !even(all()[0]) {
		t.Fatalf("placed %v", all())
	}
	h.take(toolSelect)
	if _, ok := d.pickedStamp(); ok || d.has(slBrushSize) {
		t.Error("something is picked already")
	}
	placed := d.sys
	h.stroke(at) // a click
	s, ok := d.pickedStamp()
	if !ok || s.At.Dist(at) > 0.01 || len(d.brush.picked) != 4 || d.sys != placed {
		t.Fatalf("picked %v, %d of them", s, len(d.brush.picked))
	}
	h.stroke(at, at.Add(to).Norm(), to) // dragged
	if s, _ = d.pickedStamp(); s.At.Dist(to) > 0.01 || len(all()) != 4 || !even(s) {
		t.Fatalf("dragged to %v: %v", s.At, all())
	}
	if d.undo(); d.sys != placed {
		t.Error("the drag isn't one change")
	}
	d.redo()

	// The keys: each changes its own number, and all that one is held for is one change.
	h.stroke(to)
	for _, k := range []struct {
		name string
		keys placeKeys
		of   func(planetspec.Stamp) float64
	}{{"D", placeKeys{size: 0.02}, func(s planetspec.Stamp) float64 { return s.Size }}, {"W", placeKeys{level: 0.02}, func(s planetspec.Stamp) float64 { return s.Level }},
		{"E", placeKeys{turn: 0.02}, func(s planetspec.Stamp) float64 { return s.Turn }}} {
		before := d.sys
		was, _ := d.pickedStamp()
		for range 5 {
			d.keysOnPlanet(k.keys)
			d.remember()
		}
		d.keysOnPlanet(placeKeys{})
		d.remember()
		if now, _ := d.pickedStamp(); k.of(now) <= k.of(was) || !even(now) {
			t.Errorf("%s takes it from %v to %v", k.name, k.of(was), k.of(now))
		}
		if d.undo(); d.sys != before {
			t.Errorf("%s isn't one change", k.name)
		}
		d.redo()
		h.stroke(to)
	}
	before, _ := d.pickedStamp()
	d.layout(1280, 800)
	d.update(clickAt(d.styles[styleShape].R))
	if now, _ := d.pickedStamp(); now.Style&planetspec.PlateRound == before.Style&planetspec.PlateRound || !even(now) {
		t.Error("its shape doesn't change")
	}

	d.keysOnPlanet(placeKeys{copy: true})
	d.brush.at, d.brush.over = placeAt(-0.5, -0.4), true
	d.keysOnPlanet(placeKeys{paste: true})
	d.remember()
	if now, _ := d.pickedStamp(); len(all()) != 8 || !even(now) || now.Size != before.Size {
		t.Fatalf("pasted: %v", all())
	}
	d.keysOnPlanet(placeKeys{remove: true})
	if d.remember(); len(all()) != 4 || !even(all()[0]) {
		t.Errorf("deleted: %v", all())
	}
	if _, ok := d.pickedStamp(); ok {
		t.Error("what is gone is still picked")
	}
	h.stroke(placeAt(2, 1.2)) // beside everything
	if _, ok := d.pickedStamp(); ok {
		t.Error("a click on empty ground picks something")
	}
	// M, B, G and J work with any tool.
	d.keysOnPlanet(placeKeys{metal: true})
	d.keysOnPlanet(placeKeys{start: true})
	count := func(tool planetspec.Tool) (n int) {
		for _, s := range all() {
			if s.Tool == tool {
				n++
			}
		}
		return n
	}
	if count(planetspec.Deposit) != 4 || count(planetspec.Landing) != 4 {
		t.Errorf("M and G placed %v", all())
	}
	if d.keysOnPlanet(placeKeys{clean: true}); count(planetspec.Landing) != 0 || count(planetspec.Deposit) != 4 {
		t.Errorf("J leaves %v", all())
	}
}

// On a planet without equal parts, the copies around the axis are picked together, and
// something that only looks alike isn't.
func TestSelectAroundAxis(t *testing.T) {
	d := openTestDesigner("")
	h := placer{d, t}
	h.take(planetspec.Crater)
	d.brush.copies = 2
	h.stroke(placeAt(0, 0.5))
	d.brush.copies = 1
	h.stroke(placeAt(1, 0.5))
	h.take(toolSelect)
	h.stroke(placeAt(math.Pi, 0.5))
	if len(d.brush.picked) != 2 {
		t.Fatalf("%d picked", len(d.brush.picked))
	}
	h.stroke(placeAt(math.Pi, 0.5), placeAt(math.Pi+0.3, 0.1))
	a, b := d.spec().Stamps.At(0).At, d.spec().Stamps.At(1).At
	if a.Add(b).Sub(mathx.V3(0, 2*a.Y, 0)).Len() > 0.01 || d.spec().Stamps.At(2).At.Dist(placeAt(1, 0.5)) > 0.01 {
		t.Errorf("they are at %v and %v", a, b)
	}
	h.stroke(placeAt(1, 0.5))
	if len(d.brush.picked) != 1 {
		t.Errorf("%d picked, not one", len(d.brush.picked))
	}
}

// What is there already goes into every part when a planet gets equal parts, once.
func TestSymmetrySpreadsStamps(t *testing.T) {
	d := openTestDesigner("")
	h := placer{d, t}
	h.take(planetspec.Crater)
	h.stroke(placeAt(0.3, 0.5))
	h.take(planetspec.Landing)
	h.stroke(placeAt(1.3, 0.2))
	d.update(clickAt(d.tabs[tabLand].R))
	for _, parts := range []int{6, 6, 12} {
		before := d.sys
		pickFrom(t, d, &d.parts, d.parts.Options[slices.Index(planetspec.Parts, parts)])
		if parts == 6 && before.Home.Parts == 6 && d.sys != before {
			t.Error("the same again changes something")
		}
		n := d.spec().Stamps.Len()
		if d.spec().Parts != parts || n < 2*parts || d.sys.Check() != nil || parts == 6 && n != 12 {
			t.Errorf("%d parts: %d placed, %v", d.spec().Parts, n, d.sys.Check())
		}
	}
	for d.spec().Stamps.Len() < planetspec.MaxStamps-3 && d.sys.Placed() < planetspec.MaxAllStamps-3 {
		d.spec().Stamps = d.spec().Stamps.With(planetspec.Stamp{Tool: planetspec.Trees, At: placeAt(float64(d.spec().Stamps.Len()), 0.1), Size: 20})
	}
	pickFrom(t, d, &d.parts, d.parts.Options[1])
	if d.sys.Check() != nil || !d.bad {
		t.Errorf("full: %q, %v", d.note, d.sys.Check())
	}
}
