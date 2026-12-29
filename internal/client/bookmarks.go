package client

import (
	"fmt"
	"math"
	"runtime"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The number row, 1 to 0: unit groups and camera spots, as in Planetary
// Annihilation. Control and a number saves the selection as that group, the
// number alone selects it. Shift and a number saves the view as that spot, Alt
// and the number goes back to it. macOS may keep Control and a number for its
// desktops, so Command does the same.
//
// Both are this player's own view of the match: the simulation and the other
// players never hear of them, and they are gone when the next match starts.

const markSlots = 10

type bookmarks struct {
	groups [markSlots]selection
	spots  [markSlots]camSpot
	note   string // what the last key did, on screen until noteEnd
	bad    bool   // ... it couldn't
	end    float64
}

// camSpot is a saved view: on a planet, or of the solar system.
type camSpot struct {
	saved   bool
	system  bool
	body    protocol.BodyID // the body it hangs over; not used in the system view
	dir, up rl.Vector3
	target  rl.Vector3 // system view only: a planet moves, and the view with it
	dist    float64
}

type markKind uint8

const (
	markNone markKind = iota
	markSelect
	markSaveGroup
	markSaveSpot
	markGoSpot
)

// markOf is what number key k does with these keys down, and in which slot
// (1 is 0, 0 is 9).
func markOf(k int32, control, shift, alt bool) (kind markKind, slot int) {
	if k < rl.KeyZero || k > rl.KeyNine {
		return markNone, 0
	}
	slot = int(k-rl.KeyOne+markSlots) % markSlots
	switch {
	case control:
		return markSaveGroup, slot
	case alt:
		return markGoSpot, slot
	case shift:
		return markSaveSpot, slot
	}
	return markSelect, slot
}

func eitherDown(keys ...int32) bool { return slices.ContainsFunc(keys, rl.IsKeyDown) }

// numberKey handles k if it is one of the number row's, and reports whether it was.
func (a *App) numberKey(k int32) bool {
	if a.menuOn() || a.pause.open() || a.textFocus() {
		return false
	}
	kind, slot := markOf(k, eitherDown(rl.KeyLeftControl, rl.KeyRightControl, rl.KeyLeftSuper, rl.KeyRightSuper),
		shiftDown(), eitherDown(rl.KeyLeftAlt, rl.KeyRightAlt))
	if kind == markNone || kind == markSelect && len(a.keys.ActionsFor(k)) > 0 { // the player has given it another job
		return false
	}
	note, ok := a.mark(kind, slot)
	if note != "" {
		a.marks.note, a.marks.bad, a.marks.end = note, !ok, rl.GetTime()+markNoteLife
		a.play(sfxClick, 1)
	}
	return true
}

// mark does kind with slot, and says what came of it.
func (a *App) mark(kind markKind, slot int) (note string, ok bool) {
	m, name := &a.marks, (slot+1)%markSlots
	switch kind {
	case markSaveSpot:
		m.spots[slot] = a.spot()
		a.lessonDid(didSaveSpot)
		return fmt.Sprintf("View %d saved", name), true
	case markGoSpot:
		if !m.spots[slot].saved {
			return fmt.Sprintf("No view %d yet: Shift+%d saves one", name, name), false
		}
		a.lessonJump(m.spots[slot])
		a.goTo(m.spots[slot])
		return fmt.Sprintf("View %d", name), true
	}
	if a.curr.Landing.On || spectating(a.curr, localPlayer) || a.input.del.open() { // nothing to select, or a question to answer first
		return "", false
	}
	switch kind {
	case markSaveGroup:
		if len(a.input.sel) == 0 {
			return "Select units first, then save them", false
		}
		m.groups[slot] = slices.Clone(a.input.sel)
		a.lessonDid(didSaveGroup)
		return fmt.Sprintf("Group %d saved: %s", name, countOf(len(a.input.sel), a.input.sel, a.curr.Units, a.catalog)), true
	case markSelect:
		if len(m.groups[slot]) == 0 {
			return fmt.Sprintf("No group %d yet: %s+%d saves one", name, controlName(), name), false
		}
		m.groups[slot] = m.groups[slot].prune(a.curr.Units, localPlayer) // who has died is out of it
		if len(m.groups[slot]) == 0 {
			return fmt.Sprintf("Nobody is left of group %d", name), false
		}
		in := &a.input
		in.sel = slices.Clone(m.groups[slot])
		in.placing, in.dragging = "", false // what was armed was for the others
		in.setMode(modeNone)
		a.lessonDid(didPickGroup)
		return fmt.Sprintf("Group %d: %s", name, countOf(len(in.sel), in.sel, a.curr.Units, a.catalog)), true
	}
	return "", false
}

// countOf is "12 units" or, with buildings among them, "3 selected".
func countOf(n int, sel selection, units []protocol.UnitState, catalog map[protocol.DefID]protocol.DefInfo) string {
	if len(mobileUnits(sel, units, catalog, nil)) == n {
		return fmt.Sprintf("%d %s", n, plural(n, "unit"))
	}
	return fmt.Sprintf("%d selected", n)
}

// spot is the view as it is now.
func (a *App) spot() camSpot {
	if a.sys.on {
		c := &a.sys.cam
		return camSpot{saved: true, system: true, dir: c.Dir, up: c.Up, target: c.Target, dist: c.Dist}
	}
	return camSpot{saved: true, body: a.focus, dir: a.cam.Dir, up: a.cam.Up, dist: a.cam.Dist}
}

// goTo brings the view of s back.
func (a *App) goTo(s camSpot) {
	if s.system {
		if !a.sys.on {
			a.setSystemView(true)
		}
		c := &a.sys.cam
		c.Dir, c.Up, c.Target, c.Dist = s.dir, s.up, s.target, s.dist
		return
	}
	a.leaveSystemView()
	if s.body != a.focus {
		a.setFocus(s.body)
	}
	a.cam.Dir, a.cam.Up = s.dir, s.up
	a.cam.Dist = mathx.Clamp(s.dist, a.cam.MinDist, a.cam.MaxDist)
}

// northUp reports whether the planet camera keeps north up (Settings >
// General). Screenshots and timed runs hold their own view.
func (a *App) northUp() bool {
	return a.settings.General.NorthUp && a.cfg.ScreenshotPath == "" && a.cfg.Perf == nil
}

// lookAt puts the camera over planet-local pos of the body in view.
func (a *App) lookAt(pos mathx.Vec3) {
	a.cam.Dir = vec(pos.Norm())
	a.cam.orthonormalize()
	if a.northUp() {
		a.cam.Level(math.Inf(1))
	}
}

// resetView is the way back from anywhere: over the commander, north up, as
// close as when it landed. The selection stays.
func (a *App) resetView() {
	a.marks.end = 0 // what the last number key did is over
	if a.curr.Landing.On {
		a.focusZone()
		a.cam.Level(math.Inf(1))
		return
	}
	a.leaveSystemView()
	if u, ok := findCommander(a.curr, localPlayer); ok { // else, dead or between planets: only upright
		if u.Body != a.focus {
			a.setFocus(u.Body)
		}
		a.lookAt(u.Pos)
	}
	a.cam.Level(math.Inf(1))
	a.cam.TiltOff = 0
	a.cam.Dist = mathx.Clamp(landingView*a.bodyRadius(a.focus), a.cam.MinDist, a.cam.MaxDist)
}

const markNoteLife = 1.6 // seconds

// drawMarkNote says what the last number key did, under the resource bars.
func (a *App) drawMarkNote() {
	left := a.marks.end - rl.GetTime()
	if a.marks.note == "" || left <= 0 {
		return
	}
	col := armorGood
	if a.marks.bad {
		col = armorWarn
	}
	tint := rl.Fade(rl.White, float32(min(1, left/0.4)))
	size := armorSize(24)
	w := float64(measureText(a.marks.note, size)) + px(56)
	r := boxAt(math.Round((float64(rl.GetScreenWidth())-w)/2), px(92), math.Round(w), px(46))
	armorPlate(r, shapeCut, paintDark, 12, 10, tint)
	col.A = tint.A
	textMid(faceBold, a.marks.note, int32((r.Min.X+r.Max.X)/2), int32((r.Min.Y+r.Max.Y)/2)-size*47/100, size, col)
}

// controlName and altName are what this computer's keyboard calls them.
func controlName() string {
	if runtime.GOOS == "darwin" {
		return "Cmd" // Ctrl works as well, unless macOS keeps it for itself
	}
	return "Ctrl"
}

func altName() string {
	if runtime.GOOS == "darwin" {
		return "Option"
	}
	return "Alt"
}
