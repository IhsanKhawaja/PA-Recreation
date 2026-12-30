package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
)

func build(w *World, u *Unit, def protocol.DefID, pos mathx.Vec3, appendIt bool) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdBuild, Units: []protocol.EntityID{u.ID},
		Body: u.Body, Pos: pos, Def: def, Append: appendIt}})
}

func structuresOf(w *World, def protocol.DefID) []*Unit {
	var out []*Unit
	for _, u := range w.Units {
		if u.Def.ID == def {
			out = append(out, u)
		}
	}
	return out
}

func commander(w *World, i int) *Unit { return w.Unit(w.Players[i].Commander) }

// stepUntil steps until done() or max ticks; it reports whether done() held.
func stepUntil(w *World, max int, done func() bool) bool {
	for range max {
		if done() {
			return true
		}
		w.Step(nil)
	}
	return done()
}

// nearDir returns a direction a surface distance d from dir (toward +X or +Z).
func nearDir(w *World, dir mathx.Vec3, d float64) mathx.Vec3 {
	t := mathx.V3(1, 0, 0).ProjectOnPlane(dir)
	if t.Len() < 1e-3 {
		t = mathx.V3(0, 0, 1).ProjectOnPlane(dir)
	}
	dir, _ = advance(dir, t.Norm(), d/w.Bodies[0].Radius)
	return dir
}

// moveTo teleports u to direction dir.
func moveTo(w *World, u *Unit, dir mathx.Vec3) {
	b := w.Body(u.Body)
	u.Cell = b.Terrain.CellAt(dir)
	w.place(u, b, dir, u.Forward)
}

func TestCommanderBuildsExtractorAndIncomeRises(t *testing.T) {
	w := New(DefaultConfig())
	pl := allLand(w)
	c := commander(w, 0)
	spot := pl.Cells[pl.MetalSpots[0]]
	moveTo(w, c, nearDir(w, spot, 20))
	w.Step(nil)
	before := w.Players[0].Metal.Income

	build(w, c, defs.MetalExtractor, spot, false)
	ex := structuresOf(w, defs.MetalExtractor)
	if len(ex) != 1 || ex[0].Built >= 1 || ex[0].Owner != c.Owner {
		t.Fatalf("expected one unfinished extractor, got %v", ex)
	}
	if !ex[0].Pos.Norm().ApproxEq(spot, 1e-9) {
		t.Errorf("extractor not centered on the metal spot")
	}
	if !stepUntil(w, 20*TickRate, func() bool { return ex[0].Built >= 1 }) {
		t.Fatalf("extractor not finished in 20 s (built %.2f)", ex[0].Built)
	}
	if ex[0].Health != ex[0].Def.MaxHealth {
		t.Errorf("finished health %v, want %v", ex[0].Health, ex[0].Def.MaxHealth)
	}
	w.Step(nil)
	if got, want := w.Players[0].Metal.Income, before+ex[0].Def.Production.Metal; got != want {
		t.Errorf("metal income %v after extractor, want %v", got, want)
	}
	if len(c.Orders) != 0 {
		t.Errorf("commander still has orders %v", c.Orders)
	}
}

func TestBuildTimeMatchesBuildRate(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	site := nearDir(w, c.Pos.Norm(), 25)
	build(w, c, defs.EnergyPlant, site, false)
	e := structuresOf(w, defs.EnergyPlant)[0]
	ticks := 0
	stepUntil(w, 60*TickRate, func() bool { ticks++; return e.Built >= 1 })
	// metal / build rate seconds of progress (PA: build rate is metal per
	// second), plus the placement tick: 400 / 30 = 13.3 s = 267 ticks.
	d := defs.Get(defs.EnergyPlant)
	want := int(math.Round(d.Cost.Metal / c.Def.BuildRate * TickRate))
	if ticks < want-1 || ticks > want+3 {
		t.Fatalf("energy plant took %d ticks, want ~%d", ticks, want)
	}
}

