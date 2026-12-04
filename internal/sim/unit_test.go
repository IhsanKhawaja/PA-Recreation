package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Throwaway defs so the build/queue order plumbing is tested independently of
// the real table's balance. Build targets must be real table entries, because
// placement is validated against the table (#7).
var testFactory = &defs.Def{
	ID: "test_factory", Kind: protocol.DefStructure, Layer: protocol.LayerLand,
	Radius: 10, MaxHealth: 100, BuildRate: 10, Builds: []protocol.DefID{defs.BotRaider},
}

var testBuilder = &defs.Def{
	ID: "test_builder", Kind: protocol.DefUnit, Layer: protocol.LayerLand,
	Radius: 5, MaxHealth: 100, Speed: 10, BuildRate: 10, BuildRange: 10, Builds: []protocol.DefID{defs.EnergyPlant},
}

func TestCommandersSpawnOnLandFarApart(t *testing.T) {
	for seed := uint64(1); seed <= 5; seed++ {
		cfg := DefaultConfig()
		cfg.Seed = seed
		w := New(cfg)
		if len(w.Units) != cfg.Players {
			t.Fatalf("seed %d: %d units, want %d commanders", seed, len(w.Units), cfg.Players)
		}
		pl := w.Bodies[0].Terrain
		for i, p := range w.Players {
			c := w.Unit(p.Commander)
			if c == nil || c.Def.ID != defs.Commander || c.Owner != p.ID {
				t.Fatalf("seed %d: player %d commander = %+v", seed, p.ID, c)
			}
			if c.ID != w.Units[i].ID {
				t.Fatalf("seed %d: commander order mismatch", seed)
			}
			if pl.Water[c.Cell] {
				t.Fatalf("seed %d: commander %d starts on water", seed, c.ID)
			}
			for _, n := range pl.Neighbors[c.Cell] {
				if pl.Water[n] {
					t.Fatalf("seed %d: commander %d starts on the coast", seed, c.ID)
				}
			}
			if want := pl.HeightAt(c.Pos); math.Abs(c.Pos.Len()-want) > 0.01 {
				t.Fatalf("seed %d: commander not snapped: |pos| %v, ground %v", seed, c.Pos.Len(), want)
			}
			if math.Abs(c.Forward.Len()-1) > 1e-9 || math.Abs(c.Forward.Dot(c.Pos.Norm())) > 1e-9 {
				t.Fatalf("seed %d: forward %v not a unit tangent", seed, c.Forward)
			}
		}
		a, b := w.Units[0].Pos, w.Units[1].Pos
		if ang := a.AngleTo(b); ang < spawnClusterMinAngle-1e-9 { // M3: 126° when both start next to metal clusters
			t.Errorf("seed %d: commanders only %.2f rad apart, want >= %.2f", seed, ang, spawnClusterMinAngle)
		}
	}
}

func TestSpawnAndRemove(t *testing.T) {
	w := New(DefaultConfig())
	n0 := len(w.Units)
	var ids []protocol.EntityID
	for i := 0; i < 5; i++ {
		u := w.SpawnUnit(defs.Get(defs.Commander), 1, 1, mathx.V3(1, float64(i), 0.5))
		if u == nil {
			t.Fatal("spawn failed")
		}
		if len(ids) > 0 && u.ID <= ids[len(ids)-1] {
			t.Fatalf("id %d not increasing", u.ID)
		}
		ids = append(ids, u.ID)
	}
	if len(w.Units) != n0+5 {
		t.Fatalf("units = %d", len(w.Units))
	}
	w.removeUnit(ids[2])
	if w.Unit(ids[2]) != nil {
		t.Fatal("removed unit still found")
	}
	for _, id := range []protocol.EntityID{ids[0], ids[1], ids[3], ids[4]} {
		if w.Unit(id) == nil {
			t.Fatalf("unit %d lost after removing another", id)
		}
	}
	for i := 1; i < len(w.Units); i++ {
		if w.Units[i-1].ID >= w.Units[i].ID {
			t.Fatal("units not sorted after removal")
		}
	}
	if u := w.SpawnUnit(defs.Get(defs.Commander), 1, 1, mathx.V3(0, 1, 0)); u.ID <= ids[4] {
		t.Fatalf("id %d reused or not increasing", u.ID)
	}
	if w.SpawnUnit(defs.Get(defs.Commander), 1, 99, mathx.V3(0, 1, 0)) != nil {
		t.Fatal("spawn on missing body should fail")
	}
}

