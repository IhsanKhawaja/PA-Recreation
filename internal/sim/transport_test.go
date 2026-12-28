package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func transportWorld(t testing.TB) (*World, mathx.Vec3, mathx.Vec3) {
	t.Helper()
	w := New(moonConfig(1))
	allLand(w)
	return w, mathx.V3(0.3, 0.8, 0.5).Norm(), mathx.V3(0.2, 0.7, -0.4).Norm()
}

// A transport picks a tank up, takes it to the moon and sets it down there,
// goes back empty and can do it again.
func TestTransportRoundTrip(t *testing.T) {
	w, base, moon := transportWorld(t)
	tr, tank := spawn(t, w, defs.OrbitalTransport, 1, base), spawn(t, w, defs.VehicleTank, 1, at(w, base, 80, 0))
	for range 2 {
		tank.Health = 100
		give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
		if !stepUntil(w, 20*TickRate, func() bool { return tr.cargo == tank.ID }) {
			t.Fatalf("not loaded: %+v", tr.Orders)
		}
		if tank.Body != 0 || !tank.InTransit() || len(tank.Orders) != 0 {
			t.Fatalf("aboard, but body %d", tank.Body)
		}
		give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: base})
		if len(tank.Orders) != 0 {
			t.Fatal("a unit aboard takes orders")
		}
		transfer(w, tr, MoonID, moon)
		if !stepUntil(w, 60*TickRate, func() bool { return tank.Body == MoonID }) {
			t.Fatalf("not there: transport on %d", tr.Body)
		}
		if tr.Body != MoonID || tr.cargo != 0 || tank.aboard != 0 || tank.Health != 100 || surfaceDist(w.Body(MoonID), tank.Pos, moon) > 5 {
			t.Fatalf("transport %d carrying %d, tank %v from the point", tr.Body, tr.cargo, surfaceDist(w.Body(MoonID), tank.Pos, moon))
		}
		if tank.Cell != w.Body(MoonID).Terrain.CellAt(tank.Pos) {
			t.Fatal("wrong cell")
		}
		give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: at(w, moon, 20, 0)})
		if len(tank.Orders) == 0 {
			t.Fatal("takes no orders once it is down")
		}
		// back with it
		give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
		if !stepUntil(w, 30*TickRate, func() bool { return tr.cargo == tank.ID }) {
			t.Fatal("does not pick up a walking unit")
		}
		transfer(w, tr, 1, base)
		if !stepUntil(w, 90*TickRate, func() bool { return tank.Body == 1 }) {
			t.Fatal("did not come back")
		}
		for range 5 * TickRate {
			w.Step(nil)
		}
	}
}

func TestTransportRules(t *testing.T) {
	w, base, _ := transportWorld(t)
	tr := spawn(t, w, defs.OrbitalTransport, 1, base)
	mine, titan, plane := spawn(t, w, defs.VehicleTank, 1, at(w, base, 40, 0)), spawn(t, w, defs.VehicleTitan, 1, at(w, base, 0, 80)), spawn(t, w, defs.AirFighter, 1, at(w, base, -40, 0))
	theirs := spawn(t, w, defs.VehicleTank, 2, at(w, base, 0, -200))
	for _, u := range []*Unit{titan, plane, theirs, tr, spawn(t, w, defs.EnergyPlant, 1, at(w, base, 90, 0))} {
		if give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: u.ID}); len(tr.Orders) != 0 {
			t.Errorf("loads %s", u.Def.ID)
			tr.clearOrders()
		}
	}
	lander := spawn(t, w, defs.OrbitalLander, 1, base)
	if give(w, lander, protocol.Command{Kind: protocol.CmdLoad, Target: mine.ID}); len(lander.Orders) != 0 {
		t.Error("a lander loads")
	}

	// Loaded and set down again on the same body, in one queue.
	goal := at(w, base, 0, 150)
	give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: mine.ID})
	give(w, tr, protocol.Command{Kind: protocol.CmdUnload, Body: 1, Pos: goal, Append: true})
	if len(tr.Orders) != 2 {
		t.Fatalf("orders %+v", tr.Orders)
	}
	stepUntil(w, 5*TickRate, func() bool { return tr.cargo != 0 })
	if tr.cargo == 0 || !stepUntil(w, 20*TickRate, func() bool { return tr.cargo == 0 }) || surfaceDist(w.Body(1), mine.Pos, goal) > 25 || mine.Body != 1 {
		t.Fatalf("carries %d, %v from the goal", tr.cargo, surfaceDist(w.Body(1), mine.Pos, goal))
	}

	// What is aboard is safe from the ground and goes down with the transport.
	give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: mine.ID})
	if !stepUntil(w, 20*TickRate, func() bool { return tr.cargo != 0 }) {
		t.Fatal("not loaded")
	}
	lost := w.Players[0].Lost
	tr.Health, tr.combat.killedBy = 0, 2
	w.Step(nil)
	if w.Unit(mine.ID) != nil || w.Players[0].Lost != lost+2 || w.Players[1].Kills != 2 {
		t.Fatalf("lost %d, kills %d", w.Players[0].Lost-lost, w.Players[1].Kills)
	}
}

