package sim

import (
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// Fog of war (G7) tests.

func hasUnit(s protocol.Snapshot, id protocol.EntityID) bool {
	for _, u := range s.Units {
		if u.ID == id {
			return true
		}
	}
	return false
}

func TestFogHidesEnemyCommanderAtStart(t *testing.T) {
	w := New(DefaultConfig())
	c1, c2 := commander(w, 0), commander(w, 1)
	if d := c1.Pos.Sub(c2.Pos).Len(); d < 2*c1.Def.Vision() {
		t.Fatalf("commanders start %.0f apart: too close for this test", d)
	}
	for _, tick := range []int{0, 1, vision.Interval, 37} {
		for w.Tick() < uint64(tick) {
			w.Step(nil)
		}
		s1, s2 := w.SnapshotFor(1), w.SnapshotFor(2)
		if s1.Viewer != 1 || s2.Viewer != 2 {
			t.Fatalf("Viewer = %d, %d", s1.Viewer, s2.Viewer)
		}
		if !hasUnit(s1, c1.ID) || hasUnit(s1, c2.ID) {
			t.Errorf("tick %d: p1 sees own commander %v, enemy commander %v; want true, false", tick, hasUnit(s1, c1.ID), hasUnit(s1, c2.ID))
		}
		if !hasUnit(s2, c2.ID) || hasUnit(s2, c1.ID) {
			t.Errorf("tick %d: p2 sees own commander %v, enemy commander %v; want true, false", tick, hasUnit(s2, c2.ID), hasUnit(s2, c1.ID))
		}
		// Enemy economy is zeroed; own economy and public status are kept.
		for _, p := range s1.Players {
			switch p.ID {
			case 1:
				if p.Metal.Capacity == 0 || p.Energy.Income == 0 {
					t.Errorf("own economy hidden: %+v", p)
				}
			case 2:
				if p.Metal != (protocol.Resource{}) || p.Energy != (protocol.Resource{}) || !p.Alive {
					t.Errorf("enemy player state leaks economy or lost Alive: %+v", p)
				}
			}
		}
		if full := w.Snapshot(); !hasUnit(full, c1.ID) || !hasUnit(full, c2.ID) || full.Viewer != 0 {
			t.Errorf("tick %d: unfiltered Snapshot must hold both commanders", tick)
		}
	}
	vis, total := w.VisibleCells(1, 1)
	if vis == 0 || vis >= total/4 {
		t.Errorf("p1 sees %d of %d cells at start; want a small nonzero part", vis, total)
	}
}

// A scout walking up to the enemy commander reveals it; walking away hides it again.
func TestFogScoutRevealsAndHides(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c2 := commander(w, 1)
	home := c2.Pos.Norm()
	scout := spawn(t, w, defs.BotFabricator, 1, nearDir(w, home, 320)) // unarmed: it won't start a fight
	scout.Health = 1e9                                                 // the commander shoots at it; it must survive the walk
	r := w.Bodies[0].Radius
	w.Step(nil)
	for w.Tick()%vision.Interval != 0 {
		w.Step(nil)
	}
	if hasUnit(w.SnapshotFor(1), c2.ID) {
		t.Fatal("enemy commander visible before the scout got close")
	}

	move(w, scout, nearDir(w, home, 40).Scale(r), false)
	seen := stepUntil(w, 60*TickRate, func() bool { return hasUnit(w.SnapshotFor(1), c2.ID) })
	if !seen {
		t.Fatalf("scout at %.0f from the enemy commander never revealed it", scout.Pos.Sub(c2.Pos).Len())
	}
	t.Logf("revealed at tick %d, distance %.0f", w.Tick(), scout.Pos.Sub(c2.Pos).Len())
	if d, v := scout.Pos.Sub(c2.Pos).Len(), scout.Def.Vision(); d > v+30 {
		t.Errorf("revealed at distance %.0f, vision is %.0f", d, v)
	}
	// While visible, an enemy shows no intentions.
	for _, u := range w.SnapshotFor(1).Units {
		if u.Owner == 2 && (u.OrderQueue != nil || u.Orders != 0 || u.Queue != nil || u.Rally != (c2.Rally)) {
			t.Errorf("visible enemy %d leaks orders: %+v", u.ID, u)
		}
	}

	move(w, scout, nearDir(w, home, 360).Scale(r), false)
	hidden := stepUntil(w, 60*TickRate, func() bool { return !hasUnit(w.SnapshotFor(1), c2.ID) })
	if !hidden {
		t.Fatal("enemy commander stayed visible after the scout left")
	}
	t.Logf("hidden at tick %d, distance %.0f", w.Tick(), scout.Pos.Sub(c2.Pos).Len())
	if d, v := scout.Pos.Sub(c2.Pos).Len(), scout.Def.Vision(); d < v-30 {
		t.Errorf("hidden at distance %.0f, vision is %.0f", d, v)
	}
}

// An own attack order on a hidden enemy must not reveal where it is.
func TestFogOrderOnHiddenTargetLeaksNothing(t *testing.T) {
	w := New(DefaultConfig())
	c1, c2 := commander(w, 0), commander(w, 1)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{c1.ID}, Target: c2.ID}})
	us := snapUnit(t, w.SnapshotFor(1), c1.ID)
	if len(us.OrderQueue) == 0 {
		t.Fatal("attack order missing from own order queue")
	}
	for _, o := range us.OrderQueue {
		if o.Pos.Sub(c2.Pos).Len() < 1 {
			t.Errorf("order %+v shows the hidden target's position", o)
		}
	}
	if o := snapUnit(t, w.Snapshot(), c1.ID).OrderQueue[0]; o.Pos != c2.Pos {
		t.Errorf("unfiltered snapshot: attack order at %v, want the target's position %v", o.Pos, c2.Pos)
	}
}

