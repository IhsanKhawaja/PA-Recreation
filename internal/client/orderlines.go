package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Order lines (V2): where own units are going. Every order in a unit's
// OrderQueue becomes a marker on the surface at its destination, and the
// orders are chained, unit -> first destination -> second -> ..., by lines
// that follow the planet's curve just above the terrain. Everything is
// painted through the V1 decal helper (surfacedecal.go) into one batch.
//
// Build orders are left to V3 (holograms and the build chain); a build still
// moves the chain's start to its site, so a move queued after a build starts
// there.

const (
	orderArcStep      = 4.0  // max spacing between arc samples, planet units
	orderArcMaxPoints = 256  // per arc
	orderMinLeg       = 0.75 // a leg shorter than this gets no line (planet units)
	orderMarkerRadius = 3.5  // planet units
	orderMarkerN      = 20   // minimum samples per marker ring
	orderLinePx       = 1.6  // line width on screen, about
	orderLineMinW     = 0.35 // planet units
	orderMarkerPx     = 2.2  // marker ring width on screen, about
	orderMarkerMinW   = 0.5  // planet units
	orderHiddenEps    = 1e-6 // a target order whose Pos is the unit's own: target hidden or gone (fog, G7)
)

// Marker colors per order kind; lines use a darker shade (orderLineColor).
var (
	orderMoveColor   = rl.NewColor(110, 235, 120, 230)
	orderAttackColor = rl.NewColor(255, 90, 75, 230)
	orderFollowColor = rl.NewColor(95, 170, 255, 230)
	orderPatrolColor = rl.NewColor(255, 200, 60, 230) // G14

	orderSpecialColor = rl.NewColor(190, 130, 255, 230) // R3
	orderReclaimColor = rl.NewColor(80, 225, 205, 230)  // R6
	orderRepairColor  = rl.NewColor(130, 245, 110, 230)

	orderTeleportColor = rl.NewColor(150, 225, 255, 230)
)

// orderColor is the marker color of an order kind. ok is false for kinds V2
// draws nothing for (build: V3; none).
func orderColor(k protocol.OrderKind) (rl.Color, bool) {
	switch k {
	case protocol.OrderMove:
		return orderMoveColor, true
	case protocol.OrderAttack, protocol.OrderAttackMove, protocol.OrderEngage:
		return orderAttackColor, true
	case protocol.OrderFollow, protocol.OrderAssist, protocol.OrderLoad:
		return orderFollowColor, true
	case protocol.OrderPatrol:
		return orderPatrolColor, true
	case protocol.OrderRepair:
		return orderRepairColor, true
	case protocol.OrderReclaim:
		return orderReclaimColor, true
	case protocol.OrderSpecial:
		return orderSpecialColor, true
	case protocol.OrderTeleport, protocol.OrderUnload:
		return orderTeleportColor, true
	}
	return rl.Color{}, false
}

// orderLineColor is the slightly darker shade of a marker color used for lines.
func orderLineColor(c rl.Color) rl.Color {
	return rl.NewColor(uint8(float64(c.R)*0.75), uint8(float64(c.G)*0.75), uint8(float64(c.B)*0.75), c.A)
}

// orderLinesShown reports whether a unit's order lines are drawn in mode
// (Settings.Gameplay.OrderLines). Only own units ever get lines.
func orderLinesShown(mode string, own, selected bool) bool {
	if !own {
		return false
	}
	switch mode {
	case orderLinesOn:
		return true
	case orderLinesSelected:
		return selected
	}
	return false
}

// orderLeg is one link of a unit's order chain, planet-local on one body.
type orderLeg struct {
	from, to mathx.Vec3
	color    rl.Color // marker color; the line uses orderLineColor
	line     bool     // false: from and to (almost) coincide, marker only
	radius   float64  // > 0: a patrol circle of this radius around to (G14)
}

// hasTarget reports whether an order kind aims at a unit (Pos follows it).
func hasTarget(k protocol.OrderKind) bool {
	switch k {
	case protocol.OrderAttack, protocol.OrderAssist, protocol.OrderEngage, protocol.OrderFollow, protocol.OrderLoad:
		return true
	}
	return false
}

