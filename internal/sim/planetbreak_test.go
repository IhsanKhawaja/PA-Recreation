package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// breaker puts a finished Worldbreaker on body with left ticks to charge.
func breaker(t *testing.T, w *World, owner protocol.PlayerID, body protocol.BodyID, dir mathx.Vec3, left int) *Unit {
	t.Helper()
	u := w.SpawnUnit(defs.Get(defs.PlanetBreaker), owner, body, dir)
	if u == nil {
		t.Fatal("setup: no Worldbreaker")
	}
	u.charged = int32(chargeTicks(u.Def) - left)
	return u
}

// put moves u to body at dir.
func put(w *World, u *Unit, body protocol.BodyID, dir mathx.Vec3) {
	u.Body = body
	u.settle(w.Body(body), dir, -1)
}

func stateIn(s protocol.Snapshot, id protocol.EntityID) (protocol.UnitState, bool) {
	for _, u := range s.Units {
		if u.ID == id {
			return u, true
		}
	}
	return protocol.UnitState{}, false
}

// Every advanced fabricator that works on the ground builds it, at Titans' price.
func TestWhoBuildsTheWorldbreaker(t *testing.T) {
	d := defs.Get(defs.PlanetBreaker)
	if d.Cost.Metal != 60000 || d.MaxHealth != 15000 || d.Breaks != 176 {
		t.Fatalf("%+v", d)
	}
	for _, id := range []protocol.DefID{defs.AdvBotFabricator, defs.AdvVehicleFabricator, defs.AdvAirFabricator, defs.AdvNavalFabricator, defs.BotAdjutant} {
		found := false
		for _, b := range defs.Get(id).Builds {
			found = found || b == defs.PlanetBreaker
		}
		if !found {
			t.Errorf("%s can't build it", id)
		}
	}
	if defs.Info(d).Breaks != 176 {
		t.Error("the client doesn't know")
	}
}

// A site is seen by the enemy from its first moment, and one that is destroyed while it
// charges does nothing.
func TestWorldbreakerIsSeenAndStopped(t *testing.T) {
	w := transferWorld(t)
	dir := moonSite(t, w, false)
	b := breaker(t, w, 1, MoonID, dir, 40)
	b.Built = 0.1
	for range 60 {
		w.Step(nil)
	}
	if u, ok := stateIn(w.SnapshotFor(2), b.ID); !ok || u.Breaks != 0 {
		t.Fatalf("the enemy sees %+v, %v", u, ok)
	}
	if b.charged != int32(chargeTicks(b.Def)-40) {
		t.Fatal("it charges before it is finished")
	}
	b.Built = 1
	w.Step(nil)
	if u, _ := stateIn(w.SnapshotFor(2), b.ID); u.Breaks != 39+bombTicks {
		t.Fatalf("%d ticks left, want %d", u.Breaks, 39+bombTicks)
	}
	for range 38 {
		w.Step(nil)
	}
	b.Health = 0
	for range 200 {
		w.Step(nil)
	}
	if s := w.Snapshot(); s.Bodies[1].Ends != 0 || s.Left() != 2 {
		t.Fatalf("the moon ends anyway: %+v", s.Bodies[1])
	}
}

// Its owner can call it off, too.
func TestWorldbreakerDeleted(t *testing.T) {
	w := transferWorld(t)
	b := breaker(t, w, 1, MoonID, moonSite(t, w, false), 5)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdDeleteStructures, Units: []protocol.EntityID{b.ID}}})
	for range 200 {
		w.Step(nil)
	}
	if w.Body(MoonID) == nil {
		t.Fatal("the moon broke apart")
	}
}

