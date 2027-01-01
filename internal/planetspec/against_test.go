package planetspec

import (
	"strings"
	"testing"
)

// Two planets share a path only on purpose: in opposite directions, with nothing around them.
func TestOnePath(t *testing.T) {
	s := Default().System()
	m := s.NewMoon(5)
	m.Around, m.Orbit, m.Tilt, m.Radius = AroundSun, 20000, 3, 400
	s.Add(m)
	s.Add(s.NewMoon(6)) // around the first
	if s.CanGoAgainst(2, 1) || s.GoAgainst(2, 1, 40) {
		t.Fatal("a planet with a moon can have another on its path: the moon would be hit")
	}
	s.Remove(1)
	if !s.GoAgainst(2, 1, 40) {
		t.Fatal("the second planet can't be put on the first one's path")
	}
	if err := s.Check(); err != nil {
		t.Fatalf("two planets on one path: %v", err)
	}
	if s.Against(1) != 2 || s.Against(2) != 1 || s.Body(2).Angle != 220 || s.Body(1).Angle != 40 || s.OrbitOf(2) != UsualSunOrbit {
		t.Fatalf("not across from each other: %+v", s.Moon[0])
	}
	if f := s.Fit(); f != s {
		t.Error("Fit changes it")
	}
	if f := s.Settle(0); f != s {
		t.Errorf("Settle moves them apart: %v and %v", f.OrbitOf(1), f.OrbitOf(2))
	}
	b, err := s.Encode()
	if err != nil || !strings.Contains(string(b), `"version": 8`) {
		t.Fatalf("file: %v\n%s", err, b)
	}
	if d, err := Decode(b); err != nil || d != s {
		t.Fatalf("the file gives back something else: %v", err)
	}
	code, err := s.Code()
	if d, err2 := FromCode(code); err != nil || err2 != nil || d != s {
		t.Fatalf("the share code gives back something else: %v, %v", err, err2)
	}

	moved := s
	moved.SetOrbit(1, 15000)
	a, b2 := moved.Settle(1), moved.Settle(2)
	if moved.OrbitOf(2) != 15000 || a.OrbitOf(2) != 15000 || b2.OrbitOf(1) != 15000 {
		t.Error("moved farther out, they aren't on one path any more")
	}
	// A third planet comes too close: it makes room, and they stay together.
	third := s
	n := third.NewMoon(9)
	n.Around, n.Orbit, n.Radius = AroundSun, 12300, 600
	third.Add(n)
	for keep := 0; keep <= 3; keep++ {
		if f := third.Settle(keep); f.Check() != nil || f.Against(1) != 2 {
			t.Errorf("with a third planet in the way, kept %d: %v, orbits %v %v %v", keep, f.Check(), f.OrbitOf(1), f.OrbitOf(2), f.OrbitOf(3))
		}
	}
	if f := third.Settle(0); f.CanGoAgainst(3, 1) {
		t.Error("three planets fit on one path")
	}

	both := s
	both.Body(2).Back = false
	if both.Check() == nil {
		t.Error("two planets on one path in the same direction are fine")
	}
	both = s
	if both.TurnBack(2) || both.Check() != nil || both.OrbitOf(1) == both.OrbitOf(2) {
		t.Errorf("turned around, it stays on the path: %v", both.Check())
	}
	tilted := s
	tilted.Body(2).Tilt = 5
	if tilted.Check() == nil {
		t.Error("paths that cross in two points only are fine")
	}
	with := s
	moon := with.NewMoon(3)
	moon.Around, moon.Orbit = 2, 2000
	with.Add(moon)
	if with.Check() == nil {
		t.Error("one of them has a moon, and that is fine")
	}
}

// Meets tells when they touch.
func TestMeets(t *testing.T) {
	all := Premade()
	s := all[len(all)-1]
	ticks, ok := s.Meets(1)
	if other, _ := s.Meets(2); !ok || other != ticks {
		t.Fatalf("planet 1 meets planet 2 after %d ticks, planet 2 planet 1 after %d", ticks, other)
	}
	if min := float64(ticks) / 20 / 60; min < 14.5 || min > 15.5 {
		t.Errorf("%s: they meet after %.1f minutes, want about 15", s.Home.Name, min)
	}
	if s.Home.HashMoon() == s.Moon[0].HashMoon() {
		t.Error("the two have the same hash")
	}
	// Nearer to each other on that side it is sooner, and the other way around later.
	near, far := s, s
	near.Moon[0].Angle, far.Moon[0].Angle = 180, 360
	a, _ := near.Meets(1)
	b, _ := far.Meets(1)
	if a >= ticks || b <= ticks {
		t.Errorf("a quarter turn apart %d ticks, half a turn %d, three quarters %d", a, ticks, b)
	}
	if _, ok := Premade()[0].Meets(1); ok {
		t.Error("planets that share no path meet")
	}
}
