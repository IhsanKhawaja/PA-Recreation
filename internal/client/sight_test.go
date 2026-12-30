package client

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A big army going one way has one line, and two armies have two.
func TestOrdersOfACrowd(t *testing.T) {
	var o orderPacker
	lines, dots := 0, 0
	for i := range 200 {
		x := float64(i % 50)
		from, to := mathx.V3(500, x, 0), mathx.V3(400, 300, x)
		if i >= 100 {
			from, to = mathx.V3(-500, x, 0), mathx.V3(-400, 300, x)
		}
		l := orderLeg{from: from, to: to, color: orderAttackColor, line: true}
		if !o.line(1, l) {
			t.Fatal("no room for it")
		}
		if o.marker(l) {
			dots++
		}
	}
	if lines = len(o.packs); lines != 2 {
		t.Errorf("%d lines", lines)
	}
	if from, to := o.packs[0].leg(); from.Dist(mathx.V3(500, 24.5, 0)) > 1e-6 || to.Dist(mathx.V3(400, 300, 24.5)) > 1e-6 {
		t.Errorf("from %v to %v", from, to)
	}
	if dots > 20 {
		t.Errorf("%d markers", dots)
	}
	// Fights they picked themselves are no orders.
	q := []protocol.OrderState{{Kind: protocol.OrderEngage}, {Kind: protocol.OrderAttackMove}, {Kind: protocol.OrderMove}}
	if got := ordersGiven(q); len(got) != 2 || got[0].Kind != protocol.OrderAttackMove || len(ordersGiven(q[:1])) != 0 {
		t.Errorf("%+v", got)
	}
}

