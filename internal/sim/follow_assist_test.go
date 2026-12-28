package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// G6: builders following a builder help build whatever it builds, keep their
// follow order, and go back to following when it moves on.

// assistBuild has the commander build an energy plant 25 ahead and returns
// the plant and the ticks until it is finished. each runs after every tick.
func assistBuild(t *testing.T, w *World, c *Unit, each func(e *Unit)) (*Unit, int) {
	t.Helper()
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
	ps := structuresOf(w, defs.EnergyPlant)
	if len(ps) != 1 {
		t.Fatalf("want one energy plant, got %d", len(ps))
	}
	e := ps[0]
	ticks := 0
	ok := stepUntil(w, 60*TickRate, func() bool {
		if ticks > 0 && each != nil {
			each(e)
		}
		ticks++
		return e.Built >= 1
	})
	if !ok {
		t.Fatalf("energy plant not finished (built %.2f)", e.Built)
	}
	return e, ticks
}

// isFollowing reports whether u's front order is (or chases toward) a follow
// of id.
func isFollowing(u *Unit, id protocol.EntityID) bool {
	return u.follows(id) && slices.ContainsFunc(u.Orders, func(o Order) bool {
		return o.Kind == OrderFollow && o.Target == id
	})
}

func TestFollowersAssistLeaderBuild(t *testing.T) {
	w0 := New(DefaultConfig())
	allLand(w0)
	_, alone := assistBuild(t, w0, commander(w0, 0), nil)

	w := New(DefaultConfig())
	c, fs := followSetup(w, defs.BotFabricator, 2)
	stepUntil(w, 4*TickRate, func() bool { return false }) // take up the slots
	beams := make([]bool, len(fs))
	_, helped := assistBuild(t, w, c, func(e *Unit) {
		for i, f := range fs {
			if !isFollowing(f, c.ID) {
				t.Fatalf("fab %d lost its follow order: %v", i, f.Orders)
			}
			if f.building == e.ID {
				beams[i] = true
			} else if f.building != 0 {
				t.Fatalf("fab %d building %d, want the plant %d", i, f.building, e.ID)
			}
		}
	})
	for i, b := range beams {
		if !b {
			t.Errorf("fab %d never built (no beam)", i)
		}
	}
	// Commander + 2 fabs: ideally alone × cmdr rate / total rate. Allow for
	// the one-tick lag and the fabs walking into reach.
	cr, fr := c.Def.BuildRate, fs[0].Def.BuildRate
	ideal := float64(alone) * cr / (cr + 2*fr)
	t.Logf("alone %d ticks, with 2 following fabs %d ticks (ideal %.0f)", alone, helped, ideal)
	if float64(helped) > 1.15*ideal {
		t.Fatalf("assist too slow: %d ticks vs %d alone (ideal %.0f)", helped, alone, ideal)
	}
}

// Fighters only follow. Every builder helps, also with what its own menu
// doesn't have (R5: the commander's lacks radar), like an assist order.
func TestFollowerHelpsWhateverItsMenu(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	tank := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -30))
	fab := w.SpawnUnit(defs.Get(defs.BotFabricator), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -45))
	limited := *fab.Def
	limited.Builds = []protocol.DefID{defs.MetalExtractor} // no energy plant
	fab.Def = &limited
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdFollow,
		Units: []protocol.EntityID{tank.ID, fab.ID}, Target: c.ID}})
	stepUntil(w, 4*TickRate, func() bool { return false })

	helped := false
	_, ticks := assistBuild(t, w, c, func(*Unit) {
		helped = helped || fab.building != 0
		for _, u := range []*Unit{tank, fab} {
			if u == tank && u.building != 0 {
				t.Fatalf("%s built %d though it is no builder", u.Def.Name, u.building)
			}
			if !isFollowing(u, c.ID) {
				t.Fatalf("%s lost its follow order: %v", u.Def.Name, u.Orders)
			}
		}
	})
	d := defs.Get(defs.EnergyPlant)
	want := int(math.Round(d.Cost.Metal / c.Def.BuildRate * TickRate))
	if !helped || ticks >= want {
		t.Fatalf("fabricator helped %v; plant took %d ticks, the commander alone needs %d", helped, ticks, want)
	}
}

