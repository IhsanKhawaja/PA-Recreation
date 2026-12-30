package client

import (
	"math"
	"math/rand/v2"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestMarkOf(t *testing.T) {
	for _, c := range []struct {
		key                 int32
		control, shift, alt bool
		kind                markKind
		slot                int
	}{
		{rl.KeyOne, false, false, false, markSelect, 0},
		{rl.KeyZero, false, false, false, markSelect, 9},
		{rl.KeyFive, true, false, false, markSaveGroup, 4},
		{rl.KeyNine, false, true, false, markSaveSpot, 8},
		{rl.KeyNine, true, true, false, markAddGroup, 8},
		{rl.KeyNine, false, true, true, markGoSpot, 8},
		{rl.KeyZero, false, false, true, markGoSpot, 9},
		{rl.KeyA, true, false, false, markNone, 0},
		{rl.KeyKp1, false, false, false, markNone, 0},
	} {
		if kind, slot := markOf(c.key, c.control, c.shift, c.alt); kind != c.kind || slot != c.slot {
			t.Errorf("%+v: got %d in slot %d", c, kind, slot)
		}
	}
}

// markApp is a match on a planet and a moon, with a commander, two tanks and a
// factory.
func markApp() *App {
	a := &App{cam: NewOrbitCamera(500), focus: 1, settings: DefaultSettings()}
	a.catalog = map[protocol.DefID]protocol.DefInfo{
		commanderDef: {ID: commanderDef, Kind: protocol.DefUnit, Speed: 10},
		"tank":       {ID: "tank", Kind: protocol.DefUnit, Speed: 10},
		"factory":    {ID: "factory", Kind: protocol.DefStructure, Builds: []protocol.DefID{"tank"}},
	}
	a.curr = protocol.Snapshot{Viewer: 1,
		Bodies:  []protocol.BodyState{{ID: 1, Radius: 500}, {ID: 2, Radius: 150, Pos: mathx.V3(4000, 0, 0)}},
		Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}},
		Units: []protocol.UnitState{
			{ID: 1, Owner: 1, Def: commanderDef, Body: 1, Built: 1, Pos: mathx.V3(300, 400, 0)},
			{ID: 2, Owner: 1, Def: "tank", Body: 1, Built: 1, Pos: mathx.V3(500, 0, 0)},
			{ID: 3, Owner: 1, Def: "tank", Body: 1, Built: 1, Pos: mathx.V3(0, 0, 500)},
			{ID: 4, Owner: 1, Def: "factory", Body: 1, Built: 1, Pos: mathx.V3(0, 500, 0)},
		}}
	return a
}

func TestUnitGroups(t *testing.T) {
	a := markApp()
	if _, ok := a.mark(markSaveGroup, 0); ok {
		t.Error("nothing was selected, and it was saved")
	}
	a.input.sel = selection{2, 3}
	if note, ok := a.mark(markSaveGroup, 2); !ok || note != "Group 3 saved: 2 units" {
		t.Errorf("save: %q, %v", note, ok)
	}
	a.input.sel = append(a.input.sel[:0], 4)
	a.input.placing = "factory"
	a.input.setMode(modeAttack)
	if _, ok := a.mark(markSelect, 2); !ok || !equalSel(a.input.sel, selection{2, 3}) {
		t.Errorf("selected %v, want 2 and 3", a.input.sel)
	}
	if a.input.mode() != modeNone || a.input.placing != "" {
		t.Error("the group took over an order armed for others")
	}

	// Who dies is out of the group, and the group is not the selection itself.
	a.curr.Units = a.curr.Units[:2]
	a.input.sel = a.input.sel.prune(a.curr.Units, 1)
	if a.marks.groups[2].has(2) == false || len(a.marks.groups[2]) != 2 {
		t.Errorf("the group changed with the selection: %v", a.marks.groups[2])
	}
	if a.mark(markSelect, 2); !equalSel(a.input.sel, selection{2}) {
		t.Errorf("selected %v, want only 2", a.input.sel)
	}
	a.curr.Units = a.curr.Units[:1]
	for range 2 { // and it says so every time, not that there never was one
		if note, ok := a.mark(markSelect, 2); ok || note != "Nobody is left of group 3" {
			t.Errorf("a group of the dead: %q", note)
		}
	}
	if _, ok := a.mark(markSelect, 5); ok {
		t.Error("a group that was never saved")
	}
}

