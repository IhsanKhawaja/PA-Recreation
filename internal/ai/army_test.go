package ai

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// scene builds hand-made snapshots for one AI (player 2) on seed 1's
// terrain: its commander at a land cell, the enemy commander on the far side.
type scene struct {
	td    protocol.TerrainData
	base  mathx.Vec3 // unit direction of the AI's base
	units []protocol.UnitState
}

func newScene(t *testing.T) *scene {
	t.Helper()
	w := sim.New(sim.DefaultConfig())
	td, ok := w.Terrain(1)
	if !ok {
		t.Fatal("no terrain")
	}
	sc := &scene{td: td, base: w.Unit(w.Players[1].Commander).Pos.Norm()}
	sc.add(2, protocol.EntityID(2), defs.Commander, sc.at(0, 0), 0)
	sc.add(1, protocol.EntityID(1), defs.Commander, sc.base.Scale(-td.Radius), 0)
	return sc
}

// at returns the planet-local surface point d world units from the base along
// a fixed tangent direction, rotated by turn (radians) around the base.
func (sc *scene) at(d, turn float64) mathx.Vec3 {
	e1 := sc.base.Cross(mathx.V3(0, 1, 0)).Norm()
	e2 := sc.base.Cross(e1)
	dir := e1.Scale(math.Cos(turn)).Add(e2.Scale(math.Sin(turn)))
	a := d / sc.td.Radius
	return sc.base.Scale(math.Cos(a)).Add(dir.Scale(math.Sin(a))).Scale(sc.td.Radius)
}

func (sc *scene) add(owner protocol.PlayerID, id protocol.EntityID, def protocol.DefID, pos mathx.Vec3, orders int) {
	d := defs.Get(def)
	sc.units = append(sc.units, protocol.UnitState{ID: id, Def: def, Owner: owner, Layer: d.Layer, Body: sc.td.Body,
		Pos: pos, Health: d.MaxHealth, MaxHealth: d.MaxHealth, Built: 1, Orders: orders})
	slices.SortFunc(sc.units, func(a, b protocol.UnitState) int { return int(a.ID) - int(b.ID) })
}

func (sc *scene) unit(id protocol.EntityID) *protocol.UnitState {
	for i := range sc.units {
		if sc.units[i].ID == id {
			return &sc.units[i]
		}
	}
	return nil
}

func (sc *scene) remove(id protocol.EntityID) {
	sc.units = slices.DeleteFunc(sc.units, func(u protocol.UnitState) bool { return u.ID == id })
}

func (sc *scene) snap(tick uint64) protocol.Snapshot {
	return protocol.Snapshot{Tick: tick, Units: slices.Clone(sc.units),
		Players: []protocol.PlayerState{{ID: 1, Alive: true}, {ID: 2, Alive: true}}}
}

// army returns the attack-move and attack commands in cmds.
func army(cmds []protocol.Command) []protocol.Command {
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind == protocol.CmdAttackMove || c.Kind == protocol.CmdAttack {
			out = append(out, c)
		}
	}
	return out
}

