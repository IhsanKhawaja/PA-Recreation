package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	rules "github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Turning a building and building in a line: the raylib side of buildline.go.

// updatePlacing works out where the picked structure goes this frame: under
// the cursor, or while the button is held where it went down (in.build). It
// runs before the frame's clicks.
func (a *App) updatePlacing(mouse screenPt, shift bool, alpha float64, project func(mathx.Vec3) screenPt) {
	in := &a.input
	in.placeShown, in.sites = false, in.sites[:0]
	d := &in.build
	info, ok := a.catalog[in.placing]
	if d.on && (!ok || d.body != a.focus) { // put away, or Tab went to another body
		*d = buildDrag{}
	}
	if !ok {
		return
	}
	var pm *planetMesh
	switch {
	case d.on:
		pm = a.meshOf(d.body)
		if DemoGesture.Place != "" && pm != nil { // it stays where the scene has it
			mouse = project(a.bodyPos(d.body, alpha).Add(d.to))
		} else if a.hover.ok && a.hover.planet.body == d.body {
			d.to, d.whole = a.hover.local, false
		} else if !a.hover.ok && !a.mini.over { // past its edge, like the circles of orders
			d.whole = true
		}
	case a.hover.ok:
		pm = a.hover.planet
	}
	if pm == nil {
		return
	}
	at := a.hover.local
	if d.on {
		at = d.at
	}
	if info.Speed > 0 { // sandbox.go: units
		in.sites, in.placeShown, in.placeBody = append(in.sites, sandboxSite(at)), true, pm.body
		in.place = in.sites[0].placement
		return
	}
	env := placeEnv{td: &pm.terrain, loc: pm.loc, surface: pm.surface, ghosts: a.curr.Ghosts}
	in.place = env.place(info, at, pm.body, localPlayer, a.curr.Units, a.catalog)
	in.placeShown, in.placeBody = true, pm.body
	first := buildSite{placement: in.place}
	if d.area = 0; !d.on {
		in.sites = append(in.sites, first)
		return
	}
	d.moved = d.moved || d.start.dist(mouse) >= dragThreshold
	if !d.moved {
		in.sites = append(in.sites, first)
		return
	}
	d.facing = turnTo(first.Pos, d.to, info.Radius, d.facing)
	first.facing = d.facing
	var queued []rules.Structure
	if shift || d.shift {
		queued = queuedSites(buildersOf(in.roles.tabs, in.placing), a.curr.Units, pm.body, a.catalog)
	}
	if info.NeedsMetalSpot && !shift && !d.shift {
		env.from = a.nearestBuilder(pm.body, d.at)
	}
	if info.NeedsMetalSpot && d.whole {
		d.area = math.Pi
		in.sites = append(in.sites, env.buildArea(info, first, d.area, pm.body, localPlayer, a.curr.Units, a.catalog, queued)...)
		return
	}
	far := project(a.bodyPos(pm.body, alpha).Add(first.Pos)).dist(mouse)
	in.sites = append(in.sites, env.buildLine(info, first, d.to, far, pm.body, localPlayer, a.curr.Units, a.catalog, queued)...)
	if angle := first.Pos.AngleTo(d.to); info.NeedsMetalSpot && far >= buildLineMinPx && angle*env.td.Radius >= lineStep(info, a.catalog) {
		d.area = angle
	}
}

// nearestBuilder is where the builder on body stands that is nearest to pos, or
// pos without one.
func (a *App) nearestBuilder(body protocol.BodyID, pos mathx.Vec3) mathx.Vec3 {
	best, least := pos, math.Inf(1)
	forSelected(selection(buildersOf(a.input.roles.tabs, a.input.placing)), a.curr.Units, func(u *protocol.UnitState) {
		if d := u.Pos.AngleTo(pos); u.Body == body && d < least {
			best, least = u.Pos, d
		}
	})
	return best
}

// pressPlacing is the left button going down with a structure picked.
func (a *App) pressPlacing(mouse screenPt, shift bool) {
	if a.hover.ok {
		a.input.build = buildDrag{on: true, shift: shift, body: a.hover.planet.body, at: a.hover.local, to: a.hover.local, start: mouse}
	}
}

// releasePlacing gives the orders when the button comes up. The structure stays
// picked with shift, and where nothing could be built.
func (a *App) releasePlacing(shift bool) {
	in := &a.input
	if !in.build.on || DemoGesture.Place != "" || rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		return
	}
	shift = shift || in.build.shift
	in.build = buildDrag{}
	if a.sandboxOpen() { // it stays in hand
		a.pending = append(a.pending, a.sandboxPlace(a.catalog[in.placing], in.placeBody, in.sites)...)
		return
	}
	cmds := buildCommands(localPlayer, buildersOf(in.roles.tabs, in.placing), in.placing, in.placeBody, in.sites, shift)
	a.pending = append(a.pending, cmds...)
	if len(cmds) > 0 && !shift {
		in.placing = ""
	}
}