func TestPlacementRejected(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	here := c.Pos.Norm()

	// Extractor off a metal spot (the commander never starts on one).
	build(w, c, defs.MetalExtractor, here, false)
	// Naval factory on land (every cell is land).
	build(w, c, defs.NavalFactory, here, true)
	for range 5 {
		w.Step(nil)
	}
	if n := len(w.Units); n != 2 {
		t.Fatalf("invalid placements created structures: %d units", n)
	}
	if len(c.Orders) != 0 {
		t.Fatalf("invalid build orders were accepted: %v", c.Orders)
	}
	if d := w.Players[0].Metal.Demand; d != 0 {
		t.Fatalf("invalid placement cost resources: demand %v", d)
	}

	// Overlap: a second structure on top of the first is rejected.
	site := nearDir(w, here, 20)
	build(w, c, defs.EnergyPlant, site, false)
	stepUntil(w, 30*TickRate, func() bool { return len(c.Orders) == 0 })
	build(w, c, defs.DefenseTurret, nearDir(w, site, 3), false)
	if len(c.Orders) != 0 || len(structuresOf(w, defs.DefenseTurret)) != 0 {
		t.Fatal("overlapping structure accepted")
	}
}

func TestNavalFactoryOnWater(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	c := commander(w, 0)
	// A coastal water cell: water for the naval factory, land next door.
	var site mathx.Vec3
	found := false
	for i, water := range pl.Water {
		if !water {
			continue
		}
		land := false
		for _, n := range pl.Neighbors[i] {
			land = land || !pl.Water[n]
		}
		if land {
			site, found = pl.Cells[i], true
			break
		}
	}
	if !found {
		t.Skip("no coast")
	}
	if !w.CanPlace(c.Owner, defs.Get(defs.NavalFactory), c.Body, site) {
		t.Fatal("naval factory rejected on water")
	}
	if w.CanPlace(c.Owner, defs.Get(defs.EnergyPlant), c.Body, site) {
		t.Fatal("land structure accepted on water")
	}
}

func TestBuilderWalksIntoRange(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	start := c.Pos.Norm()
	site := nearDir(w, start, 150)
	build(w, c, defs.EnergyPlant, site, false)
	var e []*Unit
	if !stepUntil(w, 30*TickRate, func() bool { e = structuresOf(w, defs.EnergyPlant); return len(e) == 1 }) {
		t.Fatal("structure never started")
	}
	r := w.Bodies[0].Radius
	if d := c.Pos.Norm().AngleTo(site) * r; d > c.Def.BuildRange+e[0].Def.Radius+1 {
		t.Fatalf("started building from %.1f away", d)
	}
	if d := c.Pos.Norm().AngleTo(start) * r; d < 50 {
		t.Fatalf("commander only moved %.1f", d)
	}
	if !stepUntil(w, 30*TickRate, func() bool { return e[0].Built >= 1 }) {
		t.Fatal("structure not finished")
	}
	if len(c.Orders) != 0 {
		t.Fatalf("leftover orders %v", c.Orders)
	}
}

// A site on another island: the builder walks as close as it can, then the
// build order is dropped instead of retrying forever.
func TestUnreachableSiteDropsOrder(t *testing.T) {
	w := New(DefaultConfig())
	b := w.Bodies[0]
	pl := b.Terrain
	c := commander(w, 0)
	site := nearDir(w, c.Pos.Norm(), 150)
	island := func(center mathx.Vec3, r float64) {
		for i, cell := range pl.Cells {
			if cell.AngleTo(center)*b.Radius <= r {
				pl.Water[i] = false
			}
		}
	}
	for i := range pl.Water {
		pl.Water[i] = true
	}
	island(c.Pos.Norm(), 30)
	island(site, 30)
	b.Nav = nav.FromPlanet(pl)

	start := c.Pos.Norm()
	build(w, c, defs.EnergyPlant, site, false)
	if len(c.Orders) == 0 {
		t.Fatal("build order rejected up front; this test needs it accepted")
	}
	if !stepUntil(w, 30*TickRate, func() bool { return len(c.Orders) == 0 }) {
		t.Fatalf("order not dropped: %v", c.Orders)
	}
	if d := c.Pos.Norm().AngleTo(start) * b.Radius; d < 10 {
		t.Fatalf("commander never tried to approach (moved %.1f)", d)
	}
	if len(structuresOf(w, defs.EnergyPlant)) != 0 {
		t.Fatal("structure placed out of range")
	}
}

