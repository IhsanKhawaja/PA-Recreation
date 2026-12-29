package client

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

func openTestDesigner(dir string) *designer {
	d := &designer{}
	d.open(planetspec.Default().System(), dir)
	d.layout(1280, 800)
	return d
}

// answerWith clicks a button of the question, once it takes clicks.
func answerWith(t *testing.T, d *designer, label string) {
	t.Helper()
	if d.ask == nil {
		t.Fatalf("no question to answer with %s", label)
	}
	d.ask.at = time.Time{}
	for i, a := range d.ask.answers {
		if a.label == label {
			d.update(clickAt(d.buttons()[i].R))
			return
		}
	}
	t.Fatalf("no answer %s to %q", label, d.ask.text)
}

func clickAt(r wRect) wInput {
	return wInput{MouseX: r.X + r.W/2, MouseY: r.Y + r.H/2, Down: true, Pressed: true}
}

// Every control is in the panel, apart from the others, and has a place in
// the tab order; the panel and the longest list fit the smallest window.
func TestDesignerLayout(t *testing.T) {
	d := openTestDesigner("")
	l := d.layout(1280, 800)
	rects := []wRect{d.saved.R, d.delete.R, d.name, d.remove.R, d.seed, d.random.R, d.save.R, d.back.R, d.use.R}
	for _, b := range d.bodies {
		rects = append(rects, b.R)
	}
	for _, s := range d.slider {
		rects = append(rects, s.R)
	}
	if len(rects) != dsCount {
		t.Errorf("%d controls, %d in the tab order", len(rects), dsCount)
	}
	for i, r := range rects {
		if r.X < l.panel.X || r.Y < l.panel.Y || r.X+r.W > l.panel.X+l.panel.W || r.Y+r.H > l.panel.Y+l.panel.H {
			t.Errorf("control %d is outside the panel: %+v", i, r)
		}
		for j, o := range rects[:i] {
			if r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
				t.Errorf("controls %d and %d overlap", i, j)
			}
		}
	}
	if l.orbits.X < designPanelRight || l.orbits.X+l.orbits.W > 1280 || l.orbits.Y+l.orbits.H > 800 {
		t.Errorf("the map is at %+v", l.orbits)
	}
	if l.panel.Y < 0 || l.panel.Y+l.panel.H > 800 {
		t.Errorf("the panel doesn't fit: %+v", l.panel)
	}
	if end := d.saved.R.Y + d.saved.R.H*float32(maxListed+2); end > 800 {
		t.Errorf("the list of saved planets ends at %v", end)
	}
}

func TestDesignerControls(t *testing.T) {
	d := openTestDesigner("")
	d.sys.Add(d.sys.NewMoon(4))
	for body := range 2 { // the planet, then its moon
		d.update(clickAt(d.bodies[body].R))
		for i := range designSliders { // each slider moves its own number, to both ends
			s := &designSliders[i]
			limits := s.home
			if body > 0 {
				limits = s.moon
			} else if s.home == (planetspec.Range{}) {
				if d.shown(dsSliders + i) {
					t.Errorf("%s is there for the planet", s.label)
				}
				continue
			}
			before := d.sys
			now, was := bodyOf(&d.sys, body), bodyOf(&before, body)
			r := d.slider[i].R
			d.update(wInput{MouseX: r.X + r.W - 0.01, MouseY: r.Y + 5, Down: true, Pressed: true})
			if got := s.get(now); got != limits.Max {
				t.Errorf("%s at the right end is %v, want %v", s.label, got, limits.Max)
			}
			d.update(wInput{}) // let go
			s.set(now, s.get(was))
			if d.sys != before {
				t.Errorf("%s changed something else: %+v", s.label, d.sys)
			}
			d.focus.Cur = dsSliders + i
			d.update(wInput{Keys: []wKey{wkRight}})
			if got := s.get(now); math.Abs(got-s.get(was)-s.step) > 1e-9 {
				t.Errorf("%s: one step from %v gives %v", s.label, s.get(was), got)
			}
		}
	}
	d.update(clickAt(d.bodies[0].R))
	if err := d.sys.Check(); err != nil {
		t.Error(err)
	}
	seed := d.sys.Home.Seed
	for range 5 { // one in a million is the same
		d.update(clickAt(d.random.R))
	}
	if d.sys.Home.Seed == seed || d.seedText == "1" {
		t.Error("Random leaves the seed")
	}
	if d.update(clickAt(d.back.R)) != maBack || d.update(clickAt(d.use.R)) != maUse {
		t.Error("Back and Use it don't fire")
	}
	d.focus.Cur = dsUse
	if d.update(wInput{Keys: []wKey{wkEnter}}) != maUse {
		t.Error("Enter on Use it doesn't fire")
	}
	d.sys.Home.Name = ""
	if d.update(clickAt(d.use.R)) != maNone {
		t.Error("a planet without a name can be used")
	}
	if s, bad := d.status(); !bad || s != "The planet has no name." {
		t.Errorf("status %q", s)
	}
}

