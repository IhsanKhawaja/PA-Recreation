package main

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// A match of the war played again from its plan is the same match, whoever looks
// at it: that is what a saved one is.
func TestWarMatchAgain(t *testing.T) {
	type hasher interface{ Hash() uint64 }
	p := war.Plan{Mission: 4, Level: 2, Picks: []string{"vanguard", "barrels", "ally", "wings"}}
	run := func(s client.Sim) uint64 {
		for range 1500 {
			s.Step(nil)
		}
		return s.(hasher).Hash()
	}
	g, td := warMatch(p, true)
	info := g.(client.WarSim).War()
	if len(td) != 1 || len(info.Targets) != 1 || info.Plan.Mission != 4 || len(info.Catalog) == 0 {
		t.Errorf("it says %d bodies, %+v", len(td), info.Targets)
	}
	played := run(g)
	again, _ := matchAgain(client.GameSetup{War: &p}, nil, true, true)
	if got := run(again); got != played || got == 0 {
		t.Errorf("played again it is %016x, was %016x", got, played)
	}
	if v := again.Snapshot().Viewer; v != 0 {
		t.Error("watched with player", v, "'s eyes")
	}
}
