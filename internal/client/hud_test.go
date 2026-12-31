package client

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// testCatalog is a small slice of the real table's shape: a builder with a
// structure menu, and a factory with a unit menu whose letters overlap the
// global hotkeys on purpose ('s').
func testCatalog() map[protocol.DefID]protocol.DefInfo {
	defs := []protocol.DefInfo{
		{ID: "commander", Name: "Commander", Kind: protocol.DefUnit, Layer: protocol.LayerLand, Radius: 9,
			Builds: []protocol.DefID{"mex", "plant", "boats"}},
		{ID: "mex", Name: "Metal Extractor", Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 8, Hotkey: "m", NeedsMetalSpot: true},
		{ID: "plant", Name: "Energy Plant", Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 10, Hotkey: "e"},
		{ID: "boats", Name: "Naval Factory", Kind: protocol.DefStructure, Layer: protocol.LayerNaval, Radius: 14, Hotkey: "n",
			Builds: []protocol.DefID{"frigate"}},
		{ID: "bots", Name: "Bot Factory", Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 14, Hotkey: "o",
			Builds: []protocol.DefID{"fab", "raider"}},
		{ID: "fab", Name: "Bot Fabricator", Kind: protocol.DefUnit, Layer: protocol.LayerLand, Radius: 5, Hotkey: "c",
			Builds: []protocol.DefID{"mex", "plant"}},
		{ID: "raider", Name: "Raider", Kind: protocol.DefUnit, Layer: protocol.LayerLand, Radius: 4, Hotkey: "s"},
		{ID: "frigate", Name: "Frigate", Kind: protocol.DefUnit, Layer: protocol.LayerNaval, Radius: 6, Hotkey: "r"},
	}
	m := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs {
		m[d.ID] = d
	}
	return m
}

func TestIsFactory(t *testing.T) {
	cat := testCatalog()
	cases := []struct {
		u    protocol.UnitState
		want bool
	}{
		{protocol.UnitState{Def: "bots", Built: 1}, true},
		{protocol.UnitState{Def: "bots", Built: 0.5}, true},     // unfinished still takes a queue (G3)
		{protocol.UnitState{Def: "plant", Built: 1}, false},     // structure that builds nothing
		{protocol.UnitState{Def: "commander", Built: 1}, false}, // builder, not a structure
	}
	for _, c := range cases {
		if got := isFactory(c.u, cat); got != c.want {
			t.Errorf("isFactory(%s, built %.1f) = %v, want %v", c.u.Def, c.u.Built, got, c.want)
		}
	}
}

