package sim

import (
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// Ghost (G8) tests: player 1 scouts a player 2 energy plant far from both
// commanders by teleporting a scout next to it and away again.

type ghostRig struct {
	w     *World
	plant *Unit
	scout *Unit
	near  mathx.Vec3 // scout spot that sees the plant
	far   mathx.Vec3 // scout spot that does not
}

func newGhostRig(t *testing.T) *ghostRig {
	t.Helper()
	w := New(DefaultConfig())
	allLand(w)
	a, b := commander(w, 0).Pos.Norm(), commander(w, 1).Pos.Norm()
	dir := a.Cross(b)
	if dir.Len() < 0.1 {
		dir = defaultForward(a)
	}
	dir = dir.Norm()
	r := w.Bodies[0].Radius
	for _, c := range []mathx.Vec3{a, b} {
		if d := float64(dir.AngleTo(c) * r); d < 300 {
			t.Fatalf("plant spot only %.0f from a commander", d)
		}
	}
	g := &ghostRig{w: w, plant: spawn(t, w, defs.EnergyPlant, 2, dir)}
	g.near = nearDir(w, dir, 30)
	g.far = nearDir(w, dir, 250)
	g.scout = spawn(t, w, defs.BotFabricator, 1, g.far)
	g.scout.Health = 1e9
	return g
}

// toUpdate steps past the next visibility update.
func (g *ghostRig) toUpdate() {
	g.w.Step(nil)
	for g.w.Tick()%vision.Interval != 0 {
		g.w.Step(nil)
	}
}

func (g *ghostRig) scoutAt(dir mathx.Vec3) {
	moveTo(g.w, g.scout, dir)
	g.toUpdate()
}

func ghostOf(s protocol.Snapshot, id protocol.EntityID) (protocol.GhostState, bool) {
	for _, gs := range s.Ghosts {
		if gs.ID == id {
			return gs, true
		}
	}
	return protocol.GhostState{}, false
}

func TestGhostAppearsWhenStructureLeavesVision(t *testing.T) {
	g := newGhostRig(t)
	g.toUpdate()
	s := g.w.SnapshotFor(1)
	if hasUnit(s, g.plant.ID) || len(s.Ghosts) != 0 {
		t.Fatalf("unscouted plant: visible %v, ghosts %v; want neither", hasUnit(s, g.plant.ID), s.Ghosts)
	}
	g.plant.Built = 0.4
	g.scoutAt(g.near)
	s = g.w.SnapshotFor(1)
	if !hasUnit(s, g.plant.ID) {
		t.Fatal("scout next to the plant does not see it")
	}
	if _, ok := ghostOf(s, g.plant.ID); ok {
		t.Fatal("a visible structure is also sent as a ghost")
	}
	seenAt := g.w.Tick()
	g.scoutAt(g.far)
	s = g.w.SnapshotFor(1)
	if hasUnit(s, g.plant.ID) {
		t.Fatal("plant still visible after the scout left")
	}
	gs, ok := ghostOf(s, g.plant.ID)
	if !ok {
		t.Fatal("no ghost after the plant left vision")
	}
	want := protocol.GhostState{ID: g.plant.ID, Def: defs.EnergyPlant, Owner: 2, Body: 1,
		Pos: g.plant.Pos, Forward: g.plant.Facing(), Built: 0.4, LastSeen: seenAt}
	if gs != want {
		t.Errorf("ghost = %+v\nwant    %+v", gs, want)
	}
	// Ghosts are per team: the owner has none, a spectator none either.
	if n := len(g.w.SnapshotFor(2).Ghosts); n != 0 {
		t.Errorf("owner has %d ghosts", n)
	}
	if n := len(g.w.Snapshot().Ghosts); n != 0 {
		t.Errorf("unfiltered snapshot has %d ghosts", n)
	}
	// Units never leave ghosts.
	for _, gs := range s.Ghosts {
		if d := defs.Get(gs.Def); d == nil || d.Kind != protocol.DefStructure {
			t.Errorf("non-structure ghost %+v", gs)
		}
	}
}

func TestGhostLeaksNoChangesWhileUnseen(t *testing.T) {
	g := newGhostRig(t)
	g.plant.Built = 0.4
	g.scoutAt(g.near)
	g.scoutAt(g.far)
	before, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID)
	if !ok {
		t.Fatal("no ghost")
	}
	g.plant.Built = 0.9
	g.plant.Health = 1
	for range 5 {
		g.toUpdate()
	}
	after, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID)
	if !ok || after != before {
		t.Errorf("ghost changed while unseen: %+v -> %+v (ok %v)", before, after, ok)
	}
	// A structure built in the fog stays unknown.
	fresh := spawn(t, g.w, defs.EnergyPlant, 2, nearDir(g.w, g.plant.Pos.Norm(), -20))
	g.toUpdate()
	s := g.w.SnapshotFor(1)
	if _, ok := ghostOf(s, fresh.ID); ok || hasUnit(s, fresh.ID) {
		t.Error("a structure built in the fog is known")
	}
	// Re-seeing refreshes: the real plant is back, then the new ghost
	// carries the progress seen this time.
	g.scoutAt(g.near)
	s = g.w.SnapshotFor(1)
	if _, ok := ghostOf(s, g.plant.ID); ok || !hasUnit(s, g.plant.ID) {
		t.Fatal("re-seen plant is not shown as itself")
	}
	g.scoutAt(g.far)
	if gs, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID); !ok || gs.Built != 0.9 {
		t.Errorf("ghost after re-seeing = %+v (ok %v), want Built 0.9", gs, ok)
	}
}