func TestGroupBuildAssists(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	fab := w.SpawnUnit(defs.Get(defs.BotFabricator), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 5))
	site := nearDir(w, c.Pos.Norm(), 20)
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdBuild, Units: []protocol.EntityID{c.ID, fab.ID},
		Body: c.Body, Pos: site, Def: defs.EnergyPlant}})
	if !stepUntil(w, 30*TickRate, func() bool { return len(c.Orders) == 0 && len(fab.Orders) == 0 }) {
		t.Fatal("builders never finished")
	}
	e := structuresOf(w, defs.EnergyPlant)
	if len(e) != 1 || e[0].Built < 1 {
		t.Fatalf("want one finished plant, got %v", e)
	}
	// Combined rate 37 → 400/37 ≈ 10.8 s instead of 13.3 s alone.
	if alone := defs.Get(defs.EnergyPlant).Cost.Metal / c.Def.BuildRate; w.Tick() >= uint64(alone*TickRate) {
		t.Fatalf("assist did not speed up the build: %d ticks", w.Tick())
	}
}

func TestStallAndResume(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	broke := *c.Def
	broke.Production = protocol.Cost{}
	broke.Storage = protocol.Cost{}
	c.Def = &broke
	w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 0, 0

	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 20), false)
	e := structuresOf(w, defs.EnergyPlant)[0]
	for range 5 * TickRate {
		w.Step(nil)
	}
	if e.Built != 0 {
		t.Fatalf("build progressed with no resources: %v", e.Built)
	}
	broke.Production = protocol.Cost{Metal: 100, Energy: 5000} // the commander drains 58 E per metal
	if !stepUntil(w, 30*TickRate, func() bool { return e.Built >= 1 }) {
		t.Fatalf("build did not resume: %v", e.Built)
	}
}

func TestStopLeavesPartialStructure(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 20), false)
	for range 40 {
		w.Step(nil)
	}
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdStop, Units: []protocol.EntityID{c.ID}}})
	e := structuresOf(w, defs.EnergyPlant)[0]
	built := e.Built
	for range 40 {
		w.Step(nil)
	}
	if built <= 0 || built >= 1 || e.Built != built {
		t.Fatalf("after stop: built %v then %v", built, e.Built)
	}
}

func factoryFor(t *testing.T, w *World, def protocol.DefID) *Unit {
	t.Helper()
	c := commander(w, 0)
	f := w.SpawnUnit(defs.Get(def), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 60))
	if f == nil {
		t.Fatal("spawn failed")
	}
	return f
}

func queue(w *World, f *Unit, def protocol.DefID, n int, cancel bool) {
	k := protocol.CmdQueueUnit
	if cancel {
		k = protocol.CmdCancelQueue
	}
	w.Step([]protocol.Command{{Player: f.Owner, Kind: k, Units: []protocol.EntityID{f.ID}, Def: def, Count: n, Append: true}})
}

