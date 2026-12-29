package client

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The App's side of the tutorial (tutorial.go): starting, leaving and coming
// back to a lesson, and telling it what the player does.

// tutorial is the App's part of it.
type tutorial struct {
	on    bool       // a lesson is being played now
	run   *lessonRun // that lesson, or one the player has left and can go on with
	view  lessonView
	next  move    // for the step at hand
	other float64 // seconds that another one has been due

	last  mathx.Vec3 // where the camera hung last frame,
	lastB protocol.BodyID
	panel lessonPanel // where things are on the screen (tutorialdraw.go)
	age   float64     // seconds since the step or the state changed, for the drawing
	shown int         // the step that is for
	state runState

	list lessonList // the menu's (tutorialmenu.go)
}

// moveLasts is how long another move must be due before it shows, in seconds.
const moveLasts = 0.18

// saveDone adds the lesson to what the settings file keeps.
func (a *App) saveDone(id string) {
	if !slices.Contains(a.settings.Tutorial.Done, id) {
		a.changeSettings(func(s *Settings) { s.Tutorial.Done = append(s.Tutorial.Done, id) })
	}
}

// startLesson plays lesson n from its beginning, or goes on with it if the
// player had left it.
func (a *App) startLesson(n int, again bool) {
	if a.cfg.Lesson == nil || n < 0 || n >= len(lessons) {
		return
	}
	a.answerOffer()
	t := &a.tut
	same := t.on // the same planet: nothing to load
	if t.run == nil || t.run.n != n || t.run.state != runOn || again {
		t.run = newLessonRun(n, a.cfg.Lesson(lessons[n].id))
	}
	if same {
		a.begin(t.run.match.Sim)
	} else {
		a.loadGame(t.run.match.Sim, t.run.match.Terrain)
		a.menu.reset(mmOff)
		a.resetMenuView()
	}
	a.anim.reset()
	t.on, t.shown, t.age = true, -1, 0
	a.marks = t.run.marks
	a.marks.end = 0
	a.resetView()
	if !a.curr.Landing.On && lessons[n].id != "camera" {
		a.FocusOwnCommander(true)
	}
	t.last, t.lastB = mvec(a.cam.Dir), a.focus
	a.updateFog(true)
}

// parkLesson leaves the lesson; startLesson goes on with it.
func (a *App) parkLesson() {
	t := &a.tut
	t.on = false
	if t.run != nil {
		t.run.marks = a.marks
		if t.run.state != runOn {
			t.run = nil
		}
	}
	t.panel = lessonPanel{}
}

// lessonDid tells the lesson about something the match doesn't show.
func (a *App) lessonDid(d lessonDid) {
	if a.tut.on {
		a.tut.run.tally.did[d]++
	}
}

// lessonJump is lessonDid for a jump to a saved view, given before it happens.
func (a *App) lessonJump(to camSpot) {
	if !a.tut.on {
		return
	}
	d := math.Pi
	if !to.system && !a.sys.on && to.body == a.focus {
		d = mvec(to.dir).AngleTo(mvec(a.cam.Dir))
	}
	a.tut.run.tally.jumped = max(a.tut.run.tally.jumped, d)
	a.lessonDid(didGoSpot)
}

// lessonView is what the lesson sees this frame.
func (a *App) lessonView() *lessonView {
	t := &a.tut
	mouse := mousePt()
	v := &t.view
	*v = lessonView{curr: &a.curr, catalog: a.catalog, terrain: a.terrain, spots: t.run.match.Spots, keys: a.keys, marks: &a.marks,
		sel: a.input.sel, placing: a.input.placing, mode: a.input.mode(), home: t.run.home,
		focus: a.focus, system: a.sys.on, dir: mvec(a.cam.Dir), dist: a.cam.Dist / math.Max(a.cam.Radius, 1),
		gauge: hitRow(resourceBarRects(float64(rl.GetScreenWidth())), mouse), tally: t.run.tally}
	v.visible = func(body protocol.BodyID, pos mathx.Vec3) bool {
		p, ok := a.lessonPlace(body, pos)
		return ok && !a.input.onPanel(p)
	}
	v.surface = func(body protocol.BodyID, pos mathx.Vec3) mathx.Vec3 { return projectPoint(a.surfaceOf(body), pos) }
	v.fits = a.lessonFits
	return v
}

