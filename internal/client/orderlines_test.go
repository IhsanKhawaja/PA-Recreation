package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// bumpySurface is a test surfaceFunc: a sphere of radius 500 with hills up
// to ±20, normal = the radial direction.
func bumpySurface(dir mathx.Vec3) (mathx.Vec3, mathx.Vec3, bool) {
	d := dir.Norm()
	r := 500 + 20*math.Sin(7*d.X)*math.Cos(5*d.Y+3*d.Z)
	return d.Scale(r), d, true
}

func TestArcPointsHugTheSurface(t *testing.T) {
	cases := []struct{ from, to mathx.Vec3 }{
		{mathx.V3(500, 0, 0), mathx.V3(0, 500, 0)},       // quarter of the planet
		{mathx.V3(0, 0, 500), mathx.V3(10, 0, 499.9)},    // short
		{mathx.V3(500, 0, 0), mathx.V3(-500, 0.001, 0)},  // nearly antipodal
		{mathx.V3(300, 400, 0), mathx.V3(300, 400, 0.5)}, // shorter than a step
	}
	for _, c := range cases {
		pts := arcPoints(nil, bumpySurface, c.from, c.to)
		if len(pts) < 2 {
			t.Fatalf("%v -> %v: %d points, want >= 2", c.from, c.to, len(pts))
		}
		if want := projectPoint(bumpySurface, c.from); !pts[0].ApproxEq(want, 1e-9) {
			t.Errorf("first point %v, want %v", pts[0], want)
		}
		if want := projectPoint(bumpySurface, c.to); !pts[len(pts)-1].ApproxEq(want, 1e-9) {
			t.Errorf("last point %v, want %v", pts[len(pts)-1], want)
		}
		for i, p := range pts {
			ground, _, _ := bumpySurface(p)
			if h := p.Len() - ground.Len(); h < decalLift-1e-9 || h > decalLift+1e-9 {
				t.Fatalf("point %d is %.4f above the terrain, want %.2f", i, h, decalLift)
			}
			if i > 0 {
				// Samples are densely spaced along the arc, and the chord
				// between two neighbors stays above the terrain too: the line
				// never cuts into the planet.
				// (Very long arcs are capped at orderArcMaxPoints samples.)
				limit := max(orderArcStep, c.from.AngleTo(c.to)*500/float64(orderArcMaxPoints-1))
				if a := p.AngleTo(pts[i-1]) * 500; a > limit*1.001 {
					t.Fatalf("points %d-%d are %.2f apart along the surface", i-1, i, a)
				}
				mid := p.Add(pts[i-1]).Scale(0.5)
				if g, _, _ := bumpySurface(mid); mid.Len() <= g.Len() {
					t.Fatalf("chord %d-%d dips below the terrain", i-1, i)
				}
			}
		}
	}
}

func TestArcPointsWithoutTerrain(t *testing.T) {
	pts := arcPoints(nil, nil, mathx.V3(100, 0, 0), mathx.V3(0, 120, 0))
	for i, p := range pts {
		if r := p.Len(); r < 100-1e-9 || r > 120+1e-9 {
			t.Fatalf("point %d at radius %.2f, want between 100 and 120", i, r)
		}
	}
}

func TestOrderColor(t *testing.T) {
	for k, want := range map[protocol.OrderKind]struct {
		col rl.Color
		ok  bool
	}{
		protocol.OrderMove:       {orderMoveColor, true},
		protocol.OrderAttack:     {orderAttackColor, true},
		protocol.OrderAttackMove: {orderAttackColor, true},
		protocol.OrderEngage:     {orderAttackColor, true},
		protocol.OrderFollow:     {orderFollowColor, true},
		protocol.OrderAssist:     {orderFollowColor, true},
		protocol.OrderBuild:      {rl.Color{}, false}, // V3
		protocol.OrderNone:       {rl.Color{}, false},
	} {
		c, ok := orderColor(k)
		if ok != want.ok || (ok && c != want.col) {
			t.Errorf("orderColor(%v) = %v, %v; want %v, %v", k, c, ok, want.col, want.ok)
		}
	}
	l := orderLineColor(orderMoveColor)
	if l.G >= orderMoveColor.G || l.G == 0 || l.A != orderMoveColor.A {
		t.Errorf("line color %v is not a darker shade of %v", l, orderMoveColor)
	}
}