// Ten transports carry ten tanks to one point: all arrive, and none in water.
func TestTransportFleet(t *testing.T) {
	run := func() uint64 {
		w, base, moon := transportWorld(t)
		var trs, tanks []*Unit
		var ids []protocol.EntityID
		for i := range 10 {
			tr, tank := spawn(t, w, defs.OrbitalTransport, 1, at(w, base, float64(i)*16, 0)), spawn(t, w, defs.VehicleTank, 1, at(w, base, float64(i)*14, 60))
			trs, tanks, ids = append(trs, tr), append(tanks, tank), append(ids, tr.ID)
			give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
		}
		if !stepUntil(w, 30*TickRate, func() bool {
			for _, tr := range trs {
				if tr.cargo == 0 {
					return false
				}
			}
			return true
		}) {
			t.Fatal("not all loaded")
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdUnload, Units: ids, Body: 1, Pos: at(w, base, 0, 200)}})
		down := func(body protocol.BodyID) func() bool {
			return func() bool {
				for _, u := range tanks {
					if u.Body != body {
						return false
					}
				}
				return true
			}
		}
		if !stepUntil(w, 40*TickRate, down(1)) {
			t.Fatal("not all set down side by side")
		}
		for i, tr := range trs {
			give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: tanks[i].ID})
		}
		stepUntil(w, 40*TickRate, func() bool { return down(0)() })
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdTransfer, Units: ids, Body: MoonID, Pos: moon}})
		if !stepUntil(w, 60*TickRate, down(MoonID)) {
			t.Fatal("not all arrived")
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hashes %x and %x", a, b)
	}
}

// Orders can be queued for a ferry, one transport sets down where it was told,
// and never on the other side of a wall.
func TestTransportQueueAndAim(t *testing.T) {
	w, base, _ := transportWorld(t)
	tr := spawn(t, w, defs.OrbitalTransport, 1, base)
	a, b := spawn(t, w, defs.VehicleTank, 1, at(w, base, 40, 0)), spawn(t, w, defs.Commander, 1, at(w, base, 40, 40))
	b.combat.special = 5000
	to := at(w, base, 0, 200)
	for i, c := range []protocol.Command{{Kind: protocol.CmdLoad, Target: a.ID}, {Kind: protocol.CmdUnload, Body: 1, Pos: to}, {Kind: protocol.CmdLoad, Target: b.ID}, {Kind: protocol.CmdUnload, Body: 1, Pos: base}} {
		c.Append = i > 0
		give(w, tr, c)
	}
	if len(tr.Orders) != 4 {
		t.Fatalf("queue: %+v", tr.Orders)
	}
	if !stepUntil(w, 30*TickRate, func() bool { return tr.cargo == b.ID }) {
		t.Fatalf("second one not picked up: %+v", tr.Orders)
	}
	if d := surfaceDist(w.Body(1), a.Pos, to); d > loadReach+1 {
		t.Errorf("set down %v off", d)
	}
	if b.combat.special == 0 {
		t.Error("the ride reloaded the Uber Cannon")
	}
	if !stepUntil(w, 30*TickRate, func() bool { return b.Body == 1 }) {
		t.Fatal("second one not set down")
	}
}
