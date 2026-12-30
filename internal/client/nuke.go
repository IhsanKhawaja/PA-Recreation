package client

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Missiles (R8): the one standing in its launcher, the one in flight and what
// it does where it lands.

// nukeLow: a missile that is gone higher up than this was shot down.
const nukeLow = 25.0

// shotDownEta: so is one that had more ticks than this to go.
const shotDownEta = 30

// isNuke reports whether p is a missile launched on orders.
func isNuke(p *protocol.ProjectileState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	return p.Special && catalog[p.From].Magazine > 0
}

// missilesReady names the missiles the launchers ids hold: "ICBM", "2 ICBM, 1 IPBM",
// "none".
func missilesReady(ids []protocol.EntityID, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) string {
	var kinds []protocol.DefID
	n := map[protocol.DefID]int{}
	forSelected(ids, units, func(u *protocol.UnitState) {
		if u.Ammo > 0 {
			if n[u.Loaded] == 0 {
				kinds = append(kinds, u.Loaded)
			}
			n[u.Loaded] += u.Ammo
		}
	})
	if len(kinds) == 0 {
		return "none"
	}
	slices.Sort(kinds)
	out := make([]string, len(kinds))
	for i, k := range kinds {
		if out[i] = catalog[k].Name; n[k] > 1 || len(ids) > 1 {
			out[i] = fmt.Sprintf("%d %s", n[k], out[i])
		}
	}
	return strings.Join(out, ", ")
}

// reachesBody reports whether u, a launcher with a missile, can send it to body:
// an IPBM flies to every body but its own, an ICBM only there.
func reachesBody(u *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, body protocol.BodyID) bool {
	return u.Ammo > 0 && catalog[u.Loaded].Interplanetary == (u.Body != body)
}

