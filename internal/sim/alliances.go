package sim

import (
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Alliances made during a match (Config.Alliances), as in Titans' free-for-all: two players
// who both want to (CmdAlly) are allies as if they were on one team, until one of them
// doesn't any more; that ends it for both. An alliance is between two: whoever is allied with
// both of two enemies stays out of it. Teams from the start of the match don't change, so
// there are none of these in a match with teams.
//
// Who is allied is a bit for each player, in Player.pacts and in each of their units,
// which are asked all the time (Unit.foe).

// ally handles CmdAlly.
func (w *World) ally(c protocol.Command) {
	p, q := w.player(c.Player), w.player(protocol.PlayerID(min(c.Target, 255)))
	if !w.cfg.Alliances || p == nil || q == nil || p == q || !p.Alive || !q.Alive {
		return
	}
	mine, theirs := uint64(1)<<p.ID, uint64(1)<<q.ID
	switch {
	case c.Count <= 0 && p.pacts&theirs != 0:
		p.pacts, q.pacts = p.pacts&^theirs, q.pacts&^mine
	case c.Count <= 0: // takes an offer back, or says no to one
		p.offers, q.offers = p.offers&^theirs, q.offers&^mine
		return
	case p.pacts&theirs != 0:
		return
	case q.offers&mine == 0:
		p.offers |= theirs
		return
	default:
		p.offers, q.offers = p.offers&^theirs, q.offers&^mine
		p.pacts, q.pacts = p.pacts|theirs, q.pacts|mine
		w.forgetOf(p.ID, q.ID)
		w.forgetOf(q.ID, p.ID)
		w.inDoubt = true // it can be that nobody is left to fight (updateGameOver)
	}
	for _, u := range w.Units {
		switch u.Owner {
		case p.ID:
			u.pacts = p.pacts
		case q.ID:
			u.pacts = q.pacts
		}
	}
	w.gatesKnown = false // each other's teleporters are open now, or closed
}

// pacts are who p is allied with by an alliance.
func (w *World) pacts(p protocol.PlayerID) uint64 {
	if q := w.player(p); q != nil {
		return q.pacts
	}
	return 0
}

// pact reports whether a and b have an alliance.
func (w *World) pact(a, b protocol.PlayerID) bool {
	i := int(a) - 1
	return i >= 0 && i < len(w.Players) && w.Players[i].pacts&(1<<b) != 0
}

// forgetOf takes owner's buildings out of player's memory: they see the real ones now.
func (w *World) forgetOf(player, owner protocol.PlayerID) {
	if i := int(player) - 1; i < len(w.ghosts) {
		w.ghosts[i] = slices.DeleteFunc(w.ghosts[i], func(g ghost) bool { return g.st.Owner == owner })
	}
}

// pactState fills in what viewer may know of p's alliances: their own, who has offered them one and whom they
// have. Nobody is told of other players' alliances before the match is over.
func (w *World) pactState(s *protocol.PlayerState, p *Player, viewer protocol.PlayerID) {
	if !w.cfg.Alliances || viewer != 0 && viewer != p.ID && !w.gameOver {
		return
	}
	s.Allies, s.Offers = p.pacts, p.offers
	for i := range w.Players {
		if w.Players[i].offers&(1<<p.ID) != 0 {
			s.Asked |= 1 << w.Players[i].ID
		}
	}
}
