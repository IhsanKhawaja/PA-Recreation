package client

import (
	"cmp"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Combat visuals, raylib part: projectiles (instanced, one draw per team),
// death/impact flashes, and screen-space health/build bars. The logic is in
// combat.go.

// combatView is the client's per-frame combat render state.
type combatView struct {
	shots  []projectileView
	starts []shotStart // those still on their way from the gun to their path (gunaim.go), in ID order
	next   []shotStart // double buffer for starts
	tips   []gunTip    // scratch

	lastShot protocol.ProjectileID // the newest one seen
	lastTick uint64

	mats   [][]rl.Matrix // per team color; reused every frame
	fx     []effect
	passes []gatePass // through teleporters in the last tick
}

// ground returns the visible ground radius under dir on body (for lifting shots).
func (a *App) ground(body protocol.BodyID, dir mathx.Vec3) (float64, bool) {
	for _, pm := range a.planets {
		if pm.body == body {
			if pm.tiles.fine != nil {
				p, _, _ := pm.tiles.at(dir, -1)
				return p.Len(), true
			}
			return pm.loc.Interpolate(dir, pm.surface), true
		}
	}
	return 0, false
}

// viewOf finds unit id among this frame's unit views, which are sorted by ID.
func (a *App) viewOf(id protocol.EntityID) (int, bool) {
	return slices.BinarySearchFunc(a.units, id, func(v unitView, id protocol.EntityID) int { return cmp.Compare(v.state.ID, id) })
}

// unitLocal is a targetFunc over this frame's unit views: the planet-local
// center of unit id as drawn (a.units is sorted by ID, like the snapshot).
func (a *App) unitLocal(id protocol.EntityID, body protocol.BodyID) (mathx.Vec3, bool) {
	i, ok := a.viewOf(id)
	if !ok || a.units[i].state.Body != body {
		return mathx.Vec3{}, false
	}
	return a.units[i].local, true
}

// targetRadius is the drawn radius of the unit with id (0 if it isn't drawn).
func (a *App) targetRadius(id protocol.EntityID) float64 {
	i, ok := a.viewOf(id)
	if !ok {
		return 0
	}
	return a.unitRadius(a.units[i].state.Def)
}

func (a *App) unitRadius(def protocol.DefID) float64 { return radiusOf(a.catalog, def) }

// radiusOf is a def's drawn radius (5 when unknown, like interpolateUnits).
func radiusOf(catalog map[protocol.DefID]protocol.DefInfo, def protocol.DefID) float64 {
	if r := catalog[def].Radius; r > 0 {
		return r
	}
	return 5
}

// noteSnapshot runs after each sim step, once prev/curr have advanced: units
// and projectiles that vanished get a flash, unless they may just have left
// sight (fog of war, G7: the fog mask is updated first).
func (a *App) noteSnapshot() {
	a.updateFog(false)
	a.noteGates() // teleportfx.go
	if a.lookOn() {
		a.look.fx.note(a) // lookfx.go
		return
	}
	a.combat.fx = spawnEffectsSeen(a.prev, a.curr, a.catalog, a.ground, a.fogHidden, a.unitAt, a.shotAt, a.combat.fx)
}

// queueCombat works out where the shots are, draws the missiles among them,
// which are solid, and sorts the detailed look's effects for drawSky and
// drawCombat (3D pass).
func (a *App) queueCombat(alpha float64) {
	a.placeShots(alpha) // gunaim.go
	a.drawNukes(alpha)
	if a.lookOn() {
		a.look.fx.drawShots(a, alpha, a.frameDt)
		if !a.skips("effects") {
			a.look.fx.sort(a, alpha, a.camera3D())
		}
	}
}

// drawCombat draws projectiles and effects (3D pass). Effects age by the
// frame time.
func (a *App) drawCombat(alpha float64) {
	c := &a.combat
	if a.lookOn() {
		if !a.skips("effects") {
			a.look.fx.draw()
		}
		return
	}
	if len(c.mats) != len(teamColors) {
		c.mats = make([][]rl.Matrix, len(teamColors))
	}
	for i := range c.mats {
		c.mats[i] = c.mats[i][:0]
	}
	for _, s := range c.shots {
		world := a.bodyPos(s.body, alpha).Add(s.local)
		t := int(s.owner) % len(teamColors)
		c.mats[t] = append(c.mats[t], toMatrix(projectileTransform(world, s.dir)))
	}
	a.light.setEmissive(1) // shots glow regardless of the sun
	for t, mats := range c.mats {
		if len(mats) > 0 {
			a.unitR.drawBucket(meshSphere, shotColor(teamColors[t]), mats)
		}
	}
	a.light.setEmissive(0)

	a.drawGates() // teleportfx.go
	a.drawWavesPlain(alpha)
	c.fx = ageEffects(c.fx, float64(rl.GetFrameTime()))
	for _, e := range c.fx {
		col := rl.NewColor(255, 240, 180, 255) // impact: pale yellow
		if e.death {
			col = rl.NewColor(255, 150, 50, 255) // death: orange
		}
		col.A = byteOf(170 * e.alphaNow())
		pos := a.bodyPos(e.body, alpha).Add(e.local)
		rl.DrawSphereEx(vec(pos), float32(e.radiusNow()), 6, 8, col)
	}
}

// shotColor is the team color pushed toward white so shots read as bright.
func shotColor(team rl.Color) rl.Color {
	c := lerpRGB(rgb{team.R, team.G, team.B}, rgb{255, 255, 255}, 0.45)
	return rl.NewColor(c.R, c.G, c.B, 255)
}

// Bar geometry, in pixels.
const (
	barHeight = 4
	barGap    = 2
	barLift   = 4 // above the unit's projected disc
)

// drawBars draws health and build-progress bars (2D pass) for units that are
// damaged, selected or under construction, on the camera-facing side only;
// units near the limb or far from the camera lose theirs unless selected
// (barsCulled).
// It uses this frame's projected units from handleInput.
func (a *App) drawBars() {
	in := &a.input
	if len(in.projected) != len(a.units) {
		return
	}
	camPos := a.camView().Pos
	for i := range a.units {
		v := &a.units[i]
		p := &in.projected[i]
		if !p.Visible {
			continue
		}
		selected := in.sel.has(v.state.ID)
		health, build := unitBars(v.state, selected, a.settings.Gameplay.HealthBars)
		if !health && !build {
			continue
		}
		if barsCulled(v.up, camPos.Sub(v.center), a.bodyRadius(v.state.Body), selected) {
			continue
		}
		// Screen-space offset above the projected disc: works at any camera pitch.
		w := barWidth(p.Radius)
		x := float32(p.Screen.X - w/2)
		y := float32(p.Screen.Y-max(p.Radius, minPickRadius)) - barLift - barHeight
		if build {
			drawBar(x, y, float32(w), barFraction(v.state.Built, 1), barBuild)
			y -= barHeight + barGap
		}
		if health {
			f := healthBarFraction(v.state)
			drawBar(x, y, float32(w), f, healthColor(f))
		}
	}
}

func drawBar(x, y, w float32, f float64, col rgb) {
	rl.DrawRectangleRec(rl.NewRectangle(x-1, y-1, w+2, barHeight+2), rl.NewColor(0, 0, 0, 200))
	rl.DrawRectangleRec(rl.NewRectangle(x, y, w*float32(f), barHeight), rl.NewColor(col.R, col.G, col.B, 255))
}
