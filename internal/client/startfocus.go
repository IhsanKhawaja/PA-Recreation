package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// findCommander returns player's commander (the lowest ID if there are
// several) in s. G13.
func findCommander(s protocol.Snapshot, player protocol.PlayerID) (protocol.UnitState, bool) {
	for _, u := range s.Units {
		if u.Owner == player && u.Def == defs.Commander && u.Body != 0 {
			return u, true
		}
	}
	return protocol.UnitState{}, false
}

// FocusOwnCommander centers the camera on the local player's commander and
// selects it (G13). With sel false (AI-vs-AI spectating) it only centers, on
// player 1's commander, and selects nothing. G12's landing calls this too.
//
// During the landing phase there is no commander yet: it centers on the
// player's landing zone, and noteLanding calls it again afterwards.
func (a *App) FocusOwnCommander(sel bool) {
	if a.curr.Landing.On {
		a.focusZone()
		return
	}
	u, ok := findCommander(a.curr, localPlayer)
	if !ok {
		return
	}
	if u.Body != a.focus {
		a.setFocus(u.Body)
	}
	a.cam.Dir = vec(u.Pos.Norm())
	a.cam.orthonormalize()
	if sel {
		a.input.sel = selection{u.ID}
	}
}
