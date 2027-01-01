package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// scene begins part k, and reports whether the one that is being made is over.
func (f *film) scene(k int) bool { f.now = k; return k > f.part }

// aimAt selects all engines, and sends their body into target with the mouse. out is how many notches
// of the wheel further out.
func (f *film) aimAt(target protocol.BodyID, out int) {
	es := f.unitsOf(localPlayer, "planet_engine")
	mid := mathx.Vec3{}
	for _, u := range es {
		mid = mid.Add(u.Pos.Norm())
	}
	f.view(mid.Norm(), 2.9)
	f.skip(60)
	f.wait(20)
	f.to(24, f.unitAt(es[0].ID))
	f.click()
	f.click()
	f.wait(35)
	f.key(rl.KeyD)
	f.wait(75)
	if out > 0 {
		f.wheel(-out, 5)
		f.wait(20)
	}
	f.to(45, f.onBody(target))
	f.wait(70)
	f.click()
	f.wait(80)
}

// burn is the engines lighting up, from the ground.
func (f *film) burn(from protocol.BodyID, n int) {
	mid := mathx.Vec3{}
	for _, u := range f.unitsOf(localPlayer, "planet_engine") {
		mid = mid.Add(u.Pos.Norm())
	}
	f.a.leaveSystemView()
	f.a.setFocus(from)
	f.skip(14)
	up := mid.Norm()
	p := f.frameAt(up, up.AnyPerp().Norm())
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		return p(330+10*t, 120+8*t, -250), p(0, 110, 0), up, 48
	})
	f.wait(n)
}

func (f *film) hitAt(from protocol.BodyID, ticks int) {
	f.hidden = true
	f.until(40000, func() bool { return f.hitIn(from) < ticks })
	f.hidden = false
}

// beside watches from on its way from the side, the camera at rest against target: mid is where it looks, from
// target to where from is now.
func (f *film) beside(from, target protocol.BodyID, mid, far, over float64) {
	came := f.a.bodyPos(from, 1).Sub(f.a.bodyPos(target, 1))
	side := came.Cross(mathx.V3(0, 1, 0)).Norm()
	to := came.Scale(mid)
	f.shoot(func(t float64) (at, look, u mathx.Vec3, fovy float64) {
		return to.Add(side.Scale(far)).Add(mathx.V3(0, over, 0)), to, mathx.V3(0, 1, 0), 48
	})
}

// along flies beside from, so that it stays where it is in the picture while it turns and goes.
func (f *film) along(from, target protocol.BodyID, far float64) {
	r := f.a.bodyRadius(from)
	fs := f.a.foresight()
	w := fs.under(fs.find(from))
	d := w.at(9).Sub(w.at(5)).Norm() // where it is off to
	side := d.Cross(mathx.V3(0, 1, 0)).Norm()
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		o := f.a.bodyPos(from, f.a.frameAlpha).Sub(f.a.bodyPos(f.a.focus, f.a.frameAlpha))
		return o.Add(side.Scale(far * r)).Add(mathx.V3(0, 0.25*far*r, 0)).Add(d.Scale(-0.75 * far * r)), o, mathx.V3(0, 1, 0), 48
	})
}

func filmFar(part int) func(f *film) {
	return func(f *film) {
		const from, target = protocol.BodyID(3), protocol.BodyID(1)
		f.part, f.now = part, 1
		f.pointer = true
		f.aimAt(target, 16)
		if f.scene(2) { // it turns, from the side
			return
		}
		f.a.leaveSystemView()
		f.a.setFocus(target)
		f.skip(4)
		f.along(from, target, 5)
		f.wait(420)
		if f.scene(3) { // around the sun
			return
		}
		f.playerCam()
		f.pointer = false
		f.a.setSystemView(true)
		c := systemOrbitCam(f.a.homeOrbitRadius())
		c.SetYawPitch(0.6, 1.0)
		c.Dist = 46000
		f.a.sys.cam = c
		f.skip(4)
		f.lapse = 6
		f.until(40000, func() bool { return f.hitIn(from) < 9*20 })
		f.lapse = 1
		if f.scene(4) { // the last seconds, over its shoulder
			return
		}
		f.a.leaveSystemView()
		f.a.setFocus(target)
		f.skip(4)
		R := f.a.bodyRadius(from)
		f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
			o := f.a.bodyPos(from, f.a.frameAlpha).Sub(f.a.bodyPos(target, f.a.frameAlpha))
			d := o.Norm().Neg()
			side := d.Cross(mathx.V3(0, 1, 0)).Norm()
			return o.Add(d.Scale(-3.6 * R)).Add(side.Scale(3.4 * R)).Add(mathx.V3(0, 1.3*R, 0)), o.Add(d.Scale(2.5 * R)), mathx.V3(0, 1, 0), 48
		})
		f.until(40000, func() bool { return f.hitIn(from) < 3*20 })
		if f.scene(5) { // the hit
			return
		}
		f.hitAt(from, 2*20)
		b, _ := findBody(f.a.curr, from)
		r := f.a.bodyRadius(target)
		site := b.Ram.At
		side := site.Cross(mathx.V3(0, 1, 0)).Norm()
		f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
			return site.Scale(1.6 * r).Add(side.Scale((5.5 + 0.04*t) * r)).Add(mathx.V3(0, r, 0)), site.Scale(1.5 * r), mathx.V3(0, 1, 0), 48
		})
		f.wait(440)
	}
}

// filmSky is the player on a moon that turns, out into space, and back.
func filmSky(f *film) {
	const from, target = protocol.BodyID(3), protocol.BodyID(1)
	f.aimAt(target, 16)
	f.now = 2
	f.playerCam()
	f.a.leaveSystemView()
	f.a.setFocus(from)
	f.a.cam.Dist = 3.2 * f.a.cam.Radius
	f.now = 0
	f.wait(240)
	f.wheel(-14, 6)
	f.wait(200)
	f.wheel(30, 6)
	f.wait(200)
}

func filmNear(part int) func(f *film) {
	return func(f *film) {
		const from, target = protocol.BodyID(2), protocol.BodyID(1)
		f.part, f.now = part, 1
		f.pointer = true
		f.aimAt(target, 0)
		if f.scene(2) { // all of it, from the side
			return
		}
		f.pointer = false
		f.a.leaveSystemView()
		f.a.setFocus(target)
		f.skip(4)
		f.beside(from, target, 0.5, 2.1*f.a.bodyPos(from, 1).Dist(f.a.bodyPos(target, 1)), 500)
		f.hud = true
		f.until(40000, func() bool { return f.hitIn(from) < 6*20 })
		if f.scene(3) {
			return
		}
		f.until(40000, func() bool { return f.hitIn(from) < 1 })
		if f.scene(4) {
			return
		}
		f.wait(260)
	}
}
