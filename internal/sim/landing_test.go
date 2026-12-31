package sim

import (
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

func landingConfig(seed uint64, players, freq int) Config {
	cfg := DefaultConfig()
	cfg.Seed, cfg.Players, cfg.Freq, cfg.Cliffs, cfg.Landing = seed, players, freq, true, true
	return cfg
}

func landCmd(p protocol.PlayerID, pos mathx.Vec3) []protocol.Command {
	return []protocol.Command{{Player: p, Kind: protocol.CmdLand, Body: 1, Pos: pos}}
}

// farCell is the cell of z farthest from its offered spot.
func farCell(w *World, z protocol.LandingZone) mathx.Vec3 {
	pl := w.Bodies[0].Terrain
	best, far := mathx.Vec3{}, -1.0
	for _, c := range z.Cells {
		if d := pl.Cells[c].AngleTo(z.Spot.Norm()); d > far {
			best, far = pl.Cells[c], d
		}
	}
	return best
}

// Every player gets a zone around metal of its own, with room to choose, and
// the zones don't overlap.
func TestLandingZones(t *testing.T) {
	for _, c := range []struct{ players, freq int }{{2, 45}, {2, 80}, {3, 45}, {4, 45}, {4, 64}, {8, 45}} {
		for seed := uint64(1); seed <= 8; seed++ {
			w := New(landingConfig(seed, c.players, c.freq))
			pl := w.Bodies[0].Terrain
			s := w.Snapshot().Landing
			if !s.On || len(s.Zones) != c.players || s.TicksLeft != LandingTime {
				t.Fatalf("%d players, seed %d: landing %v with %d zones, %d ticks", c.players, seed, s.On, len(s.Zones), s.TicksLeft)
			}
			for i, z := range s.Zones {
				if z.Player != protocol.PlayerID(i+1) || z.Chosen {
					t.Fatalf("zone %d is player %d's, chosen %v", i, z.Player, z.Chosen)
				}
				metal := 0
				for _, m := range pl.MetalSpots {
					if pl.Cells[m].AngleTo(z.Center.Norm())*pl.Radius <= z.Radius {
						metal++
					}
				}
				if metal < 2 || len(z.Cells) < 20 {
					t.Errorf("%d players, freq %d, seed %d: player %d's zone has %d metal spots and %d cells to land on", c.players, c.freq, seed, z.Player, metal, len(z.Cells))
				}
				if _, ok := slices.BinarySearch(z.Cells, pl.CellAt(z.Spot.Norm())); !ok {
					t.Errorf("seed %d: player %d can't land on its own offered spot", seed, z.Player)
				}
				for _, cell := range z.Cells {
					if !groundFor(pl, cell) {
						t.Fatalf("seed %d: cell %d is no place to land", seed, cell)
					}
				}
				for _, o := range s.Zones[:i] {
					if apart := z.Center.Norm().AngleTo(o.Center.Norm()) * pl.Radius; apart < z.Radius+o.Radius-1e-6 {
						t.Errorf("%d players, seed %d: the zones of players %d and %d overlap", c.players, seed, z.Player, o.Player)
					}
				}
			}
		}
	}
}

func TestLandingChoice(t *testing.T) {
	w := New(landingConfig(3, 2, 45))
	for v := protocol.PlayerID(0); v <= 2; v++ {
		if n := len(w.SnapshotFor(v).Units); n != 0 {
			t.Fatalf("viewer %d sees %d units before anyone has landed", v, n)
		}
	}
	for v := protocol.PlayerID(1); v <= 2; v++ {
		if z := w.SnapshotFor(v).Landing.Zones; len(z) != 1 || z[0].Player != v || z[0].Spot == (mathx.Vec3{}) {
			t.Fatalf("player %d is told of zones %+v, want its own alone", v, z)
		}
	}
	z := w.Snapshot().Landing.Zones
	metal := w.Players[0].Metal.Stored
	want := farCell(w, z[0])

	// Outside the zone, somebody else's zone, and orders of any other kind do nothing.
	w.Step(landCmd(1, want.Neg()))
	w.Step(landCmd(1, z[1].Center))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{w.Players[0].Commander}, Body: 1, Pos: want}})
	if s := w.SnapshotFor(1).Landing; !s.On || s.Zones[0].Chosen || s.TicksLeft != LandingTime-3 {
		t.Fatalf("landing state %+v after three commands that mean nothing", s)
	}

	w.Step(landCmd(1, z[0].Center)) // on metal or not, the last choice counts
	w.Step(landCmd(1, want))
	if s := w.SnapshotFor(1).Landing; !s.On || !s.Zones[0].Chosen || s.Zones[0].Spot.Norm().AngleTo(want) > 1e-9 {
		t.Fatal("the choice was not taken, or the game did not wait for player 2")
	}
	for w.tick%vision.Interval != 0 { // the tick that lights the map
		w.Step(nil)
	}
	w.Step(landCmd(2, w.Snapshot().Landing.Zones[1].Spot))
	s := w.SnapshotFor(1)
	if s.Landing.On || len(s.Landing.Zones) != 0 {
		t.Fatal("both have chosen, but the game hasn't begun")
	}
	if len(s.Units) != 1 || s.Units[0].Pos.Norm().AngleTo(want) > 1e-9 || s.Units[0].ID != w.Players[0].Commander {
		t.Fatalf("player 1 sees %+v, want its commander on the chosen spot", s.Units)
	}
	c := w.Unit(w.Players[0].Commander)
	if c.Cell != w.Bodies[0].Terrain.CellAt(want) || w.StartPositions()[0] != c.Pos || !w.CellVisible(1, 1, c.Cell) {
		t.Fatal("cell, start position or vision was left behind at the old start")
	}
	seen := 0
	for cell := range w.Bodies[0].Terrain.Cells {
		if w.CellVisible(1, 1, int32(cell)) {
			seen++
		}
	}
	for range vision.Interval {
		w.Step(nil)
	}
	for cell := range w.Bodies[0].Terrain.Cells {
		if w.CellVisible(1, 1, int32(cell)) {
			seen--
		}
	}
	if seen != 0 {
		t.Fatalf("%d cells were lit after landing that the commander can't see", seen)
	}
	if w.Players[0].Metal.Stored != metal {
		t.Fatal("the economy ran before the game began")
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{c.ID}, Body: 1, Pos: z[0].Center}})
	if len(c.Orders) != 1 {
		t.Fatal("orders don't work after the landing")
	}
	w.Step(landCmd(1, want))
	if len(c.Orders) != 1 || w.landing.on {
		t.Fatal("landing twice")
	}
}

