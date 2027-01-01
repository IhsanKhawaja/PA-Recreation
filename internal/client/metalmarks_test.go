package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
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
