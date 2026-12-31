package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Radar blips (R5): what the local team's radar finds beyond its vision
// (Snapshot.Blips). The sim sends positions only, so every blip is the same
// red diamond, at every zoom level and quality.

const (
	blipJump  = 6.0  // farther than this in one tick is another contact, not the same one moving
	blipPulse = 1.6  // seconds between two pulses
	blipPx    = 12.0 // a blip's radius, one size at every zoom as the units' icons
)

var (
	blipColor = rl.NewColor(255, 84, 72, 255)
	blipEdge  = rl.NewColor(20, 8, 8, 230)
)

// blipPositions is where to draw curr's blips on body, alpha of the way from
// prev. Blips carry no ID, so each is taken to come from the closest old one
// within blipJump. Both lists are sorted by body and X, so only a short stretch
// of prev can hold it.
func blipPositions(dst []mathx.Vec3, prev, curr []protocol.BlipState, body protocol.BodyID, alpha float64) []mathx.Vec3 {
	lo := 0
	for _, b := range curr {
		if b.Body != body {
			continue
		}
		for lo < len(prev) && (prev[lo].Body < body || prev[lo].Body == body && prev[lo].Pos.X < b.Pos.X-blipJump) {
			lo++
		}
		from, best := b.Pos, blipJump
		for _, o := range prev[lo:] {
			if o.Body != body || o.Pos.X > b.Pos.X+blipJump {
				break
			}
			if d := o.Pos.Dist(b.Pos); d < best {
				from, best = o.Pos, d
			}
		}
		dst = append(dst, from.Lerp(b.Pos, alpha))
	}
	return dst
}

// drawBlips draws the focused body's blips over the picture (2D pass).
func (a *App) drawBlips(alpha float64) {
	if len(a.curr.Blips) == 0 || a.sys.mix >= 0.3 {
		return
	}
	a.blipPos = blipPositions(a.blipPos[:0], a.prev.Blips, a.curr.Blips, a.focus, alpha)
	cam, camera := a.camView(), a.camera3D()
	center, radius := a.bodyPos(a.focus, alpha), a.bodyRadius(a.focus)
	px := float32(blipPx * a.iconScale())
	beat := math.Mod(rl.GetTime(), blipPulse) / blipPulse
	for _, local := range a.blipPos {
		p := center.Add(a.liftLocal(a.focus, local))
		if iconBehind(cam, p) || hiddenByBody(cam.Pos, p, center, radius) {
			continue
		}
		at := rl.GetWorldToScreen(vec(p), camera)
		ring := blipColor
		ring.A = uint8(150 * (1 - beat))
		rl.DrawPolyLinesEx(at, 4, px*(1+1.1*float32(beat)), 0, 1.5, ring)
		fillPoly(at, 4, px+2, 0, blipEdge)
		fillPoly(at, 4, px, 0, blipColor)
	}
}
