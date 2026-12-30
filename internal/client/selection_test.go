package client

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Fake orthographic camera on +Z looking at the origin; the screen is 800x600
// with the planet's center at (400, 300) and 1 world unit = 1 pixel.
var testCam = camView{Pos: mathx.V3(0, 0, 1000), Forward: mathx.V3(0, 0, -1), Up: mathx.V3(0, 1, 0)}

func testProject(p mathx.Vec3) screenPt { return screenPt{400 + p.X, 300 - p.Y} }

// origin is the test planet: radius 100 at the origin (body 0 occludes nothing).
func origin(id protocol.BodyID) (mathx.Vec3, float64) {
	if id == 0 {
		return mathx.Vec3{}, 0
	}
	return mathx.Vec3{}, 100
}

// unitAt places a unit of radius 5 on a planet of radius 100 at the given direction.
func unitAt(id protocol.EntityID, owner protocol.PlayerID, dir mathx.Vec3) unitView {
	return unitView{
		state:  protocol.UnitState{ID: id, Owner: owner, Body: 1},
		center: dir.Norm().Scale(105),
		radius: 5,
	}
}

func testUnits() []projectedUnit {
	views := []unitView{
		unitAt(1, 1, mathx.V3(0, 0, 1)),      // front center -> (400, 300)
		unitAt(2, 1, mathx.V3(0.3, 0, 1)),    // front, right of center
		unitAt(3, 2, mathx.V3(-0.3, 0, 1)),   // enemy, front, left of center
		unitAt(4, 1, mathx.V3(0, 0, -1)),     // far side, projects onto (400, 300) too
		unitAt(5, 1, mathx.V3(0.3, 0, -1)),   // far side
		unitAt(6, 1, mathx.V3(0, 0.95, 0.3)), // front, near the top
	}
	return projectUnits(views, testCam, testProject, origin, nil)
}

func TestProjectUnitsCullsFarSide(t *testing.T) {
	pu := testUnits()
	for _, u := range pu {
		wantVisible := u.ID != 4 && u.ID != 5
		if u.Visible != wantVisible {
			t.Errorf("unit %d visible=%v, want %v", u.ID, u.Visible, wantVisible)
		}
	}
	if r := pu[0].Radius; math.Abs(r-5) > 1e-9 {
		t.Errorf("projected radius = %v, want 5", r)
	}
}

// T13: orbital units just past the limb are drawn against space and must be
// selectable; the old tangent-plane test hid them. Ground units past the limb
// and far-side units of any height stay hidden.
func TestProjectUnitsLimb(t *testing.T) {
	at := func(id protocol.EntityID, dir mathx.Vec3, r float64) unitView {
		v := unitAt(id, 1, dir)
		v.center = dir.Norm().Scale(r)
		return v
	}
	views := []unitView{
		at(1, mathx.V3(1, 0, -0.15), 130), // orbit, just past the limb: visible against space
		at(2, mathx.V3(1, 0, -0.15), 101), // ground, same direction: behind the planet
		at(3, mathx.V3(0.2, 0, -1), 130),  // orbit, far side: behind the planet
		at(4, mathx.V3(1, 0, 0.05), 101),  // ground, just in front of the limb
		at(5, mathx.V3(0, 0, 1), 95),      // in a valley below the body radius, facing the camera
		at(6, mathx.V3(0, 0, -1), 95),     // in a valley on the far side
	}
	views[5].state.Body = 0 // in transit at the far-side point: no body hides it
	want := map[protocol.EntityID]bool{1: true, 2: false, 3: false, 4: true, 5: true, 6: true}
	// The old test (normal facing the camera) would have hidden unit 1: prove the case is past the tangent plane.
	if n := views[0].center.Norm(); n.Dot(testCam.Pos.Sub(views[0].center)) > 0 {
		t.Fatal("unit 1 should be past its tangent plane")
	}
	for _, u := range projectUnits(views, testCam, testProject, origin, nil) {
		if u.Visible != want[u.ID] {
			t.Errorf("unit %d visible=%v, want %v", u.ID, u.Visible, want[u.ID])
		}
	}
}

func TestPickAt(t *testing.T) {
	pu := testUnits()
	cases := []struct {
		name string
		at   screenPt
		want protocol.EntityID
	}{
		{"center hits the front unit, not the far-side one", screenPt{400, 300}, 1},
		{"within radius", screenPt{403, 302}, 1},
		{"empty ground", screenPt{400, 250}, 0},
		{"enemy is not selectable", testProject(mathx.V3(-0.3, 0, 1).Norm().Scale(105)), 0},
	}
	for _, c := range cases {
		if got := pickAt(pu, c.at, localPlayer); got != c.want {
			t.Errorf("%s: pickAt(%v) = %d, want %d", c.name, c.at, got, c.want)
		}
	}
}

