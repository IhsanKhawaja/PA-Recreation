package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The sim's placement is placement.Check: fed only plain snapshot data (as
// the client and the AI feed it), Check gives the sim's answer, snapped site
// and assist target on every metal spot, every structure and a spread of cells,
// for both players. This replaces the AI's old mirror test: there is one set of
// rules now, and this pins the sim to it.
func TestSimPlacementIsSharedCheck(t *testing.T) {
	w := New(DefaultConfig())
	c := commander(w, 0)
	b := w.Body(c.Body)
	pl := b.Terrain
	here := c.Pos.Norm()

	// Structures of both players, finished and not, plus an extractor.
	w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, c.Body, nearDir(w, here, 30))
	w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, c.Body, nearDir(w, here, 60)).Built = 0.3
	w.SpawnUnit(defs.Get(defs.EnergyPlant), 2, c.Body, nearDir(w, here, 90)).Built = 0.5
	w.SpawnUnit(defs.Get(defs.BotFactory), 1, c.Body, nearDir(w, here, -50)).Built = 0
	w.SpawnUnit(defs.Get(defs.MetalExtractor), 2, c.Body, pl.Cells[pl.MetalSpots[0]]).Built = 0.1

	snap := w.Snapshot()
	td, ok := w.Terrain(c.Body)
	if !ok {
		t.Fatal("no terrain")
	}
	terrain := placement.Terrain{Radius: td.Radius, Cells: td.Cells, Water: td.Water, Cliff: td.Cliff, MetalSpots: td.MetalSpots,
		Loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)}
	catalog := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range w.DefCatalog() {
		catalog[d.ID] = d
	}
	structures := func(yield func(placement.Structure) bool) {
		for _, u := range snap.Units {
			d := catalog[u.Def]
			if u.Body != c.Body || d.Kind != protocol.DefStructure {
				continue
			}
			if !yield(placement.Structure{ID: u.ID, Owner: u.Owner, Def: u.Def, Dir: u.Pos.Norm(), Radius: d.Radius, Built: u.Built}) {
				return
			}
		}
	}

	var sites []mathx.Vec3
	for _, s := range pl.MetalSpots {
		sites = append(sites, pl.Cells[s])
	}
	for _, u := range snap.Units {
		sites = append(sites, u.Pos)
	}
	for i := 0; i < len(pl.Cells); i += 7 {
		// Offset a little from the cell center, like a real click.
		sites = append(sites, pl.Cells[i].Add(mathx.V3(0.001, -0.0007, 0.0004)).Scale(b.Radius))
	}

	var accepted, assisted, overlaps int
	for _, id := range []protocol.DefID{defs.MetalExtractor, defs.EnergyPlant, defs.BotFactory, defs.NavalFactory, defs.DefenseTurret} {
		def := defs.Get(id)
		for _, owner := range []protocol.PlayerID{1, 2} {
			for _, pos := range sites {
				dir, assist, fit := w.placement(owner, def, c.Body, pos)
				ok := fit == siteFree
				r := placement.Check(terrain, placement.FromInfo(catalog[id]), owner, pos.Norm(), structures)
				var assistID protocol.EntityID
				if assist != nil {
					assistID = assist.ID
				}
				if ok != r.OK || assistID != r.Assist || ok && !dir.ApproxEq(r.Dir, 1e-12) {
					t.Fatalf("%s by p%d at %v: sim (%v, assist %d, %v), shared (%v, assist %d, %v %v)",
						id, owner, pos, ok, assistID, dir, r.OK, r.Assist, r.Dir, r.Reason)
				}
				switch {
				case r.OK && r.Assist != 0:
					assisted++
				case r.OK:
					accepted++
				case r.Reason == placement.Overlap:
					overlaps++
				}
			}
		}
	}
	// The comparison must cover every outcome, or it proves nothing.
	if accepted == 0 || assisted == 0 || overlaps == 0 {
		t.Fatalf("too few cases: %d accepted, %d assists, %d overlaps", accepted, assisted, overlaps)
	}
}
