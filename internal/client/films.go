package client

import (
	"cmp"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// films are the scripts (film.go), by name.
var films map[string]func(*film)

func init() {
	films = map[string]func(*film){
		"still":   func(f *film) { f.wait(90) },
		"drop":    filmDrop,
		"base":    filmBase,
		"battle":  filmBattle,
		"titans":  func(f *film) { f.drift(480, -5, 0.86) },
		"stomp":   func(f *film) { f.skip(150); f.drift(420, 5, 0.9) },
		"storm":   func(f *film) { f.drift(270, -6, 0.9) },
		"bombs":   filmBombs,
		"strike":  func(f *film) { f.drift(360, 5, 0.92) },
		"flak":    func(f *film) { f.drift(330, -4, 0.95) },
		"cover":   filmCover,
		"sea":     func(f *film) { f.drift(420, 6, 0.9) },
		"subs":    func(f *film) { f.drift(300, -6, 0.9) },
		"drones":  func(f *film) { f.drift(330, 5, 0.92) },
		"beach":   func(f *film) { f.drift(330, -5, 0.6) },
		"rocket":  func(f *film) { f.hud = false; f.wait(540) },
		"orbit":   func(f *film) { f.raise(34); f.drift(420, -6, 0.85) },
		"trips":   filmTrips,
		"gate":    func(f *film) { f.drift(330, 6, 0.7) },
		"corona":  func(f *film) { f.drift(300, -5, 0.92) },
		"silo":    func(f *film) { f.drift(210, 6, 1.05) },
		"nuke":    func(f *film) { f.drift(430, -2, 0.97) },
		"airlift": func(f *film) { f.raise(22); f.drift(190, -3, 0.9) },
		"across":  filmAcross,
		"world":   func(f *film) { f.at = rl.NewVector2(1277, 3); f.skip(60); f.wait(585) },
		"breaker": filmBreaker,
		"pings":   func(f *film) { f.noMouse = true; f.wait(840) },
		"camera":  filmCamera,
		"tour":    func(f *film) { f.hud = false; f.wait(60 * 2 * 6) },
		"match":   filmMatch,
		"ram":     filmRam,
		"crash":   filmCrash,
		"far1":    filmFar(1), "far2": filmFar(2), "far3": filmFar(3), "far4": filmFar(4), "far5": filmFar(5), "far6": filmFar(6), "far7": filmFar(7),
		"near1": filmNear(1), "near2": filmNear(2), "near3": filmNear(3), "near4": filmNear(4), "near5": filmNear(5),
		"crashb": filmCrashB,
		"crashc": filmCrashC,
		"crashd": filmCrashD,
		"smash":  filmSmash,
	}
}

// drift turns the staged camera (StageCam) slowly about what it looks at, by rate degrees
// a second, and moves it in to near of its distance, for n frames.
func (f *film) drift(n int, rate, near float64) {
	s := *StageCam
	up := s[1].Norm()
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		k := mathx.Clamp(t*60/float64(n), 0, 1)
		arm := s[0].Sub(s[1]).Scale(1 + (near-1)*k)
		arm = rotateAbout(mathx.Vec3{}, up, rate*t*math.Pi/180).applyDir(arm)
		return s[1].Add(arm), s[1], up, 42
	})
	f.wait(n)
}

// raise lifts the staged camera by deg degrees over what it looks at.
func (f *film) raise(deg float64) {
	s := StageCam
	up := s[1].Norm()
	arm := s[0].Sub(s[1])
	side := arm.Cross(up).Norm()
	s[0] = s[1].Add(rotateAbout(mathx.Vec3{}, side, deg*math.Pi/180).applyDir(arm))
}

// home is the middle of player 1's units of defs.
func (f *film) home(defs string) mathx.Vec3 {
	var m mathx.Vec3
	for _, u := range f.unitsOf(localPlayer, defs) {
		m = m.Add(u.Pos.Norm())
	}
	return m.Norm()
}

// aside is the direction x units to the right and y up on the screen from dir.
func (f *film) aside(dir mathx.Vec3, x, y float64) mathx.Vec3 {
	r, up := mvec(f.a.cam.Right()), mvec(f.a.cam.Up)
	return dir.Norm().Add(r.Scale(x / f.a.cam.Radius)).Add(up.Scale(y / f.a.cam.Radius)).Norm()
}

func (f *film) build(def protocol.DefID, dir mathx.Vec3, shift bool) {
	f.to(22, f.tile(def))
	f.wait(4)
	f.click()
	if shift {
		f.keyDown(rl.KeyLeftShift)
	}
	f.to(26, f.spot(dir))
	f.wait(4)
	f.click()
	if shift {
		f.keyUp(rl.KeyLeftShift)
	}
}

func filmDrop(f *film) {
	f.pointer = true
	f.wait(80)
	z, _ := landingZoneOf(f.a.curr.Landing, localPlayer)
	f.to(40, f.spot(z.Spot))
	f.wait(12)
	f.click()
	f.wait(60)
	f.pointer = false
	f.wait(620)
}

