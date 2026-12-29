package client

import (
	"math"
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
	if note, ok := a.mark(markSelect, 2); ok {
		t.Errorf("a group of the dead: %q", note)
	}
	if _, ok := a.mark(markSelect, 5); ok {
		t.Error("a group that was never saved")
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
		"free camera":   func(a *App) { a.settings.General.NorthUp = false; a.cam.SetYawPitch(0.3, 2.6) },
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
		if a.cam.Up.Y < 0.59 || math.Abs(a.cam.roll()) > 1e-3 {
			t.Errorf("%s: up is %v", name, a.cam.Up)
		}
		if !a.input.sel.has(2) {
			t.Errorf("%s: the selection changed", name)
		}
	}
	a := markApp()
	a.curr.Units = nil // no commander: upright at least
	a.cam.SetYawPitch(0.3, 2.6)
	if a.resetView(); a.cam.Up.Y < 0 {
		t.Errorf("still upside down: %v", a.cam.Up)
	}
}

// With north up the camera stops at the poles, keeps its latitude going
// sideways, and rights itself.
func TestNorthStaysUp(t *testing.T) {
	c := NewOrbitCamera(100)
	c.SetYawPitch(0.7, 1.2)
	for range 500 {
		c.Turn(0, 0.02)
		if _, lon := c.latLon(); math.Abs(lon-0.7) > 0.01 { // not over it and down the other side
			t.Fatalf("turned to longitude %.3f on the way", lon)
		}
	}
	if lat := math.Asin(float64(c.Dir.Y)); lat < 1.5 || c.Up.Y < 0 || math.Abs(c.roll()) > 0.01 {
		t.Fatalf("at the pole: latitude %.3f, up %v, roll %.3f", lat, c.Up, c.roll())
	}
	orthonormal(t, c)
	for range 500 {
		c.Turn(0.03, -0.0)
	}
	if lat := math.Asin(float64(c.Dir.Y)); lat < 1.5 {
		t.Fatalf("slid off the pole: %.3f", lat)
	}

	// The same way round as the free camera.
	for _, m := range [][2]float64{{0.01, 0}, {-0.01, 0}, {0, 0.01}, {0, -0.01}} {
		free, north := NewOrbitCamera(100), NewOrbitCamera(100)
		free.SetYawPitch(0, 0)
		north.SetYawPitch(0, 0)
		free.Orbit(m[0], m[1])
		north.Turn(m[0], m[1])
		if rl.Vector3Distance(free.Dir, north.Dir) > 1e-4 {
			t.Errorf("%v: free camera to %v, with north up to %v", m, free.Dir, north.Dir)
		}
	}

	c.SetYawPitch(0.4, 0.9)
	at := c.Dir
	for range 1000 {
		c.Turn(0.013, 0)
	}
	if math.Abs(float64(c.Dir.Y-at.Y)) > 1e-3 {
		t.Errorf("sideways changed the latitude: %v to %v", at, c.Dir)
	}

	c.Rotate(c.Dir, math.Pi*0.99)
	for range 60 { // a second
		c.Level(1.0 / 60)
	}
	if c.Up.Y < 0 || math.Abs(c.roll()) > 0.01 {
		t.Errorf("not righted after a second: up %v, roll %.3f", c.Up, c.roll())
	}
	c.Dir, c.Up = rl.NewVector3(0, 1, 0), rl.NewVector3(1, 0, 0) // exactly over the pole
	c.Level(math.Inf(1))
	orthonormal(t, c)
}

// An order mode given with shift stays armed for as long as shift is down.
func TestQueuedModeEndsWithShift(t *testing.T) {
	var in inputState
	for _, m := range []orderMode{modeMove, modeAttack, modePatrol, modeReclaim, modeSpecial} {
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
