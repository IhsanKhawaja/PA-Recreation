package client

import (
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// The designer (PD-2, PD-3, PD-4): a screen of the main menu, opened from the
// setup screen, that makes a solar system: the planet everybody starts on and up
// to nine more, of any type, each around the sun or around another. The body itself
// turns beside the panel, drawn as in a match. This file is the state and the
// logic, designsliders.go the numbers, designpreview.go the picture and
// designerdraw.go the layout and drawing.

// Tab order of the designer. What isn't there now (shown) is passed over.
const (
	dsUndo = iota
	dsRedo
	dsSaved
	dsDelete
	dsName
	dsBodies                                      // a button per body, then one that adds the next
	dsKind   = dsBodies + 1 + planetspec.MaxMoons // the planet's type
	dsStart  = dsKind + 1                         // players can start on it
	dsFirst  = dsStart + 1                        // make it planet 1
	dsRemove = dsFirst + 1
	dsTabs   = dsRemove + 1
	dsSeed   = dsTabs + int(numDesignTabs)
	dsRandom = dsSeed + 1
	dsAround = dsRandom + 1
	dsTools  = dsAround + 1         // one per brushTools
	dsStyles = dsTools + numBrushes // what the tool in hand can be, and how many copies it makes

	dsSliders = dsStyles + numStyles // one per designSliders
	dsSave    = dsSliders + numSliders
	dsBack    = dsSave + 1
	dsUse     = dsBack + 1
	dsCount   = dsUse + 1
)

// savedPlanet is a system's file.
type savedPlanet struct {
	path string
	sys  planetspec.System
}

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

	last         planetspec.System // sys when remember last looked
	past, future []planetspec.System
	typedAt      time.Time // when the last change was typed, and into what
	typedIn      int
	given        givenName

	files  []savedPlanet     // newest first; saved lists them after "New"
	dir    string            // where they are; "" = nowhere to save
	path   string            // the file sys came from or was saved to
	base   planetspec.System // sys as it was opened or saved: what differs from it isn't saved
	ask    *designQuestion   // waits for an answer; nothing else works meanwhile
	note   string            // what the last button did
	bad    bool              // note is a problem
	focus  focusRing
	saved  Dropdown
	name   wRect
	seed   wRect
	undoB  Button
	redoB  Button
	bodies [1 + planetspec.MaxMoons]Button
	kind   Dropdown
	start  Button // players can start on the planet that is shown, or not
	first  Button // it is planet 1 from now on, where there is a place for everybody
	remove Button // the planet that is shown
	tabs   [numDesignTabs]Button
	random Button
	around Dropdown
	orbits []int // the bodies behind around's options, 0 the sun
	tools  [numBrushes]Button
	styles [numStyles]Button
	delete Button // the saved system that is open
	slider [numSliders]Slider
	value  [numSliders]wRect // where its number stands and can be typed
	save   Button
	back   Button
	use    Button

	preview  designPreview
	backdrop bool    // the designed planet is what the menu shows, instead of a battle
	zoom     float64 // how close the camera is, 1 as usual
	turning  bool    // the mouse has hold of it
	still    bool    // the player has turned the planet: it stops turning by itself
}

// maxListed is how many saved planets the list shows; more wouldn't fit the
// smallest window.
const maxListed = 10

// open shows sys, with the systems saved in dir to choose from.
func (d *designer) open(sys planetspec.System, dir string) {
	keep, back, hand := d.preview, d.backdrop, d.brush
	if hand.tool == 0 {
		hand = newBrush()
	}
	*d = designer{dir: dir, focus: newFocusRing(dsCount), preview: keep, backdrop: back, brush: hand, zoom: 1,
		undoB: Button{Label: "Undo"}, redoB: Button{Label: "Redo"}, random: Button{Label: "New landscape"}, start: Button{Label: "Can start here"}, first: Button{Label: "Make it 1"},
		remove: Button{Label: "Remove"}, delete: Button{Label: "Delete"}, save: Button{Label: "Save"}, back: Button{Label: "Back"}, use: Button{Label: "Use it"}}
	for i := range d.tabs {
		d.tabs[i].Label = designTab(i).String()
	}
	for i := range d.tools {
		d.tools[i].Label = brushTools[i].label
	}
	d.set(sys, "")
	d.list()
	d.show()
}

