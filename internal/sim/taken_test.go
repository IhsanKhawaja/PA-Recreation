package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// takenRig is a commander with an enemy extractor on a metal spot out of its
// sight.
func takenRig(t *testing.T) (w *World, c *Unit, spot mathx.Vec3) {
	t.Helper()
	w = New(DefaultConfig())
	pl := allLand(w)
	c = commander(w, 0)
	spot = pl.Cells[pl.MetalSpots[0]]
	moveTo(w, c, nearDir(w, spot, 300))
	moveTo(w, commander(w, 1), spot.Scale(-1))
	if w.SpawnUnit(defs.Get(defs.MetalExtractor), 2, 1, spot) == nil {
		t.Fatal("no extractor")
	}
	for range 40 {
		w.Step(nil)
	}
	if n := len(w.SnapshotFor(1).Ghosts); n != 0 || w.CellVisible(1, 1, pl.CellAt(spot)) {
		t.Fatal("player 1 knows about the extractor already")
	}
	return w, c, spot
}

// The order for a spot that an unseen enemy holds is taken, says nothing about
// the enemy, and ends when the builder sees it; what was queued behind it goes on.
func TestBuildOnSpotTakenUnseen(t *testing.T) {
	w, c, spot := takenRig(t)
	from := w.Unit(c.ID).Pos
	next := nearDir(w, c.Pos.Norm(), 40)
	build(w, c, defs.MetalExtractor, spot, false)
	build(w, c, defs.EnergyPlant, next, true)
	if len(c.Orders) < 2 {
		t.Fatalf("orders %+v: the spot gave the enemy away", c.Orders)
	}
	if !stepUntil(w, 120*TickRate, func() bool {
		return len(c.Orders) > 0 && c.Orders[len(c.Orders)-1].Def == defs.EnergyPlant && !hasBuild(c, defs.MetalExtractor)
	}) {
		t.Fatalf("still on it: %+v", c.Orders)
	}
	if s := w.SnapshotFor(1); !takenShown(s) {
		t.Fatalf("the order ended before the player could see why: %+v at %.0f from it, %d left", c.Orders, surfaceDist(w.Bodies[0], c.Pos, spot), len(structuresOf(w, defs.MetalExtractor)))
	}
	if d := surfaceDist(w.Bodies[0], from, c.Pos); d < 20 {
		t.Fatalf("the builder only went %.0f", d)
	}
	if n := len(structuresOf(w, defs.MetalExtractor)); n != 1 {
		t.Fatalf("%d extractors on one spot", n)
	}
	if !stepUntil(w, 200*TickRate, func() bool { return len(structuresOf(w, defs.EnergyPlant)) == 1 }) {
		t.Fatal("the next order was forgotten")
	}
}

// A spot known to be taken is refused at once, seen now or remembered.
func TestBuildOnSpotKnownTaken(t *testing.T) {
	w, c, spot := takenRig(t)
	eye := w.SpawnUnit(defs.Get(defs.BotRaider), 1, 1, nearDir(w, spot, 30))
	for range 40 {
		w.Step(nil)
	}
	build(w, c, defs.MetalExtractor, spot, false)
	if len(c.Orders) != 0 {
		t.Fatalf("in sight: orders %+v", c.Orders)
	}
	w.removeUnit(eye.ID)
	for range 40 {
		w.Step(nil)
	}
	if len(w.SnapshotFor(1).Ghosts) != 1 {
		t.Fatal("no memory of it")
	}
	build(w, c, defs.MetalExtractor, spot, false)
	if len(c.Orders) != 0 {
		t.Fatalf("remembered: orders %+v", c.Orders)
	}
}

func hasBuild(u *Unit, def protocol.DefID) bool {
	for _, o := range u.Orders {
		if o.Kind == OrderBuild && o.Def == def {
			return true
		}
	}
	return false
}

func takenShown(s protocol.Snapshot) bool {
	for _, u := range s.Units {
		if u.Owner == 2 && u.Def == defs.MetalExtractor {
			return true
		}
	}
	return false
}
