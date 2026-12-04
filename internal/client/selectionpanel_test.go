package client

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

type groupSummary struct {
	def protocol.DefID
	n   int
}

func summarize(groups []selGroup) []groupSummary {
	var out []groupSummary
	for _, g := range groups {
		out = append(out, groupSummary{g.def.ID, len(g.ids)})
	}
	return out
}

// TestSelectionGroupsAcceptance is FEEDBACK U4's acceptance case: 1
// commander + 2 fab bots + 1 air fab shows 3 boxes in that order.
func TestSelectionGroupsAcceptance(t *testing.T) {
	cat := make(map[protocol.DefID]protocol.DefInfo)
	for _, d := range defs.Catalog() {
		cat[d.ID] = d
	}
	units := []protocol.UnitState{
		{ID: 1, Def: defs.Commander, Owner: 1},
		{ID: 4, Def: defs.AirFabricator, Owner: 1},
		{ID: 5, Def: defs.BotFabricator, Owner: 1},
		{ID: 7, Def: defs.BotFabricator, Owner: 1},
		{ID: 9, Def: defs.VehicleTank, Owner: 1}, // not selected
	}
	got := summarize(selectionGroups(selection{1, 4, 5, 7}, units, cat))
	want := []groupSummary{{defs.Commander, 1}, {defs.AirFabricator, 1}, {defs.BotFabricator, 2}}
	if !slices.Equal(got, want) {
		t.Errorf("groups = %v, want %v", got, want)
	}
}

func TestSelectionGroups(t *testing.T) {
	cat := tabCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1},
		{ID: 2, Def: "raider", Owner: 1},
		{ID: 3, Def: "fab", Owner: 1},
		{ID: 4, Def: "airfab", Owner: 1},
		{ID: 5, Def: "bots", Owner: 1},
		{ID: 6, Def: "fab", Owner: 1},
		{ID: 7, Def: "raider", Owner: 1},
		{ID: 8, Def: "mystery", Owner: 1}, // not in the catalog
	}
	cases := []struct {
		name string
		sel  selection
		want []groupSummary
	}{
		{"nothing", nil, nil},
		{"structures alone", selection{5}, []groupSummary{{"bots", 1}}},
		{"commander, builders by name, combat, structures",
			selection{1, 2, 3, 4, 5, 6, 7},
			[]groupSummary{{"commander", 1}, {"airfab", 1}, {"fab", 2}, {"raider", 2}, {"bots", 1}}},
		{"unknown def still shows", selection{2, 8}, []groupSummary{{"raider", 1}, {"mystery", 1}}},
	}
	for _, c := range cases {
		if got := summarize(selectionGroups(c.sel, units, cat)); !slices.Equal(got, c.want) {
			t.Errorf("%s: groups = %v, want %v", c.name, got, c.want)
		}
	}
	g := selectionGroups(selection{2, 3, 6, 7}, units, cat)
	if !slices.Equal(g[0].ids, []protocol.EntityID{3, 6}) || !slices.Equal(g[1].ids, []protocol.EntityID{2, 7}) {
		t.Errorf("group ids = %v, %v", g[0].ids, g[1].ids)
	}
}

func TestNarrowAndRemove(t *testing.T) {
	cat := tabCatalog()
	units := []protocol.UnitState{
		{ID: 1, Def: "commander", Owner: 1},
		{ID: 2, Def: "raider", Owner: 1},
		{ID: 3, Def: "fab", Owner: 1},
		{ID: 6, Def: "fab", Owner: 1},
		{ID: 7, Def: "raider", Owner: 1},
	}
	sel := selection{1, 2, 3, 6, 7}
	groups := selectionGroups(sel, units, cat) // commander, fab, raider
	if got := narrowTo(groups[1]); !slices.Equal(got, selection{3, 6}) {
		t.Errorf("narrow to fab = %v", got)
	}
	if got := removeGroup(sel, groups[2]); !slices.Equal(got, selection{1, 3, 6}) {
		t.Errorf("remove raiders = %v", got)
	}
	if !slices.Equal(sel, selection{1, 2, 3, 6, 7}) {
		t.Errorf("removeGroup changed its input: %v", sel)
	}
	// Removing the last group empties the selection.
	if got := removeGroup(selection{1}, selectionGroups(selection{1}, units, cat)[0]); len(got) != 0 {
		t.Errorf("remove only group = %v", got)
	}
	// Narrowing must not alias the group's slice.
	n := narrowTo(groups[1])
	n[0] = 99
	if groups[1].ids[0] != 3 {
		t.Error("narrowTo aliases the group's ids")
	}
}

