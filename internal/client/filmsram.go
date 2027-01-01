package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// until the body hits, in ticks.
func (f *film) hitIn(id protocol.BodyID) int {
	b, _ := findBody(f.a.curr, id)
	return int(b.HitAt) - int(f.a.curr.Tick)
}

func (f *film) onBody(id protocol.BodyID) func() rl.Vector2 {
	return func() rl.Vector2 {
		p := rl.GetWorldToScreen(vec(f.a.bodyPos(id, 1)), f.a.camera3D())
		return rl.Vector2Add(p, rl.NewVector2(2, -2))
	}
}

func filmRam(f *film) {
	const target = protocol.BodyID(1)
	f.pointer = true
	from := f.a.focus
	es := f.unitsOf(localPlayer, "planet_engine")
	mid := mathx.Vec3{}
	for _, u := range es {
		mid = mid.Add(u.Pos.Norm())
	}
	f.view(mid.Norm(), 2.6)
	f.skip(60)
	f.wait(30)
	f.to(24, f.unitAt(es[0].ID))
	f.click()
	if len(es) > 1 {
		f.keyDown(rl.KeyLeftShift)
		f.to(20, f.unitAt(es[1].ID))
		f.click()
		f.keyUp(rl.KeyLeftShift)
	}
	f.wait(20)
	f.to(30, func() rl.Vector2 {
		if r := f.a.input.cmdRows; len(r) > 0 {
			return rectMid(r[0])
		}
		return f.at
	})
	f.wait(10)
	f.click()
	f.wait(75)
	f.to(50, f.onBody(target))
	f.wait(50)
	f.click()
	f.wait(150)
	// The engines light up.
	f.a.leaveSystemView()
	f.a.setFocus(from)
	f.skip(2)
	up := mid.Norm()
	p := f.frameAt(up, up.AnyPerp().Norm())
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		return p(260+8*t, 70+6*t, -190), p(0, 110, 0), up, 46
	})
	f.wait(270)
	// Underway, from behind, with the planet ahead.
	f.hidden = true
	f.until(40000, func() bool { return f.hitIn(from) < 24*20 })
	f.hidden = false
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		d := f.a.bodyPos(target, 1).Sub(f.a.bodyPos(from, 1)).Norm()
		r := f.a.bodyRadius(from)
		side := d.Cross(mathx.V3(0, 1, 0)).Norm()
		return d.Scale(-4.2 * r).Add(side.Scale(2.6 * r)).Add(mathx.V3(0, 1.3*r, 0)), d.Scale(2 * r), mathx.V3(0, 1, 0), 46
	})
	f.wait(330)
}

// filmSmash is the end of it.
func filmSmash(f *film) {
	from := protocol.BodyID(2)
	target := protocol.BodyID(1)
	if m, _ := findBody(f.a.curr, from); m.Ram.To == 0 {
		f.skip(20)
		var ids []protocol.EntityID
		for _, u := range f.unitsOf(localPlayer, "planet_engine") {
			ids = append(ids, u.ID)
		}
		t, _ := findBody(f.a.curr, target)
		m, _ = findBody(f.a.curr, from)
		f.a.pending = append(f.a.pending, protocol.Command{Player: localPlayer, Kind: protocol.CmdRam, Units: ids, Body: target, Pos: m.Pos.Sub(t.Pos).Norm().Add(mathx.V3(0, 0.5, 0)).Norm()})
		f.skip(20)
	}
	// From the ground of the planet: it fills the sky.
	f.hidden = true
	f.until(40000, func() bool { return f.hitIn(from) < 3*20 })
	f.hidden = false
	f.a.setFocus(target)
	f.skip(2)
	b, _ := findBody(f.a.curr, from)
	site := b.Ram.At
	side := site.AnyPerp().Norm()
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		r := f.a.bodyRadius(target)
		return site.Scale(1.9 * r).Add(side.Scale((3.3 + 0.05*t) * r)), site.Scale(0.75 * r), site, 46
	})
	f.wait(3*60 + 420)
}

func filmCrash(f *film) {
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 45*20 })
	f.hidden = false
	f.pointer = true
	f.a.setSystemView(true)
	f.skip(3)
	c := systemOrbitCam(f.a.homeOrbitRadius())
	f.a.sys.cam = c
	a, _ := findBody(f.a.curr, 1)
	f.a.sys.cam.Target = vec(a.Pos.Scale(0.6))
	f.a.sys.cam.Dist *= 0.55
	f.wait(240)
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 7*20 })
	f.hidden = false
	f.a.leaveSystemView()
	f.a.setFocus(1)
	f.skip(2)
	other := func() mathx.Vec3 { return f.a.bodyPos(2, 1).Sub(f.a.bodyPos(1, 1)) }
	d0 := other().Norm()
	side := d0.Cross(mathx.V3(0, 1, 0)).Norm()
	R := f.a.bodyRadius(1)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		mid := other().Scale(0.5)
		if n := mid.Len(); n > 2.2*R {
			mid = mid.Scale(2.2 * R / n)
		}
		a := 0.45 + 0.02*t
		arm := side.Scale(math.Cos(a)).Add(d0.Scale(-math.Sin(a))).Add(mathx.V3(0, 0.35, 0)).Norm()
		return mid.Add(arm.Scale(5.6 * R)), mid, mathx.V3(0, 1, 0), 48
	})
	f.wait(7*60 + 330)
	f.playerCam()
	f.a.setSystemView(true)
	f.wait(200)
}

