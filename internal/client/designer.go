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
	"sync/atomic"
	"time"
	"unicode"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The designer (PD-2, PD-3): a screen of the main menu, opened from the setup
// screen, that makes a solar system: the home planet and up to three moons,
// with sliders for what a planetspec.System holds. The planet or moon itself
// turns beside them, drawn as in a match. This file is the logic and the
// preview; designerdraw.go is the layout and drawing.

// Tab order of the designer. What isn't there now (shown) is passed over.
const (
	dsSaved = iota
	dsDelete
	dsName
	dsBodies // the planet, then a button per moon; the first one free adds a moon
	dsRemove = dsBodies + 1 + planetspec.MaxMoons
	dsSeed   = dsRemove + 1
	dsRandom = dsSeed + 1

	dsSliders = dsRandom + 1 // one per designSliders
	dsSave    = dsSliders + len(designSliders)
	dsBack    = dsSave + 1
	dsUse     = dsBack + 1
	dsCount   = dsUse + 1
)

// designSlider is one number of a planet or moon.
type designSlider struct {
	label      string
	home, moon planetspec.Range // without a home range it is for moons alone
	step       float64
	at         func(designBody) *float64 // nil for Metal, which isn't one
	show       func(float64) string
}

func designPercent(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }
func designWhole(v float64) string   { return fmt.Sprintf("%.0f", v) }
func designDegrees(v float64) string { return fmt.Sprintf("%.0f\u00b0", v+0) }

var designSliders = [6]designSlider{
	{"Size", planetspec.RadiusRange, planetspec.MoonRadiusRange, 50, func(b designBody) *float64 { return b.radius }, designWhole},
	{"Water", planetspec.WaterRange, planetspec.WaterRange, 0.05, func(b designBody) *float64 { return b.water }, designPercent},
	{"Mountains", planetspec.ReliefRange, planetspec.ReliefRange, 0.01, func(b designBody) *float64 { return b.relief }, designPercent},
	{"Metal spots", planetspec.MetalRange, planetspec.MoonMetalRange, 2, nil, designWhole},
	{"Distance", planetspec.Range{}, planetspec.OrbitRange, 250, func(b designBody) *float64 { return b.orbit }, designWhole},
	{"Orbit tilt", planetspec.Range{}, planetspec.TiltRange, 5, func(b designBody) *float64 { return b.tilt }, designDegrees},
}

func (s *designSlider) get(b designBody) float64 {
	if s.at == nil {
		return float64(*b.metal)
	}
	return *s.at(b)
}

func (s *designSlider) set(b designBody, v float64) {
	if s.at == nil {
		*b.metal = int(v)
		return
	}
	*s.at(b) = v
}

// designBody is the numbers of the planet, or of a moon.
type designBody struct {
	seed                  *uint64
	radius, water, relief *float64
	metal                 *int
	orbit, tilt           *float64 // nil for the planet
}

// bodyOf is body i of s: 0 is the planet, then the moons.
func bodyOf(s *planetspec.System, i int) designBody {
	if i == 0 {
		h := &s.Home
		return designBody{&h.Seed, &h.Radius, &h.Water, &h.Relief, &h.Metal, nil, nil}
	}
	m := &s.Moon[i-1]
	return designBody{&m.Seed, &m.Radius, &m.Water, &m.Relief, &m.Metal, &m.Orbit, &m.Tilt}
}

// savedPlanet is a system's file.
type savedPlanet struct {
	path string
	sys  planetspec.System
}

// designer is the designer's state.
type designer struct {
	sys      planetspec.System
	body     int // what the sliders and the picture are for: 0 the planet, then the moons
	seedText string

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
	bodies [1 + planetspec.MaxMoons]Button
	remove Button // the moon that is shown
	random Button
	delete Button // the saved system that is open
	slider [len(designSliders)]Slider
	save   Button
	back   Button
	use    Button

	preview  designPreview
	backdrop bool // the designed planet is what the menu shows, instead of a battle
}

// maxListed is how many saved planets the list shows; more wouldn't fit the
// smallest window.
const maxListed = 10

