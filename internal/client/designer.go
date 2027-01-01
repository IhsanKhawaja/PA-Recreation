package client

import (
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// The designer (PD-2, PD-3, PD-4): a screen of the main menu, opened from the
// list of systems (systemsmenu.go), that makes a solar system: the planet everybody starts on and up
// to nine more, of any type, each around the sun or around another. The body itself
// turns beside the panel, drawn as in a match. This file is the state and the
// logic, designsliders.go the numbers, designpreview.go the picture and
// designerdraw.go the layout and drawing.

// Tab order of the designer. What isn't there now (shown) is passed over.
const (
	dsUndo = iota
	dsRedo
	dsName
	dsBodies                                      // a button per body, then one that adds the next
	dsCalled = dsBodies + 1 + planetspec.MaxMoons // the planet's own name
	dsKind   = dsCalled + 1                       // and its type
	dsStart  = dsKind + 1                         // players can start on it
	dsFirst  = dsStart + 1                        // make it planet 1
	dsCopy   = dsFirst + 1                        // one more like it
	dsKeep   = dsCopy + 1                         // into My planets
	dsRemove = dsKeep + 1
	dsTabs   = dsRemove + 1
	dsSeed   = dsTabs + int(numDesignTabs)
	dsRandom = dsSeed + 1
	dsParts  = dsRandom + 1 // how many equal parts it has
	dsAround = dsParts + 1
	dsWay    = dsAround + 1         // in which direction, or against whom
	dsOther  = dsWay + 1            // another system, made up
	dsTools  = dsOther + 1          // one per brushTools
	dsStyles = dsTools + numBrushes // what the tool in hand can be, and how many copies it makes

	dsSliders = dsStyles + numStyles // one per designSliders
	dsSave    = dsSliders + numSliders
	dsBack    = dsSave + 1
	dsUse     = dsBack + 1
	dsCount   = dsUse + 1
)

// aroundMost is how many of the bodies that one can circle the list shows at once.
const aroundMost = 10

// designer is the designer's state.
type designer struct {
	sys      planetspec.System
	body     int // what the sliders and the picture are for: 0 the first planet, then the others
	tab      designTab
	seedText string
	entry    string // what is typed into the number of the slider that has the focus
	entering bool
	entryAt  int               // that slider
	search   bool              // the first planet's seed is to be one that a match works on
	grabbed  planetspec.System // sys when the slider in hand was taken
	brush    brush             // designplace.go
	map2     chart             // systemchart.go
	gallery  planetGallery     // planetgallery.go
	players  int               // for how many the starts are shown

	last         planetspec.System // sys when remember last looked
	past, future []planetspec.System
	typedAt      time.Time // when the last change was typed, and into what
	typedIn      int
	given        givenName

	dir    string            // where systems are saved; "" = nowhere
	path   string            // the file sys came from or was saved to
	base   planetspec.System // sys as it was opened or saved: what differs from it isn't saved
	ask    *designQuestion   // waits for an answer; nothing else works meanwhile
	note   string            // what the last button did
	bad    bool              // note is a problem
	focus  focusRing
	name   wRect
	seed   wRect
	undoB  Button
	redoB  Button
	bodies [1 + planetspec.MaxMoons]Button
	called wRect
	kind   Dropdown
	start  Button // players can start on the planet that is shown, or not
	first  Button // it is planet 1 from now on, where there is a place for everybody
	copy   Button
	keep   Button
	parts  Dropdown
	other  Button
	remove Button // the planet that is shown
	tabs   [numDesignTabs]Button
	random Button
	around Dropdown
	orbits []int // the bodies behind around's options, 0 the sun
	way    Dropdown
	meets  []int // the bodies behind way's options after the first two
	tools  [numBrushes]Button
	styles [numStyles]Button
	slider [numSliders]Slider
	value  [numSliders]wRect // where its number stands and can be typed
	save   Button
	back   Button
	use    Button

	band     float32 // how far from the sun orbitMap put the belt, 0 = there is none
	preview  designPreview
	backdrop bool    // the designed planet is what the menu shows, instead of a battle
	zoom     float64 // how close the camera is, 1 as usual
	turning  bool    // the mouse has hold of it
	still    bool    // the player has turned the planet: it stops turning by itself
}

// open shows sys, to be saved in dir.
func (d *designer) open(sys planetspec.System, dir string) {
	keep, back, hand, gallery, players := d.preview, d.backdrop, d.brush, d.gallery, max(d.players, 2)
	if hand.tool == 0 {
		hand = newBrush()
	}
	gallery.on, hand.picked = false, nil
	*d = designer{dir: dir, focus: newFocusRing(dsCount), preview: keep, backdrop: back, brush: hand, gallery: gallery, players: players, zoom: 1,
		copy: Button{Label: "Copy"}, other: Button{Label: "Random"}, keep: Button{Label: "Save planet"},
		undoB: Button{Label: "Undo"}, redoB: Button{Label: "Redo"}, random: Button{Label: "New landscape"}, start: Button{Label: "Can start here"}, first: Button{Label: "Make it 1"},
		remove: Button{Label: "Remove"}, save: Button{Label: "Save system"}, back: Button{Label: "Back"}, use: Button{Label: "Use it"}}
	for i := range d.tabs {
		d.tabs[i].Label = designTab(i).String()
	}
	for i := range d.tools {
		d.tools[i].Label = brushTools[i].label
	}
	d.set(sys, "")
	d.show()
}

// set replaces the whole system by the one saved at path ("" = a new one).
func (d *designer) set(s planetspec.System, path string) {
	d.sys, d.base, d.path = s, s, path
	d.last, d.past, d.future = s, nil, nil
	d.map2.zoom, d.map2.hand, d.map2.drag = 0, nil, 0
	d.look(0)
	d.changed()
}

// look turns to body i.
func (d *designer) look(i int) {
	if i != d.body {
		d.still, d.zoom = false, 1
		d.brush.picked = nil
	}
	d.body = min(max(i, 0), d.sys.Moons)
	d.seedText = strconv.FormatUint(d.spec().Seed, 10)
	d.entering = false
	d.unpick()
	for i := range d.slider {
		d.slider[i].Dragging = false
	}
	if !d.tabShown(d.tab) {
		d.tab = tabLand
	}
}

// spec is the body that is shown.
func (d *designer) spec() *planetspec.Spec { return d.sys.Body(d.body + 1) }

// shown reports whether the control at place i of the tab order is there.
func (d *designer) shown(i int) bool {
	gas := d.spec().Kind.Gas()
	switch {
	case i > dsBodies && i < dsCalled:
		return i-dsBodies <= d.sys.Moons+1
	case i == dsStart, i == dsFirst:
		return d.body > 0 && !gas
	case i == dsRemove:
		return d.body > 0
	case i == dsCopy:
		return d.sys.Moons < planetspec.MaxMoons
	case i >= dsTabs && i < dsSeed:
		return d.tabShown(designTab(i - dsTabs))
	case i == dsSeed, i == dsRandom, i == dsParts:
		return d.tab == tabLand && !gas
	case i == dsAround, i == dsWay, i == dsOther:
		return d.tab == tabOrbit
	case i >= dsTools && i < dsStyles:
		return d.tab == tabPlace
	case i >= dsStyles && i < dsSliders:
		return d.tab == tabPlace && d.styleTitle(i-dsStyles) != ""
	case i == dsSliders+slBrushSize, i == dsSliders+slBrushLevel:
		return d.tab == tabPlace && d.has(i-dsSliders)
	case i >= dsSliders && i < dsSave:
		s := &designSliders[i-dsSliders]
		if s.isBelt() && i != dsSliders+slBeltCount && d.sys.Belt.Count == 0 {
			return false
		}
		return s.tab == d.tab && s.on(d.spec().Kind)
	}
	return true
}

// press is a click on one of the bodies' buttons, or on the one that adds another.
func (d *designer) press(i int) {
	if i > d.sys.Moons {
		d.map2.hand = nil
		d.gallery.open(d.dir)
		return
	}
	d.look(i)
}

// undoSteps is how many changes can be taken back.
const undoSteps = 200

// remember is after a frame: what it changed can be undone. A slider that is
// dragged and a name that is typed are one change each.
func (d *designer) remember() {
	if d.sys == d.last {
		return
	}
	for i := range d.slider {
		if d.slider[i].Dragging {
			return
		}
	}
	if d.brush.down || d.brush.busy || (d.map2.drag > 0 || d.map2.belt) { // one stroke is one change, and so is a planet on its way
		return
	}
	typing := d.focus.Cur == dsName || d.focus.Cur == dsSeed || d.focus.Cur == dsCalled
	if !typing || d.typedIn != d.focus.Cur || time.Since(d.typedAt) > 2*time.Second || len(d.past) == 0 {
		d.past = append(d.past, d.last)
		if len(d.past) > undoSteps {
			d.past = d.past[1:]
		}
	}
	d.typedIn, d.typedAt = -1, time.Now()
	if typing {
		d.typedIn = d.focus.Cur
	}
	d.last, d.future = d.sys, nil
}

// undo takes the last change back, redo makes it again.
func (d *designer) undo() { d.step(&d.past, &d.future) }
func (d *designer) redo() { d.step(&d.future, &d.past) }

func (d *designer) step(from, to *[]planetspec.System) {
	if d.ask != nil || d.openList() != nil || d.brush.down || (d.map2.drag > 0 || d.map2.belt) {
		return
	}
	d.remember()
	if len(*from) == 0 {
		return
	}
	*to = append(*to, d.sys)
	d.sys = (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	d.last, d.typedIn = d.sys, -1
	d.look(d.body)
	d.changed()
	d.show()
}

// changed is after any edit: what the last button said is out of date.
func (d *designer) changed() { d.note, d.bad = "", false }

// unsaved reports whether opening another planet would lose something.
func (d *designer) unsaved() bool { return d.sys != d.base }

// designQuestion takes the place of the buttons until it is answered.
type designQuestion struct {
	text    string
	answers [3]designAnswer // in place of Save, Back and Use it; one without a label isn't there
	at      time.Time       // when it was asked
	focus   int             // where the keys go back to
}

// questionPause is how long a question takes no click, so that a double click
// on the button before it doesn't answer it unread.
const questionPause = 350 * time.Millisecond

// designAnswer is one of the buttons. Without a do it only closes the question.
type designAnswer struct {
	label string
	do    func()
}

// question asks, with the keys on the answer that changes nothing.
func (d *designer) question(text string, answers ...designAnswer) {
	q := &designQuestion{text: text, at: time.Now(), focus: d.focus.Cur}
	copy(q.answers[:], answers)
	d.ask, d.focus.Cur = q, dsSave
	for i, a := range answers {
		if a.do == nil {
			d.focus.Cur = dsSave + i
		}
	}
}

// answer runs a frame of the question.
func (d *designer) answer(in wInput) {
	q := d.ask
	if in.Pressed && time.Since(q.at) < questionPause {
		in = in.noMouse()
	}
	n := 0
	for _, a := range q.answers {
		if a.label != "" {
			n++
		}
	}
	ring := focusRing{Cur: d.focus.Cur - dsSave, N: n}
	ring.Update(in)
	d.focus.Cur = dsSave + max(ring.Cur, 0)
	for i, b := range d.buttons()[:n] {
		if b.Update(in, d.focus.Cur == dsSave+i).Fired {
			d.unask()
			if do := q.answers[i].do; do != nil {
				do()
			}
			return
		}
	}
}

// unask takes the question back.
func (d *designer) unask() { d.focus.Cur, d.ask = d.ask.focus, nil }

func (d *designer) buttons() []*Button { return []*Button{&d.save, &d.back, &d.use} }

// openSaved opens the system saved at path, and asks first if that would lose changes.
func (d *designer) openSaved(path string) {
	d.openOther(func() {
		s, err := planetspec.Load(path)
		if err != nil {
			d.note, d.bad = "The system couldn't be opened: "+err.Error(), true
			return
		}
		d.set(s, path)
	})
}

// begin opens s as a system that hasn't been saved yet, and asks first too.
func (d *designer) begin(s planetspec.System) { d.openOther(func() { d.set(s, "") }) }

func (d *designer) openOther(open func()) {
	if !d.unsaved() {
		open()
		return
	}
	d.question(fmt.Sprintf("%s has unsaved changes", d.title()),
		designAnswer{"Save", func() { d.store(open) }}, designAnswer{label: "Cancel"}, designAnswer{"Drop them", open})
}

// title is the planet's name for a sentence.
func (d *designer) title() string {
	if s := strings.TrimSpace(d.sys.Home.Name); s != "" {
		return s
	}
	return "This system"
}

// show makes the widgets show the planet.
func (d *designer) show() {
	d.kind.Options = d.kind.Options[:0]
	for _, k := range d.kinds() {
		if d.kind.Options = append(d.kind.Options, kindTitles[k]); k == d.spec().Kind {
			d.kind.Sel = len(d.kind.Options) - 1
		}
	}
	d.around.Options, d.orbits = d.around.Options[:0], d.orbits[:0]
	d.around.Most = aroundMost
	for p := range d.sys.Bodies() + 1 {
		if p > 0 && d.sys.Within(p, d.body+1) { // not around itself
			continue
		}
		name := "The sun"
		if p > 0 {
			name = d.bodyTitle(p)
		}
		if d.around.Options, d.orbits = append(d.around.Options, name), append(d.orbits, p); p == d.sys.Parent(d.body+1) {
			d.around.Sel = len(d.orbits) - 1
		}
	}
	n := d.body + 1
	d.way.Most = aroundMost
	d.way.Options, d.meets, d.way.Sel = append(d.way.Options[:0], "Goes forward", "Goes backward"), d.meets[:0], 0
	if d.spec().Back {
		d.way.Sel = 1
	}
	for m := 1; m <= d.sys.Bodies(); m++ {
		if !d.sys.CanGoAgainst(n, m) {
			continue
		}
		if d.way.Options, d.meets = append(d.way.Options, "Meets "+d.bodyTitle(m)), append(d.meets, m); d.sys.Against(n) == m {
			d.way.Sel = len(d.way.Options) - 1
		}
	}
	d.parts.Options = d.parts.Options[:0]
	for i, n := range planetspec.Parts {
		d.parts.Options = append(d.parts.Options, partsTitle(n))
		if n == d.spec().Parts {
			d.parts.Sel = i
		}
	}
	for i := range designSliders {
		if !d.shown(dsSliders + i) {
			continue
		}
		s, w := &designSliders[i], &d.slider[i]
		r := s.limits(d)
		w.Min, w.Max, w.Step, w.Value = r.Min, r.Max, s.stepOf(d), s.get(d)
	}
	for i := range d.styles {
		d.styles[i].Label = d.styleTitle(i)
	}
	for i := range d.bodies {
		if d.bodies[i].Label = strconv.Itoa(i + 1); i == d.sys.Moons+1 {
			d.bodies[i].Label = "+"
		}
	}
}

// kinds are the types that the body shown can be: a match needs ground to start on.
func (d *designer) kinds() []planetspec.Kind {
	if d.body == 0 {
		return designKinds[:len(designKinds)-1]
	}
	return designKinds
}

// partsTitle is a number of equal parts for a list.
func partsTitle(n int) string {
	if n == 0 {
		return "None"
	}
	return fmt.Sprintf("%d equal parts", n)
}

// bodyTitle is body n for a list.
func (d *designer) bodyTitle(n int) string { return d.bodyTitleIn(&d.sys, n) }

func (d *designer) bodyTitleIn(s *planetspec.System, n int) string {
	if name := s.Body(n).Called; name != "" {
		return fmt.Sprintf("%d: %s", n, name)
	}
	return fmt.Sprintf("%d: %s", n, kindTitles[s.Body(n).Kind])
}

// newPlanet is the usual planet and moon with random seeds.
func newPlanet() planetspec.System {
	s := planetspec.Default().System()
	s.Home.Seed = rand.Uint64N(1_000_000)
	m := s.NewMoon(rand.Uint64N(1_000_000))
	m.Engines = planetspec.MoonEngines(m.Radius)
	s.Add(m)
	return s
}

// update runs one frame of input and returns maBack or maUse when that button
// fired. The text fields are typing's.
func (d *designer) update(in wInput) menuAction {
	d.show()
	if d.ask != nil {
		d.answer(in)
		d.show()
		return maNone
	}
	act := maNone
	was := d.focus.Cur
	rest := in
	if d.openList() != nil { // it owns the mouse and the keys
		rest = in.noMouse()
		rest.Keys = nil
	} else {
		d.focus.Update(in)
		for d.focus.Cur >= 0 && !d.shown(d.focus.Cur) {
			step := wkTab
			if in.key(wkBackTab) {
				step = wkBackTab
			}
			d.focus.Update(wInput{Keys: []wKey{step}})
		}
		if in.Pressed {
			d.focus.Cur = -1 // a click on a widget focuses it below
			switch {
			case d.name.contains(in.MouseX, in.MouseY):
				d.focus.Cur = dsName
			case d.called.contains(in.MouseX, in.MouseY):
				d.focus.Cur = dsCalled
			case d.seed.contains(in.MouseX, in.MouseY):
				if d.shown(dsSeed) {
					d.focus.Cur = dsSeed
				}
			}
		}
		if d.entering && (d.focus.Cur != was || in.key(wkEnter) || in.key(wkLeft) || in.key(wkRight)) {
			d.enter()
		}
	}
	if d.undoB.Update(rest, d.focus.Cur == dsUndo).Fired {
		d.focus.Cur = dsUndo
		d.undo()
		return act
	}
	if d.redoB.Update(rest, d.focus.Cur == dsRedo).Fired {
		d.focus.Cur = dsRedo
		d.redo()
		return act
	}
	defer d.remember()
	listIn := func(l *Dropdown) wInput { // another list that is open has the mouse and the keys
		if o := d.openList(); o != nil && o != l {
			return rest
		}
		return in
	}
	for i := range d.bodies {
		if d.shown(dsBodies+i) && d.bodies[i].Update(rest, d.focus.Cur == dsBodies+i).Fired {
			d.press(i)
			d.focus.Cur = dsBodies + i
			d.show()
			return act // what is under the mouse now is something else
		}
	}
	if r := d.kind.Update(listIn(&d.kind), d.focus.Cur == dsKind); r.Changed {
		d.setKind(d.kinds()[d.kind.Sel])
		d.show()
		return act
	} else if r.Clicked {
		d.focus.Cur = dsKind
	}
	if d.shown(dsStart) && d.start.Update(rest, d.focus.Cur == dsStart).Fired {
		d.sys.SetStart(d.body+1, !d.sys.CanStart(d.body+1))
		d.focus.Cur = dsStart
		d.changed()
		d.show()
		return act
	}
	if d.shown(dsFirst) && d.first.Update(rest, d.focus.Cur == dsFirst).Fired {
		if d.sys.StartOn(d.body - 1) {
			d.look(0)
		}
		d.focus.Cur = dsBodies
		d.changed()
		d.show()
		return act
	}
	if d.shown(dsCopy) && d.copy.Update(rest, d.focus.Cur == dsCopy).Fired {
		if d.focus.Cur == dsCopy && in.key(wkEnter) { // the keys have no place on the map to give it
			d.addAnywhere(d.sys.Alone(d.body + 1))
		} else {
			d.take(d.sys.Alone(d.body + 1))
		}
		d.focus.Cur = -1
		d.show()
		return act
	}
	if d.shown(dsKeep) && d.keep.Update(rest, d.focus.Cur == dsKeep).Fired {
		d.focus.Cur = dsKeep
		d.note, d.bad = keepPlanet(d.sys, d.body+1, d.dir)
	}
	if d.shown(dsRemove) && d.remove.Update(rest, d.focus.Cur == dsRemove).Fired {
		at := d.body
		d.sys.Remove(at - 1)
		d.look(at - 1)
		d.focus.Cur = dsBodies + d.body
		d.changed()
		d.show()
		return act
	}
	for i := range d.tabs {
		if d.shown(dsTabs+i) && d.tabs[i].Update(rest, d.focus.Cur == dsTabs+i).Fired {
			d.tab, d.focus.Cur = designTab(i), dsTabs+i
			d.show()
			return act
		}
	}
	if d.shown(dsRandom) && d.random.Update(rest, d.focus.Cur == dsRandom).Fired {
		d.spec().Seed = rand.Uint64N(1_000_000)
		d.seedText = strconv.FormatUint(d.spec().Seed, 10)
		d.focus.Cur, d.search = dsRandom, d.body == 0
		d.changed()
	}
	if d.shown(dsParts) {
		if r := d.parts.Update(listIn(&d.parts), d.focus.Cur == dsParts); r.Changed {
			d.spec().Parts, d.search = planetspec.Parts[d.parts.Sel], d.body == 0
			d.changed()
			d.spread()
			d.show()
			return act
		} else if r.Clicked {
			d.focus.Cur = dsParts
		}
	}
	if d.shown(dsAround) {
		if r := d.around.Update(listIn(&d.around), d.focus.Cur == dsAround); r.Changed {
			if !d.sys.SetParent(d.body+1, d.orbits[d.around.Sel]) {
				d.note, d.bad = "It can't circle that", true
			} else {
				d.changed()
			}
			d.show()
			return act
		} else if r.Clicked {
			d.focus.Cur = dsAround
		}
	}
	if d.shown(dsWay) {
		if r := d.way.Update(listIn(&d.way), d.focus.Cur == dsWay); r.Changed {
			d.turnTo(d.way.Sel)
			d.show()
			return act
		} else if r.Clicked {
			d.focus.Cur = dsWay
		}
	}
	if d.shown(dsOther) && d.other.Update(rest, d.focus.Cur == dsOther).Fired {
		d.focus.Cur = dsOther
		d.madeUp()
		d.show()
		return act
	}
	for i := range d.tools {
		if d.shown(dsTools+i) && d.tools[i].Update(rest, d.focus.Cur == dsTools+i).Fired {
			d.brush.tool, d.focus.Cur = brushTools[i].tool, dsTools+i
			d.unpick()
			d.changed()
			d.show()
			return act
		}
	}
	for i := range d.styles {
		if d.shown(dsStyles+i) && d.styles[i].Update(rest, d.focus.Cur == dsStyles+i).Fired {
			d.nextStyle(i)
			d.focus.Cur = dsStyles + i
			d.show()
			return act
		}
	}
	for i := range designSliders {
		if !d.shown(dsSliders + i) {
			continue
		}
		if rest.Pressed && d.value[i].contains(rest.MouseX, rest.MouseY) {
			d.focus.Cur, d.entering, d.entry, d.entryAt = dsSliders+i, true, "", i
		}
		w := &d.slider[i]
		if !w.Dragging {
			d.grabbed = d.sys
		}
		r := w.Update(rest, d.focus.Cur == dsSliders+i)
		if r.Clicked {
			d.focus.Cur = dsSliders + i
		}
		if r.Changed {
			d.slide(i, d.grabbed, w.Value)
			d.changed()
		}
	}
	if d.save.Update(rest, d.focus.Cur == dsSave).Fired {
		d.focus.Cur = dsSave
		if d.store(nil); d.ask != nil {
			d.show()
			return act
		}
	}
	if d.back.Update(rest, d.focus.Cur == dsBack).Fired {
		act = maBack
	}
	if d.use.Update(rest, d.focus.Cur == dsUse).Fired {
		if d.sys.Check() == nil {
			act = maUse
		}
	}
	if d.seedText == "" && d.focus.Cur != dsSeed { // left empty: the planet still has its seed
		d.seedText = strconv.FormatUint(d.spec().Seed, 10)
	}
	d.show()
	return act
}

// madeUp is another system with as many planets, as a match on a random one has them. The name
// stays.
func (d *designer) madeUp() {
	name := d.sys.Home.Name
	d.sys = planetspec.Generate(rand.Uint64N(1<<40), d.sys.Bodies(), rand.IntN(3), d.players)
	d.sys.Home.Name, d.search = name, true
	d.look(0)
	d.map2.zoom = min(d.map2.zoom, 1)
	d.changed()
}

// turnTo is option i of the list of directions picked: forward, backward, or on another planet's
// path toward it.
func (d *designer) turnTo(i int) {
	n := d.body + 1
	switch {
	case i < 2:
		if d.sys.Against(n) > 0 || d.spec().Back != (i == 1) {
			if d.sys.TurnBack(n); d.spec().Back != (i == 1) { // it left a path that it went along this way
				d.sys.TurnBack(n)
			}
		}
	case i-2 < len(d.meets):
		m := d.meets[i-2]
		if !d.sys.GoAgainst(n, m, d.map2.angleOf(&d.sys, m)) {
			return
		}
		d.sys = d.sys.Settle(m)
	}
	d.changed()
}

// openList is the list that is open, or nil.
func (d *designer) openList() *Dropdown {
	for _, l := range []*Dropdown{&d.kind, &d.around, &d.way, &d.parts} {
		if l.Open {
			return l
		}
	}
	return nil
}

// setKind makes the body shown a planet of kind k, with what is typical of one.
func (d *designer) setKind(k planetspec.Kind) {
	b := d.spec()
	if *b = b.Typical(k); d.body == 0 {
		*b = b.Fit()
	} else {
		*b = b.FitMoon()
	}
	d.sys = d.sys.Settle(d.body + 1)
	d.look(d.body)
	d.changed()
}

// enter takes the number that was typed for the slider that has it.
func (d *designer) enter() {
	at := d.entryAt
	d.entering = false
	v, err := strconv.ParseFloat(d.entry, 64)
	if err != nil || !d.shown(dsSliders+at) {
		return
	}
	s := &designSliders[at]
	d.slide(at, d.sys, s.limits(d).Clamp((v-s.zero)/s.unit))
	d.changed()
}

// slide is slider i at v, on a system like from.
func (d *designer) slide(i int, from planetspec.System, v float64) {
	switch i {
	case slBrushSize:
		d.setBrushSize(v)
	case slBrushLevel:
		d.setBrushLevel(v)
	case slPlayers:
		d.players = int(math.Round(v))
	default:
		d.sys = designSliders[i].change(from, d.body, v)
	}
}

// numberRune reports whether r can be in a typed number.
func numberRune(r rune) bool { return isDigit(r) || r == '-' || r == '.' }

// nameRune reports whether the game's font can show r in a name.
func nameRune(r rune) bool { return r >= ' ' && r <= 'ÿ' && unicode.IsPrint(r) }

// givenPlanet is a new system's name until the player gives it one.
var givenPlanet = planetspec.Default().Name

// typing is a frame's typing into the field that has the focus: change gets the
// field's text, its most characters and which it takes.
func (d *designer) typing(change func(s string, most int, ok func(rune) bool) string) {
	if d.openList() != nil || d.ask != nil {
		return
	}
	d.given.look(d.focus.Cur, dsName, d.sys.Home.Name, givenPlanet)
	if i := d.focus.Cur - dsSliders; i >= 0 && i < numSliders && d.shown(d.focus.Cur) { // digits go to the number beside it
		old := ""
		if d.entering {
			old = d.entry
		}
		if s := change(old, 7, numberRune); s != old {
			d.entering, d.entry, d.entryAt = true, s, i
		}
		return
	}
	switch d.focus.Cur {
	case dsName:
		if s := change(d.sys.Home.Name, planetspec.MaxName, nameRune); s != d.sys.Home.Name {
			d.sys.Home.Name = d.given.change(d.sys.Home.Name, s)
			d.changed()
		}
	case dsCalled:
		b := d.spec()
		if s := change(b.Called, planetspec.MaxName, nameRune); s != b.Called {
			b.Called = s
			d.changed()
		}
	case dsSeed:
		if s := change(d.seedText, maxSeedText, isDigit); s != d.seedText {
			d.seedText = s
			d.changed()
			if v, err := strconv.ParseUint(s, 10, 64); err == nil {
				d.spec().Seed = v
			}
		}
	}
}

// planetFile is the file name for a planet called name.
func planetFile(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	s := strings.TrimSuffix(b.String(), "-")
	if s == "" { // no letter a file name surely takes
		h := fnv.New32a()
		h.Write([]byte(name))
		s = "planet-" + hex.EncodeToString(h.Sum(nil))
	}
	return s + ".json"
}

// store is the Save button. It asks before it replaces another planet, and
// goes on with then once the planet is saved.
func (d *designer) store(then func()) {
	fail := func(s string) { d.note, d.bad = s, true }
	if err := d.sys.Check(); err != nil {
		fail(sentence(err))
		return
	}
	if d.dir == "" {
		fail("No settings folder to save in")
		return
	}
	path := filepath.Join(d.dir, planetFile(d.sys.Home.Name))
	if d.path != "" && d.sys.Home.Name == d.base.Home.Name { // a file somebody named keeps its name
		path = d.path
	}
	was := "" // the file that a new name leaves behind
	write := func() {
		if err := d.sys.Save(path); err != nil {
			fail("The system couldn't be saved: " + err.Error())
			return
		}
		if was != "" {
			os.Remove(was)
		}
		d.path, d.base = path, d.sys
		d.note, d.bad = "Saved.", false
		if then != nil {
			then()
		}
	}
	if _, err := os.Stat(path); err == nil && path != d.path {
		name := d.sys.Home.Name
		if old, err := planetspec.Load(path); err == nil {
			name = old.Home.Name
		}
		d.question(fmt.Sprintf("%s is already saved. Replace it?", name), designAnswer{label: "Cancel"}, designAnswer{"Replace", write})
		return
	}
	if old := d.path; old != "" && path != old {
		d.question(fmt.Sprintf("Rename %s, or keep both?", d.base.Home.Name), designAnswer{"Rename", func() { was = old; write() }}, designAnswer{label: "Cancel"}, designAnswer{"Keep both", write})
		return
	}
	write()
}

// sentence is err as one for the player: "too little land: try less water"
// becomes "Too little land. Try less water."
func sentence(err error) string {
	parts := strings.SplitN(err.Error(), ": ", 2)
	for i, p := range parts {
		r := []rune(p)
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		parts[i] = string(r) + "."
	}
	return strings.Join(parts, " ")
}