func TestResolveKey(t *testing.T) {
	cat := testCatalog()
	build := menuDefs(cat["commander"].Builds, cat)
	factory := menuDefs(cat["bots"].Builds, cat)
	cases := []struct {
		name                                 string
		placing, menu, hasFactories, hasUnit bool
		key                                  int32
		want                                 action
	}{
		{"S stops units", false, false, false, true, rl.KeyS, action{kind: actStop}},
		{"B is unbound (the menu opens with the selection)", false, false, false, true, rl.KeyB, action{}},
		{"A arms attack-move", false, false, false, true, rl.KeyA, action{kind: actAttackMove}},
		{"menu letter picks a structure", false, true, false, true, rl.KeyM, action{kind: actPickStructure, def: "mex"}},
		{"B is unbound with the menu shown", false, true, false, true, rl.KeyB, action{}},
		{"Esc is not a keymap key (resolveEsc decides)", false, true, false, true, rl.KeyEscape, action{}},
		{"S still stops with the menu open", false, true, false, true, rl.KeyS, action{kind: actStop}},
		{"Esc while placing is resolveEsc's too", true, true, false, true, rl.KeyEscape, action{}},
		{"a menu letter while placing switches structure", true, true, false, true, rl.KeyE, action{kind: actPickStructure, def: "plant"}},
		{"factory letter queues", false, false, true, true, rl.KeyC, action{kind: actQueueUnit, def: "fab"}},
		// Context precedence: the factory's 's' (raider) shadows the global stop,
		// the same way a future factory 'p' and units-selected 'p' (patrol) can coexist.
		{"factory context shadows units context", false, false, true, true, rl.KeyS, action{kind: actQueueUnit, def: "raider"}},
		{"nothing selected: no action", false, false, false, false, rl.KeyS, action{}},
		{"unbound letter", false, false, false, true, rl.KeyZ, action{}},
	}
	for _, c := range cases {
		stack := contextStack(c.placing, c.menu, c.hasFactories, c.hasUnit)
		if got := resolveKey(stack, c.key, DefaultActionMap(), build, factory); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
	// A rebind takes effect at once: Stop on H, and S no longer stops.
	keys := DefaultActionMap()
	_ = keys.Rebind(ActStop, rl.KeyH)
	units := contextStack(false, false, false, true)
	if got := resolveKey(units, rl.KeyH, keys, build, factory); got.kind != actStop {
		t.Errorf("rebound H = %+v, want stop", got)
	}
	if got := resolveKey(units, rl.KeyS, keys, build, factory); got.kind != actNone {
		t.Errorf("S after rebind = %+v, want nothing", got)
	}
}

func TestSelectionRoles(t *testing.T) {
	cat := testCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1, Built: 1},
		{ID: 2, Def: "bots", Owner: 1, Built: 1, Queue: []protocol.DefID{"fab", "raider", "raider"}},
		{ID: 3, Def: "bots", Owner: 1, Built: 0.5, Queue: []protocol.DefID{"raider"}}, // unfinished: a waiting factory (G3)
		{ID: 4, Def: "boats", Owner: 1, Built: 1},                                     // different factory type
		{ID: 5, Def: "raider", Owner: 1, Built: 1},                                    // builds nothing
		{ID: 6, Def: "bots", Owner: 1, Built: 1},
		{ID: 7, Def: "fab", Owner: 1, Built: 1},
	}
	r := selectionRoles(selection{1, 2, 3, 4, 5, 6, 7, 99}, units, cat)
	if !slices.Equal(r.builders, []protocol.EntityID{1, 7}) {
		t.Errorf("builders = %v, want [1 7]", r.builders)
	}
	if len(r.tabs) != 2 || r.tabs[0].def.ID != "commander" || r.tabs[1].def.ID != "fab" {
		t.Fatalf("tabs = %+v, want commander then fab", r.tabs)
	}
	if len(r.tabs[0].menu) != 3 || r.tabs[0].menu[0].ID != "mex" || len(r.tabs[1].menu) != 2 {
		t.Errorf("tab menus = %v / %v", r.tabs[0].menu, r.tabs[1].menu)
	}
	if !slices.Equal(r.factories, []protocol.EntityID{2, 3, 6}) || r.factory.ID != "bots" {
		t.Errorf("factories = %v (%s), want [2 3 6] (bots)", r.factories, r.factory.ID)
	}
	if queueCount(r.queue, "raider") != 3 || queueCount(r.queue, "fab") != 1 {
		t.Errorf("queue = %v", r.queue)
	}
	want := []factoryFront{{def: "fab"}, {def: "raider", waiting: true}, {}}
	if !slices.Equal(r.fronts, want) {
		t.Errorf("fronts = %+v, want %+v", r.fronts, want)
	}
}

// octaPlanet is a 6-cell "planet": +X is land with a metal spot, +Z is
// water, everything else is land. Radius 500, sea level 499.
func octaPlanet() placeEnv {
	cells := []mathx.Vec3{
		mathx.V3(1, 0, 0), mathx.V3(-1, 0, 0), mathx.V3(0, 1, 0),
		mathx.V3(0, -1, 0), mathx.V3(0, 0, 1), mathx.V3(0, 0, -1),
	}
	const px, nx, py, ny, pz, nz = 0, 1, 2, 3, 4, 5
	tris := []int32{
		px, py, pz, py, nx, pz, nx, ny, pz, ny, px, pz,
		py, px, nz, nx, py, nz, ny, nx, nz, px, ny, nz,
	}
	nb := [][]int32{
		{py, ny, pz, nz}, {py, ny, pz, nz}, {px, nx, pz, nz},
		{px, nx, pz, nz}, {px, nx, py, ny}, {px, nx, py, ny},
	}
	td := &protocol.TerrainData{
		Body: 1, Radius: 500, SeaLevel: 499, Cells: cells, Triangles: tris, Neighbors: nb,
		Heights:    []float64{500, 500, 500, 500, 490, 500},
		Water:      []bool{false, false, false, false, true, false},
		MetalSpots: []int32{px},
	}
	surf := make([]float64, len(cells))
	for i, h := range td.Heights {
		surf[i] = math.Max(h, td.SeaLevel)
	}
	return placeEnv{td: td, loc: geo.NewLocator(cells, nb, tris), surface: surf}
}

// toward returns the unit direction rotated from a toward b by angle radians.
func toward(a, b mathx.Vec3, angle float64) mathx.Vec3 {
	return a.Scale(math.Cos(angle)).Add(b.Scale(math.Sin(angle))).Norm()
}

