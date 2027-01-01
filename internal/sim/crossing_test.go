package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// crossWorld has two planets on one path that meet after about two minutes, and a third one.
func crossWorld(t *testing.T, landing bool) (*World, int) {
	t.Helper()
	s := planetspec.System{Home: planetspec.Spec{Name: "Two ways", Seed: 9, Radius: 300, Water: 0.1, Relief: 0.04, Metal: 24, Orbit: 20000, Angle: 40, Tilt: 12}}
	s.Add(planetspec.Moon{Kind: planetspec.Desert, Seed: 3, Radius: 250, Water: 0.02, Relief: 0.04, Metal: 12, Around: planetspec.AroundSun, Orbit: 20000, Engines: 1})
	s.Add(planetspec.Moon{Kind: planetspec.Barren, Seed: 4, Radius: 200, Relief: 0.04, Metal: 12, Around: planetspec.AroundSun, Orbit: 12000, Engines: 1})
	if !s.GoAgainst(2, 1, 40) {
		t.Fatal("they can't share a path")
	}
	s.Body(2).Angle = 70
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Sun, cfg.Landing = true, landing
	cfg.SetSystem(&s)
	in, _ := s.Meets(1)
	return New(cfg), in
}

// Two planets on one path meet when the system says, everybody knows from the start, both are gone, and with
// everybody left on them it is a tie.
func TestPlanetsMeetOnTheirOrbits(t *testing.T) {
	w, in := crossWorld(t, false)
	at := int(w.Bodies[0].hitAt)
	if d := at - in; d < -2 || d > 2 {
		t.Errorf("they meet at tick %d, the designer says %d", at, in)
	}
	for viewer := range protocol.PlayerID(3) {
		s := w.SnapshotFor(viewer)
		for i, o := range [3]protocol.BodyID{2, 1, 0} {
			if b := s.Bodies[i]; b.Hit != o || b.Crossing != (o != 0) || o != 0 && int(b.HitAt) != at {
				t.Errorf("player %d sees body %d meet %d at %d (%v)", viewer, b.ID, b.Hit, b.HitAt, b.Crossing)
			}
		}
	}
	touch := w.Bodies[0].Radius + w.Bodies[1].Radius
	rideOut(t, w, at+5, func() bool {
		if d := w.Bodies[0].Pos.Dist(w.Bodies[1].Pos); int(w.tick) < at && d < touch-0.01 {
			t.Fatalf("they touch at tick %d already", w.tick)
		}
		return w.Bodies[0].broken
	})
	if !w.Bodies[1].broken || w.Bodies[2].broken || int(w.tick) > at+1 {
		t.Errorf("tick %d: gone are %v %v %v", w.tick, w.Bodies[0].broken, w.Bodies[1].broken, w.Bodies[2].broken)
	}
	w.Step(nil)
	if !w.gameOver || w.winner != 0 {
		t.Errorf("over %v, won by %d, want a tie", w.gameOver, w.winner)
	}
}

// Whoever got away to another planet in time has won.
func TestMeetingIsWonByWhoGetsAway(t *testing.T) {
	w, _ := crossWorld(t, false)
	for _, u := range w.Units {
		if u.Owner == 2 {
			u.Body, u.Pos = 3, u.Pos.Norm().Scale(w.Bodies[2].Radius)
		}
	}
	rideOut(t, w, 6000, func() bool { return w.gameOver })
	if w.winner != 2 {
		t.Errorf("won by %d, want 2", w.winner)
	}
}

// The clock starts with the match: they stand still while everybody looks for a place to land.
func TestMeetingWaitsForLanding(t *testing.T) {
	w, in := crossWorld(t, true)
	from := w.Bodies[0].Pos
	for w.landing.on {
		w.Step(nil)
		if d := w.Bodies[0].Pos.Dist(from); w.landing.on && (d > 1e-6 || w.Bodies[0].Vel != mathx.Vec3{}) {
			t.Fatalf("tick %d: moved %f", w.tick, d)
		}
		if d := int(w.Bodies[0].hitAt-w.tick) - in; d < -3 || d > 3 {
			t.Fatalf("tick %d: %d to go, want %d", w.tick, w.Bodies[0].hitAt-w.tick, in)
		}
	}
	rideOut(t, w, in+5, func() bool { return w.Bodies[0].broken })
}

// A planet that is pushed away in time doesn't meet the other.
func TestPushedOffItsPath(t *testing.T) {
	w, _ := crossWorld(t, false)
	w.Step(ramTo(1, engines(w, 1, 2, 1), 3, mathx.V3(0, 1, 0)))
	if s := w.Snapshot(); s.Bodies[0].Hit != 0 || s.Bodies[0].Crossing || s.Bodies[1].Crossing || s.Bodies[1].Hit == 0 {
		t.Errorf("after one is sent off: %+v, %+v", s.Bodies[0], s.Bodies[1])
	}
	rideOut(t, w, 8000, func() bool { return w.Bodies[1].broken })
	if w.Bodies[0].broken {
		t.Error("the one that stayed is gone too")
	}
}

// The premade system gives a quarter of an hour.
func TestCollisionCourse(t *testing.T) {
	for _, s := range planetspec.Premade() {
		if s.Against(1) == 0 {
			continue
		}
		cfg := DefaultConfig()
		cfg.Sun = true
		cfg.SetSystem(&s)
		w := New(cfg)
		if got := float64(w.Bodies[0].hitAt) / (60 * TickRate); got < 14.5 || got > 15.5 {
			t.Errorf("%s: %.1f minutes", s.Home.Name, got)
		}
		return
	}
	t.Error("there is none")
}