// orderChain appends the legs of a unit's order chain to dst. start is where
// the chain begins (the unit as drawn) and self its snapshot position, both
// planet-local on body. targetPos, if not nil, gives a target unit's drawn
// position (smoother than the snapshot Pos); ok false falls back to Pos.
//
// Several patrols at the end are a route, which a last line closes.
//
// Orders on another body end the chain (the sim gives target orders the
// target's body, or the unit's own when the target is hidden or gone).
// targetPos only reports targets drawn on body; otherwise the snapshot Pos
// is used. Build orders draw nothing (V3) but move the chain on to
// their site. A target order whose Pos is self is on a
// hidden or gone target (fog filtering): it is skipped entirely, never drawn
// as a line to the unit itself.
func orderChain(dst []orderLeg, start, self mathx.Vec3, body protocol.BodyID, q []protocol.OrderState,
	targetPos func(protocol.EntityID) (mathx.Vec3, bool)) []orderLeg {
	prev, through := start, false
	for _, o := range q {
		if o.Body != body || o.Kind == protocol.OrderTransfer {
			break
		}
		to := o.Pos
		if hasTarget(o.Kind) || o.Kind == protocol.OrderSpecial && o.Target != 0 {
			if o.Target == 0 || o.Pos.ApproxEq(self, orderHiddenEps) {
				continue
			}
			if targetPos != nil {
				if p, ok := targetPos(o.Target); ok {
					to = p
				}
			}
		}
		col, ok := orderColor(o.Kind)
		if !ok {
			if o.Kind == protocol.OrderBuild {
				prev = to
			}
			continue
		}
		leg := orderLeg{from: prev, to: to, color: col, line: prev.Dist(to) >= orderMinLeg && !through}
		through = o.Kind == protocol.OrderTeleport // the next one starts at the other end, not here
		if o.Kind == protocol.OrderPatrol || o.Radius > 0 && (o.Kind == protocol.OrderReclaim || o.Kind == protocol.OrderRepair || o.Kind == protocol.OrderAttack) {
			// G14: the circle, and a line to its center only from outside it
			// (a unit wandering inside would draw a line jumping around).
			leg.radius = o.Radius
			leg.line = leg.line && prev.Norm().AngleTo(to.Norm())*to.Len() > o.Radius
		}
		dst = append(dst, leg)
		prev = to
	}
	if i := routeStart(q); i >= 0 && q[i].Body == body && len(dst) > 0 && prev == q[len(q)-1].Pos { // a patrol route goes round
		dst = append(dst, orderLeg{from: prev, to: q[i].Pos, color: orderPatrolColor, line: true, radius: q[i].Radius})
	}
	return dst
}

// orderPart is the part of a unit's orders that is for one body, and where it begins there.
type orderPart struct {
	body  protocol.BodyID
	start mathx.Vec3 // planet-local
	q     []protocol.OrderState
}

// orderParts appends the parts of u's orders q to dst: here, from start, and behind every
// trip to another planet from where it comes out there. radius is a body's.
func orderParts(dst []orderPart, u *protocol.UnitState, start mathx.Vec3, q []protocol.OrderState, radius func(protocol.BodyID) float64) []orderPart {
	body := u.Body
	if travels(u) {
		body, start = u.Bound, u.BoundAt.Scale(radius(u.Bound))
	}
	for i, o := range q {
		if o.Kind != protocol.OrderTransfer {
			continue
		}
		dst = append(dst, orderPart{body, start, q[:i]})
		return orderParts(dst, &protocol.UnitState{Body: o.Body}, o.Pos.Norm().Scale(radius(o.Body)), q[i+1:], radius)
	}
	return append(dst, orderPart{body, start, q})
}

// arcPoints appends the samples of the great-circle arc from planet-local
// from to to: directions slerped, each projected onto the surface and lifted
// decalLift (projectPoint), so the line hugs the terrain and never cuts
// through the planet. The first and last samples are from and to projected.
// Without terrain (surf nil) the radius is interpolated instead.
func arcPoints(dst []mathx.Vec3, surf surfaceFunc, from, to mathx.Vec3) []mathx.Vec3 {
	return arcPointsEvery(dst, surf, from, to, orderArcStep)
}

// arcPointsEvery is arcPoints with samples at most step apart.
func arcPointsEvery(dst []mathx.Vec3, surf surfaceFunc, from, to mathx.Vec3, step float64) []mathx.Vec3 {
	return arcPointsN(dst, surf, from, to, arcPieces(from, to, step))
}

// arcPieces is how many pieces an arc has, none longer than step.
func arcPieces(from, to mathx.Vec3, step float64) int {
	n := int(math.Ceil(from.Norm().AngleTo(to.Norm()) * max(from.Len(), to.Len()) / step))
	return min(max(n, 1), orderArcMaxPoints-1)
}

// arcPointsN is arcPoints in n pieces.
func arcPointsN(dst []mathx.Vec3, surf surfaceFunc, from, to mathx.Vec3, n int) []mathx.Vec3 {
	a, b := from.Norm(), to.Norm()
	ra, rb := from.Len(), to.Len()
	for i := range n + 1 {
		t := float64(i) / float64(n)
		dir := a.Slerp(b, t)
		dst = append(dst, projectPoint(surf, dir.Scale(ra+(rb-ra)*t)))
	}
	return dst
}

