package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The tutorial: short lessons that the player plays with their own hands. Each
// is a normal match with something already on the map (internal/lessons), and a
// list of steps. A step waits until the player has really done it.
//
// This file is the part that watches and decides, without raylib: what is done
// (lessonStep.done), what to do next (lessonStep.next) and when to go back.
// tutorialsteps.go holds the lessons themselves, tutorialrun.go connects them to
// the App, tutorialdraw.go draws them and tutorialmenu.go is the list of
// lessons.
//
// A lesson can't get stuck: next looks at the match as it is and always names
// the move that leads on, so somebody who did things in another order, lost what
// they built or closed a menu is told how to go on from there. What a later step
// needs is checked again (lessonStep.keep), and every step can be skipped.

// LessonSpot is a place on the map that a step talks about.
type LessonSpot struct {
	Body   protocol.BodyID
	Pos    mathx.Vec3 // planet-local, on the ground
	Radius float64
}

// LessonMatch is the match a lesson is played in.
type LessonMatch struct {
	Sim     Sim
	Terrain []protocol.TerrainData
	Spots   map[string]LessonSpot
}

// lesson is one entry of the list. id is what the settings file keeps.
type lesson struct {
	id, title, about string
	minutes          int
	steps            []lessonStep
	end              string // what the player can do now
}

// lessonStep is one thing to do.
type lessonStep struct {
	title string
	why   string // a sentence or two on what it is good for, with {names} (fill)
	hint  string // shown when nothing has happened for a while
	done  func(*lessonView) bool
	next  func(*lessonView) move
	// keep, if set, is what later steps need of this one. When it stops being
	// true (the factory was destroyed), the lesson comes back here.
	keep func(*lessonView) bool
	// count is how far it is, for steps that take several.
	count func(*lessonView) (have, want int)
	// given steps are part of the lesson's start: they only show when what they
	// are about is gone.
	given bool
}

// gesture is what the hands do in a move.
type gesture uint8

const (
	gWait       gesture = iota // nothing to do but watch
	gClick                     // left click on at[0]
	gRightClick                // right click on at[0]
	gKey                       // press key, with mod
	gKeyClick                  // press key, then left click on at[0]
	gModClick                  // left click on at[0] with mod held
	gBox                       // left drag around everything in at
	gLine                      // right drag from at[0] to at[1]
	gPull                      // drag with the middle button
	gZoomIn
	gZoomOut
	gZoomOnto // zoom in with the cursor on at[0]
	gHover    // rest the cursor on at[0]
	gPlace    // press at at[0], drag to at[1], let go
)

// modKey is a key held down for a move.
type modKey uint8

const (
	modNone modKey = iota
	modShift
	modCtrl
	modAlt
	modShiftAlt
)

// move is what to do next.
type move struct {
	text string // with {names} and [keys]
	do   gesture
	key  int32 // gKey, gKeyClick
	mod  modKey
	at   []pointer // what to look at, or to put the mouse on
}

// pointerKind is what a pointer points at.
type pointerKind uint8

const (
	ptUnit   pointerKind = iota // unit id
	ptGround                    // pos on body, a ring of radius r
	ptBody                      // a whole planet
	ptBuild                     // def's tile in the build menu
	ptQueue                     // def's tile in the factory panel
	ptOrder                     // the button of act
	ptGauge                     // resource gauge n
)

// pointer is one thing the player is asked to look at.
type pointer struct {
	kind  pointerKind
	id    protocol.EntityID
	body  protocol.BodyID
	pos   mathx.Vec3
	r     float64
	def   protocol.DefID
	act   actionKind
	n     int
	label string // beside a place on the map
}

// lessonDid is something the player did that the match doesn't show.
type lessonDid uint8

const (
	didHome      lessonDid = iota // the camera went back to the commander
	didSaveSpot                   // a camera spot was saved
	didGoSpot                     // and gone back to
	didSaveGroup                  // a unit group was saved
	didPickGroup                  // and selected
	didLine                       // a formation line was drawn
	didCount
)

// tally is what the player has done since the step began.
type tally struct {
	time   float64 // seconds
	turned float64 // how far the camera turned over the planet, radians
	did    [didCount]int
	jumped float64 // how far a saved view took the camera, radians
	orders []protocol.Command
	hover  float64 // seconds on a gauge without leaving it
}

// maxTallyOrders bounds tally.orders for somebody who keeps clicking.
const maxTallyOrders = 200

// lessonView is everything a step may look at.
type lessonView struct {
	curr    *protocol.Snapshot
	catalog map[protocol.DefID]protocol.DefInfo
	terrain []protocol.TerrainData
	spots   map[string]LessonSpot
	keys    ActionMap
	marks   *bookmarks

	sel     selection
	placing protocol.DefID
	mode    orderMode
	home    mathx.Vec3 // where the commander stood at first: the player builds around it
	focus   protocol.BodyID
	system  bool       // the solar system view
	dir     mathx.Vec3 // from the focused body to the camera
	dist    float64    // of the camera, in radii of that body
	gauge   int        // resource gauge under the cursor, -1 = none

	// What only the App can say. Without one (tests) visible is guessed.
	visible func(protocol.BodyID, mathx.Vec3) bool                                     // on the screen, and no panel over it
	surface func(protocol.BodyID, mathx.Vec3) mathx.Vec3                               // the ground above or below a place
	fits    func(protocol.DefID, protocol.BodyID, mathx.Vec3) (at mathx.Vec3, ok bool) // whether a structure can stand there

	tally // since the step began
}

