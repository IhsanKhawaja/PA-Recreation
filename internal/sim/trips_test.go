package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func seen(s protocol.Snapshot, id protocol.EntityID) *protocol.UnitState {
	i := slices.IndexFunc(s.Units, func(u protocol.UnitState) bool { return u.ID == id })
	if i < 0 {
		return nil
	}
	return &s.Units[i]
}

// Everybody sees a ship between two planets, where it comes from, which planet it is bound
// for and when it is there. Over which place there, what it carries and what it does then
// only its owner sees, and once it is there nobody who doesn't look.
func TestEverybodySeesTrips(t *testing.T) {
	w, _, moon := transportWorld(t)
	var base mathx.Vec3
	for _, u := range w.Units {
		if u.Owner == 2 {
			base = base.Sub(u.Pos)
		}
	}
	base = base.Norm()
	tr, tank := spawn(t, w, defs.OrbitalTransport, 1, base), spawn(t, w, defs.VehicleTank, 1, at(w, base, 40, 0))
	give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
	if !stepUntil(w, 20*TickRate, func() bool { return tr.cargo != 0 }) {
		t.Fatal("not loaded")
	}
	if seen(w.SnapshotFor(2), tr.ID) != nil {
		t.Fatal("player 2 sees it over a planet where they have nobody")
	}
	transfer(w, tr, MoonID, moon)
	give(w, tr, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: at(w, moon, 60, 0)})
	eta := 0
	for n := 0; tr.InTransit(); n++ {
		if n > 60*TickRate {
			t.Fatal("never there")
		}
		mine, theirs := seen(w.SnapshotFor(1), tr.ID), seen(w.SnapshotFor(2), tr.ID)
		if mine == nil || theirs == nil {
			t.Fatalf("seen by its owner %t, by player 2 %t", mine != nil, theirs != nil)
		}
		if theirs.Bound != MoonID || theirs.Left != 1 || theirs.Eta != mine.Eta || theirs.Eta <= 0 || theirs.Pos != mine.Pos {
			t.Fatalf("player 2 sees %+v", theirs)
		}
		if theirs.BoundAt != (mathx.Vec3{}) || theirs.Cargo != 0 || theirs.OrderQueue != nil || theirs.Orders != 0 {
			t.Fatalf("player 2 sees where it comes out, its load or its orders: %+v", theirs)
		}
		if mine.BoundAt == (mathx.Vec3{}) || mine.Cargo != tank.ID || mine.Orders != 1 || len(mine.OrderQueue) != 1 || mine.OrderQueue[0].Body != MoonID {
			t.Fatalf("its owner sees %+v", mine)
		}
		if seen(w.SnapshotFor(2), tank.ID) != nil {
			t.Fatal("player 2 sees the tank aboard")
		}
		if n > 0 && theirs.Eta != max(eta-1, 1) {
			t.Fatalf("%d ticks to go, then %d", eta, theirs.Eta)
		}
		eta = theirs.Eta
		w.Step(nil)
	}
	if seen(w.SnapshotFor(2), tr.ID) != nil {
		t.Error("player 2 still sees it over the moon")
	}
}

// Ships that are sent together come out side by side, not in one place.
func TestGroupComesOutSpread(t *testing.T) {
	w, base, moon := transportWorld(t)
	var ids []protocol.EntityID
	for i := range 40 {
		ids = append(ids, spawn(t, w, defs.OrbitalFighter, 1, at(w, base, float64(i%8)*14, float64(i/8)*14)).ID)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdTransfer, Units: ids, Body: MoonID, Pos: moon}})
	goals := make([]mathx.Vec3, 0, len(ids))
	for _, id := range ids {
		goals = append(goals, w.Unit(id).transit.dest.Scale(OrbitRadius(w.Body(MoonID))))
	}
	r := w.Unit(ids[0]).Def.Radius
	for i, a := range goals {
		if a.Dist(goals[0]) > 16*r {
			t.Errorf("ship %d comes out %.0f from the point", i, a.Dist(goals[0]))
		}
		for k, b := range goals[:i] {
			if a.Dist(b) < 1.5*r {
				t.Errorf("ships %d and %d come out %.1f apart", i, k, a.Dist(b))
			}
		}
	}
	if !stepUntil(w, 90*TickRate, func() bool {
		return !slices.ContainsFunc(ids, func(id protocol.EntityID) bool { return w.Unit(id).Body != MoonID })
	}) {
		t.Fatal("not all are there")
	}
}