// Control and Shift add to a group, and neither counts anybody twice nor touches the views.
func TestAddToGroup(t *testing.T) {
	a := markApp()
	if _, ok := a.mark(markAddGroup, 3); ok {
		t.Error("nothing was selected, and it was added")
	}
	a.input.sel = selection{3}
	if note, ok := a.mark(markAddGroup, 3); !ok || note != "Group 4: 1 added, now 1 unit" {
		t.Errorf("to an empty one: %q, %v", note, ok)
	}
	a.input.sel = selection{2, 3}
	if note, ok := a.mark(markAddGroup, 3); !ok || note != "Group 4: 1 added, now 2 units" || !equalSel(a.marks.groups[3], selection{2, 3}) {
		t.Errorf("%q, %v: %v", note, ok, a.marks.groups[3])
	}
	if note, ok := a.mark(markAddGroup, 3); !ok || note != "Group 4 has them already" {
		t.Errorf("the same again: %q, %v", note, ok)
	}
	if a.marks.spots[3].saved {
		t.Error("it saved a view")
	}
}

// A group's number twice in a row goes to where most of it is.
func TestGroupTwice(t *testing.T) {
	var m bookmarks
	for _, c := range []struct {
		slot int
		at   float64
		want bool
	}{{0, 10, false}, {0, 10.3, true}, {0, 10.5, true}, {0, 11, false}, {1, 11.1, false}, {0, 11.2, false}} {
		if got := m.twice(c.slot, c.at); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}

	a := markApp()
	a.setFocus(2)
	a.cam.Dist = 200
	a.curr.Units = append(a.curr.Units, // two more beside 3, one far off, one in space
		protocol.UnitState{ID: 5, Owner: 1, Def: "tank", Body: 1, Built: 1, Pos: mathx.V3(10, 0, 500)},
		protocol.UnitState{ID: 6, Owner: 1, Def: "tank", Body: 1, Built: 1, Pos: mathx.V3(-10, 0, 500)},
		protocol.UnitState{ID: 7, Owner: 1, Def: "tank", Built: 1, Pos: mathx.V3(2000, 0, 0)})
	a.input.sel = selection{2, 3, 5, 6, 7}
	a.mark(markSaveGroup, 0)
	high := a.eyeHeight()
	if !a.goToGroup(0) || a.focus != 1 || rl.Vector3Distance(a.cam.Dir, rl.NewVector3(0, 0, 1)) > 1e-3 {
		t.Errorf("body %d, over %v", a.focus, a.cam.Dir)
	}
	if got := a.eyeHeight(); math.Abs(got-high) > 0.05 {
		t.Errorf("%.1f above the planet, before %.1f", got, high)
	}
	a.input.sel = selection{7}
	a.mark(markSaveGroup, 1)
	if a.goToGroup(1) {
		t.Error("went to a group that is between planets")
	}
}

