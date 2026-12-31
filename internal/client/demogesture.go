package client

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// DemoGesture is what a player is in the middle of, for screenshots of the orders
// (cmd/game/demotitans.go): what is selected, and nothing else is.
var DemoGesture struct {
	Sel []protocol.EntityID
}

// demoGestureSetup puts it on the screen; called from demoSetup.
func (a *App) demoGestureSetup() {
	g := &DemoGesture
	if g.Sel == nil {
		return
	}
	a.input.sel = a.input.sel[:0].set(slices.Clone(g.Sel), false)
}

