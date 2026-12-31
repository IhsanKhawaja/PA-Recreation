package client

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Wreckage (R6): what destroyed units leave behind (Snapshot.Wrecks), drawn as
// their own model burnt black, knocked over and half sunk, lower the less
// metal is left. Builders reclaim it: right-click one, or press C (the Reclaim
// button) and drag a circle around many.

// wreckView is one wreck, placed on its body: its coordinates are planet-local.
// There can be thousands, so it holds no more than drawing one takes.
type wreckView struct {
	id     protocol.EntityID
	def    protocol.DefID
	body   protocol.BodyID
	metal  float64
	model  *model
	xform  affine
	ground mathx.Vec3 // where it lies
	center mathx.Vec3
	size   float64 // its unit's radius, and
	radius float64 // that of the sphere around the model
	hidden bool    // under a building that stands there now

	pressed uint64 // the tick from which a unit pressed it into the ground, 0 = nobody has (wreckpress.go)
}

// wreckScene is the wrecks of the last snapshot, ready to draw.
type wreckScene struct {
	list  []protocol.WreckState // what views was made from (the sim hands out a new list when anything changes)
	views []wreckView
	spare []wreckView // the last views' room, for the next ones

	quality   Quality // the ground they stand on depends on it
	built     uint64  // tells sets of structures apart
	buildings []building
	drawn     []*wreckView // scratch: in view this frame
	drawnAs   unitView     // scratch: the wreck being queued
	holo      holoBatch

	treads    []treads // scratch: who presses them down
	pressTick uint64   // when that was last looked at
	now       float64  // the time of this frame, in ticks
}

// building is where a structure stands, for builtOver.
type building struct {
	body   protocol.BodyID
	pos    mathx.Vec3
	radius float64
}

const (
	wreckMinPx  = 3.0 // smaller than this on screen, a wreck is not drawn
	wreckMinFar = 9.0 // the same as far away as units are icons, where there is no telling what it is
)

// wreckColor is a wreck in the Classic look.
var wreckColor = rl.NewColor(52, 48, 46, 255)

// wreckFrame places a wreck's model: tipped over a way that depends on its ID,
// and sunk into the ground. left is how much of its metal is left, 0 to 1.
func wreckFrame(frame affine, m *model, info protocol.DefInfo, id protocol.EntityID, left float64) affine {
	spin := 2 * math.Pi * unitPhase(id)
	luck := math.Mod(unitPhase(id)*7.31, 1)
	tilt, sink, squash := 9+10*luck, 0.10, 0.9 // bots and vehicles, degrees and radii
	switch {
	case info.Kind == protocol.DefStructure:
		tilt, sink, squash = 2+3*luck, 0.05, 0.62
	case info.Sub: // low in the water as it is
		tilt, sink = 22+14*luck, 0.08
	case info.Layer == protocol.LayerNaval:
		tilt, sink = 22+14*luck, 0.22
	case info.Layer == protocol.LayerAir:
		tilt, sink = 14+16*luck, 0.05
	}
	h := (m.hi.Y - m.lo.Y) * squash
	sink += m.lo.Y * squash
	axis, back := mathx.V3(math.Cos(spin), 0, math.Sin(spin)), 0.0
	if info.Kind == protocol.DefUnit && info.Chassis == protocol.ChassisSphere && !sixLegged[info.ID] { // bots fall flat, their middle where they stood
		tilt, sink, back = 74+14*luck, -0.22, h/2
	}
	gone := 1 - mathx.Clamp(left, 0, 1)
	at := axis.Cross(mathx.V3(0, 1, 0)).Scale(-back).Add(mathx.V3(0, -sink-gone*0.55*min(h, 1), 0))
	f := frame.then(translate(at)).then(rotateAbout(mathx.Vec3{}, axis, tilt*math.Pi/180))
	f.Y = f.Y.Scale(squash)
	return f
}

