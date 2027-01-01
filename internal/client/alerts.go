package client

import (
	"fmt"
	"math"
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
	alertSighted       alertKind = iota // an enemy unit type seen for the first time
	alertDamage                         // a friendly unit took damage
	alertLost                           // a friendly unit died
	alertCommander                      // the enemy commander came into view
	alertNuke                           // somebody launched a nuclear missile (R8)
	alertTaken                          // a builder found the enemy on the site it was sent to
	alertPoint                          // an ally shows a place: a tile of its own (pingtiles.go)
	alertOrbit                          // an armed satellite comes over something of the player's (warnings.go)
	alertArmy                           // an army near the base (warnings.go)
	alertOwnCommander                   // the own commander took damage: its death loses the match
	alertReady                          // a factory is finished and has nothing to do yet
	alertFleet                          // warships near the base (warnings.go)
	alertAlly                           // an ally's base took damage (allies.go)
	alertAllyCommander                  // an ally's commander is badly hurt
	alertPush                           // an ally attacks
	alertOut                            // somebody else is out of the match
	alertComing                         // enemy ships fly to a planet of the player's (trips.go)
	alertBreaker                        // a Worldbreaker, and what it does to a planet (planetbreak.go)
	alertLaunch                         // an enemy builds what sends up satellites, or has finished it (launchalert.go)
	alertBounty                         // somebody has earned one (rules.go)
	alertPact                           // an alliance is offered, made or over (pacts.go)
	alertAsteroid                       // one has come out of the belt (ram.go)
	alertKinds
)

// alertCooldown is the minimum ticks between two alerts of one kind, so a big
// fight does not spam. Indexed by alertKind (20 ticks = 1 second).
var alertCooldown = [alertKinds]uint64{alertSighted: 100, alertDamage: 160, alertLost: 60, alertCommander: 400, alertNuke: 0, alertTaken: 60, alertOrbit: orbitQuiet, alertArmy: 100, alertOwnCommander: 160, alertReady: 0, alertFleet: 100, alertAlly: 900, alertAllyCommander: 0, alertPush: 2400, alertOut: 0, alertComing: 60, alertBreaker: 0, alertLaunch: 0, alertBounty: 0, alertPact: 0, alertAsteroid: 0}

// Damage and losses are counted apart for units, structures and factories, as
// StarCraft keeps "forces" and "base" apart: a lost scout must not be why nobody
// hears of a lost factory.
type alertClass uint8

const (
	classUnit alertClass = iota
	classStructure
	classFactory
	alertClasses
)

func classOf(d protocol.DefInfo) alertClass {
	switch {
	case d.Kind != protocol.DefStructure:
		return classUnit
	case len(d.Builds) > 0:
		return classFactory
	}
	return classStructure
}

// commanderSteps are the shares of the commander's health that are news whenever the
// last warning was: each is said once on the way down.
var commanderSteps = [...]float64{0.75, 0.5, 0.35, 0.2, 0.1}

// commanderStep is how many of them health has fallen below.
func commanderStep(health, whole float64) (n int) {
	for _, s := range commanderSteps {
		if health < s*whole {
			n++
		}
	}
	return n
}

// quietFor is how long another alert of that kind about that class is no news. Units
// die every second of a battle, and the player is mostly there: buildings are the
// losses that happen behind their back.
func quietFor(k alertKind, c alertClass) uint64 {
	if k == alertLost && c == classUnit {
		return 200
	}
	return alertCooldown[k]
}

const (
	alertLife = 160  // ticks a banner stays up
	alertFade = 20   // the last of them, in which it fades out
	alertMax  = 3    // banners shown at once
	alertLate = 15   // ticks for which a click still finds a banner that has just gone
	alertNear = 60.0 // world units: alerts this close together are about one fight
	alertPast = 8    // places that the last-alert key goes back through
	alertBack = 100  // ticks after which that key begins with the newest again
)

// alert is one banner.
type alert struct {
	Kind alertKind
	Text string
	At   uint64 // tick it was raised
	Body protocol.BodyID
	Pos  mathx.Vec3        // planet-local, where it happened
	Unit protocol.EntityID // whom it is about, 0 for none

	missile protocol.ProjectileID // the missile it is about, 0 for none: its banner stays until that is down
	bound   protocol.BodyID       // the planet that the enemy flies to (alertComing)
	more    int                   // how many others of its kind the banner stands for (alertLaunch)

	class alertClass // of what was hit or lost
	slot  int        // its place on the screen, 0 at the top: it never moves
	gone  uint64     // tick its banner went, in alertTracker.gone
	box   screenRect // where it was last drawn
	clear float64    // how far its plate has given way to the units under it, 0 to 1 (alertsdraw.go)
}

