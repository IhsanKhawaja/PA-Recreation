package client

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Formation lines (G15): the raylib side of formation.go.

// dropLine forgets the line being drawn; the right button has to come up
// before the next one.
func (in *inputState) dropLine() { in.line, in.rightHold = formationDrag{}, rightHold{} }

// canDrawLine reports whether a right-drag draws a line now: units on the body
// in view are selected and no other mode is waiting for a click.
func (a *App) canDrawLine() bool {
	in := &a.input
	switch in.mode() {
	case modeNone, modeMove, modeAttack:
	default:
		return false
	}
	return in.placing == "" && len(formationUnits(in.sel, a.curr.Units, a.catalog, a.focus, false)) > 0
}

// formationMode is the order the line will give: attack-move when that is
// armed, else a move.
func (a *App) formationMode() orderMode {
	if a.input.attackMode {
		return modeAttack
	}
	return modeMove
}

// updateFormation follows the cursor while the right button is held and gives
// the orders when it comes up.
func (a *App) updateFormation(shift bool) {
	in := &a.input
	l := &in.line
	if DemoLine != nil {
		a.holdDemoLine()
		return
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) {
		*l = formationDrag{on: in.rightHold.active && !in.dragging && a.canDrawLine()}
	}
	if !l.on {
		return
	}
	if !a.canDrawLine() || l.body != 0 && l.body != a.focus { // the units died, a key armed something else, or Tab went to another body
		*l = formationDrag{}
		return
	}
	if a.hover.ok && (l.body == 0 || l.body == a.hover.planet.body) {
		l.body = a.hover.planet.body
		l.add(a.hover.local)
	}
	if rl.IsMouseButtonDown(rl.MouseButtonRight) {
		l.shown = in.rightHold.dragged && l.body != 0
		return
	}
	// Up again. A press that never became a line is a right-click, given in handleInput.
	if l.shown {
		units, spots := a.formation(new(linePlan), shift, true)
		a.pending = append(a.pending, a.paced(formationCommands(localPlayer, units, spots, l.body, in.attackMode, shift))...)
		if len(spots) > 0 {
			a.lessonDid(didLine)
			if in.mode() != modeNone {
				in.orderGiven(shift)
			}
		}
	}
	*l = formationDrag{}
}

// formation is who goes where if the button comes up now (assign off: only
// where anyone goes). plan is what is known already of where that is.
func (a *App) formation(plan *linePlan, shift, assign bool) ([]formationUnit, []mathx.Vec3) {
	l := &a.input.line
	units := formationUnits(a.input.sel, a.curr.Units, a.catalog, l.body, shift)
	var g formationGround
	if pm := a.meshOf(l.body); pm != nil {
		g = formationGround{td: &pm.terrain, loc: pm.loc}
	}
	if plan.body != l.body {
		*plan = linePlan{body: l.body}
	}
	return units, plan.spots(l.pts, a.bodyRadius(l.body), units, g, assign)
}

// formationHint is the text beside the cursor while a line is drawn.
func (a *App) formationHint() string {
	n := len(formationUnits(a.input.sel, a.curr.Units, a.catalog, a.input.line.body, false))
	what := "MOVE"
	if a.input.attackMode {
		what = "ATTACK-MOVE"
	}
	return fmt.Sprintf("%s in line: %d %s (left click cancels)", what, n, plural(n, "unit"))
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// addFormation adds the line being drawn and every unit's spot.
func (a *App) addFormation(b *decalCrowd, alpha float64, cam mathx.Vec3, shift bool) {
	l := &a.input.line
	if !l.shown {
		return
	}
	pm := a.meshOf(l.body)
	origin := a.bodyPos(l.body, alpha)
	col := modeColor(a.formationMode())
	for i, p := range l.pts {
		if i == 0 || p.Dist(l.pts[i-1]) < 0.05 {
			continue
		}
		d := cam.Dist(origin.Add(p))
		b.add(decalItem{pm: pm, origin: origin, from: l.pts[i-1], to: p, width: decalWidth(d, orderLinePx*2, orderLineMinW*2), step: arcStepAt(d), col: col})
	}
	_, spots := a.formation(&a.decals.line, shift, false)
	for _, p := range spots {
		d := cam.Dist(origin.Add(p))
		w := decalWidth(d, orderMarkerPx, orderMarkerMinW)
		b.add(decalItem{pm: pm, origin: origin, from: p, radius: formationMarkR, width: w, n: decalPointsAt(formationMarkR+w/2, 12, d), col: col})
	}
}

const formationMarkR = 1.8 // radius of the mark on a unit's spot, world units

// DemoLine is a line held mid-drag for a -demo-stage screenshot or a timed run
// (cmd/game), as points on the home planet, planet-local.
var DemoLine []mathx.Vec3

func (a *App) holdDemoLine() {
	l := &a.input.line
	if l.on {
		return
	}
	l.on, l.shown, l.body = true, true, protocol.BodyID(1)
	a.input.sel = nil
	for _, u := range a.curr.Units {
		if u.Owner == localPlayer && u.Def != "commander" && a.catalog[u.Def].Kind == protocol.DefUnit {
			a.input.sel = append(a.input.sel, u.ID)
		}
	}
	for _, p := range DemoLine {
		l.add(p)
	}
}

// LineOrders prepares the orders that drawing a line gives on td's body, for
// staged scenes and tests (cmd/game): called with a player's units, it
// spreads all the mobile ones but the commander along line.
func LineOrders(defs []protocol.DefInfo, td protocol.TerrainData) func(player protocol.PlayerID, units []protocol.UnitState, line []mathx.Vec3, attack bool) []protocol.Command {
	catalog := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range defs {
		catalog[d.ID] = d
	}
	g := formationGround{td: &td, loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)}
	return func(player protocol.PlayerID, units []protocol.UnitState, line []mathx.Vec3, attack bool) []protocol.Command {
		var sel selection
		for _, u := range units {
			if u.Owner == player && u.Def != "commander" {
				sel = append(sel, u.ID)
			}
		}
		us := formationUnits(sel, units, catalog, td.Body, false)
		return formationCommands(player, us, formationSpots(line, td.Radius, us, g, true), td.Body, attack, false)
	}
}
