package client

import (
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// AL1: alerts. Events are derived by diffing consecutive snapshots (no
// protocol or sim support). Pure logic: alertsdraw.go draws the banners and
// plays the sounds.

type alertKind uint8

const (
	alertSighted   alertKind = iota // an enemy unit type seen for the first time
	alertDamage                     // a friendly unit took damage
	alertLost                       // a friendly unit died
	alertCommander                  // the enemy commander came into view
	alertNuke                       // somebody launched a nuclear missile (R8)
	alertTaken                      // a builder found the enemy on the site it was sent to
	alertPoint                      // an ally shows a place (chat.go)
	alertKinds
)

// alertCooldown is the minimum ticks between two alerts of one kind, so a big
// fight does not spam. Indexed by alertKind (20 ticks = 1 second).
var alertCooldown = [alertKinds]uint64{alertSighted: 100, alertDamage: 160, alertLost: 60, alertCommander: 400, alertNuke: 0, alertTaken: 60}

const (
	alertLife = 100 // ticks a banner stays up
	alertMax  = 3   // banners shown at once
)

// alert is one banner.
type alert struct {
	Kind alertKind
	Text string
	At   uint64 // tick it was raised
	Body protocol.BodyID
	Pos  mathx.Vec3 // planet-local, where it happened

	clear float64 // how far its plate has given way to the units under it, 0 to 1 (alertsdraw.go)
}

// alertTracker remembers what is needed to diff snapshots.
type alertTracker struct {
	seenDefs  map[protocol.DefID]bool    // enemy def types already announced (lookup only)
	deleted   map[protocol.EntityID]bool // own structures the player deleted: gone, not lost (lookup only)
	cmdrShown bool                       // the enemy commander was in view last snapshot
	last      [alertKinds]uint64         // tick of the last alert per kind
	has       [alertKinds]bool
	active    []alert // banners, newest last
}

// note diffs prev -> curr for player me, appends the alerts that pass the
// rate limit and returns them (so the caller can play their sounds).
func (t *alertTracker) note(prev, curr protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo) []alert {
	name := func(d protocol.DefID) string {
		if i, ok := catalog[d]; ok {
			return i.Name
		}
		return string(d)
	}
	if t.seenDefs == nil {
		t.seenDefs = map[protocol.DefID]bool{}
	}
	var out []alert
	raise := func(k alertKind, text string, u protocol.UnitState) {
		if t.has[k] && curr.Tick-t.last[k] < alertCooldown[k] {
			return
		}
		t.has[k], t.last[k] = true, curr.Tick
		a := alert{Kind: k, Text: text, At: curr.Tick, Body: u.Body, Pos: u.Pos}
		out = append(out, a)
		t.active = append(t.active, a)
	}
	cmdr := false
	var cmdrUnit protocol.UnitState
	see := func(u protocol.UnitState) {
		if !hostile(u.Owner, me) {
			return
		}
		if u.Def == commanderDef {
			cmdr, cmdrUnit = true, u
		} else if !t.seenDefs[u.Def] {
			t.seenDefs[u.Def] = true
			raise(alertSighted, "Enemy sighted: "+name(u.Def), u)
		}
	}
	// Both lists are sorted by ID: a merge walk, no map iteration.
	i, j := 0, 0
	for i < len(prev.Units) || j < len(curr.Units) {
		switch {
		case j >= len(curr.Units) || (i < len(prev.Units) && prev.Units[i].ID < curr.Units[j].ID):
			// Own units are never hidden by fog, so a vanished one died,
			// one-shot kills included, unless the player deleted it or a
			// finished upgrade took its place.
			u := prev.Units[i]
			if u.Owner == me && u.Built >= 1 && !t.deleted[u.ID] && catalog[u.Def].Lifetime == 0 && !upgradedOver(&u, curr.Units, catalog) {
				raise(alertLost, name(u.Def)+" lost", u)
			}
			delete(t.deleted, u.ID)
			i++
		case i >= len(prev.Units) || curr.Units[j].ID < prev.Units[i].ID:
			see(curr.Units[j])
			j++
		default:
			p, u := prev.Units[i], curr.Units[j]
			if u.Owner == me && u.Built >= 1 && p.Built >= 1 && u.Health < p.Health {
				raise(alertDamage, name(u.Def)+" under attack", u)
			}
			if u.Owner == me {
				if s, def, ok := siteTaken(&p, &u, curr.Units, catalog); ok {
					text := "Can't build " + name(def) + ": the enemy is there"
					if catalog[def].NeedsMetalSpot {
						text = "Metal spot already taken by the enemy"
					}
					raise(alertTaken, text, *s)
				}
			}
			see(u)
			i++
			j++
		}
	}
	if cmdr && !t.cmdrShown {
		raise(alertCommander, "Enemy commander sighted", cmdrUnit)
	}
	t.cmdrShown = cmdr
	last := protocol.ProjectileID(0) // both lists are sorted by ID, and IDs only grow
	if n := len(prev.Projectiles); n > 0 {
		last = prev.Projectiles[n-1].ID
	}
	for i := range curr.Projectiles {
		if p := &curr.Projectiles[i]; p.ID > last && isNuke(p, catalog) {
			text := name(missileOf(p.From, p.To != 0, catalog)) + " launched"
			if hostile(p.Owner, me) {
				text = "ENEMY " + strings.ToUpper(text)
			}
			if p.To != 0 {
				text += ", bound for " + bodyLabel(p.To, curr)
			}
			raise(alertNuke, text, protocol.UnitState{Body: p.Body, Pos: p.Pos})
		} else if p.To != 0 && p.Body == p.To && !slices.ContainsFunc(prev.Projectiles, func(q protocol.ProjectileState) bool { return q.ID == p.ID && q.Body == p.Body }) {
			text := name(missileOf(p.From, true, catalog)) + " coming down on " + bodyLabel(p.To, curr)
			if hostile(p.Owner, me) {
				text = "ENEMY " + text
			}
			raise(alertNuke, text, protocol.UnitState{Body: p.Body, Pos: p.Pos})
		}
	}
	t.expire(curr.Tick)
	return out
}

// siteTaken finds the enemy structure that ended an order of an own builder,
// p before and u now, to build def: the sim drops such an order as soon as the
// player's side can see that the site is taken.
func siteTaken(p, u *protocol.UnitState, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) (s *protocol.UnitState, def protocol.DefID, ok bool) {
	if len(p.OrderQueue) <= len(u.OrderQueue) {
		return nil, "", false
	}
	for i := range p.OrderQueue {
		o := &p.OrderQueue[i]
		if o.Kind != protocol.OrderBuild || o.Target != 0 || o.Body != u.Body || slices.ContainsFunc(u.OrderQueue, func(q protocol.OrderState) bool {
			return q.Kind == o.Kind && q.Def == o.Def && q.Pos.Dist(o.Pos) < 1
		}) {
			continue
		}
		r := catalog[o.Def].Radius
		for j := range units {
			s := &units[j]
			if d := catalog[s.Def]; hostile(s.Owner, u.Owner) && s.Body == o.Body && d.Kind == protocol.DefStructure && s.Pos.Dist(o.Pos) < r+d.Radius {
				return s, o.Def, true
			}
		}
	}
	return nil, "", false
}

// noteDeleted remembers structures the player is deleting, so that they don't
// count as lost.
func (t *alertTracker) noteDeleted(ids []protocol.EntityID) {
	if t.deleted == nil {
		t.deleted = map[protocol.EntityID]bool{}
	}
	for _, id := range ids {
		t.deleted[id] = true
	}
}

// expire drops banners older than alertLife and keeps the newest alertMax.
func (t *alertTracker) expire(tick uint64) {
	k := 0
	for _, a := range t.active {
		if tick-a.At < alertLife {
			t.active[k] = a
			k++
		}
	}
	t.active = t.active[:k]
	for len(t.active) > alertMax { // the oldest goes, but a missile warning stays as long as it can
		i := max(0, slices.IndexFunc(t.active, func(a alert) bool { return a.Kind != alertNuke }))
		t.active = slices.Delete(t.active, i, i+1)
	}
}