func TestDesignerTyping(t *testing.T) {
	d := openTestDesigner("")
	put := func(text string) func(string, int, func(rune) bool) string {
		return func(s string, most int, ok func(rune) bool) string {
			for _, r := range text {
				if ok(r) && len([]rune(s)) < most {
					s += string(r)
				}
			}
			return s
		}
	}
	d.typing(put("x")) // nothing has the focus
	d.update(clickAt(d.name))
	d.typing(put(" 7é\n漢"))
	if d.sys.Home.Name != "My planet 7é" {
		t.Errorf("name %q", d.sys.Home.Name)
	}
	d.typing(put(strings.Repeat("a", 50)))
	if err := d.sys.Check(); err != nil {
		t.Errorf("a long name: %v", err)
	}
	d.update(clickAt(d.seed))
	d.typing(put("2x3"))
	if d.sys.Home.Seed != 123 {
		t.Errorf("seed %d, want 123", d.sys.Home.Seed)
	}
	d.typing(put(strings.Repeat("9", 40)))
	if len(d.seedText) != maxSeedText || d.sys.Home.Seed < 1e18 {
		t.Errorf("seed %q is %d", d.seedText, d.sys.Home.Seed)
	}
	d.typing(func(string, int, func(rune) bool) string { return "" })
	d.update(clickAt(d.name))
	if d.seedText != strconv.FormatUint(d.sys.Home.Seed, 10) {
		t.Errorf("an empty field stays: seed %d", d.sys.Home.Seed)
	}
}