// arcSide points from an arc's i-th point to the edge of its line, h away on the right.
func arcSide(pts []mathx.Vec3, i int, h float64) mathx.Vec3 {
	var dir mathx.Vec3
	switch p := pts[i]; i {
	case 0:
		dir = pts[1].Sub(p)
	case len(pts) - 1:
		dir = p.Sub(pts[i-1])
	default:
		dir = pts[i+1].Sub(pts[i-1])
	}
	return pts[i].Norm().Cross(dir).Norm().Scale(h)
}

// orderDrawn identifies a marker (from zero) or a line already in this
// frame's batch: a group moved together shares its destinations and every
// waypoint-to-waypoint leg, and each is drawn once.
type orderDrawn struct {
	from, to mathx.Vec3
	color    rl.Color
	radius   float64 // patrol circles (G14)
}

// orderLegs, orderPieces, orderSeen and orderPacked are reused every frame by
// addOrderLines (only one runs at a time).
var (
	orderLegs   []orderLeg
	orderPieces []orderPart
	orderSeen   = map[orderDrawn]struct{}{}
	orderPacked orderPacker
)

// firstTime records k in orderSeen and reports whether it was new.
func firstTime(k orderDrawn) bool {
	if _, ok := orderSeen[k]; ok {
		return false
	}
	orderSeen[k] = struct{}{}
	return true
}

// addOrderLines adds the order chains of own units that the OrderLines
// setting shows.
func (a *App) addOrderLines(b *decalCrowd, alpha float64, cam mathx.Vec3) {
	mode := a.settings.Gameplay.OrderLines
	if mode == orderLinesOff {
		return
	}
	clear(orderSeen)
	var body protocol.BodyID // of the unit whose chain is being built
	targetPos := func(id protocol.EntityID) (mathx.Vec3, bool) {
		i, ok := a.viewOf(id)
		if !ok || a.units[i].state.Body != body {
			return mathx.Vec3{}, false
		}
		v := &a.units[i]
		return v.ground.Sub(a.bodyPos(v.state.Body, alpha)), true
	}
	shown := func(i int) bool {
		v := &a.units[i]
		return len(v.state.OrderQueue) > 0 && (v.state.Body != 0 || travels(&v.state)) && orderLinesShown(mode, v.state.Owner == localPlayer, a.decals.picked[i])
	}
	many := 0
	for i := range a.units {
		if shown(i) {
			many++
		}
	}
	radius := a.bodyRadius
	crowd, packed := many >= orderCrowd, &orderPacked
	packed.reset()
	for i := range a.units {
		v := &a.units[i]
		if !shown(i) {
			continue
		}
		q := v.state.OrderQueue
		if crowd {
			q = ordersGiven(q)
		}
		orderPieces = orderParts(orderPieces[:0], &v.state, v.ground.Sub(a.bodyPos(v.state.Body, alpha)), q, radius)
		for _, part := range orderPieces {
			body = part.body
			origin := a.bodyPos(body, alpha)
			pm := a.meshOf(body)
			orderLegs = orderChain(orderLegs[:0], part.start, v.state.Pos, body, part.q, targetPos)
			for _, l := range orderLegs {
				d := cam.Dist(origin.Add(l.to))
				if l.line && firstTime(orderDrawn{from: l.from, to: l.to, color: l.color}) && !(crowd && packed.line(body, l)) {
					b.orderLine(pm, origin, cam, l.from, l.to, l.color, 1)
				}
				if !firstTime(orderDrawn{to: l.to, color: l.color, radius: l.radius}) || crowd && !packed.marker(l) {
					continue
				}
				w := decalWidth(d, orderMarkerPx, orderMarkerMinW)
				b.add(decalItem{pm: pm, origin: origin, from: l.to, radius: orderMarkerRadius, width: w, n: decalPointsAt(orderMarkerRadius+w/2, orderMarkerN, d), col: l.color})
				if l.radius > 0 {
					w := decalWidth(d, orderLinePx, orderLineMinW)
					b.add(decalItem{pm: pm, origin: origin, from: l.to, radius: l.radius, width: w, n: decalPoints(l.radius+w/2, 96), col: l.color})
				}
			}
		}
	}
	for i := range packed.packs {
		p := &packed.packs[i]
		from, to := p.leg()
		b.orderLine(a.meshOf(p.body), a.bodyPos(p.body, alpha), cam, from, to, p.color, p.n)
	}
}

// orderLine adds the line of one leg, for a camera at cam. One that n units share is
// wider.
func (b *decalCrowd) orderLine(pm *planetMesh, origin, cam, from, to mathx.Vec3, col rl.Color, n int) {
	wide := min(1+0.4*math.Log2(float64(n)), orderPackWide)
	near := min(cam.Dist(origin.Add(from)), cam.Dist(origin.Add(to)))
	step := arcStepAt(min(near, cam.Dist(origin.Add(from.Lerp(to, 0.5)))))
	b.add(decalItem{pm: pm, origin: origin, from: from, to: to, width: decalWidth(near, orderLinePx*wide, orderLineMinW*wide), step: step, col: orderLineColor(col)})
}