// Whatever a jump goes to, a hill, the sea, another planet, the camera is as high
// above the ground there as before, and so it is after a hundred of them.
func TestJumpKeepsTheHeight(t *testing.T) {
	a := markApp()
	for i, r := range []float64{500, 150} {
		pm := ruggedPlanet(4, r, 0.05*r, 3)
		pm.body, pm.tiles, pm.terrain.Body = protocol.BodyID(i+1), &tileSurface{}, protocol.BodyID(i+1)
		pm.terrain.CamAirAltitude, pm.terrain.CamOrbitAltitude = 0.25*r, 0.55*r
		a.planets, a.terrain = append(a.planets, pm), append(a.terrain, pm.terrain)
	}
	rnd := rand.New(rand.NewPCG(5, 6))
	somewhere := func(body protocol.BodyID) mathx.Vec3 {
		return mathx.V3(rnd.NormFloat64(), rnd.NormFloat64(), rnd.NormFloat64()).Norm().Scale(a.bodyRadius(body))
	}
	for _, dist := range []float64{565, 600, 650, 750, 1000, 1600} {
		a.setFocus(1)
		a.cam.TiltFar = 900
		a.lookAt(somewhere(1))
		a.cam.Dist, a.kept = dist, keptHeight{}
		want, ground := a.eyeHeight(), 0.0
		for i := range 100 {
			body := protocol.BodyID(1)
			if i%5 == 4 && want < 500 { // a moon's view ends lower than that
				body = 2
			}
			a.jumpTo(body, somewhere(body))
			if got := a.eyeHeight(); math.Abs(got-want) > 0.05 && !(got > want && a.cam.Dist < a.cam.MinDist+0.01) { // as close as it goes, over a hill
				t.Fatalf("jump %d from %.0f to body %d: %.2f above the ground, want %.2f", i, dist, body, got, want)
			}
			g, _ := a.ground(a.focus, mvec(a.cam.Dir))
			ground = math.Max(ground, g-a.cam.Radius)
		}
		if ground < 10 {
			t.Fatalf("all flat: %.1f", ground)
		}
	}
	// Too high for the moon: as high as it goes, and home again at the old height.
	want := a.eyeHeight()
	if a.jumpTo(2, somewhere(2)); a.cam.Dist >= planetEnterZoom*a.cam.Radius {
		t.Error("that is the system view")
	}
	if a.jumpTo(1, somewhere(1)); math.Abs(a.eyeHeight()-want) > 0.05 {
		t.Errorf("back at %.1f, before %.1f", a.eyeHeight(), want)
	}
	// Zooming between two jumps counts.
	a.cam.zoomBy(3, a.cam.Radius)
	want = a.eyeHeight()
	if a.jumpTo(1, somewhere(1)); math.Abs(a.eyeHeight()-want) > 0.05 {
		t.Errorf("at %.1f after zooming to %.1f", a.eyeHeight(), want)
	}
}