// runState is where a lesson stands.
type runState uint8

const (
	runOn   runState = iota
	runDone          // every step is
	runLost          // the commander is gone
)

// lessonRun is a lesson being played. It outlives a visit to the menu, so that
// the player can leave and come back to where they were.
type lessonRun struct {
	n      int // index in lessons
	match  LessonMatch
	step   int
	state  runState
	ticked float64 // seconds since the step was done; it stays on screen that long
	idle   float64 // seconds without progress
	skip   []bool  // steps the player skipped
	tally  tally
	have   int       // the step's count, to notice progress
	marks  bookmarks // while the player is in the menu
	home   mathx.Vec3
	fresh  bool // nothing has been looked at yet
}

const (
	stepShown = 0.9 // seconds a finished step stays, with its tick
	stepLeast = 0.4 // seconds before a step can count as done, so that it can be read at all
	hintAfter = 14  // seconds without progress until the hint shows
)

func newLessonRun(n int, m LessonMatch) *lessonRun {
	return &lessonRun{n: n, match: m, skip: make([]bool, len(lessons[n].steps)), fresh: true}
}

func (r *lessonRun) lesson() *lesson { return &lessons[r.n] }

// now is the step at hand, or nil when there is none.
func (r *lessonRun) now() *lessonStep {
	if r.state != runOn || r.step >= len(r.lesson().steps) {
		return nil
	}
	return &r.lesson().steps[r.step]
}

// goTo makes i the step at hand. Steps that are part of the start and still
// true are passed over.
func (r *lessonRun) goTo(i int, v *lessonView) {
	r.step, r.ticked, r.idle, r.tally, r.have = i, 0, 0, tally{}, 0
	v.tally = r.tally
	for s := r.now(); s != nil && s.given && s.done(v); s = r.now() {
		r.step++
	}
	if r.step >= len(r.lesson().steps) {
		r.state = runDone
	}
}

// update looks at one frame, dt seconds after the last. ticked reports that a
// step has just been done.
func (r *lessonRun) update(v *lessonView, dt float64) (ticked bool) {
	if r.state == runDone {
		return false
	}
	if over, won := matchOver(v.curr); over {
		r.state = runLost
		if won {
			r.state = runDone
		}
		return won
	}
	r.state = runOn
	if r.fresh {
		r.fresh = false
		r.goTo(0, v)
	}
	r.tally.time += dt
	r.idle += dt
	if v.gauge >= 0 {
		r.tally.hover += dt
	} else {
		r.tally.hover = 0
	}
	v.tally = r.tally
	if u, ok := findCommander(*v.curr, localPlayer); ok && r.home == (mathx.Vec3{}) {
		r.home = u.Pos
	}
	v.home = r.home
	if r.ticked > 0 {
		if r.ticked += dt; r.ticked > stepShown {
			r.goTo(r.step+1, v)
		}
		return false
	}
	for i := range r.step { // what this step builds on is gone
		if s := &r.lesson().steps[i]; s.keep != nil && !r.skip[i] && !s.keep(v) {
			r.goTo(i, v)
			return false
		}
	}
	s := r.now()
	if s == nil {
		return false
	}
	if s.count != nil {
		if have, _ := s.count(v); have != r.have {
			r.have, r.idle = have, 0
		}
	}
	if r.tally.time >= stepLeast && s.done(v) {
		r.ticked = dt
		return true
	}
	return false
}

// skipStep goes on without the step at hand.
func (r *lessonRun) skipStep(v *lessonView) {
	if r.now() == nil {
		return
	}
	r.skip[r.step] = true
	r.goTo(r.step+1, v)
}

// matchOver reports whether the local player's match has ended, and how.
func matchOver(s *protocol.Snapshot) (over, won bool) {
	if s.GameOver {
		return true, s.Winner == localPlayer
	}
	p, ok := findPlayer(*s, localPlayer)
	return ok && !p.Alive && !s.Landing.On, false
}

// ---------------------------------------------------------------- what a step can ask

// own are the local player's units and structures of def, unfinished ones too.
func (v *lessonView) own(def protocol.DefID) []*protocol.UnitState {
	var out []*protocol.UnitState
	for i := range v.curr.Units {
		if u := &v.curr.Units[i]; u.Owner == localPlayer && u.Def == def {
			out = append(out, u)
		}
	}
	return out
}

// built is how many of def are finished.
func (v *lessonView) built(def protocol.DefID) int {
	n := 0
	for _, u := range v.own(def) {
		if u.Built >= 1 {
			n++
		}
	}
	return n
}