// updateWrecks brings the views up to date with the snapshot. Only wrecks that
// are new or lost metal are placed again, unless the ground changed.
func (a *App) updateWrecks() {
	defer a.pressWrecks()
	s, list := &a.wrecks, a.curr.Wrecks
	s.now = float64(a.curr.Tick) + a.acc*float64(a.cfg.TickRate)
	quality, built := QualityClassic, uint64(0)
	if a.lookOn() {
		quality = a.look.q
	}
	for i := range a.curr.Units {
		if u := &a.curr.Units[i]; a.catalog[u.Def].Kind == protocol.DefStructure {
			built = (built ^ uint64(u.ID)) * 1099511628211 // FNV
		}
	}
	same := len(list) == len(s.list) && (len(list) == 0 || &list[0] == &s.list[0])
	if same && quality == s.quality && built == s.built {
		return
	}
	old := s.views
	if quality != s.quality {
		old = nil
	}
	checkAll := built != s.built
	if checkAll {
		s.buildings = s.buildings[:0]
		for i := range a.curr.Units {
			u := &a.curr.Units[i]
			if info := a.catalog[u.Def]; info.Kind == protocol.DefStructure {
				s.buildings = append(s.buildings, building{u.Body, u.Pos, info.Radius})
			}
		}
	}
	s.list, s.quality, s.built, s.views, s.spare = list, quality, built, s.spare[:0], s.views
	for i := range list {
		k := &list[i]
		for len(old) > 0 && old[0].id < k.ID {
			old = old[1:]
		}
		if len(old) > 0 && old[0].id == k.ID && old[0].metal == k.Metal {
			v := old[0]
			if checkAll {
				v.hidden = a.builtOver(k)
			}
			s.views = append(s.views, v)
			continue
		}
		v := a.newWreckView(k)
		if len(old) > 0 && old[0].id == k.ID {
			v.pressed = old[0].pressed
		}
		s.views = append(s.views, v)
	}
}

func (a *App) newWreckView(k *protocol.WreckState) wreckView {
	info := a.catalog[k.Def]
	local := a.liftLocal(k.Body, k.Pos)
	v := makeView(protocol.UnitState{ID: k.ID, Def: k.Def, Built: 1}, info, local, local, k.Forward)
	left := 1.0
	if full := info.Cost.Metal / 2; full > 0 {
		left = k.Metal / full
	}
	return wreckView{id: k.ID, def: k.Def, body: k.Body, metal: k.Metal, model: v.model,
		xform: wreckFrame(v.xform, v.model, info, k.ID, left), ground: v.ground, center: v.center,
		size: info.Radius, radius: v.radius, hidden: a.builtOver(k)}
}

// builtOver reports whether a building stands on wreck k, which is then
// somewhere inside it and not drawn.
func (a *App) builtOver(k *protocol.WreckState) bool {
	for i := range a.wrecks.buildings {
		if b := &a.wrecks.buildings[i]; b.body == k.Body && b.pos.Sub(k.Pos).LenSq() < b.radius*b.radius {
			return true
		}
	}
	return false
}

// wreckShows reports whether k is worth drawing, lying at world point at: big
// enough on a screen h pixels high.
func (a *App) wreckShows(k *wreckView, at, cam mathx.Vec3, h float64) bool {
	d := at.Dist(cam)
	least := wreckMinPx
	if d >= a.iconFactor()*iconDist && a.iconsOn() {
		least = wreckMinFar
	}
	least *= effects.wreckPx()
	return !k.hidden && modelPx(k.radius, d, h, 45) >= least
}

// wrecksInView lists the wrecks worth drawing.
func (a *App) wrecksInView(alpha float64) []*wreckView {
	s := &a.wrecks
	s.drawn = s.drawn[:0]
	if a.sys.mix > 0 || len(s.views) == 0 || a.skips("wrecks") {
		return nil
	}
	cam, origin, radius := a.camView(), a.bodyPos(a.focus, alpha), a.bodyRadius(a.focus)
	w, h := float64(rl.GetScreenWidth()), float64(max(rl.GetScreenHeight(), 1))
	for i := range s.views {
		k := &s.views[i]
		if at := origin.Add(k.ground); k.body == a.focus && a.wreckShows(k, at, cam.Pos, h) && inView(cam, w/h, at, 3*k.radius, origin, radius) {
			s.drawn = append(s.drawn, k)
		}
	}
	return s.drawn
}

