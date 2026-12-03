package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// gameOverBanner is what the game-over overlay shows for one player.
type gameOverBanner struct {
	title string // "VICTORY", "DEFEAT" or "DRAW"
	sub   string // detail line
	col   rl.Color
}

// gameOverFor decides the overlay for player me from snapshot data only. ok is
// false while there is nothing to show (the game is on and me is alive). A
// player eliminated while others still fight (3+ players) sees DEFEAT before
// the game is over.
func gameOverFor(s protocol.Snapshot, me protocol.PlayerID) (b gameOverBanner, ok bool) {
	p, found := findPlayer(s, me)
	switch {
	case s.GameOver && s.Winner == 0:
		return gameOverBanner{"DRAW", "both commanders were destroyed", rl.NewColor(230, 200, 90, 255)}, true
	case s.GameOver && s.Winner == me:
		return gameOverBanner{"VICTORY", "the enemy commander was destroyed", rl.NewColor(110, 220, 120, 255)}, true
	case s.GameOver:
		return gameOverBanner{"DEFEAT", fmt.Sprintf("your commander was destroyed - player %d wins", s.Winner), rl.NewColor(235, 85, 70, 255)}, true
	case found && !p.Alive:
		return gameOverBanner{"DEFEAT", "your commander was destroyed", rl.NewColor(235, 85, 70, 255)}, true
	}
	return gameOverBanner{}, false
}

// spectating reports whether player me can no longer play: the game is over,
// or me was eliminated while others fight on. The client then sends no
// commands, hides the build menu and placement ghost, and only the camera,
// Esc (quit) and Enter (restart, when available) still respond.
func spectating(s protocol.Snapshot, me protocol.PlayerID) bool {
	_, ok := gameOverFor(s, me)
	return ok
}

// spectatorAction is what a key does while spectating.
type spectatorAction uint8

const (
	specNone spectatorAction = iota
	specQuit
	specRestart
)

// spectatorKey maps a key (keyRune value) to its spectator action. Restart
// uses Enter rather than a letter: every letter is reserved for hotkeys and
// R is already the factories' "raider" key. canRestart is false when the
// game was started without a restart hook.
func spectatorKey(key rune, canRestart bool) spectatorAction {
	switch {
	case key == keyEsc:
		return specQuit
	case key == keyEnter && canRestart:
		return specRestart
	}
	return specNone
}

// gameOverHint is the key help line under the game-over banner.
func gameOverHint(canRestart bool) string {
	if canRestart {
		return "Enter to restart   Esc to quit   arrows / middle-drag / scroll: look around"
	}
	return "Esc to quit   arrows / middle-drag / scroll: look around"
}

// enterSpectator drops everything that could still issue orders: the
// selection, menus, placement and attack-move.
func (in *inputState) enterSpectator() {
	in.sel = in.sel[:0]
	in.dragging, in.attackMode = false, false
	in.menuOpen, in.placing, in.placeShown = false, "", false
	in.roles = roles{}
	in.buildRows, in.factoryRows = in.buildRows[:0], in.factoryRows[:0]
}

// drawGameOver draws the game-over overlay for the local player on top of
// everything else. Esc quits; Enter restarts when Config.Restart is set.
func (a *App) drawGameOver() {
	b, ok := gameOverFor(a.curr, localPlayer)
	if !ok {
		return
	}
	sw, sh := rl.GetScreenWidth(), rl.GetScreenHeight()
	rl.DrawRectangle(0, 0, int32(sw), int32(sh), rl.NewColor(0, 0, 0, 120))
	bandH := int32(170)
	bandY := int32(sh)/2 - bandH/2
	rl.DrawRectangle(0, bandY, int32(sw), bandH, rl.NewColor(10, 12, 22, 220))
	rl.DrawRectangle(0, bandY, int32(sw), 3, b.col)
	rl.DrawRectangle(0, bandY+bandH-3, int32(sw), 3, b.col)
	center := func(text string, y, size int32, col rl.Color) {
		rl.DrawText(text, int32(sw)/2-rl.MeasureText(text, size)/2, y, size, col)
	}
	center(b.title, bandY+22, 72, b.col)
	center(b.sub, bandY+104, 22, rl.RayWhite)
	center(gameOverHint(a.cfg.Restart != nil), bandY+134, 18, rl.Gray)
}
