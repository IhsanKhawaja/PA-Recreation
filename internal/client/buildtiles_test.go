package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func rectsOverlap(a, b screenRect) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y
}

func TestTileRectsLayout(t *testing.T) {
	const w, h = 1280.0, 800.0
	bottom := h - 40
	sel := selectionPanelRects(8, w, bottom)
	for _, n := range []int{1, 5, 6, 11, 14} {
		build := tileRects(n, px(14), bottom)
		fac := tileRects(n, w-panelWidth()-px(14), bottom)
		if len(build) != n {
			t.Fatalf("n=%d got %d rects", n, len(build))
		}
		for i, r := range build {
			if r.Max.Y > bottom || r.Min.X < 0 || r.Max.X > podWidth() {
				t.Errorf("n=%d tile %d outside column: %+v", n, i, r)
			}
			if r.Min.Y < 200 {
				t.Errorf("n=%d tile %d too tall a grid: %+v", n, i, r)
			}
			for j := range build[:i] {
				if rectsOverlap(r, build[j]) {
					t.Errorf("n=%d tiles %d,%d overlap", n, i, j)
				}
			}
			for _, s := range sel {
				if rectsOverlap(r, s) {
					t.Errorf("n=%d build tile %d overlaps selection panel", n, i)
				}
			}
		}
		for i, r := range fac {
			if r.Max.X > w || r.Max.Y > bottom {
				t.Errorf("n=%d factory tile %d off screen", n, i)
			}
			for _, s := range sel {
				if rectsOverlap(r, s) {
					t.Errorf("n=%d factory tile %d overlaps selection panel", n, i)
				}
			}
		}
	}
	if tileRects(0, 0, 0) != nil {
		t.Error("no tiles expected for n=0")
	}
}

func TestTileHitTest(t *testing.T) {
	rects := tileRects(7, 12, 760)
	menu := make([]protocol.DefInfo, 7)
	for i := range menu {
		menu[i] = protocol.DefInfo{ID: protocol.DefID(string(rune('a' + i)))}
	}
	for i, r := range rects {
		c := screenPt{(r.Min.X + r.Max.X) / 2, (r.Min.Y + r.Max.Y) / 2}
		d, ok := tileDefAt(rects, menu, c)
		if !ok || d.ID != menu[i].ID {
			t.Errorf("tile %d hit = %v %v", i, d.ID, ok)
		}
	}
	if _, ok := tileDefAt(rects, menu, screenPt{900, 10}); ok {
		t.Error("hit outside tiles")
	}
}

// TestHotkeysMapToDefs: every tile's letter is its def's hotkey, and no two
// defs in one menu share a letter.
func TestHotkeysMapToDefs(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	for _, d := range defs.Catalog() {
		if len(d.Builds) == 0 {
			continue
		}
		seen := map[string]protocol.DefID{}
		for _, m := range menuDefs(d.Builds, cat) {
			k := hotkeyLabel(m)
			if m.ID == defs.AdvRadar || m.ID == defs.AdvAATurret || m.ID == defs.NukeLauncher || m.ID == defs.AntiNuke || m.ID == defs.OrbitTurret || m.ID == defs.MissileTower || m.ID == defs.Wall || m.ID == defs.LightTurret || m.ID == defs.Jammer || m.ID == defs.Mine || m.ID == defs.Lob || m.ID == defs.UnitCannon || m.ID == defs.TorpedoTower || m.ID == defs.AdvTorpedoTower || m.ID == defs.PlanetBreaker {
				continue // click only: that menu is out of letters
			}
			if k == "" {
				t.Errorf("%s has no hotkey in %s's menu", m.ID, d.ID)
				continue
			}
			if o, dup := seen[k]; dup {
				t.Errorf("%s: hotkey %s shared by %s and %s", d.ID, k, o, m.ID)
			}
			seen[k] = m.ID
			if string(rune(m.Hotkey[0]-'a'+'A')) != k {
				t.Errorf("label %s != hotkey %s", k, m.Hotkey)
			}
		}
	}
}

func TestShortOf(t *testing.T) {
	d := protocol.DefInfo{Cost: protocol.Cost{Metal: 100, Energy: 50}}
	if m, e := shortOf(d, 100, 10); m || !e {
		t.Errorf("short = %v %v", m, e)
	}
}

// A price is marked only while the economy is short: a big one takes more than fits in
// the storage at the start, and is built from the income all the same.
func TestSpare(t *testing.T) {
	d := protocol.DefInfo{Cost: protocol.Cost{Metal: 4800}}
	if m, _ := shortOf(d, spare(protocol.Resource{Stored: 1500, Capacity: 1500, Income: 80, Demand: 60}), 0); m {
		t.Error("marked with metal to spare")
	}
	if m, _ := shortOf(d, spare(protocol.Resource{Stored: 0, Capacity: 1500, Income: 80, Demand: 120}), 0); !m {
		t.Error("not marked while everything is slowed down")
	}
}
