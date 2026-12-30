package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// T10: assist order, factory rally points, production progress.

func assist(w *World, u *Unit, target protocol.EntityID, appendIt bool) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdAssist, Units: []protocol.EntityID{u.ID},
		Target: target, Append: appendIt}})
}

func setRally(w *World, f *Unit, pos mathx.Vec3) {
	w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{f.ID},
		Body: f.Body, Pos: pos}})
}

// plantTicks has the commander build an energy plant 20 away; with helper it
// also spawns a fabricator 40 away that is told to assist once the plant
// exists. It returns the ticks until the plant is finished.
func plantTicks(t *testing.T, helper bool) int {
	t.Helper()
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	var fab *Unit
	if helper {
		fab = w.SpawnUnit(defs.Get(defs.BotFabricator), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -40))
	}
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 20), false)
	ps := structuresOf(w, defs.EnergyPlant)
	if len(ps) != 1 {
		t.Fatalf("want one plant site, got %d", len(ps))
	}
	p := ps[0]
	if helper {
		assist(w, fab, p.ID, false)
		if len(fab.Orders) == 0 || fab.Orders[len(fab.Orders)-1].Kind != OrderBuild || fab.Orders[len(fab.Orders)-1].Target != p.ID {
			t.Fatalf("assist order not accepted: %+v", fab.Orders)
		}
	}
	start := w.Tick()
	if !stepUntil(w, 60*TickRate, func() bool { return p.Built >= 1 }) {
		t.Fatalf("plant not finished (built %.2f)", p.Built)
	}
	if helper && len(fab.Orders) != 0 {
		t.Errorf("helper kept orders after the build finished: %+v", fab.Orders)
	}
	return int(w.Tick() - start)
}

func TestAssistUnfinishedStructureFinishesFaster(t *testing.T) {
	solo, helped := plantTicks(t, false), plantTicks(t, true)
	if helped >= solo*9/10 {
		t.Fatalf("assist did not speed up the build: solo %d ticks, helped %d", solo, helped)
	}
}

func TestAssistRejected(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	enemy := commander(w, 1)
	fab := w.SpawnUnit(defs.Get(defs.BotFabricator), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 5))
	done := w.SpawnUnit(defs.Get(defs.EnergyPlant), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 30))
	theirs := w.SpawnUnit(defs.Get(defs.EnergyPlant), enemy.Owner, c.Body, nearDir(w, c.Pos.Norm(), -30))
	theirs.Built = 0.5
	raider := w.SpawnUnit(defs.Get(defs.BotRaider), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 10))
	mine := w.SpawnUnit(defs.Get(defs.EnergyPlant), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 60))
	mine.Built = 0.5

	for _, tc := range []struct {
		name   string
		u      *Unit
		target protocol.EntityID
	}{
		{"finished non-factory", fab, done.ID},
		{"enemy structure", fab, theirs.ID},
		{"a mobile unit", fab, raider.ID},
		{"missing target", fab, 9999},
		{"not a builder", raider, mine.ID},
	} {
		assist(w, tc.u, tc.target, false)
		// Only build/assist orders count: the idle raider may engage the
		// enemy site it sees (T15 sight engagement).
		if slices.ContainsFunc(tc.u.Orders, func(o Order) bool { return o.Kind == OrderBuild || o.Kind == OrderAssist }) {
			t.Errorf("%s: assist accepted: %+v", tc.name, tc.u.Orders)
		}
	}
	// Control: the same fabricator accepts a valid target.
	assist(w, fab, mine.ID, false)
	if len(fab.Orders) == 0 {
		t.Fatal("valid assist rejected")
	}
}

