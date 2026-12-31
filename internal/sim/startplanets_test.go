package sim

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// startsConfig is a match for players in a new system of so many planets, all of which with
// ground are marked as places to start.
func startsConfig(seed uint64, players, planets int, landing bool) Config {
	s := planetspec.Generate(seed, planets, 0, players)
	for n := 2; n <= s.Bodies(); n++ {
		s.SetStart(n, true)
	}
	cfg := DefaultConfig()
	cfg.Seed, cfg.Players, cfg.Cliffs, cfg.Landing, cfg.Planet, cfg.Moons = seed, players, true, landing, &s.Home, s.All()
	return cfg
}

// Every player has a zone on the first planet and one on the others while there is room,
// each with metal, open ground and a border of its own; and nothing changes on the first.
func TestStartPlanets(t *testing.T) {
	for _, c := range []struct{ players, planets int }{{1, 2}, {2, 2}, {2, 5}, {4, 4}, {8, 3}, {8, 10}} {
		others := 0
		for seed := uint64(1); seed <= 3; seed++ {
			cfg := startsConfig(seed, c.players, c.planets, true)
			w := New(cfg)
			plain := cfg.clone()
			for i := range plain.Moons {
				plain.Moons[i].Start = false
			}
			before := New(plain).Snapshot().Landing.Zones
			land := w.Snapshot().Landing
			var first []protocol.LandingZone
			most, least := 0, 99
			for id := protocol.PlayerID(1); int(id) <= c.players; id++ {
				own := w.SnapshotFor(id).Landing.Zones
				if len(own) == 0 || own[0].Body != 1 || own[0].Player != id {
					t.Fatalf("%d players, seed %d: player %d's zones don't begin on the first planet", c.players, seed, id)
				}
				first = append(first, own[0])
				most, least = max(most, len(own)), min(least, len(own))
				others += len(own) - 1
				for i, z := range own {
					if slices.ContainsFunc(own[:i], func(o protocol.LandingZone) bool { return o.Body == z.Body }) {
						t.Errorf("player %d has two zones on planet %d", id, z.Body)
					}
					if z.Chosen {
						t.Error("a zone is chosen before anybody has")
					}
				}
			}
			if most-least > 1 {
				t.Errorf("%d players, %d planets, seed %d: one has %d places to land, another %d", c.players, c.planets, seed, most, least)
			}
			if !slices.EqualFunc(first, before, func(a, b protocol.LandingZone) bool {
				return a.Spot == b.Spot && a.Radius == b.Radius && slices.Equal(a.Cells, b.Cells)
			}) {
				t.Errorf("%d players, seed %d: the starts on the first planet are others now", c.players, seed)
			}
			for i, z := range land.Zones {
				b := w.Body(z.Body)
				if z.Body == 1 {
					continue
				}
				metal := metalNear(b.Terrain, landComponents(b.Terrain), b.Terrain.CellAt(z.Spot.Norm()))
				if metal < 2 || len(z.Cells) < 20 {
					t.Errorf("%d players, seed %d: player %d has %d metal spots and %d cells to land on, on planet %d", c.players, seed, z.Player, metal, len(z.Cells), z.Body)
				}
				for _, o := range land.Zones[:i] {
					if o.Body == z.Body && z.Center.Norm().AngleTo(o.Center.Norm())*b.Radius < z.Radius+o.Radius-1e-6 {
						t.Errorf("the zones of players %d and %d on planet %d overlap", z.Player, o.Player, z.Body)
					}
				}
			}
		}
		if others == 0 {
			t.Errorf("%d players on %d planets: nobody can start anywhere but on the first", c.players, c.planets)
		}
	}
}

// Whoever chooses another planet starts there, with all that goes with it.
func TestLandOnAnotherPlanet(t *testing.T) {
	w := New(startsConfig(1, 2, 3, true))
	if w.Snapshot().Landing.TicksLeft != LandingTimeMany {
		t.Error("no more time for more planets")
	}
	own := w.SnapshotFor(1).Landing.Zones
	if len(own) < 2 {
		t.Fatal("the test needs a second place to start")
	}
	land := func(p protocol.PlayerID, z protocol.LandingZone, at mathx.Vec3) {
		w.Step([]protocol.Command{{Player: p, Kind: protocol.CmdLand, Body: z.Body, Pos: at}})
	}
	chosen := func() (out []protocol.BodyID) {
		for _, z := range w.SnapshotFor(1).Landing.Zones {
			if z.Chosen {
				out = append(out, z.Body)
			}
		}
		return out
	}
	z := own[len(own)-1]
	land(1, own[0], own[0].Spot)
	land(1, z, z.Spot)
	land(1, own[0], z.Spot.Neg()) // nowhere
	if got := chosen(); !slices.Equal(got, []protocol.BodyID{z.Body}) {
		t.Fatalf("chosen are the planets %v, want only %d", got, z.Body)
	}
	land(2, w.SnapshotFor(2).Landing.Zones[0], w.SnapshotFor(2).Landing.Zones[0].Spot)
	if w.Snapshot().Landing.On {
		t.Fatal("both have chosen, but the game hasn't begun")
	}
	c := w.Unit(w.Players[0].Commander)
	b := w.Body(z.Body)
	if c.Body != z.Body || c.Cell != b.Terrain.CellAt(z.Spot) || !w.CellVisible(1, z.Body, c.Cell) || w.StartPositions()[0] != c.Pos || !slices.Equal(w.StartBodies(), []protocol.BodyID{z.Body, 1}) {
		t.Fatalf("the commander is at %v on planet %d, the start on %v", c.Pos, c.Body, w.StartBodies())
	}
	if seen, _ := w.VisibleCells(1, 1); seen != 0 {
		t.Errorf("it sees %d cells of the first planet", seen)
	}
	spot := c.Pos.Add(c.Forward.Scale(40))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{c.ID}, Body: z.Body, Pos: spot}})
	for range 200 {
		w.Step(nil)
	}
	if c.Pos.Dist(w.StartPositions()[0]) < 20 {
		t.Error("it can't walk there")
	}
}

// Without the landing phase Config.StartOn says who starts where, as far as there is room.
func TestStartOn(t *testing.T) {
	cfg := startsConfig(1, 2, 3, false)
	cfg.StartOn = []protocol.BodyID{2, 9}
	w := New(cfg)
	if got := w.StartBodies(); !slices.Equal(got, []protocol.BodyID{2, 1}) {
		t.Fatalf("they start on %v", got)
	}
	if s := w.SnapshotFor(1); len(s.Units) != 1 || s.Units[0].Body != 2 {
		t.Errorf("player 1 sees %+v", s.Units)
	}
}

// Those who are to start on a planet get its places before the others do.
func TestStartOnTakesTurns(t *testing.T) {
	for seed := uint64(1); seed <= 4; seed++ {
		cfg := startsConfig(seed, 4, 3, false)
		cfg.StartOn = []protocol.BodyID{1, 2, 1, 3}
		got := New(cfg).StartBodies()
		if got[0] != 1 || got[2] != 1 || got[1] == 1 && len(New(startsConfig(seed, 4, 3, true)).Snapshot().Landing.Zones) == 6 {
			t.Errorf("seed %d: they start on %v", seed, got)
		}
	}
}