func overlaps(a, b screenRect) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y
}

// TestSelectionPanelLayout: at 1280x800, for any number of groups up to the
// whole catalog, boxes don't overlap each other, the build menu, its tabs,
// the factory panel, the resource bars or the help line.
func TestSelectionPanelLayout(t *testing.T) {
	const w, h = 1280.0, 800.0
	bottom := h - 40 // hudBottom
	helpTop := h - 28
	build := menuRects(8, 12, bottom) // the commander's menu, the longest
	var side []screenRect
	side = append(side, build...)
	side = append(side, tabRects(4, 12, build[0].Min.Y-24)...)
	side = append(side, screenRect{Min: screenPt{12, build[0].Min.Y - 24}, Max: screenPt{12 + panelWidth, build[0].Min.Y}}) // title
	fac := menuRects(3, w-panelWidth-12, bottom)
	side = append(side, fac...)
	side = append(side, screenRect{Min: screenPt{w - panelWidth - 12, fac[0].Min.Y - 70}, Max: screenPt{w - 12, fac[0].Min.Y}}) // header
	side = append(side, resourceBarRects(w)...)
	for n := 1; n <= len(defs.Catalog()); n++ {
		rects := selectionPanelRects(n, w, bottom)
		if len(rects) != n {
			t.Fatalf("n=%d: %d rects", n, len(rects))
		}
		for i, r := range rects {
			if r.Max.Y > helpTop || r.Min.Y < 60 || r.Min.X < 0 || r.Max.X > w {
				t.Errorf("n=%d box %d = %+v: off its area", n, i, r)
			}
			for _, s := range side {
				if overlaps(r, s) {
					t.Errorf("n=%d box %d = %+v overlaps %+v", n, i, r, s)
				}
			}
			for j := i + 1; j < n; j++ {
				if overlaps(r, rects[j]) {
					t.Errorf("n=%d boxes %d and %d overlap", n, i, j)
				}
			}
		}
		// Reading order: top row first, left to right.
		for i := 1; i < n; i++ {
			a, b := rects[i-1], rects[i]
			if !(a.Min.Y < b.Min.Y || (a.Min.Y == b.Min.Y && a.Min.X < b.Min.X)) {
				t.Errorf("n=%d: box %d is not after box %d", n, i, i-1)
			}
		}
		// The last row sits on bottom.
		if got := rects[n-1].Max.Y; got != bottom {
			t.Errorf("n=%d: last row bottom = %v, want %v", n, got, bottom)
		}
	}
	if selectionPanelRects(0, w, bottom) != nil {
		t.Error("no groups should give no rects")
	}
	// A single row is centered on the screen.
	r := selectionPanelRects(3, w, bottom)
	if mid := (r[0].Min.X + r[2].Max.X) / 2; mid != w/2 {
		t.Errorf("row center = %v, want %v", mid, w/2)
	}
}

// TestIconCameraFitsEveryModel: each catalog model's bounding box, placed
// by iconFrame, lies inside its orthographic icon view, fills most of it,
// and sits in front of the camera.
func TestIconCameraFitsEveryModel(t *testing.T) {
	frame := iconFrame()
	for _, d := range defs.Catalog() {
		m := modelOf(d.ID, d.Chassis)
		c := iconCamera(m, frame)
		fwd := c.target.Sub(c.pos).Norm()
		right := fwd.Cross(c.up).Norm()
		maxOff := 0.0
		for i := range 8 {
			corner := mathx.V3(pick(i&1 != 0, m.hi.X, m.lo.X), pick(i&2 != 0, m.hi.Y, m.lo.Y), pick(i&4 != 0, m.hi.Z, m.lo.Z))
			rel := frame.apply(corner).Sub(c.target)
			x, y := math.Abs(rel.Dot(right)), math.Abs(rel.Dot(c.up))
			maxOff = math.Max(maxOff, math.Max(x, y))
			if frame.apply(corner).Sub(c.pos).Dot(fwd) < 1 {
				t.Errorf("%s: corner %d behind the near plane", d.ID, i)
			}
		}
		if maxOff > c.fovy/2+1e-9 {
			t.Errorf("%s: model reaches %.2f, view half-height %.2f (clipped)", d.ID, maxOff, c.fovy/2)
		}
		if maxOff < c.fovy/2*0.8 {
			t.Errorf("%s: model reaches %.2f of %.2f (too small in its icon)", d.ID, maxOff, c.fovy/2)
		}
	}
}