// The client and the AI rebuild their own visibility mask from the filtered
// snapshot (own units + their Vision) with vision.Stamper. At every update
// tick that must equal the sim's grid exactly.
func TestFogClientMaskMatchesSim(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Moon = true
	w := New(cfg)
	c := commander(w, 0)
	// Some spread-out units, including air, so the mask is not one disc.
	for i, id := range []protocol.DefID{defs.VehicleScout, defs.AirFighter, defs.BotRaider, defs.VehicleTank} {
		u := spawn(t, w, id, 1, nearDir(w, c.Pos.Norm(), float64(40+50*i)))
		move(w, u, nearDir(w, c.Pos.Norm(), float64(-200-60*i)).Scale(w.Bodies[0].Radius), false)
	}
	for range 200 {
		w.Step(nil)
		if w.Tick()%vision.Interval != 0 {
			continue
		}
		s := w.SnapshotFor(1)
		for _, b := range w.Bodies {
			td, ok := w.Terrain(b.ID)
			if !ok {
				continue
			}
			st := vision.NewStamper(td.Cells, td.Neighbors, td.Radius)
			mask := make([]bool, len(td.Cells))
			for _, u := range s.Units {
				if u.Owner != 1 || u.Body != b.ID {
					continue
				}
				dir := u.Pos.Norm()
				for _, cell := range st.Cap(b.Terrain.CellAt(dir), dir, defs.Get(u.Def).Vision()) {
					mask[cell] = true
				}
			}
			for cell := range mask {
				if got := w.CellVisible(1, b.ID, int32(cell)); got != mask[cell] {
					t.Fatalf("tick %d body %d cell %d: sim %v, client mask %v", w.Tick(), b.ID, cell, got, mask[cell])
				}
			}
		}
	}
}

func TestFogDeterministic(t *testing.T) {
	run := func() (*World, []protocol.Snapshot) {
		w := New(DefaultConfig())
		c1 := commander(w, 0)
		scout := spawn(t, w, defs.VehicleScout, 1, nearDir(w, c1.Pos.Norm(), 30))
		target := commander(w, 1).Pos
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{scout.ID}, Body: 1, Pos: target}})
		var snaps []protocol.Snapshot
		for range 800 {
			w.Step(nil)
			if w.Tick()%50 == 0 {
				snaps = append(snaps, w.SnapshotFor(1), w.SnapshotFor(2))
			}
		}
		return w, snaps
	}
	w1, s1 := run()
	w2, s2 := run()
	if w1.Hash() != w2.Hash() {
		t.Fatal("same inputs, different hashes")
	}
	if !reflect.DeepEqual(s1, s2) {
		t.Fatal("same inputs, different filtered snapshots")
	}
	// The grids are part of Hash: changing one cell changes it.
	h := w1.Hash()
	w1.vis[0].seen[0][0]++
	if w1.Hash() == h {
		t.Error("visibility grid is not covered by Hash")
	}
}

// BenchmarkVisionUpdate measures one visibility update (every
// vision.Interval ticks) with about 500 units spread over the planet.
func BenchmarkVisionUpdate(b *testing.B) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	ids := []protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.AirFighter, defs.VehicleScout, defs.BotHeavy}
	n := 0
	for i := 0; n < 500 && i < len(pl.Cells); i += 7 {
		if pl.Water[i] {
			continue
		}
		owner := protocol.PlayerID(1 + n%2)
		if w.SpawnUnit(defs.Get(ids[n%len(ids)]), owner, 1, pl.Cells[i]) != nil {
			n++
		}
	}
	b.ReportMetric(float64(n), "units")
	b.ResetTimer()
	for range b.N {
		w.updateVision()
	}
}
