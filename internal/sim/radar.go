package sim

import (
	"cmp"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Radar (R5). A finished def with a RadarRadius finds every enemy on its body
// within that distance, measured over the ground like vision (visibility.go),
// up to the air layer: orbit needs a radar in orbit (Def.RadarOrbit), as in
// Planetary Annihilation. An enemy that radar finds and nobody sees is a blip in the
// Snapshot: a position, and nothing about what it is.
//
// Radars run on EnergyUse, which joins the builds in the economy's energy
// demand. When storage is empty and income covers less than RadarSupply of the
// demand, all of the player's radars are off, and they come back on by
// themselves.

// RadarSupply is the share of its energy a radar needs to work (PA's
// energy_efficiency_requirement).
const RadarSupply = 0.9

// radarEye is one working radar: the ground direction under it, and the least
// dot product with it of a direction within its radius.
type radarEye struct {
	body   protocol.BodyID
	dir    mathx.Vec3
	minDot float64
	orbit  bool // it finds what is in orbit too (Def.RadarOrbit)
}

// radarEyes appends viewer's working radars to dst.
func (w *World) radarEyes(viewer protocol.PlayerID, dst []radarEye) []radarEye {
	p := w.player(viewer)
	if p == nil || p.effSet && p.Eff.EnergyEff < RadarSupply {
		return dst
	}
	for _, u := range w.Units {
		if u.Owner != viewer || u.Def.RadarRadius <= 0 || u.Built < 1 || u.Body == 0 || !p.powers(u.Def) {
			continue
		}
		if b := w.Body(u.Body); b != nil && b.Radius > 0 {
			k := u.Def.RadarRadius / b.Radius
			dst = append(dst, radarEye{u.Body, u.Pos.Norm(), 1 - float64(k*k)/2, u.Def.RadarOrbit})
		}
	}
	return dst
}

// finds reports whether one of eyes finds t.
func finds(eyes []radarEye, t *Unit) bool {
	dir, orbit := t.Pos.Norm(), t.Layer == protocol.LayerOrbital
	return slices.ContainsFunc(eyes, func(e radarEye) bool {
		return e.body == t.Body && (e.orbit || !orbit) && e.dir.Dot(dir) >= e.minDot
	})
}

// radarView is a player's working radars as of a tick (plus one, so that 0 is
// never).
type radarView struct {
	tick uint64
	list []radarEye
}

// outranges reports whether u's weapon reaches farther than u sees. Such a
// weapon aims by itself only at what u's team sees or its radar finds.
func outranges(u *Unit) bool { return u.Def.Weapon.Range > u.Def.Vision() }

// spotted reports whether u's team sees t, or finds it with radar.
func (w *World) spotted(u, t *Unit) bool {
	if w.unitVisibleTo(u.Owner, t) {
		return true
	}
	if int(u.Owner) >= len(w.eyes) {
		return false
	}
	e := &w.eyes[u.Owner]
	if e.tick != w.tick+1 { // 0 = never
		e.tick, e.list = w.tick+1, w.radarEyes(u.Owner, e.list[:0])
	}
	return finds(e.list, t)
}

// blips is what viewer's radars find beyond its vision, sorted by position:
// in ID order the first would be the enemy commander.
// ghosts are the structures it remembers: the client draws those already.
func (w *World) blips(viewer protocol.PlayerID, ghosts []protocol.GhostState) []protocol.BlipState {
	eyes := w.radarEyes(viewer, nil)
	if len(eyes) == 0 {
		return nil
	}
	var out []protocol.BlipState
	for _, u := range w.Units {
		if u.Owner == viewer || u.Owner == 0 || w.unitVisibleTo(viewer, u) {
			continue
		}
		if !finds(eyes, u) {
			continue
		}
		if u.Def.Kind == protocol.DefStructure {
			if _, known := slices.BinarySearchFunc(ghosts, u.ID, func(g protocol.GhostState, id protocol.EntityID) int { return cmp.Compare(g.ID, id) }); known {
				continue
			}
		}
		out = append(out, protocol.BlipState{Body: u.Body, Pos: u.Pos})
	}
	slices.SortFunc(out, func(a, b protocol.BlipState) int {
		return cmp.Or(cmp.Compare(a.Body, b.Body), cmp.Compare(a.Pos.X, b.Pos.X), cmp.Compare(a.Pos.Y, b.Pos.Y), cmp.Compare(a.Pos.Z, b.Pos.Z))
	})
	return out
}
