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
	blipJump  = 6.0 // farther than this in one tick is another contact, not the same one moving
	blipPulse = 1.6 // seconds between two pulses
)

var (
	blipColor = rl.NewColor(255, 84, 72, 255)
	blipEdge  = rl.NewColor(20, 8, 8, 230)
)

// blipPositions is where to draw curr's blips on body, alpha of the way from
// prev. Blips carry no ID, but both lists are in the same hidden order, so
// while the count holds, one that is still close to its old place moved there.
func blipPositions(dst []mathx.Vec3, prev, curr []protocol.BlipState, body protocol.BodyID, alpha float64) []mathx.Vec3 {
	for i, b := range curr {
		if b.Body != body {
			continue
		}
		p := b.Pos
		if len(prev) == len(curr) && prev[i].Body == body && prev[i].Pos.Dist(p) < blipJump {
			p = prev[i].Pos.Lerp(p, alpha)
		}
		dst = append(dst, p)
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
	beat := math.Mod(rl.GetTime(), blipPulse) / blipPulse
	for _, local := range a.blipPos {
		p := center.Add(a.liftLocal(a.focus, local))
		if iconBehind(cam, p) || hiddenByBody(cam.Pos, p, center, radius) {
			continue
		}
		at := rl.GetWorldToScreen(vec(p), camera)
		px := float32(mathx.Clamp(0.42*iconScreenPx(protocol.DefInfo{}, cam.Pos.Dist(p)), 5, 14))
		ring := blipColor
		ring.A = uint8(150 * (1 - beat))
		rl.DrawPolyLinesEx(at, 4, px*(1+1.1*float32(beat)), 0, 1.5, ring)
		rl.DrawPoly(at, 4, px+2, 0, blipEdge)
		rl.DrawPoly(at, 4, px, 0, blipColor)
	}
}
