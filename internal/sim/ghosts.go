package sim

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Last-seen snapshots ("ghosts") of enemy structures (G8). Each team
// remembers every enemy structure it has seen, as it was at the last
// visibility update (visibility.go) that saw it. The memory is refreshed
// only by seeing the structure, and an entry is dropped only when the team
// sees the cell it was in and the structure is not there any more
// (destroyed, deleted, whatever happened in the fog). So:
//
//   - A structure that leaves vision keeps its last-seen state (def,
//     position, facing, build progress) in the memory. SnapshotFor sends
//     the entries the team does not see now as Snapshot.Ghosts.
//   - Destroying it while unseen changes nothing until the spot is seen, but
//     for whoever destroyed it: the kill counts for them, so they know (forgetGhost).
//   - Structures built in the fog are unknown until seen. Units never leave
//     ghosts.
//
// The memory is updated with the grids, every vision.Interval ticks. An
// entry seen at the latest update (LastSeen == visTick) is the real,
// visible structure, not a ghost. Health is not stored on purpose.
//
// Memory is per team and sim state (the AI reads it through SnapshotFor),
// so Hash covers it.

// ghost is one remembered enemy structure. cell is the cell it stood in:
// seeing that cell again checks whether it is still there.
type ghost struct {
	st   protocol.GhostState
	cell int32
}

// updateGhosts refreshes every team's memory from the grids just computed.
// Units and memories are sorted by ID, so the result is deterministic.
func (w *World) updateGhosts() {
	for len(w.ghosts) < len(w.Players) {
		w.ghosts = append(w.ghosts, nil)
	}
	for ti := range w.Players {
		team := protocol.PlayerID(ti + 1)
		mem := w.ghosts[ti]
		for _, u := range w.Units {
			if u.Owner == 0 || w.allied(u.Owner, team) || u.Body == 0 || u.Def.Kind != protocol.DefStructure || !w.unitVisibleTo(team, u) {
				continue
			}
			g := ghost{cell: u.Cell, st: protocol.GhostState{
				ID: u.ID, Def: u.Def.ID, Owner: u.Owner, Body: u.Body,
				Pos: u.Pos, Forward: u.Facing(), Built: u.Built, LastSeen: w.visTick,
			}}
			i, found := slices.BinarySearchFunc(mem, u.ID, func(g ghost, id protocol.EntityID) int { return cmp.Compare(g.st.ID, id) })
			if found {
				mem[i] = g
			} else {
				mem = slices.Insert(mem, i, g)
			}
		}
		// Not refreshed although its cell is in view: it is gone. Or it was a
		// titan's frame, and the titan is in view somewhere else.
		mem = slices.DeleteFunc(mem, func(g ghost) bool {
			if g.st.LastSeen == w.visTick {
				return false
			}
			if w.CellVisible(team, g.st.Body, g.cell) {
				return true
			}
			u := w.Unit(g.st.ID)
			return u != nil && u.Def.ID != g.st.Def && w.unitVisibleTo(team, u)
		})
		w.ghosts[ti] = mem
	}
}

// forgetGhost takes dead structure u out of the memory of the team that
// destroyed it, say with a missile from the other side of the planet. Everybody
// else goes on remembering it.
func (w *World) forgetGhost(u *Unit) {
	by := u.combat.killedBy
	if by == 0 || u.Def.Kind != protocol.DefStructure {
		return
	}
	for ti, mem := range w.ghosts {
		if !w.allied(by, protocol.PlayerID(ti+1)) {
			continue
		}
		if i, found := slices.BinarySearchFunc(mem, u.ID, func(g ghost, id protocol.EntityID) int { return cmp.Compare(g.st.ID, id) }); found {
			w.ghosts[ti] = slices.Delete(mem, i, i+1)
		}
	}
}

// ghostStates returns viewer's ghosts: remembered enemy structures it does
// not see now, sorted by ID. nil for viewer 0 (it sees everything).
func (w *World) ghostStates(viewer protocol.PlayerID) []protocol.GhostState {
	if viewer == 0 || int(viewer) > len(w.ghosts) {
		return nil
	}
	var out []protocol.GhostState
	for _, g := range w.ghosts[viewer-1] {
		if g.st.LastSeen != w.visTick {
			out = append(out, g.st)
		}
	}
	return out
}

// remembers reports whether viewer's team has seen structure id and doesn't
// know it to be gone.
func (w *World) remembers(viewer protocol.PlayerID, id protocol.EntityID) bool {
	if viewer == 0 || int(viewer) > len(w.ghosts) {
		return false
	}
	_, found := slices.BinarySearchFunc(w.ghosts[viewer-1], id, func(g ghost, id protocol.EntityID) int { return cmp.Compare(g.st.ID, id) })
	return found
}

// hashGhosts feeds every team's memory into Hash.
func (w *World) hashGhosts(u64 func(uint64), f64 func(float64), vec func(mathx.Vec3)) {
	for _, mem := range w.ghosts {
		u64(uint64(len(mem)))
		for _, g := range mem {
			s := g.st
			u64(uint64(s.ID))
			u64(uint64(len(s.Def)))
			for _, c := range []byte(s.Def) {
				u64(uint64(c))
			}
			u64(uint64(s.Owner)<<32 | uint64(s.Body))
			vec(s.Pos)
			vec(s.Forward)
			f64(s.Built)
			u64(s.LastSeen)
			u64(uint64(int64(g.cell)))
		}
	}
}
