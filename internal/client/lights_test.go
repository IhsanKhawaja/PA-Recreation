package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestLightRadius(t *testing.T) {
	unit := protocol.DefInfo{Kind: protocol.DefUnit, Layer: protocol.LayerLand, Radius: 6}
	st := protocol.DefInfo{Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 6}
	air := protocol.DefInfo{Kind: protocol.DefUnit, Layer: protocol.LayerAir, Radius: 6}
	if !(lightRadius(st) > lightRadius(unit) && lightRadius(unit) > lightRadius(air)) {
		t.Fatalf("want structure > unit > air, got %v %v %v", lightRadius(st), lightRadius(unit), lightRadius(air))
	}
	if lightRadius(unit) < 3*lightTile {
		t.Fatal("unit pool should reach a handful of tiles")
	}
	if lightRadius(protocol.DefInfo{}) <= 0 {
		t.Fatal("zero-radius def needs a fallback")
	}
}

func TestLightIntensity(t *testing.T) {
	night, day := lightIntensity(-0.5), lightIntensity(1)
	if night <= day*3 || day <= 0 {
		t.Fatalf("night %v should be much stronger than a nonzero day %v", night, day)
	}
	for dn := -1.0; dn < 1; dn += 0.1 {
		if lightIntensity(dn+0.1) > lightIntensity(dn)+1e-12 {
			t.Fatalf("intensity should not grow toward the sun at %v", dn)
		}
	}
}

func TestLightVisible(t *testing.T) {
	if !lightVisible(1, 1, true) {
		t.Fatal("own units glow even in fog")
	}
	if lightVisible(2, 1, true) {
		t.Fatal("fogged enemy must not glow")
	}
	if !lightVisible(2, 1, false) {
		t.Fatal("visible enemy glows")
	}
}

func TestLightFalloff(t *testing.T) {
	if lightFalloff(0) != 1 || lightFalloff(1) != 0 {
		t.Fatal("falloff must run from 1 at the center to 0 at the rim")
	}
	for x := 0.0; x < 1; x += 0.05 {
		if lightFalloff(x+0.05) > lightFalloff(x) {
			t.Fatal("falloff must be monotonic")
		}
	}
	if lightPeak > 0.14 {
		t.Fatal("center peak should be a quarter of the original 0.55")
	}
	c := lightColor(teamColors[1])
	if c[0] != teamColors[1].R || c[2] != teamColors[1].B {
		t.Fatal("light uses the full team color")
	}
}
