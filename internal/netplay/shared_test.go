package netplay

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestArmies(t *testing.T) {
	people := func(ai ...int) []Player {
		ps := make([]Player, 5)
		for i := range ps {
			ps[i] = Player{ID: protocol.PlayerID(i + 1), Name: "x", Slot: i, AI: slices.Contains(ai, i)}
		}
		return ps
	}
	for _, c := range []struct {
		share []uint8
		ai    []int
		want  []protocol.PlayerID
		seats []int
		n     int
	}{
		{nil, nil, []protocol.PlayerID{1, 2, 3, 4, 5}, []int{0, 0, 0, 0, 0}, 5},
		{[]uint8{1, 2, 3, 0, 0}, nil, []protocol.PlayerID{1, 2, 3, 4, 5}, []int{0, 0, 0, 0, 0}, 5},
		{[]uint8{1, 2, 1, 2, 0}, nil, []protocol.PlayerID{1, 2, 1, 2, 3}, []int{0, 0, 1, 1, 0}, 3},
		{[]uint8{1, 1, 1, 0, 0}, nil, []protocol.PlayerID{1, 1, 1, 2, 3}, []int{0, 1, 2, 0, 0}, 3},
		{[]uint8{0, 3, 3, 3, 3}, []int{2}, []protocol.PlayerID{1, 2, 3, 2, 2}, []int{0, 0, 0, 1, 2}, 3}, // the computer has its own
	} {
		ps := people(c.ai...)
		armies(ps, c.share)
		s := Start{Players: ps, You: 1}
		if err := s.Check(); err != nil {
			t.Errorf("%v: %v", c.share, err)
		}
		for i, p := range ps {
			if a, n := ArmyOf(ps, p.ID), SeatOf(ps, p.ID); a != c.want[i] || n != c.seats[i] {
				t.Errorf("%v: player %d has army %d, seat %d, want %d, %d", c.share, p.ID, a, n, c.want[i], c.seats[i])
			}
		}
		if n := len(Armies(ps)); n != c.n {
			t.Errorf("%v: %d armies, want %d", c.share, n, c.n)
		}
	}
	for _, bad := range [][]protocol.PlayerID{{1, 1, 1, 1, 1}, {2, 1, 1, 1, 1}, {1, 3, 2, 2, 2}, {1, 0, 2, 2, 2}, {1, 1, 2, 3, 9}} {
		ps := people()
		for i := range ps {
			ps[i].Army = bad[i]
		}
		if s := (Start{Players: ps, You: 1}); s.Check() == nil {
			t.Errorf("armies %v are all right", bad)
		}
	}
	ps := people(1)
	for i, a := range []protocol.PlayerID{1, 2, 2, 3, 3} {
		ps[i].Army = a
	}
	if s := (Start{Players: ps, You: 1}); s.Check() == nil {
		t.Error("a computer shares an army")
	}
}
