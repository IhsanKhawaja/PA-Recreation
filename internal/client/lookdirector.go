package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The match director (Config.DemoMatch) films an AI-against-AI match: it
// looks for the thickest fighting in daylight, holds a slowly turning shot on
// it for a few seconds, then cuts to the next. For recordings and speed tests.

type director struct {
	left   float64 // seconds until the next cut
	shot   int
	at     mathx.Vec3 // body-local ground point looked at
	body   protocol.BodyID
	turn   float64
	recent []mathx.Vec3 // places just shown
	quiet  float64      // seconds without a shot in the air here
}

func (d *director) shotsNear(a *App) int {
	n := 0
	for k := range a.curr.Projectiles {
		if p := &a.curr.Projectiles[k]; p.Body == d.body && p.Pos.Dist(d.at) < directorNear {
			n++
		}
	}
	return n
}

// directorShots are height over and distance back from the subject.
var directorShots = [][2]float64{{46, 78}, {24, 54}, {95, 85}, {34, 70}, {66, 104}}

const (
	directorHold = 7.0 // seconds a shot
	directorNear = 60.0
)

func (a *App) direct(alpha float64) {
	film := a.cfg.FilmFrom > 0 && a.net != nil && a.net.began && a.curr.Tick >= a.cfg.FilmFrom && !a.curr.GameOver
	if !film && a.cfg.FilmFrom > 0 {
		a.lookCam = nil
	}
	if !a.cfg.DemoMatch && !film {
		return
	}
	if a.director == nil {
		a.director = &director{shot: -1}
	}
	d := a.director
	d.left -= a.frameDt
	if near := d.shotsNear(a); near > 0 {
		d.quiet = 0
	} else if d.quiet += a.frameDt; d.quiet > 2.2 && directorHold-d.left > 3 {
		d.left = 0 // the fight is over: on to the next
	}
	if d.left <= 0 || d.at == (mathx.Vec3{}) {
		if !d.pick(a, alpha) {
			return
		}
		d.left, d.shot = directorHold, (d.shot+1)%len(directorShots)
		d.turn += 2.1
		d.quiet = 0
	}
	d.turn += a.frameDt * 0.05
	center := a.bodyPos(d.body, alpha)
	a.focus = d.body
	up := d.at.Norm()
	side := rotateAbout(mathx.Vec3{}, up, d.turn).applyDir(up.AnyPerp().Norm())
	s := directorShots[d.shot]
	if film { // as somebody who plays would look at it
		s = [2]float64{105, 80}
	}
	eye := d.at.Add(side.Scale(s[1])).Add(up.Scale(s[0]))
	if g := a.surfaceOf(d.body); g != nil { // not inside a hill
		if p, _, ok := g(eye.Norm()); ok {
			eye = eye.Norm().Scale(math.Max(eye.Len(), p.Len()+s[0]*0.6))
		}
	}
	a.lookCam = &rl.Camera3D{Position: vec(eye.Add(center)), Target: vec(d.at.Add(up.Scale(3)).Add(center)), Up: vec(up), Fovy: 42}
}

// pick finds the next subject: many units of two sides close together, on
// the day side, not where the last shots were.
func (d *director) pick(a *App, alpha float64) bool {
	sun := sunPosition(a.curr)
	best := 0.0
	for i := range a.units {
		v := &a.units[i]
		if v.state.Body == 0 || v.info.Layer == protocol.LayerOrbital {
			continue
		}
		own, foe := 0.0, 0.0
		for k := range a.units {
			w := &a.units[k]
			if w.state.Body != v.state.Body || w.ground.Dist(v.ground) > directorNear {
				continue
			}
			if w.state.Owner == v.state.Owner {
				own++
			} else {
				foe++
			}
		}
		score := math.Min(own, 12)*0.25 + math.Min(own, foe)*3
		local := v.ground.Sub(a.bodyPos(v.state.Body, alpha))
		for k := range a.curr.Projectiles { // shots in the air count most
			if p := &a.curr.Projectiles[k]; p.Body == v.state.Body && p.Pos.Dist(local) < directorNear*0.7 {
				score += 5
			}
		}
		if v.up.Dot(sunDirAt(sun, v.ground)) < 0.2 {
			score *= 0.15
		}
		for _, p := range d.recent {
			if p.Dist(local) < directorNear*1.5 {
				score *= 0.6
			}
		}
		if score > best {
			best, d.at, d.body = score, local, v.state.Body
		}
	}
	d.recent = append(d.recent, d.at)
	if len(d.recent) > 2 {
		d.recent = d.recent[1:]
	}
	return best > 0
}
