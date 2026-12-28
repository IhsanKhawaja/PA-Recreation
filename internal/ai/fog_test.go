package ai

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Fog of war (G7): the AI only ever knows enemies its team can see.
func TestAIViewHasNoHiddenEnemies(t *testing.T) {
	w, d := newGame(t, 3, 1, 2)
	var hiddenSeen, contacts int
	guessed := map[protocol.PlayerID]bool{}
	starts := w.StartPositions()
	for tick := 0; tick < 12*60*sim.TickRate && !w.Snapshot().GameOver; tick++ {
		visible := map[protocol.PlayerID][]protocol.EntityID{} // of the AIs that think on this tick
		for i, p := range d.ais {
			if d.thinks(i) {
				full := w.Snapshot()
				for _, u := range w.SnapshotFor(p.ID()).Units {
					visible[p.ID()] = append(visible[p.ID()], u.ID)
				}
				for _, u := range full.Units {
					if u.Owner != p.ID() && !slices.Contains(visible[p.ID()], u.ID) {
						hiddenSeen++
					}
				}
			}
		}
		d.Step(nil)
		for _, p := range d.ais {
			if visible[p.ID()] == nil {
				continue
			}
			for _, e := range p.enemies {
				contacts++
				if !slices.Contains(visible[p.ID()], e.id) {
					t.Fatalf("tick %d: AI %d knows enemy %d (%s), which its team cannot see", tick, p.ID(), e.id, e.def)
				}
			}
			if p.seeCmdr && !slices.Contains(visible[p.ID()], p.enemyCmdr.id) {
				t.Fatalf("tick %d: AI %d 'sees' a hidden commander", tick, p.ID())
			}
			if !guessed[p.ID()] {
				// Nothing seen yet, but the enemy start is known map info.
				if p.seeCmdr || !p.haveEnemy || p.enemyCmdr.id != 0 {
					t.Errorf("AI %d at start: seeCmdr %v haveEnemy %v id %d; want a start guess", p.ID(), p.seeCmdr, p.haveEnemy, p.enemyCmdr.id)
				}
				if enemy := starts[2-p.ID()]; dist(p.enemyCmdr.pos, enemy) > 1 {
					t.Errorf("AI %d guesses the enemy at %v, enemy started at %v", p.ID(), p.enemyCmdr.pos, enemy)
				}
				guessed[p.ID()] = true
			}
		}
	}
	if len(guessed) != 2 || hiddenSeen == 0 || contacts == 0 {
		t.Fatalf("test proves nothing: guessed %v, hidden enemy sightings %d, AI contacts %d", guessed, hiddenSeen, contacts)
	}
	t.Logf("hidden enemy unit-thinks %d, visible AI contacts %d, game over %v at tick %d", hiddenSeen, contacts, w.Snapshot().GameOver, w.Tick())
}

// A remembered commander position that turns out empty is dropped, and
// with nothing else known the waves search metal spots, nearest to where
// it was last known first.
func TestAISearchesWhenTheEnemyIsLost(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	for i := range firstWave {
		sc.add(2, protocol.EntityID(10+i), defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	// Put the enemy commander where no metal spot is within reaimDist: next
	// to one, the wave already heading there rightly keeps its order and the
	// search issues nothing (T1's terrain has a spot 14 from the antipode).
	for turn := 0.0; turn < 6; turn += 0.25 {
		pos := sc.at(1200, turn)
		near := false
		for _, c := range sc.td.MetalSpots {
			near = near || dist(sc.td.Cells[c].Scale(sc.td.Radius), pos) <= reaimDist
		}
		if !near {
			sc.unit(1).Pos = pos
			break
		}
	}
	last := sc.unit(1).Pos
	got := army(p.Think(sc.snap(0)))
	if len(got) != 1 || len(p.active) != 1 || p.active[0].goal != last {
		t.Fatalf("want the wave sent at the commander %v, got %+v", last, got)
	}
	// It leaves sight: the wave keeps going for where it was.
	sc.remove(1)
	for i := range firstWave {
		sc.unit(protocol.EntityID(10 + i)).Orders = 1
	}
	if got := army(p.Think(sc.snap(reaimEvery))); len(got) != 0 || !p.haveEnemy || p.seeCmdr || p.enemyCmdr.pos != last {
		t.Fatalf("out of sight: want the wave to keep its course to the last known spot, got %+v (haveEnemy %v)", got, p.haveEnemy)
	}
	// A raider gets there and finds nothing: search the nearest metal spot.
	sc.unit(10).Pos = last
	p.Think(sc.snap(2 * reaimEvery))
	search, ok := p.waveTarget()
	if p.haveEnemy || !ok {
		t.Fatalf("want a search target, got %+v (haveEnemy %v)", search, p.haveEnemy)
	}
	want, bestD := mathx.Vec3{}, -1.0
	for _, c := range sc.td.MetalSpots {
		pos := sc.td.Cells[c].Scale(sc.td.Radius)
		if d := dist(pos, last); !math.IsInf(p.walk[c], 1) && (bestD < 0 || d < bestD) {
			want, bestD = pos, d
		}
	}
	if search.pos != want {
		t.Errorf("search goes to %v, want the walkable spot nearest the last sighting %v", search.pos, want)
	}
}

// With the commander lost, a remembered enemy structure (a ghost, G8) is
// the wave target before any search.
func TestAIAttacksGhostBeforeSearching(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	for i := range firstWave {
		sc.add(2, protocol.EntityID(10+i), defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	last := sc.unit(1).Pos
	p.Think(sc.snap(0))
	sc.remove(1)
	for i := range firstWave {
		sc.unit(protocol.EntityID(10 + i)).Orders = 1
	}
	p.Think(sc.snap(reaimEvery))
	sc.unit(10).Pos = last // finds nothing at the last sighting
	ghost := sc.at(-40, 5)
	s := sc.snap(2 * reaimEvery)
	s.Ghosts = []protocol.GhostState{{ID: 99, Def: defs.EnergyPlant, Owner: 1, Body: sc.td.Body, Pos: ghost, Built: 1}}
	got := army(p.Think(s))
	if p.haveEnemy || len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != ghost {
		t.Fatalf("want an attack-move to the ghost %v, got %+v (haveEnemy %v)", ghost, got, p.haveEnemy)
	}
}
