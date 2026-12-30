package client

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

var tripCatalog = map[protocol.DefID]protocol.DefInfo{
	"sat":   {ID: "sat", Name: "Hawk", Kind: protocol.DefUnit, Layer: protocol.LayerOrbital, CanTransfer: true},
	"stork": {ID: "stork", Name: "Stork", Kind: protocol.DefUnit, Layer: protocol.LayerOrbital, CanTransfer: true, Carries: 10},
	"tank":  {ID: "tank", Name: "Tank", Kind: protocol.DefUnit, Layer: protocol.LayerLand},
}

// tripUnits is n ships of owner on their way to a body, step apart from at on.
func tripUnits(first protocol.EntityID, n int, owner protocol.PlayerID, to protocol.BodyID, at mathx.Vec3, step float64) (out []protocol.UnitState) {
	for i := range n {
		out = append(out, protocol.UnitState{ID: first + protocol.EntityID(i), Def: "sat", Owner: owner, Built: 1, Bound: to, Left: 1, Eta: 100 + i,
			Pos: at.Add(mathx.V3(float64(i)*step, 0, 0)), Forward: mathx.V3(1, 0, 0)})
	}
	return out
}

func tripBodies() []protocol.BodyState {
	return []protocol.BodyState{{ID: 1, Radius: 600}, {ID: 2, Parent: 1, Radius: 250}, {ID: 3, Parent: 1, Radius: 250}}
}

// Ships that fly together are one trip, the others their own, and what is aboard a
// transport or on a planet none.
func TestTripsOf(t *testing.T) {
	var units []protocol.UnitState
	units = append(units, tripUnits(1, 5, 1, 2, mathx.V3(1000, 0, 0), 30)...)
	units = append(units, tripUnits(10, 2, 1, 2, mathx.V3(9000, 0, 0), 30)...) // far behind
	units = append(units, tripUnits(20, 2, 1, 3, mathx.V3(1000, 0, 0), 30)...) // elsewhere
	units = append(units, tripUnits(30, 1, 2, 2, mathx.V3(1000, 0, 0), 30)...) // somebody else's
	units = append(units, protocol.UnitState{ID: 40, Def: "tank", Owner: 1, Aboard: 1}, protocol.UnitState{ID: 41, Def: "sat", Owner: 1, Body: 1})
	all := tripsOf(units)
	if len(all) != 4 {
		t.Fatalf("%d trips: %+v", len(all), all)
	}
	s := &protocol.Snapshot{Units: units, Bodies: tripBodies()}
	if got := tripText(&all[0], s, tripCatalog, 20); len(all[0].ships) != 5 || got != "5 × Hawk to moon 2, 6 s" {
		t.Errorf("%q", got)
	}
	units[1].Def = "stork"
	if got := shipsText(&all[0], s, tripCatalog); got != "5 ships" {
		t.Errorf("%q", got)
	}
	if got := shipsText(&all[3], s, tripCatalog); got != "Hawk" {
		t.Errorf("%q", got)
	}
	// Hundreds are one trip, with a few lines spread over it.
	many := tripsOf(tripUnits(1, 500, 1, 2, mathx.Vec3{}, 8))
	n := 0
	for k := range 500 {
		if lined(k, 500, tripLines) {
			n++
		}
	}
	if len(many) != 1 || len(many[0].ships) != 500 || n < tripLines/2 || n > tripLines {
		t.Errorf("%d trips, %d lines", len(many), n)
	}
}

// The line ahead of a ship ends over its goal and never leads through a planet.
func TestWayAhead(t *testing.T) {
	all := []flight.Sphere{{R: 700}, {At: mathx.V3(2500, 0, 0), R: 330}}
	from := mathx.V3(-700, 0, 0)
	aim := all[1].At.Add(mathx.V3(330, 0, 0)) // from the far side to the far side
	way := wayAhead(nil, from, flight.Leave(mathx.Vec3{}, from, aim), mathx.V3(1, 0, 0), all[1], all)
	if end := way[len(way)-1]; end.Dist(aim) > 1 || len(way) >= wayPoints {
		t.Fatalf("ends %.0f away after %d points", end.Dist(aim), len(way))
	}
	for i, p := range way {
		for _, b := range all {
			if p.Dist(b.At) < b.R-1e-6 {
				t.Errorf("point %d is inside a planet", i)
			}
		}
	}
	if up := upright(mathx.V3(700, 0, 0), mathx.V3(0, 1, 0), all); up.Dot(mathx.V3(1, 0, 0)) < 0.99 {
		t.Errorf("up is %v over the planet", up)
	}
}

