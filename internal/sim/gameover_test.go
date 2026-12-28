package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// gameWorld is the default two-player world (with both commanders) on an
// all-land planet.
func gameWorld(t *testing.T) *World {
	t.Helper()
	w := New(DefaultConfig())
	allLand(w)
	for _, p := range w.Players {
		if w.Unit(p.Commander) == nil {
			t.Fatalf("setup: player %d has no commander", p.ID)
		}
	}
	return w
}

func cmdr(w *World, id protocol.PlayerID) *Unit { return w.Unit(w.Players[id-1].Commander) }

func checkNotOver(t *testing.T, w *World) {
	t.Helper()
	if over, _, _ := w.GameOver(); over {
		t.Fatal("setup: game already over")
	}
	if s := w.Snapshot(); s.GameOver || s.Winner != 0 {
		t.Fatalf("setup: snapshot says game over (winner %d)", s.Winner)
	}
}

// Killing player 2's commander eliminates player 2 and destroys its other
// units in the same tick; player 1 wins.
func TestCommanderDeathEliminatesOwner(t *testing.T) {
	w := gameWorld(t)
	c1, c2 := cmdr(w, 1), cmdr(w, 2)
	bot2 := spawn(t, w, defs.BotRaider, 2, c2.Pos.Norm())
	bot1 := spawn(t, w, defs.BotRaider, 1, c1.Pos.Norm())
	w.Step(nil)
	checkNotOver(t, w)

	c2.Health = 0
	w.Step(nil)

	over, winner, tick := w.GameOver()
	if !over || winner != 1 {
		t.Fatalf("GameOver() = %v, winner %d; want true, 1", over, winner)
	}
	if tick != w.Tick() {
		t.Errorf("game over tick %d, want %d (the tick it happened)", tick, w.Tick())
	}
	if w.Players[1].Alive || !w.Players[0].Alive {
		t.Errorf("alive: p1 %v p2 %v, want true false", w.Players[0].Alive, w.Players[1].Alive)
	}
	if w.Unit(c2.ID) != nil || w.Unit(bot2.ID) != nil {
		t.Error("player 2's commander or bot survived elimination")
	}
	if w.Unit(c1.ID) == nil || w.Unit(bot1.ID) == nil {
		t.Error("player 1's units were removed")
	}
	if got := w.Players[1].Lost; got != 2 {
		t.Errorf("player 2 lost %d units, want 2", got)
	}
	s := w.Snapshot()
	if !s.GameOver || s.Winner != 1 || s.Players[1].Alive {
		t.Errorf("snapshot: GameOver %v Winner %d p2 alive %v", s.GameOver, s.Winner, s.Players[1].Alive)
	}
	for _, u := range s.Units {
		if u.Owner == 2 {
			t.Errorf("snapshot still has player 2 unit %d", u.ID)
		}
	}
}

// The same through real combat: a heavy bot shoots down a weakened commander.
func TestCommanderKilledInCombat(t *testing.T) {
	w := gameWorld(t)
	c2 := cmdr(w, 2)
	c2.Health = 50
	heavy := spawn(t, w, defs.BotHeavy, 1, at(w, c2.Pos.Norm(), 85, 0))
	if !inRange(heavy, c2) {
		t.Fatalf("setup: heavy bot not in range (distance %.1f)", heavy.Pos.Sub(c2.Pos).Len())
	}
	checkNotOver(t, w)
	if !stepUntil(w, 10*TickRate, func() bool { over, _, _ := w.GameOver(); return over }) {
		t.Fatalf("game not over after 10 s (commander health %.0f)", c2.Health)
	}
	if _, winner, _ := w.GameOver(); winner != 1 {
		t.Errorf("winner %d, want 1", winner)
	}
}

// Both commanders dying in the same tick is a draw: game over, no winner,
// nobody alive.
func TestBothCommandersDieIsDraw(t *testing.T) {
	w := gameWorld(t)
	checkNotOver(t, w)
	cmdr(w, 1).Health = 0
	cmdr(w, 2).Health = -5
	w.Step(nil)
	over, winner, _ := w.GameOver()
	if !over || winner != 0 {
		t.Fatalf("GameOver() = %v, winner %d; want true, 0 (draw)", over, winner)
	}
	if w.Players[0].Alive || w.Players[1].Alive {
		t.Error("a player is still alive after a draw")
	}
	if len(w.Units) != 0 {
		t.Errorf("%d units left after both players were eliminated", len(w.Units))
	}
}

