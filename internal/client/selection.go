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

// localPlayer is the player this client controls. Fixed until there is a lobby.
const localPlayer protocol.PlayerID = 1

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
	ID      protocol.EntityID
	Owner   protocol.PlayerID
	Screen  screenPt
	Radius  float64 // projected radius in pixels
	Visible bool    // on the camera-facing side of its planet and in front of the camera
}

// projectUnits projects every unit view to screen space. bodyCenter returns a
// body's world-space center (to find the surface normal for back-face culling).
func projectUnits(units []unitView, cam camView, project projectFunc, bodyCenter func(protocol.BodyID) mathx.Vec3, out []projectedUnit) []projectedUnit {
	for i := range units {
		v := &units[i]
		normal := v.center.Sub(bodyCenter(v.state.Body)).Norm()
		toCam := cam.Pos.Sub(v.center)
		visible := normal.Dot(toCam) > 0 && toCam.Dot(cam.Forward) < 0
		p := projectedUnit{ID: v.state.ID, Owner: v.state.Owner, Visible: visible}
		if visible {
			p.Screen = project(v.center)
			edge := project(v.center.Add(cam.Up.Scale(v.radius)))
			p.Radius = p.Screen.dist(edge)
		}
		out = append(out, p)
	}
	return out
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
	}
	return best
}

// boxSelect returns the IDs (sorted) of player's visible units whose projected
// centers lie inside r.
func boxSelect(units []projectedUnit, r screenRect, player protocol.PlayerID) []protocol.EntityID {
	var ids []protocol.EntityID
	for _, u := range units {
		if u.Visible && u.Owner == player && r.contains(u.Screen) {
			ids = append(ids, u.ID)
		}
	}
	slices.Sort(ids)
	return ids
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
// selection unless shift is held.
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
	return sel.set(boxSelect(units, rectFrom(start, end), player), shift)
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

// ringPoints returns n points on a circle of radius r around center, in the
// plane perpendicular to up (the surface tangent plane). up must be non-zero.
func ringPoints(center, up mathx.Vec3, r float64, n int) []mathx.Vec3 {
	up = up.Norm()
	e1 := up.AnyPerp().Norm()
	e2 := up.Cross(e1)
	pts := make([]mathx.Vec3, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = center.Add(e1.Scale(r * math.Cos(a))).Add(e2.Scale(r * math.Sin(a)))
	}
	return pts
}
