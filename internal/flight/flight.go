// Package flight is the way ships take between two planets. The simulation moves
// them along it, and the client draws it ahead of them.
//
// After Planetary Annihilation: Titans a ship doesn't fly straight at the other
// planet. It leaves along its orbit, swings around its planet while it climbs, and
// comes into the other one's orbit along that orbit, not from straight above. Both
// ends move, so the way is not worked out once: every step aims anew, and only its
// shape is here, without any speed.
package flight

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Sphere is something that ships go around: a planet's orbit, or the sun.
type Sphere struct {
	At mathx.Vec3
	R  float64
}

const (
	bend     = 1.0 / 150 // how far a ship turns on its way, radians per world unit
	bendNear = 3.0       // and at least this much over the distance that is left, or it could circle its goal for ever
	climb    = 0.18      // how steeply it leaves its orbit
	along    = 0.5       // how much of the way in is along the orbit there
	alongMax = 260.0     // from this far away
	straight = 45.0      // and the last bit goes right there
	rise     = 0.7       // how steeply what starts below an orbit, an aircraft, climbs up to it
	swing    = 0.35      // how much it prefers the way planets go around, when the other one is straight above
)

// Leave is the heading in which a ship at pos over a planet at center sets off for aim.
func Leave(center, pos, aim mathx.Vec3) mathx.Vec3 {
	up := pos.Sub(center).Norm()
	side := up.Cross(mathx.V3(0, 1, 0))
	dir := aim.Sub(pos).Norm().ProjectOnPlane(up).Add(side.Scale(swing))
	if dir.Len() < 1e-6 {
		dir = up.AnyPerp()
	}
	return dir.Norm().Add(up.Scale(climb)).Norm()
}

// Step moves a ship at pos, heading for dir, by step world units towards aim, a place in
// the orbit around center, and goes around the spheres in the way. It returns its new place and
// heading. A ship no farther than step from aim is there.
func Step(pos, dir, aim, center mathx.Vec3, step float64, spheres []Sphere) (at, heading mathx.Vec3, there bool) {
	off := aim.Sub(pos)
	dist := off.Len()
	if dist <= step {
		return aim, dir, true
	}
	// Coming in: not at the place itself, but at one beside it, on the side it comes from.
	want := off
	if over := aim.Sub(center); over != (mathx.Vec3{}) {
		flat := off.Neg().ProjectOnPlane(over.Norm())
		if l := flat.Len(); l > 1e-9 {
			want = want.Add(flat.Scale(float64(along*math.Min(math.Max(dist-straight, 0), alongMax)) / l))
		}
	}
	want = Around(pos, want.Norm(), spheres)
	dir = turn(dir, want, float64(step*math.Max(bend, bendNear/dist)))
	dir = Around(pos, dir, spheres)
	for i := range spheres {
		// Well inside: an aircraft that starts below the orbit. It climbs there.
		if rel := pos.Sub(spheres[i].At); rel.Len() < spheres[i].R-step && rel != (mathx.Vec3{}) {
			up := rel.Norm()
			if v := dir.Dot(up); v < rise {
				dir = dir.Add(up.Scale(rise - v)).Norm()
			}
			return pos.Add(dir.Scale(step)), dir, false
		}
	}
	return Outside(pos.Add(dir.Scale(step)), spheres), dir, false
}

// turn brings dir nearer to want by about ang radians.
func turn(dir, want mathx.Vec3, ang float64) mathx.Vec3 {
	side := want.ProjectOnPlane(dir)
	l := side.Len()
	if dir.Dot(want) > 0 && l <= ang {
		return want
	}
	if l < 1e-6 { // straight back
		side, l = dir.AnyPerp(), 1
	}
	return dir.Add(side.Scale(math.Min(ang, 1) / l)).Norm()
}

// Around takes the inward part out of dir for every sphere that pos is on, so that a ship
// slides along it. Heading straight for the middle, it turns to a fixed side.
func Around(pos, dir mathx.Vec3, spheres []Sphere) mathx.Vec3 {
	for i := range spheres {
		rel := pos.Sub(spheres[i].At)
		if rel.Len() > float64(spheres[i].R*(1+1e-9)) || dir.Dot(rel) >= 0 {
			continue
		}
		n := rel.Norm()
		t := dir.ProjectOnPlane(n)
		if t.Len() < 1e-6 {
			t = n.AnyPerp()
		}
		dir = t.Norm()
	}
	return dir
}

// Outside pushes pos out onto any sphere that it is in.
func Outside(pos mathx.Vec3, spheres []Sphere) mathx.Vec3 {
	for i := range spheres {
		rel := pos.Sub(spheres[i].At)
		if rel.Len() < spheres[i].R && rel != (mathx.Vec3{}) {
			pos = spheres[i].At.Add(rel.Norm().Scale(spheres[i].R))
		}
	}
	return pos
}

// Spool is how many seconds a ship takes until it is up to speed.
const Spool = 3.0

const (
	slow     = 0.3   // share of its speed that a ship sets off and arrives with
	brakeWay = 280.0 // world units before its goal where it begins to brake
)

// Pace is the share of its full speed that a ship flies at, age seconds after it left and
// dist from its goal.
func Pace(age, dist float64) float64 {
	return slow + float64((1-slow)*math.Min(1, math.Min(age/Spool, dist/brakeWay)))
}
