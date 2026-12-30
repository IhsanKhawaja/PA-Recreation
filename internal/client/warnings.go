package client

import (
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Warnings of what is on its way, before it does any harm: an armed satellite
// coming over something of the player's, and an army near the base. Like the other
// alerts they are only about what the player's side sees, or has on its radar.

const (
	warnEvery = 10 // ticks between two looks

	orbitMargin = 90.0 // how far beyond its own range a satellite is announced, world units
	orbitQuiet  = 600  // ticks for which another satellite over there is no news

	armyLeast = 15    // enemies that make an army
	armyCrowd = 130.0 // how far apart they may be to be one
	armyNear  = 320.0 // how near a building or the commander, along the ground
	armyMore  = 1.6   // how many times as many as the last time are news at once
	armyQuiet = 1200  // ticks after which the same army is news again
)

// herd is enemies close together.
type herd struct {
	body protocol.BodyID
	at   mathx.Vec3 // the first one
	sum  mathx.Vec3
	n    int
}

// herds gathers the armed enemies that units shows, and the radar's contacts, into
// crowds.
func herds(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) []herd {
	var out []herd
	add := func(body protocol.BodyID, pos mathx.Vec3) {
		for i := range out {
			if h := &out[i]; h.body == body && h.at.Sub(pos).LenSq() < armyCrowd*armyCrowd {
				h.sum, h.n = h.sum.Add(pos), h.n+1
				return
			}
		}
		out = append(out, herd{body, pos, pos, 1})
	}
	for i := range s.Units {
		u := &s.Units[i]
		if !hostile(u.Owner, me) || u.Body == 0 || u.Layer == protocol.LayerOrbital {
			continue
		}
		if d := catalog[u.Def]; d.Kind == protocol.DefUnit && d.WeaponRange > 0 && len(d.Builds) == 0 && d.Lifetime == 0 {
			add(u.Body, u.Pos)
		}
	}
	for _, b := range s.Blips {
		if r, ok := findBody(*s, b.Body); ok && b.Pos.Len() < 1.2*r.Radius { // what is in orbit is no army
			add(b.Body, b.Pos)
		}
	}
	return out
}

// overhead is an armed enemy satellite in s that has something of me's below it,
// or nearly.
func overhead(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) (sat *protocol.UnitState) {
	for i := range s.Units {
		u := &s.Units[i]
		d := catalog[u.Def]
		if u.Layer != protocol.LayerOrbital || u.Body == 0 || !hostile(u.Owner, me) || d.Kind != protocol.DefUnit {
			continue
		}
		reach := 0.0
		if d.TargetLayers.Has(protocol.LayerLand) {
			reach = d.WeaponRange
		}
		if d.SecondLayers.Has(protocol.LayerLand) {
			reach = math.Max(reach, d.SecondRange)
		}
		b, ok := findBody(*s, u.Body)
		if reach <= 0 || !ok {
			continue
		}
		dir, least := u.Pos.Norm(), math.Cos(math.Min((reach+orbitMargin)/b.Radius, math.Pi))
		for j := range s.Units {
			if v := &s.Units[j]; v.Owner == me && v.Body == u.Body && v.Layer != protocol.LayerOrbital && v.Pos.Norm().Dot(dir) > least {
				return u
			}
		}
	}
	return nil
}

// warn looks for both every warnEvery ticks, and raises what is new through raise.
func (t *alertTracker) warn(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	if s.Tick < t.warned+warnEvery {
		return
	}
	t.warned = s.Tick
	if u := overhead(s, me, catalog); u != nil {
		raise(alertOrbit, "Enemy satellite overhead: "+catalog[u.Def].Name, *u)
	}
	var worst herd
	for _, h := range herds(s, me, catalog) {
		if h.n < armyLeast || h.n <= worst.n {
			continue
		}
		b, ok := findBody(*s, h.body)
		if !ok {
			continue
		}
		dir, least := h.sum.Norm(), math.Cos(math.Min(armyNear/b.Radius, math.Pi))
		for i := range s.Units {
			if u := &s.Units[i]; u.Owner == me && u.Body == h.body && (catalog[u.Def].Kind == protocol.DefStructure || u.Def == commanderDef) && u.Pos.Norm().Dot(dir) > least {
				worst = h
				break
			}
		}
	}
	if worst.n == 0 || float64(worst.n) < armyMore*float64(t.army) && s.Tick < t.armyAt+armyQuiet {
		return
	}
	t.army, t.armyAt = worst.n, s.Tick
	raise(alertArmy, fmt.Sprintf("Enemy army near your base: about %d units", worst.n/5*5), protocol.UnitState{Body: worst.body, Pos: worst.sum.Scale(1 / float64(worst.n))})
}
