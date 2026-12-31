package client

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Selecting by what units are, on Planetary Annihilation's keys: F the idle
// fabricators, Alt + C the commander (twice: go there), and with Shift F1 all
// factories, F2 the idle ones, F3 the whole army, and F4, F5, F6 what is on
// land, in the air and on water. Control as well: only what is on the screen. F2
// alone is the whole army too, as in StarCraft II, unless Settings gives it to
// something else.
//
// Only F can be moved in Settings (ActIdleBuilders). No build list has an F of its
// own; a letter that one has comes first there.

type pickKind uint8

const (
	pickNone pickKind = iota
	pickCommander
	pickIdleBuilders
	pickFactories
	pickIdleFactories
	pickArmy
	pickLand
	pickAir
	pickNaval
)

// pickNames is what the note says of each, for one and for several.
var pickNames = [...][2]string{
	pickCommander: {"commander", "commanders"}, pickIdleBuilders: {"idle fabricator", "idle fabricators"},
	pickFactories: {"factory", "factories"}, pickIdleFactories: {"idle factory", "idle factories"},
	pickArmy: {"combat unit", "combat units"}, pickLand: {"land combat unit", "land combat units"},
	pickAir: {"combat aircraft", "combat aircraft"}, pickNaval: {"warship", "warships"},
}

// pickOf is what key k selects with these keys down.
func pickOf(k int32, shift, alt bool) pickKind {
	switch {
	case alt && !shift && k == rl.KeyC:
		return pickCommander
	case !shift && !alt && k == rl.KeyF2:
		return pickArmy
	case shift && !alt && k >= rl.KeyF1 && k <= rl.KeyF6:
		return pickFactories + pickKind(k-rl.KeyF1)
	}
	return pickNone
}

// picks reports whether kind selects u, one of the player's own.
func (kind pickKind) picks(u *protocol.UnitState, d protocol.DefInfo) bool {
	factory := d.Kind == protocol.DefStructure && len(d.Builds) > 0 && d.Magazine == 0
	builder := d.Kind == protocol.DefUnit && d.BuildRate > 0
	fighter := d.Kind == protocol.DefUnit && d.WeaponRange > 0 && !builder && d.Lifetime == 0
	switch kind {
	case pickCommander:
		return builder && d.SpecialRange > 0
	case pickIdleBuilders:
		return builder && d.SpecialRange <= 0 && u.Orders == 0 && u.Built >= 1 && u.Bound == 0
	case pickFactories:
		return factory
	case pickIdleFactories:
		return factory && len(u.Queue) == 0
	case pickArmy:
		return fighter
	case pickLand:
		return fighter && d.Layer == protocol.LayerLand
	case pickAir:
		return fighter && d.Layer == protocol.LayerAir
	case pickNaval:
		return fighter && d.Layer == protocol.LayerNaval
	}
	return false
}

// pickAll is every unit of player's that kind selects.
func pickAll(kind pickKind, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo, player protocol.PlayerID) selection {
	var out selection
	for i := range units {
		if u := &units[i]; u.Owner == player && u.Aboard == 0 && kind.picks(u, catalog[u.Def]) {
			out = append(out, u.ID)
		}
	}
	return out
}

// shownOf leaves those of sel that are on the screen.
func shownOf(sel selection, units []projectedUnit, viewport screenRect) selection {
	var out selection
	for _, u := range units {
		if _, in := slices.BinarySearch(sel, u.ID); in && u.Visible && viewport.contains(u.Screen) {
			out = append(out, u.ID)
		}
	}
	slices.Sort(out)
	return out
}

// armyKey handles k if it is one of these keys, and reports whether it was.
func (a *App) armyKey(k int32) bool {
	if a.menuOn() || a.pause.open() || a.textFocus() {
		return false
	}
	kind := pickOf(k, shiftDown(), eitherDown(rl.KeyLeftAlt, rl.KeyRightAlt))
	if k == rl.KeyF2 && !shiftDown() && len(a.keys.ActionsFor(k)) > 0 {
		return false
	}
	if kind == pickNone || a.curr.Landing.On || spectating(a.curr, localPlayer) || a.input.del.open() {
		return false
	}
	a.pick(kind, ctrlDown())
	return true
}

// pick selects what kind stands for. Idle fabricators are those on the screen
// where there are any, as in PA, else all of them, with the camera at the first.
func (a *App) pick(kind pickKind, screen bool) {
	in := &a.input
	all := pickAll(kind, a.curr.Units, a.catalog, localPlayer)
	view := screenRect{Max: screenPt{float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight())}}
	var here selection
	if !a.sys.on {
		here = shownOf(all, in.projected, view)
	}
	sel, jump := all, kind == pickCommander && len(all) > 0 && slices.Equal(in.sel, all)
	if screen || kind == pickIdleBuilders && len(here) > 0 {
		sel = here
	} else if kind == pickIdleBuilders {
		jump = len(all) > 0
	}
	name := pickNames[kind][1]
	if len(sel) == 1 {
		name = pickNames[kind][0]
	}
	m := &a.marks
	m.bad, m.end = len(sel) == 0, rl.GetTime()+markNoteLife
	a.play(sfxClick, 1)
	if len(sel) == 0 {
		m.note = "No " + name
		return
	}
	m.note = "Selected: " + fmt.Sprintf("%d %s", len(sel), name)
	in.sel = slices.Clone(sel)
	in.placing, in.dragging = "", false // what was armed was for the others
	in.setMode(modeNone)
	if u := unitWith(a.curr.Units, sel[0]); jump && u != nil && u.Body != 0 {
		a.jumpTo(u.Body, u.Pos)
		a.track(sel)
	}
}
