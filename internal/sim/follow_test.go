package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// G5: followers spread over slots behind the target, keep up with it, don't
// block it, settle when it stops and stop when it dies.

// followSetup spawns n units of def behind player 0's commander and tells
// them all (one command) to follow it. The commander faces its default
// forward; the followers start in a loose row behind it.
func followSetup(w *World, def protocol.DefID, n int) (*Unit, []*Unit) {
	allLand(w)
	c := commander(w, 0)
	var fs []*Unit
	var ids []protocol.EntityID
	for i := range n {
		f := w.SpawnUnit(defs.Get(def), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), float64(-30-15*i)))
		fs = append(fs, f)
		ids = append(ids, f.ID)
	}
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdFollow, Units: ids, Target: c.ID}})
	return c, fs
}

// faceRoute turns u to face along the leader route (the nearDir tangent), so
// the followers' slots (behind it) sit on the route's back side whatever the
// start; otherwise the commander drives through followers placed on its path.
func faceRoute(w *World, u *Unit) {
	dir := u.Pos.Norm()
	_, fwd := advance(dir, nearDir(w, dir, 1).Sub(dir).ProjectOnPlane(dir).Norm(), 0)
	w.place(u, w.Body(u.Body), dir, fwd)
}

// leaderRoute queues the commander out dist along +X, then back past where it
// started (so followers that trailed it end up in front of it on the way back).
func leaderRoute(w *World, c *Unit, dist float64) {
	r := w.Bodies[0].Radius
	start := c.Pos.Norm()
	move(w, c, nearDir(w, start, dist).Scale(r), false)
	move(w, c, nearDir(w, start, -dist/2).Scale(r), true)
}

// leaderTicks runs the route and returns how many ticks the commander took.
func leaderTicks(t *testing.T, w *World, c *Unit, each func()) int {
	t.Helper()
	leaderRoute(w, c, 250)
	n := 0
	for len(c.Orders) > 0 {
		if n > 180*TickRate {
			t.Fatalf("commander did not finish its route")
		}
		w.Step(nil)
		n++
		if each != nil {
			each()
		}
	}
	return n
}

func TestFollowSpreadKeepsUpWithoutBlocking(t *testing.T) {
	for _, tc := range []struct {
		def     protocol.DefID
		maxDist float64 // follower-commander distance allowed while it moves
	}{
		// Scrappers (40) are faster than the commander (30): they keep their slots.
		{defs.BotRaider, 60},
		// Tanks (20) are slower: they trail by up to the speed gap times the
		// leg time (10/s × ~9 s), then catch up when it turns back or stops.
		{defs.VehicleTank, 130},
	} {
		t.Run(defs.Get(tc.def).Name, func(t *testing.T) {
			// Baseline: the commander alone.
			w0 := New(DefaultConfig())
			allLand(w0)
			alone := leaderTicks(t, w0, commander(w0, 0), nil)

			w := New(DefaultConfig())
			// faceRoute makes the result independent of where the commander
			// spawns (it used to depend on its start heading vs the route).
			allLand(w)
			faceRoute(w, commander(w, 0))
			c, fs := followSetup(w, tc.def, 5)
			stepUntil(w, 8*TickRate, func() bool { return false }) // take up the slots
			b := w.Bodies[0]
			maxD, minGap, minLead := 0.0, math.Inf(1), math.Inf(1)
			with := leaderTicks(t, w, c, func() {
				for i, f := range fs {
					maxD = math.Max(maxD, surfaceDist(b, f.Pos, c.Pos))
					minLead = math.Min(minLead, surfaceDist(b, f.Pos, c.Pos)-f.Def.Radius-c.Def.Radius)
					for _, g := range fs[i+1:] {
						minGap = math.Min(minGap, surfaceDist(b, f.Pos, g.Pos)-f.Def.Radius-g.Def.Radius)
					}
				}
			})
			t.Logf("commander route: %d ticks alone, %d with followers; max follower distance %.1f, min gap between followers %.2f, to commander %.2f",
				alone, with, maxD, minGap, minLead)
			if float64(with) > float64(1.10*float64(alone)) {
				t.Errorf("followers slowed the commander: %d ticks vs %d alone (> 10%%)", with, alone)
			}
			if maxD > tc.maxDist {
				t.Errorf("a follower got %.1f from the moving commander (max %.0f)", maxD, tc.maxDist)
			}
			// Moving units overlap briefly while pressing past each other
			// (separation corrects half an overlap per tick): the same 5
			// units on a plain out-and-back group move reach a min gap of
			// about -r·0.67 (-3.9 scouts, -4.0 tanks). Tanks can't step aside, so
			// they get in each other's way more when the commander turns back.
			// Stacked is about -2r.
			r := defs.Get(tc.def).Radius
			lim := -0.75 * r
			if defs.Get(tc.def).TurnAccel > 0 {
				lim = -1.1 * r
			}
			if minGap < lim {
				t.Errorf("followers stacked: min gap %.2f (limit %.2f)", minGap, lim)
			}
			// The commander drives back through where its followers were:
			// they step aside (aroundLeader) and give way (separation).
			if lim := -0.5 * r; minLead < lim {
				t.Errorf("a follower overlapped the commander: gap %.2f (limit %.2f)", minLead, lim)
			}
		})
	}
}