func TestDesignerSaves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "planets")
	d := openTestDesigner(dir)
	d.sys.Home.Name = "Mars II"
	d.update(clickAt(d.save.R))
	got, err := planetspec.Load(filepath.Join(dir, "mars-ii.json"))
	if err != nil || got != d.sys || d.bad {
		t.Fatalf("saved %+v, %v; %q", got, err, d.note)
	}
	d.sys.Home.Water = 0.5 // the same planet again: no question
	d.update(clickAt(d.save.R))
	if got, _ := planetspec.Load(d.path); got.Home.Water != 0.5 {
		t.Error("saving a second time kept the old planet")
	}

	other := openTestDesigner(dir) // another planet of that name
	other.sys.Home.Name = "mars ii"
	other.update(clickAt(other.save.R))
	if s, _ := other.status(); s != "Mars II is already saved. Replace it?" {
		t.Errorf("no question before replacing: %q", s)
	}
	before := other.sys
	other.update(clickAt(other.random.R)) // nothing else works meanwhile
	other.typing(func(string, int, func(rune) bool) string { return "x" })
	other.update(clickAt(other.use.R)) // no such answer
	if other.ask == nil || other.sys != before {
		t.Error("the question doesn't wait")
	}
	other.update(wInput{Keys: []wKey{wkEnter}}) // on Cancel
	if got, _ := planetspec.Load(d.path); got != d.sys || other.ask != nil {
		t.Error("Enter replaced the planet, or left the question")
	}
	other.update(clickAt(other.save.R))
	for _, b := range other.buttons() { // the second half of a double click
		other.update(clickAt(b.R))
	}
	if got, _ := planetspec.Load(d.path); got != d.sys || other.ask == nil {
		t.Error("a double click answered the question")
	}
	answerWith(t, other, "Replace")
	if got, _ := planetspec.Load(d.path); got != other.sys {
		t.Error("Replace didn't")
	}
	mars := other.sys
	other.sys.Home.Name = "Venus"
	other.update(clickAt(other.save.R))
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(d.path, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "junk.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	d = openTestDesigner(dir) // newest first, without the junk
	if want := []string{"New", "Venus", "mars ii"}; !slices.Equal(d.saved.Options, want) {
		t.Fatalf("list %v, want %v", d.saved.Options, want)
	}
	d.update(clickAt(d.saved.R))
	d.update(clickAt(d.saved.ItemRect(2)))
	if d.sys != mars || d.path == "" || d.saved.Sel != 2 {
		t.Errorf("picked %+v from %q", d.sys, d.path)
	}
	d.focus.Cur = dsSliders // a change would be lost
	d.update(wInput{Keys: []wKey{wkRight}})
	changed := d.sys
	pickNew := func() {
		d.update(clickAt(d.saved.R))
		d.update(clickAt(d.saved.ItemRect(0)))
	}
	pickNew()
	if s, _ := d.status(); s != "mars ii has changes that aren't saved." || d.sys != changed {
		t.Fatalf("no question before dropping changes: %q", s)
	}
	answerWith(t, d, "Cancel")
	if d.sys != changed || d.saved.Sel != 2 || d.ask != nil {
		t.Error("Cancel opened the other planet")
	}
	pickNew()
	answerWith(t, d, "Save") // and then the new one
	if got, _ := planetspec.Load(filepath.Join(dir, "mars-ii.json")); got != changed || d.path != "" {
		t.Errorf("saved %+v, open %q", got, d.path)
	}
	d.sys.Home.Water = 0.11
	d.update(clickAt(d.saved.R))
	d.update(clickAt(d.saved.ItemRect(1))) // the one just saved is the newest
	answerWith(t, d, "Drop them")
	if d.sys != changed {
		t.Errorf("dropping the changes opened %+v", d.sys)
	}

	d.update(clickAt(d.delete.R))
	if s, _ := d.status(); s != "Delete mars ii for good?" {
		t.Errorf("no question before deleting: %q", s)
	}
	answerWith(t, d, "Cancel")
	if _, err := os.Stat(d.path); err != nil {
		t.Error("Cancel deleted it")
	}
	d.update(clickAt(d.delete.R))
	answerWith(t, d, "Delete")
	if _, err := os.Stat(filepath.Join(dir, "mars-ii.json")); !os.IsNotExist(err) || d.path != "" || slices.Contains(d.saved.Options, "mars ii") {
		t.Errorf("not deleted: %v, list %v", err, d.saved.Options)
	}
	if d.unsaved() {
		t.Error("a new planet counts as unsaved changes")
	}
	d.update(clickAt(d.delete.R)) // nothing to delete
	if left, _ := filepath.Glob(filepath.Join(dir, "*.json")); d.ask != nil || len(left) != 2 {
		t.Errorf("left: %v", left)
	}
	if d.path != "" || d.sys.Home.Name != planetspec.Default().Name {
		t.Errorf("New gives %+v from %q", d.sys, d.path)
	}

	d.sys.Home.Name = "Islands"
	d.update(clickAt(d.save.R))
	d.preview.said, d.preview.verdict = true, errors.New("separate islands: try less water")
	if s, bad := d.status(); s != "Saved. Separate islands. Try less water." || !bad {
		t.Errorf("a saved planet that can't be played: %q", s)
	}

	nowhere := openTestDesigner("")
	nowhere.update(clickAt(nowhere.save.R))
	if !nowhere.bad {
		t.Error("saving nowhere says nothing")
	}
}