// weight is how much a matters when there is no room for all: what can lose the match, then
// what is on its way there, then the base, then the rest.
func (a *alert) weight() int {
	switch a.Kind {
	case alertNuke, alertOwnCommander, alertBreaker:
		return 3
	case alertArmy, alertFleet, alertOrbit, alertAllyCommander, alertOut, alertComing, alertLaunch, alertBounty, alertPact, alertAsteroid:
		return 2
	case alertDamage, alertLost:
		if a.class != classUnit {
			return 1
		}
	case alertCommander:
		return 1
	}
	return 0
}

// alertTracker remembers what is needed to diff snapshots.
type alertTracker struct {
	seenDefs  map[protocol.DefID]bool          // enemy def types already announced (lookup only)
	deleted   map[protocol.EntityID]bool       // own structures the player deleted: gone, not lost (lookup only)
	cmdrShown bool                             // the enemy commander was in view last snapshot
	last      [alertKinds][alertClasses]uint64 // tick of the last alert per kind and class
	has       [alertKinds][alertClasses]bool
	warned    uint64  // the tick of the last look for what is coming (warnings.go)
	army      spotted // the army and the ships that were last announced
	fleet     spotted
	coming    []coming                           // enemy ships between the planets, as last announced (trips.go)
	pads      map[protocol.PlayerID]*launchHeard // launchalert.go (lookup only)

	active []alert // banners, newest last
	gone   []alert // banners that went in the last alertLate ticks

	past   []alert // the last alertPast places, newest last
	look   int     // the one of them that the last-alert key showed last,
	shown  alert   // as it was,
	looked uint64  // and when; 0 = none yet
	fresh  bool    // there has been one somewhere else since
}

// place remembers where a is, for the last-alert key.
func (t *alertTracker) place(a alert) {
	same := func(b alert) bool { return b.Body == a.Body && b.Pos.Dist(a.Pos) < alertNear }
	if a.Body != 0 {
		t.past = append(slices.DeleteFunc(t.past, same), a)
		t.past = t.past[max(0, len(t.past)-alertPast):]
		if t.looked > 0 && same(t.shown) { // the player is there already: the key goes on to the next
			t.look = len(t.past) - 1
		} else {
			t.fresh = true
		}
	}
}

// add puts up a banner for a, in a free place on the screen or in that of the
// oldest. More of the same in one fight goes on the banner it has.
func (t *alertTracker) add(a alert) {
	same := func(b alert) bool { return b.Body == a.Body && b.Pos.Dist(a.Pos) < alertNear }
	t.place(a)
	i := -1
	switch a.Kind {
	case alertDamage, alertLost:
		i = slices.IndexFunc(t.active, func(b alert) bool { return b.Kind == a.Kind && b.class == a.class && same(b) })
	case alertOwnCommander, alertAllyCommander, alertPush: // one banner, wherever it runs to
		i = slices.IndexFunc(t.active, func(b alert) bool { return b.Kind == a.Kind })
	case alertLaunch: // one for all of them, and the last-alert key goes to each
		if i = slices.IndexFunc(t.active, func(b alert) bool { return b.Kind == a.Kind }); i >= 0 && t.active[i].Unit != a.Unit {
			a.more = t.active[i].more + 1
		}
	case alertBreaker: // one for each planet: what it says is the latest
		i = slices.IndexFunc(t.active, func(b alert) bool { return b.Kind == a.Kind && (b.Body == a.Body || a.Body == 0) })
	case alertNuke: // one for each missile, on its way up and down
		i = slices.IndexFunc(t.active, func(b alert) bool { return b.missile == a.missile && a.missile != 0 })
	}
	if i >= 0 {
		a.clear, a.box = t.active[i].clear, t.active[i].box
	} else if len(t.active) >= alertMax { // the oldest of the least important ones makes way
		i = 0
		for j, b := range t.active {
			if b.weight() < t.active[i].weight() {
				i = j
			}
		}
		if t.active[i].weight() > a.weight() {
			return
		}
		t.leave(t.active[i], a.At)
	}
	if i >= 0 {
		a.slot = t.active[i].slot
		t.active = slices.Delete(t.active, i, i+1)
	} else {
		for slices.ContainsFunc(t.active, func(b alert) bool { return b.slot == a.slot }) {
			a.slot++
		}
	}
	t.active = append(t.active, a)
}