// After the game is over, ticks keep advancing but every command is
// ignored, even the winner's.
func TestCommandsIgnoredAfterGameOver(t *testing.T) {
	moveCmd := func(w *World) []protocol.Command {
		c := cmdr(w, 1)
		return []protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{c.ID},
			Body: c.Body, Pos: at(w, c.Pos.Norm(), 60, 0)}}
	}

	// Control: the same command during the game is accepted.
	live := gameWorld(t)
	live.Step(moveCmd(live))
	if len(cmdr(live, 1).Orders) == 0 {
		t.Fatal("control: move command was not accepted during the game")
	}

	w := gameWorld(t)
	cmdr(w, 2).Health = 0
	w.Step(nil)
	if over, _, _ := w.GameOver(); !over {
		t.Fatal("setup: game not over")
	}
	before := w.Tick()
	w.Step(moveCmd(w))
	if n := len(cmdr(w, 1).Orders); n != 0 {
		t.Errorf("winner's commander took %d orders after game over", n)
	}
	if w.Tick() != before+1 {
		t.Errorf("tick %d after Step, want %d (ticks keep advancing)", w.Tick(), before+1)
	}
	if _, _, tick := w.GameOver(); tick != before {
		t.Errorf("game over tick moved to %d, want %d", tick, before)
	}
}

// Removing a commander outside combat (test helpers, removeUnit) is not a
// death and does not end the game; only removeDead eliminates.
func TestRemovedCommanderIsNotADeath(t *testing.T) {
	w := gameWorld(t)
	w.removeUnit(w.Players[1].Commander)
	w.Step(nil)
	if over, _, _ := w.GameOver(); over || !w.Players[1].Alive {
		t.Errorf("game over %v, p2 alive %v after removeUnit; want false, true", over, w.Players[1].Alive)
	}
}

// Same inputs give the same per-tick hashes through the end of the game,
// and the game-over state itself is part of Hash.
func TestGameOverDeterministic(t *testing.T) {
	run := func() []uint64 {
		w := gameWorld(t)
		var hs []uint64
		for i := range 60 {
			if i == 20 {
				cmdr(w, 2).Health = 0
			}
			var cmds []protocol.Command
			if c := cmdr(w, 1); c != nil && i%10 == 5 {
				cmds = []protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{c.ID},
					Body: c.Body, Pos: at(w, c.Pos.Norm(), float64(30+i), 0)}}
			}
			w.Step(cmds)
			hs = append(hs, w.Hash())
		}
		if over, _, _ := w.GameOver(); !over {
			t.Fatal("game not over at the end of the run")
		}
		return hs
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("hash differs at step %d: %x vs %x", i, a[i], b[i])
		}
	}

	w := gameWorld(t)
	h0 := w.Hash()
	w.gameOver = true
	h1 := w.Hash()
	w.winner = 1
	if h0 == h1 || h1 == w.Hash() {
		t.Error("game-over state is not part of Hash")
	}
}

// Once the game is over the outcome is frozen: the winner's commander dying
// afterwards (say, to a shot the loser fired earlier) eliminates nobody and
// destroys none of the winner's other units.
func TestOutcomeFrozenAfterGameOver(t *testing.T) {
	w := gameWorld(t)
	c1 := cmdr(w, 1)
	bot1 := spawn(t, w, defs.BotRaider, 1, at(w, c1.Pos.Norm(), 200, 0)) // clear of the commander's blast
	cmdr(w, 2).Health = 0
	w.Step(nil)
	if over, winner, _ := w.GameOver(); !over || winner != 1 {
		t.Fatalf("setup: GameOver() = %v, winner %d; want true, 1", over, winner)
	}
	c1.Health = 0
	w.Step(nil)
	if w.Unit(c1.ID) != nil {
		t.Fatal("setup: player 1's commander did not die")
	}
	over, winner, _ := w.GameOver()
	if !over || winner != 1 {
		t.Errorf("GameOver() = %v, winner %d after the winner's commander died; want true, 1", over, winner)
	}
	if !w.Players[0].Alive {
		t.Error("winner was eliminated after game over")
	}
	if w.Unit(bot1.ID) == nil {
		t.Error("winner's bot was destroyed after game over")
	}
	if s := w.Snapshot(); !s.Players[0].Alive || s.Winner != 1 {
		t.Errorf("snapshot: p1 alive %v, winner %d", s.Players[0].Alive, s.Winner)
	}
}