// launchKinds reports which kinds of missiles the launchers in sel have ready.
func launchKinds(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (here, across bool) {
	forSelected(sel, units, func(u *protocol.UnitState) {
		if d := catalog[u.Def]; d.Magazine > 0 && d.SpecialRange > 0 && u.Built >= 1 && u.Ammo > 0 {
			if catalog[u.Loaded].Interplanetary {
				across = true
			} else {
				here = true
			}
		}
	})
	return here, across
}

// launchLabel is the command panel's button for them.
func launchLabel(here, across bool) string {
	switch {
	case here && !across:
		return "Launch ICBM"
	case across && !here:
		return "Launch IPBM"
	}
	return "Launch"
}

// launchHint is the text beside the cursor while a missile is being aimed, and
// whether it can go where the cursor is. canGo is that for the body under the
// cursor, over whether there is one.
func launchHint(here, across, over, canGo bool) (string, bool) {
	switch {
	case over && !canGo && across && here:
		return "None of these missiles goes to this planet", false
	case over && !canGo && across:
		return "An IPBM only hits other planets: press Tab to go to one", false
	case over && !canGo:
		return "An ICBM stays on its own planet", false
	case across && here:
		return "MISSILE: click where it comes down (Esc cancels)", true
	case across:
		return "IPBM: click where it comes down (Esc cancels)", true
	}
	return "ICBM: click where it comes down (Esc cancels)", true
}

// missileOf is the kind of missile launcher def makes, for other bodies or its own.
func missileOf(launcher protocol.DefID, across bool, catalog map[protocol.DefID]protocol.DefInfo) protocol.DefID {
	for _, id := range catalog[launcher].Builds {
		if catalog[id].Interplanetary == across {
			return id
		}
	}
	return ""
}

// missileFrame is where a missile of radius r is drawn, nose along dir, with its
// tail at foot.
func missileFrame(foot, dir mathx.Vec3, r float64) affine {
	return modelFrame(foot, dir, dir.AnyPerp(), r, 1)
}

// missileWith is the missile with that ID in s, nil when it is down or id is 0.
func missileWith(s *protocol.Snapshot, id protocol.ProjectileID) *protocol.ProjectileState {
	if id == 0 {
		return nil
	}
	i, ok := slices.BinarySearchFunc(s.Projectiles, id, func(p protocol.ProjectileState, id protocol.ProjectileID) int { return cmp.Compare(p.ID, id) })
	if !ok {
		return nil
	}
	return &s.Projectiles[i]
}

// landsText says when a missile with eta ticks to go lands.
func landsText(eta, rate int) string {
	return fmt.Sprintf("lands in %d s", (eta+rate-1)/max(rate, 1))
}

// landings calls f for each missile of the player's side that is on its way to the body on
// screen: where it lands, and how far it reaches.
func (a *App) landings(f func(p *protocol.ProjectileState, reach float64)) {
	for i := range a.curr.Projectiles {
		if p := &a.curr.Projectiles[i]; p.Dest != (mathx.Vec3{}) && isNuke(p, a.catalog) && (p.To == a.focus || p.To == 0 && p.Body == a.focus) {
			f(p, a.catalog[p.From].SpecialRadius)
		}
	}
}

// drawLandings marks the ground that missiles on their way will destroy (3D pass).
func (a *App) drawLandings(alpha float64) {
	b := &patrolDecals
	b.reset()
	cam, any := a.camView().Pos, false
	a.landings(func(p *protocol.ProjectileState, reach float64) {
		any = true
		origin := a.bodyPos(a.focus, alpha)
		w := decalWidth(cam.Dist(origin.Add(p.Dest)), orderMarkerPx, orderMarkerMinW)
		b.ring(a.surfaceOf(a.focus), origin, p.Dest, reach, w, 96, nukeColor)
		b.ring(a.surfaceOf(a.focus), origin, p.Dest, 6, w, 24, nukeColor)
	})
	if any {
		b.draw(cam)
	}
}

// drawLandingTimes writes beside those marks when they land (2D pass).
func (a *App) drawLandingTimes(alpha float64) {
	cam := a.camera3D()
	eye := mvec(cam.Position)
	a.landings(func(p *protocol.ProjectileState, _ float64) {
		at := a.bodyPos(a.focus, alpha).Add(p.Dest)
		if p.Dest.Dot(eye.Sub(at)) <= 0 {
			return // round the back
		}
		s := rl.GetWorldToScreen(vec(at), cam)
		shadowText(faceBold, landsText(p.Eta, a.cfg.TickRate), int32(s.X)+16, int32(s.Y)-lineSize(20)/2, lineSize(20), nukeColor)
	})
}

// drawNukes draws the missiles and the thrown units in flight, and those of the player's own that
// stand ready in their launchers (3D pass).
func (a *App) drawNukes(alpha float64) {
	put := func(missile protocol.DefID, foot, dir mathx.Vec3, owner protocol.PlayerID) {
		m, ok := a.catalog[missile]
		if !ok {
			return
		}
		frame := missileFrame(foot, dir, m.Radius)
		tint := teamColors[int(owner)%len(teamColors)]
		if !a.lookOn() || !a.look.drawNow(m.ID, m.Chassis, frame, tint, false) {
			a.unitR.drawModel(m.ID, m.Chassis, frame, tint, false, 255)
		}
	}
	for i, s := range a.combat.shots { // units on their way through the air (sim/throw.go)
		if p := &a.curr.Projectiles[i]; p.Cargo != "" {
			dir := s.dir
			if dir == (mathx.Vec3{}) {
				dir = s.local.Norm()
			}
			put(p.Cargo, a.bodyPos(s.body, alpha).Add(s.local), dir, p.Owner)
		}
	}
	for i, s := range a.combat.shots {
		if p := &a.curr.Projectiles[i]; isNuke(p, a.catalog) {
			dir := s.dir
			if dir == (mathx.Vec3{}) {
				dir = s.local.Norm()
			}
			put(missileOf(p.From, p.To != 0, a.catalog), a.bodyPos(s.body, alpha).Add(s.local).Sub(dir.Scale(nukeHalf)), dir, p.Owner)
		}
	}
	for i := range a.units {
		if v := &a.units[i]; v.state.Ammo > 0 && v.info.SpecialRange > 0 && !v.off && v.state.Body != 0 {
			put(v.state.Loaded, v.ground.Add(v.up.Scale(1)), v.up, v.state.Owner)
		}
	}
}

// crossBodies smooths the tick in which a missile leaves a planet's frame or
// enters another's: interpolateProjectiles has only one position for it there.
func (a *App) crossBodies(shots []projectileView, alpha float64) {
	j := 0
	for i := range shots {
		p := &a.curr.Projectiles[i]
		for j < len(a.prev.Projectiles) && a.prev.Projectiles[j].ID < p.ID {
			j++
		}
		if p.To == 0 || j >= len(a.prev.Projectiles) || a.prev.Projectiles[j].ID != p.ID || a.prev.Projectiles[j].Body == p.Body {
			continue
		}
		q := &a.prev.Projectiles[j]
		was := a.bodyPos(q.Body, 0).Add(q.Pos).Sub(a.bodyPos(p.Body, 0))
		shots[i].local = was.Lerp(p.Pos, alpha)
		if d := p.Pos.Sub(was); d.LenSq() > 1e-12 {
			shots[i].dir = d.Norm()
		}
	}
}

// nukeHalf is half the missile's length, from its position to its tail.
const nukeHalf = 12.0

// nukeFlame is the engine of missile s: a long flame and a thick trail.
func (f *lookFX) nukeFlame(id protocol.ProjectileID, s projectileView, w, dir mathx.Vec3, dt float64) {
	defer f.as(rankNuke)()
	tail := dir.Scale(-nukeHalf)
	f.now(fxShot, w.Add(tail).Sub(dir.Scale(9)), dir.Scale(9), 2.6, colHot, 1, 0, 0)
	f.now(fxGlow, w.Add(tail), dir, 16, colFireLight, 0.8, 0, 0)
	if dt <= 0 {
		return
	}
	at := s.local.Add(tail)
	from, ok := f.trail[id]
	f.trail[id] = at
	if gap := at.Dist(from); ok && gap < 60 {
		for t := 0.0; t < gap; t += 2.2 {
			p := from.Lerp(at, t/gap)
			f.add(puff{kind: fxFire, body: s.body, p: p, v: dir.Scale(-8), s0: 1.6, s1: 3, life: f.span(0.25, 0.45), drag: 1, col: white3, a: 0.9})
			f.add(puff{kind: fxSmoke, body: s.body, p: p, v: f.ball(), s0: 2.2, s1: f.span(5, 8), life: f.span(3, 5), age: -0.2, drag: 1, col: colSteam, a: 0.5})
		}
	}
}

// nukeColor marks the ground a missile being aimed will destroy.
var nukeColor = rl.NewColor(255, 70, 50, 235)

// mushroom is a missile going off whose blast reaches reach: a flash, dust running
// outward, and a cloud that climbs on its stem and stands for a while. Its shockwave
// is drawn from the snapshots (shockwave.go).
func (f *lookFX) mushroom(body protocol.BodyID, p mathx.Vec3, reach, floor float64, slope mathx.Vec3) {
	defer f.as(rankNuke)()
	up := p.Norm()
	g := up.Scale(floor + 0.5)
	c := up.Scale(floor + reach*0.12)
	f.light(lamp{body: body, p: up.Scale(floor + reach*0.4), col: [3]float32{160, 110, 60}, reach: reach * 3, life: 3.5})
	f.add(puff{kind: fxFlash, body: body, p: c, s0: reach * 1.6, s1: reach * 2.6, life: 0.4, col: white3, a: 1})
	f.add(puff{kind: fxGlow, body: body, p: c, s0: reach * 2.4, s1: reach * 1.6, life: 3, col: colFireLight, a: 0.9})
	f.add(puff{kind: fxScorch, body: body, p: up.Scale(floor + 0.2), axis: slope, s0: reach * 0.75, s1: reach * 0.75, life: 90, a: 1})
	side := up.AnyPerp().Norm()
	out := func() mathx.Vec3 { return rotateAbout(mathx.Vec3{}, up, f.rnd()*2*math.Pi).applyDir(side) }
	for range f.count(110) { // dust, running outward
		d := out()
		f.add(puff{kind: fxSmoke, body: body, p: g.Add(d.Scale(reach * f.span(0.08, 0.25))), v: d.Scale(reach * f.span(0.45, 0.75)).Add(up.Scale(f.span(2, 8))),
			s0: reach * 0.06, s1: reach * f.span(0.12, 0.2), life: f.span(2.5, 5), drag: 0.8, col: colDust, a: 0.6, floor: floor})
	}
	const rise = 0.17            // of reach, per second, until it stands
	for i := range f.count(90) { // the stem
		h := float64(i%30) / 30
		q := up.Scale(floor + reach*0.75*h*f.rnd()).Add(out().Scale(reach * f.span(0, 0.09)))
		f.add(puff{kind: fxSmoke, body: body, p: q, v: up.Scale(reach * rise * f.span(0.3, 0.9)), s0: reach * 0.09, s1: reach * f.span(0.14, 0.22),
			life: f.span(6, 11), age: -0.1 - 0.7*h, drag: 0.25, col: colSmokeDark, a: 0.75, floor: floor})
	}
	for range f.count(130) { // the cap: a rolling ring of fire that turns to smoke
		d := out()
		r := reach * f.span(0.04, 0.3)
		q := c.Add(d.Scale(r * 0.4)).Add(up.Scale(reach * f.span(0, 0.1)))
		v := d.Scale(r * 0.55).Add(up.Scale(reach * (0.62 - 0.55*r/reach)))
		f.add(puff{kind: fxFire, body: body, p: q, v: v, s0: reach * 0.08, s1: reach * f.span(0.16, 0.26), life: f.span(1.6, 3), age: -f.rnd() * 0.3, drag: 0.8, col: white3, a: 1, floor: floor})
		f.add(puff{kind: fxSmoke, body: body, p: q.Add(v.Scale(0.45)), v: v.Scale(0.68), s0: reach * 0.12, s1: reach * f.span(0.24, 0.36), life: f.span(6, 11), age: -0.9 - f.rnd()*0.6, drag: 0.75, col: colSmokeDark, a: 0.8, floor: floor})
	}
}
