package sim

import (
	"fmt"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// Players who can share the parts of a planet start at the same place in each: same score,
// same metal, and a match works there.
func TestEvenStarts(t *testing.T) {
	type game struct {
		parts, players int
		teams          []uint8
	}
	games := []game{{2, 2, nil}, {3, 3, nil}, {4, 2, nil}, {4, 4, nil}, {4, 4, []uint8{1, 1, 2, 2}}, {2, 4, []uint8{1, 1, 2, 2}}, {6, 6, nil}, {6, 3, nil}, {4, 8, nil}, {2, 8, []uint8{1, 1, 1, 1, 2, 2, 2, 2}}}
	works, all := 0, 0
	for _, g := range games {
		for seed := uint64(1); seed <= 4; seed++ {
			s := planetspec.Spec{Name: "Even", Seed: seed, Radius: 600, Water: 0.15, Relief: 0.06, Metal: 48, Parts: g.parts}
			cfg := DefaultConfig()
			cfg.Seed, cfg.Players, cfg.Teams, cfg.Planet, cfg.Cliffs = seed, g.players, g.teams, &s, true
			name := fmt.Sprintf("%d players on %d parts, seed %d", g.players, g.parts, seed)
			cells, pl := startsOf(cfg)
			all++
			if _, err := Preview(cfg); err != nil {
				t.Logf("%s: %v", name, err)
				continue
			}
			works++
			comp := landComponents(pl)
			if g.players <= g.parts {
				img := map[int32]bool{}
				for _, c := range pl.Images(cells[0]) {
					img[c] = true
				}
				for i, c := range cells {
					if !img[c] {
						t.Errorf("%s: player %d isn't where the first is", name, i+1)
					}
				}
			}
			if g.teams != nil && g.players > g.parts { // each team in a part of its own, or at least all parts alike
				if near(metalNear(pl, comp, cells[0]), metalNear(pl, comp, cells[g.players/2])) > 2 {
					t.Errorf("%s: the teams have %d and %d metal spots", name, metalNear(pl, comp, cells[0]), metalNear(pl, comp, cells[g.players/2]))
				}
			}
			for i, c := range cells {
				for _, d := range cells[:i] {
					if a := pl.Cells[c].AngleTo(pl.Cells[d]) * pl.Radius; a < 2*spawnClose {
						t.Errorf("%s: two start %.0f apart", name, a)
					}
				}
			}
		}
	}
	if works < all*3/4 {
		t.Errorf("only %d of %d seeds work", works, all)
	}
	t.Logf("%d of %d seeds work", works, all)
}

func near(a, b int) int { return max(a-b, b-a) }

// A planet's own angle is where a match finds it.
func TestAngle(t *testing.T) {
	s := planetspec.Premade()[0]
	s.Home.Angle, s.Home.Called = 90, "Vega"
	s.Moon[0].Angle, s.Moon[0].Tilt, s.Moon[0].Called = 360, 0, "Vega II"
	cfg := DefaultConfig()
	cfg.Sun, cfg.Planet, cfg.Moons = true, &s.Home, s.All()
	snap := New(cfg).Snapshot()
	home, moon := snap.Bodies[0], snap.Bodies[1]
	if home.Pos.X > 1 || home.Pos.X < -1 || home.Pos.Z < 11000 {
		t.Errorf("the first planet is at %v, want a quarter of the way around", home.Pos)
	}
	if rel := moon.Pos.Sub(home.Pos); rel.X < 1999 || rel.Z > 1 || rel.Z < -1 {
		t.Errorf("the moon is at %v from it", rel)
	}
	if home.Name != "Vega" || moon.Name != "Vega II" || snap.Bodies[2].Name != "" {
		t.Errorf("names: %q, %q, %q", home.Name, moon.Name, snap.Bodies[2].Name)
	}
}