// begun is how many of def there are or will be: finished, under construction
// and ordered.
func (v *lessonView) begun(def protocol.DefID) int {
	n := len(v.own(def))
	var sites []mathx.Vec3
	for i := range v.curr.Units {
		u := &v.curr.Units[i]
		if u.Owner != localPlayer {
			continue
		}
		for _, d := range u.Queue {
			if d == def {
				n++
			}
		}
		for _, o := range u.OrderQueue {
			near := func(p mathx.Vec3) bool { return p.Dist(o.Pos) < 2 }
			if o.Kind != protocol.OrderBuild || o.Def != def || slices.ContainsFunc(sites, near) ||
				slices.ContainsFunc(v.own(def), func(s *protocol.UnitState) bool { return s.Body == o.Body && near(s.Pos) }) {
				continue
			}
			sites = append(sites, o.Pos)
			n++
		}
	}
	return n
}

// fighters are the local player's armed units but for the commander.
func (v *lessonView) fighters() []*protocol.UnitState {
	var out []*protocol.UnitState
	for i := range v.curr.Units {
		u := &v.curr.Units[i]
		if d := v.catalog[u.Def]; u.Owner == localPlayer && u.Def != commanderDef && d.Kind == protocol.DefUnit && d.WeaponRange > 0 && u.Built >= 1 {
			out = append(out, u)
		}
	}
	return out
}

// picked is how many of us are selected.
func (v *lessonView) picked(us []*protocol.UnitState) int {
	n := 0
	for _, u := range us {
		if v.sel.has(u.ID) {
			n++
		}
	}
	return n
}

// over is the distance over the ground between two places on body.
func (v *lessonView) over(body protocol.BodyID, a, b mathx.Vec3) float64 {
	r := 500.0
	if s, ok := findBody(*v.curr, body); ok {
		r = s.Radius
	}
	return a.Norm().AngleTo(b.Norm()) * r
}

// shows reports whether a place is on the screen, where a click can reach it.
func (v *lessonView) shows(body protocol.BodyID, pos mathx.Vec3) bool {
	if v.system || body != v.focus {
		return false
	}
	if v.visible != nil {
		return v.visible(body, pos)
	}
	return pos.Norm().AngleTo(v.dir) < 0.5
}

func (v *lessonView) inView(u *protocol.UnitState) bool { return v.shows(u.Body, u.Pos) }

// freeSpots are the metal spots of body that nobody the player can see has taken
// or is about to take, the nearest to pos first.
func (v *lessonView) freeSpots(body protocol.BodyID, pos mathx.Vec3) []mathx.Vec3 {
	var out []mathx.Vec3
	for _, td := range v.terrain {
		if td.Body != body {
			continue
		}
		for _, c := range td.MetalSpots {
			p := td.Cells[c].Scale(math.Max(td.Heights[c], td.SeaLevel))
			if !v.taken(body, p) {
				out = append(out, p)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b mathx.Vec3) int {
		if a.Dist(pos) < b.Dist(pos) {
			return -1
		}
		return 1
	})
	return out
}

func (v *lessonView) taken(body protocol.BodyID, p mathx.Vec3) bool {
	r := v.catalog[metalDef].Radius
	for i := range v.curr.Units {
		u := &v.curr.Units[i]
		if d := v.catalog[u.Def]; d.Kind == protocol.DefStructure && u.Body == body && u.Pos.Dist(p) < r+d.Radius {
			return true
		}
		for _, o := range u.OrderQueue {
			if o.Kind == protocol.OrderBuild && o.Body == body && o.Pos.Dist(p) < r+v.catalog[o.Def].Radius {
				return true
			}
		}
	}
	return false
}

// enemiesAt are the enemies the player can see, or remembers, in s.
func (v *lessonView) enemiesAt(s LessonSpot) []mathx.Vec3 {
	var out []mathx.Vec3
	for i := range v.curr.Units {
		if u := &v.curr.Units[i]; u.Owner != localPlayer && u.Owner != 0 && u.Body == s.Body && v.over(s.Body, u.Pos, s.Pos) < s.Radius*2 {
			out = append(out, u.Pos)
		}
	}
	for i := range v.curr.Ghosts {
		if g := &v.curr.Ghosts[i]; g.Body == s.Body && v.over(s.Body, g.Pos, s.Pos) < s.Radius*2 {
			out = append(out, g.Pos)
		}
	}
	return out
}

// sees reports whether one of the player's units can see s.
func (v *lessonView) sees(s LessonSpot) bool {
	for i := range v.curr.Units {
		if u := &v.curr.Units[i]; u.Owner == localPlayer && u.Body == s.Body && v.over(s.Body, u.Pos, s.Pos) < v.catalog[u.Def].VisionRadius*0.8 {
			return true
		}
	}
	return false
}

// ordered finds an order of kind given since the step began that ok accepts.
func (v *lessonView) ordered(kind protocol.CommandKind, ok func(*protocol.Command) bool) bool {
	return slices.ContainsFunc(v.orders, func(c protocol.Command) bool { return c.Kind == kind && (ok == nil || ok(&c)) })
}