func TestPlace(t *testing.T) {
	env := octaPlanet()
	cat := testCatalog()
	X, Y, Z := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1)

	// Extractor 10 units from the spot snaps onto it.
	p := env.place(cat["mex"], toward(X, Y, 10.0/500).Scale(500), 1, 1, nil, cat)
	if !p.OK || !p.Pos.ApproxEq(X.Scale(500), 1e-9) {
		t.Errorf("extractor near spot: %+v, want OK at the spot", p)
	}
	// Far from any spot: rejected.
	if p := env.place(cat["mex"], Y.Scale(500), 1, 1, nil, cat); p.OK || p.Reason != "must be on a metal spot" {
		t.Errorf("extractor off spot: %+v", p)
	}
	// Land structure on water.
	if p := env.place(cat["plant"], Z.Scale(499), 1, 1, nil, cat); p.OK || p.Reason != "must be on land" {
		t.Errorf("plant on water: %+v", p)
	}
	// Like the sim, only the cell under the center decides land vs water.
	edge := toward(Y, Z, math.Pi/4-5.0/500)
	if p := env.place(cat["plant"], edge.Scale(500), 1, 1, nil, cat); !p.OK {
		t.Errorf("plant centered on land at the coast: %+v", p)
	}
	// Naval factory: land rejected, water accepted.
	if p := env.place(cat["boats"], Y.Scale(500), 1, 1, nil, cat); p.OK || p.Reason != "must be on water" {
		t.Errorf("naval factory on land: %+v", p)
	}
	if p := env.place(cat["boats"], Z.Scale(499), 1, 1, nil, cat); !p.OK {
		t.Errorf("naval factory on water: %+v", p)
	}
	// Plain land placement is OK and on the surface.
	if p := env.place(cat["plant"], Y.Scale(800), 1, 1, nil, cat); !p.OK || math.Abs(p.Pos.Len()-500) > 1e-9 {
		t.Errorf("plant on land: %+v", p)
	}
	// Overlap with an existing structure, but not with mobile units or other bodies.
	near := toward(Y, X, 12.0/500).Scale(500)
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Body: 1, Pos: Y.Scale(500)},
		{ID: 2, Def: "plant", Body: 2, Pos: Y.Scale(500)},
	}
	if p := env.place(cat["plant"], Y.Scale(500), 1, 1, units, cat); !p.OK {
		t.Errorf("mobile units and other bodies must not block: %+v", p)
	}
	units = append(units, protocol.UnitState{ID: 3, Def: "plant", Body: 1, Pos: near})
	if p := env.place(cat["plant"], Y.Scale(500), 1, 1, units, cat); p.OK || p.Reason != "overlaps Energy Plant" {
		t.Errorf("overlapping plant: %+v", p)
	}
	// Our own unfinished plant of the same def: snap onto it and assist.
	units[2].Owner, units[2].Built = 1, 0.4
	if p := env.place(cat["plant"], Y.Scale(500), 1, 1, units, cat); !p.OK || !p.Assist || p.Pos != near {
		t.Errorf("assist own unfinished plant: %+v", p)
	}
	// Not when it's finished, another player's, or another def.
	units[2].Built = 1
	if p := env.place(cat["plant"], Y.Scale(500), 1, 1, units, cat); p.OK || p.Assist {
		t.Errorf("finished plant must block: %+v", p)
	}
	units[2].Built, units[2].Owner = 0.4, 2
	if p := env.place(cat["plant"], Y.Scale(500), 1, 1, units, cat); p.OK || p.Assist {
		t.Errorf("enemy unfinished plant must block: %+v", p)
	}
}

