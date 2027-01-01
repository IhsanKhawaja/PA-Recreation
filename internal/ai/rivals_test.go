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

// Of enemies who are equally far, as on a planet of equal parts, each player goes for the
// next one after itself: not everybody for player 1.
func TestAIEquallyFarRivals(t *testing.T) {
	for id, want := range map[protocol.PlayerID]protocol.PlayerID{1: 2, 2: 3, 3: 4, 4: 1} {
		sc := newScene(t)
		sc.remove(1)
		p := New(id, sc.td)
		starts := make([]mathx.Vec3, 4)
		for i := range starts {
			if starts[i] = sc.at(500, 1+0.01*float64(i)); protocol.PlayerID(i+1) == id {
				starts[i] = sc.at(0, 0)
			}
		}
		p.SetStarts(starts)
		sc.unit(2).Owner = id
		p.Think(sc.four(0))
		if p.prey != want {
			t.Errorf("player %d attacks player %d, not %d", id, p.prey, want)
		}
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

// A wave at the prey's door doesn't turn round for a raider, nor leave the
// prey's base while buildings stand there. A player who is out leaves
// nothing worth attacking.
func TestAIFinishesARival(t *testing.T) {
	sc, p := fourPlayers(t)
	p.Think(sc.four(0))
	prey, spot := p.prey, p.enemyCmdr.pos
	other := 7 - prey // 3 or 4
	var wave []protocol.EntityID
	for i := range firstWave {
		id := protocol.EntityID(10 + i)
		wave = append(wave, id)
		sc.add(2, id, defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	tick := uint64(0)
	think := func(n int, gone ...protocol.PlayerID) {
		for range n {
			tick += ThinkEvery
			p.Think(sc.four(tick, gone...))
		}
	}
	think(1)
	if len(p.active) != 1 {
		t.Fatalf("no wave went out: %+v", p.active)
	}
	near := p.td.Cells[p.loc.Nearest(spot.Add(sc.base.Scale(300)).Norm())].Scale(p.td.Radius)
	for _, id := range wave {
		sc.unit(id).Pos, sc.unit(id).Orders = near, 1
	}
	for i := range 12 {
		sc.add(other, protocol.EntityID(100+i), defs.VehicleTank, sc.at(120, float64(i)/4), 0)
	}
	think(20)
	if p.prey != prey {
		t.Fatalf("a wave %.0f from player %d's commander turned round for player %d", dist(near, spot), prey, p.prey)
	}
	for i := range 12 {
		sc.remove(protocol.EntityID(100 + i))
	}
	// They get there: no commander, but a factory.
	plant := p.td.Cells[p.td.Neighbors[p.loc.Nearest(spot.Norm())][0]].Scale(p.td.Radius)
	sc.add(prey, 90, defs.BotFactory, plant, 0)
	for _, id := range wave {
		sc.unit(id).Pos = spot
	}
	think(1)
	if goal, ok := p.waveTarget(); p.prey != prey || !ok || goal.id != 90 {
		t.Fatalf("player %d's factory stands, but the wave goes for %+v (player %d)", prey, goal, p.prey)
	}
	// ... and it goes for the next one once that is gone.
	sc.remove(90)
	think(1)
	if p.prey != other || !p.haveEnemy {
		t.Fatalf("nothing left of player %d, but the AI fights player %d (haveEnemy %v)", prey, p.prey, p.haveEnemy)
	}
	// Ghosts of a player who is out are no targets.
	s := sc.four(tick+ThinkEvery, 1, 3, 4)
	s.Ghosts = []protocol.GhostState{{ID: 95, Def: defs.DefenseTurret, Owner: 4, Body: sc.td.Body, Pos: sc.at(300, 0), Built: 1}}
	p.Think(s)
	if len(p.ghosts) != 0 || len(p.ghostArms) != 0 {
		t.Errorf("remembers buildings of a player who is out: %+v", p.ghosts)
	}
}

// Four computer players on one planet: the match ends.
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