// dropBuildDrag takes back the drag in progress; the structure stays picked. A
// right button that is down does nothing more.
func (in *inputState) dropBuildDrag() { in.build, in.rightHold = buildDrag{}, rightHold{} }

// placeDecals holds the rings under what is being placed or landed.
var placeDecals decalBatch

var placeHolo holoBatch

// drawPlacementGhost draws the structures being placed (3D pass): each as light,
// on a ring with an arrowhead at its front.
func (a *App) drawPlacementGhost(alpha float64) {
	in := &a.input
	info, ok := a.catalog[in.placing]
	if !ok || !in.placeShown || len(in.sites) == 0 {
		return
	}
	center, surf, cam := a.bodyPos(in.placeBody, alpha), a.surfaceOf(in.placeBody), a.camView().Pos
	b := &placeDecals // first, to show through the ghosts
	b.reset()
	if r := in.build.area; r > 0 {
		if r == math.Pi {
			r /= 2 // half way round, where it can be seen
		}
		at := in.place.Pos
		b.ring(surf, center, at, r*a.bodyRadius(in.placeBody), decalWidth(cam.Dist(center.Add(at)), orderMarkerPx*1.4, orderMarkerMinW*1.6), 96, ghostOK)
	}
	if n := len(in.sites); n > 1 {
		w := decalWidth(cam.Dist(center.Add(in.sites[0].Pos)), queueLinePx, queueLineMinW)
		for i := 1; i < n; i++ {
			queueArcPts = queueArc(queueArcPts[:0], surf, in.sites[i-1].Pos, in.sites[i].Pos, queueArcStep)
			b.polyline(center, queueArcPts, w, queueLineColor)
		}
	}
	for i := range in.sites {
		s := &in.sites[i]
		d := cam.Dist(center.Add(s.Pos))
		col := opaque(siteColor(s.OK))
		b.ring(surf, center, s.Pos, info.Radius, decalWidth(d, selectRingPx, selectRingMinW), 24, col)
		b.front(surf, center, s.Pos, rules.Facing(s.Pos.Norm(), s.facing), info.Radius, decalWidth(d, frontArrowPx, 0), col)
	}
	b.draw(cam)
	for _, ok := range [2]bool{true, false} { // by color, so that a line takes few draws
		placeHolo.reset()
		placeFrames = placeFrames[:0]
		for i := range in.sites {
			s := &in.sites[i]
			if s.OK != ok {
				continue
			}
			up := s.Pos.Norm()
			placeFrames = append(placeFrames, modelFrame(center.Add(a.siteLocal(in.placeBody, info, a.liftLocal(in.placeBody, s.Pos))), up, rules.Facing(up, s.facing), info.Radius, 1))
		}
		if len(placeFrames) == 0 || a.lookOn() && a.look.drawMany(in.placing, info.Chassis, placeFrames, opaque(siteColor(ok)), true) {
			continue
		}
		for _, f := range placeFrames {
			placeHolo.add(modelOf(in.placing, info.Chassis), f)
		}
		col := siteColor(ok)
		col.A = holoAlpha
		placeHolo.flushTint(a.unitR, col, holoEmissive)
	}
}

var placeFrames []affine

// siteLocal is where a structure of info ordered at pos on the ground stands:
// there, or in orbit right above.
func (a *App) siteLocal(body protocol.BodyID, info protocol.DefInfo, pos mathx.Vec3) mathx.Vec3 {
	if info.Layer != protocol.LayerOrbital {
		return pos
	}
	if pm := a.meshOf(body); pm != nil {
		return pos.Norm().Scale(pm.terrain.Radius + pm.terrain.OrbitAltitude)
	}
	return pos
}

func siteColor(ok bool) rl.Color {
	if ok {
		return ghostOK
	}
	return ghostBad
}

func opaque(c rl.Color) rl.Color { c.A = 255; return c }

const (
	frontArrowPx   = 14.0 // the arrowhead's length on the screen, at least about this
	frontArrowGrid = 4    // squares along and across it, to follow the ground
	frontArrowGap  = 0.12 // between ring and arrowhead, in radii
)

// front paints an arrowhead on the ground at a structure's front.
func (b *decalBatch) front(surf surfaceFunc, origin, pos, facing mathx.Vec3, radius, least float64, col rl.Color) {
	length := max(0.6*radius, least)
	side := pos.Norm().Cross(facing)
	from := radius * (1 + frontArrowGap)
	var at [frontArrowGrid + 1][frontArrowGrid + 1]mathx.Vec3 // from its foot to its tip, and across
	for i := range at {
		t := float64(i) / frontArrowGrid
		for j := range at[i] {
			across := (2*float64(j)/frontArrowGrid - 1) * (1 - t) * 0.7 * length
			at[i][j] = origin.Add(projectPoint(surf, pos.Add(facing.Scale(from+t*length)).Add(side.Scale(across))))
		}
	}
	for i := range frontArrowGrid {
		for j := range frontArrowGrid {
			p, q, r, s := at[i][j], at[i][j+1], at[i+1][j], at[i+1][j+1]
			b.verts = append(b.verts, p, r, s, p, s, q)
			for range 6 {
				b.cols = append(b.cols, col)
			}
		}
	}
}

