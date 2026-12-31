package client

import (
	"fmt"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// listOf is the list as text, a line for each row, of players with these teams. Those in
// out are out of the match.
func listOf(teams []uint8, me protocol.PlayerID, out ...protocol.PlayerID) string {
	var s protocol.Snapshot
	for i, t := range teams {
		s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: t, Alive: true})
	}
	for _, id := range out {
		s.Players[id-1].Alive = false
	}
	learnTeams(&s)
	var lines []string
	for _, r := range playerRows(nil, &s, me) {
		if r.head != "" {
			lines = append(lines, fmt.Sprintf("%s %d", r.head, r.side))
			continue
		}
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%d %s %s", r.id, r.name, r.note)))
	}
	return strings.Join(lines, "\n")
}

func TestPlayerRows(t *testing.T) {
	defer func() { playerTeams, playerNames, playerKinds = [MaxSlots + 1]uint8{}, nil, nil }()
	st := defaultSetup()
	st.Slots = [MaxSlots]SlotKind{SlotYou, SlotAI, SlotEmpty, SlotAI}
	st.Levels[3] = easyLevel
	noteKinds(st, nil)
	for _, c := range []struct {
		name  string
		teams []uint8
		me    protocol.PlayerID
		out   []protocol.PlayerID
		want  string
	}{
		{"everybody alone: no heads", []uint8{0, 0, 0}, 1, nil, "1 You\n2 Player 2 Normal AI\n3 Player 3 Easy AI"},
		{"somebody is out", []uint8{0, 0, 0}, 1, []protocol.PlayerID{3}, "1 You\n2 Player 2 Normal AI\n3 Player 3 out"},
		{"two sides, the reader is second", []uint8{1, 2, 2, 1}, 2, nil, "YOUR TEAM 1\n2 You\n3 Player 3 Easy AI\nENEMIES -1\n1 Player 1\n4 Player 4"},
		{"alone against a team", []uint8{1, 2, 2}, 1, nil, "YOUR TEAM 1\n1 You\nENEMIES -1\n2 Player 2 Normal AI\n3 Player 3 Easy AI"},
		{"three teams", []uint8{1, 3, 1, 2, 3}, 3, nil, "YOUR TEAM 1\n3 You\n1 Player 1\nENEMY TEAM 2 -1\n4 Player 4\nENEMY TEAM 3 -1\n2 Player 2 Normal AI\n5 Player 5"},
		{"watching", []uint8{1, 2, 2, 1}, 0, nil, "TEAM 1 0\n1 Player 1\n4 Player 4\nTEAM 2 0\n2 Player 2 Normal AI\n3 Player 3 Easy AI"},
	} {
		if got := listOf(c.teams, c.me, c.out...); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, got, c.want)
		}
	}

	people := []netplay.Player{{ID: 1, Name: "Ann"}, {ID: 2, Name: "Bo", Slot: 1}, {ID: 3, AI: true, Slot: 3}}
	nameOthers(people)
	noteKinds(st, people)
	if got := listOf([]uint8{1, 1, 2}, 2); got != "YOUR TEAM 1\n2 Bo you\n1 Ann\nENEMIES -1\n3 AI 1 Easy AI" {
		t.Error(got)
	}
	s := protocol.Snapshot{Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2}, {ID: 3, Alive: true}}}
	if l := new(playerList); l.count(&s) != "2 OF 3 PLAYERS LEFT" {
		t.Error(l.count(&s))
	}
}

// The alerts are under the list, and with the longest one they still end over the build
// menu in a small window.
func TestListLeavesRoom(t *testing.T) {
	const h = 800
	tallest := infoLine(3) + px(4) + px(listTitle) + 8*px(listRowH) + 4*px(listHeadH)
	alerts := tallest + listGap() + alertMax*px(88)
	if menu := tileRects(15, px(14), h-px(10))[0].Min.Y - px(panelEdge) - px(40); alerts > menu {
		t.Errorf("the alerts end at %.0f, the build menu begins at %.0f", alerts, menu)
	}
}
