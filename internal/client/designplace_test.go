package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// placer is a mouse on the planet.
type placer struct {
	d *designer
	t *testing.T
}

func (h placer) stroke(places ...mathx.Vec3) {
	for i, p := range places {
		h.d.place(true, p, screenPt{float64(i), 0}, i == 0, true)
		h.d.remember()
	}
	h.d.place(true, places[len(places)-1], screenPt{}, false, false)
	h.d.remember()
}

func (h placer) take(tool planetspec.Tool) {
	h.t.Helper()
	d := h.d
	d.tab = tabPlace
	d.layout(1280, 800)
	for i, b := range brushTools {
		if b.tool == tool {
			d.update(clickAt(d.tools[i].R))
		}
	}
	if d.brush.tool != tool {
		h.t.Fatalf("tool %d isn't in hand", tool)
	}
	d.layout(1280, 800)
}

func placeAt(a, b float64) mathx.Vec3 {
	return mathx.V3(math.Cos(a)*math.Cos(b), math.Sin(b), math.Sin(a)*math.Cos(b))
}

func TestDesignerPlaces(t *testing.T) {
	d := openTestDesigner("")
	h := placer{d, t}
	count := func(want int, what string) {
		t.Helper()
		if got := d.spec().Stamps.Len(); got != want {
			t.Fatalf("%s: %d things placed, want %d", what, got, want)
		}
		if err := d.sys.Check(); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	h.take(planetspec.Hill)
	d.update(wInput{MouseX: d.slider[slBrushLevel].R.X, MouseY: d.slider[slBrushLevel].R.Y + 5, Down: true, Pressed: true}) // all the way down
	d.update(wInput{})
	h.stroke(placeAt(1, 0.2))
	count(1, "a valley")
	if s := d.spec().Stamps.At(0); s.Tool != planetspec.Hill || s.Level != -1 || s.Size != 60 || s.At.Dist(placeAt(1, 0.2)) > 1e-3 {
		t.Errorf("placed %+v", s)
	}
	h.stroke(placeAt(1, 0.2), placeAt(1.02, 0.2), placeAt(1.1, 0.2), placeAt(1.2, 0.2)) // 60 across at a radius of 500: the second is too close
	count(4, "a painted trench")
	if d.undo(); d.spec().Stamps.Len() != 1 {
		t.Error("a stroke isn't one change")
	}
	d.redo()
	count(4, "after redo")

	// A platform goes down when the button comes up, turned toward the mouse.
	h.take(planetspec.Platform)
	for d.styles[styleRamps].Label != "4 ramps" {
		d.update(clickAt(d.styles[styleRamps].R))
	}
	d.update(clickAt(d.styles[styleShape].R))
	at := placeAt(-1, 0.1)
	d.place(true, at, screenPt{}, true, true)
	count(4, "a platform still in hand")
	d.place(true, placeAt(-0.9, 0.1), screenPt{50, 0}, false, true)
	d.place(true, placeAt(-0.9, 0.1), screenPt{50, 0}, false, false)
	d.remember()
	count(5, "a platform")
	s := d.spec().Stamps.At(4)
	if east := math.Abs(math.Abs(math.Remainder(s.Turn, 2*math.Pi)) - math.Pi/2); s.Tool != planetspec.Platform || s.Style != planetspec.Ramps4|planetspec.PlateRound || s.At.Dist(at) > 1e-3 || east > 0.1 {
		t.Errorf("placed %+v", s)
	}

	// Trees of a kind, on four sides.
	h.take(planetspec.Trees)
	d.update(clickAt(d.styles[styleShape].R))
	d.update(clickAt(d.styles[styleCopies].R))
	d.update(clickAt(d.styles[styleCopies].R))
	h.stroke(placeAt(2, 0.3))
	count(9, "four groves")
	if s := d.spec().Stamps.At(8); s.Tool != planetspec.Trees || s.Style != 1 || s.Level != 0 {
		t.Errorf("placed %+v", s)
	}

	// Erase takes the closest, one per click.
	h.take(toolErase)
	d.place(true, placeAt(2, 0.3), screenPt{}, false, false)
	if i := d.nearest(d.brush.at); i != 5 {
		t.Errorf("marked thing %d", i)
	}
	h.stroke(placeAt(2, 0.3))
	count(8, "erased one")
	h.stroke(placeAt(0, -1.2))
	count(8, "nothing there to erase")

	// Off the planet nothing happens, and a stroke that began beside it places nothing.
	h.take(planetspec.Rocks)
	d.place(false, mathx.Vec3{}, screenPt{}, true, true)
	d.place(true, placeAt(0, 0), screenPt{}, false, true)
	d.place(true, placeAt(0, 0), screenPt{}, false, false)
	count(8, "a press beside the planet")

	for d.spec().Stamps.Len()+4 <= planetspec.MaxStamps {
		h.stroke(placeAt(0, 0))
	}
	h.stroke(placeAt(0, 0))
	if s, bad := d.status(); !bad || d.spec().Stamps.Len() != planetspec.MaxStamps {
		t.Errorf("%d placed, status %q", d.spec().Stamps.Len(), s)
	}
	if err := d.sys.Check(); err != nil {
		t.Error(err)
	}

	d.addAnywhere(typePlanet(planetspec.Lush, 1)) // a second planet, turned into a gas giant: nothing to place on
	d.tab = tabPlace
	d.setKind(planetspec.Gas)
	if d.tab == tabPlace || d.shown(dsTools) {
		t.Error("things can be placed on a gas giant")
	}
}

// Every tool is a button.
func TestBrushTools(t *testing.T) {
	seen := map[planetspec.Tool]bool{}
	for _, b := range brushTools {
		if b.label == "" || seen[b.tool] {
			t.Errorf("button %+v", b)
		}
		seen[b.tool] = true
	}
	for tool := planetspec.Hill; tool <= planetspec.Landing; tool++ {
		if !seen[tool] {
			t.Errorf("no button for tool %d", tool)
		}
	}
	d := openTestDesigner("")
	for _, b := range brushTools[1 : numBrushes-1] { // without Select and Erase
		d.brush.tool = b.tool
		for _, v := range []float64{sliderRange(b.tool).Min, 1} {
			if d.levelTitle() != "" {
				d.setBrushLevel(v)
			}
			var e planetspec.Stamps
			s := d.sys
			s.Home.Stamps = e.With(d.brush.stamp(placeAt(1, 1)))
			if err := s.Check(); err != nil {
				t.Errorf("%s at %v: %v", b.label, v, err)
			}
		}
	}
}
