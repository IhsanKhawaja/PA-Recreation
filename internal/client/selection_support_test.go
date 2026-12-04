package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// G10: a box keeps the larger of combat and support; a tie goes to combat.
func TestPreferCombatOrSupport(t *testing.T) {
	ids := func(xs ...protocol.EntityID) []protocol.EntityID { return xs }
	cases := []struct {
		name            string
		mobile, support []protocol.EntityID
		want            []protocol.EntityID
	}{
		{"3 tanks + 1 fab -> combat", ids(1, 2, 3, 4), ids(4), ids(1, 2, 3)},
		{"1 tank + 3 fabs -> support", ids(1, 2, 3, 4), ids(2, 3, 4), ids(2, 3, 4)},
		{"tie -> combat", ids(1, 2, 3, 4), ids(3, 4), ids(1, 2)},
		{"no support", ids(1, 2), nil, ids(1, 2)},
		{"support only", ids(1, 2), ids(1, 2), ids(1, 2)},
		{"empty", nil, nil, nil},
	}
	for _, c := range cases {
		if got := preferCombatOrSupport(c.mobile, c.support); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// builderViews is 3 tanks (IDs 1-3) plus n builders (IDs 10..), the first of
// which is the commander when commander is set.
func builderViews(n int, commander bool) []projectedUnit {
	pu := mixedBase(3, 0)[:3]
	for i := 0; i < n; i++ {
		v := unitAt(protocol.EntityID(10+i), localPlayer, mathx.V3(0.1*float64(i), -0.1, 1))
		v.info.Builds = []protocol.DefID{"x"}
		if commander && i == 0 {
			v.info.ID = commanderDef
		}
		pu = projectUnits([]unitView{v}, testCam, testProject, origin, pu)
	}
	return pu
}

func TestBoxSelectCombatSupportAndCommander(t *testing.T) {
	whole := rectFrom(screenPt{50, 50}, screenPt{750, 550})
	cases := []struct {
		name      string
		builders  int
		commander bool
		want      []protocol.EntityID
	}{
		{"3 tanks + 2 fabs", 2, false, []protocol.EntityID{1, 2, 3}},
		{"3 tanks + commander + 3 fabs keeps commander with support", 4, true, []protocol.EntityID{10, 11, 12, 13}},
		{"3 tanks + commander", 1, true, []protocol.EntityID{1, 2, 3}},
	}
	for _, c := range cases {
		if got := boxSelect(builderViews(c.builders, c.commander), whole, localPlayer); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	// Shift merges: the filtered box is added to what was selected.
	sel := leftRelease(selection{10}, builderViews(2, false), screenPt{50, 50}, screenPt{750, 550}, true, localPlayer)
	if want := (selection{1, 2, 3, 10}); !slices.Equal(sel, want) {
		t.Errorf("shift box = %v, want %v", sel, want)
	}
}
