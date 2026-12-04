package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// G2: double-click detection takes the time and position as inputs.
func TestClickTracker(t *testing.T) {
	type click struct {
		t  float64
		at screenPt
	}
	p := screenPt{100, 100}
	cases := []struct {
		name   string
		clicks []click
		want   []bool
	}{
		{"single", []click{{0, p}}, []bool{false}},
		{"fast pair", []click{{0, p}, {0.2, p}}, []bool{false, true}},
		{"at the limit", []click{{0, p}, {doubleClickInterval, p}}, []bool{false, true}},
		{"too slow", []click{{0, p}, {doubleClickInterval + 0.01, p}}, []bool{false, false}},
		{"small jitter", []click{{0, p}, {0.1, screenPt{104, 103}}}, []bool{false, true}},
		{"too far", []click{{0, p}, {0.1, screenPt{110, 100}}}, []bool{false, false}},
		{"slow then fast", []click{{0, p}, {1, p}, {1.2, p}}, []bool{false, false, true}},
		{"triple is one double", []click{{0, p}, {0.1, p}, {0.2, p}}, []bool{false, true, false}},
		{"quadruple is two doubles", []click{{0, p}, {0.1, p}, {0.2, p}, {0.3, p}}, []bool{false, true, false, true}},
	}
	for _, c := range cases {
		var tr clickTracker
		for i, k := range c.clicks {
			if got := tr.click(k.t, k.at); got != c.want[i] {
				t.Errorf("%s: click %d double=%v, want %v", c.name, i, got, c.want[i])
			}
		}
	}
}

// sameTypeField has own tanks, bots and energy plants on the front of the
// test planet, some behind it or outside g2Viewport, plus an enemy tank.
func sameTypeField() []projectedUnit {
	at := func(id protocol.EntityID, owner protocol.PlayerID, def protocol.DefID, dir mathx.Vec3) unitView {
		v := unitAt(id, owner, dir)
		v.state.Def = def
		return v
	}
	views := []unitView{
		at(1, localPlayer, "tank", mathx.V3(0, 0, 1)),      // (400, 300)
		at(2, localPlayer, "tank", mathx.V3(0.3, 0, 1)),    // on screen
		at(3, localPlayer, "tank", mathx.V3(0, 0, -1)),     // behind the planet
		at(4, localPlayer, "tank", mathx.V3(-0.9, 0, 0.3)), // x ~ 300: left of g2Viewport
		at(5, localPlayer, "bot", mathx.V3(0.1, 0.1, 1)),   // other type
		at(6, 2, "tank", mathx.V3(-0.1, 0, 1)),             // enemy tank
		at(7, localPlayer, "energy_plant", mathx.V3(0, -0.3, 1)),
		at(8, localPlayer, "energy_plant", mathx.V3(0.2, -0.3, 1)),
		at(9, localPlayer, "energy_plant", mathx.V3(0, 0, -1)), // behind the planet
	}
	for i := 6; i < 9; i++ {
		views[i].info.Kind = protocol.DefStructure
	}
	return projectUnits(views, testCam, testProject, origin, nil)
}

// g2Viewport cuts off the left of the test screen, so unit 4 is off screen.
var g2Viewport = screenRect{Min: screenPt{340, 0}, Max: screenPt{800, 600}}

func TestSameTypeOnScreen(t *testing.T) {
	pu := sameTypeField()
	cases := []struct {
		name     string
		def      protocol.DefID
		viewport screenRect
		want     []protocol.EntityID
	}{
		{"tanks in viewport", "tank", g2Viewport, []protocol.EntityID{1, 2}},
		{"tanks, whole screen", "tank", screenRect{Max: screenPt{800, 600}}, []protocol.EntityID{1, 2, 4}},
		{"bots", "bot", g2Viewport, []protocol.EntityID{5}},
		{"energy plants", "energy_plant", g2Viewport, []protocol.EntityID{7, 8}},
		{"none of that type", "air_factory", g2Viewport, nil},
		{"empty viewport", "tank", screenRect{Min: screenPt{900, 900}, Max: screenPt{1000, 1000}}, nil},
	}
	for _, c := range cases {
		if got := sameTypeOnScreen(pu, c.def, localPlayer, c.viewport); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestDoubleClickSelect(t *testing.T) {
	pu := sameTypeField()
	screenOf := func(id protocol.EntityID) screenPt {
		for _, u := range pu {
			if u.ID == id {
				return u.Screen
			}
		}
		t.Fatalf("no unit %d", id)
		return screenPt{}
	}
	cases := []struct {
		name   string
		sel    selection
		at     screenPt
		shift  bool
		want   selection
		wantOK bool
	}{
		{"tank", selection{2}, screenOf(2), false, selection{1, 2}, true},
		{"energy plant", selection{7}, screenOf(7), false, selection{7, 8}, true},
		{"shift adds", selection{5}, screenOf(1), true, selection{1, 2, 5}, true},
		{"enemy tank is not a target", selection{5}, screenOf(6), false, selection{5}, false},
		{"empty ground", selection{5}, screenPt{700, 100}, false, selection{5}, false},
	}
	for _, c := range cases {
		got, ok := doubleClickSelect(slices.Clone(c.sel), pu, c.at, c.shift, localPlayer, g2Viewport)
		if ok != c.wantOK || !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v ok=%v, want %v ok=%v", c.name, got, ok, c.want, c.wantOK)
		}
	}
}
