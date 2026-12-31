package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// rulesWorld is a match on these teams with these rules.
func rulesWorld(bounty float64, sudden bool, teams ...uint8) *World {
	cfg := DefaultConfig()
	cfg.Players, cfg.Teams, cfg.Freq = len(teams), teams, 30
	cfg.Bounty, cfg.SuddenDeath = bounty, sudden
	return New(cfg)
}

// shoot has by destroy player p's commander, and plays that tick.
func shoot(w *World, p, by protocol.PlayerID) {
	w.damage(cmdr(w, p), 1e6, by)
	w.Step(nil)
}

func bounties(w *World) (out []float64) {
	for _, p := range w.Snapshot().Players {
		out = append(out, p.Bounty)
	}
	return out
}

func stillAlive(w *World) (out []bool) {
	for _, p := range w.Snapshot().Players {
		out = append(out, p.Alive)
	}
	return out
}

func wantBounties(t *testing.T, w *World, what string, want ...float64) {
	t.Helper()
	for i, b := range bounties(w) {
		if b != want[i] {
			t.Errorf("%s: bounties %v, want %v", what, bounties(w), want)
			return
		}
	}
}

func wantAlive(t *testing.T, w *World, what string, want ...bool) {
	t.Helper()
	for i, a := range stillAlive(w) {
		if a != want[i] {
			t.Errorf("%s: alive %v, want %v", what, stillAlive(w), want)
			return
		}
	}
}

// Two commanders are half as much again, metal and energy, and nobody else's income
// changes. Everybody sees who earned it.
func TestBountyIncome(t *testing.T) {
	w := rulesWorld(0.25, false, 0, 0, 0, 0)
	usual := defs.Get(defs.Commander).Production
	shoot(w, 2, 1)
	wantBounties(t, w, "one commander", 0.25, 0, 0, 0)
	shoot(w, 3, 1)
	wantBounties(t, w, "two commanders", 0.5, 0, 0, 0)
	w.Step(nil)
	a, b := w.Player(1), w.Player(4)
	if a.Metal.Income != usual.Metal*1.5 || a.Energy.Income != usual.Energy*1.5 {
		t.Errorf("with two bounties player 1 makes %v and %v, usual %v", a.Metal.Income, a.Energy.Income, usual)
	}
	if b.Metal.Income != usual.Metal || b.Energy.Income != usual.Energy {
		t.Errorf("player 4 has none and makes %v and %v, usual %v", b.Metal.Income, b.Energy.Income, usual)
	}
	if s := w.SnapshotFor(4); s.Players[0].Bounty != 0.5 || s.Players[0].Metal.Income != 0 {
		t.Errorf("player 4 sees %+v of player 1, want the bounty and no income", s.Players[0])
	}
}

// The bounty is added to an income of the match's setup, and what wrecks give stays as it is.
func TestBountyAddsToTheSetupsIncome(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Players, cfg.Income, cfg.Bounty = 3, []float64{2, 1, 1}, 0.25
	w := New(cfg)
	shoot(w, 2, 1)
	w.Players[0].reclaimed = 7
	w.refreshIncome()
	usual := defs.Get(defs.Commander).Production
	if m := w.Players[0].Metal.Income; m != usual.Metal*2.25+7 {
		t.Errorf("player 1 makes %v, want %v", m, usual.Metal*2.25+7)
	}
}

// Who gets it when no enemy destroyed the commander.
func TestBountyWithoutAKiller(t *testing.T) {
	give := func(p protocol.PlayerID) []protocol.Command {
		return []protocol.Command{{Player: p, Kind: protocol.CmdSurrender}}
	}
	w := rulesWorld(0.25, false, 0, 0, 0)
	w.Step(give(2))
	wantBounties(t, w, "gave up untouched", 0, 0, 0)

	w = rulesWorld(0.25, false, 0, 0, 0)
	w.damage(cmdr(w, 2), 1, 1)
	w.damage(spawn(t, w, defs.BotRaider, 2, cmdr(w, 2).Pos.Norm()), 1, 3)
	w.damage(cmdr(w, 2), 1, 2) // their own blast is no enemy
	w.Step(give(2))
	wantBounties(t, w, "gave up after a fight", 0, 0, 0.25)

	w = rulesWorld(0.25, false, 0, 0, 0)
	w.damage(cmdr(w, 2), 1, 3)
	shoot(w, 2, 2)
	wantBounties(t, w, "their own blast", 0, 0, 0.25)

	w = rulesWorld(0.25, false, 0, 0, 0, 0)
	w.damage(cmdr(w, 2), 1, 3)
	shoot(w, 3, 4)
	w.Step(give(2))
	wantBounties(t, w, "whoever hit them last is out", 0, 0, 0, 0.25)
}