// By keyboard: Enter raises a question and doesn't answer it, and the keys go
// back to where they were.
func TestDesignerAsksByKeyboard(t *testing.T) {
	dir := t.TempDir()
	mars, venus := planetspec.Default().System(), planetspec.Default().System()
	mars.Home.Name, venus.Home.Name = "Mars", "Venus"
	for _, s := range []planetspec.System{mars, venus} {
		if err := s.Save(filepath.Join(dir, planetFile(s.Home.Name))); err != nil {
			t.Fatal(err)
		}
	}
	a := menuApp()
	a.cfg.SettingsPath = filepath.Join(filepath.Dir(dir), "settings.json")
	a.menu.push(mmSetup)
	a.openDesigner()
	d := &a.menu.design
	enter := wInput{Keys: []wKey{wkEnter}}
	for _, c := range []struct {
		at    int
		setup func()
	}{
		{dsDelete, func() { d.dir = dir; d.list(); d.set(mars, filepath.Join(dir, "mars.json")) }},
		{dsSave, func() { d.set(venus, ""); d.sys.Home.Water = 0.2; d.dir = dir }},
	} {
		c.setup()
		d.layout(1280, 800)
		d.focus.Cur = c.at
		if act := d.update(enter); act != maNone || d.ask == nil {
			t.Fatalf("Enter on %d: action %d, question %v", c.at, act, d.ask)
		}
		a.menuEscape()
		if d.ask != nil || d.focus.Cur != c.at || a.menu.top() != mmDesign {
			t.Errorf("Esc: question %v, focus %d, screen %d", d.ask, d.focus.Cur, a.menu.top())
		}
		d.update(enter)
		d.update(wInput{Keys: []wKey{wkTab}})
		d.update(wInput{Keys: []wKey{wkTab}}) // round, back to Cancel
		if act := d.update(enter); c.at == dsDelete && (act != maNone || d.ask != nil || d.focus.Cur != c.at) {
			t.Errorf("Cancel by key: action %d, question %v, focus %d", act, d.ask, d.focus.Cur)
		}
		if d.ask != nil {
			d.unask()
		}
	}
	for _, s := range []planetspec.System{mars, venus} {
		if got, err := planetspec.Load(filepath.Join(dir, planetFile(s.Home.Name))); err != nil || got != s {
			t.Errorf("%s is now %+v, %v", s.Home.Name, got, err)
		}
	}
}

// What was made out of a planet survives deleting it; saving under a taken
// name goes on to the planet that was picked; a save that fails doesn't.
func TestDesignerKeepsWork(t *testing.T) {
	dir := t.TempDir()
	mars, venus := planetspec.Default().System(), planetspec.Default().System()
	mars.Home.Name, venus.Home.Name, venus.Home.Metal = "Mars", "Venus", 40
	put := func() {
		for file, s := range map[string]planetspec.System{"by-hand.json": mars, "venus.json": venus} {
			if err := s.Save(filepath.Join(dir, file)); err != nil {
				t.Fatal(err)
			}
		}
	}
	put()
	hand, ven := filepath.Join(dir, "by-hand.json"), filepath.Join(dir, "venus.json")
	d := openTestDesigner(dir)
	d.openSaved(hand)
	if d.unsaved() || d.sys != mars {
		t.Fatalf("opened %+v", d.sys)
	}
	d.sys.Home.Water = 0.5
	d.update(clickAt(d.save.R)) // in its own file, without a question
	if got, _ := planetspec.Load(hand); d.ask != nil || got.Home.Water != 0.5 || len(d.files) != 2 {
		t.Errorf("saved %+v, %d files", got, len(d.files))
	}

	d.sys.Home.Name = "Jupiter"
	if !d.unsaved() {
		t.Error("a new name isn't a change")
	}
	d.update(clickAt(d.delete.R))
	answerWith(t, d, "Delete")
	if _, err := os.Stat(hand); !os.IsNotExist(err) || d.sys.Home.Name != "Jupiter" || d.path != "" || !d.unsaved() {
		t.Errorf("after deleting Mars: %+v, unsaved %v, %v", d.sys, d.unsaved(), err)
	}

	put()
	d.list()
	d.sys.Home.Name = "venus" // taken
	mine := d.sys
	d.openSaved(hand)
	answerWith(t, d, "Save")
	if d.sys != mine {
		t.Error("the other planet opened before this one was saved")
	}
	answerWith(t, d, "Replace")
	if got, _ := planetspec.Load(ven); got != mine || d.sys != mars {
		t.Errorf("saved %+v, open %+v", got, d.sys)
	}

	d.sys.Home.Name = "" // can't be saved
	mine = d.sys
	d.openSaved(ven)
	answerWith(t, d, "Save")
	if d.sys != mine || !d.bad {
		t.Error("a planet that couldn't be saved is gone")
	}
}

