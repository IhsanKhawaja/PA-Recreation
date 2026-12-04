package client

import (
	"math"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"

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
	if night != lightPeak || day != 0 {
		t.Fatalf("night %v should be the peak, day %v zero", night, day)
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
	if math.Abs(lightPeak-0.12*0.55) > 1e-9 {
		t.Fatal("center peak should be 12% of the original 0.55")
	}
	c := lightColor(teamColors[1])
	if c[0] != teamColors[1].R || c[2] != teamColors[1].B {
		t.Fatal("light uses the full team color")
	}
}

func TestLightRadiusGrew25Percent(t *testing.T) {
	unit := protocol.DefInfo{Kind: protocol.DefUnit, Layer: protocol.LayerLand, Radius: 6}
	st := protocol.DefInfo{Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 6}
	if got, want := lightRadius(unit), 6+5*lightTile; math.Abs(got-want) > 1e-9 {
		t.Fatalf("unit radius %v want %v", got, want)
	}
	if got, want := lightRadius(st), 6+8.75*lightTile; math.Abs(got-want) > 1e-9 {
		t.Fatalf("structure radius %v want %v", got, want)
	}
}

func TestLightSunThreshold(t *testing.T) {
	// dn where the sun-facing factor is exactly lightSunOff or more: off.
	for dn := -1.0; dn <= 1; dn += 0.01 {
		sunlit := smoothstep(lightDarkLo, lightDarkHi, dn)
		got := lightIntensity(dn)
		if sunlit >= lightSunOff && got != 0 {
			t.Fatalf("dn %v: sunlit %v >= 50%% must be off, got %v", dn, sunlit, got)
		}
		if sunlit < lightSunOff*0.9 && got <= 0 {
			t.Fatalf("dn %v: below the threshold lights must be on", dn)
		}
		if d := lightIntensity(dn+0.01) - got; d > 1e-12 || -d > 0.01*lightPeak*20 {
			t.Fatalf("dn %v: intensity pops (step %v)", dn, d)
		}
	}
}

func TestSunPeakScale(t *testing.T) {
	if sunPeakScale != 0.95 || lightExposure != 1.05 {
		t.Fatal("lit side is trimmed 5%, exposure unchanged")
	}
	if !strings.Contains(litFS, "0.950 * diffuse") {
		t.Fatal("shader must apply the sun peak scale")
	}
}

func TestRallyArcStaysAboveTerrain(t *testing.T) {
	from, to := mathx.V3(500, 0, 0), mathx.V3(0, 500, 0)
	pts := rallyArc(nil, bumpySurface, from, to)
	if len(pts) < 10 {
		t.Fatalf("too few samples: %d", len(pts))
	}
	for _, p := range pts {
		surf, _, _ := bumpySurface(p)
		if p.Len() < surf.Len() {
			t.Fatalf("sample %v under the terrain", p)
		}
	}
}
