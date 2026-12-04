package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// G3: a factory under construction takes a build queue (and a rally point).
// The queue costs nothing until the factory is finished; then production
// starts on its own. Destroying the site drops the queue with it.

// g3World has player 0's commander start a bot factory 40 away and steps
// until the site exists. It returns the world and the site.
func g3World(t *testing.T) (*World, *Unit) {
	t.Helper()
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	build(w, c, defs.BotFactory, nearDir(w, c.Pos.Norm(), 40), false)
	var f *Unit
	if !stepUntil(w, 30*TickRate, func() bool {
		fs := structuresOf(w, defs.BotFactory)
		if len(fs) == 1 {
			f = fs[0]
		}
		return f != nil && f.Built > 0
	}) {
		t.Fatal("factory site never started")
	}
	return w, f
}

// sameEconomy fails if the two worlds' players differ in any resource figure.
func sameEconomy(t *testing.T, tick uint64, a, b *World) {
	t.Helper()
	for i := range a.Players {
		pa, pb := a.Players[i], b.Players[i]
		if pa.Metal != pb.Metal || pa.Energy != pb.Energy {
			t.Fatalf("tick %d player %d: economy with queue %+v / %+v, without %+v / %+v",
				tick, pa.ID, pa.Metal, pa.Energy, pb.Metal, pb.Energy)
		}
	}
}

func TestQueueOnUnfinishedFactoryCostsNothingUntilFinished(t *testing.T) {
	w, f := g3World(t)
	ref, rf := g3World(t) // the same game without the queue
	if f.ID != rf.ID || f.Built != rf.Built {
		t.Fatal("reference world diverged before the queue")
	}

	w.Step([]protocol.Command{
		{Player: f.Owner, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.BotRaider, Count: 3},
		{Player: f.Owner, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{f.ID}, Body: f.Body, Pos: nearDir(w, f.Pos.Norm(), 80)},
	})
	ref.Step(nil)
	if len(f.Queue) != 3 || f.Built >= 1 {
		t.Fatalf("queue on unfinished factory: %v (built %.2f), want 3 raiders", f.Queue, f.Built)
	}
	if f.Rally == (mathx.Vec3{}) {
		t.Error("rally point not set on unfinished factory")
	}
	for _, u := range w.Snapshot().Units {
		if u.ID == f.ID && len(u.Queue) != 3 {
			t.Errorf("snapshot queue %v, want 3 entries", u.Queue)
		}
	}

	// Lockstep until the factory is finished: the queue never changes the
	// economy (no request, no spend) and no unit is produced.
	for f.Built < 1 {
		if w.Tick() > 120*TickRate {
			t.Fatalf("factory never finished (built %.2f)", f.Built)
		}
		w.Step(nil)
		ref.Step(nil)
		sameEconomy(t, w.Tick(), w, ref)
		if n := len(structuresOf(w, defs.BotRaider)); n != 0 {
			t.Fatalf("unfinished factory produced %d raiders", n)
		}
		if f.queueProgress() != 0 {
			t.Fatalf("unfinished factory made progress %.3f", f.queueProgress())
		}
	}

	// Finished: production starts by itself and the factory asks for resources.
	w.Step(nil)
	ref.Step(nil)
	if w.Players[0].Metal.Demand <= ref.Players[0].Metal.Demand {
		t.Fatalf("finished factory not producing: demand %v (without queue %v)",
			w.Players[0].Metal.Demand, ref.Players[0].Metal.Demand)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(structuresOf(w, defs.BotRaider)) == 1 }) {
		t.Fatalf("first raider never came out (queue %v)", f.Queue)
	}
	if r := structuresOf(w, defs.BotRaider)[0]; len(r.Orders) == 0 || r.Orders[0].Kind != OrderMove {
		t.Errorf("raider %d ignored the rally set before completion: %+v", r.ID, r.Orders)
	}
	if !stepUntil(w, 180*TickRate, func() bool { return len(structuresOf(w, defs.BotRaider)) == 3 }) {
		t.Fatalf("got %d raiders, want 3 (queue %v)", len(structuresOf(w, defs.BotRaider)), f.Queue)
	}
}

func TestDestroyedUnfinishedFactoryDropsQueue(t *testing.T) {
	w, f := g3World(t)
	ref, rf := g3World(t)
	w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdQueueUnit,
		Units: []protocol.EntityID{f.ID}, Def: defs.BotRaider, Count: 3}})
	ref.Step(nil)
	if len(f.Queue) != 3 {
		t.Fatalf("queue %v, want 3 raiders", f.Queue)
	}
	for range 2 * TickRate {
		w.Step(nil)
		ref.Step(nil)
	}
	if f.Built >= 1 {
		t.Fatal("factory finished before it could be destroyed; test needs a slower build")
	}
	// Destroyed by damage mid-construction, in both worlds. (Projectiles hit
	// after construction in Step; the overkill keeps this tick's growth from
	// lifting Health back above 0 when damage is applied between Steps.)
	w.damage(f, 10*f.Def.MaxHealth, w.Players[1].ID)
	ref.damage(rf, 10*rf.Def.MaxHealth, ref.Players[1].ID)
	for range 60 * TickRate {
		w.Step(nil)
		ref.Step(nil)
		sameEconomy(t, w.Tick(), w, ref)
	}
	if w.Unit(f.ID) != nil {
		t.Fatal("destroyed factory still in the world")
	}
	if n := len(structuresOf(w, defs.BotRaider)); n != 0 {
		t.Fatalf("destroyed factory produced %d raiders", n)
	}
	if d := w.Players[0].Metal.Demand + w.Players[0].Energy.Demand; d != 0 {
		t.Fatalf("player still has demand %v after the site died", d)
	}
}

func TestQueueOnUnfinishedFactoryDeterminism(t *testing.T) {
	run := func() uint64 {
		w, f := g3World(t)
		queue(w, f, defs.BotRaider, 2, false)
		queue(w, f, defs.BotFabricator, 1, false)
		for range 120 * TickRate {
			w.Step(nil)
		}
		if f.Built < 1 || len(structuresOf(w, defs.BotRaider)) == 0 {
			t.Fatalf("scenario did not produce (built %.2f, queue %v)", f.Built, f.Queue)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hash %x != %x", a, b)
	}
}