// Whoever doesn't choose lands on the start it would have had without the
// phase, and the game goes on from there.
func TestLandingTimeout(t *testing.T) {
	cfg := landingConfig(5, 3, 45)
	w := New(cfg)
	for range LandingTime - 1 {
		w.Step(nil)
	}
	if !w.Snapshot().Landing.On {
		t.Fatal("the phase ended early")
	}
	w.Step(nil)
	if w.Snapshot().Landing.On {
		t.Fatal("the phase didn't end in time")
	}
	cfg.Landing = false
	plain := New(cfg)
	for i, p := range w.Players {
		if a, b := w.Unit(p.Commander).Pos, plain.Unit(plain.Players[i].Commander).Pos; a.Dist(b) > 1e-6 {
			t.Errorf("player %d landed %.2f from its start", p.ID, a.Dist(b))
		}
	}
}

func TestLandingDeterministic(t *testing.T) {
	run := func(move bool) []uint64 {
		w := New(landingConfig(9, 2, 45))
		var out []uint64
		for i := range 400 {
			var cmds []protocol.Command
			if i == 10 && move {
				cmds = landCmd(1, farCell(w, w.Snapshot().Landing.Zones[0]))
			}
			if i == 60 {
				cmds = landCmd(2, w.Snapshot().Landing.Zones[1].Spot)
			}
			if i == 80 && !move {
				cmds = landCmd(1, w.Snapshot().Landing.Zones[0].Spot)
			}
			w.Step(cmds)
			out = append(out, w.Hash())
		}
		return out
	}
	a, b, c := run(true), run(true), run(false)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same choices, different games")
	}
	if a[9] != c[9] || a[10] == c[10] || a[399] == c[399] {
		t.Fatal("the hash misses the choice")
	}
}
