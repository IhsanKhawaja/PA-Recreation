package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A body that engines push turns on its way (BodyState.Face), and everything on it turns along: its units,
// trees, craters and shadows are where they always were on it. So nothing that is drawn on a body knows of
// that. Instead the whole system is seen from a frame that turns with a body: for the one that the planet
// camera stands on that is so all the time, and the sky goes by; the others are drawn in theirs
// (within), with the camera, the sun and everything else put where they are from there.

// bodyFrame is the system as it is seen from a body that has turned: turned the other way, about its middle.
// The zero value is the system as it is.
type bodyFrame struct {
	q  mathx.Quat
	at mathx.Vec3
}

// in is where a place in the system is in f, and out the way back.
func (f bodyFrame) in(p mathx.Vec3) mathx.Vec3 {
	if f.q.Still() {
		return p
	}
	return f.at.Add(f.q.Turn(p.Sub(f.at)))
}

func (f bodyFrame) out(p mathx.Vec3) mathx.Vec3 {
	if f.q.Still() {
		return p
	}
	return f.at.Add(f.q.Back().Turn(p.Sub(f.at)))
}

// to is what brings places and directions of f to where they are in g.
func (f bodyFrame) to(g bodyFrame) affine {
	q := g.q.Mul(f.q.Back())
	return affine{X: q.Turn(mathx.V3(1, 0, 0)), Y: q.Turn(mathx.V3(0, 1, 0)), Z: q.Turn(mathx.V3(0, 0, 1)), T: g.in(f.out(mathx.Vec3{}))}
}

// camera is c of f as it is in g.
func (f bodyFrame) camera(c rl.Camera3D, g bodyFrame) rl.Camera3D {
	if f == g {
		return c
	}
	m := f.to(g)
	c.Position, c.Target, c.Up = vec(m.apply(mvec(c.Position))), vec(m.apply(mvec(c.Target))), vec(m.applyDir(mvec(c.Up)))
	return c
}

// faceOf is how body id is turned.
func (a *App) faceOf(id protocol.BodyID, alpha float64) mathx.Quat {
	for i := range a.curr.Bodies {
		b := &a.curr.Bodies[i]
		if b.ID != id {
			continue
		}
		was := b.Face
		if i < len(a.prev.Bodies) && a.prev.Bodies[i].ID == id {
			was = a.prev.Bodies[i].Face
		}
		if b.Face.Still() && was.Still() {
			return mathx.Quat{}
		}
		return was.To(b.Face, mathx.Clamp(alpha, 0, 1))
	}
	return mathx.Quat{}
}

// frameOf is the frame of body id, and for 0 the system as it is.
func (a *App) frameOf(id protocol.BodyID, alpha float64) bodyFrame {
	q := a.faceOf(id, alpha)
	if q.Still() {
		return bodyFrame{}
	}
	return bodyFrame{q.Back(), a.systemPos(id, alpha)}
}

// setFrame is for the start of a frame, and for when the camera changes from one body to another: over a body
// everything is seen from there, and from space as it is.
func (a *App) setFrame(alpha float64) {
	a.home = bodyFrame{}
	if !a.sys.on {
		a.home = a.frameOf(a.focus, alpha)
	}
	a.frame, a.frameAlpha = a.home, alpha
}

// unitsShown reports whether what is on the ground is drawn: not from space (CAM1), and there not for a moment longer on
// a body that has turned.
func (a *App) unitsShown(f bodyFrame) bool {
	return a.sys.mix < 0.3 && a.frameOf(a.focus, a.frameAlpha) == f
}

// seenFrom runs f with everything as it is in the frame of body id (0: the system's own): bodyPos, sunAt and
// the cameras.
func (a *App) seenFrom(id protocol.BodyID, alpha float64, f func()) {
	was := a.frame
	a.frame = a.frameOf(id, alpha)
	f()
	a.frame = was
}

// within is seenFrom for what draws in 3D.
func (a *App) within(id protocol.BodyID, alpha float64, f func()) {
	was, to := a.frame, a.frameOf(id, alpha)
	if was == to {
		f()
		return
	}
	rl.DrawRenderBatchActive()
	view := rl.GetMatrixModelview()
	rl.SetMatrixModelview(rl.MatrixMultiply(toMatrix(to.to(was)), view))
	a.frame = to
	a.litFrom(alpha)
	f()
	rl.DrawRenderBatchActive()
	rl.SetMatrixModelview(view)
	a.frame = was
	a.litFrom(alpha)
}

// litFrom gives the shaders the camera and the sun again after the frame has changed.
func (a *App) litFrom(alpha float64) {
	a.beginScene(alpha)
	if a.lookOn() {
		a.look.sceneUniforms(a, alpha, a.camera3D())
		a.look.fx.lampUniforms(a, alpha, &a.look.unit, &a.look.ground, &a.look.water, &a.look.prop)
	}
}

// sunAt is where the sun is.
func (a *App) sunAt() mathx.Vec3 { return a.frame.in(sunPosition(a.curr)) }

// bodyPos interpolates body id's position between the last two snapshots.
func (a *App) bodyPos(id protocol.BodyID, alpha float64) mathx.Vec3 {
	if _, ok := findBody(a.curr, id); !ok {
		return mathx.Vec3{}
	}
	return a.frame.in(a.systemPos(id, alpha))
}

// turnOn is how v, which stands on body id or flies between the bodies, is seen: as its body is turned.
func (v *unitView) turnOn(m affine) {
	v.center, v.ground, v.up = m.apply(v.center), m.apply(v.ground), m.applyDir(v.up)
	v.xform = m.then(v.xform)
}
