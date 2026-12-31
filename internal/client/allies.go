package client

import (
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What a player hears of the others in a match with teams: an ally who attacks or
// needs help, and who is out of the match. In a practice match an ally beat both
// enemies alone, and nothing on the screen had said so.

const (
	pushLeast = 8     // an ally's fighters that make an attack
	pushNear  = 200.0 // how near something of the enemy's they are then, along the ground
)

// allyCommanderSteps are the shares of an ally's commander's health that are news.
var allyCommanderSteps = [...]float64{0.6, 0.3}

func allyCommanderStep(u *protocol.UnitState) (n int) {
	for _, s := range allyCommanderSteps {
		if u.Health < s*u.MaxHealth {
			n++
		}
	}
	return n
}

// allyName is what to call id, an ally of me's: by name only when there are more.
func allyName(s *protocol.Snapshot, id, me protocol.PlayerID) string {
	n := 0
	for _, p := range s.Players {
		if p.ID != me && allied(p.ID, me) {
			n++
		}
	}
	if n > 1 {
		return playerName(id)
	}
	return "Your ally"
}

// sideName is a player's name, and in a match with teams which side they are on.
func sideName(s *protocol.Snapshot, id protocol.PlayerID) string {
	switch {
	case id == localPlayer || id == 0 || onlooker || !hasAllies(s):
		return playerName(id)
	case allied(id, localPlayer):
		return playerName(id) + ", ally"
	}
	return playerName(id) + ", enemy"
}

// allyHit is the news when u, an ally's, p in the snapshot before, has lost health.
func allyHit(s *protocol.Snapshot, p, u *protocol.UnitState, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) (k alertKind, text string, ok bool) {
	switch {
	case u.Def == commanderDef:
		if allyCommanderStep(u) == allyCommanderStep(p) {
			return 0, "", false
		}
		return alertAllyCommander, fmt.Sprintf("%s's commander at %.0f%% under attack", allyName(s, u.Owner, me), max(1, math.Floor(100*u.Health/u.MaxHealth))), true
	case catalog[u.Def].Kind == protocol.DefStructure:
		return alertAlly, allyName(s, u.Owner, me) + "'s base under attack", true
	}
	return 0, "", false
}

// outOf raises who is out of the match since prev, while it goes on.
func outOf(prev, curr *protocol.Snapshot, me protocol.PlayerID, raise func(alertKind, string, protocol.UnitState)) {
	if curr.GameOver {
		return
	}
	for i, p := range curr.Players {
		if p.Alive || p.ID == me || i >= len(prev.Players) || prev.Players[i].ID != p.ID || !prev.Players[i].Alive {
			continue
		}
		if p.Fell != 0 || tookAlong(curr, p.ID) && allied(p.ID, me) {
			continue // sudden death (rules.go): one line for the team, and the reader's own is the end of their match
		}
		var at protocol.UnitState // where it happened, if that was seen
		for j := range prev.Units {
			if u := &prev.Units[j]; u.Owner == p.ID && u.Def == commanderDef {
				at = protocol.UnitState{Body: u.Body, Pos: u.Pos}
			}
		}
		who := playerName(p.ID)
		if allied(p.ID, me) {
			who = allyName(curr, p.ID, me)
		} else if tookAlong(curr, p.ID) {
			who = fmt.Sprintf("all of team %d", p.Team)
		}
		raise(alertOut, "Out of the match: "+who, at)
	}
}

// push is the biggest attack of an ally's in s, and whom it is on.
func push(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) (worst herd, ally, on protocol.PlayerID) {
	for _, p := range s.Players {
		if p.ID == me || !allied(p.ID, me) || !p.Alive {
			continue
		}
		var out []herd
		for i := range s.Units {
			if u := &s.Units[i]; u.Owner == p.ID && fighter(u, catalog) {
				out = gather(out, u.Body, u.Pos)
			}
		}
		for _, h := range out {
			if h.n < pushLeast || h.n <= worst.n {
				continue
			}
			if o := enemyBy(s, me, h, catalog); o != 0 {
				worst, ally, on = h, p.ID, o
			}
		}
	}
	return worst, ally, on
}

// enemyBy is the enemy of me's with a building near h, in sight or remembered, or 0.
func enemyBy(s *protocol.Snapshot, me protocol.PlayerID, h herd, catalog map[protocol.DefID]protocol.DefInfo) protocol.PlayerID {
	b, ok := findBody(*s, h.body)
	if !ok {
		return 0
	}
	dir, far := h.sum.Norm(), math.Cos(math.Min(pushNear/b.Radius, math.Pi))
	near := func(body protocol.BodyID, pos mathx.Vec3) bool { return body == h.body && pos.Norm().Dot(dir) > far }
	for i := range s.Units {
		if u := &s.Units[i]; hostile(u.Owner, me) && (catalog[u.Def].Kind == protocol.DefStructure || u.Def == commanderDef) && near(u.Body, u.Pos) {
			return u.Owner
		}
	}
	for i := range s.Ghosts {
		if g := &s.Ghosts[i]; hostile(g.Owner, me) && near(g.Body, g.Pos) {
			return g.Owner
		}
	}
	return 0
}
