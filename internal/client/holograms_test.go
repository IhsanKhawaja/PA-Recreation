package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// fivePlants is a commander (ID 1, player localPlayer) with five energy
// plants queued along the X axis. The first one is placed (site ID 10,
// 30% built); the others are not started.
func fivePlants() (protocol.UnitState, []protocol.UnitState) {
	var q []protocol.OrderState
	for i := range 5 {
		dir := mathx.V3(math.Sin(float64(i+1)*0.05), 0, math.Cos(float64(i+1)*0.05))
		o := protocol.OrderState{Kind: protocol.OrderBuild, Body: 1, Pos: dir.Scale(500), Def: "energy_plant", Facing: mathx.V3(1, 0, 0)}
		if i == 0 {
			o.Target = 10
		}
		q = append(q, o)
	}
	cmdr := protocol.UnitState{ID: 1, Owner: localPlayer, Def: "commander", Body: 1, Pos: mathx.V3(0, 0, 500), Built: 1, OrderQueue: q, Building: 10}
	site := protocol.UnitState{ID: 10, Owner: localPlayer, Def: "energy_plant", Body: 1, Pos: q[0].Pos, Built: 0.3}
	return cmdr, []protocol.UnitState{cmdr, site}
}

// The acceptance case: 5 queued plants give 4 holograms plus the active
// construction, in queue order.
func TestBuildQueueItemsFivePlants(t *testing.T) {
	cmdr, units := fivePlants()
	items := buildQueueItems(cmdr, units)
	if len(items) != 5 {
		t.Fatalf("got %d items, want 5", len(items))
	}
	holos := 0
	for i, it := range items {
		if it.pos != cmdr.OrderQueue[i].Pos || it.orderSlot != i {
			t.Errorf("item %d out of order: %+v", i, it)
		}
		if it.hologram {
			holos++
		}
	}
	if items[0].hologram {
		t.Error("the placed site must not be a hologram")
	}
	if holos != 4 {
		t.Errorf("got %d holograms, want 4", holos)
	}
}

// Non-build orders are skipped; their place in the queue is kept in orderSlot.
func TestBuildQueueItemsSkipsOtherOrders(t *testing.T) {
	u := protocol.UnitState{ID: 1, Owner: localPlayer, Body: 1, OrderQueue: []protocol.OrderState{
		{Kind: protocol.OrderMove, Body: 1, Pos: mathx.V3(0, 0, 500)},
		{Kind: protocol.OrderBuild, Body: 1, Pos: mathx.V3(0, 30, 499), Def: "energy_plant"},
		{Kind: protocol.OrderAttackMove, Body: 1, Pos: mathx.V3(0, 60, 496)},
		{Kind: protocol.OrderBuild, Body: 1, Pos: mathx.V3(0, 90, 490), Def: "metal_extractor"},
	}}
	items := buildQueueItems(u, []protocol.UnitState{u})
	if len(items) != 2 || items[0].def != "energy_plant" || items[1].def != "metal_extractor" {
		t.Fatalf("got %+v", items)
	}
	if items[0].orderSlot != 1 || items[1].orderSlot != 3 {
		t.Errorf("slots %d, %d; want 1, 3", items[0].orderSlot, items[1].orderSlot)
	}
	if !items[0].hologram || !items[1].hologram {
		t.Error("nothing is started: both should be holograms")
	}
}

// Without a Target the site is still recognized: by Building on the first
// order, or by an unfinished own structure of the same def at Pos.
func TestBuildQueueItemsMatchesSiteWithoutTarget(t *testing.T) {
	cmdr, units := fivePlants()
	cmdr.OrderQueue[0].Target = 0
	cmdr.Building = 0
	if it := buildQueueItems(cmdr, units); it[0].hologram || !it[1].hologram {
		t.Errorf("an unfinished own plant at Pos should count as the site: %+v", it[:2])
	}
	// Building set on something else (assisting, G6) with no site at the
	// first plant's Pos: it is still a hologram.
	cmdr.Building = 99
	if it := buildQueueItems(cmdr, units[:1]); !it[0].hologram {
		t.Error("Building alone must not mark the first plant started")
	}
	// The same plant owned by someone else, or finished, or of another def, does not.
	for name, mut := range map[string]func(*protocol.UnitState){
		"enemy":    func(s *protocol.UnitState) { s.Owner = localPlayer + 1 },
		"finished": func(s *protocol.UnitState) { s.Built = 1 },
		"otherdef": func(s *protocol.UnitState) { s.Def = "metal_extractor" },
		"far":      func(s *protocol.UnitState) { s.Pos = s.Pos.Add(mathx.V3(5, 0, 0)) },
	} {
		us := []protocol.UnitState{units[0], units[1]}
		mut(&us[1])
		if it := buildQueueItems(cmdr, us); !it[0].hologram {
			t.Errorf("%s: should still be a hologram", name)
		}
	}
}

// Cancelling a queued build (the snapshot's queue loses it) removes its
// hologram on the next frame: no client state carries it.
func TestBuildQueueItemsCancel(t *testing.T) {
	cmdr, units := fivePlants()
	cmdr.OrderQueue = append(cmdr.OrderQueue[:2], cmdr.OrderQueue[3:]...)
	items := buildQueueItems(cmdr, units)
	if len(items) != 4 {
		t.Fatalf("got %d items after cancelling one, want 4", len(items))
	}
	for i, it := range items {
		if it.pos != cmdr.OrderQueue[i].Pos {
			t.Errorf("item %d is not the remaining order %d", i, i)
		}
	}
}

