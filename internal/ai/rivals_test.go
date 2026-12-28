package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// fourPlayers is a scene with player 2's commander and the starts of four
// players: 3 is the closest to 2, then 4, then 1 on the far side.
func fourPlayers(t *testing.T) (*scene, *Player) {
	t.Helper()
	sc := newScene(t)
	sc.remove(1)
	p := New(2, sc.td)
	p.SetStarts([]mathx.Vec3{sc.base.Scale(-sc.td.Radius), sc.at(0, 0), sc.at(500, 1), sc.at(900, 4)})
	return sc, p
}

// four is sc.snap with four players, all alive but gone.
func (sc *scene) four(tick uint64, gone ...protocol.PlayerID) protocol.Snapshot {
	s := sc.snap(tick)
	s.Players = nil
	for id := protocol.PlayerID(1); id <= 4; id++ {
		alive := true
		for _, g := range gone {
			alive = alive && g != id
		}
		s.Players = append(s.Players, protocol.PlayerState{ID: id, Alive: alive})
	}
	return s
}

// With several enemies the AI fights one at a time, and knows where to go
// next when that one is out: it doesn't search the map for the others.
func TestAITakesRivalsInTurn(t *testing.T) {
	sc, p := fourPlayers(t)
	tick := uint64(0)
	think := func(gone ...protocol.PlayerID) {
		p.Think(sc.four(tick, gone...))
		tick += ThinkEvery
	}
	think()
	// The three rivals by how far they are to walk.
	order := []protocol.PlayerID{1, 3, 4}
	for i := range order {
		for j := i; j > 0 && p.walkFromBase(p.starts[order[j]-1]) < p.walkFromBase(p.starts[order[j-1]-1]); j-- {
			order[j], order[j-1] = order[j-1], order[j]
		}
	}
	for i, id := range order {
		think(order[:i]...)
		if !p.haveEnemy || p.prey != id || p.enemyCmdr.pos != p.starts[id-1] {
			t.Fatalf("with %v out: attacks player %d at %v, want player %d at %v", order[:i], p.prey, p.enemyCmdr.pos, id, p.starts[id-1])
		}
	}
	think(order...)
	if p.haveEnemy {
		t.Errorf("everyone is out, but it still attacks player %d", p.prey)
	}
}

// Seeing another commander doesn't turn the AI away from the one it fights,
// unless that one's place turns out empty.
func TestAISticksToARival(t *testing.T) {
	sc, p := fourPlayers(t)
	p.Think(sc.four(0))
	prey := p.prey
	other := protocol.PlayerID(1)
	if prey == other {
		t.Fatalf("test proves nothing: the far player %d is the first choice", prey)
	}
	// Player 1's commander walks into view of a scout far from the base.
	seen := p.starts[0]
	sc.add(1, 1, defs.Commander, seen, 0)
	sc.add(2, 10, defs.BotRaider, seen, 0)
	p.Think(sc.four(ThinkEvery))
	if p.prey != prey || p.seeCmdr {
		t.Fatalf("turned from player %d to player %d for a commander far away", prey, p.prey)
	}
	// It never looks at where the prey was: still sure of it. Then it does.
	sc.unit(10).Pos = p.starts[prey-1]
	p.Think(sc.four(2 * ThinkEvery))
	if p.prey == prey || !p.haveEnemy {
		t.Errorf("player %d's start is empty, but the AI still goes there (haveEnemy %v)", prey, p.haveEnemy)
	}
}

// A rival whose army stands in the AI's base is the one to go after, until
// its attacks are long over.
func TestAIHoldsAGrudge(t *testing.T) {
	sc, p := fourPlayers(t)
	// Two rivals about as far away on foot: the closer one is the first choice.
	p.Think(sc.four(0, 1))
	var spots []mathx.Vec3
	for d := 500.0; d < 900 && len(spots) < 2; d += 20 {
		if pos := sc.at(d, d/50); p.walkFromBase(pos) < 1200 && (len(spots) == 0 || dist(pos, spots[0]) > 300 && p.walkFromBase(pos) < 1.3*p.walkFromBase(spots[0])) {
			spots = append(spots, pos)
		}
	}
	if len(spots) < 2 {
		t.Fatal("no places for the rivals")
	}
	p = New(2, sc.td)
	p.SetStarts([]mathx.Vec3{{}, sc.at(0, 0), spots[0], spots[1]})
	p.Think(sc.four(0, 1))
	first := p.prey
	other := 7 - first // 3 or 4
	if first != 3 && first != 4 {
		t.Fatalf("attacks player %d", first)
	}
	for i := range 8 {
		sc.add(other, protocol.EntityID(100+i), defs.VehicleTank, sc.at(120, float64(i)/4), 0)
	}
	tick := uint64(ThinkEvery)
	for range 10 {
		p.Think(sc.four(tick, 1))
		tick += ThinkEvery
	}
	if p.prey != other {
		t.Fatalf("player %d raids the base, but the AI still goes for player %d", other, p.prey)
	}
	for i := range 8 {
		sc.remove(protocol.EntityID(100 + i))
	}
	p.Think(sc.four(tick, 1))
	if p.prey != other {
		t.Errorf("forgot player %d as soon as its raiders were gone", other)
	}
}

// Four computer players on one planet: the match ends, and each of them
// finds every rival it outlives.
func TestAIFourPlayers(t *testing.T) {
	if testing.Short() {
		t.Skip("a whole match")
	}
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Players = 3, 4
	w := sim.New(cfg)
	td, ok := w.Terrain(1)
	if !ok {
		t.Fatal("no terrain")
	}
	var ais []*Player
	for id := protocol.PlayerID(1); id <= 4; id++ {
		ais = append(ais, New(id, td))
	}
	d := NewDriver(w, ais...)
	for w.Tick() < 40*60*sim.TickRate && !w.Snapshot().GameOver {
		d.Step(nil)
	}
	if !w.Snapshot().GameOver {
		t.Error("no winner after 40 minutes")
	}
	t.Logf("over at %.1f min", float64(w.Tick())/60/sim.TickRate)
}
