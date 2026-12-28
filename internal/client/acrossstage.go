package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// AcrossCam films the missile on its way to another planet (cmd/game's
// -demo-stage across): from beside its silo while it rises, from behind it in
// space, and from beside its target while it comes down.
type AcrossCam struct {
	Home, There [2]mathx.Vec3 // eye and the point looked at, planet-local on body 1 and on To
	To          protocol.BodyID
}

// StageAcross is the camera of that scene; nil for every other.
var StageAcross *AcrossCam

// acrossCam is the state of the shot between frames.
type acrossCam struct {
	leg  int        // 0 before the launch, then rising, in space, coming down
	aim  mathx.Vec3 // the point looked at, planet-local (rising and coming down)
	side mathx.Vec3 // in space: the way the camera stands from the missile
}

// stageAcross aims the camera for this frame.
func (a *App) stageAcross(alpha float64) {
	s, c := StageAcross, &a.across
	var shot *projectileView
	var to mathx.Vec3
	for i := range min(len(a.combat.shots), len(a.curr.Projectiles)) {
		if a.curr.Projectiles[i].To == s.To {
			shot, to = &a.combat.shots[i], a.bodyPos(s.To, alpha)
			break
		}
	}
	if shot != nil {
		c.leg = max(c.leg, map[protocol.BodyID]int{1: 1, 0: 2, s.To: 3}[shot.body])
	}
	if c.leg == 2 && shot != nil {
		at := a.bodyPos(0, alpha).Add(shot.local)
		dir := to.Sub(at).Norm()
		if c.side == (mathx.Vec3{}) {
			c.side = dir.Cross(a.bodyPos(1, alpha).Sub(at)).Norm()
		}
		side := c.side.ProjectOnPlane(dir).Norm()
		up := side.Cross(dir)
		if up.Dot(at.Sub(a.bodyPos(1, alpha))) < 0 {
			up = up.Neg()
		}
		eye := at.Sub(dir.Scale(44)).Add(side.Scale(26)).Add(up.Scale(17))
		a.focus = 1
		a.lookCam = &rl.Camera3D{Position: vec(eye), Target: vec(at.Add(dir.Scale(40))), Up: vec(up), Fovy: 42, Projection: rl.CameraPerspective}
		return
	}
	body, view := protocol.BodyID(1), s.Home
	if c.leg >= 2 {
		body, view = s.To, s.There
	}
	want := view[1]
	if shot != nil {
		want = shot.local
		if c.leg == 3 { // the ground stays in the picture
			want = view[1].Lerp(shot.local, 0.45)
		}
	}
	if c.aim == (mathx.Vec3{}) || c.aim.Dist(want) > 400 {
		c.aim = want
	}
	c.aim = c.aim.Lerp(want, 1-math.Exp(-5*a.frameDt))
	o := a.bodyPos(body, alpha)
	a.focus = body
	a.lookCam = &rl.Camera3D{Position: vec(o.Add(view[0])), Target: vec(o.Add(c.aim)), Up: vec(view[0].Norm()), Fovy: 42, Projection: rl.CameraPerspective}
}
