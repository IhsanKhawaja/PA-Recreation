package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// I2: every def has its own silhouette: no two defs share shape + mark.
func TestIconSpecsAreUnique(t *testing.T) {
	seen := map[iconSpec]protocol.DefID{}
	for i := range defs.All {
		id := defs.All[i].ID
		spec := iconSpecs[id]
		if t2 := defs.All[i].Becomes; t2 != "" { // a titan's frame shows as the titan
			if spec != iconSpecs[t2] {
				t.Errorf("%s and %s have different icons", id, t2)
			}
			continue
		}
		if other, dup := seen[spec]; dup {
			t.Errorf("%s and %s share the icon %+v", id, other, spec)
		}
		seen[spec] = id
		if spec.Glyph == glyphQuestion {
			t.Errorf("%s uses the fallback mark", id)
		}
	}
}

// I2: a def without a table entry still gets its class shape and a "?".
func TestUnknownDefFallsBackByClass(t *testing.T) {
	cases := []struct {
		d     protocol.DefInfo
		shape iconShape
	}{
		{protocol.DefInfo{ID: "new", Kind: protocol.DefStructure}, shapeHexagon},
		{protocol.DefInfo{ID: "new", Layer: protocol.LayerAir}, shapeTriangle},
		{protocol.DefInfo{ID: "new", Layer: protocol.LayerNaval}, shapeHull},
		{protocol.DefInfo{ID: "new", Layer: protocol.LayerOrbital}, shapeRing},
		{protocol.DefInfo{ID: "new", Chassis: protocol.ChassisSphere}, shapeCircle},
		{protocol.DefInfo{ID: "new", Chassis: protocol.ChassisBox}, shapeSquare},
	}
	for _, c := range cases {
		got := iconSpecFor(c.d)
		if got.Shape != c.shape || got.Glyph != glyphQuestion {
			t.Errorf("%+v: got %+v, want shape %d with the ? mark", c.d, got, c.shape)
		}
	}
}

// I2: fake units borrow real def IDs, so they get real icons.
func TestFakeUnitsUseRealIconDefs(t *testing.T) {
	for c := protocol.Chassis(0); int(c) < numChassis; c++ {
		for n := 0; n < 4; n++ {
			if _, ok := iconSpecs[fakeIconDef(defs.Catalog(), c, n)]; !ok {
				t.Errorf("chassis %d fake %d: def %s has no icon", c, n, fakeIconDef(defs.Catalog(), c, n))
			}
		}
	}
}
