package client

import (
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestTransportClicks(t *testing.T) {
	catalog := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		catalog[d.ID] = d
	}
	u := func(id protocol.EntityID, def protocol.DefID, body protocol.BodyID, x float64) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: def, Owner: 1, Body: body, Layer: catalog[def].Layer, Built: 1, Pos: mathx.V3(x, 500, 0)}
	}
	units := []protocol.UnitState{
		u(1, defs.OrbitalTransport, 1, 0), u(2, defs.OrbitalTransport, 1, 5), u(3, defs.OrbitalTransport, 1, 9), u(4, defs.OrbitalTransport, 2, 0),
		u(5, defs.VehicleTank, 1, 100), u(6, defs.VehicleTank, 1, 160), u(7, defs.VehicleTank, 1, 120), u(8, defs.VehicleTitan, 1, 101), u(9, defs.VehicleTank, 0, 0),
		u(10, defs.Commander, 1, -60), u(11, defs.VehicleFabricator, 1, -61),
	}
	units[2].Cargo, units[8].Aboard = 9, 3
	pos := mathx.V3(0, 500, 90)
	load := func(tr, id protocol.EntityID) protocol.Command {
		return protocol.Command{Player: 1, Kind: protocol.CmdLoad, Units: []protocol.EntityID{tr}, Target: id}
	}
	over := func(i int) rightClickTarget {
		return rightClickTarget{unit: &units[i], ground: true, body: 1, pos: pos}
	}
	ground := rightClickTarget{ground: true, body: 1, pos: pos}
	for _, c := range []struct {
		name string
		sel  selection
		tgt  rightClickTarget
		kind rcKind
		cmds []protocol.Command
	}{
		{"one picks one up", selection{1}, over(4), rcLoad, []protocol.Command{load(1, 5)}},
		{"two take the closest two", selection{1, 2, 3, 4}, over(4), rcLoad, []protocol.Command{load(1, 5), load(2, 7)}},
		{"the commander only when clicked", selection{1, 2}, over(9), rcLoad, []protocol.Command{load(1, 10)}},
		{"too big: follow", selection{1}, over(7), rcFollow, []protocol.Command{{Player: 1, Kind: protocol.CmdFollow, Units: []protocol.EntityID{1}, Target: 8}}},
		{"set down, the rest moves", selection{3, 5}, ground, rcUnload, []protocol.Command{
			{Player: 1, Kind: protocol.CmdUnload, Units: []protocol.EntityID{3}, Body: 1, Pos: pos},
			{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{5}, Body: 1, Pos: pos}}},
		{"empty: move", selection{1}, ground, rcMove, []protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{1}, Body: 1, Pos: pos}}},
	} {
		if kind, cmds := rightClickCommands(1, c.sel, units, catalog, c.tgt, false, false); kind != c.kind || !reflect.DeepEqual(cmds, c.cmds) {
			t.Errorf("%s: %d %+v", c.name, kind, cmds)
		}
	}
	if n := inTransit(selection{3, 9}, units); n != 0 {
		t.Errorf("%d in transit to another planet, but it hangs in a transport", n)
	}
	// Queued orders count: with Shift, what it will have aboard by then decides.
	units[0].OrderQueue = []protocol.OrderState{{Kind: protocol.OrderLoad}}
	if kind, _ := rightClickCommands(1, selection{1}, units, catalog, ground, false, true); kind != rcUnload {
		t.Errorf("Shift and a click on the ground after a pick-up: %d", kind)
	}
	units[2].OrderQueue = []protocol.OrderState{{Kind: protocol.OrderUnload}}
	if kind, _ := rightClickCommands(1, selection{3}, units, catalog, over(4), false, true); kind != rcLoad {
		t.Errorf("Shift and a click on a unit after a set-down: %d", kind)
	}
	units[0].OrderQueue, units[2].OrderQueue = nil, nil

	if transportHint(selection{1}, units, catalog, &units[4], 1) == "" || transportHint(selection{3}, units, catalog, nil, 1) == "" || transportHint(selection{1}, units, catalog, nil, 1) != "" {
		t.Error("hints")
	}

	// What is aboard is drawn in the transport, and can't be clicked or boxed.
	var views []unitView
	for _, s := range units {
		views = append(views, makeView(s, catalog[s.Def], s.Pos, s.Pos, mathx.V3(1, 0, 0)))
	}
	carryCargo(views)
	if v := &views[8]; v.center.Dist(views[2].center) > 10 || v.state.Body != 1 || v.info.Layer != protocol.LayerOrbital {
		t.Errorf("the load is at %v, body %d", v.center, v.state.Body)
	}
	cam := camView{Pos: mathx.V3(0, 2000, 0), Forward: mathx.V3(0, -1, 0), Up: mathx.V3(1, 0, 0)}
	ps := projectUnits(views, cam, func(p mathx.Vec3) screenPt { return screenPt{} }, func(protocol.BodyID) (mathx.Vec3, float64) { return mathx.Vec3{}, 0 }, nil)
	if !ps[2].Visible || ps[8].Visible {
		t.Error("the load shows on its own")
	}

	gone := units[4]
	gone.Owner, gone.Health, gone.MaxHealth, gone.Pos = 2, 250, 250, mathx.V3(3, 500, 0)
	theirs := units[0]
	theirs.Owner = 2
	if !liftedOff(&gone, []protocol.UnitState{theirs}, catalog) || liftedOff(&gone, units, catalog) {
		t.Error("an enemy picked up looks destroyed, or one destroyed looks picked up")
	}
}
