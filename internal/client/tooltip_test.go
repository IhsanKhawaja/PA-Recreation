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
	for _, want := range []string{"Metal Extractor", "Produces +7 metal/s", "Cost: 170 metal  40 energy", "Build time: 8s", "metal spot"} {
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

func TestWrapText(t *testing.T) {
	measure := func(s string) int32 { return int32(len(s)) }
	got := wrapText("aaa bbb ccc ddd", 7, measure)
	if len(got) != 2 || got[0] != "aaa bbb" || got[1] != "ccc ddd" {
		t.Errorf("got %q", got)
	}
}
