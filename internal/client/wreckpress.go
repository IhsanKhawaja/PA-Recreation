package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Where a front stands still, wrecks pile up until nobody can see who fights
// there. So a unit presses the wrecks it stands on or beside into the ground, and
// they stay that way. Only the picture changes: the wreck is where it was, with as
// much metal in it.

const (
	pressTicks = 14  // how long that takes
	pressReach = 3.0 // how far beside a unit it still happens, world units
	pressEvery = 4   // each wreck is looked at every so many ticks
	pressLeast = 0.5 // a unit's radius has to be at least this share of the wreck's
	pressDepth = 0.6 // how much of what stands out of the ground goes
)

// treads is a unit that presses wrecks, at pos on body.
type treads struct {
	pos    mathx.Vec3
	body   protocol.BodyID
	radius float64
}

// noteTreads lists the units that press wrecks, from low to high x.
func noteTreads(out []treads, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) []treads {
	out = out[:0]
	for i := range units {
		u := &units[i]
		if u.Layer != protocol.LayerLand || u.Body == 0 || u.Aboard != 0 {
			continue
		}
		if d := catalog[u.Def]; d.Kind == protocol.DefUnit {
			out = append(out, treads{u.Pos, u.Body, d.Radius})
		}
	}
	slices.SortFunc(out, func(a, b treads) int { return cmp.Compare(a.pos.X, b.pos.X) })
	return out
}

// under reports whether k lies under or beside one of ts. widest is the largest
// radius among them.
func (k *wreckView) under(ts []treads, widest float64) bool {
	most := widest + k.size + pressReach
	i, _ := slices.BinarySearchFunc(ts, k.ground.X-most, func(t treads, x float64) int { return cmp.Compare(t.pos.X, x) })
	for ; i < len(ts) && ts[i].pos.X <= k.ground.X+most; i++ {
		t := &ts[i]
		if r := t.radius + k.size + pressReach; t.body == k.body && t.radius >= pressLeast*k.size && t.pos.Sub(k.ground).LenSq() < r*r {
			return true
		}
	}
	return false
}

// pressWrecks looks for wrecks that somebody stands on now.
func (a *App) pressWrecks() {
	s := &a.wrecks
	if a.curr.Tick == s.pressTick || len(s.views) == 0 {
		return
	}
	s.pressTick = a.curr.Tick
	s.treads = noteTreads(s.treads, a.curr.Units, a.catalog)
	widest := 0.0
	for i := range s.treads {
		widest = math.Max(widest, s.treads[i].radius)
	}
	for i := int(s.pressTick % pressEvery); i < len(s.views); i += pressEvery {
		if k := &s.views[i]; k.pressed == 0 && !k.hidden && k.under(s.treads, widest) {
			k.pressed = s.pressTick
		}
	}
}

// sunk is how far k is pressed down at time now, in ticks.
func (k *wreckView) sunk(now float64) float64 {
	if k.pressed == 0 {
		return 0
	}
	high := (k.model.hi.Y - k.model.lo.Y) * k.xform.Y.Len() // of one that stands
	return pressDepth * math.Min(high, 1.1*k.size) * smoothstep(0, pressTicks, now-float64(k.pressed))
}
