package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/horde"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// crowd is two ticks, one after the other, of 10,000 bomb bots running into each
// other: some 60 of them have died in between.
func crowd(b testing.TB) (prev, curr protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo) {
	cfg := sim.DefaultConfig()
	k, err := horde.Find("bombs")
	if err != nil {
		b.Fatal(err)
	}
	battle, err := horde.Stage(sim.New(cfg), k, 5000)
	if err != nil {
		b.Fatal(err)
	}
	for range 40 {
		battle.Step(nil)
	}
	prev = battle.SnapshotFor(1)
	battle.Step(nil)
	catalog = map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		catalog[d.ID] = d
	}
	return prev, battle.SnapshotFor(1), catalog
}

// What the client works out once for every tick, on the thread that draws.
func BenchmarkCrowdTick(b *testing.B) {
	prev, curr, catalog := crowd(b)
	a := &App{catalog: catalog, curr: curr, prev: prev}
	b.Run("alerts", func(b *testing.B) {
		for range b.N {
			var t alertTracker
			t.note(prev, curr, 1, catalog)
		}
	})
	b.Run("effects", func(b *testing.B) {
		for range b.N {
			spawnEffects(prev, curr, catalog, flatGround, nil)
		}
	})
	b.Run("leaving", func(b *testing.B) {
		for range b.N {
			a.leavers = nil
			a.noteLeaving(prev, curr)
		}
	})
	b.Run("liftoffs", func(b *testing.B) {
		for range b.N {
			a.noteLiftoffs(prev, curr)
		}
	})
	b.Run("gates", func(b *testing.B) {
		for range b.N {
			gatePasses(prev.Units, curr.Units, catalog, nil)
		}
	})
	b.Run("loading", func(b *testing.B) {
		for range b.N {
			a.noteLoading(prev, curr)
		}
	})
}