func TestFollowersResumeFollowWhenLeaderMovesOn(t *testing.T) {
	w := New(DefaultConfig())
	c, fs := followSetup(w, defs.BotFabricator, 2)
	stepUntil(w, 4*TickRate, func() bool { return false })
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
	e := structuresOf(w, defs.EnergyPlant)[0]
	if !stepUntil(w, 5*TickRate, func() bool { return fs[0].building == e.ID && fs[1].building == e.ID }) {
		t.Fatalf("followers never started helping")
	}
	// The commander walks away, leaving the plant half built.
	move(w, c, nearDir(w, c.Pos.Norm(), -150).Scale(w.Bodies[0].Radius), false)
	built := e.Built
	stepUntil(w, 2*TickRate, func() bool { return false })
	if e.Built > built+0.05 {
		t.Errorf("plant kept growing after the leader left: %.3f → %.3f", built, e.Built)
	}
	if !stepUntil(w, 30*TickRate, func() bool { return len(c.Orders) == 0 }) {
		t.Fatalf("commander did not arrive")
	}
	stepUntil(w, 4*TickRate, func() bool { return false })
	b := w.Bodies[0]
	for i, f := range fs {
		if f.building != 0 {
			t.Errorf("fab %d still building %d", i, f.building)
		}
		if !isFollowing(f, c.ID) {
			t.Errorf("fab %d lost its follow order: %v", i, f.Orders)
		}
		if d := surfaceDist(b, f.Pos, c.Pos); d > 50 {
			t.Errorf("fab %d is %.1f from the commander, not back in its slot", i, d)
		}
	}
}

// With the economy the limit, followers add demand but no progress: the
// build runs at the same (throttled) speed as the commander alone.
func TestFollowAssistThrottled(t *testing.T) {
	run := func(fabs int) (float64, bool) {
		w := New(DefaultConfig())
		allLand(w)
		c := commander(w, 0)
		var fs []*Unit
		if fabs > 0 {
			c, fs = followSetup(w, defs.BotFabricator, fabs)
			stepUntil(w, 4*TickRate, func() bool { return false })
		}
		broke := *c.Def
		broke.Production = protocol.Cost{Metal: 2, Energy: 1e6} // metal-limited only
		broke.Storage = protocol.Cost{}
		c.Def = &broke
		w.Players[0].Metal.Stored, w.Players[0].Energy.Stored = 0, 0
		build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
		e := structuresOf(w, defs.EnergyPlant)[0]
		helped := false
		for range 10 * TickRate {
			w.Step(nil)
			for _, f := range fs {
				helped = helped || f.building == e.ID
			}
		}
		return e.Built, helped
	}
	alone, _ := run(0)
	with, helped := run(2)
	if !helped {
		t.Fatalf("followers never helped under low resources")
	}
	if alone <= 0 || alone >= 0.5 {
		t.Fatalf("setup: commander alone built %.3f, want throttled progress", alone)
	}
	if math.Abs(with-alone) > float64(0.05*alone) {
		t.Fatalf("throttled build: %.4f with followers vs %.4f alone; want the same", with, alone)
	}
}

func TestFollowAssistDeterminism(t *testing.T) {
	run := func() []uint64 {
		w := New(DefaultConfig())
		c, _ := followSetup(w, defs.BotFabricator, 3)
		stepUntil(w, 3*TickRate, func() bool { return false })
		build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
		build(w, c, defs.DefenseTurret, nearDir(w, c.Pos.Norm(), -40), true)
		var hs []uint64
		for range 20 * TickRate {
			w.Step(nil)
			hs = append(hs, w.Hash())
		}
		return hs
	}
	a, b := run(), run()
	if !slices.Equal(a, b) {
		t.Fatal("follow assist is not deterministic")
	}
}

// A leader assisting a factory's queue: its followers help the factory too.
func TestFollowersAssistLeaderFactoryAssist(t *testing.T) {
	w := New(DefaultConfig())
	c, fs := followSetup(w, defs.BotFabricator, 1)
	f := factoryFor(t, w, defs.BotFactory)
	queue(w, f, defs.BotHeavy, 5, false)
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdAssist, Units: []protocol.EntityID{c.ID}, Target: f.ID}})
	if !stepUntil(w, 15*TickRate, func() bool { return fs[0].building == f.ID }) {
		t.Fatalf("follower never helped the factory (building %d, orders %v)", fs[0].building, fs[0].Orders)
	}
	if !isFollowing(fs[0], c.ID) {
		t.Errorf("follower lost its follow order: %v", fs[0].Orders)
	}
}