// An enemy unit approaching the base gets attack-moved at by the AI's idle
// combat units, which are not re-ordered while it stays put, and are free
// for a wave again once it is gone.
func TestAIDefendsBase(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	mine := []protocol.EntityID{10, 11, 12}
	for i, id := range mine {
		sc.add(2, id, defs.BotRaider, sc.at(30, float64(i)), 0)
	}
	p.Think(sc.snap(0))
	if got := army(p.Think(sc.snap(20))); len(got) != 0 {
		t.Fatalf("no threat yet, but got %+v", got)
	}

	enemy := sc.at(220, 2)
	sc.add(1, 50, defs.BotRaider, enemy, 1)
	got := army(p.Think(sc.snap(40)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != enemy || !slices.Equal(got[0].Units, mine) {
		t.Fatalf("want one attack-move of %v at %v, got %+v", mine, enemy, got)
	}

	// Defenders on their way: no repeat orders while the threat stays put.
	for _, id := range mine {
		sc.unit(id).Orders = 1
	}
	if got := army(p.Think(sc.snap(60))); len(got) != 0 {
		t.Fatalf("re-ordered busy defenders: %+v", got)
	}
	// It moves far: re-aim. A new unit joins the defense too.
	enemy = sc.at(150, 1)
	sc.unit(50).Pos = enemy
	sc.add(2, 13, defs.BotHeavy, sc.at(10, 0), 0)
	got = army(p.Think(sc.snap(80)))
	want := append(slices.Clone(mine), 13)
	if len(got) != 1 || got[0].Pos != enemy || !slices.Equal(got[0].Units, want) {
		t.Fatalf("want re-aim of %v at %v, got %+v", want, enemy, got)
	}

	// An enemy far from the base is not a threat.
	sc.unit(50).Pos = sc.at(900, 1)
	for _, id := range want {
		sc.unit(id).Orders = 0
	}
	if got := army(p.Think(sc.snap(100))); len(got) != 0 {
		t.Fatalf("far enemy treated as a threat: %+v", got)
	}
	for _, s := range p.army {
		if s.role != roleHome {
			t.Fatalf("unit %d still has role %d after the threat left", s.id, s.role)
		}
	}
}

// A threat near an outlying structure (not the base) also counts.
func TestAIDefendsStructures(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 3, defs.MetalExtractor, sc.at(500, 0), 0)
	sc.add(2, 10, defs.BotRaider, sc.at(20, 0), 0)
	p.Think(sc.snap(0))
	enemy := sc.at(580, 0)
	sc.add(1, 50, defs.VehicleScout, enemy, 1)
	got := army(p.Think(sc.snap(20)))
	if len(got) != 1 || got[0].Pos != enemy {
		t.Fatalf("want attack-move at the raider near the extractor, got %+v", got)
	}
}

// A wave attack-moves at the enemy commander and re-aims when it moves, but
// only every reaimEvery ticks and only for units that need it.
func TestAIWaveReaims(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	var wave []protocol.EntityID
	for i := range firstWave {
		id := protocol.EntityID(10 + i)
		wave = append(wave, id)
		sc.add(2, id, defs.BotRaider, sc.at(20, float64(i)), 0)
	}
	target := sc.unit(1).Pos
	got := army(p.Think(sc.snap(0)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != target || !slices.Equal(got[0].Units, wave) {
		t.Fatalf("want wave %v at %v, got %+v", wave, target, got)
	}
	for _, id := range wave {
		sc.unit(id).Orders = 1
	}

	// The commander walks away, but it isn't time to re-aim yet.
	moved := target.Norm().Add(sc.base.Cross(mathx.V3(0, 1, 0)).Norm().Scale(0.3)).Norm().Scale(sc.td.Radius)
	sc.unit(1).Pos = moved
	if got := army(p.Think(sc.snap(20))); len(got) != 0 {
		t.Fatalf("re-aimed before reaimEvery: %+v", got)
	}
	got = army(p.Think(sc.snap(reaimEvery)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != moved || !slices.Equal(got[0].Units, wave) {
		t.Fatalf("want wave re-aimed at %v, got %+v", moved, got)
	}
	// On course: nothing to do.
	if got := army(p.Think(sc.snap(2 * reaimEvery))); len(got) != 0 {
		t.Fatalf("re-ordered units already on course: %+v", got)
	}
	// One unit went idle (its attack-move finished): only it is re-ordered.
	sc.unit(wave[2]).Orders = 0
	got = army(p.Think(sc.snap(3 * reaimEvery)))
	if len(got) != 1 || !slices.Equal(got[0].Units, wave[2:3]) || got[0].Pos != moved {
		t.Fatalf("want only %d re-ordered, got %+v", wave[2], got)
	}
	sc.unit(wave[2]).Orders = 1
	// A unit close to the commander attacks it directly.
	sc.unit(wave[0]).Pos = moved.Add(moved.Norm().Cross(mathx.V3(1, 0, 0)).Norm().Scale(100))
	got = army(p.Think(sc.snap(4 * reaimEvery)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttack || got[0].Target != 1 || !slices.Equal(got[0].Units, wave[:1]) {
		t.Fatalf("want %d to attack the commander, got %+v", wave[0], got)
	}
	// Commander gone, and a wave unit stands where it was, so the AI knows
	// (G7: out of sight alone is not gone): the wave goes for the nearest
	// enemy structure.
	sc.remove(1)
	sc.unit(wave[0]).Pos = moved
	fac := sc.at(1200, 0.5)
	sc.add(1, 60, defs.BotFactory, fac, 0)
	got = army(p.Think(sc.snap(5 * reaimEvery)))
	if len(got) != 1 || got[0].Kind != protocol.CmdAttackMove || got[0].Pos != fac || len(got[0].Units) != len(wave) {
		t.Fatalf("want the whole wave at the factory %v, got %+v", fac, got)
	}
}

// The AI's commands (not just the resulting world) are identical across runs.
func TestAICommandsDeterministic(t *testing.T) {
	record := func() []protocol.Command {
		_, d := newGame(t, 4, 1, 2)
		var all []protocol.Command
		for range 240 * sim.TickRate {
			d.Step(nil)
			for _, c := range d.last {
				c.Units = slices.Clone(c.Units)
				all = append(all, c)
			}
		}
		return all
	}
	a, b := record(), record()
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("AI commands differ between runs (%d vs %d commands)", len(a), len(b))
	}
	if len(army(a)) == 0 {
		t.Fatal("no army commands in 4 minutes")
	}
}

// AI vs AI on the default seed ends: one commander dies in reasonable time.
// Commanders stay near home (a builder's walk never exceeds its leash, which
// is measured along land paths, so straight-line distance is bounded too),
// and army orders are not spammed.
func TestAIvsAIKillsACommander(t *testing.T) {
	const limit = 40000  // ticks; seed 1 ends near 23000 (F1 vision +67%)
	const settled = 6000 // by 5 min each AI has a fabricator and its commander is home
	w, d := newGame(t, 1, 1, 2)
	var homes [2]mathx.Vec3
	for i, pl := range w.Players {
		homes[i] = w.Unit(pl.Commander).Pos.Norm()
	}
	reach := defs.Get(defs.Commander).BuildRange + 30
	farthest, farthestLate := 0.0, 0.0
	armyCmds, armyOrders := 0, 0
	for tick := 0; tick < limit; tick++ {
		d.Step(nil)
		for _, c := range army(d.last) {
			armyCmds++
			armyOrders += len(c.Units)
		}
		for i, pl := range w.Players {
			c := w.Unit(pl.Commander)
			if c == nil {
				t.Logf("p%d commander died at tick %d; %d army commands, %d unit orders; commanders at most %.0f from home (%.0f after tick %d)",
					pl.ID, w.Tick(), armyCmds, armyOrders, farthest, farthestLate, settled)
				if per := float64(armyOrders) / float64(tick/ThinkEvery+1); per > 3 {
					t.Errorf("%.1f army unit-orders per think: spamming", per)
				}
				return
			}
			r := c.Pos.Norm().AngleTo(homes[i]) * w.Bodies[0].Radius
			farthest = max(farthest, r)
			if r > spotRadius+reach {
				t.Fatalf("tick %d: p%d commander %.0f from home", tick, pl.ID, r)
			}
			if tick >= settled {
				farthestLate = max(farthestLate, r)
				if r > commanderLeash+reach {
					t.Fatalf("tick %d: p%d commander %.0f from home after the opening", tick, pl.ID, r)
				}
			}
		}
	}
	t.Fatalf("no commander died in %d ticks", limit)
}

// Once a fabricator has been finished, the commander keeps its short build
// leash even after every fabricator is dead (T9a's sticky hadFab). Without
// the stickiness, the commander walks out to the far extractor spots as soon
// as no fabricator is alive.
func TestAICommanderLeashOutlivesFabricators(t *testing.T) {
	w, d := newGame(t, 1, 2)
	p := d.ais[0]
	home := w.Unit(w.Players[1].Commander).Pos.Norm()
	r := w.Bodies[0].Radius
	reach := defs.Get(defs.Commander).BuildRange + 30
	settled := false
	for range 240 * sim.TickRate {
		d.Step(nil)
		if p.fabsReady > 0 {
			settled = true
			break
		}
	}
	if !settled {
		t.Fatal("no fabricator finished in 4 min")
	}
	// Kill every fabricator, and keep killing replacements, for 5 minutes.
	farthest, killed := 0.0, 0
	for range 300 * sim.TickRate {
		for _, u := range w.Units {
			if u.Owner == 2 && u.Def.ID != defs.Commander && u.Def.Kind == protocol.DefUnit && len(u.Def.Builds) > 0 && u.Built >= 1 && u.Health > 0 {
				u.Health = 0
				killed++
			}
		}
		d.Step(nil)
		c := w.Unit(w.Players[1].Commander)
		if c == nil {
			t.Fatal("commander died")
		}
		dist := c.Pos.Norm().AngleTo(home) * r
		farthest = max(farthest, dist)
		if dist > commanderLeash+reach {
			t.Fatalf("tick %d: commander %.0f from home with no fabricator alive (leash %v + reach %v); %d fabricators killed",
				w.Tick(), dist, commanderLeash, reach, killed)
		}
	}
	t.Logf("%d fabricators killed; commander at most %.0f from home", killed, farthest)
}
