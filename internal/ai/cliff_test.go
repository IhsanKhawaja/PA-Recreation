package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// The AI's placement terrain carries the cliff flags, so its site check
// rejects cliff cells like the sim does.
func TestPlaceTerrainCarriesCliffs(t *testing.T) {
	cfg := sim.DefaultConfig()
	cfg.Cliffs = true
	td, ok := sim.New(cfg).Terrain(1)
	if !ok || td.Cliff == nil {
		t.Fatal("no cliff terrain")
	}
	p := &Player{td: td}
	pt := p.placeTerrain()
	if len(pt.Cliff) != len(td.Cliff) {
		t.Fatal("placeTerrain dropped Cliff")
	}
	for i, c := range td.Cliff {
		if c != pt.Cliff[i] {
			t.Fatalf("cell %d differs", i)
		}
	}
}
