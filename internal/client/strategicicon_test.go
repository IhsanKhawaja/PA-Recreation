package client

import (
	"os"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestEveryDefHasIconSpec(t *testing.T) {
	for i := range defs.All {
		info := defs.Info(&defs.All[i])
		spec, ok := iconSpecs[info.ID]
		if !ok {
			t.Errorf("def %s has no icon spec", info.ID)
			continue
		}
		var want []iconShape
		switch {
		case defs.All[i].Becomes != "": // shows as the titan (TestIconSpecsAreUnique)
			continue
		case info.Kind == protocol.DefStructure:
			want = []iconShape{shapeHexagon, shapePlate}
		case info.Layer == protocol.LayerAir:
			want = []iconShape{shapeTriangle}
		case info.Layer == protocol.LayerNaval:
			want = []iconShape{shapeHull}
		case info.Layer == protocol.LayerOrbital:
			want = []iconShape{shapeRing}
		default:
			want = []iconShape{shapeCircle, shapeSquare}
		}
		found := false
		for _, s := range want {
			found = found || s == spec.Shape
		}
		if !found {
			t.Errorf("def %s: shape %d does not match its class", info.ID, spec.Shape)
		}
		if spec.Glyph == glyphDot && info.ID != defs.OrbitalLander {
			t.Errorf("def %s has only the placeholder glyph", info.ID)
		}
	}
	if len(iconSpecs) != len(defs.All) {
		t.Errorf("%d icon specs for %d defs", len(iconSpecs), len(defs.All))
	}
}

// AT1: the 2D icon overlay is drawn after the 3D models and outside 3D mode.
func TestIconOverlayDrawnAfterModels(t *testing.T) {
	b, err := os.ReadFile("app.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	units, end, icons := strings.Index(s, "a.drawUnits()"), strings.Index(s, "rl.EndMode3D()"), strings.Index(s, "a.drawStrategicIcons(alpha)")
	if units < 0 || end < 0 || icons < 0 || !(units < end && end < icons) {
		t.Errorf("order wrong: drawUnits %d, EndMode3D %d, icons %d", units, end, icons)
	}
}

func TestIconBarVisible(t *testing.T) {
	u := protocol.UnitState{Health: 100, MaxHealth: 100, Built: 1}
	if iconBarVisible(u) {
		t.Error("full health shows a bar")
	}
	u.Health = 99
	if !iconBarVisible(u) {
		t.Error("damaged unit hides its bar")
	}
	if iconBarVisible(protocol.UnitState{Built: 1}) {
		t.Error("no max health shows a bar")
	}
	site := protocol.UnitState{Health: 50, MaxHealth: 100, Built: 0.5}
	if iconBarVisible(site) {
		t.Error("construction site at its progress health shows a bar")
	}
	site.Health = 30
	if !iconBarVisible(site) {
		t.Error("damaged construction site hides its bar")
	}
}

func TestIconBarSize(t *testing.T) {
	if w, h := iconBarSize(9); w != 9 || h != iconBarMinH {
		t.Errorf("small icon's bar = %vx%v, want 9x%v", w, h, iconBarMinH)
	}
	if w, h := iconBarSize(iconBarFullPx); w != iconBarFullPx || h != iconBarMaxH {
		t.Errorf("largest icon's bar = %vx%v", w, h)
	}
	if _, h := iconBarSize(4 * iconBarFullPx); h != iconBarMaxH {
		t.Errorf("a huge icon's bar is %v high", h)
	}
	for _, f := range []float64{0.01, 0.1, 0.5, 1} {
		if got := iconBarFill(9, f); got < 1 || got > 9 {
			t.Errorf("fill(9,%v) = %v", f, got)
		}
	}
	if iconBarFill(9, 0) != 0 || iconBarFill(9, 0.5) != 5 {
		t.Error("fill at 0 or half wrong")
	}
}