func TestBoxSelect(t *testing.T) {
	pu := testUnits()
	// A box around the whole planet: own, visible units only, sorted.
	got := boxSelect(pu, rectFrom(screenPt{750, 550}, screenPt{50, 50}), localPlayer)
	if want := []protocol.EntityID{1, 2, 6}; !slices.Equal(got, want) {
		t.Errorf("whole-planet box = %v, want %v", got, want)
	}
	// A box on the right half only.
	got = boxSelect(pu, rectFrom(screenPt{410, 250}, screenPt{600, 350}), localPlayer)
	if want := []protocol.EntityID{2}; !slices.Equal(got, want) {
		t.Errorf("right-half box = %v, want %v", got, want)
	}
}

// mixedBase lays out own mobile units and structures across the front of the
// test planet, plus an enemy structure that must never count.
func mixedBase(tanks, structures int) []projectedUnit {
	var views []unitView
	id := protocol.EntityID(1)
	for i := range tanks {
		views = append(views, unitAt(id, localPlayer, mathx.V3(0.1*float64(i), 0.1, 1)))
		id++
	}
	for i := range structures {
		v := unitAt(id, localPlayer, mathx.V3(0.1*float64(i), -0.1, 1))
		v.info.Kind = protocol.DefStructure
		views = append(views, v)
		id++
	}
	enemy := unitAt(id, 2, mathx.V3(-0.1, 0, 1))
	enemy.info.Kind = protocol.DefStructure
	views = append(views, enemy)
	return projectUnits(views, testCam, testProject, origin, nil)
}

