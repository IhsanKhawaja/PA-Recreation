package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func setRepeat(w *World, f *Unit, on int) {
	w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{f.ID}, Count: on}})
}

// A repeating factory builds its queue round and round, in order, and stops
// after what is left once it is switched off.
func TestRepeatGoesRound(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	queue(w, f, defs.BotFabricator, 1, false)
	queue(w, f, defs.BotRaider, 1, false)
	setRepeat(w, f, 1)
	if s := w.SnapshotFor(f.Owner); !findState(s, f.ID).Repeat {
		t.Fatal("the owner's snapshot doesn't say that the factory repeats")
	}

	var made []protocol.DefID
	next := w.nextID
	watch := func(n int) {
		t.Helper()
		for range 600 * TickRate {
			w.Players[f.Owner-1].Metal.Stored, w.Players[f.Owner-1].Energy.Stored = 1000, 1000
			w.Step(nil)
			for _, u := range w.Units {
				if u.ID >= next && u.Def.Kind == protocol.DefUnit && u.Owner == f.Owner {
					made = append(made, u.Def.ID)
					next = u.ID + 1
				}
			}
			if len(made) >= n {
				return
			}
		}
		t.Fatalf("made %v, want %d units", made, n)
	}
	watch(5)
	if want := []protocol.DefID{defs.BotFabricator, defs.BotRaider, defs.BotFabricator, defs.BotRaider, defs.BotFabricator}; !equalIDs(made, want) {
		t.Fatalf("made %v, want %v", made, want)
	}
	if len(f.Queue) != 2 {
		t.Fatalf("queue %v, want the same two all along", f.Queue)
	}

	setRepeat(w, f, 0)
	watch(7)
	for range 5 * TickRate {
		w.Step(nil)
	}
	if len(f.Queue) != 0 {
		t.Fatalf("queue %v after the repeat was switched off", f.Queue)
	}
}

// Taking the only item off a repeating factory's queue ends it.
func TestRepeatCancel(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	queue(w, f, defs.BotFabricator, 1, false)
	setRepeat(w, f, 1)
	queue(w, f, defs.BotFabricator, 1, true)
	for range 60 * TickRate {
		w.Step(nil)
	}
	if len(f.Queue) != 0 || !f.repeat {
		t.Fatalf("queue %v, repeat %v: want an empty queue that would still repeat", f.Queue, f.repeat)
	}
}

func TestRepeatIsState(t *testing.T) {
	a, b := New(DefaultConfig()), New(DefaultConfig())
	allLand(a)
	allLand(b)
	fa, fb := factoryFor(t, a, defs.BotFactory), factoryFor(t, b, defs.BotFactory)
	setRepeat(a, fa, 1)
	b.Step(nil)
	if a.Hash() == b.Hash() {
		t.Fatal("two worlds that will play differently have the same hash")
	}
	setRepeat(a, fa, 0)
	b.Step(nil)
	if a.Hash() != b.Hash() {
		t.Fatal("switching it on and off again left something behind")
	}
	// Only its owner's structures that build, and nobody else, are told.
	c := commander(a, 0)
	a.Step([]protocol.Command{
		{Player: 2, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{fa.ID}, Count: 1},
		{Player: 1, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{c.ID}, Count: 1},
	})
	if fa.repeat || c.repeat {
		t.Fatalf("factory %v, commander %v: want neither", fa.repeat, c.repeat)
	}
	setRepeat(b, fb, 1)
	if s := b.SnapshotFor(2); hasUnit(s, fb.ID) && findState(s, fb.ID).Repeat {
		t.Fatal("the enemy is told what a factory does")
	}
}

func findState(s protocol.Snapshot, id protocol.EntityID) protocol.UnitState {
	for _, u := range s.Units {
		if u.ID == id {
			return u
		}
	}
	return protocol.UnitState{}
}

// What is ordered out of turn comes right after the unit in production, in the
// order given, and doesn't go round with a repeated queue.
func TestQueueFirst(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	first := func(d protocol.DefID, n int) {
		w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdQueueFirst, Units: []protocol.EntityID{f.ID}, Def: d, Count: n}})
	}
	w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdRepeat, Units: []protocol.EntityID{f.ID}, Count: 1}})
	queue(w, f, defs.BotRaider, 1, false)
	queue(w, f, defs.BotHeavy, 1, false)
	w.Step(nil)
	first(defs.BotFabricator, 1)
	first(defs.BotAA, 2)
	if want := []protocol.DefID{defs.BotRaider, defs.BotFabricator, defs.BotAA, defs.BotAA, defs.BotHeavy}; !equalIDs(f.Queue, want) {
		t.Fatalf("queue %v, want %v", f.Queue, want)
	}
	queue(w, f, defs.BotAA, 1, true) // takes the second one back
	if want := []protocol.DefID{defs.BotRaider, defs.BotFabricator, defs.BotAA, defs.BotHeavy}; !equalIDs(f.Queue, want) {
		t.Fatalf("after taking one back: %v, want %v", f.Queue, want)
	}
	w.Players[f.Owner-1].Metal.Stored = 1e5
	if !stepUntil(w, 120*TickRate, func() bool { return len(f.Queue) == 2 }) {
		t.Fatalf("queue %v: what came out of turn should be gone", f.Queue)
	}
	for range 60 * TickRate {
		w.Step(nil)
		if slices.Contains(f.Queue, defs.BotFabricator) || slices.Contains(f.Queue, defs.BotAA) {
			t.Fatalf("it went round: %v", f.Queue)
		}
	}
	if f.once != 0 || f.onceIn {
		t.Errorf("left over: %d %v", f.once, f.onceIn)
	}
	// Into an empty queue.
	w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdStop, Units: []protocol.EntityID{f.ID}}})
	queue(w, f, defs.BotRaider, 9, true)
	queue(w, f, defs.BotHeavy, 9, true)
	first(defs.BotFabricator, 1)
	if !stepUntil(w, 30*TickRate, func() bool { return len(f.Queue) == 0 }) {
		t.Errorf("queue %v, want it built once", f.Queue)
	}
}
