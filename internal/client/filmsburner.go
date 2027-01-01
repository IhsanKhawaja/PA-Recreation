package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Drone Burner's films (stages film-burner, film-burner-walk and film-burner-radar in
// cmd/game/demofilmstage.go; film/burner.sh plays them). The bomb starts 95 left of the base's middle.

func init() {
	for name, run := range map[string]func(*film){
		"burn1": filmBurnWalk, "burn2": filmBurnButton, "burn3": filmBurnEdge, "burn4": filmBurnFar,
		"burn5": filmBurnRadar, "burn6": filmBurnEnd, "burn7": filmBurnArmy,
	} {
		films[name] = run
	}
}

// bomb is the burner's place at the start: x right, y up, z the way it goes.
func (f *film) bomb() (protocol.EntityID, func(x, y, z float64) mathx.Vec3) {
	u := f.first("bot_burner")
	return u.ID, f.frameAt(u.Pos.Norm(), u.Forward)
}

func (f *film) give(kind protocol.CommandKind, at mathx.Vec3, ids ...protocol.EntityID) {
	f.a.pending = append(f.a.pending, protocol.Command{Player: localPlayer, Kind: kind, Units: ids, Body: f.a.focus, Pos: at})
}

func still(at, to, up mathx.Vec3, fovy float64) func(float64) (a, b, u mathx.Vec3, v float64) {
	return func(float64) (a, b, u mathx.Vec3, v float64) { return at, to, up, fovy }
}

// The two bots walk by, 5 s.
func filmBurnWalk(f *film) {
	f.skip(5)
	_, p := f.bomb()
	up := p(0, 0, 0).Norm()
	f.skip(85)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		z := 12 * (t + 1.1)
		return p(-34+2*t, 7+0.8*t, 42-0.5*t), p(0, 9, z+2), up, 40
	})
	f.wait(300)
}

// The player's own view: select it, send it on, press the button, and what comes of it, 16 s.
func filmBurnButton(f *film) {
	f.skip(5)
	id, p := f.bomb()
	f.facing(p(0, 0, 105), p(0, 0, 115).Sub(p(0, 0, 105)), 1.95)
	f.a.cam.Tilt = 0.8
	f.a.input.sel = nil
	f.give(protocol.CmdMove, p(0, 0, 130), id)
	f.pointer = true
	f.xy(1, float32(rl.GetScreenWidth())*0.4, float32(rl.GetScreenHeight())*0.8)
	f.skip(60)
	f.wait(25)
	f.to(30, f.unitAt(id))
	f.click()
	f.wait(20)
	button := func() rl.Vector2 {
		in := &f.a.input
		for i, b := range buttonsFor(in.sel, f.a.curr.Units, f.a.catalog) {
			if b.label == "Detonate" && i < len(in.cmdRows) {
				return rectMid(in.cmdRows[i])
			}
		}
		return f.at
	}
	f.to(45, button)
	f.wait(75)
	f.click()
	f.wait(40)
	f.xy(40, float32(rl.GetScreenWidth())*0.72, float32(rl.GetScreenHeight())*0.72)
	f.wait(670)
}

// Own tanks drive into the circle, seen from beside the line, 6 s.
func filmBurnEdge(f *film) {
	f.skip(5)
	id, p := f.bomb()
	up := p(0, 0, -170).Norm()
	f.give(protocol.CmdMove, p(0, 0, -6), id)
	var tanks []protocol.EntityID
	for _, u := range f.unitsOf(localPlayer, "") {
		if u.ID != id && u.Def != "commander" {
			tanks = append(tanks, u.ID)
		}
	}
	f.skip(20)
	f.give(protocol.CmdDetonate, mathx.Vec3{}, id)
	f.skip(95)
	f.give(protocol.CmdMove, p(0, 0, -40), tanks...)
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		return p(-62+3*t, 19, -214+2*t), p(30, 20, -120), up, 50
	})
	f.wait(360)
}

// From high over the planet: the beam goes out into space, 5 s.
func filmBurnFar(f *film) {
	f.skip(5)
	id, p := f.bomb()
	up := p(0, 0, 0).Norm()
	f.skip(20)
	R := f.a.bodyRadius(f.a.focus)
	side := p(100, 0, 0).Sub(p(-100, 0, 0)).Norm()
	back := p(0, 0, -100).Sub(p(0, 0, 100)).Norm()
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		d := (3.4 + 0.12*t) * R
		return up.Scale(1.15 * R).Add(side.Scale(0.55 * d)).Add(back.Scale(0.83 * d)), up.Scale(1.1 * R), up, 46
	})
	f.wait(30)
	f.give(protocol.CmdDetonate, mathx.Vec3{}, id)
	f.wait(270)
}

// What the player's radar finds: -fog=true. The same with -fog=false shows what walks there, 4 s.
func filmBurnRadar(f *film) {
	f.skip(5)
	f.pointer = false
	r := f.first("radar")
	p := f.frameAt(r.Pos.Norm(), r.Forward)
	f.facing(p(0, 0, 110), p(0, 0, 120).Sub(p(0, 0, 110)), 1.6)
	f.a.input.sel = nil
	f.skip(60)
	f.wait(240)
}

// The last seconds of the circle, low over the ground, until it is gone, 6 s.
func filmBurnEnd(f *film) {
	f.skip(5)
	id, p := f.bomb()
	up := p(0, 0, 0).Norm()
	f.skip(20)
	f.give(protocol.CmdDetonate, mathx.Vec3{}, id)
	f.skip(7*60 + 30)
	f.shoot(still(p(150, 120, -230), p(0, 30, 0), up, 46))
	f.wait(360)
}

// From behind the own army: the light comes up before it, 6 s.
func filmBurnArmy(f *film) {
	f.skip(5)
	id, p := f.bomb()
	up := p(0, 0, 0).Norm()
	var mid mathx.Vec3
	n := 0.0
	for _, u := range f.unitsOf(localPlayer, "") {
		if u.ID != id && u.Def != "commander" {
			mid, n = mid.Add(u.Pos), n+1
		}
	}
	mid = mid.Scale(1 / n)
	f.give(protocol.CmdMove, p(0, 0, 12), id)
	f.skip(60)
	out := mid.Sub(p(0, 0, 12))
	out = out.Sub(up.Scale(out.Dot(up))).Norm()
	side := out.Cross(up)
	own := mid.Norm()
	f.shoot(func(t float64) (at, to, u mathx.Vec3, fovy float64) {
		return mid.Add(out.Scale(62)).Add(side.Scale(-34 + 7*t)).Add(own.Scale(15)), p(0, 52, 12), own, 50
	})
	f.wait(35)
	f.give(protocol.CmdDetonate, mathx.Vec3{}, id)
	f.wait(325)
}