// raiderTicks queues one raider on a fresh bot factory, optionally with a
// fabricator assisting it, and returns the ticks until the raider exists.
func raiderTicks(t *testing.T, helper bool) (int, *World, *Unit) {
	t.Helper()
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	var fab *Unit
	if helper {
		fab = w.SpawnUnit(defs.Get(defs.BotFabricator), f.Owner, f.Body, nearDir(w, f.Pos.Norm(), 25))
		assist(w, fab, f.ID, false)
		if len(fab.Orders) == 0 || fab.Orders[len(fab.Orders)-1].Kind != OrderAssist {
			t.Fatalf("factory assist not accepted: %+v", fab.Orders)
		}
	}
	queue(w, f, defs.BotRaider, 1, false)
	start := w.Tick()
	if !stepUntil(w, 60*TickRate, func() bool { return len(structuresOf(w, defs.BotRaider)) == 1 }) {
		t.Fatal("raider not produced")
	}
	return int(w.Tick() - start), w, fab
}

func TestAssistFactoryProduction(t *testing.T) {
	solo, _, _ := raiderTicks(t, false)
	helped, w, fab := raiderTicks(t, true)
	if helped >= solo*9/10 {
		t.Fatalf("factory assist did not speed up production: solo %d ticks, helped %d", solo, helped)
	}
	// The helper keeps assisting (idle factory) until stopped or the factory dies.
	for range 20 {
		w.Step(nil)
	}
	if len(fab.Orders) != 1 || fab.Orders[0].Kind != OrderAssist {
		t.Fatalf("assist order ended with an empty queue: %+v", fab.Orders)
	}
	f := w.Unit(fab.Orders[0].Target)
	f.Health = 0
	w.Step(nil)
	w.Step(nil)
	if len(fab.Orders) != 0 {
		t.Fatalf("assist order survived the factory: %+v", fab.Orders)
	}
}

// helperWithPlans is a fabricator told to help a finished factory and then to
// build an energy plant.
func helperWithPlans(t *testing.T, items int, repeat bool) (w *World, f, fab *Unit) {
	t.Helper()
	w = New(DefaultConfig())
	allLand(w)
	f = factoryFor(t, w, defs.BotFactory)
	w.player(f.Owner).Metal.Stored = 1000
	if items > 0 {
		queue(w, f, defs.BotRaider, items, false)
	}
	if repeat {
		w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{f.ID}, Count: 1}})
	}
	fab = w.SpawnUnit(defs.Get(defs.BotFabricator), f.Owner, f.Body, nearDir(w, f.Pos.Norm(), 25))
	ids := []protocol.EntityID{fab.ID}
	w.Step([]protocol.Command{
		{Player: f.Owner, Kind: protocol.CmdAssist, Units: ids, Target: f.ID},
		{Player: f.Owner, Kind: protocol.CmdBuild, Units: ids, Def: defs.EnergyPlant, Body: f.Body, Pos: nearDir(w, f.Pos.Norm(), 70), Append: true},
	})
	return w, f, fab
}

// A builder helping a factory goes on to what was ordered after that: once the
// queue is empty, once the item in production is done if the queue goes round,
// and at once if there is nothing to help with.
func TestAssistFactoryMovesOn(t *testing.T) {
	built := func(w *World) func() bool {
		return func() bool { ps := structuresOf(w, defs.EnergyPlant); return len(ps) == 1 && ps[0].Built >= 1 }
	}
	made := func(w *World) int { return len(structuresOf(w, defs.BotRaider)) }

	w, _, fab := helperWithPlans(t, 3, false)
	if !stepUntil(w, 120*TickRate, func() bool {
		return len(fab.Orders) > 0 && fab.Orders[len(fab.Orders)-1].Kind == OrderBuild && fab.Orders[0].Kind != OrderAssist && made(w) > 0
	}) {
		t.Fatalf("still helping: %+v", fab.Orders)
	}
	if n := made(w); n != 3 {
		t.Errorf("left with %d of 3 raiders made", n)
	}
	if !stepUntil(w, 120*TickRate, built(w)) {
		t.Errorf("the plant was never built: %+v", fab.Orders)
	}

	w, f, fab := helperWithPlans(t, 1, true)
	if !stepUntil(w, 120*TickRate, built(w)) {
		t.Errorf("a queue that goes round kept its helper: %+v", fab.Orders)
	}
	if len(f.Queue) == 0 {
		t.Error("setup: the queue should go round")
	}

	w, _, fab = helperWithPlans(t, 0, false)
	for range 3 {
		w.Step(nil)
	}
	if len(fab.Orders) == 0 || fab.Orders[len(fab.Orders)-1].Kind != OrderBuild || fab.Orders[0].Kind == OrderAssist {
		t.Errorf("waits at an idle factory: %+v", fab.Orders)
	}
}