func TestEfficiency(t *testing.T) {
	cases := []struct {
		r    protocol.Resource
		want float64
	}{
		{protocol.Resource{}, 1},
		{protocol.Resource{Stored: 100, Income: 1, Demand: 50}, 1},            // storage covers this tick
		{protocol.Resource{Stored: 0, Income: 5, Demand: 10}, 0.5},            // income only
		{protocol.Resource{Stored: 0.25, Income: 5, Demand: 10}, 1},           // 0.25 + 0.25 covers 0.5
		{protocol.Resource{Stored: 0, Income: 0, Demand: 10, Capacity: 1}, 0}, // stalled
	}
	for _, c := range cases {
		if got := efficiency(c.r); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("efficiency(%+v) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestNetRate(t *testing.T) {
	// Net is exactly income − demand: no rounding, no efficiency scaling.
	cases := []struct {
		r    protocol.Resource
		want float64
	}{
		{protocol.Resource{Income: 2, Demand: 17}, -15},
		{protocol.Resource{Income: 50, Demand: 10}, 40},
		{protocol.Resource{Income: 0.75, Demand: 0.5}, 0.25},
		{protocol.Resource{Stored: 0, Income: 0, Demand: 10}, -10}, // stalled: demand still counts
		{protocol.Resource{}, 0},
	}
	for _, c := range cases {
		if got := netRate(c.r); got != c.want {
			t.Errorf("netRate(%+v) = %v, want %v", c.r, got, c.want)
		}
	}
}

func TestFormatRate(t *testing.T) {
	cases := []struct {
		v    float64
		want string
		sign int
	}{
		{-15, "-15.0/s", -1},
		{2, "+2.0/s", 1},
		{40.25, "+40.2/s", 1},
		{0, "0.0/s", 0},
		{-0.04, "0.0/s", 0}, // would print -0.0: shown as neutral zero
		{0.04, "0.0/s", 0},
		{-0.05, "-0.1/s", -1}, // %.1f rounds half away from zero
		{0.05, "+0.1/s", 1},
	}
	for _, c := range cases {
		if got := formatRate(c.v); got != c.want {
			t.Errorf("formatRate(%v) = %q, want %q", c.v, got, c.want)
		}
		if got := rateSign(c.v); got != c.sign {
			t.Errorf("rateSign(%v) = %d, want %d", c.v, got, c.sign)
		}
	}
}

func TestResourceTexts(t *testing.T) {
	r := protocol.Resource{Stored: 0, Capacity: 500, Income: 2, Demand: 17}
	if got := resourceLabel("METAL", r); got != "METAL 0/500" {
		t.Errorf("label = %q", got)
	}
	// 2 income vs 17 demand with nothing stored: 2/17 = 11.7% → floored to 11.
	warn, ok := lowResourceWarning("METAL", r)
	if !ok || warn != "LOW METAL: builds at 11%" {
		t.Errorf("warning = %q, %v", warn, ok)
	}
	if warn, _ := fullResourceWarning("METAL", protocol.Resource{Stored: 1500, Capacity: 1500, Income: 111, Demand: 54}); warn != "METAL FULL: 57/s wasted" {
		t.Errorf("full: %q", warn)
	}
	for _, r := range []protocol.Resource{{Stored: 1400, Capacity: 1500, Income: 111, Demand: 54}, {Stored: 1500, Capacity: 1500, Income: 50, Demand: 50}, {}} {
		if warn, ok := fullResourceWarning("METAL", r); ok {
			t.Errorf("%+v: %q", r, warn)
		}
	}
	for _, c := range []struct {
		factories, idle int
		want            string
	}{{0, 0, "build a factory"}, {2, 0, "build another factory"}, {2, 1, "use your idle factory"}, {4, 3, "use your idle factories"}} {
		if got := metalAdvice(c.factories, c.idle); got != c.want {
			t.Errorf("%d factories, %d idle: %q", c.factories, c.idle, got)
		}
	}
	if _, ok := lowResourceWarning("ENERGY", protocol.Resource{Stored: 100, Capacity: 500, Income: 5, Demand: 20}); ok {
		t.Error("no warning while storage covers demand")
	}
	want := []tipLine{
		{"Income", "+2.0/s", 1, false},
		{"Spending", "-17.0/s", -1, false},
		{"Net", "-15.0/s", -1, false},
		{"Build efficiency", "11%", 0, true},
	}
	if tip := resourceTooltip(r); !slices.Equal(tip, want) {
		t.Errorf("tooltip = %+v\nwant      %+v", tip, want)
	}
	idle := resourceTooltip(protocol.Resource{Stored: 500, Capacity: 500, Income: 5})
	wantIdle := []tipLine{
		{"Income", "+5.0/s", 1, false},
		{"Spending", "0.0/s", 0, false},
		{"Net", "+5.0/s", 1, false},
		{"Build efficiency", "100%", 0, false},
	}
	if !slices.Equal(idle, wantIdle) {
		t.Errorf("idle tooltip = %+v\nwant           %+v", idle, wantIdle)
	}
	// R4: energy that weapons take from storage has its own line.
	guns := resourceTooltip(protocol.Resource{Stored: 500, Capacity: 500, Income: 5, Weapons: 75})
	if guns[2] != (tipLine{label: "Weapons", value: "-75.0/s", sign: -1}) || guns[3].value != "-70.0/s" {
		t.Errorf("weapons tooltip = %+v", guns)
	}
}

func TestResourceBarHit(t *testing.T) {
	rects := resourceBarRects(1280)
	if len(rects) != 2 {
		t.Fatalf("got %d bars", len(rects))
	}
	m, e := rects[0], rects[1]
	if m.Max.X > 640 || e.Min.X < 640 || m.Max.X-m.Min.X != e.Max.X-e.Min.X || e.Max.Y != m.Max.Y {
		t.Errorf("bars not laid out around the center: %+v", rects)
	}
	cases := []struct {
		p    screenPt
		want int
	}{
		{screenPt{m.Min.X + 10, m.Min.Y + 5}, 0},
		{screenPt{e.Max.X - 1, e.Max.Y - 1}, 1},
		{screenPt{640, m.Min.Y + 5}, -1}, // the gap between the bars
		{screenPt{m.Min.X + 10, m.Max.Y + 10}, -1},
		{screenPt{m.Min.X - 1, m.Min.Y + 5}, -1},
	}
	for _, c := range cases {
		if got := hitRow(rects, c.p); got != c.want {
			t.Errorf("hit %+v = %d, want %d", c.p, got, c.want)
		}
	}
}

func TestHUDCommands(t *testing.T) {
	pos := mathx.V3(0, 500, 0)
	cmd, ok := buildCommand(1, []protocol.EntityID{4, 9}, "mex", 1, pos, true)
	if !ok || cmd.Kind != protocol.CmdBuild || cmd.Def != "mex" || cmd.Body != 1 || cmd.Pos != pos || !cmd.Append ||
		!slices.Equal(cmd.Units, []protocol.EntityID{4, 9}) || cmd.Player != 1 {
		t.Errorf("build = %+v", cmd)
	}
	if _, ok := buildCommand(1, nil, "mex", 1, pos, false); ok {
		t.Error("build without builders")
	}
	cmd, ok = queueCommand(1, []protocol.EntityID{2}, "fab", 5, false)
	if !ok || cmd.Kind != protocol.CmdQueueUnit || cmd.Count != 5 || cmd.Def != "fab" || !slices.Equal(cmd.Units, []protocol.EntityID{2}) {
		t.Errorf("queue = %+v", cmd)
	}
	cmd, _ = queueCommand(1, []protocol.EntityID{2}, "fab", 1, true)
	if cmd.Kind != protocol.CmdCancelQueue || cmd.Count != 1 || cmd.Append {
		t.Errorf("cancel = %+v", cmd)
	}
	if _, ok := queueCommand(1, nil, "fab", 1, false); ok {
		t.Error("queue without factories")
	}
	enemy := protocol.UnitState{ID: 40, Owner: 2}
	cmd, ok = attackCommand(1, selection{3}, enemy)
	if !ok || cmd.Kind != protocol.CmdAttack || cmd.Target != 40 || !slices.Equal(cmd.Units, []protocol.EntityID{3}) {
		t.Errorf("attack = %+v", cmd)
	}
	for _, tgt := range []protocol.UnitState{{ID: 41, Owner: 1}, {ID: 42, Owner: 0}} {
		if _, ok := attackCommand(1, selection{3}, tgt); ok {
			t.Errorf("attack on own/unowned unit %d should not be sent", tgt.ID)
		}
	}
}

func TestHitRow(t *testing.T) {
	rows := tileRects(8, 12, 700) // five and three
	mid := func(r screenRect) screenPt { return screenPt{(r.Min.X + r.Max.X) / 2, (r.Min.Y + r.Max.Y) / 2} }
	if hitRow(rows, mid(rows[6])) != 6 || hitRow(rows, screenPt{500, mid(rows[6]).Y}) != -1 {
		t.Error("hitRow")
	}
}

// A metal spot where an enemy extractor was last seen counts as taken, and the
// ghost at the cursor says by whom.
func TestPlaceOnRememberedSpot(t *testing.T) {
	env, cat, X := octaPlanet(), testCatalog(), mathx.V3(1, 0, 0)
	env.ghosts = []protocol.GhostState{{ID: 9, Def: "mex", Owner: 2, Body: 1, Pos: X.Scale(500), Built: 1}}
	if p := env.place(cat["mex"], X.Scale(500), 1, 1, nil, cat); p.OK || p.Reason != "the enemy has this metal spot" {
		t.Errorf("got %+v", p)
	}
	env.ghosts[0].Body = 2
	if p := env.place(cat["mex"], X.Scale(500), 1, 1, nil, cat); !p.OK {
		t.Errorf("one on another planet is in the way: %+v", p)
	}
}
