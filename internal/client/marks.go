package client

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What is painted on the ground for the selection: the order lines, the rings,
// the outline of what the army sees and the formation line. For a big army
// they take a while to work out, so that is done on other cores (startMarks)
// while the main thread draws the ground and the units, and they are ready, or
// nearly, when it gets to them.

// markWork is one frame's marks. Between startMarks and finishMarks it
// belongs to the goroutine that works them out, and nothing changes the units,
// the snapshot, the selection or the camera.
type markWork struct {
	crowd  decalCrowd // two parts: the selection's marks, then the formation line
	on     bool
	done   chan struct{}
	picked []bool // by index in App.units: selected
	shown  []bool // the same with the box being dragged; often picked itself
	drag   []bool // shown's own memory
	line   linePlan
}

// among reports for each unit whether s has it. Both are in ID order.
func (s selection) among(units []unitView, out []bool) []bool {
	out = out[:0]
	j := 0
	for i := range units {
		id := units[i].state.ID
		for j < len(s) && s[j] < id {
			j++
		}
		out = append(out, j < len(s) && s[j] == id)
	}
	return out
}

// pickUnits notes which of this frame's units are selected.
func (a *App) pickUnits() {
	m, in := &a.decals, &a.input
	m.picked = in.sel.among(a.units, m.picked)
	m.shown = m.picked
	if in.previewOn {
		m.drag = in.preview.among(a.units, m.drag)
		m.shown = m.drag
	}
}

// startMarks begins this frame's marks. finishMarks has to follow.
func (a *App) startMarks(alpha float64) {
	m, in := &a.decals, &a.input
	if len(in.shownSel()) == 0 && len(in.sel) == 0 && a.settings.Gameplay.OrderLines != orderLinesOn {
		return
	}
	if m.done == nil {
		m.done = make(chan struct{}, 1)
	}
	m.on = true
	cam, shift := a.camView().Pos, shiftDown()
	go func() {
		a.gatherMarks(alpha, cam, shift)
		m.crowd.build(cam)
		m.done <- struct{}{}
	}()
}

// gatherMarks lists the marks in the order they are drawn in. It runs beside
// the main thread, so it may only read what markWork says stands still, and
// call no raylib.
func (a *App) gatherMarks(alpha float64, cam mathx.Vec3, shift bool) {
	c := &a.decals.crowd
	c.reset()
	a.addOrderLines(c, alpha, cam)
	if len(a.input.shownSel()) > 0 {
		a.addSelectionRings(c, alpha, cam)
		a.addVisionOutline(c, alpha, cam)
	}
	c.cut()
	if len(a.input.sel) > 0 {
		a.addFormation(c, alpha, cam, shift)
	}
}

// finishMarks waits for the marks and hands them to the graphics card. It
// reports whether there are any.
func (a *App) finishMarks() bool {
	m := &a.decals
	if !m.on {
		return false
	}
	<-m.done
	m.on = false
	m.crowd.upload()
	return true
}