// The silo of the match: with its missile made and no room for a second, its
// helpers go and build what was ordered next.
func TestAssistSiloMovesOnOnceLoaded(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	silo := factoryFor(t, w, defs.NukeLauncher)
	queue(w, silo, defs.NukeMissile, 2, false)
	fab := w.SpawnUnit(defs.Get(defs.BotFabricator), silo.Owner, silo.Body, nearDir(w, silo.Pos.Norm(), 30))
	ids := []protocol.EntityID{fab.ID}
	w.Step([]protocol.Command{
		{Player: silo.Owner, Kind: protocol.CmdAssist, Units: ids, Target: silo.ID},
		{Player: silo.Owner, Kind: protocol.CmdBuild, Units: ids, Def: defs.EnergyPlant, Body: silo.Body, Pos: nearDir(w, silo.Pos.Norm(), 80), Append: true},
	})
	for range 5 * TickRate {
		w.Step(nil)
	}
	if len(fab.Orders) != 2 || fab.Orders[0].Kind != OrderAssist {
		t.Fatalf("setup: should be helping with the missile: %+v", fab.Orders)
	}
	silo.build.progress = 1
	w.Step(nil)
	w.Step(nil)
	if silo.Ammo != 1 || len(silo.Queue) != 1 {
		t.Fatalf("setup: want one missile ready and one waiting, have %d and %d", silo.Ammo, len(silo.Queue))
	}
	if len(fab.Orders) == 0 || fab.Orders[0].Kind == OrderAssist {
		t.Errorf("still helping a full silo: %+v", fab.Orders)
	}
}

func TestRallyPointGivesSpawnedUnitsAMoveOrder(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	rally := nearDir(w, f.Pos.Norm(), 50).Scale(w.Bodies[0].Radius)
	setRally(w, f, rally)
	if f.Rally != rally {
		t.Fatalf("rally not set: %v", f.Rally)
	}
	queue(w, f, defs.BotRaider, 1, false)
	var r *Unit
	if !stepUntil(w, 60*TickRate, func() bool {
		rs := structuresOf(w, defs.BotRaider)
		if len(rs) == 1 {
			r = rs[0]
		}
		return r != nil
	}) {
		t.Fatal("raider not produced")
	}
	if len(r.Orders) != 1 || r.Orders[0].Kind != OrderMove || r.Orders[0].Pos != rally || r.Orders[0].Body != f.Body {
		t.Fatalf("spawned unit orders %+v, want a move to the rally point", r.Orders)
	}
	b := w.Bodies[0]
	if !stepUntil(w, 30*TickRate, func() bool { return len(r.Orders) == 0 }) {
		t.Fatal("raider never arrived")
	}
	if d := surfaceDist(b, r.Pos, rally); d > 10 {
		t.Fatalf("raider stopped %.1f from the rally point", d)
	}

	// Clearing the rally point: the next unit only steps out of the exit.
	setRally(w, f, mathx.Vec3{})
	queue(w, f, defs.BotRaider, 1, false)
	if !stepUntil(w, 60*TickRate, func() bool { return len(structuresOf(w, defs.BotRaider)) == 2 }) {
		t.Fatal("second raider not produced")
	}
	if r2 := structuresOf(w, defs.BotRaider)[1]; len(r2.Orders) != 1 || surfaceDist(b, r2.Orders[0].Pos, f.Pos) > f.Def.Radius+40 {
		t.Fatalf("unit from a factory without rally got orders: %+v", r2.Orders)
	}
}

