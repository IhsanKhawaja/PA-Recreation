package client

import (
	"fmt"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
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
// the game is over. s.Tick is when the match, or their part in it, ended. The team of the last commander standing wins, whoever of it
// is still there.
func gameOverFor(s protocol.Snapshot, me protocol.PlayerID) (b gameOverBanner, ok bool) {
	if onlooker {
		return onlookerSees(s)
	}
	p, found := findPlayer(s, me)
	draw, won := "Both commanders were destroyed", "The enemy commander was destroyed"
	if len(s.Players) > 2 {
		draw, won = "No commander survived", "Every enemy commander was destroyed"
	}
	last, _ := findPlayer(s, s.Winner)
	sameTeam := found && (p.Team != 0 && p.Team == last.Team || s.Winner != 0 && allied(me, s.Winner))
	if on := brokeWith(&s, s.Tick); on != "" { // planetbreak.go
		draw, won = on+" broke apart with both commanders", on+" broke apart with the enemy commander"
		if len(s.Players) > 2 {
			draw, won = on+" broke apart with the last commanders", on+" broke apart with the last enemy commander"
		}
	}
	for _, p := range s.Players { // the winners lost nobody
		if p.Fell != 0 && s.GameOver {
			won = "Every enemy team lost a commander"
			if sides(&s) == 2 {
				won = "The enemy team lost a commander"
			}
		}
	}
	after := ""
	if s.Tick > 0 {
		after = " after " + clockText(s.Tick)
	}
	draw, won = draw+after, won+after
	who, lost := winner(s.Winner), "Your commander was destroyed"
	if last.Team != 0 {
		who = fmt.Sprintf("team %d", last.Team)
	}
	if on := brokeWith(&s, s.Tick); on != "" {
		lost = on + " broke apart with your commander"
	}
	if alliesOf(&s, me) {
		won, lost = "Your team won: "+strings.ToLower(won[:1])+won[1:], "Your team lost its commanders"
	}
	if s.Alliances && sameTeam && s.Winner != 0 && alliesOf(&s, me) {
		won = "Only you and your allies are left" + after
	}
	own := "Your commander was destroyed"
	if p, _ := findPlayer(s, me); len(p.Commanders) > 1 { // shared.go
		if own = "Your army's last commander was destroyed"; kingsLeft(&p) > 0 {
			own = "Sudden death: your army lost a commander"
		}
		if !alliesOf(&s, me) {
			lost = own
		}
	}
	if sudden := suddenEnd(&s, me); sudden != "" {
		own, lost = sudden, sudden
	}
	switch {
	case s.GameOver && s.Winner == 0:
		return gameOverBanner{"DRAW", draw, rl.NewColor(230, 200, 90, 255)}, true
	case s.GameOver && (s.Winner == me || sameTeam):
		return gameOverBanner{"VICTORY", won, rl.NewColor(110, 220, 120, 255)}, true
	case s.GameOver:
		return gameOverBanner{"DEFEAT", lost + " - " + who + " wins" + after, rl.NewColor(235, 85, 70, 255)}, true
	case found && !p.Alive && fightOn(s, me) != "":
		return gameOverBanner{"YOU ARE OUT", own + after + ". " + fightOn(s, me), rl.NewColor(230, 200, 90, 255)}, true
	case found && !p.Alive:
		return gameOverBanner{"DEFEAT", own + after, rl.NewColor(235, 85, 70, 255)}, true
	}
	return gameOverBanner{}, false
}

// onlookerSees is the end for somebody who watches other people play: who won, once that is decided.
func onlookerSees(s protocol.Snapshot) (b gameOverBanner, ok bool) {
	b = gameOverBanner{"DRAW", "Nobody is left", rl.NewColor(230, 200, 90, 255)}
	if s.Tick > 0 {
		b.sub += " after " + clockText(s.Tick)
	}
	if w, found := findPlayer(s, s.Winner); found {
		b = gameOverBanner{strings.ToUpper(playerName(w.ID)) + " WINS", "The match took " + clockText(s.Tick), rl.NewColor(110, 220, 120, 255)}
		if w.Team != 0 {
			b.title = fmt.Sprintf("TEAM %d WINS", w.Team)
		}
	}
	return b, s.GameOver
}

// fightOn says who of me's team is still in the match, "" for nobody: their win is
// me's too.
func fightOn(s protocol.Snapshot, me protocol.PlayerID) string {
	var who []string
	for _, p := range s.Players {
		if p.ID != me && p.Alive && allied(p.ID, me) {
			who = append(who, playerName(p.ID))
		}
	}
	switch len(who) {
	case 0:
		return ""
	case 1:
		return who[0] + " fights on"
	case 2:
		return who[0] + " and " + who[1] + " fight on"
	}
	return fmt.Sprintf("%d allies fight on", len(who))
}

// winner is a player's name inside a sentence.
func winner(id protocol.PlayerID) string {
	if n := playerNames[id]; n != "" {
		return n
	}
	return fmt.Sprintf("player %d", id)
}

// gameOverBand is the height of the game-over band, centered on the screen, of a match of
// so many players.
// The "Return to menu" button (drawReturnToMenu) sits just below it.
func gameOverBand(players int) int32 { return 172 + 18*int32(max(killRows(players)-2, 0)) }

// killEntry is one player's part of the game-over kill tally (T15).
type killEntry struct {
	text string // e.g. "Player 2: 45 kills"
	col  rl.Color
}

// gameOverKills lists every player's kills (PlayerState.Kills) in snapshot
// order, each in its team color.
func gameOverKills(s protocol.Snapshot) []killEntry {
	out := make([]killEntry, 0, len(s.Players))
	for _, p := range s.Players {
		noun := "kills"
		if p.Kills == 1 {
			noun = "kill"
		}
		out = append(out, killEntry{
			text: fmt.Sprintf("%s: %d %s", sideName(&s, p.ID), p.Kills, noun),
			col:  teamColors[int(p.ID)%len(teamColors)],
		})
	}
	return out
}

// spectating reports whether player me can not play: it is a saved match being
// watched, the game is over, or me was eliminated while others fight on. The client then sends no
// commands, hides the build menu and placement ghost, and only the camera,
// Esc (pause menu) and Enter (restart, when available) still respond.
func spectating(s protocol.Snapshot, me protocol.PlayerID) bool {
	if watching {
		return true
	}
	_, ok := gameOverFor(s, me)
	return ok
}

// spectatorAction is what a key does while spectating.
type spectatorAction uint8

const (
	specNone spectatorAction = iota
	specRestart
)

// spectatorKey maps the actions bound to a pressed key to its spectator
// action. Restart is ActConfirm (Enter by default) rather than a letter:
// every letter is reserved for hotkeys and R is already the factories'
// "raider" key. canRestart is false when the game was started without a
// restart hook. Esc is not here: it opens the pause menu (U1), which also
// has Restart Match and Quit to Desktop.
func spectatorKey(acts []Action, canRestart bool) spectatorAction {
	if canRestart && slices.Contains(acts, ActConfirm) {
		return specRestart
	}
	return specNone
}

// enterSpectator drops everything that could still issue orders: the
// selection, menus, placement and attack-move.
func (in *inputState) enterSpectator() {
	in.sel = in.sel[:0]
	in.dragging = false
	in.dropLine()
	in.setMode(modeNone)
	in.del.cancel()
	in.menuOpen, in.placing, in.placeShown, in.build = false, "", false, buildDrag{}
	in.roles = roles{}
	in.buildRows, in.buildHeads, in.factoryRows = in.buildRows[:0], nil, in.factoryRows[:0]
	in.selGroups, in.selRows = in.selGroups[:0], in.selRows[:0]
	in.tabRows, in.cmdRows, in.pods = in.tabRows[:0], in.cmdRows[:0], in.pods[:0]
	in.solid = in.solid[:0]
}

// overWait is how many seconds the end of a match can be watched, the last
// commander going up above all, before its panel covers it.
const overWait = 4.0

// outFor is how long the panel of a player who is out stays while the others play on:
// then they can be watched, with a line in the corner that says so.
const outFor = 12.0

// noteOver counts them, and notes when the match was decided: the world runs on.
func (a *App) noteOver(dt float64) {
	if !a.curr.GameOver {
		a.overAt = 0
	} else if a.overAt == 0 || a.curr.Tick < a.overAt { // a recording can go back
		a.overAt, a.overFor = a.curr.Tick, 0 // who was out already sees the end like the others
	}
	if _, ok := gameOverFor(a.curr, localPlayer); !ok {
		a.overFor, a.outAt = 0, 0
		if !a.replay.over(a.curr.Tick) {
			a.graphsOn = false
		}
		return
	}
	if a.outAt == 0 || a.curr.Tick < a.outAt {
		a.outAt = a.curr.Tick
	}
	a.overFor += dt
}

// overShown reports whether the panel is there.
func (a *App) overShown() bool {
	if !a.curr.GameOver && a.overFor >= overWait+outFor {
		return false
	}
	return a.overFor >= overWait || a.cfg.ScreenshotPath != "" && a.cfg.RecordDir == ""
}

// verdict is gameOverFor of this match for the local player, with the time it
// ended, for them or for all. An opponent who left lost no commander in a fight, so it says that.
func (a *App) verdict() (gameOverBanner, bool) {
	end := a.curr
	if end.Tick = a.overAt; !end.GameOver {
		end.Tick = a.outAt // they are out, and the others play on
	}
	b, ok := gameOverFor(end, localPlayer)
	if s := a.net; s != nil && s.left != "" && ok && len(end.Players) == 2 && (onlooker || end.Winner == localPlayer) {
		b.sub = s.left + " left the match after " + clockText(end.Tick)
	}
	return a.warVerdict(b, end.Tick), ok
}

// drawGameOver draws the game-over overlay for the local player on top of
// everything else. Enter restarts when Config.Restart is set; Esc opens the
// pause menu.
func (a *App) drawGameOver() {
	b, ok := a.verdict()
	if !ok || !a.overShown() || a.graphsUp() {
		return
	}
	sw, sh := int(winW()), int(winH())
	in := (a.overFor - overWait) / hudInTime
	fillBox(0, 0, int32(sw)+1, int32(sh)+1, rl.NewColor(0, 0, 0, uint8(120*mathx.Clamp(in, 0, 1))))
	a.comingIn(in, 0, -700, func() { a.drawVerdict(b, sw, sh) })
}

// drawVerdict draws its panel.
func (a *App) drawVerdict(b gameOverBanner, sw, sh int) {
	bandH := gameOverBand(len(a.curr.Players))
	bandY := int32(sh)/2 - bandH/2
	mid := float64(sw) / 2
	band := boxAt(-80, float64(bandY)-14, float64(sw)+160, float64(bandH)+28)
	drawGlass(glass{soft: 60, inset: 40, fill: 226, tint: glassInk}, band, rl.White)
	// A line over it and one under it, bent toward the middle like the one over the match.
	for _, up := range []float64{1, -1} {
		var pts [33]rl.Vector2
		for i := range pts {
			t := float64(i)/16 - 1
			y := pickF(up > 0, band.Min.Y+4, band.Max.Y-4)
			pts[i] = rl.NewVector2(float32(mid+t*430), float32(y+up*10*(1-t*t)))
		}
		fade := func(i int) float32 { t := float32(i)/16 - 1; return min(1, (1-t*t)*2.5) }
		softLine(pts[:], 9, rl.Fade(b.col, 0.22), fade)
		softLine(pts[:], 2.4, mixColor(b.col, rl.White, 0.2), fade)
	}
	center := func(f face, text string, y, size int32, col rl.Color) {
		textMid(f, text, int32(mid), y+2, size, rl.NewColor(0, 0, 0, 190))
		textMid(f, text, int32(mid), y, size, col)
	}
	center(faceBold, strings.ToUpper(b.title), bandY+20, 72, mixColor(b.col, rl.White, 0.25))
	center(faceBody, b.sub, bandY+104, 22, rl.RayWhite)
	kills := gameOverKills(a.curr)
	if rows := killRows(len(kills)); rows == 1 {
		drawKillTally(kills, int32(mid), bandY+136, 20)
	} else if len(kills) > 8 { // in columns, and lighter: some of the colors are dark
		per, wide := (len(kills)+rows-1)/rows, int32(0)
		for _, k := range kills {
			wide = max(wide, measureText(k.text, 15)+34)
		}
		for i, k := range kills {
			x := int32(mid) - int32(per)*wide/2 + 17 + int32(i%per)*wide
			drawText(k.text, x, bandY+130+int32(i/per)*18, 15, mixColor(k.col, rl.White, 0.35))
		}
	} else {
		for i := range rows {
			drawKillTally(kills[i*len(kills)/rows:(i+1)*len(kills)/rows], int32(mid), bandY+130+int32(i)*18, 15)
		}
	}
}

// killRows is how many lines the kills of players take: four fit on one, six when there are
// more than eight players.
func killRows(players int) int {
	if players > 8 {
		return (players + 5) / 6
	}
	return max(1, (players+3)/4)
}

// drawKillTally draws the entries on one line centered on cx, a fixed gap
// apart.
func drawKillTally(entries []killEntry, cx, y, size int32) {
	const gap = 48
	total := int32(0)
	for i, e := range entries {
		if i > 0 {
			total += gap
		}
		total += measureText(e.text, size)
	}
	x := cx - total/2
	for _, e := range entries {
		drawText(e.text, x, y, size, e.col)
		x += measureText(e.text, size) + gap
	}
}
