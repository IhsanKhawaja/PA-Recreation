package client

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func fullCatalog() map[protocol.DefID]protocol.DefInfo {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	return cat
}

// builderDefs are all units that build structures.
func builderDefs() []protocol.DefInfo {
	return slices.DeleteFunc(defs.Catalog(), func(d protocol.DefInfo) bool { return d.Kind != protocol.DefUnit || len(d.Builds) == 0 })
}

// Everything somebody can build is in the group where one looks for it.
func TestBuildGroups(t *testing.T) {
	want := map[buildGroup][]protocol.DefID{
		groupFactories: {defs.BotFactory, defs.VehicleFactory, defs.AirFactory, defs.NavalFactory, defs.OrbitalLauncher, defs.OrbitalFactory,
			defs.AdvBotFactory, defs.AdvVehicleFactory, defs.AdvAirFactory, defs.AdvNavalFactory, defs.UnitCannon,
			defs.BotTitanFrame, defs.VehicleTitanFrame, defs.AirTitanFrame, defs.OrbitalTitanFrame},
		groupDefense: {defs.DefenseTurret, defs.LightTurret, defs.AATurret, defs.OrbitTurret, defs.Wall, defs.Mine, defs.Lob, defs.TorpedoTower,
			defs.Artillery, defs.AdvTurret, defs.AdvAATurret, defs.AdvArtillery, defs.MissileTower, defs.NukeLauncher, defs.AntiNuke,
			defs.AdvTorpedoTower, defs.PlanetBreaker, defs.OrbitalPlatform},
		groupUtility: {defs.MetalExtractor, defs.EnergyPlant, defs.MetalStorage, defs.EnergyStorage, defs.Radar, defs.Teleporter,
			defs.AdvExtractor, defs.AdvPlant, defs.AdvRadar, defs.Jammer, defs.GasRig, defs.PlanetEngine},
	}
	cat := fullCatalog()
	for _, b := range builderDefs() {
		for _, id := range b.Builds {
			if g := groupOf(cat[id]); !slices.Contains(want[g], id) {
				t.Errorf("%s is in %s", id, buildGroupNames[g])
			}
		}
	}
	for id, adv := range map[protocol.DefID]bool{defs.MetalExtractor: false, defs.AdvExtractor: true, defs.BotFactory: false, defs.AdvBotFactory: true,
		defs.AdvAATurret: true, defs.UnitCannon: true, defs.BotTitanFrame: true, defs.AdvBotFabricator: false} {
		if got := advancedBuilding(cat[id]); got != adv {
			t.Errorf("%s: advanced %v", id, got)
		}
	}
}

// Every builder's menu has all that it builds, group after group and the advanced last,
// and each letter picks what it picked before there were groups.
func TestGroupedMenus(t *testing.T) {
	cat, keys := fullCatalog(), DefaultActionMap()
	stack := contextStack(false, true, false, true)
	for _, b := range builderDefs() {
		menu := builderMenu(b, cat)
		if len(menu) != len(b.Builds) {
			t.Errorf("%s: %d tiles for %d buildings", b.ID, len(menu), len(b.Builds))
		}
		for i, d := range menu {
			if !slices.Contains(b.Builds, d.ID) {
				t.Errorf("%s offers %s", b.ID, d.ID)
			}
			if i > 0 {
				p := menu[i-1]
				if groupOf(p) > groupOf(d) || groupOf(p) == groupOf(d) && advancedBuilding(p) && !advancedBuilding(d) {
					t.Errorf("%s: %s comes before %s", b.ID, p.ID, d.ID)
				}
			}
		}
		for _, id := range b.Builds {
			d := cat[id]
			if d.Hotkey == "" || b.SpecialRange > 0 && d.Hotkey == specialLetter {
				continue
			}
			if got := resolveKey(stack, rl.KeyA+int32(d.Hotkey[0]-'a'), keys, menu, nil); got != (action{kind: actPickStructure, def: id}) {
				t.Errorf("%s: %s gives %+v, want %s", b.ID, d.Hotkey, got, id)
			}
		}
		spans, n := groupSpans(menu), 0
		for _, s := range spans {
			if s.first != n {
				t.Errorf("%s: %s begins at %d, want %d", b.ID, buildGroupNames[s.group], s.first, n)
			}
			n += s.n
		}
		if len(menu) > tileCols && n != len(menu) || len(menu) <= tileCols && spans != nil {
			t.Errorf("%s: %d groups with %d of %d tiles", b.ID, len(spans), n, len(menu))
		}
	}
}