func TestFactoryQueueProducesInOrder(t *testing.T) {
	w := New(DefaultConfig())
	pl := allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	queue(w, f, defs.BotRaider, 1, false)
	queue(w, f, defs.BotFabricator, 1, false)
	queue(w, f, defs.BotHeavy, 1, false)
	firstNew := f.ID + 1
	var made []*Unit
	var out []float64 // how far from the factory each came out; it walks on from there
	ok := stepUntil(w, 120*TickRate, func() bool {
		made = made[:0]
		for _, u := range w.Units {
			if u.ID >= firstNew {
				if made = append(made, u); len(out) < len(made) {
					out = append(out, surfaceDist(w.Bodies[0], u.Pos, f.Pos))
				}
			}
		}
		return len(made) == 3
	})
	if !ok {
		t.Fatalf("produced %d of 3", len(made))
	}
	want := []protocol.DefID{defs.BotRaider, defs.BotFabricator, defs.BotHeavy}
	for i, u := range made {
		if u.Def.ID != want[i] {
			t.Errorf("unit %d is %s, want %s", i, u.Def.ID, want[i])
		}
		if u.Built != 1 || u.Owner != f.Owner {
			t.Errorf("unit %d: built %v owner %v", i, u.Built, u.Owner)
		}
		if pl.Water[u.Cell] {
			t.Errorf("land unit %d spawned on water", i)
		}
		d := out[i]
		if d < f.Def.Radius || d > f.Def.Radius+3*u.Def.Radius+5 {
			t.Errorf("unit %d spawned %.1f from the factory center", i, d)
		}
	}
	if len(f.Queue) != 0 {
		t.Errorf("queue not empty: %v", f.Queue)
	}
}

func TestNavalFactoryOutputOnWater(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	for i := range pl.Water {
		pl.Water[i] = true // an ocean world: naval units must spawn on water
	}
	c := commander(w, 0)
	f := w.SpawnUnit(defs.Get(defs.NavalFactory), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 60))
	queue(w, f, defs.NavalFrigate, 1, false)
	var boat *Unit
	if !stepUntil(w, 60*TickRate, func() bool {
		if s := structuresOf(w, defs.NavalFrigate); len(s) == 1 {
			boat = s[0]
		}
		return boat != nil
	}) {
		t.Fatal("no frigate")
	}
	if boat.Layer != protocol.LayerNaval || !pl.Water[boat.Cell] {
		t.Fatalf("frigate layer %v on water %v", boat.Layer, pl.Water[boat.Cell])
	}
}

func TestCancelQueue(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.VehicleFactory)
	queue(w, f, defs.VehicleTank, 3, false)
	queue(w, f, defs.VehicleAA, 1, false)
	queue(w, f, defs.VehicleTank, 2, true) // cancels the two most recent tanks
	if want := []protocol.DefID{defs.VehicleTank, defs.VehicleAA}; !equalIDs(f.Queue, want) {
		t.Fatalf("queue %v, want %v", f.Queue, want)
	}
	for range 40 {
		w.Step(nil)
	}
	if f.build.progress <= 0 {
		t.Fatal("factory not producing")
	}
	queue(w, f, defs.VehicleTank, 1, true) // cancel the tank in production
	w.Step(nil)
	if !equalIDs(f.Queue, []protocol.DefID{defs.VehicleAA}) {
		t.Fatalf("queue %v", f.Queue)
	}
	if f.build.def != defs.VehicleAA || f.build.progress > 0.015 {
		t.Fatalf("progress not reset after cancelling the current item: %+v", f.build)
	}
}

