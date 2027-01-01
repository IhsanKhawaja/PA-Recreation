package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// Computer players on one planet have one graph of it between them, and those of another
// match, or of a planet with the same cells and other water, have their own.
func TestGroundIsShared(t *testing.T) {
	td, _ := sim.New(sim.DefaultConfig()).Terrain(1)
	a, b := New(1, td), New(2, td)
	if a.loc != b.loc || a.paths.walkGraph != b.paths.walkGraph {
		t.Error("two players have a copy each")
	}
	if a.paths == b.paths {
		t.Error("two players have one heap to search with")
	}
	dry := td
	dry.Water = make([]bool, len(td.Water))
	if c := New(1, dry); c.paths.walkGraph == a.paths.walkGraph || len(c.paths.edges) <= len(a.paths.edges) {
		t.Error("without water it is another graph")
	}
	if got := newWalkGraph(&td); len(got.edges) != len(a.paths.edges) {
		t.Errorf("%d edges, want %d", len(a.paths.edges), len(got.edges))
	}
	New(1, protocol.TerrainData{Body: 1}) // nothing to share
}