// In every window and at every UI scale a grouped menu is on the screen under the
// warnings, nothing on it covers anything else, and the selection still has room.
func TestGroupedMenuLayout(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	cat := fullCatalog()
	for _, sz := range windows {
		for _, own := range []float64{uiScaleRange[0], 1, uiScaleRange[1]} {
			w, h := sz[0], sz[1]
			hudK = hudScaleFor(w, h) * own
			for _, b := range builderDefs() {
				menu := builderMenu(b, cat)
				cols := menuCols(len(menu), w)
				tiles, heads := menuRects(groupSpans(menu), len(menu), cols, px(14), h-px(10))
				all := slices.Concat(tiles, heads)
				for i, r := range all {
					if r.Min.X < 0 || r.Max.X > podWidthOf(cols) || r.Max.Y > h {
						t.Errorf("%v × %.2f, %s: %+v is off the plate", sz, own, b.ID, r)
					}
					for _, q := range all[i+1:] {
						if overlaps(r, q) {
							t.Fatalf("%v × %.2f, %s: %+v is over %+v", sz, own, b.ID, r, q)
						}
					}
				}
				in := inputState{buildRows: tiles, buildHeads: heads}
				if top := tabRects(1, 0, in.buildTop())[0].Min.Y; top < px(80) {
					t.Errorf("%v × %.2f, %s: the menu begins at %.0f, in the gauges", sz, own, b.ID, top)
				}
				sel := selectionRectsBeside(podWidthOf(cols), 8, w, h-px(29))
				for _, r := range sel {
					if r.Min.X < podWidthOf(cols) || r.Max.X > cornerPlate(w, h).Min.X {
						t.Errorf("%v × %.2f, %s: the selection's %+v is over a panel", sz, own, b.ID, r)
					}
				}
			}
		}
	}
}

// With a wide window the longest menu is no higher than its rows were without groups.
func TestLongMenuIsWide(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	hudK = hudScaleFor(1280, 800)
	menu := builderMenu(fullCatalog()[defs.AdvBotFabricator], fullCatalog())
	cols := menuCols(len(menu), 1280)
	_, heads := menuRects(groupSpans(menu), len(menu), cols, px(14), 800)
	if old := tileRects(len(menu), px(14), 800)[0].Min.Y - px(panelEdge); cols != wideCols || heads[0].Min.Y < old-px(20) {
		t.Errorf("%d in a row, from %.0f on; without groups from %.0f", cols, heads[0].Min.Y, old)
	}
	if menuCols(len(menu), 700) != tileCols || menuCols(20, 1280) != tileCols {
		t.Error("wide without room or need")
	}
}

// A banner is at the left edge, or beside the build menu where that is in its way.
func TestAlertsKeepOffTheMenu(t *testing.T) {
	menu := screenRect{Min: screenPt{-10, 400}, Max: screenPt{300, 812}}
	pods := []screenRect{{Min: screenPt{400, 700}, Max: screenPt{800, 812}}, menu}
	if x := alertLeft(100, 150, pods); x != 0 {
		t.Errorf("over the menu it begins at %.0f", x)
	}
	if x := alertLeft(360, 410, pods); x != 300 {
		t.Errorf("at the menu it begins at %.0f, want 300", x)
	}
}