// set replaces the whole system by the one saved at path ("" = a new one).
func (d *designer) set(s planetspec.System, path string) {
	d.sys, d.base, d.path = s, s, path
	d.last, d.past, d.future = s, nil, nil
	d.look(0)
	d.changed()
}

// look turns to body i.
func (d *designer) look(i int) {
	if i != d.body {
		d.still, d.zoom = false, 1
	}
	d.body = min(max(i, 0), d.sys.Moons)
	d.seedText = strconv.FormatUint(d.spec().Seed, 10)
	d.entering = false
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
	case i > dsBodies && i < dsKind:
		return i-dsBodies <= d.sys.Moons+1
	case i == dsStart, i == dsFirst:
		return d.body > 0 && !gas
	case i == dsRemove:
		return d.body > 0
	case i >= dsTabs && i < dsSeed:
		return d.tabShown(designTab(i - dsTabs))
	case i == dsSeed, i == dsRandom:
		return d.tab == tabLand && !gas
	case i == dsAround:
		return d.tab == tabOrbit
	case i >= dsTools && i < dsStyles:
		return d.tab == tabPlace
	case i >= dsStyles && i < dsSliders:
		return d.tab == tabPlace && d.styleTitle(i-dsStyles) != ""
	case i == dsSliders+slBrushSize, i == dsSliders+slBrushLevel:
		return d.tab == tabPlace && d.brush.has(i-dsSliders)
	case i >= dsSliders && i < dsSave:
		s := &designSliders[i-dsSliders]
		return s.tab == d.tab && s.on(d.spec().Kind)
	}
	return true
}

