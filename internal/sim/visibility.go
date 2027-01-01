package sim

import (
	"encoding/binary"
	"io"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// Fog of war (G7). Each player (team) has a visibility grid per body with
// terrain, over that body's terrain cells. Every unit and structure (finished
// or not) reveals the cells within its def's Vision() of the ground point
// under it (vision.Stamper.Cap). The grids are recomputed every
// vision.Interval ticks, not per tick or per frame: at tick 0 (New) and right
// after each Step that leaves Tick a multiple of Interval.
//
// A grid stores, per cell, 1 + the tick of the last update in which the cell
// was in vision (0 = never seen). "Visible now" is seen[c] == visTick+1;
// "last seen" (G8 ghosts) is seen[c]-1, so ghosts need no new state.
//
// Snapshots for a viewer (SnapshotFor) and therefore the AI read the grids,
// so they are sim state: Hash covers them.
//
// Units in interplanetary transit (Body 0) see nothing and are seen by
// everybody, as in Planetary Annihilation: Titans: there is no fog in open
// space. What one of them carries stays hidden.

// bodyVision is the visibility of every team on one body.
type bodyVision struct {
	body protocol.BodyID
	land *planet.Planet
	st   []*vision.Stamper // per player, made when first needed: the teams' grids are worked out side by side
	seen [][]uint64        // per player (index ID-1), per cell: 1 + tick last in vision, 0 = never; the same one for all of a team
	eyes [][]vision.Eye    // per player: updateVision's scratch
}

// look is one team's sight on one body to work out: w.vis[vis], for the team
// whose first player has the index team.
type look struct{ vis, team int }

// initVision builds the (empty) grids. Called once from New, after the bodies exist.
func (w *World) initVision() {
	for _, b := range w.Bodies {
		if b.Terrain == nil {
			continue
		}
		t := b.Terrain
		bv := bodyVision{body: b.ID, land: t}
		for i := range w.Players {
			bv.st = append(bv.st, nil)
			if lead := int(w.lead(protocol.PlayerID(i+1))) - 1; lead < i { // a team has one grid between them
				bv.seen = append(bv.seen, bv.seen[lead])
			} else {
				bv.seen = append(bv.seen, make([]uint64, len(t.Cells)))
			}
			bv.eyes = append(bv.eyes, nil)
		}
		w.vis = append(w.vis, bv)
	}
	w.updateVision()
}

// maybeUpdateVision runs updateVision when this tick is an update tick.
func (w *World) maybeUpdateVision() {
	if w.tick%vision.Interval == 0 {
		w.updateVision()
	}
}

// updateVision recomputes every team's visible cells from the current unit
// positions, visiting units in ID order. Cells are only ever set (to this
// update's mark), so the result does not depend on that order. The grid is
// exactly every unit's own cap (vision.Stamper.Cap) put together; Union finds
// it for a whole team at once, since an army's caps overlap almost entirely.
// Cost: see BenchmarkVisionUpdate.
func (w *World) updateVision() {
	w.visTick = w.tick
	mark := w.tick + 1
	for _, u := range w.Units {
		if u.Body == 0 || u.Owner == 0 || int(u.Owner) > len(w.Players) || u.launching() {
			continue
		}
		bv := w.bodyVis(u.Body)
		if bv == nil {
			continue
		}
		lead := int(w.lead(u.Owner)) - 1 // who looks for the whole team
		bv.eyes[lead] = append(bv.eyes[lead], vision.Eye{Cell: u.Cell, Dir: u.Pos.Norm(), R: u.Def.Vision()})
	}
	w.looks = w.looks[:0]
	for i := range w.vis {
		for team, eyes := range w.vis[i].eyes {
			if len(eyes) > 0 {
				w.looks = append(w.looks, look{i, team})
			}
		}
	}
	parallel(len(w.looks), func(k int) { // a look only writes the grids of its own team
		bv, team := &w.vis[w.looks[k].vis], w.looks[k].team
		if bv.st[team] == nil {
			bv.st[team] = vision.NewStamper(bv.land.Cells, bv.land.Neighbors, bv.land.Radius)
		}
		cells := bv.st[team].Union(bv.eyes[team])
		for p := range bv.seen {
			seen := bv.seen[p]
			if !w.allied(protocol.PlayerID(team+1), protocol.PlayerID(p+1)) || p != team && &seen[0] == &bv.seen[team][0] {
				continue
			}
			for _, c := range cells {
				seen[c] = mark
			}
		}
		bv.eyes[team] = bv.eyes[team][:0]
	})
	w.updateGhosts()     // ghosts.go (G8): needs the fresh grids
	w.updateWreckSight() // wreck.go (R6): the same
}

// bodyVis returns the grids of body id, or nil if it has none.
func (w *World) bodyVis(id protocol.BodyID) *bodyVision {
	for i := range w.vis {
		if w.vis[i].body == id {
			return &w.vis[i]
		}
	}
	return nil
}

// CellVisible reports whether player p's team currently sees cell c of body
// id (as of the last visibility update).
func (w *World) CellVisible(p protocol.PlayerID, id protocol.BodyID, c int32) bool {
	bv := w.bodyVis(id)
	if bv == nil || p == 0 || int(p) > len(bv.seen) || c < 0 || int(c) >= len(bv.seen[p-1]) {
		return false
	}
	return bv.seen[p-1][c] == w.visTick+1
}

// VisibleCells returns how many cells of body id player p currently sees,
// and how many it has. For stats and tests.
func (w *World) VisibleCells(p protocol.PlayerID, id protocol.BodyID) (visible, total int) {
	bv := w.bodyVis(id)
	if bv == nil || p == 0 || int(p) > len(bv.seen) {
		return 0, 0
	}
	for _, s := range bv.seen[p-1] {
		if s == w.visTick+1 {
			visible++
		}
	}
	return visible, len(bv.seen[p-1])
}

// unitVisibleTo reports whether viewer sees u: its own units and its team's always, any
// other unit when it stands in a cell the viewer's team currently sees.
// Viewer 0 (spectator) sees everything.
func (w *World) unitVisibleTo(viewer protocol.PlayerID, u *Unit) bool {
	if viewer == 0 || w.allied(u.Owner, viewer) {
		return true
	}
	if u.Body == 0 {
		return u.transit.to != 0 // between two bodies, but not aboard a transport
	}
	if u.Def.Breaks > 0 || u.Def.Announced {
		return true // everybody knows of a Worldbreaker, as in Titans, and of what sends up satellites
	}
	return w.CellVisible(viewer, u.Body, u.Cell) && (!u.Def.Hidden && !u.Def.Sub || w.findsMine(viewer, u))
}

// hashVision feeds the grids into Hash, one write per grid.
func (w *World) hashVision(h io.Writer) {
	var buf []byte
	buf = binary.LittleEndian.AppendUint64(buf, w.visTick)
	for _, bv := range w.vis {
		buf = binary.LittleEndian.AppendUint64(buf, uint64(bv.body))
		for _, seen := range bv.seen {
			for _, s := range seen {
				buf = binary.LittleEndian.AppendUint64(buf, s)
			}
			h.Write(buf)
			buf = buf[:0]
		}
	}
	h.Write(buf)
}