func TestSnapToLayer(t *testing.T) {
	w := New(DefaultConfig())
	b := w.Bodies[0]
	pl := b.Terrain
	naval := &defs.Def{ID: "n", Kind: protocol.DefUnit, Layer: protocol.LayerNaval, Radius: 4, MaxHealth: 1, Speed: 1}
	air := &defs.Def{ID: "a", Kind: protocol.DefUnit, Layer: protocol.LayerAir, Radius: 4, MaxHealth: 1, Speed: 1, CruiseAltitude: 75}
	dir := pl.Cells[123]
	if u := w.SpawnUnit(naval, 1, 1, dir); math.Abs(u.Pos.Len()-pl.SeaLevel) > 1e-9 {
		t.Errorf("naval at radius %v, want sea level %v", u.Pos.Len(), pl.SeaLevel)
	}
	want := math.Max(pl.HeightAt(dir), pl.SeaLevel) + cruiseAltitude(air, b)
	if u := w.SpawnUnit(air, 1, 1, dir.Scale(3)); math.Abs(u.Pos.Len()-want) > 1e-9 {
		t.Errorf("air at radius %v, want %v", u.Pos.Len(), want)
	}
}

func TestSnapshotUnits(t *testing.T) {
	w := New(DefaultConfig())
	s := w.Snapshot()
	if len(s.Units) != len(w.Units) {
		t.Fatalf("snapshot has %d units, world %d", len(s.Units), len(w.Units))
	}
	for i, us := range s.Units {
		u := w.Units[i]
		if us.ID != u.ID || us.Def != u.Def.ID || us.Owner != u.Owner || us.Pos != u.Pos ||
			us.MaxHealth != u.Def.MaxHealth || us.Built != 1 || us.Layer != protocol.LayerLand {
			t.Fatalf("snapshot unit %d = %+v, world %+v", i, us, u)
		}
		if i > 0 && s.Units[i-1].ID >= us.ID {
			t.Fatal("snapshot units not sorted by ID")
		}
	}
	s.Units[0].Pos = mathx.Vec3{}
	if w.Units[0].Pos == (mathx.Vec3{}) {
		t.Fatal("snapshot shares memory with the world")
	}
	cat := w.DefCatalog()
	if len(cat) != len(defs.All) || cat[0].ID != defs.Commander {
		t.Fatalf("catalog = %+v", cat)
	}
}

func TestCommandsBecomeOrders(t *testing.T) {
	w := New(DefaultConfig())
	mine, theirs := w.Unit(w.Players[0].Commander), w.Unit(w.Players[1].Commander)
	target := mathx.V3(0, 0, 500)
	move := func(p protocol.PlayerID, id protocol.EntityID, appendIt bool) protocol.Command {
		return protocol.Command{Player: p, Kind: protocol.CmdMove, Units: []protocol.EntityID{id}, Body: 1, Pos: target, Append: appendIt}
	}

	w.Step([]protocol.Command{move(1, mine.ID, false)})
	if len(mine.Orders) != 1 || mine.Orders[0].Kind != OrderMove || mine.Orders[0].Pos != target {
		t.Fatalf("orders after move = %+v", mine.Orders)
	}
	w.Step([]protocol.Command{move(1, mine.ID, true), move(1, mine.ID, true)})
	if len(mine.Orders) != 3 {
		t.Fatalf("append: %d orders, want 3", len(mine.Orders))
	}
	w.Step([]protocol.Command{move(1, mine.ID, false)})
	if len(mine.Orders) != 1 {
		t.Fatalf("replace: %d orders, want 1", len(mine.Orders))
	}

	// Not your unit, a dead/unknown player, or another body: ignored.
	w.Step([]protocol.Command{move(1, theirs.ID, false), move(9, mine.ID, true)})
	if len(theirs.Orders) != 0 || len(mine.Orders) != 1 {
		t.Fatalf("foreign/unknown commands applied: theirs %+v mine %+v", theirs.Orders, mine.Orders)
	}
	bad := move(1, mine.ID, true)
	bad.Body = 7
	w.Step([]protocol.Command{bad})
	if len(mine.Orders) != 1 {
		t.Fatal("move to another body applied")
	}

	// Attack: enemies only.
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{mine.ID}, Target: mine.ID}})
	if mine.Orders[0].Kind == OrderAttack {
		t.Fatal("attacking own unit should be ignored")
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{mine.ID}, Target: theirs.ID}})
	// The enemy commander is out of range, so combat puts a chase move in
	// front of the attack order in the same Step.
	if len(mine.Orders) != 2 || !mine.isChase() || mine.Orders[1].Kind != OrderAttack || mine.Orders[1].Target != theirs.ID {
		t.Fatalf("attack orders = %+v", mine.Orders)
	}

	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: []protocol.EntityID{mine.ID}}})
	if len(mine.Orders) != 0 {
		t.Fatalf("stop left %d orders", len(mine.Orders))
	}
}

