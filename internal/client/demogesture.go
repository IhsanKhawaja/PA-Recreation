package client

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// DemoGesture is what a player is in the middle of, for screenshots of the orders
// (cmd/game/demotitans.go): what is selected, and nothing else is.
var DemoGesture struct {
	Sel    []protocol.EntityID
	Place  protocol.DefID // a structure held down At, with the mouse dragged To
	At, To mathx.Vec3
	Follow bool // the camera goes along with Sel from the third frame on
}

// demoGestureSetup puts it on the screen; called from demoSetup.
func (a *App) demoGestureSetup() {
	g := &DemoGesture
	if g.Sel == nil {
		return
	}
	a.input.sel = a.input.sel[:0].set(slices.Clone(g.Sel), false)
	if g.Follow && a.frameNo == 3 {
		a.followKey()
	}
	if g.Place != "" {
		a.input.placing = g.Place
		a.input.build = buildDrag{on: true, moved: true, body: 1, at: g.At, to: g.To}
	}
}