// leave remembers a banner that goes, for clicks that come a moment late.
func (t *alertTracker) leave(a alert, tick uint64) {
	a.gone = tick
	t.gone = append(t.gone, a)
}

// back is the place that the last-alert key shows now: the newest, and when it is
// pressed again the one before, and so on.
func (t *alertTracker) back(tick uint64) (alert, bool) {
	if len(t.past) == 0 {
		return alert{}, false
	}
	if t.look--; t.fresh || t.look < 0 || tick-t.looked > alertBack {
		t.look = len(t.past) - 1
	}
	t.fresh, t.looked, t.shown = false, tick, t.past[t.look]
	return t.shown, true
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
	missile := protocol.ProjectileID(0)
	raise := func(k alertKind, text string, u protocol.UnitState) {
		c := classUnit
		if k == alertDamage || k == alertLost {
			c = classOf(catalog[u.Def])
		}
		if t.has[k][c] && curr.Tick-t.last[k][c] < quietFor(k, c) {
			return
		}
		t.has[k][c], t.last[k][c] = true, curr.Tick
		a := alert{Kind: k, Text: text, At: curr.Tick, Body: u.Body, Pos: u.Pos, Unit: u.ID, missile: missile, bound: u.Bound, class: c}
		out = append(out, a)
		t.add(a)
	}
	t.breakers(&prev, &curr, me, catalog, raise)
	t.launchers(&prev, &curr, me, catalog, raise)
	t.rams(&prev, &curr, me, catalog, raise)
	falloutNews(&prev, &curr, me, catalog, raise) // detonate.go
	friends := alliesOf(&curr, me)
	cmdr := false
	var cmdrUnit protocol.UnitState
	known := protocol.DefID("") // the last kind that had nothing new to it: most come one after the other
	see := func(u *protocol.UnitState) {
		if u.Def == known || !hostile(u.Owner, me) || travels(u) || catalog[u.Def].Announced { // arrivals and launchers tell of those
			return
		}
		if u.Def == commanderDef {
			cmdr, cmdrUnit = true, *u
			return
		}
		if !t.seenDefs[u.Def] {
			t.seenDefs[u.Def] = true
			raise(alertSighted, "Enemy sighted: "+name(u.Def), *u)
		}
		known = u.Def
	}
	taken := apart(apart(nil, prev.Units, me), curr.Units, me) // takeapart.go
	// Both lists are sorted by ID: a merge walk, no map iteration.
	i, j := 0, 0
	var doors []protocol.UnitState
	replaced := func(u *protocol.UnitState) bool {
		if doors == nil {
			doors = doorways(curr.Units, catalog)
		}
		return upgradedOver(u, doors, catalog)
	}
	for i < len(prev.Units) || j < len(curr.Units) {
		switch {
		case j >= len(curr.Units) || (i < len(prev.Units) && prev.Units[i].ID < curr.Units[j].ID):
			// Own units are never hidden by fog, so a vanished one died,
			// one-shot kills included, unless the player deleted it or a
			// finished upgrade took its place.
			u := prev.Units[i]
			if u.Owner == me && u.Built >= 1 && !t.deleted[u.ID] && !slices.Contains(taken, u.ID) && catalog[u.Def].Lifetime == 0 && !bodyGone(curr, u.Body) && !replaced(&u) && !(u.Def == commanderDef && partners() > 0) { // kingFell says that
				raise(alertLost, name(u.Def)+" lost", u)
			}
			delete(t.deleted, u.ID)
			i++
		case i >= len(prev.Units) || curr.Units[j].ID < prev.Units[i].ID:
			see(&curr.Units[j])
			j++
		default:
			p, u := &prev.Units[i], &curr.Units[j]
			if hit := u.Owner == me && u.Built >= 1 && p.Built >= 1 && u.Health < p.Health && !slices.Contains(taken, u.ID); hit && u.Def == commanderDef {
				if commanderStep(u.Health, u.MaxHealth) > commanderStep(p.Health, p.MaxHealth) {
					t.has[alertOwnCommander][classUnit] = false // much worse than at the last warning
				}
				raise(alertOwnCommander, commanderText(&curr, u), *u)
			} else if hit && underRocket(&prev, &curr, u, catalog) {
				raise(alertDamage, name(u.Def)+" hit by a falling rocket", *u)
			} else if hit && irradiated(&curr, u, catalog) {
				raise(alertDamage, name(u.Def)+" in radiation", *u)
			} else if hit {
				raise(alertDamage, name(u.Def)+" under attack", *u)
			} else if friends && u.Health < p.Health && u.Built >= 1 && p.Built >= 1 && u.Owner != me && allied(u.Owner, me) {
				if k, text, ok := allyHit(&curr, p, u, me, catalog); ok {
					raise(k, text, *u)
				}
			}
			if u.Owner == me && u.Built >= 1 && p.Built < 1 && len(u.Queue) == 0 && classOf(catalog[u.Def]) == classFactory && catalog[u.Def].Magazine == 0 {
				raise(alertReady, name(u.Def)+" ready", *u)
			}
			if u.Owner == me && u.Ammo > p.Ammo && u.Loaded != "" {
				raise(alertReady, name(u.Loaded)+" ready", *u)
			}
			if u.Owner == me {
				if s, def, ok := siteTaken(p, u, curr.Units, catalog); ok {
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
	t.warn(&curr, me, catalog, raise)
	t.arrivals(&curr, me, catalog, raise)
	outOf(&prev, &curr, me, raise)
	kingFell(&prev, &curr, me, raise)
	bounties(&prev, &curr, me, raise)
	pactNews(&prev, &curr, me, raise)
	last := protocol.ProjectileID(0) // both lists are sorted by ID, and IDs only grow
	if n := len(prev.Projectiles); n > 0 {
		last = prev.Projectiles[n-1].ID
	}
	for i := range curr.Projectiles {
		p := &curr.Projectiles[i]
		missile = p.ID
		if p.ID > last && isNuke(p, catalog) {
			text := name(missileOf(p.From, p.To != 0, catalog)) + " launched"
			if hostile(p.Owner, me) {
				text = "ENEMY " + strings.ToUpper(text)
			}
			if p.To != 0 {
				text += ", bound for " + bodyLabel(p.To, curr)
			}
			raise(alertNuke, text, protocol.UnitState{Body: p.Body, Pos: p.Pos})
		} else if p.To != 0 && p.Body == p.To && isNuke(p, catalog) && !slices.ContainsFunc(prev.Projectiles, func(q protocol.ProjectileState) bool { return q.ID == p.ID && q.Body == p.Body }) {
			text := name(missileOf(p.From, true, catalog)) + " coming down on " + bodyLabel(p.To, curr)
			if hostile(p.Owner, me) {
				text = "ENEMY " + text
			}
			raise(alertNuke, text, protocol.UnitState{Body: p.Body, Pos: p.Pos})
		}
	}
	for i := range prev.Projectiles {
		p := &prev.Projectiles[i]
		if p.Eta <= shotDownEta || !isNuke(p, catalog) || missileWith(&curr, p.ID) != nil {
			continue
		}
		missile = p.ID // its banner says so
		text := name(missileOf(p.From, p.To != 0, catalog)) + " shot down"
		if hostile(p.Owner, me) {
			text = "Enemy " + text
		}
		raise(alertNuke, text, protocol.UnitState{Body: p.Body, Pos: p.Pos})
	}
	for i := range t.active { // a missile's banner stays while it flies, and no longer
		a := &t.active[i]
		if a.missile == 0 {
			continue
		}
		if fading, flies := curr.Tick-a.At > alertLife-alertFade, missileWith(&curr, a.missile) != nil; fading == flies && curr.Tick >= alertLife {
			a.At = curr.Tick - (alertLife - alertFade)
		}
	}
	t.expire(curr.Tick)
	return out
}

// commanderText is the warning for the own commander u, with what is left of it.
func commanderText(s *protocol.Snapshot, u *protocol.UnitState) string {
	who := whoseCommander(s, u) // shared.go
	if left := 100 * u.Health / u.MaxHealth; left < 95 {
		return fmt.Sprintf("%s at %.0f%% under attack", who, max(1, math.Floor(left)))
	}
	return who + " under attack"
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

// expire drops banners older than alertLife.
func (t *alertTracker) expire(tick uint64) {
	t.gone = slices.DeleteFunc(t.gone, func(a alert) bool { return tick-a.gone >= alertLate })
	t.active = slices.DeleteFunc(t.active, func(a alert) bool {
		over := tick-a.At >= alertLife
		if over {
			t.leave(a, tick)
		}
		return over
	})
}