// metalNear are the n metal spots closest to dir.
func (f *film) metalNear(dir mathx.Vec3, n int) (out []mathx.Vec3) {
	td, _ := f.a.terrainOf(f.a.focus)
	for _, c := range td.MetalSpots {
		out = append(out, td.Cells[c].Norm())
	}
	slices.SortFunc(out, func(a, b mathx.Vec3) int { return cmp.Compare(b.Dot(dir), a.Dot(dir)) })
	return out[:min(n, len(out))]
}

// done waits until player 1 has n finished defs.
func (f *film) done(most, n int, def protocol.DefID) {
	f.until(most, func() bool {
		k := 0
		for _, u := range f.unitsOf(localPlayer, string(def)) {
			if u.Built >= 1 {
				k++
			}
		}
		return k >= n
	})
}

func filmBase(f *film) {
	f.pointer = true
	c, _ := findCommander(f.a.curr, localPlayer)
	dir := c.Pos.Norm()
	spots := f.metalNear(dir, 3)
	mid := dir.Scale(3).Add(spots[0]).Add(spots[1]).Add(spots[2]).Norm()
	f.view(mid, 1.5)
	f.skip(80)
	f.wait(20)
	f.to(26, f.unitAt(c.ID))
	f.click()
	f.wait(14)
	// a circle of extractors
	f.to(24, f.tile("metal_extractor"))
	f.wait(8)
	f.click()
	m := spots[0].Add(spots[1]).Add(spots[2]).Norm()
	f.to(26, f.spot(m))
	f.press(0)
	f.to(30, f.spot(f.aside(m, 95, 0)))
	f.wait(10)
	f.release(0)
	f.wait(10)
	f.keyDown(rl.KeyLeftShift)
	f.to(24, f.tile("energy_plant"))
	f.wait(6)
	f.click()
	f.to(24, f.spot(f.aside(dir, 75, 10)))
	f.click()
	f.to(14, f.spot(f.aside(dir, 75, -32)))
	f.click()
	f.to(24, f.tile("bot_factory"))
	f.wait(6)
	f.click()
	f.to(24, f.spot(f.aside(dir, 130, 34)))
	f.wait(6)
	f.click()
	f.keyUp(rl.KeyLeftShift)
	f.wait(4)
	f.key(rl.KeyEscape)
	f.wait(20)
	f.key(rl.KeyEqual)
	f.wait(8)
	f.key(rl.KeyEqual)
	f.xy(40, 900, 520)
	f.lapse = 4
	f.done(6000, 1, "bot_factory")
	f.lapse = 1
	f.key(rl.KeyMinus)
	f.key(rl.KeyMinus)
	b := f.first("bot_factory")
	f.to(24, f.unitAt(b.ID))
	f.wait(4)
	f.click()
	f.wait(12)
	f.to(20, f.tile("assault_bot"))
	for range 6 {
		f.click()
	}
	f.wait(10)
	f.key(rl.KeyEqual)
	f.key(rl.KeyEqual)
	f.xy(20, 860, 520)
	f.lapse = 2
	f.done(1400, 5, "assault_bot")
	f.lapse = 1
	f.fly(150, b.Pos.Norm(), 1.27)
	f.wait(60)
}

func filmBattle(f *film) {
	army := "light_tank,assault_bot,artillery_bot,tank_armor"
	mine := f.home(army)
	var foe mathx.Vec3
	for _, u := range f.unitsOf(2, army+",bot_tesla") {
		foe = foe.Add(u.Pos.Norm())
	}
	foe = foe.Norm()
	ahead := foe.Sub(mine).Norm()
	f.at = rl.NewVector2(330, 150)
	f.pointer = true
	f.facing(slerp(mine, foe, 0.1), ahead, 1.5)
	f.skip(70)
	f.wait(30)
	f.press(0)
	f.xy(36, 960, 610)
	f.wait(4)
	f.release(0)
	f.wait(20)
	f.key(rl.KeyA)
	f.to(26, f.spot(slerp(mine, foe, 0.6)))
	f.wait(4)
	f.rclick()
	f.wait(10)
	f.key(rl.KeyEscape)
	f.fly(200, slerp(mine, foe, 0.32), 1.36)
	f.hidden = true
	f.until(1500, func() bool { return f.fights() >= 5 })
	f.hidden = false
	at := f.thick()
	f.facing(at, ahead, 1.3)
	f.fly(260, at, 1.2)
	// among them
	at = f.thick()
	p := f.frameAt(at, ahead)
	f.shoot(func(t float64) (a, to, up mathx.Vec3, fovy float64) {
		return p(-66+6*t, 30, -52+4*t), p(8, 3, 26), at, 42
	})
	f.wait(290)
}

