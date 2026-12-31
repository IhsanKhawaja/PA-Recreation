package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// teamsAre sets the players' teams for a test, from player 1 on.
func teamsAre(t *testing.T, teams ...uint8) {
	s := protocol.Snapshot{}
	for i, n := range teams {
		s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Team: n, Alive: true})
	}
	learnTeams(&s)
	t.Cleanup(func() { learnTeams(&protocol.Snapshot{}) })
}

func zoneAt(p protocol.PlayerID, body protocol.BodyID, dir mathx.Vec3, chosen bool) protocol.LandingZone {
	c := dir.Norm().Scale(500)
	return protocol.LandingZone{Player: p, Body: body, Center: c, Spot: c, Radius: 130, Chosen: chosen}
}

// A pod comes from far away in the sky, never goes up again or into the ground, and is upright
// on its spot when the sim says that the commander is down.
func TestPodComesDown(t *testing.T) {
	s := protocol.Snapshot{Landing: protocol.LandingState{On: true, Stage: protocol.LandingDrop, Zones: []protocol.LandingZone{
		zoneAt(1, 1, mathx.V3(0.2, 1, 0.1), true), zoneAt(1, 2, mathx.V3(1, 0, 0), false), zoneAt(2, 1, mathx.V3(0, 1, 0.4), true)}}}
	sky := mathx.V3(0, 0, -1)
	was := math.Inf(1)
	for left := protocol.DropTicks; left > 0; left-- {
		s.Landing.TicksLeft = left - 1 // the snapshot at the end of the tick that is drawn
		for _, alpha := range []float64{0, 0.5} {
			all := falls(&s, alpha)
			if len(all) != 2 || all[1].owner != 2 {
				t.Fatalf("%d ticks left: %+v", left, all)
			}
			d := all[0]
			pos, nose := d.at(sky, 500)
			up := d.spot.Norm()
			high := pos.Dot(up) - d.spot.Len()
			if high >= was || high < 0 {
				t.Fatalf("%d ticks left: %.1f over the ground, was %.1f", left, high, was)
			}
			if was = high; math.Abs(nose.Len()-1) > 1e-9 || nose.Dot(up) <= 0 {
				t.Fatalf("%d ticks left: the nose points %v", left, nose)
			}
		}
	}
	if was > 12 {
		t.Errorf("%.1f over the ground half a tick before it is down", was)
	}
	end := fall{spot: s.Landing.Zones[0].Spot}
	if pos, nose := end.at(sky, 500); pos.Dist(end.spot) > 1e-9 || nose.AngleTo(end.spot.Norm()) > 1e-6 {
		t.Errorf("it lands at %v with its nose to %v", pos, nose)
	}
	s.Landing.Stage = protocol.LandingCountdown
	if len(falls(&s, 0)) != 0 {
		t.Error("pods before the countdown is over")
	}
}

// The camera shows a team's zones all at once, and a player without allies the own one.
func TestTeamView(t *testing.T) {
	teamsAre(t, 1, 2, 1, 1)
	own := zoneAt(1, 1, mathx.V3(0, 1, 0), false)
	zones := []protocol.LandingZone{own, zoneAt(2, 1, mathx.V3(0, -1, 0), false), zoneAt(3, 1, mathx.V3(0.7, 1, 0), true), zoneAt(4, 2, mathx.V3(0, 0, 1), true)}
	over, dist := teamView(own, zones, 500)
	if a, b := over.AngleTo(own.Center), over.AngleTo(zones[2].Center); a >= b || b > 0.5 || dist < landingView || dist > teamViewMost {
		t.Errorf("%.2f from the own zone, %.2f from the ally's, %.2f out", a, b, dist)
	}
	if got := alliesOn(protocol.LandingState{Zones: zones}, 2, 1); len(got) != 1 || got[0] != 4 {
		t.Errorf("on planet 2 are the allies %v", got)
	}
	if over, dist = teamView(own, zones[:2], 500); over != own.Center || dist != landingView {
		t.Errorf("alone: over %v, %.2f out", over, dist)
	}
}

// Through the countdown and the drop the camera flies to the team and then to the own pod, and
// when that is down it leans back; the pod's shell comes off.
func TestCameraFollowsTheDrop(t *testing.T) {
	teamsAre(t, 1, 2)
	a := &App{look: &lookRenderer{q: QualityHigh, fx: newLookFX(QualityHigh), bodies: map[protocol.BodyID]*lookBody{}}, cam: NewOrbitCamera(500), focus: 1}
	a.cfg.TickRate = 20
	a.cam.Upright()
	z := zoneAt(1, 1, mathx.V3(1, 0.6, 0.3), true)
	at := func(on bool, stage protocol.LandingStage, left int) protocol.Snapshot {
		s := protocol.Snapshot{Viewer: 1, Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
		if on {
			s.Landing = protocol.LandingState{On: true, Stage: stage, TicksLeft: left, Zones: []protocol.LandingZone{z}}
		} else {
			s.Units = []protocol.UnitState{{ID: 1, Owner: 1, Def: commanderDef, Body: 1, Built: 1, Pos: z.Spot, Forward: z.Spot.AnyPerp()}}
		}
		return s
	}
	step := func(s protocol.Snapshot) {
		a.prev, a.curr = a.curr, s
		a.noteLanding(a.prev, a.curr)
	}
	fly := func() {
		for range 200 {
			a.flight.frame(&a.cam, 1.0/60)
		}
	}
	a.curr = at(true, protocol.LandingChoice, 9)
	step(at(true, protocol.LandingCountdown, protocol.CountdownTicks))
	if !a.flight.on {
		t.Fatal("the countdown begins and the camera stays")
	}
	fly()
	if d := mvec(a.cam.Dir).AngleTo(z.Center); d > 0.01 {
		t.Errorf("%.2f rad from the zone in the countdown", d)
	}
	step(at(true, protocol.LandingDrop, protocol.DropTicks))
	fly()
	if math.Abs(a.cam.EffectiveTilt()-dropLean) > 1e-6 || math.Abs(a.cam.Dist-dropView*500) > 1 {
		t.Errorf("the drop: tilt %.2f, %.0f out", a.cam.EffectiveTilt(), a.cam.Dist)
	}
	c := a.cam.Camera3D()
	a.curr.Landing.TicksLeft = protocol.DropTicks / 2
	if up := a.podGaze(mvec(c.Position), mvec(c.Target)); up <= 0.05 || up > 0.42 {
		t.Errorf("the camera looks up %.2f rad half way down", up)
	}
	step(at(false, 0, 0))
	if up := a.podGaze(mvec(c.Position), mvec(c.Target)); up != 0 {
		t.Errorf("it still looks up %.2f rad", up)
	}
	n := 0
	for _, s := range a.rockets.stages {
		if s.part == lookgen.PodPetal {
			n++
		}
	}
	if fly(); a.cam.TiltOff != 0 || n != 4 || !a.input.sel.has(1) {
		t.Errorf("down: tilt %.2f, %d parts of the shell, selection %v", a.cam.TiltOff, n, a.input.sel)
	}
}
