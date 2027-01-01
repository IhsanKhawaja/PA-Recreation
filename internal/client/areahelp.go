package client

import (
	"cmp"
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Assist, Load and Unload as orders of their own, as on Titans' order bar: a click on one
// thing, or a press and drag for everything in a circle. The simulation knows each of them
// for one target only; here the selection shares a circle out.

// helpSites is how many buildings in a circle one builder goes through before it stays with a factory.
const helpSites = 6

// inArea reports whether u is in the circle (center, radius) on body.
func inArea(u *protocol.UnitState, body protocol.BodyID, center mathx.Vec3, radius float64) bool {
	return u.Body == body && u.Aboard == 0 && u.Pos.Norm().AngleTo(center.Norm())*center.Len() <= radius
}

// canHelp reports whether builder u can work on t from where it is (sim: Unit.helps).
func canHelp(u, t *protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) bool {
	return u.ID != t.ID && ((u.Layer == protocol.LayerOrbital) == (t.Layer == protocol.LayerOrbital) || slices.Contains(catalog[u.Def].Builds, t.Def))
}

// assistArea has the selection's builders help with what is in the circle. They share it out: each
// begins with a building or factory that has the fewest of them, the closest of those, goes
// on to the other unfinished buildings, and stays with a factory if there is one. Where
// nothing can be helped they follow the builders in the circle, and help those.
func assistArea(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool) []protocol.Command {
	if body == 0 || radius <= 0 || center == (mathx.Vec3{}) {
		return nil
	}
	ids := reclaimers(sel, units, catalog)
	var sites, factories, others []*protocol.UnitState
	for i := range units {
		u := &units[i]
		if hostile(u.Owner, player) || !inArea(u, body, center, radius) {
			continue
		}
		switch d := catalog[u.Def]; {
		case assistable(*u, catalog) && u.Built < 1:
			sites = append(sites, u)
		case assistable(*u, catalog):
			factories = append(factories, u)
		case d.Kind == protocol.DefUnit && d.BuildRate > 0 && !sel.has(u.ID):
			others = append(others, u)
		}
	}
	helpers := map[protocol.EntityID]int{}
	best := func(u *protocol.UnitState, from mathx.Vec3, ts []*protocol.UnitState, had []protocol.EntityID) *protocol.UnitState {
		var out *protocol.UnitState
		for _, t := range ts {
			if !canHelp(u, t, catalog) || slices.Contains(had, t.ID) {
				continue
			}
			if out == nil || cmp.Or(cmp.Compare(helpers[t.ID], helpers[out.ID]), cmp.Compare(t.Pos.Sub(from).LenSq(), out.Pos.Sub(from).LenSq())) < 0 {
				out = t
			}
		}
		return out
	}
	var out groupedOrders
	forSelected(ids, units, func(u *protocol.UnitState) {
		cmd := protocol.Command{Player: player, Kind: protocol.CmdAssist}
		first := best(u, u.Pos, slices.Concat(sites, factories), nil)
		if first == nil {
			if cmd.Kind, first = protocol.CmdFollow, best(u, u.Pos, others, nil); first == nil || u.Body != body {
				return
			}
		}
		helpers[first.ID]++
		out.add(0, cmd, first.ID, u.ID)
		if cmd.Kind == protocol.CmdFollow || first.Built >= 1 {
			return // it stays there
		}
		// The next ones go by distance alone: by then the others will have got on too.
		had, at, n := []protocol.EntityID{first.ID}, first.Pos, helpers
		helpers = map[protocol.EntityID]int{}
		for len(had) < helpSites {
			t := best(u, at, sites, had)
			if t == nil {
				break
			}
			out.add(len(had), cmd, t.ID, u.ID)
			had, at = append(had, t.ID), t.Pos
		}
		helpers = n
		if t := best(u, at, factories, nil); t != nil {
			helpers[t.ID]++
			out.add(len(had), cmd, t.ID, u.ID)
		}
	})
	return out.commands(appendIt)
}

// groupedOrders puts the orders of many units that are for the same target, and equally far down
// their lists, into one command.
type groupedOrders []struct {
	step int
	cmd  protocol.Command
}

func (g *groupedOrders) add(step int, cmd protocol.Command, target, unit protocol.EntityID) {
	for i := range *g {
		if o := &(*g)[i]; o.step == step && o.cmd.Kind == cmd.Kind && o.cmd.Target == target {
			o.cmd.Units = append(o.cmd.Units, unit)
			return
		}
	}
	cmd.Target, cmd.Units = target, []protocol.EntityID{unit}
	*g = append(*g, struct {
		step int
		cmd  protocol.Command
	}{step, cmd})
}

// commands are the orders, first things first.
func (g groupedOrders) commands(appendIt bool) (out []protocol.Command) {
	slices.SortStableFunc(g, func(a, b struct {
		step int
		cmd  protocol.Command
	}) int {
		return cmp.Compare(a.step, b.step)
	})
	for _, o := range g {
		o.cmd.Append = appendIt || o.step > 0
		out = append(out, o.cmd)
	}
	return out
}

// loadArea has each empty transport of the selection pick up one unit in the circle, the closest that is
// left. Fighting units come first, then builders, and the commander last. What another transport is on
// its way to is left to that one.
func loadArea(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool) (cmds []protocol.Command) {
	free := transports(sel, units, catalog, body, false, appendIt)
	if len(free) == 0 || radius <= 0 || center == (mathx.Vec3{}) {
		return nil
	}
	taken := map[protocol.EntityID]bool{}
	for i := range units {
		if u := &units[i]; catalog[u.Def].Carries > 0 && (appendIt || !free.has(u.ID)) {
			for _, o := range u.OrderQueue {
				taken[o.Target] = taken[o.Target] || o.Kind == protocol.OrderLoad
			}
		}
	}
	rank := func(u *protocol.UnitState) int {
		if d := catalog[u.Def]; u.Def == defs.Commander {
			return 2
		} else if d.BuildRate > 0 {
			return 1
		}
		return 0
	}
	forSelected(free, units, func(tr *protocol.UnitState) {
		var pick *protocol.UnitState
		for i := range units {
			u := &units[i]
			d := catalog[u.Def]
			if u.Owner != player || u.Built < 1 || d.Kind != protocol.DefUnit || u.Layer != protocol.LayerLand || d.Radius > catalog[tr.Def].Carries || taken[u.ID] || !inArea(u, body, center, radius) {
				continue
			}
			if pick == nil || cmp.Or(cmp.Compare(rank(u), rank(pick)), cmp.Compare(u.Pos.Sub(tr.Pos).LenSq(), pick.Pos.Sub(tr.Pos).LenSq())) < 0 {
				pick = u
			}
		}
		if pick != nil {
			taken[pick.ID] = true
			cmds = append(cmds, protocol.Command{Player: player, Kind: protocol.CmdLoad, Units: []protocol.EntityID{tr.ID}, Target: pick.ID, Append: appendIt})
		}
	})
	return cmds
}

// unloadArea has the loaded transports of the selection set down what they carry, spread over the circle on dry
// land. dry is whether a direction from body's middle is.
func unloadArea(player protocol.PlayerID, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo,
	body protocol.BodyID, center mathx.Vec3, radius float64, appendIt bool, dry func(mathx.Vec3) bool) (cmds []protocol.Command) {
	ids := transports(sel, units, catalog, body, true, appendIt)
	if len(ids) == 0 || radius <= 0 || center == (mathx.Vec3{}) {
		return nil
	}
	spots := areaSpots(center, radius, len(ids), dry)
	if len(spots) == 0 {
		return nil
	}
	forSelected(ids, units, func(u *protocol.UnitState) {
		k := 0
		for i, s := range spots {
			if s.Sub(u.Pos).LenSq() < spots[k].Sub(u.Pos).LenSq() {
				k = i
			}
		}
		cmds = append(cmds, protocol.Command{Player: player, Kind: protocol.CmdUnload, Units: []protocol.EntityID{u.ID}, Body: body, Pos: spots[k], Append: appendIt})
		if len(spots) > 1 {
			spots = slices.Delete(spots, k, k+1)
		}
	})
	return cmds
}

// areaSpots are up to n places on dry land, spread evenly over the circle.
func areaSpots(center mathx.Vec3, radius float64, n int, dry func(mathx.Vec3) bool) (out []mathx.Vec3) {
	up := center.Norm()
	e1, e2 := tangentBasis(up)
	r := center.Len()
	for of := n; of <= 8*n; of *= 2 { // closer together where much of it is water
		out = out[:0]
		for i := range of {
			a := min(radius*math.Sqrt((float64(i)+0.5)/float64(of))/r, math.Pi)
			turn := float64(i) * math.Pi * (3 - math.Sqrt(5))
			d := up.Scale(math.Cos(a)).Add(e1.Scale(math.Cos(turn)).Add(e2.Scale(math.Sin(turn))).Scale(math.Sin(a)))
			if dry(d) {
				out = append(out, d.Scale(r))
			}
		}
		if len(out) >= n {
			break
		}
	}
	return out
}

// dryOn is unloadArea's question about body.
func (a *App) dryOn(body protocol.BodyID) func(mathx.Vec3) bool {
	for _, pm := range a.planets {
		if pm.body == body {
			return func(d mathx.Vec3) bool { return !pm.terrain.Water[pm.loc.Nearest(d)] }
		}
	}
	return func(mathx.Vec3) bool { return true }
}

// helpArea is the order of the armed mode m for a circle, nil for the modes that aren't here.
func (a *App) helpArea(m orderMode, body protocol.BodyID, center mathx.Vec3, radius float64, shift bool) []protocol.Command {
	in := &a.input
	switch m {
	case modeAssist:
		return assistArea(localPlayer, in.sel, a.curr.Units, a.catalog, body, center, radius, shift)
	case modeLoad:
		return loadArea(localPlayer, in.sel, a.curr.Units, a.catalog, body, center, radius, shift)
	case modeUnload:
		return unloadArea(localPlayer, in.sel, a.curr.Units, a.catalog, body, center, radius, shift, a.dryOn(body))
	}
	return nil
}

// helpOne is the same for a click without a drag: on a unit or building it is what a right click
// there does, and Unload sets everything down at that spot.
func (a *App) helpOne(m orderMode, on protocol.EntityID, body protocol.BodyID, pos mathx.Vec3, shift bool) []protocol.Command {
	in := &a.input
	tgt := rightClickTarget{ground: true, body: body, pos: pos}
	if m == modeUnload {
		return unloadCommands(localPlayer, transports(in.sel, a.curr.Units, a.catalog, body, true, shift), a.curr.Units, a.catalog, tgt, shift)
	}
	if tgt.unit = unitWith(a.curr.Units, on); tgt.unit == nil || hostile(tgt.unit.Owner, localPlayer) {
		return a.helpArea(m, body, pos, patrolClickRadius, shift)
	}
	sel := reclaimers(in.sel, a.curr.Units, a.catalog)
	if m == modeLoad {
		return loadCommands(localPlayer, in.sel, a.curr.Units, a.catalog, tgt.unit, shift)
	}
	_, cmds := rightClickCommands(localPlayer, sel, a.curr.Units, a.catalog, tgt, false, shift)
	return cmds
}

// hasTransport reports whether a finished transport is among the selection, and has a load, or will have
// one, if loaded is true, or has room if not.
func hasTransport(sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, loaded bool) (ok bool) {
	forSelected(sel, units, func(u *protocol.UnitState) {
		ok = ok || catalog[u.Def].Carries > 0 && u.Built >= 1 && u.Body != 0 && (willCarry(u, true) == loaded || (u.Cargo != 0) == loaded)
	})
	return ok
}
