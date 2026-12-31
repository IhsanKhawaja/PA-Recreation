package ai

import (
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// The rules of a match (sim/rules.go) change nothing before a commander dies: a match of
// computers with them is the same as one without, and one that sudden death has no say in
// has the same state as well.
func TestRulesChangeNothingBefore(t *testing.T) {
	play := func(bounty float64, sudden bool, teams []uint8) *sim.World {
		cfg := sim.DefaultConfig()
		cfg.Seed, cfg.Freq, cfg.Players, cfg.Teams = 5, 30, 4, teams
		cfg.Bounty, cfg.SuddenDeath = bounty, sudden
		w := sim.New(cfg)
		td, _ := w.Terrain(1)
		var ais []*Player
		for _, p := range w.Players {
			ais = append(ais, New(p.ID, td))
		}
		g := NewDriver(w, ais...)
		for range 4000 {
			g.Step(nil)
		}
		for _, p := range w.Players {
			if !p.Alive {
				t.Fatal("somebody is out already: this says nothing about the rules")
			}
		}
		return w
	}
	teams := []uint8{1, 1, 2, 2}
	off := play(0, false, teams)
	if w := play(0, true, teams); w.Hash() != off.Hash() {
		t.Error("sudden death: another state")
	}
	if w := play(0.25, false, teams); !reflect.DeepEqual(w.Snapshot(), off.Snapshot()) {
		t.Error("bounties: another match")
	}
}
