package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// beamTestView places a finished unit of def on a radius-100 planet.
func beamTestView(id protocol.EntityID, def protocol.DefID, body protocol.BodyID, dir mathx.Vec3, building protocol.EntityID) unitView {
	u := protocol.UnitState{ID: id, Def: def, Owner: 1, Body: body, Built: 1, Building: building}
	local := dir.Norm().Scale(100)
	return makeView(u, protocol.DefInfo{Radius: 6}, local, local, mathx.V3(0, 0, 1).ProjectOnPlane(dir.Norm()).Norm())
}

func countNozzles(def protocol.DefID) int {
	n := 0
	for _, p := range modelParts[def] {
		if p.color == colBuild {
			n++
		}
	}
	return n
}

func TestBeamFor(t *testing.T) {
	up := mathx.V3(0, 1, 0)
	site := beamTestView(10, "bot_factory", 1, mathx.V3(0.1, 1, 0), 0)
	moonSite := beamTestView(11, "bot_factory", 2, mathx.V3(0.1, 1, 0), 0)
	producing := beamTestView(12, "bot_factory", 1, mathx.V3(-0.1, 1, 0), 12)
	views := map[protocol.EntityID]*unitView{10: &site, 11: &moonSite, 12: &producing}
	buildPoint := producing.xform.apply(factoryBuildPoint(producing.model))
	find := func(id protocol.EntityID) (*unitView, bool) { v, ok := views[id]; return v, ok }

	tests := []struct {
		name    string
		builder unitView
		want    int        // beams
		to      mathx.Vec3 // expected end point (zero = don't check)
	}{
		{"idle builder", beamTestView(1, "commander", 1, up, 0), 0, mathx.Vec3{}},
		{"commander on a site", beamTestView(1, "commander", 1, up, 10), countNozzles("commander"), site.center},
		{"fabricator: one beam per nozzle", beamTestView(2, "bot_fabricator", 1, up, 10), countNozzles("bot_fabricator"), site.center},
		{"target not drawn", beamTestView(1, "commander", 1, up, 99), 0, mathx.Vec3{}},
		{"target on another body", beamTestView(1, "commander", 1, up, 11), 0, mathx.Vec3{}},
		{"assisting a producing factory: to its build point", beamTestView(2, "bot_fabricator", 1, up, 12), countNozzles("bot_fabricator"), buildPoint},
		{"factory producing", beamTestView(5, "bot_factory", 1, up, 5), countNozzles("bot_factory"), mathx.Vec3{}},
		{"no nozzles: one beam from the top", beamTestView(3, "bot_raider", 1, up, 10), 1, site.center},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := beamFor(nil, &tc.builder, find)
			if len(got) != tc.want {
				t.Fatalf("got %d beams, want %d", len(got), tc.want)
			}
			for _, b := range got {
				if b.owner != tc.builder.state.Owner {
					t.Errorf("owner %d, want %d", b.owner, tc.builder.state.Owner)
				}
				if tc.to != (mathx.Vec3{}) && b.to.Dist(tc.to) > 1e-9 {
					t.Errorf("beam ends at %v, want %v", b.to, tc.to)
				}
				// The nozzle is on the builder: within its model's reach.
				if d := b.from.Dist(tc.builder.ground); d > 6*2.5*max(1, visualScale[tc.builder.state.Def]) {
					t.Errorf("beam starts %.1f from the builder", d)
				}
			}
		})
	}

	// A producing factory beams to a point in front of it, near the ground.
	f := beamTestView(5, "bot_factory", 1, up, 5)
	b := beamFor(nil, &f, find)[0]
	fwd := f.xform.Z.Norm()
	if ahead := b.to.Sub(f.ground).Dot(fwd); ahead <= f.model.hi.Z*6 {
		t.Errorf("factory build point %.1f ahead, want past the model front %.1f", ahead, f.model.hi.Z*6)
	}
	// Appends to dst.
	if got := beamFor(make([]beam, 2), &f, find); len(got) != 2+countNozzles("bot_factory") {
		t.Errorf("beamFor did not append: %d", len(got))
	}
}

func TestBeamIntensity(t *testing.T) {
	ts := []float64{0, 0.013, 0.05, 0.1, 0.37, 1.234, 10.5}
	tests := []struct {
		name   string
		eff    float64
		lo, hi float64 // bounds for every t
		steady bool    // same value for every t
	}{
		{"full", 1, 1, 1, true},
		{"over 1 counts as full", 1.5, 1, 1, true},
		{"NaN counts as full", math.NaN(), 1, 1, true},
		{"slightly throttled is weaker", 0.99, 0, beamThrottled, false},
		{"half", 0.5, 0.05, beamThrottled, false},
		{"stalled", 0, 0.01, beamThrottled, false},
		{"negative clamps to 0", -1, 0.01, beamThrottled, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first := beamIntensity(tc.eff, ts[0])
			varies := false
			for _, tm := range ts {
				k := beamIntensity(tc.eff, tm)
				if k < tc.lo || k > tc.hi {
					t.Errorf("t=%v: %v outside [%v, %v]", tm, k, tc.lo, tc.hi)
				}
				if k != beamIntensity(tc.eff, tm) {
					t.Errorf("t=%v: not deterministic", tm)
				}
				if k != first {
					varies = true
				}
			}
			if tc.steady == varies {
				t.Errorf("flicker = %v, want %v", varies, !tc.steady)
			}
		})
	}
	// Lower efficiency is weaker on average.
	avg := func(eff float64) float64 {
		s := 0.0
		for i := range 1000 {
			s += beamIntensity(eff, float64(i)*0.0137)
		}
		return s / 1000
	}
	if a, b, c := avg(0.9), avg(0.5), avg(0.1); !(a > b && b > c) {
		t.Errorf("average intensity not monotonic: 0.9→%.3f 0.5→%.3f 0.1→%.3f", a, b, c)
	}
}

func TestPlayerEfficiency(t *testing.T) {
	s := protocol.Snapshot{Players: []protocol.PlayerState{
		{ID: 1, Metal: protocol.Resource{Efficiency: 0.4}, Energy: protocol.Resource{Efficiency: 0.9}},
		{ID: 2, Metal: protocol.Resource{Efficiency: 1}, Energy: protocol.Resource{Efficiency: 0.2}},
	}}
	for _, tc := range []struct {
		p    protocol.PlayerID
		want float64
	}{{1, 0.4}, {2, 0.2}, {3, 1}} {
		if got := playerEfficiency(s, tc.p); got != tc.want {
			t.Errorf("player %d: %v, want %v", tc.p, got, tc.want)
		}
	}
}

func TestBeamTransform(t *testing.T) {
	from, to := mathx.V3(1, 2, 3), mathx.V3(4, 6, 3)
	a := beamTransform(from, to, 0.5)
	if a.apply(mathx.Vec3{}).Dist(from) > 1e-9 || a.apply(mathx.V3(0, 1, 0)).Dist(to) > 1e-9 {
		t.Errorf("cylinder axis does not span from -> to")
	}
	if r := a.applyDir(mathx.V3(1, 0, 0)).Len(); math.Abs(r-0.5) > 1e-9 {
		t.Errorf("radius %v, want 0.5", r)
	}
	if d := a.applyDir(mathx.V3(1, 0, 0)).Dot(to.Sub(from)); math.Abs(d) > 1e-9 {
		t.Errorf("radius axis not perpendicular to the beam")
	}
}