// asUnit is wreck k as the view of a unit without an owner or any health left,
// with its body's center at origin. It is good until the next call.
func (s *wreckScene) asUnit(a *App, k *wreckView, origin mathx.Vec3) *unitView {
	v := &s.drawnAs
	if v.state.Def != k.def || v.info.ID != k.def {
		v.info = a.catalog[k.def]
	}
	v.state = protocol.UnitState{ID: k.id, Def: k.def, Body: k.body, Layer: v.info.Layer, Pos: k.ground, MaxHealth: 1, Built: 1}
	v.model, v.xform, v.radius, v.up = k.model, k.xform, k.radius, k.ground.Norm()
	v.ground, v.center, v.local = origin.Add(k.ground), origin.Add(k.center), k.center
	v.xform.T = origin.Add(v.xform.T).Sub(v.up.Scale(k.sunk(s.now)))
	return v
}

// drawWrecks draws the wrecks in the Classic look; the others queue them with
// the units (look.go).
func (a *App) drawWrecks(alpha float64) {
	h := &a.wrecks.holo
	h.reset()
	origin := a.bodyPos(a.focus, alpha)
	for _, k := range a.wrecksInView(alpha) {
		f := k.xform
		f.T = origin.Add(f.T).Sub(k.ground.Norm().Scale(k.sunk(a.wrecks.now)))
		h.add(k.model, f)
	}
	for m, mats := range h.buckets {
		if len(mats) > 0 {
			a.unitR.drawBucket(meshKind(m), wreckColor, mats)
		}
	}
}

// pickWreck is the wreck under planet-local point p on body: the closest whose
// footprint, or a little more, holds it, and that can be seen. nil if none.
func (a *App) pickWreck(body protocol.BodyID, origin, p mathx.Vec3) *wreckView {
	var best *wreckView
	cam, h := a.camView().Pos, float64(rl.GetScreenHeight())
	least := math.Inf(1)
	for i := range a.wrecks.views {
		k := &a.wrecks.views[i]
		if d := k.ground.Dist(p); k.body == body && d < k.size*1.2+1.5 && d < least && a.wreckShows(k, origin.Add(k.ground), cam, h) {
			best, least = k, d
		}
	}
	return best
}

// describe is the hover text of a wreck.
func (a *App) describeWreck(k *wreckView) string {
	return fmt.Sprintf("wreck of a %s  %.0f metal", a.catalog[k.def].Name, k.metal)
}

// wreckCenter is where wreck id is drawn, planet-local.
func (a *App) wreckCenter(id protocol.EntityID) (mathx.Vec3, bool) {
	i, ok := slices.BinarySearchFunc(a.wrecks.views, id, func(k wreckView, id protocol.EntityID) int { return int(int64(k.id) - int64(id)) })
	if !ok {
		return mathx.Vec3{}, false
	}
	k := &a.wrecks.views[i]
	return k.ground.Add(k.ground.Norm().Scale(0.4 * k.size)), true
}

// reclaimers are the selected units that can take metal out of wrecks.
func reclaimers(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) selection {
	var out selection
	forSelected(sel, units, func(u *protocol.UnitState) {
		if d := catalog[u.Def]; d.Kind == protocol.DefUnit && d.BuildRate > 0 && u.Built >= 1 && u.Body != 0 {
			out = append(out, u.ID)
		}
	})
	return out
}

// reclaimCommand tells the selection's builders to reclaim every wreck in the
// circle (center, radius) on body.
func reclaimCommand(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool) (protocol.Command, bool) {
	ids := reclaimers(sel, units, catalog)
	if body == 0 || radius <= 0 || center == (mathx.Vec3{}) || len(ids) == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{Player: player, Kind: protocol.CmdReclaim, Units: ids, Body: body, Pos: center, Radius: radius, Append: appendIt}, true
}
