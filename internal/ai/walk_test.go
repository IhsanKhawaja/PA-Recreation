package ai

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Base sites go by the walk (AI-5): the first factory stands on the free cell
// that is the shortest walk away, and nothing on land is put where nobody can
// walk to while there is room that can be reached.
func TestAIBaseSitesOnFoot(t *testing.T) {
	detour := false
	for turn := range 40 {
		sc := newScene(t)
		// A base next to water or a cliff: start somewhere else each time.
		sc.unit(2).Pos = sc.at(100+30*float64(turn), float64(turn))
		if cell := newCell(sc); sc.td.Water[cell] || sc.td.Cliff != nil && sc.td.Cliff[cell] {
			continue
		}
		p := New(2, sc.td)
		p.Think(sc.snap(0))
		last := 0.0
		for i, c := range p.near {
			if p.walk[c] < last {
				t.Fatalf("site %d of the list is a shorter walk (%.0f) than the one before (%.0f)", i, p.walk[c], last)
			}
			last = p.walk[c]
			straight := sc.td.Cells[c].AngleTo(p.base) * sc.td.Radius
			detour = detour || !math.IsInf(last, 1) && last > 2*straight && straight > 60
		}
		if dir, ok := p.baseSite(defs.BotFactory); ok && !p.onFoot(dir) {
			t.Errorf("start %d: the factory site can't be reached on foot", turn)
		}
	}
	if !detour {
		t.Error("test proves nothing: no cell near any base takes a detour")
	}
}

// newCell is the cell under the AI's commander.
func newCell(sc *scene) int32 {
	best, bestA := int32(0), math.Inf(1)
	for c, dir := range sc.td.Cells {
		if a := dir.AngleTo(sc.unit(2).Pos.Norm()); a < bestA {
			best, bestA = int32(c), a
		}
	}
	return best
}