// Enemies on their way to a planet where the player has something raise a warning, once,
// and again when many more come. Their own ships and trips elsewhere don't.
func TestArrivalsWarn(t *testing.T) {
	tr := &alertTracker{}
	var said []string
	step := func(tick uint64, units ...protocol.UnitState) {
		s := &protocol.Snapshot{Tick: tick, Bodies: tripBodies(), Units: append([]protocol.UnitState{{ID: 900, Def: "tank", Owner: 1, Body: 2}}, units...)}
		tr.arrivals(s, 1, tripCatalog, func(k alertKind, text string, u protocol.UnitState) {
			if k != alertComing || u.Bound != 2 {
				t.Errorf("kind %d for body %d", k, u.Bound)
			}
			said = append(said, text)
		})
	}
	step(1, tripUnits(1, 3, 1, 2, mathx.Vec3{}, 10)...)
	step(2, tripUnits(1, 3, 2, 3, mathx.Vec3{}, 10)...)
	if len(said) != 0 {
		t.Fatalf("said %q", said)
	}
	three := tripUnits(1, 3, 2, 2, mathx.Vec3{}, 10)
	step(3, three...)
	step(4, three...)
	step(5, tripUnits(1, 4, 2, 2, mathx.Vec3{}, 10)...)
	if want := []string{"Enemy on the way to moon 2: 3 × Hawk"}; !slices.Equal(said, want) {
		t.Fatalf("said %q", said)
	}
	step(6, tripUnits(1, 9, 2, 2, mathx.Vec3{}, 10)...)
	if len(said) != 2 || !strings.Contains(said[1], "9 × Hawk") {
		t.Errorf("said %q", said)
	}
	step(7)
	step(7 + 2*comingQuiet)
	step(8+2*comingQuiet, three...)
	if len(said) != 3 {
		t.Errorf("the next ones, much later: said %q", said)
	}
	if _, ok := attackCommand(1, selection{900}, three[0]); ok {
		t.Error("an order to attack what is between two planets")
	}
	if eta := firstThere(&protocol.Snapshot{Units: three}, 2, 1); eta != 100 {
		t.Errorf("the first is there in %d ticks", eta)
	}
}

// A ship is drawn turning from the way it stood to the way it flies.
func TestShipsTurnSmoothly(t *testing.T) {
	var p tripPaint
	was, fwd := mathx.V3(1, 0, 0), mathx.V3(0, 0, 1)
	last := p.turnTo(7, was, fwd, 10)
	if last.AngleTo(was) > 1e-6 {
		t.Fatalf("begins at %v", last)
	}
	for i := 1; i <= 120; i++ {
		d := p.turnTo(7, was, fwd, 10+float64(i)/60)
		if a := d.AngleTo(last); a > 1.01*shipTurnRate/60 {
			t.Fatalf("%.3f in one frame", a)
		}
		last = d
	}
	if last.AngleTo(fwd) > 1e-6 || math.Abs(last.Len()-1) > 1e-6 {
		t.Errorf("ends at %v", last)
	}
	if d := p.turnTo(7, was, fwd, 3); d.AngleTo(was) > 1e-6 {
		t.Error("a recording went back to where it left, and it doesn't stand there")
	}
}

