package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// applyEffects puts the player's choice of animations and effects (effects.go)
// to use, with what they need made again.
func (a *App) applyEffects() {
	changed := a.settings.Effects
	if a.cfg.Effects != nil { // this run only
		changed = a.cfg.Effects
	}
	was := effects
	effects = levelsOf(a.quality, changed)
	if !a.lookOn() {
		return
	}
	r := a.look
	r.fx.amount, r.fx.limit = effects.particleAmount()
	r.far.drawn = false
	if was[effGrass] != effects[effGrass] || was[effPebbles] != effects[effPebbles] {
		r.props.stale = true
	}
	if was[effPlants] != effects[effPlants] || was[effShadows] != effects[effShadows] {
		for _, b := range r.bodies {
			b.flora.dirty = true
		}
	}
	if err := r.sizeShadows(effects.shadowSize()); err != nil { // stay with the size that worked
		a.pause.status = err.Error()
	}
}

// sizeShadows makes the shadow maps n texels wide, if there are any.
func (r *lookRenderer) sizeShadows(n int32) error {
	if r.q != QualityHigh || r.shadowRT[0].Texture.Width == n {
		return nil
	}
	var made [2]rl.RenderTexture2D
	for i := range made {
		t, err := depthTarget(n, n)
		if err != nil {
			for _, m := range made[:i] {
				rl.UnloadFramebuffer(m.ID) // and its depth texture
			}
			return err
		}
		made[i] = t
	}
	for i := range r.shadowRT {
		if r.shadowRT[i].ID != 0 {
			rl.UnloadFramebuffer(r.shadowRT[i].ID)
		}
	}
	r.shadowRT, shadowTexels = made, float64(n)
	return nil
}

// shadowTexels is how many texels wide the shadow maps are.
var shadowTexels = 3072.0

// lowTexels is the same for Low's one map.
const lowTexels = 2048
