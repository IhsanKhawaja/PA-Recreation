package client

import (
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Whatever shades a point must be in the map the shaders ask about it: the
// tight one inside its core, both in the rim where they blend, the wide one
// beyond.
func TestSunMapsHoldEveryShadow(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 9))
	around := func(r float64) mathx.Vec3 {
		return mathx.V3(rng.Float64()*2-1, rng.Float64()*2-1, rng.Float64()*2-1).Scale(r)
	}
	far := 0
	for range 200 {
		sun, planet := around(1).Norm(), around(3000)
		focus := planet.Add(around(1).Norm().Scale(500))
		s := newSunMaps(sun, planet, focus, 20+600*rng.Float64())
		if d := max(s.near.center.Sub(focus).ProjectOnPlane(sun).Len(), s.wide.center.Sub(focus).ProjectOnPlane(sun).Len()); d > 1.5*s.wide.texel() {
			t.Fatalf("the maps are %.2f off what the camera looks at", d)
		}
		for range 200 {
			// A caster of radius r at p shades points toward and away from the
			// sun, up to r beside the line through its middle.
			p, r := focus.Add(around(700)), 1+20*rng.Float64()
			at := p.Add(sun.Scale(-300 * rng.Float64())).Add(around(1).ProjectOnPlane(sun).Norm().Scale(r))
			if s.near.off(&s, at) < s.near.half && !s.near.holds(&s, p, r) {
				t.Fatalf("the tight map lacks what shades a point in it")
			}
			if s.near.off(&s, at) > sunMapCore*s.near.half && s.wide.off(&s, at) < s.wide.half {
				if far++; !s.castsFar(p, r) {
					t.Fatalf("the wide map lacks what shades a point only it knows")
				}
			}
		}
	}
	if far < 1000 {
		t.Errorf("only %d points tested the wide map", far)
	}
}

// Every part of every model that casts a shadow lies within the reach queue
// allows for, half built and finished.
func TestCastReachCoversTheModels(t *testing.T) {
	for _, info := range defs.Catalog() {
		id := info.ID
		build := lookgen.All[string(id)]
		if build == nil || info.Layer == protocol.LayerOrbital || info.Ammo { // a missile is drawn without a shadow
			continue
		}
		m := build(lookgen.LOD2).Spread(0)
		for _, built := range []float64{0.01, 1} {
			v := makeView(protocol.UnitState{Def: id, Built: built, Pos: mathx.V3(0, 500, 0)}, info, mathx.V3(0, 500, 0), mathx.V3(0, 500, 0), mathx.V3(0, 0, 1))
			f, k := v.xform, 1/buildScale(built) // full size, as queue draws it
			f.X, f.Y, f.Z = f.X.Scale(k), f.Y.Scale(k), f.Z.Scale(k)
			reach := max(v.radius, castReach*info.Radius)
			for g := range m.Groups {
				for _, p := range m.Groups[g].V {
					if g := lookgen.Group(g); g < lookgen.LegL || g == lookgen.Turret { // the others hang from another part's pivot
						if d := f.apply(p.P).Dist(v.center); d > reach {
							t.Fatalf("%s at %.0f%%: a corner is %.1f from the middle, reach %.1f", id, built*100, d, reach)
						}
					}
				}
			}
		}
	}
}
