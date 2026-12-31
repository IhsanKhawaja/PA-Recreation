package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// Fog of war shading (G7). The sim filters the snapshot (enemies outside the
// local team's vision never arrive); the client only needs to know which
// terrain cells to darken. It derives that mask itself, with no extra
// protocol: the viewer's own units are all in the snapshot, their vision
// radii are in the catalog (DefInfo.VisionRadius), and vision.Stamper is the
// sim's own rule. Rebuilt once per vision.Interval ticks, which gives exactly
// the sim's grid (sim TestFogClientMaskMatchesSim).

// fogMask is the local team's visibility on one body.
type fogMask struct {
	st      *vision.Stamper
	loc     *geo.Locator
	visible []bool // per cell
	eyes    []vision.Eye
}

// unfogged reports whether the whole map is lit: an unfiltered snapshot, or
// the landing phase (G12), when nobody is there to see anything yet.
func unfogged(s protocol.Snapshot) bool { return s.Viewer == 0 || s.Landing.On }

func newFogMask(td protocol.TerrainData, loc *geo.Locator) *fogMask {
	return &fogMask{st: vision.NewStamper(td.Cells, td.Neighbors, td.Radius), loc: loc, visible: make([]bool, len(td.Cells))}
}

// rebuild recomputes the mask from snapshot s for player me on body body:
// with nothing to hide (unfogged: fog off, spectating, landing) every cell
// is visible. It reports whether the mask changed. visionOf returns a def's
// vision radius; skip(u) leaves units out (client-only fake units).
func (m *fogMask) rebuild(s protocol.Snapshot, me protocol.PlayerID, body protocol.BodyID, visionOf func(protocol.DefID) float64, skip func(*protocol.UnitState) bool) bool {
	next := make([]bool, len(m.visible))
	if unfogged(s) {
		for i := range next {
			next[i] = true
		}
	} else {
		m.eyes = m.eyes[:0]
		cell := int32(-1) // the last one's: the next is often close to it
		for i := range s.Units {
			u := &s.Units[i]
			if !allied(u.Owner, me) || u.Body != body || skip != nil && skip(u) {
				continue
			}
			dir := u.Pos.Norm()
			cell = m.loc.NearestFrom(dir, cell)
			m.eyes = append(m.eyes, vision.Eye{Cell: cell, Dir: dir, R: visionOf(u.Def)})
		}
		for _, c := range m.st.Union(m.eyes) {
			next[c] = true
		}
	}
	changed := false
	for i := range next {
		if next[i] != m.visible[i] {
			changed = true
			break
		}
	}
	m.visible = next
	return changed
}

// clear reports whether the cell at planet-local pos and all its neighbors
// are visible: something that vanished there really died (or hit), rather
// than slipping out of sight into a fogged neighbor between two updates.
func (m *fogMask) clear(pos mathx.Vec3, neighbors [][]int32) bool {
	if pos == (mathx.Vec3{}) {
		return false
	}
	c := m.loc.Nearest(pos)
	if !m.visible[c] {
		return false
	}
	for _, n := range neighbors[c] {
		if !m.visible[n] {
			return false
		}
	}
	return true
}

// Fogged cells keep fogLight of their brightness and lose fogDesat of their
// saturation: clearly darker, still readable (terrain is always known).
const (
	fogLight = 0.61 // L1: was 0.45; the fog loss is ~35% smaller counting the 1.05 exposure
	fogDesat = 0.5
)

// shadeFog writes base (RGBA per cell) into dst, darkening and desaturating
// the cells that are not visible.
func shadeFog(base []uint8, visible []bool, dst []uint8) {
	for i, v := range visible {
		r, g, b := float64(base[4*i]), float64(base[4*i+1]), float64(base[4*i+2])
		if !v {
			r, g, b = fogRGB(r, g, b)
		}
		dst[4*i], dst[4*i+1], dst[4*i+2], dst[4*i+3] = byteOf(r), byteOf(g), byteOf(b), base[4*i+3]
	}
}

// fogRGB darkens and desaturates one color for a cell that is not visible.
func fogRGB(r, g, b float64) (float64, float64, float64) {
	l := 0.3*r + 0.59*g + 0.11*b
	return (r + (l-r)*fogDesat) * fogLight, (g + (l-g)*fogDesat) * fogLight, (b + (l-b)*fogDesat) * fogLight
}

// updateFog rebuilds every body's fog mask when a new visibility update is
// due (a new vision.Interval bucket of ticks, or forced), and reshades the
// terrain of the bodies whose mask changed.
func (a *App) updateFog(force bool) {
	bucket := a.curr.Tick / vision.Interval
	if !force && a.fogDone && bucket == a.fogBucket && unfogged(a.curr) == a.fogOff {
		return
	}
	a.fogDone, a.fogBucket, a.fogOff = true, bucket, unfogged(a.curr)
	visionOf := func(d protocol.DefID) float64 { return a.catalog[d].VisionRadius }
	skip := func(u *protocol.UnitState) bool { return u.ID >= fakeIDBase }
	for _, pm := range a.planets {
		if pm.fog == nil {
			pm.fog = newFogMask(pm.terrain, pm.loc)
		}
		if pm.fog.rebuild(a.curr, localPlayer, pm.body, visionOf, skip) || force {
			if a.lookOn() {
				a.look.applyFog(pm.body, pm.fog.visible)
			} else {
				pm.applyFog()
			}
		}
	}
}

// fogHidden reports whether something of owner's that vanished at
// planet-local pos on body may just have left the local team's sight, so it
// gets no death or impact flash.
func (a *App) fogHidden(body protocol.BodyID, pos mathx.Vec3, owner protocol.PlayerID) bool {
	if allied(owner, localPlayer) || a.curr.Viewer == 0 {
		return false
	}
	for _, pm := range a.planets {
		if pm.body == body && pm.fog != nil {
			return !pm.fog.clear(pos, pm.terrain.Neighbors)
		}
	}
	return true // in transit or on a body without terrain: never in sight
}