// U7: a box never picks structures, whatever the counts.
func TestBoxSelectExcludesStructures(t *testing.T) {
	whole := rectFrom(screenPt{50, 50}, screenPt{750, 550})
	cases := []struct {
		name              string
		tanks, structures int
		want              []protocol.EntityID
	}{
		{"3 tanks + 2 structures", 3, 2, []protocol.EntityID{1, 2, 3}},
		{"1 tank + 4 structures", 1, 4, []protocol.EntityID{1}},
		{"structures only", 0, 3, nil},
	}
	for _, c := range cases {
		got := boxSelect(mixedBase(c.tanks, c.structures), whole, localPlayer)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// A box over only structures leaves the selection as it was; an empty box
// still clears it.
func TestStructuresOnlyBoxKeepsSelection(t *testing.T) {
	pu := mixedBase(0, 3)
	a, b := screenPt{50, 50}, screenPt{750, 550}
	sel := leftRelease(selection{99}, pu, a, b, false, localPlayer)
	if want := (selection{99}); !slices.Equal(sel, want) {
		t.Errorf("structures-only box = %v, want %v", sel, want)
	}
	sel = leftRelease(selection{99}, pu, screenPt{5, 5}, screenPt{20, 20}, false, localPlayer)
	if len(sel) != 0 {
		t.Errorf("empty box = %v, want cleared", sel)
	}
}

// U7: the live preview and the release use the same function, and the preview
// never mutates the real selection.
func TestDragPreviewEqualsRelease(t *testing.T) {
	pu := mixedBase(3, 2)
	a, b := screenPt{50, 50}, screenPt{750, 550}
	for _, shift := range []bool{false, true} {
		real := selection{4, 77}
		orig := slices.Clone(real)
		prev := dragResult(real, pu, a, b, shift, localPlayer)
		if !slices.Equal(real, orig) {
			t.Fatalf("preview mutated the selection: %v", real)
		}
		rel := leftRelease(real, pu, a, b, shift, localPlayer)
		if !slices.Equal(prev, rel) {
			t.Errorf("shift=%v: preview %v != release %v", shift, prev, rel)
		}
	}
	if got := dragResult(selection{4}, pu, a, b, true, localPlayer); !slices.Equal(got, selection{1, 2, 3, 4}) {
		t.Errorf("shift preview = %v, want current + box units", got)
	}
}

// Shift+drag filters only the new box, then merges: a structure already
// selected stays selected when a box of units is added.
func TestShiftBoxKeepsExistingSelection(t *testing.T) {
	pu := mixedBase(3, 2) // tanks 1-3, structures 4-5
	sel := selection{4}
	sel = leftRelease(sel, pu, screenPt{50, 50}, screenPt{750, 550}, true, localPlayer)
	if want := (selection{1, 2, 3, 4}); !slices.Equal(sel, want) {
		t.Errorf("shift-box = %v, want %v", sel, want)
	}
	// Clicking a single structure still selects it.
	sel = leftRelease(sel, pu, pu[4].Screen, pu[4].Screen, false, localPlayer)
	if want := (selection{5}); !slices.Equal(sel, want) {
		t.Errorf("click structure = %v, want %v", sel, want)
	}
}

func TestLeftRelease(t *testing.T) {
	pu := testUnits()
	c := screenPt{400, 300}
	empty := screenPt{400, 250}

	sel := leftRelease(nil, pu, c, c, false, localPlayer)
	if !slices.Equal(sel, selection{1}) {
		t.Fatalf("click unit 1: %v", sel)
	}
	p2 := pu[1].Screen
	sel = leftRelease(sel, pu, p2, p2, true, localPlayer)
	if !slices.Equal(sel, selection{1, 2}) {
		t.Fatalf("shift-click unit 2: %v", sel)
	}
	sel = leftRelease(sel, pu, empty, empty, true, localPlayer)
	if !slices.Equal(sel, selection{1, 2}) {
		t.Fatalf("shift-click empty keeps the selection: %v", sel)
	}
	// A tiny wobble is still a click.
	sel = leftRelease(sel, pu, p2, screenPt{p2.X + 2, p2.Y + 2}, false, localPlayer)
	if !slices.Equal(sel, selection{2}) {
		t.Fatalf("click unit 2 replaces: %v", sel)
	}
	sel = leftRelease(sel, pu, screenPt{50, 50}, screenPt{750, 550}, true, localPlayer)
	if !slices.Equal(sel, selection{1, 2, 6}) {
		t.Fatalf("shift-box merges without duplicates: %v", sel)
	}
	sel = leftRelease(sel, pu, empty, empty, false, localPlayer)
	if len(sel) != 0 {
		t.Fatalf("click empty ground deselects: %v", sel)
	}
}

func TestSelectionPrune(t *testing.T) {
	sel := selection{2, 5, 7, 9}
	units := []protocol.UnitState{{ID: 1, Owner: 1}, {ID: 2, Owner: 1}, {ID: 7, Owner: 2}, {ID: 9, Owner: 1}}
	got := sel.prune(units, 1)
	if want := (selection{2, 9}); !slices.Equal(got, want) {
		t.Errorf("prune = %v, want %v (5 died, 7 changed owner)", got, want)
	}
}

func TestMoveCommand(t *testing.T) {
	pos := mathx.V3(10, 20, 30)
	if _, ok := moveCommand(1, nil, 1, pos, false, false); ok {
		t.Error("move with empty selection should not produce a command")
	}
	sel := selection{3, 4}
	cmd, ok := moveCommand(1, sel, 1, pos, false, true)
	want := protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{3, 4}, Body: 1, Pos: pos, Append: true}
	if !ok || cmd.Kind != want.Kind || cmd.Player != want.Player || cmd.Body != want.Body ||
		cmd.Pos != want.Pos || cmd.Append != want.Append || !slices.Equal(cmd.Units, want.Units) {
		t.Errorf("move = %+v, want %+v", cmd, want)
	}
	// The command must not alias the selection, which keeps changing.
	sel[0] = 99
	if cmd.Units[0] != 3 {
		t.Error("command Units aliases the selection slice")
	}
	cmd, _ = moveCommand(1, selection{3}, 1, pos, true, false)
	if cmd.Kind != protocol.CmdAttackMove || cmd.Append {
		t.Errorf("attack-move = %+v", cmd)
	}
}

func TestStopCommand(t *testing.T) {
	if _, ok := stopCommand(1, nil); ok {
		t.Error("stop with empty selection should not produce a command")
	}
	cmd, ok := stopCommand(1, selection{8})
	if !ok || cmd.Kind != protocol.CmdStop || cmd.Player != 1 || !slices.Equal(cmd.Units, []protocol.EntityID{8}) {
		t.Errorf("stop = %+v", cmd)
	}
}

// BenchmarkDragPreview500 is the per-frame cost of the U7 preview (the
// projection pass it reuses is shared with picking and is not counted).
func BenchmarkDragPreview500(b *testing.B) {
	pu := mixedBase(400, 100)
	a, c := screenPt{50, 50}, screenPt{750, 550}
	b.ReportAllocs()
	for range b.N {
		dragResult(nil, pu, a, c, false, localPlayer)
	}
}

func TestSelectionAmong(t *testing.T) {
	var units []unitView
	for _, id := range []protocol.EntityID{2, 3, 5, 8, 9} {
		units = append(units, unitView{state: protocol.UnitState{ID: id}})
	}
	var out []bool
	for _, sel := range []selection{nil, {2}, {1, 3, 4, 9, 12}, {2, 3, 5, 8, 9}, {7}} {
		out = sel.among(units, out)
		for i := range units {
			if id := units[i].state.ID; out[i] != sel.has(id) {
				t.Errorf("%v: unit %d is %v", sel, id, out[i])
			}
		}
	}
}