func TestFollowSettlesWhenLeaderStops(t *testing.T) {
	w := New(DefaultConfig())
	c, fs := followSetup(w, defs.VehicleTank, 5)
	leaderTicks(t, w, c, nil)
	stepUntil(w, 15*TickRate, func() bool { return false })
	before := make([]mathx.Vec3, len(fs))
	for i, f := range fs {
		before[i] = f.Pos
	}
	stepUntil(w, 3*TickRate, func() bool { return false })
	b := w.Bodies[0]
	ring := c.Def.Radius + FollowGap + float64(4*fs[0].Def.Radius) + FollowSpacing
	for i, f := range fs {
		if len(f.Orders) != 1 || f.Orders[0].Kind != OrderFollow {
			t.Errorf("follower %d is not holding: %+v", i, f.Orders)
		}
		if d := surfaceDist(b, f.Pos, before[i]); d > 0.5 {
			t.Errorf("follower %d still moving: %.2f in 3 s", i, d)
		}
		if d := surfaceDist(b, f.Pos, c.Pos); d > ring+FollowResume {
			t.Errorf("follower %d settled %.1f from the commander (max %.1f)", i, d, ring+FollowResume)
		}
		for j, g := range fs[i+1:] {
			if gap := surfaceDist(b, f.Pos, g.Pos) - f.Def.Radius - g.Def.Radius; gap < -0.5 {
				t.Errorf("followers %d and %d settled overlapping (gap %.2f)", i, i+1+j, gap)
			}
		}
	}
	q := snapUnit(t, w.Snapshot(), fs[0].ID).OrderQueue
	if len(q) != 1 || q[0].Kind != protocol.OrderFollow || q[0].Target != c.ID || q[0].Pos != c.Pos {
		t.Errorf("snapshot order queue: %+v, want one follow of %d at its position", q, c.ID)
	}
}

func TestFollowEndsWhenTargetDiesMidMove(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	leader := w.SpawnUnit(defs.Get(defs.VehicleAA), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 60))
	var fs []*Unit
	var ids []protocol.EntityID
	for i := range 4 {
		f := w.SpawnUnit(defs.Get(defs.VehicleAA), c.Owner, c.Body, nearDir(w, leader.Pos.Norm(), float64(-20-12*i)))
		fs, ids = append(fs, f), append(ids, f.ID)
	}
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdFollow, Units: ids, Target: leader.ID}})
	move(w, leader, nearDir(w, leader.Pos.Norm(), 300).Scale(w.Bodies[0].Radius), false)
	stepUntil(w, 3*TickRate, func() bool { return false })
	moving := 0
	for _, f := range fs {
		if f.moving() {
			moving++
		}
	}
	if moving == 0 {
		t.Fatalf("no follower is chasing the moving leader")
	}
	leader.Health = 0
	w.Step(nil) // removeDead
	at := make([]mathx.Vec3, len(fs))
	for i, f := range fs {
		at[i] = f.Pos
	}
	stepUntil(w, 2*TickRate, func() bool { return false })
	b := w.Bodies[0]
	for i, f := range fs {
		if len(f.Orders) != 0 {
			t.Errorf("follower %d kept orders after the target died: %+v", i, f.Orders)
		}
		if d := surfaceDist(b, f.Pos, at[i]); d > 2 {
			t.Errorf("follower %d moved %.1f after the target died", i, d)
		}
	}
}

func TestFollowSlotsDistinctAndBehind(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	b := w.Bodies[0]
	up := c.Pos.Norm()
	fwd := c.Forward.ProjectOnPlane(up).Norm()
	const r = 6.0
	var slots []mathx.Vec3
	for k := range 20 {
		s := followSlot(b, c, k, r)
		if d := s.Norm().ProjectOnPlane(up).Norm().Dot(fwd); d > 0.2 {
			t.Errorf("slot %d is in front of the target (dot %.2f)", k, d)
		}
		if d := surfaceDist(b, s, c.Pos); d < c.Def.Radius+r+FollowGap-0.01 {
			t.Errorf("slot %d only %.1f from the target", k, d)
		}
		for j, o := range slots {
			if d := surfaceDist(b, s, o); d < 2*r+FollowSpacing-0.5 {
				t.Errorf("slots %d and %d only %.1f apart", j, k, d)
			}
		}
		slots = append(slots, s)
	}
}