// Quit goes back to a planet that isn't saved.
func TestQuitAsks(t *testing.T) {
	a := menuApp()
	a.cfg.SettingsPath = filepath.Join(t.TempDir(), "settings.json")
	quit := func() { a.menu.action = maQuit; a.menuFrame() }
	a.menu.push(mmSetup)
	a.openDesigner()
	d := &a.menu.design
	d.sys.Home.Name = "Mars"
	a.menuEscape()
	a.menuEscape()
	quit()
	if a.quit || a.menu.top() != mmDesign || d.ask == nil {
		t.Fatalf("quit %v, screen %d", a.quit, a.menu.top())
	}
	d.layout(1280, 800)
	answerWith(t, d, "Cancel")
	if a.quit {
		t.Error("Cancel quits")
	}
	a.menuEscape()
	a.menuEscape()
	quit()
	d.layout(1280, 800)
	answerWith(t, d, "Save")
	if _, err := planetspec.Load(filepath.Join(a.planetDir(), "mars.json")); err != nil || !a.quit {
		t.Errorf("Save: quit %v, %v", a.quit, err)
	}
	b := menuApp()
	b.menu.action = maQuit
	if b.menuFrame(); !b.quit {
		t.Error("Quit asks without a reason")
	}
}

func TestPlanetFile(t *testing.T) {
	for name, want := range map[string]string{"Mars II": "mars-ii.json", " ../../etc ": "etc.json", "a/b\\c": "a-b-c.json", "x!!": "x.json"} {
		if got := planetFile(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
	if a, b := planetFile("éé"), planetFile("!!"); a == b || !strings.HasPrefix(a, "planet-") {
		t.Errorf("%q and %q", a, b)
	}
}

func TestSentence(t *testing.T) {
	if got := sentence(errors.New("too little land: try less water")); got != "Too little land. Try less water." {
		t.Error(got)
	}
}

// While one planet is being made, only the newest of those asked for
// meanwhile is made after it, and one on the screen is not made again. What a
// match would be like is known before the planet is ready.
func TestDesignPreview(t *testing.T) {
	var p designPreview
	gate, made := make(chan bool), []float64{}
	want := func(r float64) designKey { return designKey{home: homeKey{spec: planetspec.Spec{Radius: r}}} }
	ask := func(k designKey, wait bool) (designResult, bool) {
		return p.ask(k, wait, func() designWork {
			return func(stale func() bool, say func(error)) designResult {
				err := fmt.Errorf("planet %v", k.home.spec.Radius)
				say(err)
				<-gate
				made = append(made, k.home.spec.Radius)
				if stale() {
					made = append(made, -1)
				}
				return designResult{key: k, err: err}
			}
		})
	}
	until := func(what string, ok func() bool) {
		t.Helper()
		for range 5000 {
			if ok() {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal(what)
	}
	ask(want(1), false)
	until("no answer before the planet", func() bool { ask(want(1), false); _, known := p.answer(); return known })
	for r := 2.0; r <= 5; r++ {
		if _, ok := ask(want(r), false); ok {
			t.Fatal("a planet before it was made")
		}
	}
	if err, known := p.answer(); known {
		t.Errorf("the answer for planet 1 is taken for planet 5's: %v", err)
	}
	var got []float64
	take := func() bool {
		r, ok := ask(want(5), false)
		if ok {
			got = append(got, r.key.home.spec.Radius)
		}
		return ok
	}
	gate <- true
	until("no first planet", take)
	gate <- true
	until("no second planet", take)
	ask(want(5), false)
	if p.job != nil || !slices.Equal(got, []float64{1, 5}) || !slices.Equal(made, []float64{1, 5}) {
		t.Errorf("made %v, got %v, still at work: %v", made, got, p.job != nil)
	}
	if err, known := p.answer(); !known || err.Error() != "planet 5" {
		t.Errorf("answer %v, %v", err, known)
	}
	go func() { gate <- true }()
	if r, ok := ask(want(7), true); !ok || r.key != want(7) {
		t.Error("a screenshot doesn't wait for its planet")
	}

	ask(want(8), false) // left before it is ready
	job := p.job
	p.drop()
	gate <- true
	<-job.done
	if _, ok := p.poll(); ok || p.has || made[len(made)-1] != -1 {
		t.Errorf("dropped work goes on: made %v, %+v", made, p)
	}
}

func menuApp() *App {
	a := &App{menu: newMainMenu(true, ""), settings: DefaultSettings(), keys: DefaultActionMap()}
	a.cfg.MenuBackground = func() (Sim, []protocol.TerrainData) { return stillSim{}, nil }
	return a
}

// Leaving the designer keeps what was designed, and the main menu gets its
// battle and its light back.
func TestLeavingTheDesigner(t *testing.T) {
	a := menuApp()
	a.menu.push(mmSetup)
	a.openDesigner()
	d := &a.menu.design
	d.sys.Home.Name, d.sys.Home.Water = "Kept", 0.55
	d.path = "kept.json"
	a.menuEscape()
	a.openDesigner()
	if d.path != "kept.json" {
		t.Error("the planet's file is forgotten")
	}
	if !d.unsaved() {
		t.Error("the changes count as saved after coming back")
	}
	d.openSaved("")
	if a.menuEscape(); a.menu.top() != mmDesign || d.ask != nil {
		t.Error("Esc doesn't take the question back")
	}
	if d.sys.Home.Name != "Kept" || d.sys.Home.Water != 0.55 {
		t.Errorf("reopened on %+v", d.sys)
	}
	d.backdrop = true
	a.turnMenuPlanet(0.1)
	if LookSunDir == nil {
		t.Fatal("no light of its own")
	}
	a.useDesign()
	if a.menu.top() != mmSetup || !a.menu.setup.Designed || a.menu.setup.Design.Home.Name != "Kept" || !d.backdrop {
		t.Errorf("after Use it: %+v", a.menu.setup)
	}
	d.sys.Home.Water = 0.1 // designing on doesn't change the one in use
	if a.menu.setup.Design.Home.Water != 0.55 {
		t.Error("the setup's planet changed with the designer's")
	}
	a.menuEscape()
	if a.menu.top() != mmMain || d.backdrop || LookSunDir != nil {
		t.Errorf("main menu: screen %d, backdrop %v, sun %v", a.menu.top(), d.backdrop, LookSunDir)
	}
}

// Start says why a match on the designed planet wouldn't work, and starts one
// that would, seen from the usual side.
func TestStartOnDesign(t *testing.T) {
	a := menuApp()
	bad, started := true, 0
	a.cfg.PreviewPlanet = func(GameSetup, protocol.BodyID) func() (protocol.TerrainData, error) {
		return func() (protocol.TerrainData, error) {
			if bad {
				return protocol.TerrainData{}, errors.New("no land: try less water")
			}
			return protocol.TerrainData{}, nil
		}
	}
	a.cfg.NewGame = func(GameSetup) (Sim, []protocol.TerrainData) { started++; return stillSim{}, nil }
	a.menu.push(mmSetup)
	a.openDesigner()
	a.useDesign()
	a.menu.design.backdrop = true
	a.cam = NewOrbitCamera(500)
	a.cam.Orbit(1, 2)
	a.menu.action = maStart
	a.menuFrame()
	if started != 0 || a.menu.notice != "No land. Try less water." || a.menu.top() != mmSetup {
		t.Errorf("started %d, said %q", started, a.menu.notice)
	}
	bad = false
	a.menu.action = maStart
	a.menuFrame()
	if started != 1 || a.menuOn() || a.menu.design.backdrop || LookSunDir != nil {
		t.Errorf("started %d, menu on %v, sun %v", started, a.menuOn(), LookSunDir)
	}
	if want := NewOrbitCamera(500); a.cam.Dir != want.Dir || a.cam.Dist != want.Dist {
		t.Error("the match begins with the designer's camera")
	}
}

// A letter typed into a field does nothing else, whatever it is bound to.
func TestTypingIsNotAShortcut(t *testing.T) {
	a := menuApp()
	if err := a.keys.Rebind(ActMenu, rl.KeyP); err != nil {
		t.Fatal(err)
	}
	a.menu.push(mmSetup)
	a.openDesigner()
	a.menu.design.focus.Cur = dsName
	a.pressed = []int32{rl.KeyP}
	a.menuKeys()
	if a.menu.top() != mmDesign {
		t.Fatal("typing p closed the designer")
	}
	a.pressed = []int32{rl.KeyEscape}
	a.menuKeys()
	if a.menu.top() != mmSetup {
		t.Error("Esc doesn't close it")
	}
}

// The setup screen offers the premade systems, the saved ones and the one just
// designed beside the sizes.
func TestSetupWithDesign(t *testing.T) {
	st, u := defaultSetup(), newSetupUI()
	l := u.layout(1280, 800)
	u.show(&st)
	first := len(SizeNames) + len(planetspec.Premade())
	if len(u.size.Options) != first || st.System() != nil {
		t.Errorf("before designing: %v", u.size.Options)
	}
	if u.update(&st, l.seed, clickAt(u.design.R)) != maDesign {
		t.Error("Design doesn't open the designer")
	}
	s := planetspec.Default().System()
	st.Design, st.Designed = &s, true
	u.show(&st)
	if u.size.Sel != first || u.size.Options[first] != s.Home.Name || len(SizeNames) != 3 || st.System() == nil || st.OwnMoons() != 0 {
		t.Errorf("designed: %v, chosen %d", u.size.Options, u.size.Sel)
	}
	pick := func(i int) {
		t.Helper()
		u.update(&st, l.seed, clickAt(u.size.R))
		for u.size.Open && u.size.ItemRect(i).H == 0 {
			in := wInput{Wheel: -1, MouseX: u.size.R.X, MouseY: u.size.R.Y}
			if i < u.size.top {
				in.Wheel = 1
			}
			u.update(&st, l.seed, in)
		}
		u.update(&st, l.seed, clickAt(u.size.ItemRect(i)))
	}
	pick(2)
	if st.Designed || st.Size != 2 || st.System() != nil {
		t.Errorf("Large chosen: %+v", st)
	}
	pick(first)
	if !st.Designed || st.Size != 2 || *st.Design != s {
		t.Errorf("the design chosen again: %+v", st)
	}
	pick(3)
	if !st.Designed || *st.Design != planetspec.Premade()[0] || u.size.Sel != 3 || st.OwnMoons() != 2 {
		t.Errorf("the first premade system chosen: %+v", st)
	}
	was := st.Planets
	u.update(&st, l.seed, clickAt(u.planets.R)) // the system has its own
	if u.planets.Open || st.Planets != was {
		t.Error("the number of planets can be changed for a system that says")
	}
	u.focus.Cur = suDesign
	u.update(&st, l.seed, keys(wkTab))
	if u.focus.Cur != suMetal {
		t.Errorf("Tab went to %d", u.focus.Cur)
	}
}

// Moons are added, turned to, changed and removed one by one, and saved with
// the planet.
func TestDesignerMoons(t *testing.T) {
	dir := t.TempDir()
	d := openTestDesigner(dir)
	for n := 1; n <= planetspec.MaxMoons; n++ {
		d.update(clickAt(d.bodies[n].R))
		if d.sys.Moons != n || d.body != n || d.seedText != strconv.FormatUint(d.sys.Moon[n-1].Seed, 10) {
			t.Fatalf("after adding moon %d: %d moons, looking at %d", n, d.sys.Moons, d.body)
		}
		if err := d.sys.Check(); err != nil {
			t.Fatalf("moon %d: %v", n, err)
		}
	}
	d.update(clickAt(d.random.R))
	d.update(clickAt(d.seed))
	d.typing(func(string, int, func(rune) bool) string { return "77" })
	if d.sys.Moon[2].Seed != 77 || d.sys.Home.Seed != 1 || d.sys.Moon[0].Seed == 77 {
		t.Errorf("a moon's seed: %+v", d.sys)
	}
	d.sys.Home.Name = "Three"
	d.update(clickAt(d.save.R))
	if got, err := planetspec.Load(d.path); err != nil || got != d.sys {
		t.Errorf("saved %+v, %v", got, err)
	}
	d.sys.Moon[1].Orbit = d.sys.Moon[0].Orbit
	if s, bad := d.status(); !bad || s != "Moons 1 and 2 are too close together. Move one of them." {
		t.Errorf("status %q", s)
	}
	if d.update(clickAt(d.use.R)) != maNone {
		t.Error("a system whose moons meet can be used")
	}
	third := d.sys.Moon[2]
	d.update(clickAt(d.bodies[2].R))
	d.update(clickAt(d.remove.R))
	if d.sys.Moons != 2 || d.sys.Moon[1] != third || d.body != 1 || d.sys.Check() != nil {
		t.Errorf("after removing the second moon, looking at %d: %+v", d.body, d.sys)
	}
	d.update(clickAt(d.bodies[0].R))
	d.update(clickAt(d.remove.R)) // not there for the planet
	if d.sys.Moons != 2 {
		t.Error("removed a moon while looking at the planet")
	}
	d.focus.Cur = -1
	seen := map[int]bool{}
	for range 2 * dsCount { // Tab reaches what is there and nothing else
		d.update(keys(wkTab))
		if !d.shown(d.focus.Cur) {
			t.Fatalf("Tab went to %d, which isn't there", d.focus.Cur)
		}
		seen[d.focus.Cur] = true
	}
	want := 0
	for i := range dsCount {
		if d.shown(i) {
			want++
		}
	}
	if len(seen) != want {
		t.Errorf("Tab reaches %d controls, %d are there", len(seen), want)
	}
	d.focus.Cur = dsSave
	d.update(keys(wkBackTab))
	if d.focus.Cur != dsSliders+3 {
		t.Errorf("Shift+Tab from Save went to %d", d.focus.Cur)
	}
}

// The preview makes the body that is shown, and asks about the match only
// when that isn't known yet: a moon doesn't change the answer.
func TestPreviewOfMoons(t *testing.T) {
	a := menuApp()
	a.quality = QualityClassic
	var asked []protocol.BodyID
	a.cfg.ScreenshotPath = "x" // wait for each
	a.cfg.PreviewPlanet = func(_ GameSetup, b protocol.BodyID) func() (protocol.TerrainData, error) {
		return func() (protocol.TerrainData, error) {
			asked = append(asked, b)
			cfg := sim.DefaultConfig()
			cfg.Freq, cfg.Moons = 6, []planetspec.Moon{planetspec.Premade()[0].Moon[0]}
			if b > 1 {
				td, _ := sim.PreviewMoon(cfg, b)
				return td, nil
			}
			td, _ := sim.Preview(cfg)
			return td, errors.New("no land: try less water")
		}
	}
	a.menu.push(mmSetup)
	a.openDesigner()
	d := &a.menu.design
	frame := func() (designResult, bool) { return d.preview.ask(a.designKey(), true, a.designWork) }
	d.look(1)
	if r, ok := frame(); !ok || r.td.Body != 2 || r.err == nil || !slices.Equal(asked, []protocol.BodyID{1, 2}) {
		t.Fatalf("first the moon: asked for %v, got body %d, %v", asked, r.td.Body, r.err)
	}
	d.sys.Moon[0].Water = 0.3
	if r, ok := frame(); !ok || r.err == nil || !slices.Equal(asked, []protocol.BodyID{1, 2, 2}) {
		t.Fatalf("another moon: asked for %v, %v", asked, r.err)
	}
	d.sys.Moon[0].Orbit += 250
	if _, ok := frame(); ok {
		t.Fatalf("the same moon elsewhere was made again: %v", asked)
	}
	d.look(0)
	if r, ok := frame(); !ok || r.td.Body != 1 {
		t.Fatalf("back to the planet: got body %d", r.td.Body)
	}
}

// The planet stands in the middle of what the panel leaves free.
func TestBesidePanel(t *testing.T) {
	const sw, sh, right = 1280, 800, 540
	c := rl.Camera3D{Position: rl.NewVector3(300, 500, 1500), Target: rl.NewVector3(10, 20, 30), Up: rl.NewVector3(0, 1, 0), Fovy: 45}
	m := besidePanel(c, right, sw, sh)
	view := mvec(m.Target).Sub(mvec(m.Position))
	side := view.Cross(mvec(m.Up)).Norm()
	at := mvec(c.Target).Sub(mvec(m.Position))
	ndc := at.Dot(side) / at.Dot(view.Norm()) / (math.Tan(45*math.Pi/360) * sw / sh)
	if x := (ndc + 1) / 2 * sw; math.Abs(x-(right+sw)/2) > 0.5 {
		t.Errorf("the planet is at x = %.1f, want %d", x, (right+sw)/2)
	}
}

// BenchmarkDesignPlanet is how long the designer takes from a slider to the new
// planet, but for the upload.
func BenchmarkDesignPlanet(b *testing.B) {
	for _, radius := range []float64{300, 500, 800} {
		for _, q := range []Quality{QualityLow, QualityHigh} {
			b.Run(fmt.Sprintf("%.0f/%s", radius, q), func(b *testing.B) {
				cfg := sim.DefaultConfig()
				s := planetspec.Default()
				s.Radius = radius
				cfg.Cliffs, cfg.Planet = true, &s
				for b.Loop() {
					td, _ := sim.Preview(cfg)
					buildLookBody(buildPlanetMesh(td, false), false, q)
				}
			})
		}
	}
}
