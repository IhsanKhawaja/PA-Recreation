package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Blips glide between ticks while it is clear which is which, and jump when
// it is not. Other bodies' blips are left out.
func TestBlipPositions(t *testing.T) {
	at := func(x float64) protocol.BlipState { return protocol.BlipState{Body: 1, Pos: mathx.V3(x, 500, 0)} }
	moon := protocol.BlipState{Body: 2, Pos: mathx.V3(0, 100, 0)}
	got := blipPositions(nil, []protocol.BlipState{at(0), at(50), moon}, []protocol.BlipState{at(2), at(90), moon}, 1, 0.5)
	if len(got) != 2 || got[0].X != 1 || got[1].X != 90 {
		t.Errorf("same count: %+v, want x 1 (halfway) and 90 (somebody else)", got)
	}
	got = blipPositions(nil, []protocol.BlipState{at(0), at(50), at(54)}, []protocol.BlipState{at(53)}, 1, 0.5)
	if len(got) != 1 || got[0].X != 53.5 {
		t.Errorf("two gone: %+v, want x 53.5, from the closest", got)
	}
}
