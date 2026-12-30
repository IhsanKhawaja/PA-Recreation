package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Ghosts (G8): enemy structures the local team saw and cannot see now
// arrive in Snapshot.Ghosts as they were when last seen. They are drawn as
// faded, desaturated copies of the real model (V3's holoBatch: one
// instanced draw per mesh kind per owner, depth writes off, after every
// opaque pass), without health bars. Hovering one shows what it was and
// when it was seen; it can't be selected or commanded (enemies can't be
// selected either). Right-clicking one with units selected attack-moves
// them to it (rightclick.go): the structure may be gone, so it is not an
// attack order on an ID the sim may no longer know.

const (
	ghostTintAlpha uint8 = 105 // ghost opacity, about 41%
	ghostEmissive        = 0.25
	ghostGreyMix         = 0.6 // how far the team color is pulled toward grey
)

// ghostView is one ghost as drawn this frame.
type ghostView struct {
	unitView
	lastSeen uint64
}

// ghostTint is owner's team color, desaturated toward grey, at ghost opacity.
func ghostTint(owner protocol.PlayerID) rl.Color {
	c := teamColors[int(owner)%len(teamColors)]
	grey := (int(c.R) + int(c.G) + int(c.B)) / 3
	mix := func(x uint8) uint8 {
		return uint8(float64(x) + float64(float64(grey-int(x))*ghostGreyMix))
	}
	return rl.NewColor(mix(c.R), mix(c.G), mix(c.B), ghostTintAlpha)
}

// ghostState turns a ghost into the UnitState makeView places: no health
// (a ghost has none), Built as last seen.
func ghostState(g protocol.GhostState) protocol.UnitState {
	return protocol.UnitState{ID: g.ID, Def: g.Def, Owner: g.Owner, Body: g.Body,
		Layer: protocol.LayerLand, Pos: g.Pos, Forward: g.Forward, Built: g.Built}
}

// ghostViews places this frame's ghosts (ghosts don't move: no interpolation).
func (a *App) ghostViews(alpha float64, out []ghostView) []ghostView {
	for _, g := range a.curr.Ghosts {
		if g.Body == 0 {
			continue
		}
		local := a.liftLocal(g.Body, g.Pos) // onto the drawn tiles (V6)
		ground := a.bodyPos(g.Body, alpha).Add(local)
		v := makeView(ghostState(g), a.catalog[g.Def], ground, local, g.Forward)
		out = append(out, ghostView{unitView: v, lastSeen: g.LastSeen})
	}
	return out
}

// ghostBatches holds one holoBatch per team color, reused every frame.
var ghostBatches [5]holoBatch

// drawGhosts draws every ghost translucent. Call it after every opaque pass.
func (a *App) drawGhosts() {
	if len(a.ghosts) == 0 {
		return
	}
	for i := range ghostBatches {
		ghostBatches[i].reset()
	}
	for i := range a.ghosts {
		v := &a.ghosts[i]
		if a.lookOn() && a.look.drawNow(v.state.Def, v.info.Chassis, v.xform, ghostTint(v.state.Owner), true) {
			continue
		}
		slot := int(v.state.Owner) % len(ghostBatches)
		ghostBatches[slot].add(v.model, v.xform)
	}
	for i := range ghostBatches {
		ghostBatches[i].flushTint(a.unitR, ghostTint(protocol.PlayerID(i)), ghostEmissive)
	}
	if i := a.hoverGhost; i >= 0 && i < len(a.ghosts) {
		v := &a.ghosts[i]
		rl.DrawSphereWires(vec(v.center), float32(pickRadius(&v.unitView)*1.15), 8, 12, rl.LightGray)
	}
}

// pickGhost returns the index in a.ghosts of the nearest ghost on the
// focused body hit by the ray, and the distance along it; -1 if none.
func (a *App) pickGhost(origin, dir mathx.Vec3) (int, float64) {
	best, bestT := -1, 0.0
	for i := range a.ghosts {
		v := &a.ghosts[i]
		if v.state.Body != a.focus {
			continue
		}
		if t, ok := geo.RaySphere(origin, dir, v.center, pickRadius(&v.unitView)); ok && (best < 0 || t < bestT) {
			best, bestT = i, t
		}
	}
	return best, bestT
}

// describeGhost is the hover text of a ghost: what it was, whose, by name, how long
// ago it was seen. now and lastSeen are ticks.
func describeGhost(v *ghostView, owner string, now uint64, tickRate int) string {
	name := v.info.Name
	if name == "" {
		name = string(v.state.Def)
	}
	ago := 0.0
	if now > v.lastSeen && tickRate > 0 {
		ago = float64(now-v.lastSeen) / float64(tickRate)
	}
	s := fmt.Sprintf("last seen  %s  %s  %.0fs ago", name, owner, ago)
	if v.state.Built < 1 {
		s += fmt.Sprintf("  (%.0f%% built)", float64(v.state.Built*100))
	}
	return s
}