func TestOrderLinesShown(t *testing.T) {
	cases := []struct {
		mode          string
		own, selected bool
		want          bool
	}{
		{orderLinesOn, true, false, true},
		{orderLinesOn, true, true, true},
		{orderLinesOn, false, true, false}, // never for enemy units
		{orderLinesSelected, true, true, true},
		{orderLinesSelected, true, false, false},
		{orderLinesSelected, false, true, false},
		{orderLinesOff, true, true, false},
		{"", true, true, false},
	}
	for _, c := range cases {
		if got := orderLinesShown(c.mode, c.own, c.selected); got != c.want {
			t.Errorf("orderLinesShown(%q, own=%v, sel=%v) = %v, want %v", c.mode, c.own, c.selected, got, c.want)
		}
	}
}

func TestOrderChainShiftQueue(t *testing.T) {
	start := mathx.V3(500, 0, 0)
	wps := []mathx.Vec3{mathx.V3(499, 30, 0), mathx.V3(498, 30, 40), mathx.V3(497, 0, 50), mathx.V3(499, -20, 10)}
	var q []protocol.OrderState
	for _, p := range wps {
		q = append(q, protocol.OrderState{Kind: protocol.OrderMove, Body: 1, Pos: p})
	}
	legs := orderChain(nil, start, start, 1, q, nil)
	if len(legs) != 4 {
		t.Fatalf("%d legs, want 4", len(legs))
	}
	prev := start
	for i, l := range legs {
		if l.from != prev || l.to != wps[i] || !l.line || l.color != orderMoveColor {
			t.Errorf("leg %d = %+v, want %v -> %v green with a line", i, l, prev, wps[i])
		}
		prev = wps[i]
	}
	// The first waypoint reached: the snapshot drops it, and the chain
	// starts at the unit again.
	legs = orderChain(nil, wps[0], wps[0], 1, q[1:], nil)
	if len(legs) != 3 || legs[0].from != wps[0] || legs[0].to != wps[1] {
		t.Errorf("after reaching waypoint 1: %+v", legs)
	}
}

func TestOrderChainKinds(t *testing.T) {
	start, self := mathx.V3(500, 0, 0), mathx.V3(500, 0.5, 0)
	site := mathx.V3(490, 50, 0)
	enemy := mathx.V3(480, 0, 60)
	snapPos := mathx.V3(470, 40, 60)
	q := []protocol.OrderState{
		{Kind: protocol.OrderBuild, Body: 1, Pos: site, Def: "energy_plant"},
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(495, 50, 20)},
		{Kind: protocol.OrderAttack, Body: 1, Pos: enemy, Target: 9},    // target drawn on this body
		{Kind: protocol.OrderAttack, Body: 1, Pos: self, Target: 10},    // hidden or gone target (fog): Pos is the unit's own
		{Kind: protocol.OrderAttack, Body: 1, Pos: snapPos, Target: 12}, // target not drawn here: the snapshot Pos
		{Kind: protocol.OrderFollow, Body: 1, Pos: mathx.V3(470, 0, 80), Target: 11},
		{Kind: protocol.OrderMove, Body: 2, Pos: mathx.V3(10, 0, 0)}, // another body: chain ends
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(1, 2, 3)},
	}
	drawn := mathx.V3(470, 1, 80) // follow target's interpolated position
	targetPos := func(id protocol.EntityID) (mathx.Vec3, bool) {
		switch id {
		case 9:
			return enemy, true
		case 11:
			return drawn, true
		}
		return mathx.Vec3{}, false
	}
	legs := orderChain(nil, start, self, 1, q, targetPos)
	if len(legs) != 4 {
		t.Fatalf("%d legs, want 4 (move, attack, attack, follow): %+v", len(legs), legs)
	}
	if legs[0].from != site || legs[0].color != orderMoveColor {
		t.Errorf("move after a build should start at the site, green: %+v", legs[0])
	}
	if legs[1].to != enemy || legs[1].color != orderAttackColor {
		t.Errorf("attack leg: %+v", legs[1])
	}
	if legs[2].from != enemy || legs[2].to != snapPos || legs[2].color != orderAttackColor {
		t.Errorf("attack on a target not drawn here should end at the snapshot Pos: %+v", legs[2])
	}
	if legs[3].from != snapPos || legs[3].to != drawn || legs[3].color != orderFollowColor {
		t.Errorf("follow leg should end at the leader as drawn: %+v", legs[3])
	}
	for i, l := range legs {
		if l.to == self || l.to == start {
			t.Errorf("leg %d ends on the unit itself: %+v", i, l)
		}
	}
}

