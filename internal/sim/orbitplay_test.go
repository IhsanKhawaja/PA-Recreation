package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// orbitWorld is a match on a real planet whose first player has an orbital
// fabricator high over a spot, and all the metal and energy it wants.
func orbitWorld(t *testing.T) (*World, *Unit, mathx.Vec3) {
	w := transferWorld(t)
	at := mathx.V3(0.3, 0.8, 0.5).Norm()
	return w, spawn(t, w, defs.OrbitalFab, 1, at), at
}

func rich(w *World) {
	p := &w.Players[0]
	p.Metal.Stored, p.Metal.Capacity = 1e6, 1e6
	p.Energy.Stored, p.Energy.Capacity = 1e8, 1e8
}

func built(w *World, id protocol.DefID, owner protocol.PlayerID) *Unit {
	for _, u := range w.Units {
		if u.Def.ID == id && u.Owner == owner && u.Built >= 1 {
			return u
		}
	}
	return nil
}

// The orbital fabricator builds a factory up there, wherever the ground below
// is, and the factory builds a solar array that makes energy.
func TestOrbitalFactory(t *testing.T) {
	w, fab, _ := orbitWorld(t)
	pl := w.Body(1).Terrain
	for name, bad := range map[string][]bool{"water": pl.Water, "cliff": pl.Cliff} {
		for c := range bad {
			if bad[c] {
				if !w.CanPlace(1, defs.Get(defs.OrbitalFactory), 1, pl.Cells[c]) {
					t.Errorf("no orbital factory over %s", name)
				}
				if w.CanPlace(1, defs.Get(defs.EnergyPlant), 1, pl.Cells[c]) {
					t.Errorf("an energy plant on %s", name)
				}
				break
			}
		}
	}
	site := advanced(fab.Pos, 80)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{fab.ID}, Def: defs.OrbitalFactory, Body: 1, Pos: site}})
	var f *Unit
	for range 120 * TickRate {
		rich(w)
		w.Step(nil)
		if f = built(w, defs.OrbitalFactory, 1); f != nil {
			break
		}
	}
	if f == nil {
		t.Fatal("the orbital factory was never finished")
	}
	if want := OrbitRadius(w.Body(1)); math.Abs(f.Pos.Len()-want) > 1e-6 {
		t.Errorf("it floats at %v, want %v", f.Pos.Len(), want)
	}
	income := w.Players[0].Energy.Income
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.SolarArray, Count: 1}})
	for range 40 * TickRate {
		rich(w)
		w.Step(nil)
	}
	if built(w, defs.SolarArray, 1) == nil {
		t.Fatal("no solar array came out")
	}
	if got := w.Players[0].Energy.Income - income; got != 2800 {
		t.Errorf("the solar array makes %v energy, want 2800", got)
	}
}

// advanced is the direction dist along the ground from p, toward the north.
func advanced(p mathx.Vec3, dist float64) mathx.Vec3 {
	up := p.Norm()
	dir, _ := advance(up, defaultForward(up), dist/500)
	return dir
}

// What is on the ground and what is in orbit don't get in each other's way,
// but two structures in orbit do.
func TestOrbitalOverlap(t *testing.T) {
	w, base := flatWorld()
	spawn(t, w, defs.BotFactory, 1, base)
	platform, plant := defs.Get(defs.OrbitalPlatform), defs.Get(defs.EnergyPlant)
	if !w.CanPlace(1, platform, 1, base) {
		t.Error("a bot factory is in the way of a platform in orbit above it")
	}
	spawn(t, w, defs.OrbitalPlatform, 1, at(w, base, 100, 0))
	if w.CanPlace(1, platform, 1, at(w, base, 110, 0)) {
		t.Error("two platforms in one place")
	}
	if !w.CanPlace(1, plant, 1, at(w, base, 100, 0)) {
		t.Error("a platform in orbit is in the way of a plant below it")
	}
}

// A builder on the ground can't help with something in orbit, not by order and
// not on patrol, and one in orbit helps on the ground only with what it could
// build itself.
func TestOrbitalHelp(t *testing.T) {
	w, base := flatWorld()
	ground, up := spawn(t, w, defs.BotFabricator, 1, base), spawn(t, w, defs.OrbitalFab, 1, base)
	site := spawn(t, w, defs.OrbitalPlatform, 1, at(w, base, 15, 0))
	plant := spawn(t, w, defs.EnergyPlant, 1, at(w, base, -20, 0))
	gate := spawn(t, w, defs.Teleporter, 1, at(w, base, 0, 25))
	for _, s := range []*Unit{site, plant, gate} {
		s.Built, s.Health = 0.1, 10
	}
	for _, c := range []struct {
		u, t *Unit
		want bool
	}{{ground, site, false}, {ground, plant, true}, {ground, gate, true}, {up, site, true}, {up, plant, false}, {up, gate, true}} {
		c.u.clearOrders()
		w.startAssist(c.u, protocol.Command{Target: c.t.ID})
		if got := len(c.u.Orders) > 0; got != c.want {
			t.Errorf("%s helps with %s: %v, want %v", c.u.Def.ID, c.t.Def.ID, got, c.want)
		}
		c.u.clearOrders()
	}
}

