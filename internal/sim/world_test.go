package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

func TestStepAdvancesOneTick(t *testing.T) {
	w := New(DefaultConfig())
	for i := 0; i < 100; i++ {
		w.Step(nil)
	}
	if w.Tick() != 100 {
		t.Fatalf("tick = %d, want 100", w.Tick())
	}
	if s := w.Snapshot(); s.Tick != 100 {
		t.Fatalf("snapshot tick = %d, want 100", s.Tick)
	}
}

func TestEntityIDsMonotonic(t *testing.T) {
	w := New(DefaultConfig())
	prev := protocol.EntityID(0)
	for i := 0; i < 1000; i++ {
		id := w.NewEntityID()
		if id <= prev {
			t.Fatalf("id %d not greater than previous %d", id, prev)
		}
		prev = id
	}
}

func TestBodiesAndPlayers(t *testing.T) {
	w := New(DefaultConfig())
	if len(w.Bodies) != 1 || w.Body(1) == nil || w.Body(1).Radius != 500 {
		t.Fatalf("expected one body of radius 500, got %+v", w.Bodies)
	}
	if w.Body(99) != nil {
		t.Fatal("Body(99) should be nil")
	}
	if len(w.Players) != 2 || w.Players[0].ID != 1 || w.Players[1].ID != 2 {
		t.Fatalf("players = %+v", w.Players)
	}
}

func TestBodyVelocityIntegrates(t *testing.T) {
	w := New(DefaultConfig())
	w.Bodies[0].Vel = mathx.V3(TickRate, 0, 0) // TickRate units/s = 1 unit per tick
	for i := 0; i < 10; i++ {
		w.Step(nil)
	}
	if got := w.Bodies[0].Pos; !got.ApproxEq(mathx.V3(10, 0, 0), 1e-9) {
		t.Fatalf("body pos = %v, want (10,0,0)", got)
	}
}

// Same seed + same inputs must give the same state, including RNG draws.
func TestDeterminism(t *testing.T) {
	run := func(seed uint64) uint64 {
		cfg := DefaultConfig()
		cfg.Seed = seed
		w := New(cfg)
		for i := 0; i < 1000; i++ {
			w.Rand().Float64()
			w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop}})
		}
		return w.Hash()
	}
	a, b := run(7), run(7)
	if a != b {
		t.Fatalf("same seed gave different hashes: %x vs %x", a, b)
	}
	if run(7) == run(8) {
		t.Fatal("different seeds gave identical hashes")
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	w := New(DefaultConfig())
	s := w.Snapshot()
	s.Bodies[0].Radius = 1
	if w.Bodies[0].Radius == 1 {
		t.Fatal("mutating a snapshot changed the world")
	}
}

func TestHomePlanetTerrain(t *testing.T) {
	w := New(DefaultConfig())
	td, ok := w.Terrain(1)
	if !ok {
		t.Fatal("home planet has no terrain")
	}
	if len(td.Cells) != planet.GeodesicVertexCount(DefaultFreq) || len(td.Heights) != len(td.Cells) || len(td.Water) != len(td.Cells) {
		t.Fatalf("unexpected terrain sizes: %d cells", len(td.Cells))
	}
	if len(td.MetalSpots) != 24 {
		t.Fatalf("%d metal spots, want 24", len(td.MetalSpots))
	}
	td.Heights[0] = -1
	if w.Bodies[0].Terrain.Heights[0] == -1 {
		t.Fatal("TerrainData shares memory with the world")
	}
	if _, ok := w.Terrain(99); ok {
		t.Fatal("Terrain(99) should not exist")
	}
}