// filmMatch follows the fighting of a match between computers, from high enough
// that no building gets in the way.
func filmMatch(f *film) {
	f.skip(60)
	f.a.cfg.DemoMatch = false // its own camera
	f.playerCam()
	f.hud = false
	hot := func(most int) mathx.Vec3 {
		f.hidden = true
		f.until(most, func() bool { return f.fights() >= 5 })
		f.hidden = false
		return f.thick()
	}
	at := hot(600)
	f.view(at, 2.9)
	f.wait(50)
	f.fly(200, at, 1.3)
	f.wait(60)
	for i := range 2 {
		at = hot(900)
		// past the attackers to the base, then from the base to them
		var foe mathx.Vec3
		for _, u := range f.unitsOf(2, "") {
			if u.Pos.Norm().Dist(at)*f.a.cam.Radius < 130 {
				foe = foe.Add(u.Pos.Norm())
			}
		}
		foe = foe.Norm()
		ahead, back, high := at.Sub(foe), 78.0, 42.0
		if i == 1 {
			ahead, back, high = foe.Sub(at), 150, 85
		}
		p := f.frameAt(foe, ahead)
		f.shoot(func(t float64) (a, to, up mathx.Vec3, fovy float64) {
			return p(-45+9*t, high, -back+6*t), p(0, 4, 25-50*float64(i)), foe, 42
		})
		f.wait(250)
	}
	f.playerCam()
	f.hud = false
	at = f.thick()
	f.view(at, 1.35)
	f.fly(200, at, 2.9)
}

// fights is how many units of both sides are close together where most are.
func (f *film) fights() int {
	at := f.thick()
	if f.n%20 != 0 || at == (mathx.Vec3{}) {
		return 0
	}
	n := [3]int{}
	at = at.Scale(f.a.cam.Radius)
	for _, v := range f.a.curr.Units {
		if v.Body == f.a.focus && v.Owner < 3 && v.Pos.Dist(at) < 100 {
			n[v.Owner]++
		}
	}
	return min(n[1], n[2])
}

// thick is the place where most of both sides are.
func (f *film) thick() mathx.Vec3 {
	best, at := 0, mathx.Vec3{}
	for _, u := range f.unitsOf(1, "") {
		own, foe := 0, 0
		for _, v := range f.a.curr.Units {
			if d := v.Pos.Dist(u.Pos); v.Body == u.Body && d < 115 {
				if v.Owner == 1 && d < 70 {
					own++
				} else if v.Owner != 1 {
					foe++
				}
			}
		}
		if n := min(own, foe); n > best {
			best, at = n, u.Pos.Norm()
		}
	}
	return at
}

func filmBombs(f *film) {
	var a, b mathx.Vec3
	for _, u := range f.a.curr.Units {
		if u.Owner == 1 {
			a = a.Add(u.Pos.Norm())
		} else {
			b = b.Add(u.Pos.Norm())
		}
	}
	a, b = a.Norm(), b.Norm()
	mid := a.Add(b).Norm()
	f.at = rl.NewVector2(1277, 3)
	f.facing(mid, b.Sub(a), 2.5)
	f.skip(60)
	f.fly(150, mid, 2.0)
	at := f.thick()
	f.fly(150, at, 1.3)
	f.wait(150)
	f.fly(120, f.thick(), 1.2)
	f.wait(150)
}

func filmCover(f *film) {
	f.wait(360)
}

// filmBreaker stands beside the Worldbreaker while it charges.
func filmBreaker(f *film) {
	u := f.first("titan_structure")
	at := u.Pos.Norm()
	p := f.frameAt(at, u.Forward)
	f.shoot(func(t float64) (a, to, up mathx.Vec3, fovy float64) {
		k := t * 0.09
		return p(-150*math.Cos(k), 62-3*t, -150*math.Sin(k)-40), p(0, 34, 0), at, 42
	})
	f.wait(250)
}

func filmTrips(f *film) {
	f.at = rl.NewVector2(1277, 3)
	f.skip(100)
	f.wait(420)
}

func filmCamera(f *film) {
	f.pointer = true
	c, _ := findCommander(f.a.curr, localPlayer)
	home := c.Pos.Norm()
	f.view(home, 3.2)
	f.a.lookAt(f.aside(home, -120, -90))
	f.a.cam.Upright()
	f.skip(70)
	f.wait(30)
	f.to(36, f.spot(home))
	f.wheel(12, 11) // in on the base, under the mouse
	f.wait(50)
	f.wheel(9, 10) // down to the horizon
	f.wait(80)
	f.wheel(-21, 8)
	f.wait(30)
	// pull the planet
	f.xy(24, 640, 200)
	f.press(2)
	f.xy(26, 660, 520)
	f.release(2)
	f.wait(80)
	f.xy(20, 420, 360)
	f.press(2)
	f.xy(22, 860, 330)
	f.release(2)
	f.wait(80)
	f.wheel(-10, 8) // out to the solar system
	f.wait(90)
	f.key(rl.KeyF1) // and home
	f.wait(130)
}

// filmAcross follows the missile up and out, and is there when it lands.
func filmAcross(f *film) {
	f.hud = false
	f.wait(330)
	f.hidden = true
	f.until(4000, func() bool {
		for i := range f.a.curr.Projectiles {
			if p := &f.a.curr.Projectiles[i]; p.To > 1 && p.Eta > 0 && p.Eta <= 40 {
				return true
			}
		}
		return false
	})
	f.hidden = false
	f.wait(420)
}