func TestOrderChainZeroLength(t *testing.T) {
	start := mathx.V3(500, 0, 0)
	q := []protocol.OrderState{
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(500, 0.1, 0)}, // standing on its destination
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(500, 0.1, 0)}, // the same point queued twice
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(490, 60, 0)},
	}
	legs := orderChain(nil, start, start, 1, q, nil)
	if len(legs) != 3 {
		t.Fatalf("%d legs, want 3", len(legs))
	}
	if legs[0].line || legs[1].line || !legs[2].line {
		t.Errorf("zero-length legs must be marker-only: %+v", legs)
	}
	// An empty queue draws nothing.
	if legs := orderChain(nil, start, start, 1, nil, nil); len(legs) != 0 {
		t.Errorf("idle unit: %+v", legs)
	}
	// A zero-length arc still yields a degenerate-free line request: arc
	// is never called for it, but arcPoints itself must not produce NaN.
	for _, p := range arcPoints(nil, bumpySurface, start, start) {
		if math.IsNaN(p.X + p.Y + p.Z) {
			t.Fatal("NaN in a zero-length arc")
		}
	}
}

func TestDecalArcTriangles(t *testing.T) {
	var b decalBatch
	origin := mathx.V3(1000, 0, 0)
	b.arc(bumpySurface, origin, mathx.V3(500, 0, 0), mathx.V3(0, 500, 0), 1, orderMoveColor)
	if len(b.verts) == 0 || len(b.verts)%6 != 0 || len(b.verts) != len(b.cols) {
		t.Fatalf("%d verts, %d colors", len(b.verts), len(b.cols))
	}
	for i, v := range b.verts {
		local := v.Sub(origin)
		ground, _, _ := bumpySurface(local)
		if math.IsNaN(v.X+v.Y+v.Z) || local.Len() < ground.Len() {
			t.Fatalf("vertex %d below the terrain or NaN: %v", i, v)
		}
	}
	n := len(b.verts)
	b.arc(bumpySurface, origin, mathx.V3(500, 0, 0), mathx.V3(500, 0, 0), 1, orderMoveColor)
	for _, v := range b.verts[n:] {
		if math.IsNaN(v.X + v.Y + v.Z) {
			t.Fatal("NaN in a zero-length arc ribbon")
		}
	}
}

// BenchmarkOrderLines builds the batch for 60 units with 3 queued moves each
// across ~150 planet units (the V2 stress case), without drawing.
func BenchmarkOrderLines(b *testing.B) {
	var batch decalBatch
	var legs []orderLeg
	q := []protocol.OrderState{
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(480, 140, 0)},
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(470, 140, 90)},
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(490, 0, 100)},
	}
	for b.Loop() {
		batch.reset()
		for i := range 60 {
			start := mathx.V3(500, float64(i), 0)
			legs = orderChain(legs[:0], start, start, 1, q, nil)
			for _, l := range legs {
				batch.arc(bumpySurface, mathx.Vec3{}, l.from, l.to, 1, orderMoveColor)
				batch.ring(bumpySurface, mathx.Vec3{}, l.to, orderMarkerRadius, 0.6, orderMarkerN, l.color)
			}
		}
	}
}

// Several patrols are a route: the lines go round it, back to the first stop.
func TestPatrolRouteIsClosed(t *testing.T) {
	stop := func(x, z float64) protocol.OrderState {
		return protocol.OrderState{Kind: protocol.OrderPatrol, Body: 1, Pos: mathx.V3(x, 100, z).Norm().Scale(100), Radius: 5}
	}
	me := mathx.V3(0, 100, 0)
	q := []protocol.OrderState{stop(40, 0), stop(40, 40), stop(0, 40)}
	legs := orderChain(nil, me, me, 1, q, nil)
	if len(legs) != 4 || legs[3].from != q[2].Pos || legs[3].to != q[0].Pos || !legs[3].line {
		t.Fatalf("legs %+v", legs)
	}
	if legs := orderChain(nil, me, me, 1, q[:1], nil); len(legs) != 1 {
		t.Fatalf("one patrol is no route: %+v", legs)
	}
	if legs := orderChain(nil, me, me, 1, append(q, protocol.OrderState{Kind: protocol.OrderMove, Body: 1, Pos: me}), nil); len(legs) != 4 {
		t.Fatalf("a route with something behind it: %+v", legs)
	}
}