func TestQueueShown(t *testing.T) {
	cmdr, _ := fivePlants()
	sel := selection{1}
	if !queueShown(cmdr, sel, false, localPlayer) {
		t.Error("selected own builder with a queue should show")
	}
	if queueShown(cmdr, selection{2}, false, localPlayer) {
		t.Error("unselected builder should not show")
	}
	if !queueShown(cmdr, selection{2}, true, localPlayer) {
		t.Error("Shift should show every own builder")
	}
	enemy := cmdr
	enemy.Owner = localPlayer + 1
	if queueShown(enemy, sel, true, localPlayer) {
		t.Error("enemy queues never show")
	}
	idle := cmdr
	idle.OrderQueue = nil
	if queueShown(idle, sel, false, localPlayer) {
		t.Error("idle builder has nothing to show")
	}
}

// The chain runs builder -> each item in build order, and stops at an item
// on another body.
func TestQueueChain(t *testing.T) {
	cmdr, units := fivePlants()
	items := buildQueueItems(cmdr, units)
	chain := queueChain(cmdr.Pos, 1, items)
	if len(chain) != 6 || chain[0] != cmdr.Pos {
		t.Fatalf("chain has %d points, want builder + 5", len(chain))
	}
	for i, it := range items {
		if chain[i+1] != it.pos {
			t.Errorf("point %d is not item %d", i+1, i)
		}
	}
	items[2].body = 2
	if c := queueChain(cmdr.Pos, 1, items); len(c) != 3 {
		t.Errorf("chain should stop before the item on body 2: %d points", len(c))
	}
	if queueChain(cmdr.Pos, 1, nil) != nil {
		t.Error("no items, no chain")
	}
}

// Arcs follow the sphere (never cut through it) and are sampled finely enough.
func TestQueueArcFollowsSurface(t *testing.T) {
	// 0.4 rad (about 200 units): long, but under the queueArcMax sample cap.
	a, b := mathx.V3(0, 0, 500), mathx.V3(math.Sin(0.4), 0, math.Cos(0.4)).Scale(510)
	pts := queueArc(nil, nil, a, b, 2)
	if pts[0].Dist(a) > 1e-9 || pts[len(pts)-1].Dist(b) > 1e-6 {
		t.Fatal("arc must start at a and end at b")
	}
	for i, p := range pts {
		if r := p.Len(); r < 500-1e-6 || r > 510+1e-6 {
			t.Fatalf("point %d at radius %.3f: left the surface band", i, r)
		}
		if i > 0 && p.Dist(pts[i-1]) > 2.1 {
			t.Fatalf("samples %d-%d are %.2f apart", i-1, i, p.Dist(pts[i-1]))
		}
	}
	// On terrain each sample sits on the rendered surface (V1 projection).
	pm := ruggedPlanet(3, 500, 6, 1)
	for _, p := range queueArc(nil, pm.surfaceAt, a, b.Norm().Scale(500), 4) {
		q, _, ok := pm.surfaceAt(p.Norm())
		if !ok || math.Abs(p.Len()-q.Len()) > decalLift+0.5 {
			t.Fatalf("sample at radius %.2f, surface at %.2f", p.Len(), q.Len())
		}
	}
}

// polyline adds two triangles per segment, skipping degenerate ones.
func TestPolyline(t *testing.T) {
	var b decalBatch
	pts := []mathx.Vec3{mathx.V3(0, 0, 500), mathx.V3(1, 0, 500), mathx.V3(1, 0, 500), mathx.V3(2, 0, 500)}
	b.polyline(mathx.Vec3{}, pts, 1, queueLineColor)
	if len(b.verts) != 12 || len(b.cols) != 12 {
		t.Fatalf("got %d verts, want 12 (2 segments, one degenerate)", len(b.verts))
	}
	for _, v := range b.verts {
		if math.Abs(v.Y) > 0.5+1e-9 {
			t.Errorf("vertex %v: ribbon wider than 1", v)
		}
	}
}

// Holograms are instanced: the draw-call count is bounded by the number of
// primitive meshes, not by how many holograms are shown (Shift over a big
// base), while every part is still queued.
func TestHoloBatchDrawCallsDontScale(t *testing.T) {
	var h holoBatch
	m := modelOf("energy_plant", protocol.ChassisBlock)
	frame := modelFrame(mathx.V3(0, 0, 500), mathx.V3(0, 0, 1), mathx.Vec3{}, 5, 1)
	h.add(m, frame)
	one := h.drawCalls()
	if one == 0 {
		t.Fatal("one hologram issues no draw call")
	}
	h.reset()
	for range 500 {
		h.add(m, frame)
		h.add(modelOf("bot_factory", protocol.ChassisBlock), frame)
	}
	if n := h.drawCalls(); n > int(numMeshKinds) {
		t.Fatalf("1000 holograms: %d draw calls, want at most %d", n, numMeshKinds)
	}
	parts := 0
	for _, b := range h.buckets {
		parts += len(b)
	}
	if want := 500 * (len(m.parts) + len(modelOf("bot_factory", protocol.ChassisBlock).parts)); parts != want {
		t.Fatalf("queued %d parts, want %d", parts, want)
	}
	h.reset()
	if h.drawCalls() != 0 {
		t.Fatal("reset left parts queued")
	}
}

func BenchmarkHoloBatch80(b *testing.B) {
	// 20 builders x 4 holograms, the reviewer's Shift scenario.
	var h holoBatch
	m := modelOf("energy_plant", protocol.ChassisBlock)
	frame := modelFrame(mathx.V3(0, 0, 500), mathx.V3(0, 0, 1), mathx.Vec3{}, 5, 1)
	for b.Loop() {
		h.reset()
		for range 80 {
			h.add(m, frame)
		}
	}
	b.ReportMetric(float64(h.drawCalls()), "drawcalls")
}
