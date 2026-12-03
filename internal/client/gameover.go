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

// drawGameOver draws the game-over overlay for the local player on top of
// everything else. Esc (nothing left to cancel) quits, as everywhere.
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
	center("Esc to quit", bandY+134, 18, rl.Gray)
}
