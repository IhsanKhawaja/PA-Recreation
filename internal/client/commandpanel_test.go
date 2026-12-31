package client

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The corner's parts are on the screen, beside each other and inside their plate, and
// all the orders that a selection can have fit on the strip.
func TestCornerLayout(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	for _, sz := range [][2]float64{{1024, 640}, {1280, 720}, {1280, 800}, {1512, 982}, {1920, 1080}, {2560, 1440}, {3840, 2160}} {
		hudK = hudScaleFor(sz[0], sz[1])
		m, plate := mapRect(sz[0], sz[1]), cornerPlate(sz[0], sz[1])
		btn := mapButtons(m)
		parts := append(append(orderRects(orderCols*orderRows, m), m), btn[:]...)
		if c := compassAt(m); c.Min.X < m.Min.X || c.Min.Y < m.Min.Y || c.Max.X > m.Min.X+0.2*(m.Max.X-m.Min.X) || c.Max.X-c.Min.X < 19 {
			t.Errorf("%v: the compass %+v on the map %+v", sz, c, m)
		}
		for i, r := range parts {
			if r.Min.X < plate.Min.X || r.Max.X > math.Min(plate.Max.X, sz[0]) || r.Min.Y < plate.Min.Y || r.Max.Y > math.Min(plate.Max.Y, sz[1]) {
				t.Errorf("%v: part %d at %+v is not on the plate %+v and the screen", sz, i, r, plate)
			}
			for j := range i {
				if rectsOverlap(r, parts[j]) {
					t.Errorf("%v: parts %d and %d overlap", sz, j, i)
				}
			}
		}
		if share := (sz[0] - plate.Min.X) * (sz[1] - plate.Min.Y) / (sz[0] * sz[1]); share > 0.065 {
			t.Errorf("%v: the corner covers %.1f%% of the window", sz, 100*share)
		}
	}
	cat := map[protocol.DefID]protocol.DefInfo{}
	var units []protocol.UnitState
	var all selection
	for i, d := range defs.Catalog() { // one of everything there is
		cat[d.ID] = d
		units = append(units, protocol.UnitState{ID: protocol.EntityID(i + 1), Def: d.ID, Owner: 1, Body: 1, Built: 1, Ammo: 1})
		all = append(all, protocol.EntityID(i+1))
	}
	bs := buttonsFor(all, units, cat)
	if len(bs) > orderCols*orderRows {
		t.Errorf("%d orders, and room for %d", len(bs), orderCols*orderRows)
	}
	for _, b := range bs {
		if orderTip(b) == "" {
			t.Errorf("%s says nothing about itself", b.label)
		}
	}
}

// The order buttons' pictures are drawn again only when one of them looks different:
// not in every frame, and not for a mouse that moves over them.
func TestOrderPicturesKept(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	hudK = hudScaleFor(1280, 800)
	m := mapRect(1280, 800)
	slots, buttons := orderRects(orderCols*orderRows, m), slices.Clone(commandButtons)
	away, on := screenPt{10, 10}, screenPt{slots[1].Min.X + 5, slots[1].Min.Y + 5}
	was := orderPictures(nil, buttons, slots, modeNone, away)
	if len(was) != len(buttons) {
		t.Fatalf("%d pictures for %d buttons", len(was), len(buttons))
	}
	if !slices.Equal(was, orderPictures(nil, buttons, slots, modeNone, on)) {
		t.Error("the mouse on a button changes its picture")
	}
	if moved := orderRects(orderCols*orderRows, mapRect(1400, 800)); !slices.Equal(was, orderPictures(nil, buttons, moved, modeNone, away)) {
		t.Error("the same pictures elsewhere on the screen are others")
	}
	if slices.Equal(was, orderPictures(nil, buttons, slots, modeAttack, away)) {
		t.Error("an armed order's picture isn't lit")
	}
	buttons[len(buttons)-1].on = true
	if slices.Equal(was, orderPictures(nil, buttons, slots, modeNone, away)) {
		t.Error("the picture of a switch that is on isn't lit")
	}
	if slices.Equal(was, orderPictures(nil, buttons[:3], slots, modeNone, away)) {
		t.Error("fewer orders have the same pictures")
	}
}

