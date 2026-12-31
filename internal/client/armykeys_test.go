package client

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func TestPickAll(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	var units []protocol.UnitState
	for i, d := range []protocol.DefID{defs.Commander, defs.BotFabricator, defs.BotFabricator, defs.BotFactory, defs.AirFactory, defs.VehicleTank,
		defs.AirBomber, defs.NavalFrigate, defs.OrbitalLaser, defs.DefenseTurret, defs.VehicleScout, defs.NukeLauncher} {
		units = append(units, protocol.UnitState{ID: protocol.EntityID(i + 1), Def: d, Owner: 1, Body: 1, Built: 1})
	}
	units[2].Orders = 1
	units[4].Queue = []protocol.DefID{defs.AirBomber}
	units = append(units, protocol.UnitState{ID: 20, Def: defs.VehicleTank, Owner: 2, Body: 1, Built: 1})
	for kind, want := range map[pickKind]selection{pickCommander: {1}, pickIdleBuilders: {2}, pickFactories: {4, 5}, pickIdleFactories: {4},
		pickArmy: {6, 7, 8, 9}, pickLand: {6}, pickAir: {7}, pickNaval: {8}, pickNone: nil} {
		if got := pickAll(kind, units, cat, 1); !slices.Equal(got, want) {
			t.Errorf("%d selects %v, want %v", kind, got, want)
		}
	}
}

// F is for idle fabricators whatever is selected: nothing that builds has it for
// something it builds, and no letter in a build list takes an order's place there.
func TestIdleKeyIsFree(t *testing.T) {
	keys := DefaultActionMap()
	for _, d := range defs.Catalog() {
		if d.Hotkey != "" && keyRune(keys.Key(ActIdleBuilders)) == rune(d.Hotkey[0]) {
			t.Errorf("%s has the key as well", d.Name)
		}
	}
	for _, act := range []Action{ActIdleBuilders, ActReclaim} {
		if s := conflictText(keys, act, defs.Catalog()); s != "" {
			t.Errorf("action %d %s", act, s)
		}
	}
	keys.keys[ActIdleBuilders] = rl.KeyC
	if conflictText(keys, ActIdleBuilders, defs.Catalog()) == "" {
		t.Error("on the letter of the fabricators, and Settings doesn't say so")
	}
}

func TestPickKeys(t *testing.T) {
	for _, c := range []struct {
		key        int32
		shift, alt bool
		want       pickKind
	}{{rl.KeyC, false, true, pickCommander}, {rl.KeyC, false, false, pickNone}, {rl.KeyF, false, true, pickNone}, {rl.KeyF1, true, false, pickFactories},
		{rl.KeyF1, false, false, pickNone}, {rl.KeyF2, false, false, pickArmy}, {rl.KeyF2, false, true, pickNone}, {rl.KeyF2, true, false, pickIdleFactories}, {rl.KeyF3, true, false, pickArmy}, {rl.KeyF6, true, false, pickNaval}, {rl.KeyF7, true, false, pickNone}} {
		if got := pickOf(c.key, c.shift, c.alt); got != c.want {
			t.Errorf("key %d shift %v alt %v: %d, want %d", c.key, c.shift, c.alt, got, c.want)
		}
	}
	units := testUnits()
	view := screenRect{Max: screenPt{800, 600}}
	var all selection
	for _, u := range units {
		all = append(all, u.ID)
	}
	slices.Sort(all)
	for _, id := range shownOf(all, units, view) {
		i := slices.IndexFunc(units, func(u projectedUnit) bool { return u.ID == id })
		if !units[i].Visible || !view.contains(units[i].Screen) {
			t.Errorf("%d isn't on the screen", id)
		}
	}
}

// Text on no plate keeps its size in a small window and grows with a large one, as the
// panels do, and only one kind of hint is beside the cursor.
func TestLinesOfText(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	was := int32(0)
	for _, sz := range [][2]float64{{1024, 640}, {1280, 800}, {1920, 1080}, {2560, 1440}} {
		hudK = hudScaleFor(sz[0], sz[1])
		got := lineSize(16)
		if got < 16 || got < was || sz[0] <= 1280 && got != 16 || sz[0] > 1280 && got == was {
			t.Errorf("%v: size %d after %d", sz, got, was)
		}
		if top, banners := infoLine(infoLines), new(App).alertsTop(); top > banners {
			t.Errorf("%v: the lines at the top left end at %.0f, the warnings begin at %.0f", sz, top, banners)
		}
		was = got
	}
	in := inputState{}
	if !in.hintsAtCursor(false) || in.hintsAtCursor(true) {
		t.Error("hints belong beside the cursor, but not over the map")
	}
	if in.placing = "plant"; in.hintsAtCursor(false) {
		t.Error("with a building in hand its own text is there")
	}
}