// ghostDoubt is the color of a hint that something may not work out.
var ghostDoubt = rl.NewColor(255, 214, 120, 255)

// spotDoubt says why the metal spot at pos may be taken, as far as the player can
// know: the sim takes the order, and the builder finds out when it gets there.
func (a *App) spotDoubt(body protocol.BodyID, pos mathx.Vec3) string {
	pm := a.meshOf(body)
	if pm == nil {
		return ""
	}
	return spotDoubt(pm.fog, a.curr.Blips, body, pos)
}

func spotDoubt(fog *fogMask, blips []protocol.BlipState, body protocol.BodyID, pos mathx.Vec3) string {
	if fog == nil || fog.visible[fog.loc.Nearest(pos.Norm())] {
		return ""
	}
	for _, b := range blips {
		if b.Body == body && b.Pos.Dist(pos) < 12 {
			return "the radar sees something there already"
		}
	}
	return "out of sight, the enemy may have it"
}

// coversMetal reports whether a structure at pos leaves no room for an extractor on
// one of the body's metal spots: one whose middle is less than reach from its own.
func coversMetal(td *protocol.TerrainData, pos mathx.Vec3, reach float64) bool {
	dir := pos.Norm()
	least := math.Cos(reach / td.Radius)
	for _, c := range td.MetalSpots {
		if td.Cells[c].Dot(dir) > least {
			return true
		}
	}
	return false
}

// extractorRadius is that of the smallest structure that goes on a metal spot.
func extractorRadius(catalog map[protocol.DefID]protocol.DefInfo) float64 {
	least := math.Inf(1)
	for _, d := range catalog {
		if d.NeedsMetalSpot {
			least = min(least, d.Radius)
		}
	}
	if math.IsInf(least, 1) {
		return 0
	}
	return least
}

// drawPlacingHint says beside the cursor what the picked structure does there
// (2D pass): a line of text, or while the button is held a box.
func (a *App) drawPlacingHint(mouse screenPt) {
	in := &a.input
	info, ok := a.catalog[in.placing]
	if !ok {
		return
	}
	sw := float64(rl.GetScreenWidth())
	if in.build.on && in.build.moved && len(in.sites) > 0 {
		title, note, bad := buildDragText(info.Name, in.sites, shiftDown() || in.build.shift, info.NeedsMetalSpot)
		const tall, small = 27, 20
		w := float64(max(faceWidth(faceBold, title, visorSize(tall)), faceWidth(faceBody, note, visorSize(small)))) + px(40)
		r := boxAt(min(mouse.X+px(30), sw-w-px(12)), min(mouse.Y+px(26), hudBottom()-px(86)), w, px(74))
		visorPane(r, rl.White)
		lamp, col := visorGood, visorDim
		if bad {
			lamp, col = visorWarn, visorWarn
		}
		visorBar(boxAt(r.Min.X+px(9), r.Min.Y+px(12), px(5), r.Max.Y-r.Min.Y-px(24)), lamp)
		stamp(faceBold, title, r.Min.X+px(26), r.Min.Y+px(25), tall, visorText, alignLeft)
		stamp(faceBody, note, r.Min.X+px(26), r.Min.Y+px(52), small, col, alignLeft)
		return
	}
	if a.mini.over || in.onButton(mouse) { // it would lie on the map or on the tiles
		return
	}
	msg, col := info.Name+": click to build, drag to turn it or to build a line", visorText
	if info.NeedsMetalSpot {
		msg = info.Name + ": click to build, drag for all metal in a circle"
	}
	if t := a.sandboxHint(info); t != "" {
		msg = t
	}
	if in.placeShown && in.place.Assist {
		msg = "assist: click to help build this " + info.Name
	}
	if in.placeShown && !in.place.OK {
		msg, col = "can't build here: "+in.place.Reason, warnCol
	} else if in.placeShown && info.NeedsMetalSpot && !in.place.Assist {
		if t := a.spotDoubt(in.placeBody, in.place.Pos); t != "" {
			msg, col = info.Name+": "+t, ghostDoubt
		}
	} else if in.placeShown && !in.place.Assist && info.Speed == 0 {
		if pm := a.meshOf(in.placeBody); pm != nil && info.Layer != protocol.LayerOrbital &&
			coversMetal(&pm.terrain, in.place.Pos, info.Radius+extractorRadius(a.catalog)) {
			msg, col = info.Name+": covers a metal spot, no extractor will fit there", ghostDoubt
		}
	}
	size := lineSize(16)
	x := min(int32(mouse.X)+18, int32(sw)-measureText(msg, size)-8)
	y := min(int32(mouse.Y)+18, int32(hudBottom())-size-8)
	shadowText(faceBody, msg, x, y, size, col)
}