// The tooltips show each button's current binding.
func TestCommandButtonHotkeys(t *testing.T) {
	keys := DefaultActionMap()
	want := []string{"Q", "A", "P", "C", ",", "D", "S", "H"}
	for i, b := range commandButtons {
		if got := buttonHotkey(b, keys); got != want[i] {
			t.Errorf("%s shows %q, want %q", b.label, got, want[i])
		}
	}
	_ = keys.Rebind(ActPatrol, rl.KeyF5)
	if got := buttonHotkey(commandButtons[2], keys); got != "F5" {
		t.Errorf("rebound patrol shows %q", got)
	}
}

// P patrols and Q moves with a commander selected (its build menu is open,
// and build letters come first), and Energy Storage moved off P to Y.
func TestPatrolHotkeyFreeInRealMenus(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	build := builderMenu(cat[defs.Commander], cat)
	for _, fac := range []protocol.DefID{defs.BotFactory, defs.VehicleFactory, defs.AirFactory, defs.NavalFactory, defs.OrbitalLauncher} {
		factory := menuDefs(cat[fac].Builds, cat)
		stack := contextStack(false, true, true, true)
		if got := resolveKey(stack, rl.KeyP, DefaultActionMap(), build, factory); got.kind != actPatrol {
			t.Errorf("%s + commander: P = %+v, want patrol", fac, got)
		}
		stack = contextStack(false, false, true, true)
		if got := resolveKey(stack, rl.KeyQ, DefaultActionMap(), build, factory); got.kind != actMove {
			t.Errorf("%s: Q = %+v, want move", fac, got)
		}
	}
	stack := contextStack(false, true, false, true)
	if got := resolveKey(stack, rl.KeyD, DefaultActionMap(), build, nil); got.kind != actSpecial {
		t.Errorf("D = %+v, want the Uber Cannon", got)
	}
	// The commander's teleporter is click only; a fabricator's keeps the letter.
	key := func(menu []protocol.DefInfo) string {
		i := slices.IndexFunc(menu, func(d protocol.DefInfo) bool { return d.ID == defs.Teleporter })
		if i < 0 {
			return "none"
		}
		return menu[i].Hotkey
	}
	if c, f := key(build), key(builderMenu(cat[defs.BotFabricator], cat)); c != "" || f != "d" || cat[defs.Teleporter].Hotkey != "d" {
		t.Errorf("teleporter key: %q for the commander, %q for a fabricator", c, f)
	}
	if s := conflictText(DefaultActionMap(), ActSpecial, defs.Catalog()); s != "" {
		t.Errorf("the Uber Cannon's key %s", s)
	}
	if got := resolveKey(stack, rl.KeyY, DefaultActionMap(), build, nil); got.def != defs.EnergyStorage {
		t.Errorf("Y = %+v, want energy storage", got)
	}
}

func TestPatrolRadius(t *testing.T) {
	const r = 500.0
	c := mathx.V3(0, r, 0)
	q := mathx.V3(r*math.Sin(0.1), r*math.Cos(0.1), 0).Scale(1.02) // terrain height does not matter
	if got := patrolRadius(c, q, r); math.Abs(got-50) > 1e-6 {
		t.Errorf("radius %v, want 50", got)
	}
	if patrolRadius(mathx.Vec3{}, q, r) != 0 {
		t.Error("no center: radius should be 0")
	}
	if got := patrolDragRadius(80, 2); got != patrolClickRadius {
		t.Errorf("a click gives %v, want the click radius", got)
	}
	if got := patrolDragRadius(3, 50); got != patrolMinRadius {
		t.Errorf("a tiny drag gives %v, want the minimum", got)
	}
	if got := patrolDragRadius(80, 50); got != 80 {
		t.Errorf("a drag gives %v, want 80", got)
	}
}