// With Shift, orders for the planet that ships will be on by then go behind the trip, and
// the trip itself is not ordered twice. Orders on the way are for when they are there.
func TestOrdersForTheOtherPlanet(t *testing.T) {
	units := []protocol.UnitState{
		{ID: 1, Def: "sat", Owner: 1, Body: 1, Built: 1},
		{ID: 2, Def: "sat", Owner: 1, Body: 1, Built: 1, OrderQueue: []protocol.OrderState{{Kind: protocol.OrderTransfer, Body: 2, Pos: mathx.V3(1, 0, 0)}}},
		{ID: 3, Def: "stork", Owner: 1, Bound: 2, Built: 1, Cargo: 4},
	}
	sel := selection{1, 2, 3}
	if ids := transferUnits(sel, units, tripCatalog, 2, true); !slices.Equal(ids, []protocol.EntityID{1}) {
		t.Errorf("with Shift %v leave", ids)
	}
	if ids := transferUnits(sel, units, tripCatalog, 2, false); !slices.Equal(ids, []protocol.EntityID{1, 2}) {
		t.Errorf("without, %v leave", ids)
	}
	kind, cmds := rightClickCommands(1, sel, units, tripCatalog, rightClickTarget{ground: true, body: 2, pos: mathx.V3(250, 0, 0)}, false, true)
	if kind != rcUnload || len(cmds) != 2 || cmds[0].Kind != protocol.CmdUnload || !slices.Equal(cmds[0].Units, []protocol.EntityID{3}) {
		t.Fatalf("%v %+v", kind, cmds)
	}
	if got := without(cmds, []protocol.EntityID{1}); len(got) != 2 || !slices.Equal(got[1].Units, []protocol.EntityID{2}) || len(cmds[1].Units) != 2 {
		t.Errorf("without the one that leaves: %+v", got)
	}
	if got := without(cmds, []protocol.EntityID{1, 2}); len(got) != 1 {
		t.Errorf("a command for nobody: %+v", got)
	}
	if aheadHint(sel, units, 2) == "" || aheadHint(sel, units, 3) != "" || aheadHint(selection{1}, units, 2) != "" {
		t.Error("the hint at the cursor")
	}
}

// The order lines go on over the other planet, from where the ship comes out.
func TestOrderPartsOverTrips(t *testing.T) {
	radius := func(id protocol.BodyID) float64 { return float64(id) * 100 }
	q := []protocol.OrderState{
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(0, 100, 0)},
		{Kind: protocol.OrderTransfer, Body: 2, Pos: mathx.V3(1, 0, 0)},
		{Kind: protocol.OrderMove, Body: 2, Pos: mathx.V3(0, 200, 0)},
	}
	start := mathx.V3(100, 0, 0)
	parts := orderParts(nil, &protocol.UnitState{Body: 1}, start, q, radius)
	if len(parts) != 2 || parts[0].body != 1 || parts[0].start != start || len(parts[0].q) != 1 || parts[1].body != 2 || parts[1].start != mathx.V3(200, 0, 0) || len(parts[1].q) != 1 {
		t.Fatalf("%+v", parts)
	}
	if legs := orderChain(nil, parts[1].start, mathx.Vec3{}, 2, parts[1].q, nil); len(legs) != 1 || !legs[0].line {
		t.Errorf("%+v", legs)
	}
	parts = orderParts(nil, &protocol.UnitState{Bound: 2, BoundAt: mathx.V3(0, 0, 1)}, start, q[2:], radius)
	if len(parts) != 1 || parts[0].body != 2 || parts[0].start != mathx.V3(0, 0, 200) {
		t.Errorf("on its way: %+v", parts)
	}
}

// An enemy ship that comes out where nobody looks is gone from the picture, not shot
// down; one that is gone from over a planet in sight was.
func TestShipOutOfSightIsNoWreck(t *testing.T) {
	way := tripUnits(1, 1, 2, 2, mathx.Vec3{}, 0)[0]
	over := protocol.UnitState{ID: 2, Def: "sat", Owner: 2, Body: 1, Built: 1, Health: 100, MaxHealth: 100}
	if !leftWhole(&way, nil, tripCatalog) || leftWhole(&over, nil, tripCatalog) {
		t.Error("the wrong one was shot down")
	}
}

// 500 ships at once are a usual sight.
func BenchmarkTrips(b *testing.B) {
	units := tripUnits(1, 500, 1, 2, mathx.Vec3{}, 8)
	all := []flight.Sphere{{R: 700}, {At: mathx.V3(9000, 0, 0), R: 330}, {At: mathx.V3(0, 9000, 0), R: 330}, {At: mathx.V3(0, 0, 9000), R: 330}}
	b.Run("group", func(b *testing.B) {
		for b.Loop() {
			tripsOf(units)
		}
	})
	b.Run("lines", func(b *testing.B) {
		var pts []mathx.Vec3
		for b.Loop() {
			for range tripLines {
				pts = wayAhead(pts[:0], mathx.V3(-700, 0, 0), mathx.V3(0, 0, 1), mathx.V3(1, 0, 0), all[1], all)
			}
		}
	})
	b.Run("turn", func(b *testing.B) {
		var p tripPaint
		for i := 0; b.Loop(); i++ {
			for id := range protocol.EntityID(500) {
				p.turnTo(id, mathx.V3(1, 0, 0), mathx.V3(0, 0, 1), float64(i%60)/60)
			}
		}
	})
}
