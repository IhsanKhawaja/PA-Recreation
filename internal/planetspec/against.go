package planetspec

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Planets on one path. Two bodies can share an orbit when one of them goes around the other way
// (Spec.Back): half a turn or so later they meet, and that is the end of both. It is a clock for
// the match, and the only case in which two bodies of a system may be in each other's way: a
// system in which others would meet is refused, since nobody would have meant that.

// How long something takes for a turn, in ticks for each world unit of its orbit: around the sun,
// and around another body (sim/designed.go).
const (
	SunYear  = 3.0
	MoonYear = 3.6
)

// Against is the body that shares body n's path and comes toward it, or 0.
func (s *System) Against(n int) int {
	for m := 1; m <= s.Bodies(); m++ {
		if m != n && s.meet(m, n) {
			return m
		}
	}
	return 0
}

// meet reports whether bodies m and n are on one path in opposite directions, and nothing circles
// either, since that would be swept away before.
func (s *System) meet(m, n int) bool {
	a, b := s.Body(m), s.Body(n)
	return a.Back != b.Back && a.Tilt == b.Tilt && a.Angle != 0 && b.Angle != 0 &&
		s.OrbitOf(m) == s.OrbitOf(n) && s.Parent(m) == s.Parent(n) && !s.hasMoons(m) && !s.hasMoons(n)
}

func (s *System) hasMoons(n int) bool {
	for m := 1; m <= s.Bodies(); m++ {
		if m != n && s.Parent(m) == n {
			return true
		}
	}
	return false
}

// CanGoAgainst reports whether body n can be put on body m's path, the other way around.
func (s *System) CanGoAgainst(n, m int) bool {
	return n != m && n >= 1 && m >= 1 && n <= s.Bodies() && m <= s.Bodies() && !s.hasMoons(n) && !s.hasMoons(m) &&
		(s.Against(m) == 0 || s.Against(m) == n) && !s.Within(m, n)
}

// GoAgainst puts body n on body m's path, across from it, so that they come toward each other.
// at is where a match finds m, in degrees, if m doesn't say. It reports whether it can.
func (s *System) GoAgainst(n, m int, at float64) bool {
	if !s.CanGoAgainst(n, m) {
		return false
	}
	a, b := s.Body(m), s.Body(n)
	if a.Angle == 0 {
		a.Angle = wholeTurn(at)
	}
	b.Around = around(n, s.Parent(m))
	b.Orbit, b.Tilt, b.Back, b.Angle = s.OrbitOf(m), a.Tilt, !a.Back, wholeTurn(a.Angle+180)
	return true
}

// wholeTurn is deg as an Angle: more than 0, up to 360, in whole degrees.
func wholeTurn(deg float64) float64 {
	deg = math.Mod(math.Round(deg), 360)
	if deg <= 0 {
		deg += 360
	}
	return deg
}

// TurnBack has body n go around the other way, and reports whether it does now. One that shares a
// path leaves it: then both would go the same way.
func (s *System) TurnBack(n int) bool {
	b, shared := s.Body(n), s.Against(n) > 0
	if b.Back = !b.Back; shared {
		*s = s.Settle(0)
	}
	return b.Back
}

// SetOrbit puts body n at orbit o, and what shares its path too.
func (s *System) SetOrbit(n int, o float64) {
	m := s.Against(n)
	if s.Body(n).Orbit = o; m > 0 {
		s.Body(m).Orbit = o
	}
}

// SetTilt is SetOrbit for the tilt of the orbit.
func (s *System) SetTilt(n int, deg float64) {
	m := s.Against(n)
	if s.Body(n).Tilt = deg; m > 0 {
		s.Body(m).Tilt = deg
	}
}

// year is how long body n takes for a turn, in ticks.
func (s *System) year(n int) float64 {
	if s.Parent(n) == 0 {
		return math.Round(float64(SunYear * s.OrbitOf(n)))
	}
	return math.Round(float64(MoonYear * s.OrbitOf(n)))
}

// Meets is how many ticks into a match body n and the one that shares its path touch, and ok
// whether there is one.
func (s *System) Meets(n int) (ticks int, ok bool) {
	m := s.Against(n)
	if m == 0 {
		return 0, false
	}
	a, b := s.Body(n), s.Body(m)
	if a.Back {
		a, b = b, a
	}
	apart := math.Mod(b.Angle-a.Angle+720, 360) * math.Pi / 180 // as a goes, until it is where b began
	touch := float64(2 * mathx.Asin(math.Min((a.Radius+b.Radius)/float64(2*s.OrbitOf(n)), 1)))
	if apart <= touch || apart >= 2*math.Pi-touch {
		return 0, true
	}
	return int((apart - touch) / (4 * math.Pi) * s.year(n)), true
}
