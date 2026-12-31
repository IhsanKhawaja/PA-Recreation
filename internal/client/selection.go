package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Selection and input-to-command logic. Everything in this file is pure (no
// raylib calls) so it can be unit tested with a fake projection; input.go
// reads raylib input and calls into it.

// dragThreshold is how far (pixels) the mouse must move with the left button
// held before a click becomes a box select.
const dragThreshold = 6.0

// screenPt is a point in screen pixels.
type screenPt struct{ X, Y float64 }

func (p screenPt) dist(q screenPt) float64 { return math.Hypot(p.X-q.X, p.Y-q.Y) }

// screenRect is an axis-aligned screen rectangle. rectFrom normalizes it.
type screenRect struct{ Min, Max screenPt }

func rectFrom(a, b screenPt) screenRect {
	return screenRect{
		Min: screenPt{math.Min(a.X, b.X), math.Min(a.Y, b.Y)},
		Max: screenPt{math.Max(a.X, b.X), math.Max(a.Y, b.Y)},
	}
}

func (r screenRect) contains(p screenPt) bool {
	return p.X >= r.Min.X && p.X <= r.Max.X && p.Y >= r.Min.Y && p.Y <= r.Max.Y
}

// projectFunc maps a world-space point to screen pixels.
type projectFunc func(world mathx.Vec3) screenPt

// camView is the camera information selection needs, in world space.
type camView struct {
	Pos     mathx.Vec3
	Forward mathx.Vec3 // unit vector toward the target
	Up      mathx.Vec3 // unit vector, screen-up
}

// projectedUnit is a unit as seen on screen this frame.
type projectedUnit struct {
	ID        protocol.EntityID
	Def       protocol.DefID
	Owner     protocol.PlayerID
	Screen    screenPt
	Radius    float64 // projected radius in pixels
	Barrel    screenPt
	BarrelR   float64 // a second disc to click, around Barrel (unitView.barrelBall); 0 = none
	Visible   bool    // on the camera-facing side of its planet and in front of the camera
	Structure bool    // a structure (DefStructure), not a mobile unit; box select filters on it
	Support   bool    // a mobile unit that can build (isSupport); box select filters on it (G10)
}

// bodyGeom returns a body's world-space center and radius (0 = occludes
// nothing, e.g. body 0 for units in transit).
type bodyGeom func(protocol.BodyID) (center mathx.Vec3, radius float64)

// projectUnits projects every unit view to screen space. A unit is visible
// when it is in front of the camera and its own body doesn't hide it
// (hiddenByBody), so orbital and air units just past the limb, which show
// against space, stay selectable.
func projectUnits(units []unitView, cam camView, project projectFunc, body bodyGeom, out []projectedUnit) []projectedUnit {
	had := len(out)
	out = slices.Grow(out, len(units))[:had+len(units)]
	sideBySide(len(units), func(from, to int) { projectSome(units, cam, project, body, out[had:], from, to) })
	return out
}

// projectSome fills out[from:to].
func projectSome(units []unitView, cam camView, project projectFunc, body bodyGeom, out []projectedUnit, from, to int) {
	var on protocol.BodyID
	center, radius := body(on)
	for i := from; i < to; i++ {
		v := &units[i]
		if v.state.Body != on {
			on = v.state.Body
			center, radius = body(on)
		}
		toCam := cam.Pos.Sub(v.center)
		visible := v.state.Aboard == 0 && toCam.Dot(cam.Forward) < 0 && !hiddenByBody(cam.Pos, v.center, center, radius)
		p := projectedUnit{ID: v.state.ID, Def: v.state.Def, Owner: v.state.Owner, Visible: visible,
			Structure: v.info.Kind == protocol.DefStructure, Support: isSupport(v.info)}
		if visible {
			p.Screen = project(v.center)
			edge := project(v.center.Add(cam.Up.Scale(pickRadius(v))))
			p.Radius = p.Screen.dist(edge)
			if at, r, ok := v.barrelBall(); ok {
				p.Barrel = project(at)
				p.BarrelR = p.Barrel.dist(project(at.Add(cam.Up.Scale(r))))
			}
		}
		out[i] = p
	}
}

// hiddenByBody reports whether the sight line from the camera at eye to the
// point p passes through the body (center, radius). The occluding sphere is
// shrunk to p's own distance from the center when p is lower than the body
// radius (a unit in a valley), so a point is never hidden by the ground it
// stands on: on the camera-facing side the closest approach is p itself.
// This replaces the old tangent-plane test (surface normal facing the
// camera), which hid orbital units just past the limb although they were
// drawn against space.
func hiddenByBody(eye, p, center mathx.Vec3, radius float64) bool {
	r := math.Min(radius, p.Dist(center)) - 0.5
	if r <= 0 {
		return false
	}
	d := p.Sub(eye)
	l2 := d.Dot(d)
	if l2 == 0 {
		return false
	}
	t := mathx.Clamp(center.Sub(eye).Dot(d)/l2, 0, 1)
	return eye.Add(d.Scale(t)).Dist(center) < r
}

// minPickRadius keeps tiny (far-away) units clickable.
const minPickRadius = 8.0

// pickAt returns the visible unit of player whose projected disc contains at,
// nearest center first; 0 if none.
func pickAt(units []projectedUnit, at screenPt, player protocol.PlayerID) protocol.EntityID {
	var best protocol.EntityID
	bestD := math.Inf(1)
	for _, u := range units {
		if !u.Visible || u.Owner != player {
			continue
		}
		d := u.Screen.dist(at)
		if d <= math.Max(u.Radius, minPickRadius) && d < bestD {
			best, bestD = u.ID, d
		}
		if d := u.Barrel.dist(at); d < u.BarrelR && d < bestD {
			best, bestD = u.ID, d
		}
	}
	return best
}

// boxSelect returns the IDs (sorted) of player's visible mobile units whose
// projected centers lie inside r. Structures are never box-selected (U7); of
// the mobile units it keeps combat or support (preferCombatOrSupport, G10).
func boxSelect(units []projectedUnit, r screenRect, player protocol.PlayerID) []protocol.EntityID {
	ids, _ := boxPick(units, r, player)
	return ids
}

// boxPick is boxSelect plus structsOnly: the box held structures but no
// mobile unit, which callers treat as "leave the selection alone".
func boxPick(units []projectedUnit, r screenRect, player protocol.PlayerID) (ids []protocol.EntityID, structsOnly bool) {
	var mobile, support []protocol.EntityID
	structures := 0
	for _, u := range units {
		if !u.Visible || u.Owner != player || !r.contains(u.Screen) {
			continue
		}
		if u.Structure {
			structures++
			continue
		}
		mobile = append(mobile, u.ID)
		if u.Support {
			support = append(support, u.ID)
		}
	}
	ids = preferCombatOrSupport(mobile, support)
	slices.Sort(ids)
	return ids, len(mobile) == 0 && structures > 0
}

// isSupport reports whether a def is a support unit (G10): a mobile unit that
// can build, the same "has a build list" test selectionRank uses. The
// commander can build, so it is support.
func isSupport(d protocol.DefInfo) bool {
	return d.Kind != protocol.DefStructure && len(d.Builds) > 0
}

// preferCombatOrSupport picks which mobile group a box keeps (G10): combat
// (mobile minus support) when there are at least as many combat as support
// units (a tie goes to combat, the safer pick in a fight), else support.
// support must be a subset of mobile. The commander counts as support, so a
// box over the commander and three tanks keeps only the tanks (the commander
// stays out of the fight), while one over the commander and fabricators keeps
// the commander with them.
func preferCombatOrSupport(mobile, support []protocol.EntityID) []protocol.EntityID {
	if len(support) == 0 {
		return mobile
	}
	combat := make([]protocol.EntityID, 0, len(mobile))
	for _, id := range mobile {
		if !slices.Contains(support, id) {
			combat = append(combat, id)
		}
	}
	if len(combat) >= len(support) {
		return combat
	}
	return support
}

// selection is a sorted, duplicate-free set of entity IDs.
type selection []protocol.EntityID

// set replaces the selection with ids, or merges ids into it when add is true.
func (s selection) set(ids []protocol.EntityID, add bool) selection {
	if !add {
		s = s[:0]
	}
	s = append(s, ids...)
	slices.Sort(s)
	return slices.Compact(s)
}

// prune drops IDs that are no longer in units (sorted by ID, as in a Snapshot)
// or no longer belong to player.
func (s selection) prune(units []protocol.UnitState, player protocol.PlayerID) selection {
	out := s[:0]
	j := 0
	for _, id := range s {
		for j < len(units) && units[j].ID < id {
			j++
		}
		if j < len(units) && units[j].ID == id && units[j].Owner == player {
			out = append(out, id)
		}
	}
	return out
}

func (s selection) has(id protocol.EntityID) bool {
	_, ok := slices.BinarySearch(s, id)
	return ok
}

// leftRelease turns a finished left-button gesture into the new selection.
// A gesture that moved less than dragThreshold is a click: it picks the unit
// under the cursor, and clicking empty ground (or an enemy) clears the
// selection unless shift is held. A drag box-selects (boxSelect, which keeps
// only units or only structures); with shift the box's result is added to
// the existing selection as is, so shift+drag can build a mixed selection on
// purpose, and the filter only judges what is inside the new box.
func leftRelease(sel selection, units []projectedUnit, start, end screenPt, shift bool, player protocol.PlayerID) selection {
	if start.dist(end) < dragThreshold {
		id := pickAt(units, end, player)
		if id == 0 {
			if shift {
				return sel
			}
			return sel[:0]
		}
		return sel.set([]protocol.EntityID{id}, shift)
	}
	return dragResult(sel, units, start, end, shift, player)
}

// dragResult is the selection a drag box from start to end produces. Both the
// release and the live preview (U7) call it, so they always match. It never
// mutates sel. A box holding only structures keeps sel unchanged.
func dragResult(sel selection, units []projectedUnit, start, end screenPt, shift bool, player protocol.PlayerID) selection {
	ids, structsOnly := boxPick(units, rectFrom(start, end), player)
	if structsOnly {
		return sel
	}
	return slices.Clone(sel).set(ids, shift)
}

// Double-click select (G2). The first click of a pair is an ordinary click
// (leftRelease); the second, if it lands within doubleClickInterval and
// doubleClickMaxDist of the first and on a friendly unit, selects every
// friendly unit of that def that is on screen. With shift held the result is
// added to the selection instead of replacing it.

// doubleClickInterval is the longest gap, in seconds, between the two clicks
// of a double-click. A constant for now; a settings menu can make it a field.
const doubleClickInterval = 0.3

// doubleClickMaxDist is how far (pixels) the second click may land from the
// first and still count as a double-click.
const doubleClickMaxDist = 6.0

// clickTracker detects double-clicks from a stream of click times and
// positions. The zero value is ready to use.
type clickTracker struct {
	last    float64 // time of the previous click, seconds
	lastPos screenPt
	armed   bool // the previous click can start a double-click
}

// click records a click at time now (seconds) and position at, and reports
// whether it completes a double-click. A completed double-click disarms the
// tracker, so a triple-click is one double-click plus a fresh first click.
func (c *clickTracker) click(now float64, at screenPt) bool {
	double := c.armed && now-c.last <= doubleClickInterval && now >= c.last &&
		at.dist(c.lastPos) <= doubleClickMaxDist
	c.last, c.lastPos, c.armed = now, at, !double
	return double
}

// sameTypeOnScreen returns the IDs (sorted) of player's units of the given
// def that are on screen: visible (in front of the camera, not hidden behind
// a planet) and projected inside viewport. Structures are handled the same
// way as mobile units.
func sameTypeOnScreen(units []projectedUnit, def protocol.DefID, player protocol.PlayerID, viewport screenRect) []protocol.EntityID {
	var ids []protocol.EntityID
	for _, u := range units {
		if u.Visible && u.Owner == player && u.Def == def && viewport.contains(u.Screen) {
			ids = append(ids, u.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

// doubleClickSelect handles the second click of a double-click at at: it
// selects every on-screen friendly unit of the same def as the unit under the
// cursor (added to sel when shift is held). ok is false when no friendly unit
// is under the cursor; the caller then treats it as an ordinary click.
func doubleClickSelect(sel selection, units []projectedUnit, at screenPt, shift bool, player protocol.PlayerID, viewport screenRect) (selection, bool) {
	id := pickAt(units, at, player)
	if id == 0 {
		return sel, false
	}
	var def protocol.DefID
	for _, u := range units {
		if u.ID == id {
			def = u.Def
			break
		}
	}
	return sel.set(sameTypeOnScreen(units, def, player, viewport), shift), true
}

// moveCommand builds a move (or attack-move) order for the selection to a
// planet-local point on body. ok is false when nothing is selected.
func moveCommand(player protocol.PlayerID, sel selection, body protocol.BodyID, pos mathx.Vec3, attack, appendIt bool) (protocol.Command, bool) {
	if len(sel) == 0 || body == 0 {
		return protocol.Command{}, false
	}
	kind := protocol.CmdMove
	if attack {
		kind = protocol.CmdAttackMove
	}
	return protocol.Command{
		Player: player, Kind: kind, Units: slices.Clone(sel),
		Body: body, Pos: pos, Append: appendIt,
	}, true
}

// stopCommand builds a stop order for the selection. ok is false when nothing
// is selected.
func stopCommand(player protocol.PlayerID, sel selection) (protocol.Command, bool) {
	if len(sel) == 0 {
		return protocol.Command{}, false
	}
	return protocol.Command{Player: player, Kind: protocol.CmdStop, Units: slices.Clone(sel)}, true
}
