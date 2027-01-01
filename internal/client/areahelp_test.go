package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Assist, Load and Unload for a circle (areahelp.go).

func areaUnits() (map[protocol.DefID]protocol.DefInfo, func(protocol.EntityID, protocol.DefID, float64) protocol.UnitState) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	return cat, func(id protocol.EntityID, def protocol.DefID, x float64) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: def, Owner: 1, Body: 1, Layer: cat[def].Layer, Built: 1, Pos: mathx.V3(x, 500, 0)}
	}
}

func TestAssistArea(t *testing.T) {
	cat, u := areaUnits()
	units := []protocol.UnitState{
		u(1, defs.VehicleFabricator, 0), u(2, defs.VehicleFabricator, 1), u(3, defs.VehicleFabricator, 2), u(4, defs.VehicleTank, 3),
		u(5, defs.VehicleFactory, 10), u(6, defs.BotFactory, 20), u(7, defs.Radar, 30), u(8, defs.VehicleFactory, 200), u(9, defs.Radar, 12),
		u(10, defs.VehicleFabricator, 40),
	}
	units[6].Built = 0.3 // the radar at 30
	at := mathx.V3(0, 500, 0)
	first := map[protocol.EntityID]protocol.EntityID{}
	last := map[protocol.EntityID]protocol.EntityID{}
	for _, c := range assistArea(1, selection{1, 2, 3, 4}, units, cat, 1, at, 50, false) {
		if c.Kind != protocol.CmdAssist {
			t.Errorf("%+v", c)
		}
		for _, id := range c.Units {
			if _, had := first[id]; !had {
				if first[id] = c.Target; c.Append {
					t.Errorf("unit %d keeps what it was doing", id)
				}
			} else if !c.Append {
				t.Errorf("unit %d forgets its first order", id)
			}
			last[id] = c.Target
		}
	}
	on := map[protocol.EntityID]int{}
	for _, b := range first {
		on[b]++
	}
	if len(first) != 3 || on[5] != 1 || on[6] != 1 || on[7] != 1 {
		t.Errorf("three builders begin with %v, want one at each of 5, 6 and 7", first)
	}
	for id, b := range last {
		if b != 5 && b != 6 {
			t.Errorf("builder %d ends at %d, want a factory", id, b)
		}
	}
	if cs := assistArea(1, selection{1}, units, cat, 1, mathx.V3(40, 500, 0), 5, true); len(cs) != 1 || cs[0].Kind != protocol.CmdFollow || cs[0].Target != 10 || !cs[0].Append {
		t.Errorf("only a builder there: %+v", cs)
	}
	if cs := assistArea(1, selection{4}, units, cat, 1, at, 50, false); cs != nil {
		t.Errorf("a tank helps: %+v", cs)
	}
	for i := range units {
		units[i].Owner = 2
	}
	units[0].Owner = 1
	units = append(units, u(11, defs.OrbitalFactory, 5))
	if cs := assistArea(1, selection{1}, units, cat, 1, at, 50, false); len(cs) != 0 {
		t.Errorf("on the ground, and helps an enemy or something in orbit: %+v", cs)
	}
}

func TestLoadAndUnloadArea(t *testing.T) {
	cat, u := areaUnits()
	units := []protocol.UnitState{
		u(1, defs.OrbitalTransport, 0), u(2, defs.OrbitalTransport, 5), u(3, defs.OrbitalTransport, 10), u(4, defs.OrbitalTransport, 300),
		u(5, defs.Commander, 1), u(6, defs.VehicleFabricator, 2), u(7, defs.VehicleTank, 30), u(8, defs.VehicleTank, 35), u(9, defs.VehicleTank, 90), u(10, defs.VehicleTitan, 20),
	}
	at := mathx.V3(0, 500, 0)
	load := func(sel selection) (out []protocol.EntityID) {
		for _, c := range loadArea(1, sel, units, cat, 1, at, 60, false) {
			if c.Kind != protocol.CmdLoad || len(c.Units) != 1 {
				t.Errorf("%+v", c)
			}
			out = append(out, c.Target)
		}
		return out
	}
	if got := load(selection{1, 2, 3}); len(got) != 3 || got[0] != 7 || got[1] != 8 || got[2] != 6 {
		t.Errorf("three transports take %v, want the two tanks and the builder", got)
	}
	units[3].OrderQueue = []protocol.OrderState{{Kind: protocol.OrderLoad, Target: 7}}
	if got := load(selection{1}); len(got) != 1 || got[0] != 8 {
		t.Errorf("another one is on its way to 7, and this one takes %v", got)
	}
	for i := range 3 {
		units[i].Cargo = 99
	}
	dry := func(d mathx.Vec3) bool { return d.X >= 0 }
	cs := unloadArea(1, selection{1, 2, 3}, units, cat, 1, at, 60, false, dry)
	if len(cs) != 3 {
		t.Fatalf("%d set down", len(cs))
	}
	for i, c := range cs {
		if c.Kind != protocol.CmdUnload || !dry(c.Pos) || c.Pos.Norm().AngleTo(at.Norm())*500 > 60 || math.Abs(c.Pos.Len()-500) > 1e-6 {
			t.Errorf("%+v", c)
		}
		for _, o := range cs[:i] {
			if o.Pos.Dist(c.Pos) < 10 {
				t.Errorf("two at one place: %v %v", o.Pos, c.Pos)
			}
		}
	}
	if cs := unloadArea(1, selection{1}, units, cat, 1, at, 60, false, func(mathx.Vec3) bool { return false }); cs != nil {
		t.Errorf("set down on water: %+v", cs)
	}
	if !canArm(modeUnload, selection{1}, units, cat) || canArm(modeLoad, selection{1}, units, cat) || !canArm(modeLoad, selection{4}, units, cat) || canArm(modeUnload, selection{7}, units, cat) {
		t.Error("the buttons")
	}
}
