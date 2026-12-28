package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestGatePasses(t *testing.T) {
	tank := func(id protocol.EntityID, body protocol.BodyID, x float64) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: "light_tank", Owner: 2, Layer: protocol.LayerLand, Body: body, Pos: mathx.V3(x, 500, 0)}
	}
	plane := func(x float64) protocol.UnitState {
		u := tank(9, 1, x)
		u.Layer = protocol.LayerAir
		return u
	}
	catalog := map[protocol.DefID]protocol.DefInfo{"light_tank": {Radius: 6}}
	prev := []protocol.UnitState{
		tank(1, 1, 0),  // walks on
		tank(2, 1, 0),  // to another planet
		tank(3, 1, 0),  // across this one
		tank(4, 1, 0),  // dies
		tank(6, 0, 0),  // lands from space
		tank(7, 1, 0),  // takes off
		tank(8, 1, 60), // as far as a move can be
		plane(0),
	}
	curr := []protocol.UnitState{tank(1, 1, 1), tank(2, 2, 0), tank(3, 1, 120), tank(5, 1, 300), tank(6, 1, 0), tank(7, 0, 0), tank(8, 1, 0), plane(200)}
	got := gatePasses(prev, curr, catalog, nil)
	want := []gatePass{
		{id: 2, fromBody: 1, toBody: 2, from: mathx.V3(0, 500, 0), to: mathx.V3(0, 500, 0), radius: 6, owner: 2},
		{id: 3, fromBody: 1, toBody: 1, from: mathx.V3(0, 500, 0), to: mathx.V3(120, 500, 0), radius: 6, owner: 2},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("pass %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	if got := gatePasses(nil, curr, catalog, nil); len(got) != 0 {
		t.Errorf("first snapshot: got %+v", got)
	}
}

// A unit that went through is drawn where it came out, not on its way there.
func TestPassIsNotInterpolated(t *testing.T) {
	at := func(x float64) protocol.Snapshot {
		return protocol.Snapshot{Units: []protocol.UnitState{{ID: 1, Def: "light_tank", Owner: 1, Body: 1, Built: 1, Pos: mathx.V3(x, 500, 0), Forward: mathx.V3(1, 0, 0)}}}
	}
	a := &App{cfg: Config{TickRate: 20}, prev: at(0), curr: at(2)}
	if v := a.interpolateUnits(0.5, nil)[0]; math.Abs(v.local.X-1) > 0.1 || v.speed == 0 {
		t.Errorf("a step: drawn at %v, speed %v; want halfway and moving", v.local, v.speed)
	}
	a.curr = at(120)
	if v := a.interpolateUnits(0.5, nil)[0]; math.Abs(v.local.X-120) > 2 || v.speed != 0 {
		t.Errorf("a pass: drawn at %v, speed %v; want at the far end, still", v.local, v.speed)
	}
}

// An enemy that leaves sight through its teleporter did not blow up.
func TestWentThrough(t *testing.T) {
	gate := protocol.UnitState{ID: 1, Def: "teleporter", Owner: 2, Body: 1, Built: 1, Open: true, Pos: mathx.V3(0, 500, 0)}
	u := protocol.UnitState{ID: 2, Def: "light_tank", Owner: 2, Body: 1, Layer: protocol.LayerLand, Built: 1, Health: 200, MaxHealth: 200, Pos: mathx.V3(5, 500, 0)}
	catalog := map[protocol.DefID]protocol.DefInfo{"light_tank": {Radius: 6}, "teleporter": {Radius: 15}}
	if !leftWhole(&u, []protocol.UnitState{gate}, catalog) {
		t.Error("it stood in an open teleporter: it went through")
	}
	shut, far, hurt := gate, u, u
	shut.Open, far.Pos, hurt.Health = false, mathx.V3(60, 500, 0), 20
	if leftWhole(&u, []protocol.UnitState{shut}, catalog) || leftWhole(&far, []protocol.UnitState{gate}, catalog) || leftWhole(&hurt, []protocol.UnitState{gate}, catalog) {
		t.Error("a shut gate, one far off or a wreck of a tank: it died")
	}
}

func TestWhoosh(t *testing.T) {
	s := synthWhoosh(0.7, 9)
	peak, at := 0.0, 0
	for i, v := range s {
		if math.IsNaN(v) || math.Abs(v) > 1 {
			t.Fatalf("sample %d is %v", i, v)
		}
		if math.Abs(v) > peak {
			peak, at = math.Abs(v), i
		}
	}
	if peak < 0.5 || at < len(s)/10 || at > len(s)*7/10 || math.Abs(s[0]) > 0.01 || math.Abs(s[len(s)-1]) > 0.01 {
		t.Errorf("peak %.2f at %d of %d, ends %.3f and %.3f", peak, at, len(s), s[0], s[len(s)-1])
	}
}
