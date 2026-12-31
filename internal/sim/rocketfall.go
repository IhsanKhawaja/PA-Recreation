package sim

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Falling rockets. Once a rocket (liftoff.go) has let go of what it carried, it falls back and
// hurts everybody where it lands, whoever they belong to. Titans' own does no damage today
// (it did in the beta of 2014, and players complained that it wore down their bases); this is
// Ihsan's wish (2026-12-30). It never hurts the launcher it came from (his wish, too). So that
// it doesn't wear down the rest of the base either, it comes down beside the pad, on the closest
// spot with nothing of its owner's side around. Where buildings leave no spot, it burns up in the
// air. Everybody who sees the spot is shown it from the moment the rocket begins to fall.
//
// The boosters and the shroud are only a picture (client/liftoff.go), and so is what is left
// of a rocket that was shot down: they burn up.

// rocketBlast is what a rocket does where it lands: enough for any small unit, not for a
// building. Nothing under water, in the air or in orbit is hurt.
var rocketBlast = defs.Weapon{Splash: 200, SplashRadius: 15, SplashFull: 5,
	TargetLayers: protocol.MaskOf(protocol.LayerLand, protocol.LayerNaval)}

// Where a rocket may land: on one of fallRings circles around the pad, the first fallNear from
// it and the others fallStep farther out each, in one of fallSides directions.
const (
	fallNear  = 45.0
	fallStep  = 20.0
	fallRings = 5
	fallSides = 12
	fallRoom  = 2.0     // kept free around the blast
	fallNever = 1 << 20 // what something it must not hit counts, in units
	fallAhead = 4       // how many points of a unit's way during the fall are kept free
)

// rocketFall is a rocket on its way down.
type rocketFall struct {
	id    protocol.EntityID // what it carried
	owner protocol.PlayerID
	body  protocol.BodyID
	from  mathx.Vec3        // planet-local: where it let go
	to    mathx.Vec3        // and where it lands, on the ground or the sea
	left  int32             // ticks until then
	pad   protocol.EntityID // the launcher, which is spared
}

// dropRocket lets the rocket under u go.
func (w *World) dropRocket(u *Unit, b *Body) {
	dir, ok := w.fallSpot(u, b)
	if !ok {
		return // it burns up
	}
	w.falls = append(w.falls, rocketFall{id: u.ID, pad: u.launch.pad, owner: u.Owner, body: b.ID, from: u.Pos, to: dir.Scale(surfaceAt(b, dir)), left: protocol.FallTicks})
}

// surfaceAt is the radius of the ground or the sea at dir.
func surfaceAt(b *Body, dir mathx.Vec3) float64 {
	cell := b.Terrain.CellAt(dir)
	r := b.Terrain.HeightAtFrom(dir, cell)
	if b.Terrain.Water[cell] {
		r = math.Max(r, b.Terrain.SeaLevel)
	}
	return r
}

// fallSpot picks where u's rocket lands: the closest spot without a building, a commander or a
// unit of its owner's side in reach, standing or planned. If units are everywhere it takes the
// one with the fewest, and if buildings or the commander are, there is none. Who drives past
// counts all along its way. Enemies are left out of it, so that nobody learns from the spot where
// they are.
func (w *World) fallSpot(u *Unit, b *Body) (dir mathx.Vec3, ok bool) {
	pad := u.launch.over
	reach := rocketBlast.SplashRadius + fallRoom
	type place struct {
		dir mathx.Vec3
		r   float64
		n   int
	}
	var near []place
	far := fallNear + fallStep*(fallRings-1) + reach
	keep := func(at mathx.Vec3, r float64, n int) {
		if dir := at.Norm(); float64(pad.AngleTo(dir)*b.Radius) < far+r {
			near = append(near, place{dir, r, n})
		}
	}
	for _, t := range w.Units {
		if t.Body != b.ID || t.Health <= 0 || !w.allied(t.Owner, u.Owner) {
			continue
		}
		for i := range t.Orders { // what it is about to build
			if o := &t.Orders[i]; o.Kind == OrderBuild && o.Target == 0 && o.Body == b.ID {
				keep(o.Pos, defs.Get(o.Def).Radius, fallNever)
			}
		}
		if !rocketBlast.TargetLayers.Has(t.Layer) {
			continue
		}
		n := 1
		if t.Def.Speed <= 0 || t.Def.ID == defs.Commander {
			n = fallNever
		}
		keep(t.Pos, t.Def.Radius, n)
		if v := t.combat.vel; v != (mathx.Vec3{}) { // and where it will be if it goes on like this
			for k := range fallAhead {
				keep(t.Pos.Add(v.Scale(float64((k+1)*protocol.FallTicks/fallAhead))), t.Def.Radius, n)
			}
		}
	}
	x := defaultForward(pad)
	y := pad.Cross(x)
	first := float64(u.ID % fallSides * 5) // the next rocket lands elsewhere
	var best mathx.Vec3
	fewest := fallNever
	for ring := range fallRings {
		out := math.Min((fallNear+float64(fallStep*float64(ring)))/b.Radius, 1)
		for side := range fallSides {
			a := float64((first + float64(side)) * (2 * math.Pi / fallSides))
			flat := x.Scale(mathx.Cos(a)).Add(y.Scale(mathx.Sin(a)))
			dir := pad.Scale(mathx.Cos(out)).Add(flat.Scale(mathx.Sin(out))).Norm()
			n := 0
			for i := range near {
				if float64(dir.AngleTo(near[i].dir)*b.Radius) < reach+near[i].r {
					n += near[i].n
				}
			}
			if n < fewest {
				best, fewest = dir, n
			}
			if n == 0 {
				return best, true
			}
		}
	}
	return best, fewest < fallNever
}

// updateFalls moves the rockets down by a tick; those that are there hurt who is around.
func (w *World) updateFalls() {
	land := false
	for i := range w.falls {
		w.falls[i].left--
		land = land || w.falls[i].left <= 0
	}
	if !land {
		return
	}
	w.buildCombatGrid()
	w.falls = slices.DeleteFunc(w.falls, func(f rocketFall) bool {
		if f.left > 0 {
			return false
		}
		// No shooter: nobody goes after a satellite for this.
		w.splash(&rocketBlast, f.body, f.to, w.Unit(f.pad), 0, f.owner, 0)
		return true
	})
}

// fallStates is what viewer sees of the rockets: its own side's, and any that let go over
// ground it sees or lands on such.
func (w *World) fallStates(viewer protocol.PlayerID) []protocol.FallState {
	var out []protocol.FallState
	for i := range w.falls {
		f := &w.falls[i]
		b := w.Body(f.body)
		if b == nil || b.Terrain == nil {
			continue
		}
		if viewer != 0 && !w.allied(f.owner, viewer) && !w.CellVisible(viewer, f.body, b.Terrain.CellAt(f.to)) && !w.CellVisible(viewer, f.body, b.Terrain.CellAt(f.from)) {
			continue
		}
		out = append(out, protocol.FallState{ID: f.id, Owner: f.owner, Body: f.body, From: f.from, To: f.to, Reach: rocketBlast.SplashRadius, Left: int(f.left)})
	}
	return out
}

func (f *rocketFall) hashInto(u64 func(uint64), vec func(mathx.Vec3)) {
	u64(uint64(f.id)<<32 | uint64(f.owner)<<16 | uint64(f.body))
	vec(f.from)
	vec(f.to)
	u64(uint64(f.pad)<<32 | uint64(f.left))
}