func TestPatrolCommand(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1},
		{ID: 3, Def: "raider", Owner: 1, Built: 1},
		{ID: 4, Def: "bots", Owner: 1, Built: 1},
		{ID: 6, Def: "plant", Owner: 1, Built: 1},
	}
	pos := mathx.V3(0, 0, 100)
	cmd, ok := patrolCommand(1, selection{1, 3, 4, 6}, units, cat, 1, pos, 60, true)
	if !ok || cmd.Kind != protocol.CmdPatrol || cmd.Radius != 60 || cmd.Pos != pos || cmd.Body != 1 || !cmd.Append {
		t.Fatalf("got %+v %v", cmd, ok)
	}
	if want := []protocol.EntityID{1, 3, 4}; !slicesEqual(cmd.Units, want) {
		t.Errorf("units %v, want %v (mobile units and the factory, not the plant)", cmd.Units, want)
	}
	if _, ok := patrolCommand(1, selection{6}, units, cat, 1, pos, 60, false); ok {
		t.Error("a plant alone can't patrol")
	}
	if _, ok := patrolCommand(1, selection{3}, units, cat, 1, pos, 0, false); ok {
		t.Error("zero radius")
	}
	if b := buttonsFor(selection{4}, units, cat); len(b) != 5 || b[0].label != "Rally point" || b[1].label != rallyAttackLabel || b[2].mode != modePatrol || b[3].kind != actFire || b[4].kind != actRepeat {
		t.Errorf("a factory sends its units to a point, to attack or on patrol, tells them when to fire and repeats, got %v", b)
	}
	if b := buttonsFor(selection{6}, units, cat); len(b) != 0 {
		t.Errorf("a plant takes no orders, got %v", b)
	}
	// What is armed goes off with the units it was for.
	a := &App{curr: protocol.Snapshot{Units: units}, catalog: cat}
	for _, c := range []struct {
		sel selection
		m   orderMode
		on  bool
	}{{selection{3, 4}, modeAttack, true}, {selection{4}, modeAttack, true}, {selection{4}, modeMove, true}, {selection{6}, modeAttack, false}, {nil, modeMove, false}} {
		if a.input.sel = c.sel; (a.armed(c.m) == c.m) != c.on {
			t.Errorf("mode %d with %v selected: want armed %v", c.m, c.sel, c.on)
		}
	}
}

