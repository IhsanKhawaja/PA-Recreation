package client

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func twoBodies() protocol.Snapshot {
	return protocol.Snapshot{
		Bodies: []protocol.BodyState{{ID: 1, Radius: 500}, {ID: 2, Parent: 1, Pos: mathx.V3(2000, 0, 0), Radius: 250}},
		Units: []protocol.UnitState{
			{ID: 1, Owner: 2, Body: 2},
			{ID: 2, Owner: 1, Body: 1},
		},
	}
}

func TestInitialFocus(t *testing.T) {
	s := twoBodies()
	if got := initialFocus(0, s, 1); got != 1 {
		t.Fatalf("default focus = %d, want the local player's body 1", got)
	}
	if got := initialFocus(0, s, 2); got != 2 {
		t.Fatalf("player 2's focus = %d, want 2", got)
	}
	if got := initialFocus(2, s, 1); got != 2 {
		t.Fatalf("requested focus 2 = %d", got)
	}
	if got := initialFocus(9, s, 3); got != 1 {
		t.Fatalf("unknown request, no units: focus %d, want the first body", got)
	}
}

func TestNextFocusCycles(t *testing.T) {
	s := twoBodies()
	if a, b := nextFocus(1, s), nextFocus(2, s); a != 2 || b != 1 {
		t.Fatalf("cycle 1->%d, 2->%d", a, b)
	}
	if got := nextFocus(7, s); got != 1 {
		t.Fatalf("unknown body -> %d, want 1", got)
	}
	if got := nextFocus(1, protocol.Snapshot{Bodies: s.Bodies[:1]}); got != 1 {
		t.Fatalf("one body: %d", got)
	}
}

func TestHideOtherBodies(t *testing.T) {
	units := []unitView{
		{state: protocol.UnitState{ID: 1, Owner: 1, Body: 1}},
		{state: protocol.UnitState{ID: 2, Owner: 1, Body: 2}},
	}
	proj := []projectedUnit{{ID: 1, Owner: 1, Visible: true, Screen: screenPt{10, 10}, Radius: 10}, {ID: 2, Owner: 1, Visible: true, Screen: screenPt{10, 10}, Radius: 10}}
	hideOtherBodies(proj, units, 1)
	if !proj[0].Visible || proj[1].Visible {
		t.Fatalf("visibility %v %v, want only body 1", proj[0].Visible, proj[1].Visible)
	}
	// A box over both units only selects the one on the focused body.
	sel := leftRelease(nil, proj, screenPt{0, 0}, screenPt{20, 20}, false, 1)
	if len(sel) != 1 || !sel.has(1) {
		t.Fatalf("box select = %v, want [1]", sel)
	}
}

// T13: a unit in transit (body 0) can be click-selected through its wire
// marker from any focus: it isn't hidden, and its pick disc is the marker's.
func TestTransitUnitPickable(t *testing.T) {
	views := []unitView{
		{state: protocol.UnitState{ID: 1, Owner: 1, Body: 2}, center: mathx.V3(0, 0, 300), radius: 3},
		{state: protocol.UnitState{ID: 2, Owner: 1, Body: 0}, center: mathx.V3(50, 0, 300), radius: 3},
	}
	proj := projectUnits(views, testCam, testProject, origin, nil)
	hideOtherBodies(proj, views, 1)
	if proj[0].Visible || !proj[1].Visible {
		t.Fatalf("visibility %v %v, want only the transit unit", proj[0].Visible, proj[1].Visible)
	}
	if math.Abs(proj[1].Radius-transitMarker) > 1e-9 {
		t.Errorf("transit pick radius %v, want the marker's %v", proj[1].Radius, transitMarker)
	}
	// A click 20 px off center, inside the marker but far outside the unit itself.
	at := screenPt{proj[1].Screen.X + 20, proj[1].Screen.Y}
	if sel := leftRelease(nil, proj, at, at, false, 1); !slices.Equal(sel, selection{2}) {
		t.Errorf("click on the marker selected %v, want [2]", sel)
	}
}

func TestReframeKeepsRelativeZoom(t *testing.T) {
	c := NewOrbitCamera(500)
	c.Dist = 2000 // 4 radii
	c.Reframe(500, 250)
	if math.Abs(c.Dist-1000) > 1e-9 || c.MinDist != 250*1.12 || c.MaxDist != 250*planetMaxZoom {
		t.Fatalf("reframed to dist %v (min %v max %v), want 1000", c.Dist, c.MinDist, c.MaxDist)
	}
	c.Reframe(250, 500)
	if math.Abs(c.Dist-2000) > 1e-9 {
		t.Fatalf("back on home: dist %v, want 2000", c.Dist)
	}
}

func TestMoonLandIsGrey(t *testing.T) {
	green := biomeColors[biomeGrass]
	g := moonLand(green)
	spread := func(c mathx.Vec3) float64 {
		return math.Max(c.X, math.Max(c.Y, c.Z)) - math.Min(c.X, math.Min(c.Y, c.Z))
	}
	if spread(g) >= spread(green)/2 {
		t.Fatalf("moon land %v is not much greyer than %v", g, green)
	}
}

func TestTerrainSummaryAndLabel(t *testing.T) {
	s := twoBodies()
	if bodyLabel(1, s) != "planet 1" || bodyLabel(2, s) != "moon 2" {
		t.Fatalf("labels %q %q", bodyLabel(1, s), bodyLabel(2, s))
	}
	td := protocol.TerrainData{Cells: make([]mathx.Vec3, 4), Water: []bool{true, false, false, false}, MetalSpots: []int32{1}}
	if got := terrainSummary(td); got != "cells 4  water 25%  metal 1" {
		t.Fatalf("summary %q", got)
	}
}
