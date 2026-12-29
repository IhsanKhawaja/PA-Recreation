package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// A ring closes in on the spot or the target of every order the player gives,
// in the order's color, so a click shows where it landed even with order lines
// off. Purely visual: it runs on frame time.

const (
	pulseLife = 0.45 // seconds
	pulseFrom = 22.0 // radius it starts with, around a spot, planet units
	pulseMax  = 6    // orders at once that still pulse; a formation line shows its own spots
)

// clickPulse is one closing ring.
type clickPulse struct {
	body   protocol.BodyID
	pos    mathx.Vec3        // planet-local, without a target
	target protocol.EntityID // follows this unit instead
	col    rl.Color
	left   float64 // seconds
}

// pulseOf is the ring for a command; ok is false for the ones that don't point
// at anything.
func pulseOf(c protocol.Command) (clickPulse, bool) {
	kind := map[protocol.CommandKind]protocol.OrderKind{
		protocol.CmdMove: protocol.OrderMove, protocol.CmdAttackMove: protocol.OrderAttackMove, protocol.CmdAttack: protocol.OrderAttack,
		protocol.CmdFollow: protocol.OrderFollow, protocol.CmdAssist: protocol.OrderAssist, protocol.CmdPatrol: protocol.OrderPatrol,
		protocol.CmdSpecial: protocol.OrderSpecial, protocol.CmdReclaim: protocol.OrderReclaim, protocol.CmdRepair: protocol.OrderRepair,
		protocol.CmdTeleport: protocol.OrderTeleport, protocol.CmdLink: protocol.OrderTeleport,
		protocol.CmdLoad: protocol.OrderLoad, protocol.CmdUnload: protocol.OrderUnload,
	}
	col := rallyColor
	if c.Kind != protocol.CmdSetRally && c.Kind != protocol.CmdTransfer {
		k, ok := kind[c.Kind]
		if !ok {
			return clickPulse{}, false
		}
		col, _ = orderColor(k)
	}
	if c.Target == 0 && c.Pos == (mathx.Vec3{}) {
		return clickPulse{}, false // a cleared rally point
	}
	return clickPulse{body: c.Body, pos: c.Pos, target: c.Target, col: col, left: pulseLife}, true
}

// addPulses starts the rings of the orders just given.
func (a *App) addPulses(cmds []protocol.Command) {
	if len(cmds) > pulseMax {
		return
	}
	for _, c := range cmds {
		if p, ok := pulseOf(c); ok {
			a.pulses = append(a.pulses, p)
		}
	}
}

// pulseRing is a ring's radius and opacity with left seconds to go, around
// something of radius r.
func pulseRing(left, r float64) (radius, fade float64) {
	t := mathx.Clamp(left/pulseLife, 0, 1) // 1 = just clicked
	return r + (pulseFrom-orderMarkerRadius)*t*t, math.Sqrt(t)
}

var pulseDecals decalBatch

// drawPulses draws the rings and lets them age (3D pass).
func (a *App) drawPulses(alpha float64) {
	if len(a.pulses) == 0 {
		return
	}
	b := &pulseDecals
	b.reset()
	cam := a.camView().Pos
	kept := a.pulses[:0]
	for _, p := range a.pulses {
		r := orderMarkerRadius
		if p.target != 0 {
			for i := range a.units {
				if v := &a.units[i]; v.state.ID == p.target {
					p.body, p.pos, r = v.state.Body, v.ground.Sub(a.bodyPos(v.state.Body, alpha)), v.radius*1.3
					break
				}
			}
			for _, w := range a.curr.Wrecks { // reclaim
				if w.ID == p.target {
					p.body, p.pos = w.Body, w.Pos
				}
			}
		}
		if p.body == a.focus && p.pos != (mathx.Vec3{}) {
			radius, fade := pulseRing(p.left, r)
			origin := a.bodyPos(p.body, alpha)
			w := decalWidth(cam.Dist(origin.Add(p.pos)), selectRingPx, selectRingMinW)
			b.ring(a.surfaceOf(p.body), origin, p.pos, radius, w, 48, rl.Fade(p.col, float32(fade)))
		}
		if p.left -= a.frameDt; p.left > 0 {
			kept = append(kept, p)
		}
	}
	a.pulses = kept
	b.draw(cam)
}