func TestBuildAndQueueCommands(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w) // so the build site is valid wherever it falls
	builder := w.SpawnUnit(testBuilder, 1, 1, mathx.V3(0, 1, 0))
	factory := w.SpawnUnit(testFactory, 1, 1, mathx.V3(1, 0, 0))
	cmd := func(kind protocol.CommandKind, id protocol.EntityID, def protocol.DefID, n int) protocol.Command {
		return protocol.Command{Player: 1, Kind: kind, Units: []protocol.EntityID{id}, Body: 1, Pos: mathx.V3(0, 0, 1), Def: def, Count: n}
	}

	// The build order is last; construction may put an approach move in front of it.
	lastBuild := func() (Order, int) {
		n := 0
		var last Order
		for _, o := range builder.Orders {
			if o.Kind == OrderBuild {
				n++
				last = o
			}
		}
		return last, n
	}
	w.Step([]protocol.Command{cmd(protocol.CmdBuild, builder.ID, defs.EnergyPlant, 0)})
	if o, n := lastBuild(); n != 1 || o.Def != defs.EnergyPlant {
		t.Fatalf("build orders = %+v", builder.Orders)
	}
	w.Step([]protocol.Command{cmd(protocol.CmdBuild, builder.ID, defs.BotFactory, 0)})
	if o, n := lastBuild(); n != 1 || o.Def != defs.EnergyPlant {
		t.Fatal("build of a def outside Builds should be ignored")
	}

	// Structures ignore move orders.
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{factory.ID}, Body: 1, Pos: mathx.V3(0, 0, 1)}})
	if len(factory.Orders) != 0 {
		t.Fatal("structure accepted a move order")
	}

	w.Step([]protocol.Command{cmd(protocol.CmdQueueUnit, factory.ID, defs.BotRaider, 3)})
	if len(factory.Queue) != 3 {
		t.Fatalf("queue = %v, want 3 entries", factory.Queue)
	}
	w.Step([]protocol.Command{cmd(protocol.CmdQueueUnit, factory.ID, "test_factory", 1)})
	if len(factory.Queue) != 3 {
		t.Fatal("queued a def the factory cannot build")
	}
	w.Step([]protocol.Command{cmd(protocol.CmdCancelQueue, factory.ID, defs.BotRaider, 2)})
	if len(factory.Queue) != 1 {
		t.Fatalf("after cancel queue = %v, want 1 entry", factory.Queue)
	}
	w.Step([]protocol.Command{cmd(protocol.CmdQueueUnit, builder.ID, defs.BotRaider, 1)})
	if len(builder.Queue) != 0 {
		t.Fatal("mobile builder accepted a factory queue command")
	}
}

// Same seed + same commands -> same hash, with units and orders present.
func TestDeterminismWithUnits(t *testing.T) {
	run := func() uint64 {
		w := New(DefaultConfig())
		id := w.Players[0].Commander
		for i := 0; i < 500; i++ {
			var cmds []protocol.Command
			if i%50 == 0 {
				cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{id},
					Body: 1, Pos: mathx.V3(float64(i), 0, 500), Append: i%100 == 0})
			}
			if i == 250 {
				w.SpawnUnit(defs.Get(defs.Commander), 2, 1, mathx.V3(1, 1, 1))
			}
			w.Step(cmds)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hash differs between identical runs: %x vs %x", a, b)
	}
}