// Units press the wrecks they stand on, not the ones far off, on another body, or
// much bigger than they are.
func TestWrecksArePressed(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{"tank": {ID: "tank", Kind: protocol.DefUnit, Radius: 6}, "tower": {ID: "tower", Kind: protocol.DefStructure, Radius: 6}}
	unit := func(def protocol.DefID, body protocol.BodyID, x float64) protocol.UnitState {
		return protocol.UnitState{Def: def, Body: body, Layer: protocol.LayerLand, Pos: mathx.V3(x, 500, 0)}
	}
	ts := noteTreads(nil, []protocol.UnitState{unit("tank", 1, 200), unit("tower", 1, 80), unit("tank", 1, -50), unit("tank", 2, 120)}, cat)
	if len(ts) != 3 {
		t.Fatalf("%d of them drive", len(ts))
	}
	for _, c := range []struct {
		x, size float64
		body    protocol.BodyID
		want    bool
	}{{200, 6, 1, true}, {212, 6, 1, true}, {220, 6, 1, false}, {-50, 3, 1, true}, {80, 6, 1, false}, {120, 6, 1, false}, {200, 6, 2, false}, {200, 30, 1, false}} {
		k := wreckView{body: c.body, ground: mathx.V3(c.x, 500, 0), size: c.size}
		if got := k.under(ts, 6); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
	k := wreckView{model: modelOf(defs.VehicleTank, protocol.ChassisBox), size: 6}
	k.xform.Y = mathx.V3(0, 6, 0)
	if k.sunk(1000) != 0 {
		t.Error("nobody stood on it")
	}
	k.pressed = 100
	was := 0.0
	for now := 100.0; now < 130; now++ {
		if d := k.sunk(now); d < was || d > 6 {
			t.Fatalf("%.2f after %.2f", d, was)
		} else {
			was = d
		}
	}
	if was < 1 {
		t.Errorf("only %.2f deep", was)
	}
}

// The panel of a lost or won match waits, and Enter with it.
func TestTheEndCanBeSeen(t *testing.T) {
	a := markApp()
	if a.noteOver(1); a.overFor != 0 {
		t.Error("nothing is over")
	}
	a.curr.GameOver, a.curr.Winner, a.curr.Tick = true, 1, 900
	for range 60 * 3 {
		a.noteOver(1.0 / 60)
		a.curr.Tick++
	}
	if a.overAt != 900 {
		t.Errorf("decided at tick %d, want 900: its length must not run on", a.overAt)
	}
	if a.overShown() {
		t.Error("the panel is there after 3 s")
	}
	if a.noteOver(1.5); !a.overShown() {
		t.Error("it never comes")
	}
	a.curr.GameOver, a.curr.Winner = false, 0
	if a.noteOver(1); a.overShown() || a.overAt != 0 {
		t.Error("the next match begins with it")
	}
}

func TestCannonHeader(t *testing.T) {
	for _, c := range []struct {
		aboard          int
		waiting, firing bool
		want            string
	}{{4, false, false, "right-click the ground to fire"}, {16, false, false, "full: 16 of 16"}, {2, false, true, "firing them one by one"}, {0, true, false, "waiting for construction"}} {
		if h := strings.Join(cannonHeader("Unit Cannon", 1, 3, c.aboard, 16, c.waiting, c.firing), "\n"); !strings.Contains(h, c.want) {
			t.Errorf("%+v: %q", c, h)
		}
	}
	cat := map[protocol.DefID]protocol.DefInfo{"cannon": {Holds: 16}, "tank": {}}
	units := []protocol.UnitState{{ID: 1, Def: "cannon"}, {ID: 2, Def: "tank"}}
	if !onlyCannons(selection{1}, units, cat) || onlyCannons(selection{1, 2}, units, cat) || onlyCannons(nil, units, cat) {
		t.Error("onlyCannons")
	}
}

// A click on the end of a unit cannon's barrel is one on the cannon.
func TestBarrelIsClickable(t *testing.T) {
	info := protocol.DefInfo{ID: defs.UnitCannon, Kind: protocol.DefStructure, Radius: 16, Holds: 16}
	ground := mathx.V3(0, 500, 0)
	v := makeView(protocol.UnitState{ID: 7, Def: defs.UnitCannon, Owner: 1, Body: 1, Built: 1}, info, ground, ground, mathx.V3(1, 0, 0))
	v.aim = mathx.V3(math.Cos(0.6), math.Sin(0.6), 0)
	a := &App{units: []unitView{v}, focus: 1}
	tip := ground.Add(mathx.V3(0, defs.CannonPivot, 0)).Add(v.aim.Scale(defs.CannonBarrel))
	if i, _ := a.pickUnit(tip.Add(mathx.V3(0, 0, 300)), mathx.V3(0, 0, -1)); i != 0 {
		t.Error("its muzzle isn't")
	}
	if i, _ := a.pickUnit(tip.Add(mathx.V3(20, 0, 300)), mathx.V3(0, 0, -1)); i >= 0 {
		t.Error("the air in front of it is")
	}
	if got := pickAt([]projectedUnit{{ID: 7, Owner: 1, Visible: true, Screen: screenPt{100, 100}, Radius: 30, Barrel: screenPt{150, 60}, BarrelR: 15}}, screenPt{158, 55}, 1); got != 7 {
		t.Error("the selection doesn't find the barrel")
	}
}

func TestSpotDoubt(t *testing.T) {
	e := octaPlanet()
	fog := newFogMask(*e.td, e.loc)
	x := mathx.V3(500, 0, 0)
	if s := spotDoubt(fog, nil, 1, x); !strings.Contains(s, "out of sight") {
		t.Errorf("in the fog: %q", s)
	}
	if s := spotDoubt(fog, []protocol.BlipState{{Body: 1, Pos: x}}, 1, x); !strings.Contains(s, "radar") {
		t.Errorf("with a contact: %q", s)
	}
	fog.visible[slices.Index(e.td.Cells, mathx.V3(1, 0, 0))] = true
	if s := spotDoubt(fog, nil, 1, x); s != "" || spotDoubt(nil, nil, 1, x) != "" {
		t.Errorf("in sight: %q", s)
	}
}
