package main

import (
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A match against computer players, played again from only the person's orders,
// is the same match: that is what a saved one is (client/saves.go).
func TestMatchAgain(t *testing.T) {
	st := testSetup(client.SlotYou, client.SlotAI)
	st.SetSlot(2, client.SlotAI)
	st.Teams = [client.MaxSlots]uint8{1, 1, 2}
	type hasher interface{ Hash() uint64 }
	run := func(s client.Sim) (hash uint64) {
		for i := range 1500 + sim.LandingCountdown + sim.LandingDrop {
			var orders []protocol.Command
			if i%200 == 199 {
				for _, u := range s.Snapshot().Units {
					if u.Owner == 1 && u.Def == defs.Commander {
						to := u.Pos
						to.X += 10
						orders = append(orders, protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: u.Body, Pos: to})
					}
				}
			}
			s.Step(orders)
		}
		return s.(hasher).Hash()
	}
	_, g, _ := newMatch(setupConfig(st, true), true)
	mine := playerView(g, true)
	played := run(mine)
	again, _ := matchAgain(st, nil, true, true)
	if got := run(again); got != played || got == 0 {
		t.Errorf("played again it is %016x, was %016x", got, played)
	}
	was, is := g.Snapshot().History, again.Snapshot().History // for the graphs after it
	if len(is) != 3 || len(is[0].Points) < 10 || !reflect.DeepEqual(was, is) {
		t.Errorf("the graphs differ: %d and %d players", len(was), len(is))
	}
	if mine.Snapshot().History != nil {
		t.Error("a player sees everybody's numbers while the match runs")
	}
	if v := again.Snapshot().Viewer; v != 0 {
		t.Error("watched with player", v, "'s eyes")
	}
}