// The Falcon flies to other planets, the one aircraft that does (Planetary
// Annihilation's Phoenix). It climbs into orbit and comes down from it, and never jumps.
func TestFalconTravels(t *testing.T) {
	w, base, moon := transportWorld(t)
	f, other := spawn(t, w, defs.AdvAirFighter, 1, base), spawn(t, w, defs.AirFighter, 1, at(w, base, 60, 0))
	transfer(w, other, MoonID, moon)
	if other.InTransit() {
		t.Error("the Hornet leaves, too")
	}
	where := func() mathx.Vec3 {
		if b := w.Body(f.Body); b != nil {
			return b.Pos.Add(f.Pos)
		}
		return f.Pos
	}
	transfer(w, f, MoonID, moon)
	was := where()
	for n := 0; f.Body != MoonID; n++ {
		if n > 60*TickRate {
			t.Fatal("never there")
		}
		w.Step(nil)
		if d := where().Dist(was); d > 25 {
			t.Fatalf("%.0f in one tick, %d ticks after it left", d, n)
		}
		was = where()
	}
	b := w.Body(MoonID)
	want := cruiseAltitude(f.Def, b)
	if f.Alt <= want {
		t.Errorf("comes out at %.0f already, it flies at %.0f", f.Alt, want)
	}
	if !stepUntil(w, 20*TickRate, func() bool { return f.Alt == want }) {
		t.Errorf("at %.0f, not %.0f", f.Alt, want)
	}
	give(w, f, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: at(w, moon, 100, 0)})
	from := f.Pos
	for range 2 * TickRate {
		w.Step(nil)
	}
	if f.Pos.Dist(from) < 20 {
		t.Error("it doesn't fly there")
	}
}

// Orders behind a trip, given before it or on the way, are done on the other planet.
func TestOrdersBehindTrip(t *testing.T) {
	w, base, moon := transportWorld(t)
	sat := spawn(t, w, defs.OrbitalFighter, 1, base)
	first, then := at(w, moon, 60, 0), at(w, moon, 60, 60)
	home := at(w, base, 30, 0)
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{sat.ID}, Body: 1, Pos: home},
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{sat.ID}, Body: MoonID, Pos: moon, Append: true},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{sat.ID}, Body: MoonID, Pos: first, Append: true},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{sat.ID}, Body: 1, Pos: base, Append: true}, // from there it can't
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{sat.ID}, Body: MoonID, Pos: base, Append: true},
	})
	if len(sat.Orders) != 3 {
		t.Fatalf("%d orders: %+v", len(sat.Orders), sat.Orders)
	}
	if !stepUntil(w, 60*TickRate, sat.InTransit) {
		t.Fatal("never left")
	}
	if len(sat.Orders) != 0 || len(sat.transit.then) != 1 {
		t.Fatalf("on its way with %+v, then %+v", sat.Orders, sat.transit.then)
	}
	hash := w.Hash()
	give(w, sat, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: base, Append: true})
	if give(w, sat, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: then, Append: true}); len(sat.transit.then) != 2 {
		t.Fatalf("then %+v", sat.transit.then)
	}
	if w.Hash() == hash {
		t.Error("the orders are not in the hash")
	}
	if !stepUntil(w, 60*TickRate, func() bool { return !sat.InTransit() }) || sat.Body != MoonID || len(sat.Orders) != 2 {
		t.Fatalf("on body %d with %+v", sat.Body, sat.Orders)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(sat.Orders) == 0 }) || surfaceDist(w.Body(MoonID), sat.Pos, then) > 20 {
		t.Errorf("ends %.0f from its last point, orders %+v", surfaceDist(w.Body(MoonID), sat.Pos, then), sat.Orders)
	}

	// Stop on the way takes them back, not the trip.
	transfer(w, sat, 1, base)
	give(w, sat, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: home})
	if give(w, sat, protocol.Command{Kind: protocol.CmdStop}); !sat.InTransit() || len(sat.transit.then) != 0 {
		t.Errorf("after stop: %+v", sat.transit)
	}
}

// A transport told to unload elsewhere keeps its load when it comes out.
func TestUnloadBehindTrip(t *testing.T) {
	w, base, moon := transportWorld(t)
	tr, tank := spawn(t, w, defs.OrbitalTransport, 1, base), spawn(t, w, defs.VehicleTank, 1, at(w, base, 40, 0))
	there := at(w, moon, 120, 0)
	ids := []protocol.EntityID{tr.ID}
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdLoad, Units: ids, Target: tank.ID},
		{Player: 1, Kind: protocol.CmdTransfer, Units: ids, Body: MoonID, Pos: moon, Append: true},
		{Player: 1, Kind: protocol.CmdUnload, Units: ids, Body: MoonID, Pos: there, Append: true},
	})
	if !stepUntil(w, 90*TickRate, func() bool { return tr.Body == MoonID }) || tr.cargo != tank.ID {
		t.Fatalf("on body %d with %d aboard", tr.Body, tr.cargo)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return tank.Body == MoonID }) {
		t.Fatal("never set down")
	}
	if d := surfaceDist(w.Body(MoonID), tank.Pos, there); d > 10 {
		t.Errorf("set down %.0f from the point", d)
	}
}
