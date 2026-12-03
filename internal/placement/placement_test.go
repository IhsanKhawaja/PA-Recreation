package placement

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// octa is a 6-cell body of radius 500: +X is land with a metal spot, +Z is
// water, everything else is land.
func octa() Terrain {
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
	return Terrain{
		Radius:     500,
		Cells:      cells,
		Water:      []bool{false, false, false, false, true, false},
		MetalSpots: []int32{px},
		Loc:        geo.NewLocator(cells, nb, tris),
	}
}

var (
	plant = Def{ID: "plant", Structure: true, Radius: 10, Layer: protocol.LayerLand}
	mex   = Def{ID: "mex", Structure: true, Radius: 5, Layer: protocol.LayerLand, NeedsMetalSpot: true}
	boats = Def{ID: "boats", Structure: true, Radius: 20, Layer: protocol.LayerNaval}
	tank  = Def{ID: "tank", Radius: 3, Layer: protocol.LayerLand}

	X, Y, Z = mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1)
)

// toward returns the unit direction rotated from a toward b by angle radians.
func toward(a, b mathx.Vec3, angle float64) mathx.Vec3 {
	return a.Scale(math.Cos(angle)).Add(b.Scale(math.Sin(angle))).Norm()
}

func TestSurfaceRules(t *testing.T) {
	tr := octa()
	none := slices.Values([]Structure(nil))
	cases := []struct {
		name   string
		def    Def
		dir    mathx.Vec3
		reason Reason
	}{
		{"mobile unit", tank, Y, NotStructure},
		{"zero direction", plant, mathx.Vec3{}, NoDirection},
		{"extractor off a spot", mex, Y, NeedsMetalSpot},
		{"extractor near its spot", mex, toward(X, Y, 0.1), OK},
		{"land structure on water", plant, Z, NeedsLand},
		{"naval structure on land", boats, Y, NeedsWater},
		{"naval structure on water", boats, Z, OK},
		{"land structure on land", plant, Y, OK},
	}
	for _, c := range cases {
		r := Check(tr, c.def, 1, c.dir, none)
		if r.Reason != c.reason || r.OK != (c.reason == OK) {
			t.Errorf("%s: got %+v, want %v", c.name, r, c.reason)
		}
	}
	// An extractor snaps exactly to its spot's cell center.
	if r := Check(tr, mex, 1, toward(X, Y, 0.1), none); r.Dir != X {
		t.Errorf("extractor site %v, want the spot %v", r.Dir, X)
	}
	// Other sites are returned as given.
	d := toward(Y, X, 0.2)
	if r := Check(tr, plant, 1, d, none); r.Dir != d {
		t.Errorf("plant site %v, want %v", r.Dir, d)
	}
}

func TestOverlapAndAssist(t *testing.T) {
	tr := octa()
	at := func(d float64) mathx.Vec3 { return toward(Y, X, d/tr.Radius) } // d world units from Y
	check := func(owner protocol.PlayerID, dir mathx.Vec3, s ...Structure) Result {
		return Check(tr, plant, owner, dir, slices.Values(s))
	}

	// Clear of each other (distance >= sum of radii): OK.
	if r := check(1, Y, Structure{ID: 1, Owner: 2, Def: "plant", Dir: at(20.5), Radius: 10, Built: 1}); !r.OK {
		t.Errorf("clear site rejected: %+v", r)
	}
	// Overlapping a finished structure: rejected, and the blocker named.
	blk := Structure{ID: 7, Owner: 1, Def: "plant", Dir: at(15), Radius: 10, Built: 1}
	if r := check(1, Y, blk); r.OK || r.Reason != Overlap || r.Blocker != blk {
		t.Errorf("overlap: %+v", r)
	}
	// Own unfinished plant at the site: assist it.
	own := Structure{ID: 3, Owner: 1, Def: "plant", Dir: at(0.5), Radius: 10, Built: 0.4}
	if r := check(1, Y, own); !r.OK || r.Assist != 3 {
		t.Errorf("assist: %+v", r)
	}
	// Not when finished, another player's, another def, or farther than AssistDist.
	for name, s := range map[string]Structure{
		"finished":  {ID: 3, Owner: 1, Def: "plant", Dir: at(0.5), Radius: 10, Built: 1},
		"enemy's":   {ID: 3, Owner: 2, Def: "plant", Dir: at(0.5), Radius: 10, Built: 0.4},
		"other def": {ID: 3, Owner: 1, Def: "turret", Dir: at(0.5), Radius: 10, Built: 0.4},
		"too far":   {ID: 3, Owner: 1, Def: "plant", Dir: at(AssistDist + 0.5), Radius: 10, Built: 0.4},
	} {
		if r := check(1, Y, s); r.OK || r.Assist != 0 || r.Reason != Overlap {
			t.Errorf("%s unfinished plant must block: %+v", name, r)
		}
	}
	// Only one structure can be assisted: a second candidate blocks.
	twin := Structure{ID: 4, Owner: 1, Def: "plant", Dir: at(0.8), Radius: 10, Built: 0.2}
	if r := check(1, Y, own, twin); r.OK || r.Blocker.ID != 4 {
		t.Errorf("two assist candidates: %+v", r)
	}
	// Assist and a blocker: the blocker wins whatever the order.
	if r := check(1, Y, blk, own); r.OK {
		t.Errorf("blocked assist accepted: %+v", r)
	}
	if r := check(1, Y, own, blk); r.OK {
		t.Errorf("blocked assist accepted: %+v", r)
	}
}

func TestReasonStrings(t *testing.T) {
	for r := OK; r <= Overlap; r++ {
		if s := r.String(); s == "" || s == "invalid" {
			t.Errorf("reason %d has no text", r)
		}
	}
}

func TestFromInfo(t *testing.T) {
	d := FromInfo(protocol.DefInfo{ID: "mex", Kind: protocol.DefStructure, Radius: 5, Layer: protocol.LayerLand, NeedsMetalSpot: true})
	if d != mex {
		t.Errorf("FromInfo = %+v, want %+v", d, mex)
	}
	if FromInfo(protocol.DefInfo{ID: "tank", Kind: protocol.DefUnit}).Structure {
		t.Error("a mobile unit came back as a structure")
	}
}
