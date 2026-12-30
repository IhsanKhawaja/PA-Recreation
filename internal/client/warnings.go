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

	fleetLeast = 2 // warships that are news: from the water they outrange nearly everything ashore
)

// herd is enemies close together.
type herd struct {
	body protocol.BodyID
	at   mathx.Vec3 // the first one
	sum  mathx.Vec3
	n    int
}

// gather puts a unit at pos into the crowd in out that it is close to, or into a new one.
func gather(out []herd, body protocol.BodyID, pos mathx.Vec3) []herd {
	for i := range out {
		if h := &out[i]; h.body == body && h.at.Sub(pos).LenSq() < armyCrowd*armyCrowd {
			h.sum, h.n = h.sum.Add(pos), h.n+1
			return out
		}
	}
	return append(out, herd{body, pos, pos, 1})
}

// fighter reports whether u is a unit that fights, and not from orbit.
func fighter(u *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	if u.Body == 0 || u.Layer == protocol.LayerOrbital {
		return false
	}
	d := catalog[u.Def]
	return d.Kind == protocol.DefUnit && d.WeaponRange > 0 && len(d.Builds) == 0 && d.Lifetime == 0
}

// herds gathers the armed enemies that units shows, and the radar's contacts, into
// crowds, or only the warships.
func herds(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, ships bool) []herd {
	var out []herd
	for i := range s.Units {
		u := &s.Units[i]
		if hostile(u.Owner, me) && (!ships || u.Layer == protocol.LayerNaval) && fighter(u, catalog) {
			out = gather(out, u.Body, u.Pos)
		}
	}
	for _, b := range s.Blips {
		if ships { // the radar doesn't tell what it has found
			break
		}
		if r, ok := findBody(*s, b.Body); ok && b.Pos.Len() < 1.2*r.Radius { // what is in orbit is no army
			out = gather(out, b.Body, b.Pos)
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

// nearBase is the biggest of crowds with at least least heads that is near something
// of me's.
func nearBase(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, crowds []herd, least int) (worst herd) {
	for _, h := range crowds {
		if h.n < least || h.n <= worst.n {
			continue
		}
		b, ok := findBody(*s, h.body)
		if !ok {
			continue
		}
		dir, far := h.sum.Norm(), math.Cos(math.Min(armyNear/b.Radius, math.Pi))
		for i := range s.Units {
			if u := &s.Units[i]; u.Owner == me && u.Body == h.body && (catalog[u.Def].Kind == protocol.DefStructure || u.Def == commanderDef) && u.Pos.Norm().Dot(dir) > far {
				worst = h
				break
			}
		}
	}
	return worst
}

// spotted is a crowd that was announced: how big it was, and when.
type spotted struct {
	n  int
	at uint64
}

// news reports whether h is worth another word at tick now, and remembers it if so.
func (p *spotted) news(h herd, now uint64) bool {
	if h.n == 0 || float64(h.n) < armyMore*float64(p.n) && now < p.at+armyQuiet {
		return false
	}
	*p = spotted{h.n, now}
	return true
}

// skyGuard is the name of the cheapest building that shoots at satellites, "" when me
// has something on body that does.
func skyGuard(s *protocol.Snapshot, me protocol.PlayerID, body protocol.BodyID, catalog map[protocol.DefID]protocol.DefInfo) string {
	hits := func(d protocol.DefInfo) bool {
		return d.WeaponRange > 0 && d.TargetLayers.Has(protocol.LayerOrbital) || d.SecondRange > 0 && d.SecondLayers.Has(protocol.LayerOrbital)
	}
	for i := range s.Units {
		if u := &s.Units[i]; u.Owner == me && u.Body == body && u.Built >= 1 && hits(catalog[u.Def]) {
			return ""
		}
	}
	var best protocol.DefInfo
	for _, d := range catalog {
		if d.Kind == protocol.DefStructure && d.Layer != protocol.LayerOrbital && hits(d) && (best.ID == "" || d.Cost.Metal < best.Cost.Metal || d.Cost.Metal == best.Cost.Metal && d.ID < best.ID) {
			best = d
		}
	}
	return best.Name
}

// warn looks for all of them every warnEvery ticks, and raises what is new through raise.
func (t *alertTracker) warn(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	if s.Tick < t.warned+warnEvery {
		return
	}
	t.warned = s.Tick
	if u := overhead(s, me, catalog); u != nil {
		what := "Enemy satellite overhead"
		if g := skyGuard(s, me, u.Body, catalog); g != "" {
			what = "Overhead, a " + g + " hits it"
		}
		raise(alertOrbit, what+": "+catalog[u.Def].Name, *u)
	}
	at := func(h herd) protocol.UnitState {
		return protocol.UnitState{Body: h.body, Pos: h.sum.Scale(1 / float64(h.n))}
	}
	if h := nearBase(s, me, catalog, herds(s, me, catalog, false), armyLeast); t.army.news(h, s.Tick) {
		raise(alertArmy, fmt.Sprintf("Enemy army near your base: about %d units", h.n/5*5), at(h))
	}
	if h := nearBase(s, me, catalog, herds(s, me, catalog, true), fleetLeast); t.fleet.news(h, s.Tick) {
		raise(alertFleet, fmt.Sprintf("Enemy ships near your base: %d warships", h.n), at(h))
	}
	if alliesOf(s, me) {
		if h, ally, on := push(s, me, catalog); h.n > 0 {
			raise(alertPush, "Attacks "+playerName(on)+": "+allyName(s, ally, me), at(h))
		}
	}
}
