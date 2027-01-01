package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Game over (Phase 2).
//
// Rules:
//   - A player is eliminated (Alive = false) in the tick its commander dies,
//     i.e. when removeDead removes it. Removing a unit any other way
//     (removeUnit, used by tests) is not a death. A shared army (shared.go) goes on while
//     it has a commander.
//   - With sudden death (rules.go) its allies are eliminated with it.
//   - An eliminated player's remaining units and structures are destroyed in
//     the same tick (PA-style: no commander, no army). They are removed with
//     removeDead like any death, in ID order, so references to them are
//     dropped. Nobody is credited with a kill for them (only the commander's
//     killer gets one). Their projectiles in flight are removed in the same
//     tick (T15), so a dead player hits nothing more.
//   - When at most one player, or one team (teams.go), is alive after an
//     elimination, the game is over. The winner is the survivor (of a team, the
//     first), or 0 (draw) if the last commanders
//     died in the same tick. The game only ends because of an elimination,
//     so a one-player sandbox world never "wins" on its own.
//     A shockwave (shockwave.go) takes a moment: while one is still on its way to
//     a surviving commander, nothing is decided, so two that take each other
//     along still end in a draw.
//   - After game over, Step keeps advancing ticks (units finish their orders,
//     projectiles land) but applyCommands ignores every command, including
//     the winner's. The outcome is frozen: a commander killed after game over
//     (e.g. by a shot the loser fired earlier) dies like any unit but
//     eliminates nobody, and nobody's units are destroyed for it.

// updateGameOver runs right after removeDead. dead (removeDead's sorted list
// of this tick's dead) decides which commanders died.
func (w *World) updateGameOver() {
	if w.gameOver {
		return // the outcome is frozen: later commander deaths eliminate nobody
	}
	var out []protocol.PlayerID
	for i := range w.Players {
		p := &w.Players[i]
		if !p.Alive || p.Commander == 0 {
			continue
		}
		if some, all := p.loses(w.deadScratch); all || some && w.cfg.SuddenDeath {
			p.Alive = false
			out = append(out, p.ID)
		} else if some {
			p.slayer = 0 // it isn't over yet
		}
	}
	if len(out) == 0 && !w.inDoubt {
		return
	}
	out = w.suddenDeath(out) // rules.go
	w.payBounties(out)
	if len(out) > 0 {
		w.noteHistory(true) // as it was
	}
	// Destroy what the eliminated players still own, then sweep it up. Their
	// shots in flight vanish too.
	for _, u := range w.Units {
		if slices.Contains(out, u.Owner) {
			u.Health = 0
		}
	}
	w.Projectiles = slices.DeleteFunc(w.Projectiles, func(p Projectile) bool { return slices.Contains(out, p.Owner) })
	w.collapsing = true
	w.removeDead()
	w.collapsing = false

	survivor, over := w.decided()
	w.inDoubt = over && survivor != 0 && w.waveComing()
	if over && !w.inDoubt {
		w.noteHistory(true)
		w.gameOver = true
		w.winner = survivor // 0 when nobody is left: a draw
		w.gameOverTick = w.tick + 1
	}
}

// GameOver reports whether the game has ended, the winner (0 = draw or not
// over) and the tick it ended on (the Tick() right after the deciding Step).
func (w *World) GameOver() (over bool, winner protocol.PlayerID, tick uint64) {
	return w.gameOver, w.winner, w.gameOverTick
}

// countKill credits killer with destroying one of owner's units
// (removeDead). 0 (no killer) and own units count nothing.
func (w *World) countKill(killer, owner protocol.PlayerID) {
	if i := int(killer) - 1; !w.allied(killer, owner) && i >= 0 && i < len(w.Players) && w.Players[i].ID == killer {
		w.Players[i].Kills++
	}
}

// countLoss records that one of owner's units died (removeDead).
func (w *World) countLoss(owner protocol.PlayerID) {
	if i := int(owner) - 1; i >= 0 && i < len(w.Players) && w.Players[i].ID == owner {
		w.Players[i].Lost++
	}
}

// surrender is CmdSurrender: player's commander, or all it has, blows up on the next
// opportunity, which eliminates it like any other way to lose one. Nobody is
// credited with the kill. During the landing phase it waits until the game is
// on, and doesn't keep the others waiting for a choice.
func (w *World) surrender(player protocol.PlayerID) {
	for i := range w.Players {
		p := &w.Players[i]
		if p.ID != player || !p.Alive {
			continue
		}
		if w.landing.on {
			p.quit = true
			for seat := range w.cfg.commanders(i) {
				w.landing.zoneOf(player, seat).chosen = true
			}
			continue
		}
		w.reign(p, func(u *Unit) { u.Health, u.combat.killedBy = 0, 0 })
	}
}

// surrenderLate is for those who gave up during the landing phase.
func (w *World) surrenderLate() {
	for i := range w.Players {
		if p := &w.Players[i]; p.quit {
			p.quit = false
			w.surrender(p.ID)
		}
	}
}
