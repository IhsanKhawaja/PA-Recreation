package client

import (
	"fmt"
	"math"
	"slices"

	rules "github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Turning a building and building in a line. The left button fixes where the
// picked structure goes. While it is held and the cursor stays close, the
// structure's front follows the cursor. Once the cursor is far enough for a
// second one to fit beside the first, a line of them reaches toward it, each
// with its front toward it. Extractors take every metal spot in the circle
// around the press instead, and past the planet's edge all of them. Letting go gives the orders. Everything here is
// pure (no raylib calls); buildlinedraw.go follows the mouse and paints it.

const (
	buildLineMax   = 100  // structures in one line
	buildLineMinPx = 24.0 // a drag shorter than this on the screen is never a line, however far out the camera is
	buildLineTight = 0.04 // room between two structures in a line, as a share of their width
	buildLineRoom  = 4.0  // spare room beside a unit that leaves a factory in a line, world units
	buildTurnMin   = 0.05 // the cursor turns a structure once it is this share of its radius from the middle
)

// buildDrag is a structure being placed with the button held.
type buildDrag struct {
	on     bool
	moved  bool // the cursor has left the spot of the press: the structure turns
	shift  bool // shift was down at the press
	body   protocol.BodyID
	at     mathx.Vec3 // where the button went down, planet-local on the ground
	to     mathx.Vec3 // the cursor on the ground, or where it last was
	whole  bool       // the cursor is past the planet's edge
	area   float64    // extractors: the circle whose metal spots they take, an angle; 0 = none
	start  screenPt   // the press on the screen
	facing mathx.Vec3 // the way the first structure's front points; zero = not turned
}

// buildSite is one structure of a line (or the only one).
type buildSite struct {
	placement
	facing mathx.Vec3 // zero = not turned
}

// lineStep is how far apart the structures of a line stand, center to center
// over the ground. They stand close together, but factories leave their units
// room to come out between them.
func lineStep(info protocol.DefInfo, catalog map[protocol.DefID]protocol.DefInfo) float64 {
	step := 2 * info.Radius * (1 + buildLineTight)
	widest := 0.0
	for _, id := range info.Builds {
		if d := catalog[id]; d.Speed > 0 && (d.Layer == protocol.LayerLand || d.Layer == protocol.LayerNaval) {
			widest = math.Max(widest, d.Radius)
		}
	}
	if widest > 0 {
		step += 2*widest + buildLineRoom
	}
	return step
}

// turnTo is the way from a structure at pos toward the cursor at to. With the
// cursor on its middle it stays as it was.
func turnTo(pos, to mathx.Vec3, radius float64, was mathx.Vec3) mathx.Vec3 {
	up := pos.Norm()
	if f := to.Sub(pos).ProjectOnPlane(up); f.Len() > radius*buildTurnMin {
		return f.Norm()
	}
	return was
}

// buildLine is the structures a drag from first to the cursor at to places:
// just first, turned, while the cursor is near, and a line of them beyond. far
// is how far the drag is on the screen, in pixels. queued are sites the
// builders already have orders for.
//
// The line follows the shortest way over the ground. Structures that need a
// metal spot take those in the circle around the first instead (buildArea). A spot where one can't be built stays in the list with OK off, and
// gets no order.
func (e placeEnv) buildLine(info protocol.DefInfo, first buildSite, to mathx.Vec3, far float64, body protocol.BodyID, owner protocol.PlayerID,
	units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, queued []rules.Structure) []buildSite {
	a, b := first.Pos.Norm(), to.Norm()
	angle, step := a.AngleTo(b), lineStep(info, catalog)/e.td.Radius
	axis := a.Cross(b).Norm()
	if angle < step || far < buildLineMinPx || axis == (mathx.Vec3{}) {
		return []buildSite{first}
	}
	if info.NeedsMetalSpot {
		return e.buildArea(info, first, angle, body, owner, units, catalog, queued)
	}
	var near []rules.Structure // what can be in the way
	mid, reach := a.Add(b).Norm(), angle/2+step
	for s := range e.structures(body, units, catalog) {
		if s.Dir.AngleTo(mid) < reach+s.Radius/e.td.Radius {
			near = append(near, s)
		}
	}
	terrain, def := e.terrain(), rules.FromInfo(info)
	site := func(dir mathx.Vec3) buildSite {
		s := buildSite{placement{Pos: dir.Scale(e.loc.Interpolate(dir, e.surface))}, axis.Cross(dir).Norm()}
		s.judge(rules.Check(terrain, def, owner, dir, slices.Values(near)), info, owner, catalog)
		return s
	}
	first.facing = axis.Cross(a).Norm()
	out := []buildSite{first}
	side := axis.Cross(a)
	for i := 1; i < buildLineMax && float64(i)*step <= angle; i++ {
		sin, cos := math.Sincos(float64(i) * step)
		out = append(out, site(a.Scale(cos).Add(side.Scale(sin)).Norm()))
	}
	for i := range out {
		if s := &out[i]; s.OK && len(out) > 1 && slices.ContainsFunc(queued, func(q rules.Structure) bool {
			return q.Orbit == (info.Layer == protocol.LayerOrbital) && q.Dir.AngleTo(s.Pos.Norm())*e.td.Radius < q.Radius+info.Radius
		}) {
			s.OK, s.Assist, s.Reason = false, false, "already in the queue"
		}
	}
	return out
}

// buildArea is one structure for every free metal spot within angle of first, in
// the order a builder at e.from passes them: always the nearest next. Like
// Titans' area build. Spots that are taken, wet or in the queue are left out.
func (e placeEnv) buildArea(info protocol.DefInfo, first buildSite, angle float64, body protocol.BodyID, owner protocol.PlayerID,
	units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, queued []rules.Structure) []buildSite {
	center := first.Pos.Norm()
	terrain, def := e.terrain(), rules.FromInfo(info)
	near := slices.Collect(e.structures(body, units, catalog))
	var out []buildSite
	for _, c := range e.td.MetalSpots {
		dir := e.td.Cells[c]
		if dir.AngleTo(center) > angle+1e-9 || slices.ContainsFunc(queued, func(q rules.Structure) bool {
			return !q.Orbit && q.Dir.AngleTo(dir)*e.td.Radius < q.Radius+info.Radius
		}) || slices.ContainsFunc(out, func(s buildSite) bool { return s.Pos.Norm().AngleTo(dir)*e.td.Radius < 2*info.Radius }) {
			continue
		}
		s := buildSite{placement: placement{Pos: dir.Scale(e.loc.Interpolate(dir, e.surface))}}
		if s.judge(rules.Check(terrain, def, owner, dir, slices.Values(near)), info, owner, catalog); s.OK {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		first.OK, first.Assist, first.Reason = false, false, noMetalInside
		return []buildSite{first}
	}
	at := e.from.Norm()
	if at == (mathx.Vec3{}) {
		at = center
	}
	for i := range out {
		next := i
		for k := i + 1; k < len(out); k++ {
			if out[k].Pos.Norm().Dot(at) > out[next].Pos.Norm().Dot(at) {
				next = k
			}
		}
		out[i], out[next] = out[next], out[i]
		at = out[i].Pos.Norm()
	}
	return out[:min(len(out), buildLineMax)]
}

const noMetalInside = "no free metal spot in the circle"

// queuedSites is what the builders already have orders to build on body.
func queuedSites(builders []protocol.EntityID, units []protocol.UnitState, body protocol.BodyID, catalog map[protocol.DefID]protocol.DefInfo) []rules.Structure {
	var out []rules.Structure
	forSelected(selection(builders), units, func(u *protocol.UnitState) {
		for _, o := range u.OrderQueue {
			if o.Kind != protocol.OrderBuild || o.Body != body || o.Target != 0 {
				continue
			}
			s := rules.Structure{Def: o.Def, Dir: o.Pos.Norm(), Radius: catalog[o.Def].Radius, Orbit: catalog[o.Def].Layer == protocol.LayerOrbital}
			if !slices.Contains(out, s) { // several builders share a queue
				out = append(out, s)
			}
		}
	})
	return out
}

// buildCommands is the orders for sites, first to last. With appendIt (shift)
// they go behind what the builders are doing; without it they replace it.
func buildCommands(player protocol.PlayerID, builders []protocol.EntityID, def protocol.DefID, body protocol.BodyID, sites []buildSite, appendIt bool) []protocol.Command {
	var out []protocol.Command
	for _, s := range sites {
		if !s.OK {
			continue
		}
		cmd, ok := buildCommand(player, builders, def, body, s.Pos, appendIt || len(out) > 0)
		if !ok {
			return nil
		}
		cmd.Facing = s.facing
		out = append(out, cmd)
	}
	return out
}

// goodSites is how many of sites something can be built on.
func goodSites(sites []buildSite) int {
	n := 0
	for i := range sites {
		if sites[i].OK {
			n++
		}
	}
	return n
}

// buildDragText is the tag at the cursor while the button is held: what letting
// go does, and what is in the way. bad says that the second line is about that.
func buildDragText(name string, sites []buildSite, queue, metal bool) (title, note string, bad bool) {
	n, more := goodSites(sites), "drag on for a line"
	if metal {
		more = "drag on for all metal in a circle"
	}
	if len(sites) == 1 {
		switch {
		case n == 0:
			return name, "can't build here: " + sites[0].Reason, true
		case sites[0].Assist:
			return name, "let go to help build it", false
		case queue:
			return name, "let go to queue it, or " + more, false
		}
		return name, "let go to build, or " + more, false
	}
	title = fmt.Sprintf("%d × %s", n, name)
	if k := len(sites) - n; k > 0 {
		return title, fmt.Sprintf("%d %s blocked, left out", k, plural(k, "spot")), true
	}
	if queue {
		return title, "let go to queue them", false
	}
	return title, "let go to build them in order", false
}