// Once the bomb is down nothing helps. Everything on the moon goes, on the ground, in the
// air and in orbit, friend and foe, and nothing else does.
func TestMoonBreaksApart(t *testing.T) {
	w := transferWorld(t)
	dir := moonSite(t, w, false)
	b := breaker(t, w, 1, MoonID, dir, 1)
	var lost []*Unit
	for i, id := range []protocol.DefID{defs.VehicleTank, defs.AirFighter, defs.OrbitalLaser, defs.BotTitan, defs.DefenseTurret} {
		for p := protocol.PlayerID(1); p <= 2; p++ {
			d := mathx.V3(float64(i)-2, 1, float64(p)-1.5).Norm()
			lost = append(lost, w.SpawnUnit(defs.Get(id), p, MoonID, d))
		}
	}
	safe := spawn(t, w, defs.VehicleTank, 2, mathx.V3(0.1, 1, 0).Norm())
	gate, other := spawn(t, w, defs.Teleporter, 1, mathx.V3(0.5, 1, 0).Norm()), w.SpawnUnit(defs.Get(defs.Teleporter), 1, MoonID, dir.Scale(-1))
	give(w, gate, protocol.Command{Kind: protocol.CmdLink, Target: other.ID})
	if gate.gate.link != other.ID {
		t.Fatal("setup: not linked")
	}
	s := w.SnapshotFor(2)
	if s.Bodies[1].Ends == 0 || s.Bodies[1].Gone(s.Tick) {
		t.Fatalf("the bomb isn't down: %+v", s.Bodies[1])
	}
	ends := s.Bodies[1].Ends
	b.Health = 0
	give(w, gate, protocol.Command{Kind: protocol.CmdSetRally})
	for w.Tick() < ends-1 {
		w.Step(nil)
	}
	if w.Body(MoonID) == nil {
		t.Fatal("too early")
	}
	kills := w.Players[0].Kills
	w.Step(nil)
	s = w.Snapshot()
	if !s.Bodies[1].Gone(s.Tick) || s.Left() != 1 || w.Body(MoonID) != nil {
		t.Fatal("the moon is still there")
	}
	for _, u := range lost {
		if w.Unit(u.ID) != nil {
			t.Errorf("%s of %d is still there", u.Def.ID, u.Owner)
		}
	}
	if w.Unit(safe.ID) == nil || gate.gate.link != 0 {
		t.Error("the home planet had a share of it")
	}
	if w.Players[0].Kills <= kills {
		t.Error("nobody is credited")
	}
	for _, k := range w.Wrecks {
		if k.Body == MoonID {
			t.Fatal("wreckage without a moon")
		}
	}
	if over, _, _ := w.GameOver(); over {
		t.Fatal("both commanders live")
	}
	// Nothing goes there any more, the place where it was moves on, and its ground is
	// still known to a match that is played again.
	lander := spawn(t, w, defs.OrbitalLander, 1, dir)
	transfer(w, lander, MoonID, dir)
	if lander.InTransit() {
		t.Error("a ship sets off for a moon that isn't there")
	}
	at := w.Bodies[1].Pos
	for range 100 {
		w.Step(nil)
	}
	if w.Bodies[1].Pos == at {
		t.Error("its place stands still")
	}
	if _, ok := w.Terrain(MoonID); !ok {
		t.Error("its terrain is lost")
	}
}

// What is on its way there: a transport goes to the planet that the moon circles, with what
// it carries, and a missile is lost. Orders for the moon are off.
func TestOnTheWayToABrokenMoon(t *testing.T) {
	w, base, moon := transportWorld(t)
	tr, tank := spawn(t, w, defs.OrbitalTransport, 1, base), spawn(t, w, defs.VehicleTank, 1, at(w, base, 40, 0))
	give(w, tr, protocol.Command{Kind: protocol.CmdLoad, Target: tank.ID})
	if !stepUntil(w, 20*TickRate, func() bool { return tr.cargo == tank.ID }) {
		t.Fatal("setup: not loaded")
	}
	transfer(w, tr, MoonID, moon)
	give(w, tr, protocol.Command{Kind: protocol.CmdUnload, Body: MoonID, Pos: moon})
	late := spawn(t, w, defs.OrbitalFighter, 1, base)
	give(w, late, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at(w, base, 700, 0)})
	give(w, late, protocol.Command{Kind: protocol.CmdTransfer, Body: MoonID, Pos: moon, Append: true})
	silo := spawn(t, w, defs.NukeLauncher, 1, at(w, base, 200, 0))
	silo.load(defs.Get(defs.NukeAcross))
	give(w, silo, protocol.Command{Kind: protocol.CmdSpecial, Body: MoonID, Pos: moon})
	if len(w.Projectiles) != 1 || !tr.InTransit() || len(tr.transit.then) == 0 {
		t.Fatalf("setup: %d missiles", len(w.Projectiles))
	}
	w.Body(MoonID).Ends = w.Tick() + 100
	for range 100 {
		w.Step(nil)
	}
	if len(w.Projectiles) != 0 {
		t.Error("the missile flies on")
	}
	if tr.transit.to != 1 || len(tr.transit.then) != 0 || len(late.Orders) != 1 {
		t.Fatalf("the transport goes to %d with %v, the fighter does %v", tr.transit.to, tr.transit.then, late.Orders)
	}
	if u, _ := stateIn(w.SnapshotFor(2), tr.ID); u.Bound != 1 || u.Eta == 0 {
		t.Errorf("bound for %d, there in %d", u.Bound, u.Eta)
	}
	if !stepUntil(w, 120*TickRate, func() bool { return tank.Body == 1 }) || tr.Body != 1 {
		t.Fatal("it doesn't come back")
	}
}

