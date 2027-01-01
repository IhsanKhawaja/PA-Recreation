package sim

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// The two rules a match can add, from the lobby of Titans:
//   - Bounty (Config.Bounty): whoever destroys another player's commander makes
//     that much more metal and energy for the rest of the match, for each one.
//     It is added to their income (Config.Income): with 0.25 two of them are
//     half as much again. If no enemy did it (somebody gave up, or their own
//     blast got them), it goes to the enemy who last damaged anything of theirs.
//     Whoever is out by then gets nothing, and allies earn nothing from each other.
//     A shared army (shared.go) has to lose its last one.
//   - Sudden death (Config.SuddenDeath): a team, or a shared army, is out in the tick in which one
//     of its commanders dies. Nobody destroyed the others' commanders, so their
//     bounties go to whoever last damaged something of theirs.

// noteFoe remembers who last damaged something of owner's.
func (w *World) noteFoe(owner, by protocol.PlayerID) {
	if w.cfg.Bounty > 0 && by != 0 && !w.allied(owner, by) {
		if p := w.player(owner); p != nil {
			p.lastFoe = by
		}
	}
}

// noteSlayer remembers who destroyed u, if it is a commander: it is gone by the
// time updateGameOver asks.
func (w *World) noteSlayer(u *Unit) {
	if w.cfg.Bounty > 0 {
		if p := w.player(u.Owner); p != nil && p.rules(u.ID) {
			p.slayer = u.combat.killedBy
		}
	}
}

// suddenDeath adds the allies of those in out, who are out too with that rule.
func (w *World) suddenDeath(out []protocol.PlayerID) []protocol.PlayerID {
	if !w.cfg.SuddenDeath {
		return out
	}
	for _, id := range out { // those who are out because of a commander of their own
		for i := range w.Players {
			if p := &w.Players[i]; p.Alive && w.allied(id, p.ID) {
				p.Alive, p.fell = false, id
				out = append(out, p.ID)
			}
		}
	}
	return out
}

// payBounties gives the bounties for those in out.
func (w *World) payBounties(out []protocol.PlayerID) {
	if w.cfg.Bounty <= 0 {
		return
	}
	for _, id := range out {
		p := w.player(id)
		by := p.slayer
		if by == 0 || w.allied(by, id) {
			by = p.lastFoe
		}
		if q := w.player(by); q != nil && q.Alive {
			q.bounty += w.cfg.Bounty
		}
	}
}