// press is a click on one of the bodies' buttons.
func (d *designer) press(i int) {
	if i > d.sys.Moons {
		d.sys.Add(d.sys.NewMoon(rand.Uint64N(1_000_000)))
		if d.sys.Check() != nil { // no orbit is free as things are
			d.sys = d.sys.Settle(d.sys.Bodies())
		}
		i = d.sys.Moons
		d.changed()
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
	if d.brush.down { // one stroke is one change
		return
	}
	typing := d.focus.Cur == dsName || d.focus.Cur == dsSeed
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
	if d.ask != nil || d.saved.Open || d.kind.Open || d.around.Open {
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

// openSaved opens the planet saved at path, or a new one for "", and asks
// first if that would lose changes.
func (d *designer) openSaved(path string) {
	open := func() {
		s := newPlanet()
		if path != "" {
			var err error
			if s, err = planetspec.Load(path); err != nil {
				d.note, d.bad = "The system couldn't be opened: "+err.Error(), true
				d.list()
				return
			}
		}
		d.set(s, path)
	}
	if !d.unsaved() {
		open()
		return
	}
	d.question(fmt.Sprintf("%s has changes that aren't saved.", d.title()),
		designAnswer{"Save", func() { d.store(open) }}, designAnswer{label: "Cancel"}, designAnswer{"Drop them", open})
}

// title is the planet's name for a sentence.
func (d *designer) title() string {
	if s := strings.TrimSpace(d.sys.Home.Name); s != "" {
		return s
	}
	return "This system"
}

// erase is the Delete button.
func (d *designer) erase() {
	i := slices.IndexFunc(d.files, func(f savedPlanet) bool { return f.path == d.path })
	if i < 0 {
		d.note, d.bad = "This system isn't saved, so there is nothing to delete.", false
		return
	}
	f := d.files[i]
	d.question(fmt.Sprintf("Delete %s for good?", f.sys.Home.Name), designAnswer{"Delete", func() {
		if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
			d.note, d.bad = "The system couldn't be deleted: "+err.Error(), true
			return
		}
		d.list()
		if d.unsaved() { // what it was changed into stays, as a new planet
			d.path = ""
		} else {
			d.set(newPlanet(), "")
		}
		d.note, d.bad = f.sys.Home.Name+" is deleted.", false
	}}, designAnswer{label: "Cancel"})
}

// list reads the saved planets. A file that isn't one is left out.
func (d *designer) list() {
	d.files = nil
	if d.dir == "" {
		return
	}
	names, _ := filepath.Glob(filepath.Join(d.dir, "*.json"))
	when := map[string]time.Time{}
	for _, p := range names {
		s, err := planetspec.Load(p)
		if err != nil {
			continue
		}
		if st, err := os.Stat(p); err == nil {
			when[p] = st.ModTime()
		}
		d.files = append(d.files, savedPlanet{p, s})
	}
	slices.SortStableFunc(d.files, func(a, b savedPlanet) int { return when[b.path].Compare(when[a.path]) })
	d.files = d.files[:min(len(d.files), maxListed)]
}

// show makes the widgets show the planet.
func (d *designer) show() {
	d.saved.Options, d.saved.Sel = []string{"New"}, 0
	for i, f := range d.files {
		d.saved.Options = append(d.saved.Options, f.sys.Home.Name)
		if f.path == d.path {
			d.saved.Sel = i + 1
		}
	}
	d.kind.Options = d.kind.Options[:0]
	for _, k := range d.kinds() {
		if d.kind.Options = append(d.kind.Options, kindTitles[k]); k == d.spec().Kind {
			d.kind.Sel = len(d.kind.Options) - 1
		}
	}
	d.around.Options, d.orbits = d.around.Options[:0], d.orbits[:0]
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

// bodyTitle is body n for a list.
func (d *designer) bodyTitle(n int) string {
	return fmt.Sprintf("%d: %s", n, kindTitles[d.sys.Body(n).Kind])
}

// newPlanet is the usual planet and moon with random seeds.
func newPlanet() planetspec.System {
	s := planetspec.Default().System()
	s.Home.Seed = rand.Uint64N(1_000_000)
	s.Add(s.NewMoon(rand.Uint64N(1_000_000)))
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
	if r := d.saved.Update(listIn(&d.saved), d.focus.Cur == dsSaved); r.Changed {
		path := ""
		if i := d.saved.Sel - 1; i >= 0 {
			path = d.files[i].path
		}
		d.openSaved(path)
	} else if r.Clicked {
		d.focus.Cur = dsSaved
	}
	if d.ask != nil { // the key or click that raised the question doesn't answer it
		d.show()
		return act
	}
	if d.delete.Update(rest, d.focus.Cur == dsDelete).Fired {
		d.focus.Cur = dsDelete
		if d.erase(); d.ask != nil {
			d.show()
			return act
		}
	}
	for i := range d.bodies {
		if d.shown(dsBodies+i) && d.bodies[i].Update(rest, d.focus.Cur == dsBodies+i).Fired {
			d.press(i)
			d.focus.Cur = dsBodies + d.body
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
	if d.shown(dsAround) {
		if r := d.around.Update(listIn(&d.around), d.focus.Cur == dsAround); r.Changed {
			if !d.sys.SetParent(d.body+1, d.orbits[d.around.Sel]) {
				d.note, d.bad = "It can't circle that.", true
			} else {
				d.changed()
			}
			d.show()
			return act
		} else if r.Clicked {
			d.focus.Cur = dsAround
		}
	}
	for i := range d.tools {
		if d.shown(dsTools+i) && d.tools[i].Update(rest, d.focus.Cur == dsTools+i).Fired {
			d.brush.tool, d.focus.Cur = brushTools[i].tool, dsTools+i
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

// openList is the list that is open, or nil.
func (d *designer) openList() *Dropdown {
	for _, l := range []*Dropdown{&d.saved, &d.kind, &d.around} {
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
		d.brush.size = math.Round(v)
	case slBrushLevel:
		d.brush.setLevel(v)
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
		fail("This computer has no folder for the game's settings, so planets can't be saved.")
		return
	}
	path := filepath.Join(d.dir, planetFile(d.sys.Home.Name))
	if d.path != "" && d.sys.Home.Name == d.base.Home.Name { // a file somebody named keeps its name
		path = d.path
	}
	write := func() {
		if err := d.sys.Save(path); err != nil {
			fail("The system couldn't be saved: " + err.Error())
			return
		}
		d.path, d.base = path, d.sys
		d.note, d.bad = "Saved.", false
		d.list()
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
