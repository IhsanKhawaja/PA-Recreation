package sim

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func surrenderWorld(players int, landing bool) *World {
	cfg := DefaultConfig()
	cfg.Players, cfg.Landing, cfg.Freq = players, landing, 30
	cfg.Moon = true
	return New(cfg)
}

func TestSurrenderEliminates(t *testing.T) {
	w := surrenderWorld(3, false)
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdSurrender}, {Player: 9, Kind: protocol.CmdSurrender}, {Kind: protocol.CmdSurrender}})
	if w.Players[1].Alive || !w.Players[0].Alive || !w.Players[2].Alive {
		t.Fatalf("alive: %v %v %v, want only player 2 out", w.Players[0].Alive, w.Players[1].Alive, w.Players[2].Alive)
	}
	if over, _, _ := w.GameOver(); over {
		t.Fatal("two players are left, the game goes on")
	}
	if k := w.Players[0].Kills + w.Players[2].Kills; k != 0 {
		t.Fatalf("%d kills credited for a surrender", k)
	}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdSurrender}, {Player: 2, Kind: protocol.CmdSurrender}})
	if over, winner, _ := w.GameOver(); !over || winner != 3 {
		t.Fatalf("over %v winner %d, want player 3 to win", over, winner)
	}
}

// Somebody who leaves while the others choose where to land is out as soon as
// the game begins, and nobody waits for their choice.
func TestSurrenderWhileLanding(t *testing.T) {
	w := surrenderWorld(2, true)
	plain := surrenderWorld(2, true)
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdSurrender}})
	plain.Step(nil)
	if w.Hash() == plain.Hash() {
		t.Fatal("the hash doesn't show that player 2 gave up")
	}
	z := w.Snapshot().Landing.Zones[0]
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: z.Body, Pos: z.Spot}})
	if w.Snapshot().Landing.On {
		t.Fatal("still waiting for a player who left")
	}
	w.Step(nil)
	if over, winner, _ := w.GameOver(); !over || winner != 1 {
		t.Fatalf("over %v winner %d, want player 1 to win", over, winner)
	}
}

// Orders from another computer can be anything. Whatever they say, the game
// goes on, without NaN, and nobody commands another player's units.
func TestAnyOrdersAreSafe(t *testing.T) {
	seeds := uint64(6)
	if testing.Short() {
		seeds = 1
	}
	for seed := range seeds {
		rng := rand.New(rand.NewPCG(seed, 77))
		w := surrenderWorld(2, seed%3 == 2)
		if seed%3 != 2 { // something of every kind to give orders to
			at := w.Unit(w.Players[0].Commander).Pos
			for i := range defs.All {
				d := &defs.All[i]
				for _, owner := range []protocol.PlayerID{1, 2} {
					dir := at.Norm().Add(mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Scale(0.8)).Norm()
					w.SpawnUnit(d, owner, protocol.BodyID(1+rng.IntN(2)), dir)
				}
			}
			for i := range w.Players { // a Reckoner goes off right away, and would end the game
				c := w.Unit(w.Players[i].Commander)
				tough := *c.Def
				tough.MaxHealth, c.Health, c.Def = 1e9, 1e9, &tough
			}
		}
		allDefs := []protocol.DefID{"", "nothing"}
		for i := range defs.All {
			allDefs = append(allDefs, defs.All[i].ID)
		}
		number := func() float64 {
			switch rng.IntN(5) {
			case 0:
				return 0
			case 1:
				return (rng.Float64() - 0.5) * 2e6
			case 2:
				return math.Copysign(5e-324, rng.Float64()-0.5)
			}
			return (rng.Float64() - 0.5) * 1200
		}
		for tick := 0; tick < 400; tick++ {
			var cmds []protocol.Command
			for range 12 {
				c := protocol.Command{
					Player: protocol.PlayerID(rng.IntN(4)), Kind: protocol.CommandKind(rng.IntN(int(protocol.CmdLast) + 4)),
					Target: protocol.EntityID(rng.IntN(220)), Body: protocol.BodyID(rng.IntN(4)),
					Pos: mathx.V3(number(), number(), number()), Def: allDefs[rng.IntN(len(allDefs))],
					Count: rng.IntN(1200) - 100, Append: rng.IntN(2) == 0, Radius: math.Abs(number()),
				}
				if c.Kind == protocol.CmdSurrender && tick < 380 {
					continue
				}
				for range rng.IntN(20) {
					c.Units = append(c.Units, protocol.EntityID(rng.IntN(220)))
				}
				cmds = append(cmds, c)
			}
			w.Step(cmds)
			for _, u := range w.Units { // nothing dies of the fighting, so the orders keep coming
				if tick < 380 {
					u.Health = u.Def.MaxHealth
				}
			}
			if over, _, _ := w.GameOver(); over && tick < 380 {
				t.Fatalf("seed %d: the game ended at tick %d", seed, tick)
			}
		}
		for _, u := range w.Units {
			for _, v := range []float64{u.Pos.X, u.Pos.Y, u.Pos.Z, u.Forward.X, u.Forward.Y, u.Forward.Z, u.Health} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("seed %d: %s %d has a broken number: %+v", seed, u.Def.ID, u.ID, u)
				}
			}
			if len(u.Orders) > maxOrders+4 || len(u.Queue) > maxQueue {
				t.Fatalf("seed %d: %s has %d orders and %d in its queue", seed, u.Def.ID, len(u.Orders), len(u.Queue))
			}
		}
	}
}

func TestOnlyOwnUnitsObey(t *testing.T) {
	w := surrenderWorld(2, false)
	theirs := w.Unit(w.Players[1].Commander)
	for k := protocol.CmdMove; k <= protocol.CmdLast; k++ {
		w.Step([]protocol.Command{{Player: 1, Kind: k, Units: []protocol.EntityID{theirs.ID}, Target: w.Players[0].Commander, Body: 1, Pos: theirs.Pos.Scale(-1), Def: "metal_extractor", Radius: 40}})
		if len(theirs.Orders) != 0 || theirs.Health <= 0 {
			t.Fatalf("command %d moved another player's unit: %+v", k, theirs.Orders)
		}
	}
}

// Somebody who gives up in the tick in which anybody deletes a building is out all the same.
func TestSurrenderBesideADeletion(t *testing.T) {
	w := surrenderWorld(2, false)
	c := w.Unit(w.Players[0].Commander)
	b := w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, 1, c.Pos.Add(mathx.V3(40, 0, 0)))
	w.Step([]protocol.Command{{Player: 2, Kind: protocol.CmdSurrender}, {Player: 1, Kind: protocol.CmdDeleteStructures, Units: []protocol.EntityID{b.ID}}})
	if w.Unit(b.ID) != nil {
		t.Error("the building is still there")
	}
	if over, winner, _ := w.GameOver(); !over || winner != 1 {
		t.Fatalf("over %v winner %d, want player 1 to win", over, winner)
	}
}
