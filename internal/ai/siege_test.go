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

// A wave with Lobbers in front of turrets that could hurt it: the Lobbers
// shoot the closest turret, the others wait outside its range. Once the
// turrets are gone the wave goes on.
func TestAIBesiegesTurrets(t *testing.T) {
	sc, p, scrappers := marchScene(t)
	w := &p.active[0]
	last := w.stops[len(w.stops)-1]
	w.stop = len(w.stops)
	toward := w.goal.Sub(last).Norm()
	sc.put(scrappers, last, 1)
	var lobbers []protocol.EntityID
	for i := range 4 {
		id := protocol.EntityID(300 + i)
		lobbers = append(lobbers, id)
		sc.add(2, id, defs.BotHeavy, last, 1)
		p.army = append(p.army, soldier{id: id, def: defs.BotHeavy, role: roleWave, wave: w.n})
		w.size++
	}
	sc.put(lobbers, last, 1)
	near := last.Add(toward.Scale(200)).Norm().Scale(sc.td.Radius)
	for i := range 3 {
		sc.add(1, protocol.EntityID(600+i), defs.DefenseTurret, near.Add(toward.Scale(20*float64(i))), 0)
	}
	got := army(p.Think(sc.snap(reaimEvery)))
	if len(got) != 2 || got[0].Kind != protocol.CmdAttack || got[0].Target != 600 || !slices.Equal(got[0].Units, lobbers) {
		t.Fatalf("want the Lobbers on turret 600, got %+v", got)
	}
	reach := defs.Get(defs.DefenseTurret).Weapon.Range
	if c := got[1]; c.Kind != protocol.CmdAttackMove || !slices.Equal(c.Units, scrappers) || dist(c.Pos, near) < reach+10 {
		t.Fatalf("want the Scrappers waiting outside the turret's range (%v), got %+v at %.0f", reach, c, dist(c.Pos, near))
	}
	// The same again: nobody is re-ordered.
	if got := army(p.Think(sc.snap(2 * reaimEvery))); len(got) != 0 {
		t.Fatalf("re-ordered during the siege: %+v", got)
	}
	for i := range 3 {
		sc.remove(protocol.EntityID(600 + i))
	}
	for _, id := range append(slices.Clone(lobbers), scrappers...) {
		sc.unit(id).Orders = 0
	}
	got = army(p.Think(sc.snap(3 * reaimEvery)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || len(got[0].Units) != len(lobbers)+len(scrappers) {
		t.Fatalf("the turrets are gone: want the whole wave to go on, got %+v", got)
	}
}

// Turrets nobody can bring down hold a wave up once each, not forever.
func TestAISiegeEnds(t *testing.T) {
	sc, p, scrappers := marchScene(t)
	w := &p.active[0]
	last := w.stops[len(w.stops)-1]
	w.stop = len(w.stops)
	toward := w.goal.Sub(last).Norm()
	var lobbers []protocol.EntityID
	for i := range 4 {
		id := protocol.EntityID(300 + i)
		lobbers = append(lobbers, id)
		sc.add(2, id, defs.BotHeavy, last, 1)
		p.army = append(p.army, soldier{id: id, def: defs.BotHeavy, role: roleWave, wave: w.n})
		w.size++
	}
	for i := range 2 {
		sc.add(1, protocol.EntityID(600+i), defs.DefenseTurret, last.Add(toward.Scale(200+30*float64(i))), 0)
	}
	tick := uint64(0)
	for range 2*siegeMax/reaimEvery + 3 {
		// They stand at the line the siege put them at, and nothing gives way.
		sc.put(scrappers, last.Add(toward.Scale(45)), 1)
		sc.put(lobbers, last.Add(toward.Scale(45)), 1)
		tick += reaimEvery
		p.Think(sc.snap(tick))
	}
	if len(p.active) != 1 || p.active[0].size != len(scrappers)+len(lobbers) {
		t.Fatalf("the wave gave up at its siege line: %+v", p.active)
	}
	if w := p.active[0]; w.siege != 0 || len(w.siegeSkip) != 2 {
		t.Fatalf("still besieging after %v ticks: %+v", tick, w)
	}
}

// The AI's land army alone breaks a ring of 40 Laser Towers around the enemy
// commander without bleeding out in front of it: 78 units lost without
// sieges, 23 with them (means over 20 seeds).
func TestAIBreaksAFort(t *testing.T) {
	w := sim.New(sim.DefaultConfig())
	td, _ := w.Terrain(1)
	d := NewDriver(w, New(2, td))
	at := w.Unit(w.Players[0].Commander).Pos
	e1 := at.Norm().AnyPerp()
	e2 := at.Norm().Cross(e1)
	for i := range 40 {
		a := float64(i) * 2 * math.Pi / 40
		w.SpawnUnit(defs.Get(defs.DefenseTurret), 1, 1, at.Add(e1.Scale(90*mathx.Cos(a))).Add(e2.Scale(90*mathx.Sin(a))))
	}
	lost, alive := 0, map[protocol.EntityID]bool{}
	for range 20 * 60 * 20 {
		if over, _, _ := w.GameOver(); over {
			break
		}
		now := map[protocol.EntityID]bool{}
		for _, u := range w.Units {
			if u.Owner != 2 || u.Def.Weapon.Range <= 0 || u.Def.Speed <= 0 || u.Def.ID == defs.Commander {
				continue
			}
			if u.Layer != protocol.LayerLand {
				u.Health = 0 // ships, bombers and satellites would do the work
				continue
			}
			now[u.ID] = true
		}
		for id := range alive {
			if !now[id] {
				lost++
			}
		}
		alive = now
		d.Step(nil)
	}
	over, winner, tick := w.GameOver()
	t.Logf("over %v, winner %d after %.1f min, %d land units lost", over, winner, float64(tick)/1200, lost)
	if !over || winner != 2 {
		t.Fatal("the fort still stands")
	}
	if lost > 60 {
		t.Errorf("%d land units lost against the fort, want at most 60", lost)
	}
}
