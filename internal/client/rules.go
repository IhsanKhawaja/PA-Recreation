package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The rules that a match can add (sim/rules.go, sim/sandbox.go), all from the lobby of Titans, and
// what the players see of them. GameSetup.Rules is an index into matchRules; 0, the
// usual match, is what the matches saved before there were any have.

// matchRule is one choice.
type matchRule struct {
	name    string
	says    string // what it does
	bounty  bool
	sudden  bool
	sandbox bool
	pacts   bool
}

var matchRules = []matchRule{
	{"Normal", "", false, false, false, false},
	{"Bounty", "Destroy a commander: 25% more income", true, false, false, false},
	{"Sudden death", "One commander dies, the whole team is out", false, true, false, false},
	{"Both", "Bounty and sudden death", true, true, false, false},
	{"Sandbox", "Place any unit, for any side, for free", false, false, true, false},
	{"Alliances", "Free for all: make and end alliances", false, false, false, true}, // the last: the setup screen leaves it out, since computers make none
}

// ruleNames are the choices there are, with other people or without.
func ruleNames(online bool) (out []string) {
	for _, r := range matchRules {
		if online || !r.pacts {
			out = append(out, r.name)
		}
	}
	return out
}

// bountyShare is what a commander is worth: what Titans' lobby begins with.
const bountyShare = 0.25

// RuleValues are the match's rules for sim.Config: Bounty, SuddenDeath and Sandbox.
func (st GameSetup) RuleValues() (bounty float64, sudden, sandbox bool) {
	r := matchRules[st.Rules]
	if r.bounty {
		bounty = bountyShare
	}
	return bounty, r.sudden, r.sandbox
}

// Alliances is the same for sim.Config.Alliances.
func (st GameSetup) Alliances() bool { return matchRules[st.Rules].pacts }

// rulesHint says what the rule r does with st's teams.
func (st *GameSetup) rulesHint(r int) string {
	var on [maxTeams + 1]int
	shared := false
	for i, k := range st.Slots {
		if t := st.Teams[i]; k != SlotEmpty && t != 0 {
			on[t]++
			shared = shared || on[t] > 1
		}
	}
	if matchRules[r].pacts && shared {
		return "Alliances need a free for all"
	}
	if m := matchRules[r]; m.sudden && !shared {
		return "Sudden death needs teams of two or more"
	}
	return matchRules[r].says
}

// bountyText is a player's bounties beside their name, "" for none.
func bountyText(b float64) string {
	if b <= 0 {
		return ""
	}
	return fmt.Sprintf("+%.0f%%", math.Round(b*100))
}

// bounties raises who has earned one since prev, while the match goes on.
func bounties(prev, curr *protocol.Snapshot, me protocol.PlayerID, raise func(alertKind, string, protocol.UnitState)) {
	if curr.GameOver {
		return
	}
	for i, p := range curr.Players {
		if i >= len(prev.Players) || prev.Players[i].ID != p.ID || p.Bounty <= prev.Players[i].Bounty {
			continue
		}
		who := playerName(p.ID) + " makes"
		if p.ID == me && playerKinds[me] == "" { // else a computer plays that side
			who = "you make"
		}
		raise(alertBounty, fmt.Sprintf("Bounty: %s %.0f%% more", who, math.Round(p.Bounty*100)), protocol.UnitState{})
	}
}

// tookAlong reports whether somebody went out of the match with id's commander, by
// sudden death.
func tookAlong(s *protocol.Snapshot, id protocol.PlayerID) bool {
	for _, p := range s.Players {
		if p.Fell == id && id != 0 {
			return true
		}
	}
	return false
}

// suddenEnd is how sudden death took me out of the match, "" if it didn't.
func suddenEnd(s *protocol.Snapshot, me protocol.PlayerID) string {
	p, _ := findPlayer(*s, me)
	switch {
	case p.Fell != 0:
		who := strings.Replace(allyName(s, p.Fell, me), "Your ally", "your ally", 1)
		return "Sudden death: " + who + "'s commander was destroyed"
	case tookAlong(s, me):
		return "Sudden death: your commander was destroyed"
	}
	return ""
}

// rulesSay is what the choice under the cursor does, while the reader looks at its list, or "".
func (u *setupUI) rulesSay(st *GameSetup) string {
	open := u.openDropdown()
	for i := range u.teams.styles {
		switch open {
		case nil:
		case &u.teams.styles[i]:
			return aiStyles[open.Cursor].says
		case &u.teams.levels[i]:
			if at := open.Cursor - (len(open.Options) - len(levelOrder)); at >= 0 { // the first list has You, too
				return aiLevels[levelOrder[at]].says
			}
		}
	}
	switch {
	case open == &u.rules:
		return st.rulesHint(u.rules.Cursor)
	case open == &u.limit:
		return defs.Limits[u.limit.Cursor].Says
	case open == nil && u.teams.seats.count() > manyPlayers && wHot(u.teams.count.R):
		if u.lobby != nil {
			return "With more than 16 players everybody needs a fast computer"
		}
		return "More than 16 players need a fast computer"
	case open == nil && (u.lobby == nil && u.focus.Cur == suLimit || wHot(u.limitRow)):
		return defs.Limits[st.Limit].Says
	case open == nil && (u.lobby == nil && u.focus.Cur == suRules || wHot(u.rulesRow)): // in the lobby who is ready matters more
		return st.rulesHint(st.Rules)
	}
	return ""
}

// sides is how many sides there are in s: teams, and players without one.
func sides(s *protocol.Snapshot) int {
	n := 0
	for i, p := range s.Players {
		if p.Team == 0 || !slices.ContainsFunc(s.Players[:i], func(q protocol.PlayerState) bool { return q.Team == p.Team }) {
			n++
		}
	}
	return n
}