func equalIDs(a, b []protocol.DefID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestUnfinishedFactoryDoesNotProduce(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	f.Built = 0.5
	queue(w, f, defs.BotRaider, 1, false)
	for range 20 * TickRate {
		w.Step(nil)
	}
	if len(w.Units) != 3 {
		t.Fatalf("unfinished factory produced: %d units", len(w.Units))
	}
}

func TestConstructionDeterminism(t *testing.T) {
	run := func() uint64 {
		w := New(DefaultConfig())
		c := commander(w, 0)
		pl := w.Bodies[0].Terrain
		best := pl.MetalSpots[0]
		for _, s := range pl.MetalSpots {
			if pl.Cells[s].AngleTo(c.Pos.Norm()) < pl.Cells[best].AngleTo(c.Pos.Norm()) {
				best = s
			}
		}
		build(w, c, defs.MetalExtractor, pl.Cells[best], false)
		build(w, c, defs.BotFactory, nearDir(w, c.Pos.Norm(), 40), true)
		for range 60 * TickRate {
			w.Step(nil)
		}
		for _, u := range w.Units {
			if u.Def.ID == defs.BotFactory && u.Built >= 1 {
				queue(w, u, defs.BotRaider, 2, false)
			}
		}
		for range 30 * TickRate {
			w.Step(nil)
		}
		if n := len(structuresOf(w, defs.BotRaider)); n != 2 {
			t.Fatalf("scenario produced %d raiders, want 2", n)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hash %x != %x", a, b)
	}
}

func TestBuildDistance(t *testing.T) {
	// Guard the helper used by the tests above.
	w := New(DefaultConfig())
	d := mathx.V3(0, 1, 0)
	n := nearDir(w, d, 50)
	if got := n.AngleTo(d) * w.Bodies[0].Radius; math.Abs(got-50) > 1e-6 {
		t.Fatalf("nearDir distance %v", got)
	}
}

func TestSnapshotCarriesFactoryQueue(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.VehicleFactory)
	queue(w, f, defs.VehicleTank, 2, false)
	queue(w, f, defs.VehicleAA, 1, false)
	var got []protocol.DefID
	snap := w.Snapshot()
	for _, u := range snap.Units {
		if u.ID == f.ID {
			got = u.Queue
		}
	}
	want := []protocol.DefID{defs.VehicleTank, defs.VehicleTank, defs.VehicleAA}
	if !equalIDs(got, want) {
		t.Fatalf("snapshot queue %v, want %v", got, want)
	}
	// The snapshot must not share memory with the World.
	got[0] = defs.VehicleAA
	if f.Queue[0] != defs.VehicleTank {
		t.Fatal("snapshot queue aliases the factory's queue")
	}
	for _, u := range snap.Units {
		if u.ID != f.ID && u.Queue != nil {
			t.Errorf("unit %d (%s) has a queue in the snapshot: %v", u.ID, u.Def, u.Queue)
		}
	}
}

// E1: a factory draws energy only while it is producing. At full speed its
// energy demand is metal rate × the factory's EnergyPerMetal (E2); once the queue is empty the factory asks for nothing
// and storage refills at the player's income.
func TestFactoryDrawsEnergyOnlyWhileProducing(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	p := &w.Players[0]
	w.Step(nil)
	if p.Energy.Demand != 0 {
		t.Fatalf("idle factory: energy demand %v, want 0", p.Energy.Demand)
	}

	queue(w, f, defs.BotRaider, 1, false)
	w.Step(nil)
	req := econ.RequestFor(defs.Get(defs.BotRaider).Cost, f.Def.BuildRate)
	if want := float64(req.Metal * f.Def.EnergyPerMetal); want <= req.Metal || math.Abs(p.Energy.Demand-want) > 1e-9 {
		t.Fatalf("producing: energy demand %v, want %v (metal %v x EPM %v)", p.Energy.Demand, want, req.Metal, f.Def.EnergyPerMetal)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(f.Queue) == 0 }) {
		t.Fatal("raider never finished")
	}
	w.Step(nil)
	if p.Energy.Demand != 0 {
		t.Fatalf("queue done: energy demand %v, want 0", p.Energy.Demand)
	}
	before := p.Energy.Stored
	w.Step(nil)
	if want := min(p.Energy.Capacity, before+float64(p.Energy.Income*TickDT)); math.Abs(p.Energy.Stored-want) > 1e-9 {
		t.Fatalf("idle factory: energy storage %v after a tick, want %v (income only)", p.Energy.Stored, want)
	}
}