// lessonFits is whether def can stand at pos without taking a metal spot.
func (a *App) lessonFits(def protocol.DefID, body protocol.BodyID, pos mathx.Vec3) (mathx.Vec3, bool) {
	pm := a.meshOf(body)
	if pm == nil {
		return pos, false
	}
	info := a.catalog[def]
	env := placeEnv{td: &pm.terrain, loc: pm.loc, surface: pm.surface, ghosts: a.curr.Ghosts}
	p := env.place(info, projectPoint(a.surfaceOf(body), pos), body, localPlayer, a.curr.Units, a.catalog)
	for _, c := range pm.terrain.MetalSpots {
		if pm.terrain.Cells[c].Scale(pm.terrain.Heights[c]).Dist(p.Pos) < info.Radius+a.catalog[metalDef].Radius+4 {
			return p.Pos, false
		}
	}
	return p.Pos, p.OK
}

// lessonPlace is where a place on body is on the screen. ok is false off it and
// behind the planet.
func (a *App) lessonPlace(body protocol.BodyID, pos mathx.Vec3) (screenPt, bool) {
	cam := a.camView()
	center := a.bodyPos(body, a.lessonAlpha())
	p := center.Add(pos)
	if p.Sub(cam.Pos).Dot(cam.Forward) <= 0 || hiddenByBody(cam.Pos, p, center, a.bodyRadius(body)*0.99) {
		return screenPt{}, false
	}
	s := rl.GetWorldToScreen(vec(p), a.camera3D())
	w, h, edge := float64(rl.GetScreenWidth()), float64(rl.GetScreenHeight()), px(24)
	at := screenPt{float64(s.X), float64(s.Y)}
	return at, at.X > edge && at.X < w-edge && at.Y > px(108) && at.Y < h-edge // clear of the gauges
}

func (a *App) lessonAlpha() float64 { return a.acc * float64(max(a.cfg.TickRate, 1)) }

// lessonInput handles the lesson's panel, before anything else gets the mouse.
// It reports whether the click was the panel's.
func (a *App) lessonInput() bool {
	t := &a.tut
	if !t.on {
		return false
	}
	act := panelNone
	mouse := mousePt()
	hit := t.panel.box.contains(mouse)
	if hit && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		if i := hitRow(t.panel.keys[:], mouse); i >= 0 {
			act = t.panel.acts[i]
		}
	}
	if t.run.state != runOn { // Enter goes on
		a.pressed = slices.DeleteFunc(a.pressed, func(k int32) bool {
			if slices.Contains(a.keys.ActionsFor(k), ActConfirm) {
				act = t.panel.acts[0]
				return true
			}
			return false
		})
	}
	switch act {
	case panelSkip:
		a.play(sfxClick, 1)
		t.run.skipStep(a.lessonView())
	case panelLeave:
		a.play(sfxClick, 1)
		a.menu.action = maReturn
	case panelNext:
		a.play(sfxClick, 1)
		a.menu.action, a.menu.lesson = maLesson, t.run.n+1
	case panelAgain:
		a.play(sfxClick, 1)
		a.restartReq = true
	case panelPlay:
		a.play(sfxClick, 1)
		a.menu.action = maTutorPlay
	}
	return act != panelNone || hit && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

// lessonFrame lets the lesson look at the frame: dt seconds, and the orders
// given in it.
func (a *App) lessonFrame(dt float64, orders []protocol.Command) {
	t := &a.tut
	if !t.on {
		return
	}
	r := t.run
	dir := mvec(a.cam.Dir)
	if !a.sys.on && a.focus == t.lastB { // a jump (F1, a saved view) is no turning
		if d := dir.AngleTo(t.last); d < 0.3 {
			r.tally.turned += d
		}
	}
	t.last, t.lastB = dir, a.focus
	if len(r.tally.orders) < maxTallyOrders {
		r.tally.orders = append(r.tally.orders, orders...)
	}
	v := a.lessonView()
	if r.update(v, dt) {
		a.play(sfxAlertInfo, 0.8)
	}
	if r.state == runDone && t.state != runDone && !r.skip[len(r.skip)-1] {
		a.saveDone(r.lesson().id)
	}
	if t.shown != r.step || t.state != r.state {
		t.shown, t.state, t.age = r.step, r.state, 0
	}
	t.age += dt
	s := r.now()
	if s == nil || r.ticked > 0 {
		t.next, t.other = move{}, 0
		return
	}
	// An order takes a moment to show in the match. Until then the move before it
	// would flash up again, so another text has to last a little.
	if m := s.next(v); m.text == t.next.text || t.next.text == "" || t.age < dt*1.5 || t.other >= moveLasts {
		t.next, t.other = m, 0
	} else {
		t.other += dt
	}
}