// open shows sys, with the systems saved in dir to choose from.
func (d *designer) open(sys planetspec.System, dir string) {
	keep, back := d.preview, d.backdrop
	*d = designer{dir: dir, focus: newFocusRing(dsCount), preview: keep, backdrop: back,
		random: Button{Label: "Random"}, remove: Button{Label: "Remove moon"}, delete: Button{Label: "Delete"}, save: Button{Label: "Save"}, back: Button{Label: "Back"}, use: Button{Label: "Use it"}}
	d.set(sys, "")
	d.list()
	d.show()
}

// set replaces the whole system by the one saved at path ("" = a new one).
func (d *designer) set(s planetspec.System, path string) {
	d.sys, d.base, d.path = s, s, path
	d.look(0)
	d.changed()
}

// look turns to body i.
func (d *designer) look(i int) {
	d.body = min(max(i, 0), d.sys.Moons)
	d.seedText = strconv.FormatUint(*bodyOf(&d.sys, d.body).seed, 10)
	for i := range d.slider {
		d.slider[i].Dragging = false
	}
}

// shown reports whether the control at place i of the tab order is there.
func (d *designer) shown(i int) bool {
	switch {
	case i > dsBodies && i < dsRemove:
		return i-dsBodies <= d.sys.Moons+1
	case i == dsRemove:
		return d.body > 0
	case i >= dsSliders && i < dsSave:
		return d.body > 0 || designSliders[i-dsSliders].home != planetspec.Range{}
	}
	return true
}

// press is a click on one of the bodies' buttons.
func (d *designer) press(i int) {
	if i > d.sys.Moons {
		d.sys.Add(d.sys.NewMoon(rand.Uint64N(1_000_000)))
		d.changed()
	}
	d.look(i)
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
	b := bodyOf(&d.sys, d.body)
	for i := range designSliders {
		if !d.shown(dsSliders + i) {
			continue
		}
		s, w := &designSliders[i], &d.slider[i]
		w.Min, w.Max, w.Step, w.Value = s.home.Min, s.home.Max, s.step, s.get(b)
		if d.body > 0 {
			w.Min, w.Max = s.moon.Min, s.moon.Max
		}
	}
	for i := range d.bodies {
		switch {
		case i == 0:
			d.bodies[i].Label = "Planet"
		case i <= d.sys.Moons:
			d.bodies[i].Label = fmt.Sprintf("Moon %d", i)
		default:
			d.bodies[i].Label = "+ Moon"
		}
	}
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
	rest := in
	if d.saved.Open { // it owns the mouse and the keys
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
				d.focus.Cur = dsSeed
			}
		}
	}
	if r := d.saved.Update(in, d.focus.Cur == dsSaved); r.Changed {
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
			d.focus.Cur = dsBodies + i
			d.show()
			return act // what is under the mouse now is something else
		}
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
	b := bodyOf(&d.sys, d.body)
	if d.random.Update(rest, d.focus.Cur == dsRandom).Fired {
		*b.seed = rand.Uint64N(1_000_000)
		d.seedText = strconv.FormatUint(*b.seed, 10)
		d.focus.Cur = dsRandom
		d.changed()
	}
	for i := range designSliders {
		if !d.shown(dsSliders + i) {
			continue
		}
		r := d.slider[i].Update(rest, d.focus.Cur == dsSliders+i)
		if r.Clicked {
			d.focus.Cur = dsSliders + i
		}
		if r.Changed {
			designSliders[i].set(b, math.Round(d.slider[i].Value*1000)/1000)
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
		d.seedText = strconv.FormatUint(*b.seed, 10)
	}
	d.show()
	return act
}

// nameRune reports whether the game's font can show r in a name.
func nameRune(r rune) bool { return r >= ' ' && r <= 'ÿ' && unicode.IsPrint(r) }

