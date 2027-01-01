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
			if m.ID == defs.AdvRadar || m.ID == defs.AdvAATurret || m.ID == defs.NukeLauncher || m.ID == defs.AntiNuke || m.ID == defs.OrbitTurret || m.ID == defs.MissileTower || m.ID == defs.Wall || m.ID == defs.LightTurret || m.ID == defs.Jammer || m.ID == defs.Mine || m.ID == defs.Lob || m.ID == defs.UnitCannon || m.ID == defs.TorpedoTower || m.ID == defs.AdvTorpedoTower || m.ID == defs.PlanetBreaker || m.ID == defs.PlanetEngine {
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

// A tile's letter stands clear of the pictures: in a corner of its own tile, away from
// the letters beside it and from the price, and on a shade that a picture as bright as
// they get can be read through.
func TestKeyBoxIsClear(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	for _, win := range [][2]float64{{960, 600}, {1024, 768}, {1280, 800}, {1920, 1200}, {2560, 1600}} {
		hudK = hudScaleFor(win[0], win[1])
		size := float64(visorSize(20))
		wide := 0.7 * size // of an M or a W
		for i, r := range tileRects(2*tileCols, px(14), win[1]-px(20)) {
			b := keyBox(r, wide, size)
			if b.Min.X < r.Min.X || b.Min.Y < r.Min.Y || b.Max.X > (r.Min.X+r.Max.X)/2 || b.Max.Y > (r.Min.Y+r.Max.Y)/2 {
				t.Errorf("%v: letter %d is outside its corner: %+v in %+v", win, i, b, r)
			}
			// A queue of two digits stands beside the letter, inside the tile.
			c := countBox(r, 1.4*float64(visorSize(22)))
			if rectsOverlap(b, c) || c.Max.X > r.Max.X || c.Min.Y < r.Min.Y {
				t.Errorf("%v: count %d is in the way: %+v beside %+v in %+v", win, i, c, b, r)
			}
		}
	}
	behind := func(ink uint8) float64 { return 255*(1-float64(spotFill)/255) + float64(ink)*float64(spotFill)/255 }
	back := luminance(behind(glassInk[0]), behind(glassInk[1]), behind(glassInk[2]))
	if k := (luminance(float64(visorWarm.R), float64(visorWarm.G), float64(visorWarm.B)) + 0.05) / (back + 0.05); k < 4.5 {
		t.Errorf("contrast %.1f over a white picture", k)
	}
}
