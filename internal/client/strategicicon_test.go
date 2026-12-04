package client

import (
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
		case info.Kind == protocol.DefStructure:
			want = []iconShape{shapeHexagon, shapePlate}
		case info.Layer == protocol.LayerAir:
			want = []iconShape{shapeTriangle}
		case info.Layer == protocol.LayerNaval:
			want = []iconShape{shapeDiamond}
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

func TestIconModeHysteresisAndOrder(t *testing.T) {
	if !(iconEnterZoom < planetEnterZoom && iconExitZoom < iconEnterZoom) {
		t.Fatalf("icon thresholds (%v/%v) must come before system view (%v)", iconEnterZoom, iconExitZoom, planetEnterZoom)
	}
	const r = 100.0
	on := false
	on = nextIconMode(on, 4.0*r, r, 0)
	if on {
		t.Error("below the enter threshold must stay off")
	}
	on = nextIconMode(on, iconEnterZoom*r, r, 0)
	if !on {
		t.Error("at the enter threshold must switch on")
	}
	if !nextIconMode(on, 4.2*r, r, 0) {
		t.Error("between exit and enter must stay on (hysteresis)")
	}
	if nextIconMode(on, iconExitZoom*r, r, 0) {
		t.Error("at the exit threshold must switch off")
	}
	if nextIconMode(false, 4.2*r, r, 0) {
		t.Error("between exit and enter must stay off (hysteresis)")
	}
}

func TestIconPixelSizeConstantAcrossZoom(t *testing.T) {
	// The size depends on the def only: never on the camera distance.
	for i := range defs.All {
		info := defs.Info(&defs.All[i])
		a := iconScreenPx(info)
		if a <= 0 {
			t.Fatalf("%s: icon size %v", info.ID, a)
		}
		for _, z := range []float64{4.5, 5, 6, 7} {
			_ = z
			if b := iconScreenPx(info); b != a {
				t.Errorf("%s: size changed with zoom: %v vs %v", info.ID, a, b)
			}
		}
	}
	if iconScreenPx(protocol.DefInfo{Kind: protocol.DefStructure}) <= iconScreenPx(protocol.DefInfo{}) {
		t.Error("structures should draw larger than units")
	}
}

// AT1: icons appear when the camera's altitude reaches the air layer and go
// away a little below it (hysteresis).
func TestIconModeAtAirAltitude(t *testing.T) {
	const r, air = 500.0, 180.0
	if nextIconMode(false, r+air-1, r, air) {
		t.Error("below the air altitude must stay off")
	}
	if !nextIconMode(false, r+air, r, air) {
		t.Error("at the air altitude must switch on")
	}
	mid := r + float64(air*(1+iconExitFrac)/2)
	if !nextIconMode(true, mid, r, air) || nextIconMode(false, mid, r, air) {
		t.Error("inside the band must keep the current mode")
	}
	if nextIconMode(true, r+float64(iconExitFrac*air)-1, r, air) {
		t.Error("below the band must switch off")
	}
}