func TestBountyNeverFromAnAlly(t *testing.T) {
	w := rulesWorld(0.25, false, 1, 1, 2, 3)
	w.damage(cmdr(w, 2), 1, 3)
	shoot(w, 2, 1)
	wantBounties(t, w, "an ally's shot, an enemy hit them before", 0, 0, 0.25, 0)
	w = rulesWorld(0.25, false, 1, 1, 2, 3)
	shoot(w, 2, 1)
	wantBounties(t, w, "an ally's shot", 0, 0, 0, 0)
}

// Two that take each other along earn nothing, and it is still a draw.
func TestBountyDraw(t *testing.T) {
	w := rulesWorld(0.25, true, 0, 0)
	w.damage(cmdr(w, 1), 1e6, 2)
	shoot(w, 2, 1)
	wantBounties(t, w, "draw", 0, 0)
	if over, winner, _ := w.GameOver(); !over || winner != 0 {
		t.Errorf("over %v, winner %d, want a draw", over, winner)
	}
}

// With two teams of two the first commander's end is the match's, in that tick.
func TestSuddenDeathEndsTheMatch(t *testing.T) {
	w := rulesWorld(0, true, 1, 1, 2, 2)
	tank := spawn(t, w, defs.VehicleTank, 4, cmdr(w, 4).Pos.Norm())
	w.Step(nil)
	checkNotOver(t, w)
	shoot(w, 3, 1)
	over, winner, tick := w.GameOver()
	if !over || winner != 1 || tick != w.Tick() {
		t.Fatalf("over %v at %d, winner %d; want player 1 at %d", over, tick, winner, w.Tick())
	}
	wantAlive(t, w, "two teams", true, true, false, false)
	if cmdr(w, 4) != nil || w.Unit(tank.ID) != nil {
		t.Error("player 4 still has units")
	}
	if s := w.SnapshotFor(1); s.Players[3].Fell != 3 || s.Players[2].Fell != 0 {
		t.Errorf("players 3 and 4 fell with %d and %d, want 0 and 3", s.Players[2].Fell, s.Players[3].Fell)
	}
	// Without the rule player 4 plays on.
	w = rulesWorld(0, false, 1, 1, 2, 2)
	shoot(w, 3, 1)
	checkNotOver(t, w)
	wantAlive(t, w, "without the rule", true, true, false, true)
}

func TestSuddenDeathGoesOnWithTheRest(t *testing.T) {
	w := rulesWorld(0, true, 1, 1, 2, 2, 3, 0)
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdSurrender}})
	wantAlive(t, w, "one of three teams gave up", false, false, true, true, true, true)
	checkNotOver(t, w)
	shoot(w, 6, 3) // somebody without a team takes nobody along
	wantAlive(t, w, "and one alone", false, false, true, true, true, false)
	checkNotOver(t, w)
	w.damage(cmdr(w, 3), 1e6, 5) // one of each of the last two teams
	shoot(w, 5, 3)
	if over, winner, _ := w.GameOver(); !over || winner != 0 {
		t.Errorf("over %v, winner %d, want a draw", over, winner)
	}
}

// Everybody for themselves is the same match with and without sudden death.
func TestSuddenDeathWithoutTeams(t *testing.T) {
	w := rulesWorld(0, true, 0, 0, 0)
	shoot(w, 2, 1)
	wantAlive(t, w, "nobody has allies", true, false, true)
	checkNotOver(t, w)
}

// With both rules the allies who go out with a commander pay whoever last hurt them.
func TestBothRules(t *testing.T) {
	w := rulesWorld(0.25, true, 1, 1, 1, 2, 3)
	w.damage(cmdr(w, 2), 1, 5)
	shoot(w, 1, 4)
	wantAlive(t, w, "a team of three", false, false, false, true, true)
	wantBounties(t, w, "1 was shot by 4, 5 had hit 2, nobody 3", 0, 0, 0, 0.25, 0.25)
}

// A rule that is on is part of the state, one that is off isn't.
func TestRulesAreHashed(t *testing.T) {
	a, b := rulesWorld(0, false, 0, 0, 0), rulesWorld(0, false, 0, 0, 0)
	a.Player(1).lastFoe = 2
	if a.Hash() != b.Hash() {
		t.Error("without bounties the hash has something of them")
	}
	a, b = rulesWorld(0.25, false, 0, 0, 0), rulesWorld(0.25, false, 0, 0, 0)
	a.damage(cmdr(a, 2), 5, 1)
	b.damage(cmdr(b, 2), 5, 3)
	if a.Hash() == b.Hash() {
		t.Error("who gets the next bounty isn't in the hash")
	}
}