// The orbital fabricator puts an extractor on the ground below without landing.
func TestOrbitalFabReachesDown(t *testing.T) {
	w, fab, _ := orbitWorld(t)
	pl := w.Body(1).Terrain
	spot := mathx.Vec3{}
	for _, s := range pl.MetalSpots {
		if w.CanPlace(1, defs.Get(defs.MetalExtractor), 1, pl.Cells[s]) {
			spot = pl.Cells[s]
			break
		}
	}
	w.place(fab, w.Body(1), spot, fab.Forward)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdBuild, Units: []protocol.EntityID{fab.ID}, Def: defs.MetalExtractor, Body: 1, Pos: spot}})
	for range 10 * TickRate {
		rich(w)
		w.Step(nil)
	}
	if e := built(w, defs.MetalExtractor, 1); e == nil || e.Pos.Len() > 540 {
		t.Fatalf("no extractor on the ground: %+v", e)
	}
}

// A radar in orbit finds satellites and what is on the ground; one on the
// ground doesn't find satellites (TestRadarBlips).
func TestOrbitalRadar(t *testing.T) {
	w, base := flatWorld()
	spawn(t, w, defs.RadarSat, 1, base)
	for range 2 {
		spawn(t, w, defs.EnergyPlant, 1, at(w, base, -40, 0))
	}
	far := spawn(t, w, defs.SolarArray, 2, at(w, base, 450, 0))
	spawn(t, w, defs.BotFabricator, 2, at(w, base, 0, 450))
	see(w)
	if b := w.SnapshotFor(1).Blips; len(b) != 2 {
		t.Fatalf("%d blips, want the satellite and the fabricator", len(b))
	}
	gun := spawn(t, w, defs.OrbitalRailgun, 1, at(w, base, 100, 0))
	if !w.spotted(gun, far) {
		t.Error("the radar doesn't spot for the railgun")
	}
}

// The platform's guns reach orbit, and its lens the ground below.
func TestOrbitalPlatformFires(t *testing.T) {
	w, base := combatWorld()
	spawn(t, w, defs.OrbitalPlatform, 1, base)
	sat := spawn(t, w, defs.SolarArray, 2, at(w, base, 120, 0))
	tank := spawn(t, w, defs.VehicleAssault, 2, at(w, base, 0, 40))
	for range 6 * TickRate {
		w.Step(nil)
	}
	if sat.Health > 0 && sat.Health == sat.Def.MaxHealth {
		t.Error("the satellite is untouched")
	}
	if tank.Health > 0 && tank.Health == tank.Def.MaxHealth {
		t.Error("the tank below is untouched")
	}
}

// Every satellite flies to another planet and stays in orbit there.
func TestSatellitesTransfer(t *testing.T) {
	w, _, at := orbitWorld(t)
	var ids []protocol.EntityID
	for i := range defs.All {
		if d := &defs.All[i]; d.Layer == protocol.LayerOrbital && d.Kind == protocol.DefUnit {
			if !d.CanTransfer {
				t.Errorf("%s can't leave", d.ID)
			}
			if d.LandsAs == "" {
				ids = append(ids, spawn(t, w, d.ID, 1, at).ID)
			}
		}
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdTransfer, Units: ids, Body: MoonID, Pos: moonSite(t, w, false)}})
	for range 120 * TickRate {
		w.Step(nil)
	}
	for _, id := range ids {
		if u := w.Unit(id); u == nil || u.Body != MoonID || u.InTransit() {
			t.Errorf("unit %d never arrived: %+v", id, u)
		}
	}
}

// Shift queues the flight behind what a satellite is doing.
func TestTransferQueued(t *testing.T) {
	w, _, at := orbitWorld(t)
	sat := spawn(t, w, defs.OrbitalProbe, 1, at)
	there := advanced(at, 60)
	site := moonSite(t, w, false)
	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{sat.ID}, Body: 1, Pos: there},
		{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{sat.ID}, Body: MoonID, Pos: site, Append: true},
	})
	if sat.InTransit() || len(sat.Orders) != 2 {
		t.Fatalf("it left at once, or lost an order: %+v", sat.Orders)
	}
	if q := findUnit(t, w, sat.ID).OrderQueue; len(q) != 2 || q[1].Kind != protocol.OrderTransfer || q[1].Body != MoonID {
		t.Errorf("the snapshot says %+v", q)
	}
	for !sat.InTransit() && w.Tick() < 60*TickRate {
		w.Step(nil)
	}
	if !sat.InTransit() {
		t.Fatal("it never left")
	}
	for sat.InTransit() && w.Tick() < 300*TickRate {
		w.Step(nil)
	}
	if sat.Body != MoonID || sat.Pos.Norm().AngleTo(site.Norm()) > 0.02 {
		t.Errorf("it is on body %d", sat.Body)
	}
}
