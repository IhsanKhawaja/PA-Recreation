package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// An advanced fabricator builds its class's titan in place: the finished frame
// is the titan, with the same ID, and takes orders.
func TestTitanIsBuiltInPlace(t *testing.T) {
	for _, c := range [][2]protocol.DefID{{defs.AdvBotFabricator, defs.BotTitanFrame}, {defs.AdvVehicleFabricator, defs.VehicleTitanFrame}, {defs.AdvAirFabricator, defs.AirTitanFrame}} {
		w, base := flatWorld()
		fab := spawn(t, w, c[0], 1, base)
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{fab.ID}, Def: c[1], Body: 1, Pos: at(w, base, 50, 0)}})
		var frame *Unit
		stepUntil(w, 10*TickRate, func() bool {
			for _, u := range w.Units {
				if u.Def.ID == c[1] {
					frame = u
				}
			}
			return frame != nil
		})
		if frame == nil {
			t.Fatalf("%s started no frame", c[0])
		}
		id := frame.ID
		frame.Built, frame.Health = 0.9999, frame.Def.MaxHealth
		if !stepUntil(w, 20*TickRate, func() bool {
			w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 1e4, 1e5
			return frame.Def.ID == defs.Get(c[1]).Becomes
		}) {
			t.Fatalf("%s: still %s, built %v", c[1], frame.Def.ID, frame.Built)
		}
		titan := w.Unit(id)
		if titan != frame || titan.Layer != titan.Def.Layer || titan.Health < 0.99*titan.Def.MaxHealth {
			t.Errorf("%s became %+v", c[1], titan)
		}
		w.Step(nil)
		if len(fab.Orders) != 0 {
			t.Errorf("%s is still busy: %+v", c[0], fab.Orders)
		}
		to := at(w, base, 50, 150)
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{id}, Body: 1, Pos: to}})
		if !stepUntil(w, 40*TickRate, func() bool { return len(titan.Orders) == 0 }) || surfaceDist(w.Body(1), titan.Pos, to) > 15 {
			t.Errorf("%s did not walk where it was sent", titan.Def.ID)
		}
		if d := defs.Get(titan.Def.ID); d.CruiseAltitude > 0 && titan.Alt < d.CruiseAltitude-1 {
			t.Errorf("%s flies at %v", d.ID, titan.Alt)
		}
	}
}

// A stomp hurts the enemies all round, least at the edge, and neither the
// titan's friends nor aircraft.
func TestTitanStomp(t *testing.T) {
	w, base := flatWorld()
	titan := spawn(t, w, defs.BotTitan, 1, base)
	put := func(def protocol.DefID, owner protocol.PlayerID, x, y float64) *Unit {
		u := spawn(t, w, def, owner, at(w, base, x, y))
		d := *u.Def
		d.Weapon, d.Speed, d.MaxHealth = defs.Weapon{}, 0, 1e5
		u.Def, u.Health = &d, 1e5
		return u
	}
	near, behind, edge, out := put(defs.VehicleTank, 2, 60, 0), put(defs.VehicleTank, 2, -60, 0), put(defs.VehicleTank, 2, 0, 115), put(defs.VehicleTank, 2, 0, 160)
	friend, plane := put(defs.VehicleTank, 1, 0, 50), put(defs.AirBomber, 2, 0, -50)
	see(w)
	for range TickRate {
		w.Step(nil)
	}
	lost := func(u *Unit) float64 { return 1e5 - u.Health }
	if lost(near) != 8000 || lost(behind) != 8000 {
		t.Errorf("60 away: %v in front, %v behind, want 8000", lost(near), lost(behind))
	}
	if l := lost(edge); l <= 1000 || l >= 7000 {
		t.Errorf("115 away: %v", l)
	}
	if lost(out) != 0 || lost(friend) != 0 || lost(plane) != 0 || titan.Health < titan.Def.MaxHealth {
		t.Errorf("hurt: beyond its reach %v, friend %v, plane %v, itself %v", lost(out), lost(friend), lost(plane), titan.Def.MaxHealth-titan.Health)
	}
}

// A builder who arrives after the titan is done doesn't start another one, and
// carries on with its next order. The titan keeps the damage its frame took.
func TestLateBuilderStartsNoSecondTitan(t *testing.T) {
	w, base := flatWorld()
	near, late := spawn(t, w, defs.AdvBotFabricator, 1, base), spawn(t, w, defs.AdvBotFabricator, 1, at(w, base, -220, 0))
	site := at(w, base, 50, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{near.ID, late.ID}, Def: defs.BotTitanFrame, Body: 1, Pos: site}})
	next := at(w, base, -100, 60)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{late.ID}, Body: 1, Pos: next, Append: true}})
	count := func(id protocol.DefID) (n int, last *Unit) {
		for _, u := range w.Units {
			if u.Def.ID == id {
				n, last = n+1, u
			}
		}
		return n, last
	}
	if !stepUntil(w, 10*TickRate, func() bool { n, _ := count(defs.BotTitanFrame); return n == 1 }) {
		t.Fatal("no frame")
	}
	_, frame := count(defs.BotTitanFrame)
	frame.Built, frame.Health = 0.9999, frame.Def.MaxHealth/2
	if !stepUntil(w, 5*TickRate, func() bool {
		w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 1e4, 1e5
		return frame.Def.ID == defs.BotTitan
	}) {
		t.Fatal("not finished")
	}
	if h := frame.Health / frame.Def.MaxHealth; h < 0.49 || h > 0.52 {
		t.Errorf("a frame at half its health became a titan at %.2f", h)
	}
	if len(late.Orders) != 1 || late.Orders[0].Kind != OrderMove {
		t.Fatalf("the late builder has %+v, want only the move", late.Orders)
	}
	for range 40 * TickRate {
		w.Step(nil)
	}
	if n, _ := count(defs.BotTitanFrame); n != 0 {
		t.Error("a second titan was started")
	}
	if d := surfaceDist(w.Body(1), late.Pos, next); d > 15 {
		t.Errorf("the late builder is %.0f from where its next order sent it", d)
	}
}

// An enemy who saw the frame and then sees the titan elsewhere sees one titan.
func TestTitanLeavesNoGhost(t *testing.T) {
	w, base := flatWorld()
	frame := spawn(t, w, defs.VehicleTitanFrame, 2, base)
	eye := spawn(t, w, defs.AirFighter, 1, at(w, base, 40, 0))
	see(w)
	w.removeUnit(eye.ID)
	see(w)
	if g := w.SnapshotFor(1).Ghosts; len(g) != 1 {
		t.Fatalf("%d ghosts of the frame", len(g))
	}
	w.become(frame)
	w.place(frame, w.Body(1), at(w, base, 420, 0).Norm(), frame.Forward)
	see(w)
	if g := w.SnapshotFor(1).Ghosts; len(g) != 1 {
		t.Fatalf("%d ghosts while the titan is out of sight", len(g))
	}
	spawn(t, w, defs.AirFighter, 1, at(w, base, 440, 0))
	see(w)
	if g := w.SnapshotFor(1).Ghosts; len(g) != 0 {
		t.Errorf("the titan is in view and so is the ghost of its frame")
	}
}
