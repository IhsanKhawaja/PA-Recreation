package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The shockwaves of big explosions (sim/shockwave.go): a bright line on the
// ground, a wall of dust and a thin dome of pressed air. All of them stand where
// the wave does its damage in that moment, and fade as it weakens.

// waveView is a wave as drawn this frame.
type waveView struct {
	id    protocol.WaveID
	from  protocol.DefID // what blew up
	body  protocol.BodyID
	at    mathx.Vec3 // planet-local: where it started
	front float64
	reach float64
	force float64 // 1..0
	cold  bool    // blue, and not the color of fire
}

// interpolateWaves moves each wave from where it was in prev to where it is in
// curr. One that is only in curr has just started; one only in prev runs to its
// end. Both slices are sorted by ID.
func interpolateWaves(prev, curr []protocol.WaveState, alpha float64, out []waveView) []waveView {
	put := func(s *protocol.WaveState, from, to, f0, f1 float64) {
		out = append(out, waveView{id: s.ID, from: s.From, body: s.Body, at: s.Pos, reach: s.Reach, front: from + (to-from)*alpha, force: f0 + (f1-f0)*alpha})
	}
	j := 0
	for i := range prev {
		p := &prev[i]
		if j < len(curr) && curr[j].ID == p.ID {
			put(p, p.Front, curr[j].Front, p.Force, curr[j].Force)
			j++
			continue
		}
		put(p, p.Front, p.Reach, p.Force, 0)
	}
	for ; j < len(curr); j++ {
		put(&curr[j], curr[j].Front, curr[j].Front, curr[j].Force, curr[j].Force)
	}
	return out
}

// tintWaves finds out which of the waves are blue: those of what leaves fallout (fallout.go).
func (a *App) tintWaves(waves []waveView) {
	for i := range waves {
		waves[i].cold = a.cold(waves[i].from)
	}
}

// spark is the color of the sparks along it: none is a fire's.
func (v *waveView) spark() (c [3]float32) {
	if v.cold {
		return colBurner
	}
	return c
}

// shown is how strongly a wave shows: a little less with the distance, as its
// circle grows, and nothing where it does no more damage.
func (v *waveView) shown() float64 { return v.force * (1 - 0.5*v.front/v.reach) }

// waveMargin is how far the marks reach beyond the front, for a soft edge (WAVE in
// lookFXFS).
const waveMargin = 3.0

// drawWaves queues this frame's shockwaves, and stirs up dust along their fronts.
func (f *lookFX) drawWaves(a *App, alpha, dt float64) {
	f.waves = interpolateWaves(a.prev.Waves, a.curr.Waves, alpha, f.waves[:0])
	a.tintWaves(f.waves)
	defer f.as(rankBlast)()
	for i := range f.waves {
		v := &f.waves[i]
		if v.front <= 0 {
			continue
		}
		up := v.at.Norm()
		floor, ok := a.ground(v.body, up)
		if !ok {
			floor = v.at.Len() // over nothing: in orbit
		}
		high := v.at.Len() - floor
		c, x := a.bodyPos(v.body, alpha), v.front/v.reach
		size, show, hue := v.front+waveMargin, float32(v.shown()), colHot
		if v.cold {
			hue = colBurner
		}
		f.now(fxDome, c.Add(v.at), up, size, hue, show, x, 0)
		if across := v.front*v.front - high*high; across > 0 && ok { // where the dome meets the ground
			f.now(fxWave, c.Add(up.Scale(floor+0.6)), up, math.Sqrt(across)+waveMargin, hue, show, x, 0)
		}
		was, seen := f.dusty[v.id]
		f.dusty[v.id] = v.front
		if dt <= 0 || !seen || !effects.on(effRings) || !ok || high > 0.5*v.reach {
			continue
		}
		f.dustWall(a, v, was)
	}
	for id := range f.dusty {
		if n := len(f.waves); n == 0 || id < f.waves[0].id {
			delete(f.dusty, id)
		}
	}
}

// dustWall whirls up dust and dirt where v's front has run since it was at was.
func (f *lookFX) dustWall(a *App, v *waveView, was float64) {
	up := v.at.Norm()
	side := up.AnyPerp().Norm()
	k := v.reach / 165
	for range f.count(math.Min(18, 4.2*(v.front-was)*math.Sqrt(k))) {
		dir := rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side)
		angle := f.span(was, v.front) / v.at.Len()
		n := up.Scale(math.Cos(angle)).Add(dir.Scale(math.Sin(angle)))
		g, ok := a.ground(v.body, n)
		if !ok {
			return
		}
		out := dir.Scale(math.Cos(angle)).Sub(up.Scale(math.Sin(angle))) // along the ground there
		h := f.span(5, 11) * (0.4 + 0.6*k)
		f.add(puff{kind: fxSmoke, body: v.body, p: n.Scale(g + 0.3*h), v: out.Scale(f.span(70, 125)).Add(n.Scale(f.span(2, 10))), s0: 0.5 * h, s1: h * f.span(1.2, 2),
			life: f.span(0.7, 1.5), age: 0.08, drag: 1.7, col: colDust, a: 0.85 * float32(v.shown()), floor: g})
		if f.rnd() < 0.3 {
			f.add(puff{kind: fxSpark, body: v.body, p: n.Scale(g + 0.5), v: out.Scale(f.span(30, 60)).Add(n.Scale(f.span(8, 24))), s0: 0.22, s1: 0.08, life: f.span(0.4, 0.9), fall: 30, col: v.spark(), a: 0.8 * float32(v.shown())})
		}
	}
}

// drawWavesPlain draws them for Classic: a dome.
func (a *App) drawWavesPlain(alpha float64) {
	waves := interpolateWaves(a.prev.Waves, a.curr.Waves, alpha, nil)
	a.tintWaves(waves)
	if len(waves) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask() // or it hides what stands in it (fallout.go)
	defer func() {
		rl.DrawRenderBatchActive()
		rl.EnableDepthMask()
	}()
	for _, v := range waves {
		if v.front > 0 {
			col := rl.NewColor(255, 200, 130, byteOf(80*v.shown()))
			if v.cold {
				col.R, col.G, col.B = 90, 170, 255
			}
			rl.DrawSphereEx(vec(a.bodyPos(v.body, alpha).Add(v.at)), float32(v.front), 12, 24, col)
		}
	}
}