func slicesEqual(a, b []protocol.EntityID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestOrderModes(t *testing.T) {
	var in inputState
	in.setMode(modePatrol)
	in.patrol.on = true
	if in.mode() != modePatrol || in.attackMode || in.moveMode {
		t.Fatal("patrol mode")
	}
	in.setMode(modeAttack)
	if in.mode() != modeAttack || in.patrol.on {
		t.Fatal("switching mode should drop the drag")
	}
	in.setMode(modeNone)
	if in.mode() != modeNone {
		t.Fatal("cancel")
	}
	for _, m := range []orderMode{modeMove, modeAttack, modePatrol, modeSpecial} {
		if modeHint(m) == "" {
			t.Errorf("mode %d has no hint", m)
		}
	}
}

// A patrol order draws its circle; the line to the center only from outside.
func TestOrderChainPatrol(t *testing.T) {
	const r = 500.0
	center := mathx.V3(0, r, 0)
	q := []protocol.OrderState{{Kind: protocol.OrderPatrol, Body: 1, Pos: center, Radius: 60}}
	inside := mathx.V3(r*math.Sin(0.05), r*math.Cos(0.05), 0) // 25 from the center
	legs := orderChain(nil, inside, inside, 1, q, nil)
	if len(legs) != 1 || legs[0].radius != 60 || legs[0].line || legs[0].color != orderPatrolColor {
		t.Fatalf("inside: %+v", legs)
	}
	outside := mathx.V3(r*math.Sin(0.3), r*math.Cos(0.3), 0) // 150 away
	legs = orderChain(nil, outside, outside, 1, q, nil)
	if len(legs) != 1 || !legs[0].line {
		t.Fatalf("outside: %+v", legs)
	}
}

// The Uber Cannon order goes to selected commanders only, at an enemy or at
// the ground (R3).
func TestSpecialCommand(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	units := []protocol.UnitState{
		{ID: 1, Def: defs.Commander, Owner: 1, Body: 1, Built: 1},
		{ID: 2, Def: defs.VehicleTank, Owner: 1, Body: 1, Built: 1},
		{ID: 3, Def: defs.BotRaider, Owner: 2, Body: 1, Built: 1},
	}
	spot := mathx.V3(0, 500, 0)
	if _, ok := specialCommand(1, selection{2}, units, cat, nil, 1, spot, false); ok {
		t.Error("a tank has no special weapon")
	}
	c, ok := specialCommand(1, selection{1, 2}, units, cat, &units[2], 1, spot, false)
	if !ok || c.Kind != protocol.CmdSpecial || len(c.Units) != 1 || c.Units[0] != 1 || c.Target != 3 {
		t.Errorf("at an enemy: %+v, %v", c, ok)
	}
	c, ok = specialCommand(1, selection{1}, units, cat, &units[1], 1, spot, false) // own unit: the ground there
	if !ok || c.Target != 0 || c.Body != 1 || c.Pos != spot {
		t.Errorf("at the ground: %+v, %v", c, ok)
	}
	if _, ok := specialCommand(1, selection{1}, units, cat, nil, 0, spot, false); ok {
		t.Error("a click off the planet fires nothing")
	}
}

// Reclaim (R6): the button is there for builders, the circle and a right click
// on a wreck reach the builders only, and the rest of the selection moves.
func TestReclaimCommands(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	units := []protocol.UnitState{
		{ID: 1, Def: defs.Commander, Owner: 1, Body: 1, Built: 1},
		{ID: 2, Def: defs.VehicleTank, Owner: 1, Body: 1, Built: 1},
		{ID: 3, Def: defs.BotFabricator, Owner: 1, Body: 1, Built: 1},
		{ID: 4, Def: defs.BotFactory, Owner: 1, Body: 1, Built: 1},
	}
	labels := func(sel selection) (s string) {
		for _, b := range buttonsFor(sel, units, cat) {
			s += b.label + " "
		}
		return s
	}
	for _, c := range []struct {
		sel  selection
		want string
	}{{selection{1}, "Move Attack Patrol Reclaim Repair Uber Cannon Stop Hold position Fire at will Power: on "}, {selection{2, 4}, "Move Attack Patrol Stop Hold position Fire at will Power: on Repeat: off "}, {selection{2, 3}, "Move Attack Patrol Reclaim Repair Stop Hold position Fire at will Power: on "}} {
		if got := labels(c.sel); got != c.want {
			t.Errorf("buttons for %v: %q, want %q", c.sel, got, c.want)
		}
	}
	spot := mathx.V3(0, 500, 0)
	c, ok := reclaimCommand(1, selection{2, 3, 4}, units, cat, 1, spot, 40, true)
	if !ok || c.Kind != protocol.CmdReclaim || len(c.Units) != 1 || c.Units[0] != 3 || c.Radius != 40 || !c.Append {
		t.Errorf("circle: %+v, %v", c, ok)
	}
	if _, ok := reclaimCommand(1, selection{2}, units, cat, 1, spot, 40, false); ok {
		t.Error("a tank can't reclaim")
	}
	if c, ok := repairCommand(1, selection{2, 3}, units, cat, 1, spot, 40, false); !ok || c.Kind != protocol.CmdRepair || len(c.Units) != 1 || c.Units[0] != 3 || c.Radius != 40 {
		t.Errorf("repair: %+v, %v", c, ok)
	}
	hurt := protocol.UnitState{ID: 9, Def: defs.BotFactory, Owner: 1, Body: 1, Built: 1, Health: 10, MaxHealth: 6000}
	if kind, cmds := rightClickCommands(1, selection{3}, units, cat, rightClickTarget{unit: &hurt, ground: true, body: 1, pos: spot}, false, false); kind != rcRepair || len(cmds) != 2 ||
		cmds[0].Kind != protocol.CmdRepair || cmds[0].Target != 9 || cmds[1].Kind != protocol.CmdAssist || !cmds[1].Append {
		t.Errorf("right click on a damaged factory: %v %+v", kind, cmds)
	}
	tgt := rightClickTarget{wreck: 99, ground: true, body: 1, pos: spot}
	kind, cmds := rightClickCommands(1, selection{2, 3}, units, cat, tgt, false, false)
	if kind != rcReclaim || len(cmds) != 2 || cmds[0].Target != 99 || cmds[0].Units[0] != 3 || cmds[1].Kind != protocol.CmdMove || cmds[1].Units[0] != 2 {
		t.Errorf("right click: %v %+v", kind, cmds)
	}
	if kind, _ := rightClickCommands(1, selection{2}, units, cat, tgt, false, false); kind != rcMove {
		t.Errorf("right click with a tank: %v, want a move", kind)
	}
}