func TestGhostStaysUntilSpotSeenAfterDeath(t *testing.T) {
	g := newGhostRig(t)
	g.scoutAt(g.near)
	g.scoutAt(g.far)
	g.w.removeUnit(g.plant.ID) // destroyed out of sight (artillery, deletion: no matter)
	for range 5 {
		g.toUpdate()
		if _, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID); !ok {
			t.Fatalf("ghost vanished at tick %d before the spot was seen", g.w.Tick())
		}
	}
	g.scoutAt(g.near)
	if _, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID); ok {
		t.Error("ghost of a dead structure survives seeing its spot")
	}
	g.scoutAt(g.far)
	if _, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID); ok {
		t.Error("dropped ghost came back")
	}
}

// Who destroys a structure out of sight, say with a missile, knows that it is
// gone at once. Somebody else's kill stays unknown.
func TestGhostGoesWithTheOwnKill(t *testing.T) {
	for by, want := range map[protocol.PlayerID]bool{1: false, 0: true, 2: true} {
		g := newGhostRig(t)
		g.scoutAt(g.near)
		g.scoutAt(g.far)
		if _, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID); !ok {
			t.Fatal("setup: no ghost")
		}
		g.w.damage(g.plant, 1e9, by)
		g.toUpdate()
		if _, ok := ghostOf(g.w.SnapshotFor(1), g.plant.ID); ok != want {
			t.Errorf("destroyed by player %d: remembered %v, want %v", by, ok, want)
		}
	}
}

func TestGhostsDeterministicAndHashed(t *testing.T) {
	run := func() (*World, []protocol.Snapshot) {
		g := newGhostRig(t)
		var snaps []protocol.Snapshot
		for _, d := range []mathx.Vec3{g.near, g.far, g.near, g.far} {
			g.scoutAt(d)
			snaps = append(snaps, g.w.SnapshotFor(1), g.w.SnapshotFor(2))
		}
		return g.w, snaps
	}
	w1, s1 := run()
	w2, s2 := run()
	if w1.Hash() != w2.Hash() || !reflect.DeepEqual(s1, s2) {
		t.Fatal("same inputs, different ghosts or hashes")
	}
	if len(w1.ghosts[0]) == 0 {
		t.Fatal("no ghost to test Hash coverage with")
	}
	h := w1.Hash()
	w1.ghosts[0][0].st.Built += 0.1
	if w1.Hash() == h {
		t.Error("ghost memory is not covered by Hash")
	}
}
