package client

import (
	"fmt"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/flight"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Trips: what flies between two planets, as Planetary Annihilation: Titans shows it.
// Everybody sees every ship out there, the enemy's too: its icon, on a line that leads to the
// planet it is bound for. Where over that planet it comes out only its owner sees. Pure logic;
// tripsdraw.go draws it, and minimapdraw.go on the map.

// trip is ships of one player on their way to the same planet, close together.
type trip struct {
	owner protocol.PlayerID
	to    protocol.BodyID
	ships []int // in the snapshot's Units
	eta   int   // ticks until the last of them is there
	mid   mathx.Vec3
}

const (
	tripReach = 420.0 // ships within this of another belong together
	tripMerge = 900.0 // and so do two crowds with their middles so close
	tripProbe = 12    // ... of one of about this many of a trip's
	tripLines = 9     // a trip's ships that get a line of their own
)

// travels reports whether u is between two planets, and not aboard a transport there.
func travels(u *protocol.UnitState) bool { return u.Body == 0 && u.Aboard == 0 && u.Bound != 0 }

// tripsOf gathers the ships that fly between planets.
func tripsOf(units []protocol.UnitState) (out []trip) {
	joins := func(t *trip, u *protocol.UnitState) bool {
		step := max(1, len(t.ships)/tripProbe)
		for i := len(t.ships) - 1; i >= 0; i -= step {
			if units[t.ships[i]].Pos.Dist(u.Pos) < tripReach {
				return true
			}
		}
		return false
	}
	for i := range units {
		u := &units[i]
		if !travels(u) {
			continue
		}
		k := slices.IndexFunc(out, func(t trip) bool { return t.owner == u.Owner && t.to == u.Bound && joins(&t, u) })
		if k < 0 {
			out = append(out, trip{owner: u.Owner, to: u.Bound})
			k = len(out) - 1
		}
		t := &out[k]
		t.ships = append(t.ships, i)
		t.eta = max(t.eta, u.Eta)
		t.mid = t.mid.Add(u.Pos)
	}
	middle := func(t *trip) mathx.Vec3 { return t.mid.Scale(1 / float64(len(t.ships))) }
	for i := 0; i < len(out); i++ { // a fleet that left from all around its planet is one, too
		for j := len(out) - 1; j > i; j-- {
			a, b := &out[i], &out[j]
			if a.owner != b.owner || a.to != b.to || middle(a).Dist(middle(b)) > tripMerge {
				continue
			}
			a.ships, a.eta, a.mid = append(a.ships, b.ships...), max(a.eta, b.eta), a.mid.Add(b.mid)
			out = slices.Delete(out, j, j+1)
		}
	}
	for i := range out {
		out[i].mid = middle(&out[i])
	}
	return out
}

// lined is which of n ships get one of most lines: all of a few, and some all over a crowd.
func lined(k, n, most int) bool { return n <= most || k%((n+most-1)/most) == 0 }

// tripText is what stands beside a trip: "5 ships to moon 2, 14 s".
func tripText(t *trip, s *protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo, rate int) string {
	return fmt.Sprintf("%s to %s, %d s", shipsText(t, s, catalog), bodyLabel(t.to, *s), (t.eta+rate-1)/max(rate, 1))
}

// shipsText names a trip's ships: "Orbital Fighter", "5 × Orbital Fighter" or "5 ships".
func shipsText(t *trip, s *protocol.Snapshot, catalog map[protocol.DefID]protocol.DefInfo) string {
	def := s.Units[t.ships[0]].Def
	for _, i := range t.ships {
		if s.Units[i].Def != def {
			return fmt.Sprintf("%d ships", len(t.ships))
		}
	}
	name := catalog[def].Name
	if name == "" {
		name = string(def)
	}
	if len(t.ships) == 1 {
		return name
	}
	return fmt.Sprintf("%d × %s", len(t.ships), name)
}

const (
	wayPoints = 72   // of a line
	wayStep   = 14.0 // world units between two of them, at least
)

// wayAhead appends the points that a ship at pos, heading for dir, comes by until it is over
// the place at of the planet around, the way internal/flight takes it. The planets stand still for that, as they
// do in the picture. A ship whose goal is its owner's secret goes to the nearest side: at zero.
func wayAhead(dst []mathx.Vec3, pos, dir, at mathx.Vec3, around flight.Sphere, all []flight.Sphere) []mathx.Vec3 {
	if at == (mathx.Vec3{}) {
		at = pos.Sub(around.At).Norm()
	}
	aim := around.At.Add(at.Scale(around.R))
	step := math.Max(wayStep, aim.Dist(pos)/(wayPoints*0.6))
	dst = append(dst, pos)
	for there := false; !there && len(dst) < wayPoints; {
		pos, dir, there = flight.Step(pos, dir, aim, around.At, step, all)
		dst = append(dst, pos)
	}
	return dst
}

// upright is which way is up for a ship at pos that heads for dir: away from the planets, the
// nearest above all.
func upright(pos, dir mathx.Vec3, all []flight.Sphere) mathx.Vec3 {
	var up mathx.Vec3
	for _, b := range all {
		rel := pos.Sub(b.At)
		if d := rel.Len(); d > 1 {
			up = up.Add(rel.Scale(1 / (d * d * d)))
		}
	}
	if up = up.Norm().ProjectOnPlane(dir.Norm()); up.Len() < 1e-3 {
		up = dir.AnyPerp()
	}
	return up.Norm()
}

// coming watches for enemies on their way to a planet of the player's.
type coming struct {
	to protocol.BodyID
	n  int    // how many there were
	at uint64 // when that was said
}

const (
	comingMore  = 1.6 // how many times as many are news at once
	comingQuiet = 600 // ticks after which more of them are news again
)

// firstThere is how many ticks the first enemy of me's needs that flies to a planet, 0 if none does.
func firstThere(s *protocol.Snapshot, to protocol.BodyID, me protocol.PlayerID) (eta int) {
	for i := range s.Units {
		if u := &s.Units[i]; travels(u) && u.Bound == to && hostile(u.Owner, me) && (eta == 0 || u.Eta < eta) {
			eta = u.Eta
		}
	}
	return eta
}

// arrivals raises what enemies are on their way to a planet that me has something on. In
// Titans, too, the way is the time to get ready.
func (t *alertTracker) arrivals(s *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	var all []trip
	for _, tr := range tripsOf(s.Units) {
		if !hostile(tr.owner, me) {
			continue
		}
		if k := slices.IndexFunc(all, func(o trip) bool { return o.to == tr.to }); k >= 0 {
			all[k].ships = append(all[k].ships, tr.ships...)
		} else {
			all = append(all, tr)
		}
	}
	t.coming = slices.DeleteFunc(t.coming, func(c coming) bool {
		return s.Tick > c.at+comingQuiet && !slices.ContainsFunc(all, func(tr trip) bool { return tr.to == c.to })
	})
	for i := range all {
		tr := &all[i]
		if !slices.ContainsFunc(s.Units, func(u protocol.UnitState) bool { return u.Owner == me && u.Body == tr.to }) {
			continue
		}
		k := slices.IndexFunc(t.coming, func(c coming) bool { return c.to == tr.to })
		if k < 0 {
			t.coming = append(t.coming, coming{to: tr.to})
			k = len(t.coming) - 1
		}
		c := &t.coming[k]
		if n := len(tr.ships); float64(n) >= comingMore*float64(c.n) || n > c.n && s.Tick > c.at+comingQuiet {
			c.n, c.at = n, s.Tick
			raise(alertComing, fmt.Sprintf("Enemy on the way to %s: %s", bodyLabel(tr.to, *s), shipsText(tr, s, catalog)), protocol.UnitState{Bound: tr.to})
		}
	}
}
