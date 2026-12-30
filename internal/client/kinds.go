package client

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// The kinds in a selection. With several, Tab goes from one to the next, as in
// StarCraft: its box lights up, and what it builds is on the panel. For one that
// builds nothing the build menu closes, and letters are orders again. Orders still
// go to everybody selected. Shift + Tab goes back. With one kind, or with Control
// (or Command), Tab goes to the next planet.

// selects reports whether a unit of kind is in sel.
func selects(sel selection, units []protocol.UnitState, kind protocol.DefID) (yes bool) {
	forSelected(sel, units, func(u *protocol.UnitState) { yes = yes || u.Def == kind })
	return yes
}

// kindAfter is the kind that comes step places after the shown one in groups.
func kindAfter(groups []selGroup, shown, step int) protocol.DefID {
	n := len(groups)
	return groups[((max(shown, 0)+step)%n+n)%n].def.ID
}

// shownKind is which of the selection's kinds the panel is about: the one that
// the player picked, else the first (which is what builds, if anything does). -1
// for none.
func (in *inputState) shownKind() int {
	if i := slices.IndexFunc(in.selGroups, func(g selGroup) bool { return g.def.ID == in.kind }); i >= 0 {
		return i
	}
	return min(len(in.selGroups), 1) - 1
}

// panelOfKind closes the panels that aren't about the kind the player picked.
func (in *inputState) panelOfKind(units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) {
	if in.kind == "" || !selects(in.sel, units, in.kind) {
		in.kind = "" // or it would be picked again the next time it is selected
		return
	}
	d := catalog[in.kind]
	if d.Kind == protocol.DefStructure || len(d.Builds) == 0 {
		in.menuOpen, in.tab = false, -1
	}
	if (d.Kind != protocol.DefStructure || len(d.Builds) == 0) && len(in.roles.factories) > 0 {
		in.roles.factories, in.roles.factoryMenu, in.roles.queue, in.roles.fronts = nil, nil, nil, nil
	}
}

// nextKind goes on to the next kind in the selection, or back to the one before.
// False if there is only one, or none.
func (a *App) nextKind(back bool) bool {
	in := &a.input
	if a.sys.on || a.curr.Landing.On || spectating(a.curr, localPlayer) || in.del.open() {
		return false
	}
	in.selGroups = selectionGroups(in.sel, a.curr.Units, a.catalog)
	if len(in.selGroups) < 2 {
		return false
	}
	step := 1
	if back {
		step = -1
	}
	in.kind = kindAfter(in.selGroups, in.shownKind(), step)
	if in.placing != "" && !slices.Contains(a.catalog[in.kind].Builds, in.placing) {
		in.placing = ""
	}
	a.play(sfxClick, 1)
	return true
}

// goToUnits turns the camera to where most of g's units are.
func (a *App) goToUnits(g selGroup) {
	if body, pos, ok := thickOf(g.ids, a.curr.Units); ok {
		a.jumpTo(body, pos)
	}
}

// holdPosition tells the selected units to stay where they are.
func (a *App) holdPosition() {
	in := &a.input
	in.setMode(modeNone)
	ids := mobileUnits(in.sel, a.curr.Units, a.catalog, nil)
	if len(ids) == 0 {
		return
	}
	a.pending = append(a.pending, protocol.Command{Player: localPlayer, Kind: protocol.CmdHold, Units: ids})
	a.marks.note, a.marks.bad, a.marks.end = "Holding position: "+countOf(len(ids), ids, a.curr.Units, a.catalog), false, rl.GetTime()+markNoteLife
}