// filmCrashB is the last part of it, for a second machine.
func filmCrashB(f *film) {
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 45*20 })
	f.hidden = false
	f.pointer = true
	f.a.setSystemView(true)
	f.skip(3)
	c := systemOrbitCam(f.a.homeOrbitRadius())
	f.a.sys.cam = c
	a, _ := findBody(f.a.curr, 1)
	f.a.sys.cam.Target = vec(a.Pos.Scale(0.6))
	f.a.sys.cam.Dist *= 0.55
	f.skip(240)
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 7*20 })
	f.hidden = false
	f.a.leaveSystemView()
	f.a.setFocus(1)
	f.skip(2)
	other := func() mathx.Vec3 { return f.a.bodyPos(2, 1).Sub(f.a.bodyPos(1, 1)) }
	d0 := other().Norm()
	side := d0.Cross(mathx.V3(0, 1, 0)).Norm()
	R := f.a.bodyRadius(1)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		mid := other().Scale(0.5)
		if n := mid.Len(); n > 2.2*R {
			mid = mid.Scale(2.2 * R / n)
		}
		a := 0.45 + 0.02*t
		arm := side.Scale(math.Cos(a)).Add(d0.Scale(-math.Sin(a))).Add(mathx.V3(0, 0.35, 0)).Norm()
		return mid.Add(arm.Scale(5.6 * R)), mid, mathx.V3(0, 1, 0), 48
	})
	f.skip(560)
	f.wait(7*60 + 330 - 560)
	f.playerCam()
	f.a.setSystemView(true)
	f.wait(200)
}

// filmCrashC is the last part of it, for a second machine.
func filmCrashC(f *film) {
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 45*20 })
	f.hidden = false
	f.pointer = true
	f.a.setSystemView(true)
	f.skip(3)
	c := systemOrbitCam(f.a.homeOrbitRadius())
	f.a.sys.cam = c
	a, _ := findBody(f.a.curr, 1)
	f.a.sys.cam.Target = vec(a.Pos.Scale(0.6))
	f.a.sys.cam.Dist *= 0.55
	f.skip(240)
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 7*20 })
	f.hidden = false
	f.a.leaveSystemView()
	f.a.setFocus(1)
	f.skip(2)
	other := func() mathx.Vec3 { return f.a.bodyPos(2, 1).Sub(f.a.bodyPos(1, 1)) }
	d0 := other().Norm()
	side := d0.Cross(mathx.V3(0, 1, 0)).Norm()
	R := f.a.bodyRadius(1)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		mid := other().Scale(0.5)
		if n := mid.Len(); n > 2.2*R {
			mid = mid.Scale(2.2 * R / n)
		}
		a := 0.45 + 0.02*t
		arm := side.Scale(math.Cos(a)).Add(d0.Scale(-math.Sin(a))).Add(mathx.V3(0, 0.35, 0)).Norm()
		return mid.Add(arm.Scale(5.6 * R)), mid, mathx.V3(0, 1, 0), 48
	})
	f.skip(560)
	f.skip(7*60 + 330 - 560)
	f.playerCam()
	f.a.setSystemView(true)
	f.wait(200)
}

// filmCrashD is the last part of it, for a second machine.
func filmCrashD(f *film) {
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 45*20 })
	f.hidden = false
	f.pointer = true
	f.a.setSystemView(true)
	f.skip(3)
	c := systemOrbitCam(f.a.homeOrbitRadius())
	f.a.sys.cam = c
	a, _ := findBody(f.a.curr, 1)
	f.a.sys.cam.Target = vec(a.Pos.Scale(0.6))
	f.a.sys.cam.Dist *= 0.55
	f.skip(240)
	f.hidden = true
	f.until(200000, func() bool { return f.hitIn(1) < 7*20 })
	f.hidden = false
	f.a.leaveSystemView()
	f.a.setFocus(1)
	f.skip(2)
	other := func() mathx.Vec3 { return f.a.bodyPos(2, 1).Sub(f.a.bodyPos(1, 1)) }
	d0 := other().Norm()
	side := d0.Cross(mathx.V3(0, 1, 0)).Norm()
	R := f.a.bodyRadius(1)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		mid := other().Scale(0.5)
		if n := mid.Len(); n > 2.2*R {
			mid = mid.Scale(2.2 * R / n)
		}
		a := 0.45 + 0.02*t
		arm := side.Scale(math.Cos(a)).Add(d0.Scale(-math.Sin(a))).Add(mathx.V3(0, 0.35, 0)).Norm()
		return mid.Add(arm.Scale(5.6 * R)), mid, mathx.V3(0, 1, 0), 48
	})
	f.skip(420)
	f.wait(140)
	f.skip(190)
	f.playerCam()
	f.a.setSystemView(true)
	f.skip(1)
}
