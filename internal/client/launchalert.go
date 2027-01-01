package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What everybody is told of (DefInfo.Announced): that an enemy builds an Orbital Launcher or
// an Orbital Factory, and that it is finished. From there his satellites come, and only a
// tower that takes a while to build stops them from the ground. Titans says so of Halleys
// and Catalysts; that it is the launcher here is Ihsan's wish.

// launchQuiet is how long more of the same from one player is no news: ticks.
const launchQuiet = 60 * 20

// launchHeard is when a player's launchers were last news, begun and finished.
type launchHeard struct{ begun, done uint64 }

// launchers raises what is new of the enemies' launchers. An ally's is good news that can
// wait, and the player's own has the banner of any factory.
func (t *alertTracker) launchers(prev, curr *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	news := func(last *uint64) bool {
		if *last > 0 && curr.Tick < *last+launchQuiet {
			return false
		}
		*last = curr.Tick
		return true
	}
	for i := range curr.Units {
		u := &curr.Units[i]
		d := catalog[u.Def]
		if !d.Announced || !hostile(u.Owner, me) {
			continue
		}
		k, ok := findUnit(prev.Units, u.ID)
		begun, done := !ok && u.Built < 1, ok && prev.Units[k].Built < 1 && u.Built >= 1
		if !begun && !done {
			continue
		}
		if t.pads == nil {
			t.pads = map[protocol.PlayerID]*launchHeard{}
		}
		h := t.pads[u.Owner]
		if h == nil {
			h = &launchHeard{}
			t.pads[u.Owner] = h
		}
		what := "Being built"
		if done {
			what = "Finished"
		}
		king, ok := findCommander(*curr, me)
		if !ok || king.Body != u.Body {
			what += " on " + bodyLabel(u.Body, *curr)
		}
		if g := skyGuard(curr, me, king.Body, catalog); ok && g != "" && !d.Engine {
			what += ", a " + g + " stops satellites"
		}
		if begun && news(&h.begun) || done && news(&h.done) {
			raise(alertLaunch, what+": "+launchOwner(curr, u.Owner, me)+" "+d.Name, *u)
		}
	}
}

// launchOwner is how the name of something of an enemy's begins: with several enemies, whose.
func launchOwner(s *protocol.Snapshot, owner, me protocol.PlayerID) string {
	n := 0
	for i := range s.Players {
		if hostile(s.Players[i].ID, me) {
			n++
		}
	}
	if n > 1 {
		return playerName(owner) + "'s"
	}
	return "Enemy"
}

// andMore is the first line of a banner that stands for n more of its kind.
func andMore(who string, n int) string {
	if n == 0 {
		return who
	}
	return fmt.Sprintf("%s and %d more", who, n)
}

// pads marks the enemies' launchers on the map, with a ring around one that isn't finished.
func (d *mapDraw) pads(spot func(protocol.BodyID, mathx.Vec3) (rl.Vector2, float32, bool)) {
	for i := range d.curr.Units {
		u := &d.curr.Units[i]
		if !d.catalog[u.Def].Announced || !hostile(u.Owner, localPlayer) {
			continue
		}
		p, k, ok := spot(u.Body, u.Pos)
		if !ok {
			continue
		}
		size := max(12*k, 9*d.s)
		d.stratIcons.draw(u.Def, p.X, p.Y, size, iconTint(u.Owner))
		if u.Built < 1 {
			beat := float32(0.5 + 0.5*math.Sin(rl.GetTime()*4))
			softRing(p, 0.72*size+1.5*beat*d.s, 1.5*d.s, rl.Fade(alertColor[alertLaunch], 0.45+0.55*beat))
		}
	}
}
