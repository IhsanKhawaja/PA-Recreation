package lessons

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func start(t *testing.T, id string) *Game {
	t.Helper()
	g, err := New(id)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// The same orders give the same match, script included.
func TestSameEveryTime(t *testing.T) {
	for _, id := range All {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			a, b := start(t, id), start(t, id)
			for range 260 * sim.TickRate {
				a.Step(nil)
				b.Step(nil)
			}
			if a.Hash() != b.Hash() {
				t.Error("two runs differ")
			}
		})
	}
}

func count(g *Game, owner protocol.PlayerID, def protocol.DefID) int {
	n := 0
	for _, u := range g.Units {
		if u.Owner == owner && u.Def.ID == def && u.Built >= 1 {
			n++
		}
	}
	return n
}

// Everything a lesson starts with is there, stands on ground it can stand on
// and stays there by itself.
func TestStart(t *testing.T) {
	want := map[string][]struct {
		owner protocol.PlayerID
		def   protocol.DefID
		n     int
	}{
		Camera:  {{pupil, defs.Commander, 1}},
		Factory: {{pupil, defs.MetalExtractor, 3}, {pupil, defs.EnergyPlant, 3}},
		Army:    {{pupil, defs.BotRaider, 10}, {pupil, defs.BotHeavy, 4}, {enemy, defs.BotRaider, outpostGuards}, {enemy, defs.EnergyPlant, 1}},
		Moon:    {{pupil, defs.OrbitalLauncher, 1}, {pupil, defs.MetalExtractor, 4}},
		Match:   {{enemy, defs.Commander, 1}, {enemy, defs.BotFactory, 1}, {enemy, defs.BotRaider, guardsKept - 1}, {enemy, defs.MetalExtractor, 2}},
	}
	for _, id := range All {
		g := start(t, id)
		for range 2 * sim.TickRate {
			g.Step(nil)
		}
		for _, w := range want[id] {
			if n := count(g, w.owner, w.def); n < w.n {
				t.Errorf("%s: player %d has %d %s, want %d", id, w.owner, n, w.def, w.n)
			}
		}
		for _, u := range g.Units {
			if pl := g.ground(); u.Body == 1 && u.Def.Layer == protocol.LayerLand && !pl.Walkable(pl.CellAt(u.Pos)) {
				t.Errorf("%s: a %s stands where nothing can", id, u.Def.ID)
			}
		}
	}
	if _, err := New("nothing"); err == nil {
		t.Error("a lesson nobody knows was made")
	}
}

// The first metal is near the start, and the enemy's base can be walked to.
func TestPlanet(t *testing.T) {
	g := start(t, Match)
	pl, near := g.ground(), 0
	for _, c := range pl.MetalSpots {
		if g.apart(pl.Cells[c], g.home) < 90 {
			near++
		}
	}
	if near < 4 {
		t.Errorf("%d metal spots near the start, want 4", near)
	}
	if d := g.apart(g.home, g.base); d < 350 || d > 480 {
		t.Errorf("the enemy's base is %.0f away", d)
	}
	if comp := pl.LandComponents(); comp[pl.CellAt(g.home)] != comp[pl.CellAt(g.base)] {
		t.Error("water between the bases")
	}
}

// The army lesson never runs out of fighters while the commander lives, and
// doesn't pile them up either.
func TestReserves(t *testing.T) {
	g := start(t, Army)
	for _, u := range g.fighters(pupil) {
		u.Health = 0
	}
	most := 0
	for range 60 * sim.TickRate {
		g.Step(nil)
		most = max(most, len(g.fighters(pupil)))
	}
	if n := len(g.fighters(pupil)); n < reserveLeast || most >= 2*reserveSize+reserveLeast {
		t.Errorf("%d fighters after a minute, %d at most", n, most)
	}
}

// The raids of the last lesson are small enough for a commander to beat alone.
func TestRaids(t *testing.T) {
	g := start(t, Match)
	most := 0
	for range 12 * 60 * sim.TickRate {
		g.Step(nil)
		most = max(most, len(g.fighters(enemy)))
	}
	c := g.Unit(g.Player(pupil).Commander)
	if c == nil || c.Health < c.Def.MaxHealth/2 {
		t.Error("twelve minutes of raids are too much for a commander who only stands there")
	}
	if most > guardsKept+2*raidSize {
		t.Errorf("the enemy had %d fighters at once", most)
	}
}
