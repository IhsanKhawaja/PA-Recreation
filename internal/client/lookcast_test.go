package client

import (
	"math/rand/v2"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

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

// The wide shadow map lasts one more frame while the camera is calm, and goes
// along with its planet.
func TestFarShadowsLastTwoFrames(t *testing.T) {
	sun, planet := mathx.V3(0.3, 0.8, 0.5).Norm(), mathx.V3(2000, 0, 500)
	at := func(planet mathx.Vec3, x, dist float64) sunMaps {
		return newSunMaps(sun, planet, planet.Add(mathx.V3(x, 500, 0)), dist)
	}
	var f farShadows
	first := at(planet, 0, 100)
	if f.keep(&first, 1, planet) {
		t.Fatal("there is no map yet")
	}
	f.took(first, 1, planet, rl.MatrixIdentity())
	moved := planet.Add(mathx.V3(7, 0, -3))
	next := at(moved, 0.5, 100)
	if !f.keep(&next, 1, moved) {
		t.Fatal("a calm frame draws it again")
	}
	if d := next.wide.center.Dist(first.wide.center.Add(mathx.V3(7, 0, -3))); d > 1e-9 {
		t.Errorf("it is %.3f away from its planet", d)
	}
	if p := rl.Vector3Transform(rl.NewVector3(17, 1, 2), f.vp); p.X != 10 || p.Y != 1 || p.Z != 5 {
		t.Errorf("a point that moved with the planet is looked up at %v", p)
	}
	third := at(moved, 1, 100)
	if f.keep(&third, 1, moved) {
		t.Error("it is used for a third frame")
	}
	for name, c := range map[string]struct {
		m    sunMaps
		body protocol.BodyID
	}{"after a jump": {at(planet, 60, 100), 1}, "after zooming": {at(planet, 0, 120), 1}, "on another planet": {at(planet, 0, 100), 2}} {
		f.took(first, 1, planet, rl.MatrixIdentity())
		if f.keep(&c.m, c.body, planet) {
			t.Errorf("it is kept %s", name)
		}
	}
}

// Units out of view stay out of the drawing, however often a frame looks: the
// models are drawn unless they are tiny.
func TestUnseenStaysUnseen(t *testing.T) {
	a := &App{units: make([]unitView, 3)}
	a.units[1].off = true
	for range 2 {
		a.markTinyModels()
		if a.units[0].tiny || !a.units[1].tiny || a.units[2].tiny {
			t.Fatalf("drawn: %v %v %v, want only the second left out", !a.units[0].tiny, !a.units[1].tiny, !a.units[2].tiny)
		}
	}
}

// Low's one shadow map covers more than High's tight one, and what stands in the
// middle of the view.
func TestLowSunMap(t *testing.T) {
	old := shadowTexels
	shadowTexels = lowTexels
	defer func() { shadowTexels = old }()
	planet, focus := mathx.V3(900, 0, 40), mathx.V3(900, 500, 40)
	for _, dist := range []float64{10, 60, 200, 900} {
		s := lowSunMap(mathx.V3(1, 2, 0).Norm(), planet, focus, dist)
		if s.near.half < newSunMaps(s.to, planet, focus, dist).near.half {
			t.Errorf("at %v: only %v wide", dist, s.near.half)
		}
		if !s.near.holds(&s, focus, 0) || s.near.off(&s, focus) > s.near.texel() {
			t.Errorf("at %v: the focus is %v off the middle", dist, s.near.off(&s, focus))
		}
	}
}

// Without detailed models a shadow is flattened on a plane, but not where that
// would hang over an edge.
func TestUneven(t *testing.T) {
	info := *defInfo(defs.BotTitan)
	at := mathx.V3(0, 500, 0)
	v := makeView(protocol.UnitState{ID: 1, Def: info.ID, Body: 1, Pos: at, Built: 1, Health: 1, MaxHealth: 1}, info, at, at, mathx.V3(0, 0, 1))
	flat := func(p mathx.Vec3) (float64, bool) { return 500, true }
	cliff := func(p mathx.Vec3) (float64, bool) {
		if p.X > 0.02 {
			return 485, true
		}
		return 500, true
	}
	if uneven(&v, at, at.Norm(), flat) {
		t.Error("flat ground is uneven")
	}
	if !uneven(&v, at, at.Norm(), cliff) {
		t.Error("the edge of a cliff is even")
	}
}
