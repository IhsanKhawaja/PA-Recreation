package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestMetalMarks(t *testing.T) {
	if g := metalGrow(0.2, 1); g != 1 {
		t.Errorf("from close by a mark is %v times its size", g)
	}
	if g := metalGrow(1.5, 1); g*2*metalPadRadius/1.5 != metalMarkPx {
		t.Errorf("from far away it is %v times its size, %v pixels", g, g*2*metalPadRadius/1.5)
	}
	if g := metalGrow(50, 1); g != metalMarkMost {
		t.Errorf("from very far away: %v", g)
	}

	a := &App{catalog: map[protocol.DefID]protocol.DefInfo{defs.MetalExtractor: {NeedsMetalSpot: true}}}
	a.settings = DefaultSettings()
	for _, c := range []struct {
		mode      string
		building  bool // a builder is selected
		placing   bool // and has an extractor in hand
		near, far bool
	}{
		{showAlways, false, false, false, true},
		{showSelected, false, false, false, false},
		{showSelected, true, false, false, true},
		{showNever, true, false, false, false},
		{showNever, true, true, true, true},
	} {
		a.settings.Gameplay.MetalMarks = c.mode
		a.input.roles.builders, a.input.placing = nil, ""
		if c.building {
			a.input.roles.builders = []protocol.EntityID{1}
		}
		if c.placing {
			a.input.placing = defs.MetalExtractor
		}
		if near, far := a.metalMarked(); near != c.near || far != c.far {
			t.Errorf("%+v: near %v, far %v", c, near, far)
		}
	}

	s := DefaultSettings()
	s.Gameplay.MetalMarks, s.Gameplay.BuildPreviews = "", "sometimes" // a file from before, and one somebody has edited
	if s.normalize(); s.Gameplay.MetalMarks != showAlways || s.Gameplay.BuildPreviews != showSelected {
		t.Errorf("%+v", s.Gameplay)
	}
}

// An enemy's deposit keeps a small mark while the player knows of it, the player's and the allies' have
// none, and one that an enemy took unseen looks free.
func TestMetalHolds(t *testing.T) {
	defer func() { learnTeams(&protocol.Snapshot{}) }()
	dirs := []mathx.Vec3{mathx.V3(1, 0, 0), mathx.V3(0, 1, 0), mathx.V3(0, 0, 1), mathx.V3(-1, 0, 0), mathx.V3(0, -1, 0), mathx.V3(0, 0, -1)}
	pm := &planetMesh{body: 1, terrain: protocol.TerrainData{Radius: 500, Cells: dirs, MetalSpots: []int32{0, 1, 2, 3, 4, 5}}}
	cat := map[protocol.DefID]protocol.DefInfo{"mine": {NeedsMetalSpot: true, Radius: 7}, "tank": {Radius: 5}}
	teams := []protocol.PlayerState{{ID: 1, Team: 1}, {ID: 2, Team: 1}, {ID: 3, Team: 2}}
	at := func(i int) mathx.Vec3 { return dirs[i].Scale(502) }
	s := protocol.Snapshot{
		Players: teams,
		Units: []protocol.UnitState{
			{Def: "mine", Body: 1, Owner: 1, Pos: at(0)},
			{Def: "mine", Body: 1, Owner: 2, Pos: at(1)},
			{Def: "mine", Body: 1, Owner: 3, Pos: at(2)},
			{Def: "tank", Body: 1, Owner: 3, Pos: at(4)}, // takes nothing
			{Def: "mine", Body: 2, Owner: 3, Pos: at(5)}, // on another planet
		},
		Ghosts: []protocol.GhostState{{Def: "mine", Body: 1, Owner: 3, Pos: at(3)}},
	}
	sizes := func() (out []float64) {
		learnTeams(&s)
		pm.noteHolds(&s, cat)
		for i := range dirs {
			out = append(out, pm.markSize(i))
		}
		return out
	}
	const held = metalMarkHeld
	if got := sizes(); !slices.Equal(got, []float64{0, 0, held, held, 1, 1}) {
		t.Errorf("the marks are %v times their size", got)
	}
	pm.grow = 4
	if got := sizes(); !slices.Equal(got, []float64{0, 0, 4 * held, 4 * held, 4, 4}) {
		t.Errorf("from far away the marks are %v times their size", got)
	}
	s.Players = []protocol.PlayerState{{ID: 1, Team: 1}, {ID: 2, Team: 2}, {ID: 3, Team: 1}} // who was an ally is an enemy now, and the other way round
	pm.grow = 0
	if got := sizes(); !slices.Equal(got, []float64{0, held, 0, 0, 1, 1}) {
		t.Errorf("with other teams the marks are %v times their size", got)
	}
	onlooker = true
	got := sizes()
	onlooker = false
	if !slices.Equal(got, []float64{0, 0, 0, 0, 1, 1}) {
		t.Errorf("for who only watches the marks are %v times their size", got)
	}
	s = protocol.Snapshot{Players: teams}
	if got := sizes(); !slices.Equal(got, []float64{1, 1, 1, 1, 1, 1}) {
		t.Errorf("with nothing there the marks are %v times their size", got)
	}
}

// An enemy's mark lies clear of the extractor and of its icon, and a free one on its deposit.
func TestMetalMarkAside(t *testing.T) {
	d := mathx.V3(0, 0, 1)
	pm := &planetMesh{holds: []spotHold{spotFree, spotTheirs}, mine: 7, right: mathx.V3(1, 0, 0)}
	if by := pm.markAside(0, d, 1); by != (mathx.Vec3{}) {
		t.Errorf("a free deposit's mark is %v away from it", by)
	}
	for _, icon := range []float64{0, 30} {
		pm.icon = icon
		for _, size := range []float64{metalMarkHeld, metalMarkMost * metalMarkHeld} {
			by := pm.markAside(1, d, size)
			if free := by.X - metalPadRadius*size - max(pm.mine, icon); free <= 0 || by.Y != 0 || by.Z != 0 {
				t.Errorf("icon %v, size %v: the mark lies at %v, %v clear of what stands there", icon, size, by, free)
			}
		}
	}
	if by := pm.markAside(1, pm.right, 1); by != (mathx.Vec3{}) { // the ground there is seen from the side
		t.Errorf("at the edge: %v", by)
	}
}
