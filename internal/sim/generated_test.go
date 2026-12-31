package sim

import (
	"fmt"
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

// Solar systems made up by the game (planetspec.Generate).

// TestGeneratedSystemsWork: on whatever is made up, everybody has a start next to metal, on
// one landmass, for any number of players.
func TestGeneratedSystemsWork(t *testing.T) {
	seeds := uint64(8)
	if testing.Short() {
		seeds = 2
	}
	for players := 2; players <= 8; players++ {
		t.Run(fmt.Sprintf("%d players", players), func(t *testing.T) {
			t.Parallel()
			for i := range 3 * seeds {
				seed, size := i*7919+uint64(players), int(i%3)
				s := planetspec.Generate(seed, 1, size, players)
				cfg := systemConfig(seed*31, s)
				cfg.Players = players
				_, rng := newRNG(cfg.Seed)
				pl := newHome(cfg, rng).Terrain
				// First what it takes, however starts are picked: enough places next to metal.
				if err := checkMetal(cfg, pl); err != nil {
					t.Errorf("seed %d, size %d: %v", seed, size, err)
				} else if n := placesNearMetal(pl, 3*spawnClose); n < players {
					t.Errorf("seed %d, size %d: only %d places far enough apart", seed, size, n)
				}
				if players <= generatedFair {
					if _, err := Preview(cfg); err != nil {
						t.Errorf("seed %d, size %d: %v", seed, size, err)
					}
				}
			}
		})
	}
}

// generatedFair is up to how many players startCells finds them fair starts. TODO: 8, once
// the fair groups of five to eight are in (spawncrowd.go).
const generatedFair = 4

// placesNearMetal is how many metal clusters worth starting at there are on one landmass, all
// at least gap apart.
func placesNearMetal(pl *planet.Planet, gap float64) int {
	comp, best := landComponents(pl), 0
	for _, first := range pl.MetalClusters {
		got := []mathx.Vec3{pl.Cells[first.Center]}
		for {
			next, most := -1, gap
			for i, c := range pl.MetalClusters {
				if comp[c.Center] != comp[first.Center] || len(c.Spots) < checkNear {
					continue
				}
				near := math.Inf(1)
				for _, g := range got {
					near = min(near, pl.Cells[c.Center].AngleTo(g)*pl.Radius)
				}
				if near > most {
					next, most = i, near
				}
			}
			if next < 0 {
				break
			}
			got = append(got, pl.Cells[pl.MetalClusters[next].Center])
		}
		best = max(best, len(got))
	}
	return best
}

// Ten bodies: they are what was asked for, the same twice though they are made side by side,
// and a lander gets from the first to any of them in a few minutes.
func TestTenBodies(t *testing.T) {
	s := planetspec.Generate(7, planetspec.MaxBodies, 1, 2)
	cfg := systemConfig(7, s)
	w, again := New(cfg), New(cfg)
	if len(w.Bodies) != MaxBodies {
		t.Fatalf("%d bodies", len(w.Bodies))
	}
	type trip struct {
		u  *Unit
		to *Body
	}
	var trips []trip
	var cmds []protocol.Command
	for i, b := range w.Bodies {
		spec := s.Body(i + 1)
		if b.ID != protocol.BodyID(i+1) || b.Radius != spec.Radius || b.Look.Kind != spec.Kind {
			t.Errorf("body %d is %v, %v, not %+v", b.ID, b.Radius, b.Look.Kind, spec)
		}
		if spec.Kind.Gas() || i == 0 {
			continue
		}
		if len(b.Terrain.MetalSpots) < 2*spec.Metal/3 {
			t.Errorf("body %d has %d metal spots of %d", b.ID, len(b.Terrain.MetalSpots), spec.Metal)
		}
		u := w.SpawnUnit(defs.Get(defs.OrbitalLander), 1, 1, w.Bodies[0].Terrain.Cells[0])
		again.SpawnUnit(u.Def, 1, 1, u.Pos)
		trips = append(trips, trip{u, b})
		for c := range b.Terrain.Cells {
			if b.Terrain.Walkable(int32(c)) {
				cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdTransfer, Units: []protocol.EntityID{u.ID}, Body: b.ID, Pos: b.Terrain.Cells[c]})
				break
			}
		}
	}
	w.Step(cmds)
	again.Step(cmds)
	for left := len(trips); left > 0; {
		if w.Tick() > 5*60*TickRate {
			t.Fatalf("%d landers are still on their way after 5 minutes", left)
		}
		w.Step(nil)
		again.Step(nil)
		left = 0
		for _, tr := range trips {
			if tr.u.InTransit() {
				left++
			} else if tr.u.Body != tr.to.ID {
				t.Fatalf("a lander for body %d is on %d", tr.to.ID, tr.u.Body)
			}
		}
	}
	if w.Hash() != again.Hash() {
		t.Error("two copies differ")
	}
	t.Logf("the last lander was there after %d s", w.Tick()/TickRate)
}
