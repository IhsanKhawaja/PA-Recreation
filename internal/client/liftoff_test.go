package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The client's rocket is where the sim's is; its pad stands empty and has the next one ready
// before that may leave; and the launch is heard once, then the clamps, then that it is ready.
func TestLaunchSeenAndHeard(t *testing.T) {
	w := sim.New(sim.DefaultConfig())
	pad := w.SpawnUnit(defs.Get(defs.OrbitalLauncher), 1, 1, w.Units[0].Pos)
	a := audible()
	a.cfg.TickRate = sim.TickRate
	a.curr = w.Snapshot()
	b := w.Body(1)
	a.cam = NewOrbitCamera(b.Radius)
	a.cam.Dir, a.cam.Dist = vec(pad.Pos.Norm()), 2*b.Radius
	step := func(cmds ...protocol.Command) {
		p := w.Player(1)
		p.Metal.Capacity, p.Energy.Capacity, p.Metal.Stored, p.Energy.Stored = 1e9, 1e9, 1e9, 1e9
		w.Step(cmds)
		prev := a.curr
		a.curr = w.Snapshot()
		a.noteLiftoffs(prev, a.curr)
		a.audioSnapshot(prev, a.curr)
	}
	find := func() *protocol.UnitState {
		for i := range a.curr.Units {
			if u := &a.curr.Units[i]; u.Def == defs.OrbitalProbe {
				return u
			}
		}
		return nil
	}
	step(protocol.Command{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{pad.ID}, Def: defs.OrbitalProbe, Count: 1})
	for i := 0; find() == nil; i++ {
		if i > 4000 {
			t.Fatal("nothing was launched")
		}
		if a.padOf(pad.ID, 0) != 1 {
			t.Fatal("no rocket stands on the pad")
		}
		step()
	}
	a.audio.later = nil
	from, top := find().Pos.Len(), sim.OrbitRadius(b)
	if want := pad.Pos.Len() + lookgen.RocketTop*pad.Def.Radius; math.Abs(from-want) > 0.5 {
		t.Errorf("the payload begins at %.1f; the tip of the rocket is at %.1f", from, want)
	}
	ticks, heard := 0, map[sfxID]int{}
	for ; find().Launch > 0; ticks++ {
		u := find()
		if u.Launch <= 1 {
			if at, want := (u.Pos.Len()-from)/(top-from), LaunchClimb(float64(ticks)/sim.TickRate); math.Abs(at-want) > 0.02 {
				t.Errorf("tick %d: the sim is %.3f of the way up, the client says %.3f", ticks, at, want)
			}
		}
		if k, want := a.padOf(pad.ID, 0), mathx.Clamp((float64(ticks)/sim.TickRate-padEmpty)/(padRocket-padEmpty), 0, 1); math.Abs(k-want) > 0.05 {
			t.Errorf("tick %d: %.2f of a rocket on the pad, not %.2f", ticks, k, want)
		}
		step()
	}
	for _, c := range a.audio.later {
		heard[c.id]++
	}
	if heard[sfxPlaced] != 2 || heard[sfxFinished] != 1 || heard[sfxLiftoff] != 0 {
		t.Errorf("heard on the way: %v", heard)
	}
}

// A launch is heard when it happens, not when a rocket comes into sight halfway up.
func TestLiftoffHeard(t *testing.T) {
	a := audible()
	was := a.curr
	for _, c := range []struct {
		launch float64
		n      int
	}{{0.01, 1}, {0.5, 0}} {
		a.audio.later = nil
		now := was
		now.Units = []protocol.UnitState{{ID: 9, Def: defs.OrbitalProbe, Owner: 2, Body: 1, Built: 1, Health: 1, MaxHealth: 1, Launch: c.launch, Pos: mathx.V3(0, 520, 0)}}
		a.audioSnapshot(was, now)
		if n := len(a.audio.later); n != c.n || n == 1 && a.audio.later[0].id != sfxLiftoff {
			t.Errorf("launch %.2f: heard %v", c.launch, a.audio.later)
		}
	}
}

// A unit under a spent rocket is said to be hit by that, and not to be under attack; and the
// landing is heard.
func TestRocketHitTold(t *testing.T) {
	was := snap(100, au(5, 1, defs.VehicleTank, 100))
	was.Units[0].Body, was.Units[0].Pos = 1, mathx.V3(0, 500, 0)
	was.Falls = []protocol.FallState{{ID: 9, Owner: 1, Body: 1, From: mathx.V3(0, 650, 0), To: mathx.V3(8, 500, 0), Reach: 15, Left: 1}}
	now := snap(101, au(5, 1, defs.VehicleTank, 40))
	now.Units[0].Body, now.Units[0].Pos = 1, mathx.V3(0, 500, 0)
	var tr alertTracker
	if got := tr.note(was, now, 1, alertCat); len(got) != 1 || got[0].Kind != alertDamage || got[0].Text != string(defs.VehicleTank)+" hit by a falling rocket" {
		t.Errorf("alerts %v", got)
	}
	a := audible()
	a.audio.later = nil
	a.audioSnapshot(was, now)
	if len(a.audio.later) != 1 || a.audio.later[0].id != sfxBoom {
		t.Errorf("heard %v", a.audio.later)
	}
	now.Falls = was.Falls // still up there: shot at
	tr = alertTracker{}
	if got := tr.note(was, now, 1, alertCat); len(got) != 1 || got[0].Text == string(defs.VehicleTank)+" hit by a falling rocket" {
		t.Errorf("alerts before it is down: %v", got)
	}
}
