package client

import (
	"math"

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

// behind follows from into target.
func (f *film) behind(from, target protocol.BodyID) {
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		d := f.a.bodyPos(target, 1).Sub(f.a.bodyPos(from, 1)).Norm()
		r := f.a.bodyRadius(from)
		side := d.Cross(mathx.V3(0, 1, 0)).Norm()
		return d.Scale(-4.6 * r).Add(side.Scale(2.8 * r)).Add(mathx.V3(0, 1.6*r, 0)), d.Scale(2 * r), mathx.V3(0, 1, 0), 48
	})
}

func (f *film) hitAt(from protocol.BodyID, ticks int) {
	f.hidden = true
	f.until(40000, func() bool { return f.hitIn(from) < ticks })
	f.hidden = false
}

// beside watches the hit from space, from the side of where it is.
func (f *film) beside(from, target protocol.BodyID, far float64) {
	b, _ := findBody(f.a.curr, from)
	site := b.Ram.At
	came := f.a.bodyPos(from, 1).Sub(f.a.bodyPos(target, 1)).Norm()
	side := came.Cross(site)
	if side.Len() < 0.05 {
		side = site.AnyPerp()
	}
	side = side.Norm()
	r := f.a.bodyRadius(target)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		return site.Scale(1.2 * r).Add(side.Scale((far + 0.04*t) * r)), site.Scale(0.9 * r), mathx.V3(0, 1, 0), 48
	})
}

func filmFar(part int) func(f *film) {
	return func(f *film) {
		const from, target = protocol.BodyID(3), protocol.BodyID(1)
		f.part, f.now = part, 1
		f.pointer = true
		f.aimAt(target, 7)
		if f.scene(2) {
			return
		}
		f.burn(from, 200)
		if f.scene(3) {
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
		f.lapse = 16
		f.until(40000, func() bool { return f.hitIn(from) < 78*20 })
		if f.scene(4) {
			return
		}
		f.until(40000, func() bool { return f.hitIn(from) < 11*20 })
		f.lapse = 1
		if f.scene(5) {
			return
		}
		f.a.leaveSystemView()
		f.a.setFocus(from)
		f.skip(14)
		f.behind(from, target)
		f.wait(330)
		if f.scene(6) {
			return
		}
		f.hitAt(from, 4*20)
		f.a.setFocus(target)
		f.skip(14)
		f.beside(from, target, 4.2)
		f.wait(200)
		if f.scene(7) {
			return
		}
		f.wait(300)
	}
}

func filmNear(part int) func(f *film) {
	return func(f *film) {
		const from, target = protocol.BodyID(2), protocol.BodyID(1)
		f.part, f.now = part, 1
		f.pointer = true
		f.aimAt(target, 0)
		if f.scene(2) {
			return
		}
		f.pointer = false
		f.hitAt(from, 15*20)
		f.a.leaveSystemView()
		f.a.setFocus(target)
		f.skip(14)
		f.beside(from, target, 6.5)
		f.hud = true
		f.wait(360)
		if f.scene(3) {
			return
		}
		f.wait(360)
		if f.scene(4) {
			return
		}
		f.wait(160)
		if f.scene(5) {
			return
		}
		f.wait(160)
		_ = math.Pi
	}
}
