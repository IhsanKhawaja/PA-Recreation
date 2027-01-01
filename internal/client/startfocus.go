package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// findCommander returns player's commander (the lowest ID if there are
// several, but this player's own in a shared army while there is one) in s. G13.
func findCommander(s protocol.Snapshot, player protocol.PlayerID) (protocol.UnitState, bool) {
	if p, ok := findPlayer(s, player); ok && player == localPlayer && localSeat < len(p.Commanders) {
		if u := unitWith(s.Units, p.Commanders[localSeat]); u != nil && u.Body != 0 {
			return *u, true
		}
	}
	for _, u := range s.Units {
		if u.Owner == player && u.Def == commanderDef && u.Body != 0 {
			return u, true
		}
	}
	return protocol.UnitState{}, false
}

// startView is the view a match begins with: over the own commander, or the
// landing zone, with north up. Screenshots and timed runs hold their own.
func (a *App) startView(sel bool) {
	a.FocusOwnCommander(sel)
	if a.cfg.ScreenshotPath == "" && a.cfg.Perf == nil {
		a.cam.Upright()
	}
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
	a.lookAt(u.Pos)
	if sel {
		a.input.sel = selection{u.ID}
	}
}