func TestRallyOnlyForFactories(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	plant := w.SpawnUnit(defs.Get(defs.EnergyPlant), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 30))
	f := factoryFor(t, w, defs.BotFactory)
	f.Built = 0.5
	pos := nearDir(w, c.Pos.Norm(), 80)
	for _, u := range []*Unit{c, plant} {
		setRally(w, u, pos)
		if u.Rally != (mathx.Vec3{}) || len(u.Orders) != 0 {
			t.Errorf("%s accepted a rally point", u.Def.ID)
		}
	}
	// An unfinished factory may take a rally point (set it while it builds).
	setRally(w, f, pos)
	if f.Rally != pos {
		t.Errorf("unfinished factory rejected a rally point")
	}
	// Enemy commands are ignored.
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{f.ID}, Body: f.Body}})
	if f.Rally != pos {
		t.Errorf("enemy changed the rally point")
	}
}

func TestQueueProgressInSnapshot(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	progress := func() float64 {
		for _, u := range w.Snapshot().Units {
			if u.ID == f.ID {
				return u.QueueProgress
			}
		}
		t.Fatal("factory missing from snapshot")
		return 0
	}
	if p := progress(); p != 0 {
		t.Fatalf("empty queue progress %v", p)
	}
	queue(w, f, defs.BotHeavy, 2, false)
	for range 30 {
		w.Step(nil)
	}
	p := progress()
	if p <= 0 || p >= 1 || p != f.build.progress {
		t.Fatalf("snapshot progress %v, internal %v", p, f.build.progress)
	}
	// Cancelling the item in production resets the progress shown.
	queue(w, f, defs.BotHeavy, 2, true)
	if p := progress(); p != 0 {
		t.Fatalf("progress after cancel %v", p)
	}
}

func TestHashCoversRally(t *testing.T) {
	a, b := New(DefaultConfig()), New(DefaultConfig())
	fa := a.SpawnUnit(defs.Get(defs.BotFactory), 1, 1, mathx.V3(0, 1, 0))
	b.SpawnUnit(defs.Get(defs.BotFactory), 1, 1, mathx.V3(0, 1, 0))
	if a.Hash() != b.Hash() {
		t.Fatal("identical worlds differ")
	}
	fa.Rally = mathx.V3(0, 0, 500)
	if a.Hash() == b.Hash() {
		t.Fatal("Hash ignores the rally point")
	}
}

// A builder pushed out of range of a structure it already started walks back
// and keeps building, however often it happens (bug found by PR #43: the
// order used to be dropped on the second approach, abandoning the structure).
func TestBuilderReapproachesAfterBeingPushedAway(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	home := c.Pos.Norm()
	build(w, c, defs.EnergyPlant, nearDir(w, home, 20), false)
	ps := structuresOf(w, defs.EnergyPlant)
	if len(ps) != 1 {
		t.Fatalf("want one plant site, got %d", len(ps))
	}
	p := ps[0]
	for push := range 3 {
		before := p.Built
		moveTo(w, c, nearDir(w, home, -80))
		if w.inBuildRange(c, p.Def, p.Pos) {
			t.Fatal("teleport did not leave build range; the test needs it out of range")
		}
		if !stepUntil(w, 30*TickRate, func() bool { return p.Built >= 1 || p.Built > before+0.05 }) {
			t.Fatalf("push %d: builder abandoned the structure at %.3f (orders %+v)", push, p.Built, c.Orders)
		}
	}
	if !stepUntil(w, 60*TickRate, func() bool { return p.Built >= 1 }) {
		t.Fatalf("structure not finished: %.3f (orders %+v)", p.Built, c.Orders)
	}
}

func TestRallyAndAssistDeterminism(t *testing.T) {
	run := func() uint64 {
		w := New(DefaultConfig())
		f := factoryFor(t, w, defs.BotFactory)
		fab := w.SpawnUnit(defs.Get(defs.BotFabricator), f.Owner, f.Body, nearDir(w, f.Pos.Norm(), 25))
		setRally(w, f, nearDir(w, f.Pos.Norm(), 60).Scale(w.Bodies[0].Radius))
		assist(w, fab, f.ID, false)
		queue(w, f, defs.BotRaider, 3, false)
		for range 40 * TickRate {
			w.Step(nil)
		}
		if n := len(structuresOf(w, defs.BotRaider)); n != 3 {
			t.Fatalf("scenario produced %d raiders, want 3", n)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("runs differ: %x != %x", a, b)
	}
}