func equalSel(a, b selection) bool {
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

func sameView(t *testing.T, what string, got, want camSpot) {
	t.Helper()
	if got.body != want.body || got.system != want.system || math.Abs(got.dist-want.dist) > 1e-3 ||
		rl.Vector3Distance(got.dir, want.dir) > 1e-3 || rl.Vector3Distance(got.up, want.up) > 1e-3 || rl.Vector3Distance(got.target, want.target) > 1e-1 {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

func TestCameraSpots(t *testing.T) {
	a := markApp()
	if _, ok := a.mark(markGoSpot, 0); ok {
		t.Error("went to a view that was never saved")
	}
	a.cam.SetYawPitch(1, 0.5)
	a.cam.Dist = 700
	home := a.spot()
	a.mark(markSaveSpot, 0)

	a.setFocus(2)
	a.cam.SetYawPitch(-2, -0.3)
	a.cam.Dist = 200
	moon := a.spot()
	a.mark(markSaveSpot, 9)

	a.setSystemView(true)
	a.sys.cam.Pan(300, 50)
	space := a.spot()
	a.mark(markSaveSpot, 4)

	for _, c := range []struct {
		slot int
		want camSpot
	}{{0, home}, {9, moon}, {4, space}, {9, moon}, {0, home}, {4, space}} {
		if _, ok := a.mark(markGoSpot, c.slot); !ok {
			t.Fatalf("slot %d is empty", c.slot)
		}
		sameView(t, "slot", a.spot(), c.want)
	}
}

// F1 is over the commander with north up, wherever the view was.
func TestResetView(t *testing.T) {
	for name, lose := range map[string]func(a *App){
		"past the pole": func(a *App) { a.cam.SetYawPitch(0.3, 2.6) },
		"on the moon":   func(a *App) { a.setFocus(2) },
		"in space":      func(a *App) { a.setSystemView(true) },
		"rolled":        func(a *App) { a.cam.Rotate(a.cam.Dir, 2) },
	} {
		a := markApp()
		a.input.sel = selection{2}
		lose(a)
		a.resetView()
		if a.sys.on || a.focus != 1 || math.Abs(a.cam.Dist-landingView*500) > 1e-6 {
			t.Errorf("%s: system %v, body %d, distance %.0f", name, a.sys.on, a.focus, a.cam.Dist)
		}
		if d := rl.Vector3Distance(a.cam.Dir, rl.NewVector3(0.6, 0.8, 0)); d > 1e-3 {
			t.Errorf("%s: over %v, not the commander", name, a.cam.Dir)
		}
		if a.cam.Up.Y < 0.59 || math.Abs(float64(a.cam.Right().Y)) > 1e-3 {
			t.Errorf("%s: up is %v", name, a.cam.Up)
		}
		if !a.input.sel.has(2) {
			t.Errorf("%s: the selection changed", name)
		}
	}
	a := markApp()
	if a.resetView(); !a.input.sel.has(1) {
		t.Errorf("with nothing selected F1 selected %v, not the commander", a.input.sel)
	}
	a.curr.Units = nil // no commander: upright at least
	a.cam.SetYawPitch(0.3, 2.6)
	if a.resetView(); a.cam.Up.Y < 0 {
		t.Errorf("still upside down: %v", a.cam.Up)
	}
}

// Upright only turns the view, also right over a pole.
func TestUpright(t *testing.T) {
	for _, dir := range []rl.Vector3{{X: 0.6, Y: 0.8}, {X: 0.1, Y: -0.7, Z: 0.7}, {Y: 1}, {Y: -1}} {
		c := NewOrbitCamera(100)
		c.Dir = dir
		c.Up = rl.NewVector3(0.3, 0.2, -0.8)
		c.orthonormalize()
		at := c.Dir
		c.Upright()
		orthonormal(t, c)
		if rl.Vector3Distance(c.Dir, at) > 1e-3 || c.Up.Y < -1e-6 || math.Abs(float64(c.Right().Y)) > 1e-3 {
			t.Errorf("from %v: over %v, up %v", at, c.Dir, c.Up)
		}
	}
}

// An order mode given with shift stays armed for as long as shift is down.
func TestQueuedModeEndsWithShift(t *testing.T) {
	var in inputState
	for _, m := range []orderMode{modeMove, modeAttack, modePatrol, modeReclaim, modeRepair, modeSpecial} {
		in.setMode(m)
		in.shiftUp()
		if in.mode() != m {
			t.Fatalf("mode %d: armed and not given yet, but gone", m)
		}
		in.orderGiven(true)
		in.orderGiven(true)
		if in.mode() != m {
			t.Fatalf("mode %d: gone with shift still down", m)
		}
		in.shiftUp()
		if in.mode() != modeNone {
			t.Fatalf("mode %d: still armed with shift up", m)
		}
		in.setMode(m)
		if in.orderGiven(false); in.mode() != modeNone {
			t.Fatalf("mode %d: still armed after an order without shift", m)
		}
		in.setMode(m) // the old order must not end the new one
		in.shiftUp()
		if in.mode() != m {
			t.Fatalf("mode %d: the next one ended with the last", m)
		}
	}
}

func TestRepeatCommand(t *testing.T) {
	a := markApp()
	a.curr.Units = append(a.curr.Units, protocol.UnitState{ID: 5, Owner: 1, Def: "factory", Body: 1, Built: 1, Repeat: true})
	if _, ok := repeatCommand(1, selection{1, 2}, a.curr.Units, a.catalog); ok {
		t.Error("units that build nothing can't repeat")
	}
	for _, c := range []struct {
		sel   selection
		count int
	}{{selection{4}, 1}, {selection{5}, 0}, {selection{2, 4, 5}, 1}} {
		cmd, ok := repeatCommand(1, c.sel, a.curr.Units, a.catalog)
		if !ok || cmd.Kind != protocol.CmdRepeat || cmd.Count != c.count || selection(cmd.Units).has(2) {
			t.Errorf("%v: %+v, want count %d", c.sel, cmd, c.count)
		}
		btns := buttonsFor(c.sel, a.curr.Units, a.catalog)
		if b := btns[len(btns)-1]; b.kind != actRepeat || b.on != (c.count == 0) {
			t.Errorf("%v: button %+v", c.sel, b)
		}
	}
}