// On the only planet both commanders go, and that is a draw. In orbit is no better.
func TestLastPlanetIsADraw(t *testing.T) {
	w := gameWorld(t)
	breaker(t, w, 1, 1, mathx.V3(0, 1, 0.2).Norm(), 1)
	for range 1 + bombTicks {
		w.Step(nil)
	}
	if over, winner, _ := w.GameOver(); !over || winner != 0 || len(w.Units) != 0 {
		t.Fatalf("over %v, winner %d, %d units", over, winner, len(w.Units))
	}
	for range 100 {
		w.Step(nil)
	}
}

// A commander on another planet wins.
func TestCommanderElsewhereWins(t *testing.T) {
	w := transferWorld(t)
	put(w, cmdr(w, 1), MoonID, moonSite(t, w, false))
	breaker(t, w, 1, 1, mathx.V3(0, 1, 0.2).Norm(), 1)
	for range 1 + bombTicks {
		w.Step(nil)
	}
	if over, winner, _ := w.GameOver(); !over || winner != 1 || cmdr(w, 1) == nil {
		t.Fatalf("over %v, winner %d", over, winner)
	}
}

// flee puts c into a transport of its own that is on its way from the home planet to the moon.
func flee(t *testing.T, w *World, c *Unit) *Unit {
	t.Helper()
	tr := spawn(t, w, defs.OrbitalTransport, c.Owner, c.Pos.Norm())
	tr.cargo, c.aboard, c.Body = c.ID, tr.ID, 0
	transfer(w, tr, MoonID, moonSite(t, w, false))
	if !tr.InTransit() {
		t.Fatal("setup: it stays")
	}
	return tr
}

// In flight when the last planet goes: one side alone has won, two have drawn.
func TestNoPlanetLeft(t *testing.T) {
	for _, both := range []bool{false, true} {
		w := transferWorld(t)
		flee(t, w, cmdr(w, 1))
		if both {
			flee(t, w, cmdr(w, 2))
		}
		w.Bodies[0].Ends, w.Bodies[1].Ends = w.Tick()+1, w.Tick()+1
		w.Step(nil)
		if over, _, _ := w.GameOver(); over == both {
			t.Fatalf("both %v: over %v at once", both, over)
		}
		w.Step(nil)
		want := protocol.PlayerID(1)
		if both {
			want = 0
		}
		if over, winner, _ := w.GameOver(); !over || winner != want {
			t.Fatalf("both %v: over %v, winner %d", both, over, winner)
		}
		w.Step(nil)
	}
}

// Two worlds that lose a planet the same way are the same, and one that will is another.
func TestBreakingIsInTheHash(t *testing.T) {
	run := func(left int) uint64 {
		w := transferWorld(t)
		breaker(t, w, 1, MoonID, moonSite(t, w, false), left)
		for range 20 {
			w.Step(nil)
		}
		return w.Hash()
	}
	if run(5) != run(5) || run(5) == run(6) || run(100) == run(101) {
		t.Fatal("hash")
	}
}
