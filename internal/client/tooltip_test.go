package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func tipText(c tipContent) string {
	var b strings.Builder
	b.WriteString(c.Title + "\n" + c.Desc + "\n")
	for _, l := range c.Lines {
		b.WriteString(l.Text + "\n")
	}
	return b.String()
}

func tipFor(t *testing.T, id string, rate float64) string {
	t.Helper()
	d := defs.Get(protocol.DefID(id))
	if d == nil {
		t.Fatalf("no def %s", id)
	}
	return tipText(tooltipFor(defs.Info(d), rate))
}

func TestTooltipExtractorShowsProduction(t *testing.T) {
	s := tipFor(t, "metal_extractor", 20)
	for _, want := range []string{"Metal Extractor", "Produces +7 metal/s", "Cost: 170 metal", "Build time: 8s", "metal spot"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
}

func TestTooltipTankShowsDPS(t *testing.T) {
	s := tipFor(t, "light_tank", 0)
	// 57.5 damage every 1.25s = 46 DPS (PA's Ant).
	for _, want := range []string{"57.5 dmg/hit, 46 DPS", "Range 100", "land/naval", "HP 250", "Speed 10"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
	if strings.Contains(s, "Build time") {
		t.Errorf("build time shown without a builder rate:\n%s", s)
	}
}

func TestTooltipFactoryShowsBuildRate(t *testing.T) {
	df := defs.Get(protocol.DefID("bot_factory"))
	s := tipFor(t, "bot_factory", 0)
	if !strings.Contains(s, "Build rate "+num(df.BuildRate)+"/s") {
		t.Errorf("no build rate (%v) in:\n%s", df.BuildRate, s)
	}
}

func TestTooltipEveryDefHasDescription(t *testing.T) {
	for i := range defs.All {
		if tooltipDescs[defs.All[i].ID] == "" {
			t.Errorf("no tooltip description for %s", defs.All[i].ID)
		}
	}
}

func TestPlaceTooltipClamps(t *testing.T) {
	const sw, sh = 1280.0, 800.0
	const w, h = 300.0, 200.0
	cases := map[string]screenRect{
		"bottom-left":  {Min: screenPt{4, 730}, Max: screenPt{64, 790}},
		"bottom-right": {Min: screenPt{1216, 730}, Max: screenPt{1276, 790}},
		"top-left":     {Min: screenPt{0, 0}, Max: screenPt{60, 60}},
		"top-right":    {Min: screenPt{1220, 0}, Max: screenPt{1280, 60}},
	}
	for name, a := range cases {
		r := placeTooltip(a, w, h, sw, sh)
		if r.Min.X < 0 || r.Min.Y < 0 || r.Max.X > sw || r.Max.Y > sh {
			t.Errorf("%s: off screen %+v", name, r)
		}
	}
	// Room above: sits above the tile, without covering it.
	a := screenRect{Min: screenPt{600, 730}, Max: screenPt{660, 790}}
	if r := placeTooltip(a, w, h, sw, sh); r.Max.Y > a.Min.Y {
		t.Errorf("tooltip covers its tile: %+v", r)
	}
	// No room above: goes below.
	a = screenRect{Min: screenPt{600, 10}, Max: screenPt{660, 70}}
	if r := placeTooltip(a, w, h, sw, sh); r.Min.Y < a.Max.Y {
		t.Errorf("tooltip should go below the tile: %+v", r)
	}
}

func TestTipSpotAvoidsUnits(t *testing.T) {
	const sw, sh, w, h = 1280.0, 800.0, 320.0, 250.0
	tile := screenRect{Min: screenPt{70, 660}, Max: screenPt{120, 720}}
	pod := screenRect{Min: screenPt{-10, 570}, Max: screenPt{300, 812}}
	army := func(x0, y0 float64) (us []projectedUnit) {
		for i := range 20 {
			us = append(us, projectedUnit{Screen: screenPt{x0 + float64(i%5)*30, y0 + float64(i/5)*30}, Radius: 10, Visible: true})
		}
		return us
	}
	if r := tipSpot(tile, pod, w, h, sw, sh, func(r screenRect) int { return 0 }); r != placeTooltip(tile, w, h, sw, sh) {
		t.Errorf("nothing in the way, but it moved: %+v", r)
	}
	for name, us := range map[string][]projectedUnit{"above the menu": army(60, 350), "beside the menu": army(350, 600), "both": append(army(60, 350), army(400, 650)...)} {
		r := tipSpot(tile, pod, w, h, sw, sh, func(r screenRect) int { return unitsIn(us, r) })
		if n := unitsIn(us, r); n > 0 {
			t.Errorf("%s: hides %d units at %+v", name, n, r)
		}
		if r.overlaps(tile) || r.Min.X < 0 || r.Min.Y < 0 || r.Max.X > sw || r.Max.Y > sh {
			t.Errorf("%s: over its tile or off the screen: %+v", name, r)
		}
	}
}

// approxMeasure stands in for rl.MeasureText (which needs a window): about
// 0.6 em per character, close to raylib's default font.
func approxMeasure(s string, size int32) int32 { return int32(len(s)) * size * 6 / 10 }

var testTipLayout = tipLayout{Width: tipWidth, Pad: tipPad, Font: tipFont, LineGap: tipLineGap, ModelPx: tipModelPx}

func TestLayoutTooltipWraps(t *testing.T) {
	l := tipLayout{Width: 40, Pad: 2, Font: 10, LineGap: 2, ModelPx: 0}
	measure := func(s string, _ int32) int32 { return int32(len(s)) * 5 }
	// inner width 36 = 7 characters.
	lines, h := layoutTooltip(tipContent{Title: "T", Lines: []tipRow{{"aaa bbb ccc ddd", tipEnergy}}}, "", false, l, measure)
	if len(lines) != 3 || lines[1].Text != "aaa bbb" || lines[2].Text != "ccc ddd" || lines[2].Kind != tipEnergy {
		t.Fatalf("got %+v", lines)
	}
	if !lines[0].Title || lines[1].Y != 2+16 || lines[2].Y != 2+16+12 {
		t.Errorf("title/offsets wrong: %+v", lines)
	}
	if h != 2+16+12+12+2+4 {
		t.Errorf("height %d", h)
	}
}

// TestTooltipLinesFitTheBox lays out every def's tooltip (with and without
// the 3D model and a footer) and checks each line fits its width, the lines
// beside the model wrap narrower, no words are lost, and the box is tall
// enough. Before this, stat lines such as the factories' "Drains 45 energy
// per metal built (675 energy/s at full rate)" ran past the right edge.
func TestTooltipLinesFitTheBox(t *testing.T) {
	l := testTipLayout
	inner := l.Width - 2*l.Pad
	for i := range defs.All {
		d := &defs.All[i]
		c := tooltipFor(defs.Info(d), 30)
		const extra = "Shift-click queues 5. Right-click removes one from the queue."
		for _, model := range []bool{false, true} {
			lines, h := layoutTooltip(c, extra, model, l, approxMeasure)
			var got []string
			for _, ln := range lines {
				size := l.Font
				if ln.Title {
					size += 3
				}
				w := inner
				if model && ln.Y < l.Pad+l.ModelPx {
					w -= l.ModelPx + l.Pad
				}
				if mw := approxMeasure(ln.Text, size); mw > w && strings.Contains(ln.Text, " ") {
					t.Errorf("%s (model %v): %q is %d px, box allows %d", d.ID, model, ln.Text, mw, w)
				}
				if ln.Y+size > h-l.Pad {
					t.Errorf("%s: line %q at y %d is below the box (h %d)", d.ID, ln.Text, ln.Y, h)
				}
				got = append(got, strings.Fields(ln.Text)...)
			}
			want := strings.Fields(c.Title + " " + c.Desc)
			for _, r := range c.Lines {
				want = append(want, strings.Fields(r.Text)...)
			}
			want = append(want, strings.Fields(extra)...)
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("%s: text changed by wrapping:\n got %q\nwant %q", d.ID, got, want)
			}
		}
	}
}

func TestVehicleFactoryDrainLineWraps(t *testing.T) {
	c := tooltipFor(defs.Info(defs.Get(protocol.DefID("vehicle_factory"))), 0)
	if !strings.Contains(tipText(c), "Drains 45 energy per metal built (675 energy/s at full rate)") {
		t.Fatalf("drain line changed:\n%s", tipText(c))
	}
	lines, _ := layoutTooltip(c, "", true, testTipLayout, approxMeasure)
	n := 0
	for _, ln := range lines {
		if ln.Kind == tipEnergy {
			n++
		}
	}
	if n < 2 {
		t.Errorf("the drain line should wrap onto 2+ lines, got %d: %+v", n, lines)
	}
}

// R3, R4: the commander's Uber Cannon and the energy a bomb costs.
func TestTooltipEnergyPerShot(t *testing.T) {
	s := tipFor(t, "commander", 30)
	if !strings.Contains(s, "Uber Cannon") || !strings.Contains(s, "10000 energy") {
		t.Errorf("commander tooltip:\n%s", s)
	}
	if s := tipFor(t, string(defs.AirBomber), 10); !strings.Contains(s, "75 energy") {
		t.Errorf("bomber tooltip:\n%s", s)
	}
}

// A titan's frame tells about the titan, at the frame's price.
func TestTooltipFrameShowsTheTitan(t *testing.T) {
	a := &App{catalog: map[protocol.DefID]protocol.DefInfo{}}
	for _, d := range defs.Catalog() {
		a.catalog[d.ID] = d
	}
	frame := a.catalog[defs.VehicleTitanFrame]
	got := tipText(tooltipFor(a.tipInfo(frame), 60))
	for _, want := range []string{"30000 metal", "Speed 10", "Range 400"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
	if tank := a.catalog[defs.VehicleTank]; a.tipInfo(tank).ID != tank.ID || a.tipInfo(tank).Name != tank.Name {
		t.Error("a tank's tooltip is about something else")
	}
}