// typing is a frame's typing into the field that has the focus: change gets the
// field's text, its most characters and which it takes.
func (d *designer) typing(change func(s string, most int, ok func(rune) bool) string) {
	if d.saved.Open || d.ask != nil {
		return
	}
	switch d.focus.Cur {
	case dsName:
		if s := change(d.sys.Home.Name, planetspec.MaxName, nameRune); s != d.sys.Home.Name {
			d.sys.Home.Name = s
			d.changed()
		}
	case dsSeed:
		if s := change(d.seedText, maxSeedText, isDigit); s != d.seedText {
			d.seedText = s
			d.changed()
			if v, err := strconv.ParseUint(s, 10, 64); err == nil {
				*bodyOf(&d.sys, d.body).seed = v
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

// ---------------------------------------------------------------- preview

// designKey is everything the preview depends on.
type designKey struct {
	home homeKey
	body int
	moon planetspec.Moon // the one to show, wherever it circles; zero for the planet
	q    Quality
}

// homeKey is everything the answer to whether a match works depends on.
type homeKey struct {
	spec    planetspec.Spec // without its name
	seed    uint64          // the match's
	players int
}

// designResult is a planet ready to be shown.
type designResult struct {
	key  designKey
	td   protocol.TerrainData
	err  error // why a match on it wouldn't work
	pm   *planetMesh
	body builtBody // on Low and High
}

// designWork makes a planet on any goroutine: it says what a match on it would
// be like as soon as it knows, long before the ground is ready to be drawn,
// and stops early once stale is true.
type designWork func(stale func() bool, say func(error)) designResult

// designJob is a designWork under way. Its channels hold what it sends, so it
// ends by itself even when nobody asks any more.
type designJob struct {
	key   designKey
	stale atomic.Bool
	said  chan error
	done  chan designResult
}

// designPreview makes planets on another core, one at a time, always the
// newest one asked for. The menu only waits for the upload.
type designPreview struct {
	job  *designJob
	key  designKey // of the planet on the screen, if has
	has  bool
	want designKey // the newest asked for

	judged  homeKey // what verdict is about, if said
	said    bool
	verdict error
}

// poll takes what the job under way has ready.
func (p *designPreview) poll() (r designResult, ok bool) {
	if p.job == nil {
		return r, false
	}
	select {
	case err := <-p.job.said:
		p.judged, p.said, p.verdict = p.job.key.home, true, err
	default:
	}
	select {
	case r = <-p.job.done:
		p.key, p.has, p.job = r.key, true, nil
		p.judged, p.said, p.verdict = r.key.home, true, r.err
		return r, true
	default:
	}
	return r, false
}

// ask is poll, and starts on want if it is another planet and no job is under
// way. prepare runs here and now, the work it returns doesn't, except with
// wait (screenshots), when the planet comes back at once.
func (p *designPreview) ask(want designKey, wait bool, prepare func() designWork) (designResult, bool) {
	p.want = want
	r, ok := p.poll()
	if p.job != nil || p.has && p.key == want {
		return r, ok
	}
	j := &designJob{key: want, said: make(chan error, 1), done: make(chan designResult, 1)}
	work := prepare()
	run := func() { j.done <- work(j.stale.Load, func(err error) { j.said <- err }) }
	p.job = j
	if wait {
		run()
		return p.poll()
	}
	go run()
	return r, ok
}

// drop forgets everything, the job under way included.
func (p *designPreview) drop() {
	if p.job != nil {
		p.job.stale.Store(true)
	}
	*p = designPreview{}
}

// answer is what a match on the planet asked for would be like, once known.
func (p *designPreview) answer() (err error, known bool) {
	if !p.said || p.judged != p.want.home {
		return nil, false
	}
	return p.verdict, true
}

// stillSim shows one body and nothing on it.
type stillSim struct{ snap protocol.Snapshot }

func (s stillSim) Step([]protocol.Command)     {}
func (s stillSim) Snapshot() protocol.Snapshot { return s.snap }

// designSetup is the match the preview is for.
func (a *App) designSetup() GameSetup {
	st := a.menu.setup.parsed()
	s := a.menu.design.sys
	s.Home.Name = "Preview" // a missing name says nothing about the planet
	st.Design, st.Designed = &s, true
	return st
}

// designFrame is a frame of the designer before anything is drawn: typing,
// and the planet.
func (a *App) designFrame() {
	d := &a.menu.design
	d.typing(typed)
	if a.cfg.PreviewPlanet == nil {
		return
	}
	a.takeDesign(d.preview.ask(a.designKey(), a.cfg.ScreenshotPath != "", a.designWork))
}

// designKey is what the designer shows now.
func (a *App) designKey() designKey {
	d, st := &a.menu.design, a.designSetup()
	key := designKey{home: homeKey{st.Design.Home, st.Seed, st.Players()}, body: d.body, q: a.quality}
	if d.body > 0 {
		key.moon = st.Design.Moon[d.body-1]
		key.moon.Orbit, key.moon.Tilt = planetspec.OrbitRange.Min, 0 // another orbit is no other moon
	}
	return key
}

// designWork is making it.
func (a *App) designWork() designWork {
	key, st, p := a.designKey(), a.designSetup(), &a.menu.design.preview
	verdict, known := p.verdict, p.said && p.judged == key.home
	home, show := a.cfg.PreviewPlanet(st, 1), a.cfg.PreviewPlanet(st, protocol.BodyID(key.body+1))
	return func(stale func() bool, say func(error)) designResult {
		r := designResult{key: key, err: verdict}
		if key.body == 0 {
			r.td, r.err = show()
		} else {
			if !known { // the moon has no say in this, but the line under the sliders does
				_, r.err = home()
			}
			r.td, _ = show()
		}
		say(r.err)
		if stale() {
			return r
		}
		r.pm = buildPlanetMesh(r.td, key.body > 0)
		if key.q != QualityClassic && !stale() {
			r.body = buildLookBody(r.pm, key.body > 0, key.q)
		}
		return r
	}
}

// takeDesign shows a planet that has just been finished, unless the graphics
// quality has changed since.
func (a *App) takeDesign(r designResult, ok bool) {
	switch {
	case ok && r.key.q == a.quality:
		a.showDesign(r)
	case ok:
		a.menu.design.preview.has = false
	}
}

// showDesign puts a finished planet behind the menu.
func (a *App) showDesign(r designResult) {
	a.swapGame(stillSim{protocol.Snapshot{Bodies: []protocol.BodyState{{ID: r.td.Body, Radius: r.td.Radius}}}}, []protocol.TerrainData{r.td}, func() {
		r.pm.upload(a.light)
		a.planets = append(a.planets, r.pm)
		if a.lookOn() {
			a.look.uploadBody(r.td.Body, r.body)
		}
	})
	a.menu.design.backdrop = true
	a.sys = systemCam{}
	a.turnMenuPlanet(0)
}

// designDist is how far the camera is from a designed planet: small ones look
// small beside large ones, but not lost.
func designDist(radius float64) float64 { return 1.9*radius + 1050 }

// turnMenuPlanet turns the menu's planet. The sun goes with the camera around
// a designed one, so the side in view is always lit.
func (a *App) turnMenuPlanet(frame float64) {
	speed := 0.04
	if a.menu.design.backdrop {
		speed = 0.12
	}
	a.cam.Orbit(frame*speed, 0)
	if !a.menu.design.backdrop {
		return
	}
	a.cam.Dist = mathx.Clamp(designDist(a.bodyRadius(a.focus)), a.cam.MinDist, a.cam.MaxDist)
	c := a.cam.Camera3D()
	at, up := mvec(c.Position).Sub(mvec(c.Target)).Norm(), mvec(c.Up).Norm()
	sun := at.Add(up.Scale(0.55)).Add(at.Cross(up).Norm().Scale(0.75)).Norm() // over the left shoulder
	LookSunDir = &sun
}

// dropBackdrop ends the designed planet's light before another game shows, and
// the work on one that would come too late.
func (a *App) dropBackdrop() {
	if a.menu.design.backdrop {
		a.menu.design.backdrop, LookSunDir = false, nil
	}
	a.menu.design.preview.drop()
}

// ---------------------------------------------------------------- the menu's side

// planetDir is where designed planets are saved: beside the settings.
func (a *App) planetDir() string {
	if a.cfg.SettingsPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.cfg.SettingsPath), "planets")
}

// systems are the systems to choose from for a match: the premade ones, then
// those made here, the newest first.
func (a *App) systems() []planetspec.System {
	out := planetspec.Premade()
	d := designer{dir: a.planetDir()}
	d.list()
	for _, f := range d.files {
		out = append(out, f.sys)
	}
	return out
}

// openDesigner opens the designer where it was left, or on a new planet.
func (a *App) openDesigner() {
	d := &a.menu.design
	s, base, path := d.sys, d.base, d.path
	if s == (planetspec.System{}) {
		s = newPlanet()
		base = s
	}
	d.open(s, a.planetDir())
	d.base, d.path = base, path
	a.menu.seedFocus = false
	a.menu.push(mmDesign)
}

// quitMenu is Quit on the main menu. It goes back to a planet that isn't saved
// and asks first.
func (a *App) quitMenu() {
	d := &a.menu.design
	quit := func() { a.quit = true }
	if !d.unsaved() || a.planetDir() == "" {
		quit()
		return
	}
	a.menu.push(mmSetup)
	a.openDesigner()
	d.question(fmt.Sprintf("%s isn't saved.", d.title()), designAnswer{"Save", func() { d.store(quit) }}, designAnswer{label: "Cancel"}, designAnswer{"Quit", quit})
}

// useDesign is the designer's Use it: the setup plays on this planet.
func (a *App) useDesign() {
	s := a.menu.design.sys
	a.menu.setup.Design, a.menu.setup.Designed = &s, true
	a.menuEscape()
}

// textFocus reports whether the keys go to a text field of the menu.
func (a *App) textFocus() bool {
	switch a.menu.top() {
	case mmDesign:
		return a.menu.design.focus.Cur == dsName || a.menu.design.focus.Cur == dsSeed
	case mmSetup, mmLobby:
		return a.menu.seedFocus
	case mmOnline:
		return a.menu.online.typing()
	}
	return false
}

// demoDesign opens the designer for a screenshot (Config.DemoMenu):
// "designer", "designer-moon" (its second moon), "designer-close" (two moons
// too close together), "designer-islands" (a planet that is refused),
// "designer-small", "designer-unsaved" (the question before changes are
// dropped) or "setup-designed" (the setup screen with a designed system).
func (m *mainMenu) demoDesign(demo string) {
	s := planetspec.Spec{Name: "Highlands", Seed: 2, Radius: 500, Water: 0.3, Relief: 0.09, Metal: 30}.System()
	s.Add(planetspec.Moon{Seed: 5, Radius: 250, Water: 0.2, Relief: 0.08, Metal: 12, Orbit: 2000, Tilt: 15})
	s.Add(planetspec.Moon{Seed: 8, Radius: 350, Water: 0.4, Relief: 0.05, Metal: 18, Orbit: 4000, Tilt: -10})
	body := 0
	switch demo {
	case "designer", "designer-unsaved":
	case "designer-moon":
		body = 2
	case "designer-close":
		body, s.Moon[1].Orbit = 2, 2250
	case "designer-islands":
		s = planetspec.Spec{Name: "Archipelago", Seed: 3, Radius: 650, Water: 0.7, Relief: 0.05, Metal: 30}.System()
	case "designer-small":
		s = planetspec.Spec{Name: "Pebble", Seed: 5, Radius: 300, Water: 0.2, Relief: 0.12, Metal: 20}.System()
	case "setup-designed", "setup-systems":
		m.push(mmSetup)
		m.setup.Design, m.setup.Designed = &s, true
		m.design.sys = s
		return
	default:
		return
	}
	m.push(mmSetup)
	m.push(mmDesign)
	m.design.open(s, "")
	m.design.look(body)
	if demo == "designer-unsaved" {
		m.design.sys.Home.Water = 0.4
		m.design.openSaved("")
	}
}
