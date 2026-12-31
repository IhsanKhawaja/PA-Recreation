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
// number alone selects it, twice in a row goes there, and Control, Shift and the
// number adds the selection to it. Shift and a number saves the view as that spot,
// Alt and the number goes back to it (all but the adding: Ihsan's choice).
// macOS may keep Control and a number for its desktops, so Command does the same.
// To add, Control is the one to use there: Command, Shift and 3 to 5 take pictures
// of the screen.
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

	tap   int // the group whose number was the last such key, from 1; 0 = another key was
	tapAt float64
}

// markTwice is the longest time between two presses of a group's number that
// go there, in seconds.
const markTwice = 0.4

// twice notes a press of slot's number that selected its group, and reports
// whether it is the second in a row.
func (m *bookmarks) twice(slot int, now float64) bool {
	is := m.tap == slot+1 && now-m.tapAt <= markTwice
	m.tap, m.tapAt = slot+1, now
	return is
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
	markAddGroup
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
	case control && shift:
		return markAddGroup, slot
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
	if kind != markSelect || !ok {
		a.marks.tap = 0
	} else if a.marks.twice(slot, rl.GetTime()) {
		if ok = a.goToGroup(slot); !ok {
			note = fmt.Sprintf("Group %d is between planets", (slot+1)%markSlots)
		}
	}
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
		if s := m.spots[slot]; !s.system && bodyGone(a.curr, s.body) {
			m.spots[slot] = camSpot{}
			return fmt.Sprintf("View %d was on %s, which is gone", name, bodyLabel(s.body, a.curr)), false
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
	case markAddGroup:
		if len(a.input.sel) == 0 {
			return "Select units first, then add them", false
		}
		g := m.groups[slot].prune(a.curr.Units, localPlayer)
		had := len(g)
		g = g.set(a.input.sel, true)
		m.groups[slot] = g
		a.lessonDid(didSaveGroup)
		if n := len(g) - had; n > 0 {
			return fmt.Sprintf("Group %d: %d added, now %s", name, n, countOf(len(g), g, a.curr.Units, a.catalog)), true
		}
		return fmt.Sprintf("Group %d has them already", name), true
	case markSelect:
		if m.groups[slot] == nil {
			return fmt.Sprintf("No group %d yet: %s+%d saves one", name, controlName(), name), false
		}
		m.groups[slot] = m.groups[slot].prune(a.curr.Units, localPlayer) // who has died is out of it
		if len(m.groups[slot]) == 0 {
			m.groups[slot] = selection{} // not nil: there was one, however often they press the key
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
	a.stopCamera()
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

// goToGroup turns the camera to group slot, where most of it is. False if all of it is between two planets.
func (a *App) goToGroup(slot int) bool {
	body, pos, ok := thickOf(a.marks.groups[slot], a.curr.Units)
	if !ok {
		return false
	}
	a.jumpTo(body, pos)
	return true
}

// groupNear is how close together units are to count as one crowd, world units.
const groupNear = 80.0

// thickOf is the middle of the biggest crowd among sel: one that is strung out
// or split in two has nobody in the middle of all.
func thickOf(sel selection, units []protocol.UnitState) (body protocol.BodyID, mid mathx.Vec3, ok bool) {
	var on []*protocol.UnitState
	forSelected(sel, units, func(u *protocol.UnitState) {
		if u.Body != 0 {
			on = append(on, u)
		}
	})
	most := 0
	for _, u := range on {
		n, sum := 0, mathx.Vec3{}
		for _, v := range on {
			if v.Body == u.Body && v.Pos.Dist(u.Pos) < groupNear {
				n, sum = n+1, sum.Add(v.Pos)
			}
		}
		if n > most {
			most, body, mid, ok = n, u.Body, sum.Scale(1/float64(n)), true
		}
	}
	return body, mid, ok
}

// jumpTo puts the camera over planet-local pos on body, as high above the ground
// there as it is above the ground in view now. The distance alone wouldn't do: it
// counts from the planet's middle, so a plateau would come closer than a beach, and
// a moon closer than the home planet.
func (a *App) jumpTo(body protocol.BodyID, pos mathx.Vec3) {
	if bodyGone(a.curr, body) {
		return
	}
	a.flight.land(&a.cam)
	a.stopCamera()
	space := a.sys.on // which has no height over a place: the planet comes up as after zooming in on it
	a.leaveSystemView()
	want := a.eyeHeight()
	if a.kept.dist == a.cam.Dist { // nobody has zoomed since the last jump, which may not have got there
		want = a.kept.want
	}
	if body != a.focus {
		a.setFocus(body)
		td, _ := a.terrainOf(body)
		a.cam.TiltFar = tiltFarDist(td, a.cam.Radius)
	}
	a.lookAt(pos)
	if space {
		return
	}
	lo, hi := a.cam.MinDist, a.cam.MaxDist
	if a.homeOrbitRadius() > 0 {
		hi = math.Min(hi, 0.99*planetEnterZoom*a.cam.Radius) // farther out is the system view
	}
	for range 40 { // the higher, the farther, but by way of the tilt and the hills around
		a.cam.Dist = (lo + hi) / 2
		if a.eyeHeight() < want {
			lo = a.cam.Dist
		} else {
			hi = a.cam.Dist
		}
	}
	a.cam.Dist = hi
	a.kept = keptHeight{dist: hi, want: want}
}

// keptHeight is the height that jumps keep, and the distance the last one ended at.
type keptHeight struct{ dist, want float64 }

// eyeHeight is how high the camera is above the ground, or the sea, in the middle
// of the view.
func (a *App) eyeHeight() float64 {
	g := a.cam.Radius
	if h, ok := a.ground(a.focus, mvec(a.cam.Dir)); ok {
		td, _ := a.terrainOf(a.focus)
		g = math.Max(h, td.SeaLevel)
	}
	return float64(rl.Vector3Distance(a.overGround(a.cam.Camera3D()).Position, a.cam.Target)) - g
}

// lookAt puts the camera over planet-local pos of the body in view.
func (a *App) lookAt(pos mathx.Vec3) {
	a.cam.Dir = vec(pos.Norm())
	a.cam.orthonormalize()
}

// resetView is the way back from anywhere: over the commander, north up, as
// close as when it landed. A selection stays; with none it selects the commander.
func (a *App) resetView() {
	a.marks.end = 0 // what the last number key did is over
	a.stopCamera()
	if a.curr.Landing.On {
		a.focusZone()
		a.cam.Upright()
		return
	}
	a.leaveSystemView()
	if u, ok := findCommander(a.curr, localPlayer); ok { // else, dead or between planets: only upright
		if u.Body != a.focus {
			a.setFocus(u.Body)
		}
		a.lookAt(u.Pos)
		if len(a.input.sel) == 0 && !spectating(a.curr, localPlayer) {
			a.input.sel = selection{u.ID}
		}
	}
	a.cam.Upright()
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
	col := visorGood
	if a.marks.bad {
		col = visorWarn
	}
	tint := rl.Fade(rl.White, float32(min(1, left/0.4)))
	size := visorSize(24)
	w := float64(measureText(a.marks.note, size)) + px(56)
	r := boxAt(math.Round((float64(rl.GetScreenWidth())-w)/2), px(116)+a.tilesDown(), math.Round(w), px(46)) // clear of a warning under the metal bar
	visorNote(r, tint)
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
