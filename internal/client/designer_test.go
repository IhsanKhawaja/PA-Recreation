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

// Every control that is there is in the panel, apart from the others, and has a
// place in the tab order, on every page of every type; the panel and the longest
// lists fit the smallest window.
func TestDesignerLayout(t *testing.T) {
	d := openTestDesigner("")
	for !t.Failed() && d.sys.Moons < planetspec.MaxMoons {
		d.sys.Add(d.sys.NewMoon(1))
	}
	seen := map[int]bool{}
	d.look(0)
	d.tab = tabPlace
	for i, tool := range brushTools { // what the tools have of their own
		d.brush.tool = tool.tool
		d.show()
		l := d.layout(1280, 800)
		low := l.page
		for j := dsTools; j < dsSave; j++ {
			var r wRect
			switch {
			case !d.shown(j):
				continue
			case j < dsStyles:
				r = d.tools[j-dsTools].R
			case j < dsSliders:
				r = d.styles[j-dsStyles].R
			default:
				r = d.slider[j-dsSliders].R
			}
			if r.Y < low || r.Y+r.H > l.status {
				t.Errorf("tool %d: control %d is at %+v, over %v", i, j, r, low)
			}
			if j >= dsStyles && j < dsSliders {
				if s := d.slider[slBrushLevel].R; d.shown(dsSliders+slBrushLevel) && s.Y+s.H > r.Y {
					t.Errorf("tool %d: its slider covers button %d", i, j)
				}
			}
		}
	}
	d.brush.tool = planetspec.Platform
	for _, k := range designKinds {
		for body := range 2 {
			if body == 0 && k.Gas() {
				continue
			}
			d.look(body)
			d.setKind(k)
			for tab := range numDesignTabs + 1 {
				if tab == tabBelt { // the last one is the belt's
					d.pickBelt()
				} else if !d.tabShown(tab) {
					continue
				} else {
					d.tab = tab
				}
				l := d.layout(1280, 800)
				rects := map[int]wRect{dsUndo: d.undoB.R, dsRedo: d.redoB.R, dsName: d.name, dsCalled: d.called, dsCopy: d.copy.R, dsKeep: d.keep.R, dsParts: d.parts.R, dsOther: d.other.R, dsKind: d.kind.R, dsStart: d.start.R, dsFirst: d.first.R,
					dsRemove: d.remove.R, dsSeed: d.seed, dsRandom: d.random.R, dsAround: d.around.R, dsBelt: d.beltB.R, dsSave: d.save.R, dsBack: d.back.R, dsUse: d.use.R}
				for i, b := range d.bodies {
					rects[dsBodies+i] = b.R
				}
				for i, b := range d.tabs {
					rects[dsTabs+i] = b.R
				}
				for i, b := range d.tools {
					rects[dsTools+i] = b.R
				}
				d.show()
				for i, b := range d.styles {
					rects[dsStyles+i] = b.R
				}
				for i, s := range d.slider {
					rects[dsSliders+i] = s.R
					if rects[dsCount+i] = d.value[i]; d.shown(dsSliders+i) && (s.R.W < 480 || s.R.H < 30) {
						t.Errorf("slider %d is small: %+v", i, s.R)
					}
				}
				for i := range rects {
					if at := i; at >= dsCount && !d.shown(at-dsCount+dsSliders) || at < dsCount && !d.shown(at) {
						delete(rects, i)
					}
				}
				for i, r := range rects {
					seen[i] = true
					if r.X < l.panel.X || r.Y < l.panel.Y || r.X+r.W > l.panel.X+l.panel.W || r.Y+r.H > l.panel.Y+l.panel.H {
						t.Errorf("%s, page %s: control %d is outside the panel: %+v", k, tab, i, r)
					}
					if i >= dsTabs && i < dsSave && r.Y+r.H > l.status {
						t.Errorf("%s, page %s: control %d is in the line under the page: %+v", k, tab, i, r)
					}
					for j, o := range rects {
						if j < i && r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
							t.Errorf("%s, page %s: controls %d and %d overlap", k, tab, i, j)
						}
					}
				}
				if d.tab != tabPlace && d.tab != tabOrbit && l.orbits.X < designPanelRight || l.orbits.X+l.orbits.W > 1280 || l.orbits.Y+l.orbits.H > 800 {
					t.Errorf("the map is at %+v", l.orbits)
				}
				if l.panel.Y < 0 || l.panel.Y+l.panel.H > 800 {
					t.Errorf("the panel doesn't fit: %+v", l.panel)
				}
			}
		}
	}
	d.sys.Remove(0) // with room for another planet there is one more button
	d.look(1)
	d.layout(1280, 800)
	for i, r := range map[int]wRect{dsKeep: d.keep.R, dsRemove: d.remove.R, dsStart: d.start.R, dsFirst: d.first.R} {
		if c := d.copy.R; c.W < 60 || c.X < r.X+r.W && r.X < c.X+c.W && c.Y < r.Y+r.H && r.Y < c.Y+c.H {
			t.Errorf("Copy is at %+v, control %d at %+v", c, i, r)
		}
	}
	seen[dsCopy] = d.shown(dsCopy)
	if len(seen) != dsCount+numSliders {
		t.Errorf("%d controls seen, %d in the tab order", len(seen)-numSliders, dsCount)
		for i := range dsCount {
			if !seen[i] {
				t.Errorf("control %d is nowhere", i)
			}
		}
	}
	for _, list := range []struct {
		d    Dropdown
		rows int
	}{{d.kind, len(designKinds)}, {d.around, min(planetspec.MaxMoons+1, aroundMost)}} {
		if end := list.d.R.Y + list.d.R.H*float32(list.rows+1); end > 800 {
			t.Errorf("a list ends at %v", end)
		}
	}
}

// showSlider turns to the page of slider i, if the body shown has it.
func showSlider(d *designer, i int) bool {
	d.tab = designSliders[i].tab
	d.layout(1280, 800)
	return d.shown(dsSliders + i)
}

func TestDesignerControls(t *testing.T) {
	d := openTestDesigner("")
	d.sys.Add(d.sys.NewMoon(4))
	d.sys.Add(d.sys.NewMoon(5))
	d.sys.SetParent(3, 0)
	d.sys.Moon[1] = d.sys.Moon[1].Typical(planetspec.Lush)
	d.sys = d.sys.Settle(0)
	d.set(d.sys, "") // without a belt: its sliders have a test of their own (designbelt_test.go)
	for body := range 3 {
		d.update(clickAt(d.bodies[body].R))
		for i := range designSliders { // each slider moves its own number, to both ends
			s := &designSliders[i]
			if i == slBrushSize || i == slBrushLevel || i == slPlayers || s.tab == tabBelt || !showSlider(d, i) { // no numbers of a planet
				continue
			}
			before, was := d.sys, s.get(d)
			back := func() { d.sys = before; d.show() }
			r, limits := d.slider[i].R, s.limits(d)
			d.update(wInput{MouseX: r.X + r.W - 0.01, MouseY: r.Y + 5, Down: true, Pressed: true})
			if got := s.get(d); math.Abs(got-limits.Max) > 1e-9 {
				t.Errorf("%s at the right end is %v, want %v", s.label, got, limits.Max)
			}
			if err := d.sys.Check(); err != nil {
				t.Errorf("%s at the right end: %v", s.label, err)
			}
			d.update(wInput{}) // let go
			d.update(clickAt(d.undoB.R))
			if d.sys != before || d.body != body {
				t.Errorf("%s: undo gives %+v, want %+v", s.label, d.sys, before)
			}
			back()
			d.focus.Cur = dsSliders + i
			dir, key := 1.0, wkRight
			if was+s.stepOf(d) > limits.Max {
				dir, key = -1, wkLeft
			}
			d.update(keys(key))
			if got := s.get(d); math.Abs(got-was-dir*s.stepOf(d)) > 1e-9 && (i != slOrbit || got == was) { // an orbit snaps to round distances

				t.Errorf("%s: one step from %v gives %v", s.label, was, got)
			}
			back()
			// Typed: the number that stands beside it now is what it already is.
			for _, v := range []float64{limits.Min, was} {
				d.update(clickAt(d.value[i]))
				text := strings.TrimSuffix(s.show(v), s.sign)
				if i == slEngines {
					text = strconv.Itoa(int(v)) // 0 stands there as words
				}
				d.typing(putText(text))
				d.update(keys(wkEnter))
				if i == slAngle && v == 0 {
					v = 360 // the same, and not "where its seed says"
				}
				if got := s.get(d); math.Abs(got-v) > 0.005*math.Max(1, math.Abs(v)) && (i != slOrbit || v == was) { // the closest orbit may be taken
					t.Errorf("%s: typing %s gives %v", s.label, s.show(v), got)
				}
			}
			back()
			d.update(wInput{}) // an angle that was typed is one of its own, also if it says the same
		}
	}
	i := slWater
	showSlider(d, i)
	d.focus.Cur = dsSliders + i
	d.typing(putText("9999"))
	d.update(clickAt(d.name)) // elsewhere: it is taken, as far as it goes
	if got := d.spec().Water; got != planetspec.WaterRange.Max {
		t.Errorf("typing 9999%% water gives %v", got)
	}
	d.focus.Cur = dsSliders + i
	d.typing(putText("-."))
	d.update(keys(wkEnter))
	if got := d.spec().Water; got != planetspec.WaterRange.Max {
		t.Errorf("typing no number changes the water to %v", got)
	}

	d.update(clickAt(d.bodies[0].R))
	d.tab = tabLand
	d.layout(1280, 800)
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

// putText types text into the field that asks.
func putText(text string) func(string, int, func(rune) bool) string {
	return func(s string, most int, ok func(rune) bool) string {
		for _, r := range text {
			if ok(r) && len([]rune(s)) < most {
				s += string(r)
			}
		}
		return s
	}
}

func TestDesignerTyping(t *testing.T) {
	d := openTestDesigner("")
	put := putText
	d.typing(put("x")) // nothing has the focus
	d.update(clickAt(d.name))
	d.typing(put("Moon 7é\n漢")) // in place of the name it came with
	if d.sys.Home.Name != "Moon 7é" {
		t.Errorf("name %q", d.sys.Home.Name)
	}
	d.typing(put(strings.Repeat("a", 50)))
	if err := d.sys.Check(); err != nil {
		t.Errorf("a long name: %v", err)
	}
	d.update(clickAt(d.called)) // the planet's own, on a system with few of them
	if d.typing(put("Cinder")); d.sys.Home.Called != "Cinder" {
		t.Errorf("the planet is called %q", d.sys.Home.Called)
	}
	d.update(clickAt(d.tabs[tabLand].R))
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
	answerWith(t, other, "Keep both")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(d.path, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "junk.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	files, bad := savedSystems(dir) // newest first, without the junk
	if len(files) != 2 || files[0].sys.Home.Name != "Venus" || files[1].sys != mars || bad != 1 {
		t.Fatalf("list %+v, %d that can't be read", files, bad)
	}
	d = openTestDesigner(dir)
	d.openSaved(files[1].path)
	if d.sys != mars || d.path == "" {
		t.Errorf("opened %+v from %q", d.sys, d.path)
	}
	d.focus.Cur = dsSliders + slSize // a change would be lost
	d.update(wInput{Keys: []wKey{wkRight}})
	changed := d.sys
	pickNew := func() { d.begin(newPlanet()) }
	pickNew()
	if s, _ := d.status(); s != "mars ii has unsaved changes" || d.sys != changed {
		t.Fatalf("no question before dropping changes: %q", s)
	}
	answerWith(t, d, "Cancel")
	if d.sys != changed || d.ask != nil {
		t.Error("Cancel opened the other planet")
	}
	pickNew()
	answerWith(t, d, "Save") // and then the new one
	if got, _ := planetspec.Load(filepath.Join(dir, "mars-ii.json")); got != changed || d.path != "" {
		t.Errorf("saved %+v, open %q", got, d.path)
	}
	d.sys.Home.Water = 0.11
	d.openSaved(files[1].path)
	answerWith(t, d, "Drop them")
	if d.sys != changed {
		t.Errorf("dropping the changes opened %+v", d.sys)
	}

	d.sys.Home.Name = "Islands"
	d.update(clickAt(d.save.R))
	answerWith(t, d, "Keep both")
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
		{dsSave, func() { d.dir = dir; d.set(mars, filepath.Join(dir, "mars.json")); d.sys.Home.Name = "Saturn" }},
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
		for _, a := range d.ask.answers { // round, back to Cancel
			if a.label != "" {
				d.update(wInput{Keys: []wKey{wkTab}})
			}
		}
		if act := d.update(enter); d.path != "" && (act != maNone || d.ask != nil || d.focus.Cur != c.at) {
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
	if got, _ := planetspec.Load(hand); d.ask != nil || got.Home.Water != 0.5 {
		t.Errorf("saved %+v", got)
	}

	d.sys.Home.Name = "Jupiter"
	if !d.unsaved() {
		t.Error("a new name isn't a change")
	}
	mars = d.sys
	d.update(clickAt(d.save.R)) // the file has another name then, or there are two
	answerWith(t, d, "Cancel")
	if got, _ := planetspec.Load(hand); got.Home.Name != "Mars" || d.path != hand || d.sys != mars {
		t.Errorf("Cancel: %+v from %q", got, d.path)
	}
	d.update(clickAt(d.save.R))
	answerWith(t, d, "Keep both")
	jupiter := filepath.Join(dir, "jupiter.json")
	if got, _ := planetspec.Load(jupiter); got != mars || d.path != jupiter {
		t.Errorf("Keep both: %+v, open %q", got, d.path)
	}
	if _, err := os.Stat(hand); err != nil {
		t.Error("Keep both lost the first one")
	}
	d.sys.Home.Name = "Saturn"
	d.update(clickAt(d.save.R))
	answerWith(t, d, "Rename")
	if _, err := os.Stat(jupiter); !os.IsNotExist(err) || d.path != filepath.Join(dir, "saturn.json") || d.unsaved() {
		t.Errorf("Rename: %v, open %q", err, d.path)
	}
	mars.Home.Name, mars.Home.Water = "Mars", planetspec.Default().Water

	put()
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
	d.begin(newPlanet())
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
// designed beside a new one.
func TestSetupWithDesign(t *testing.T) {
	st, u := defaultSetup(), newSetupUI()
	update := func(in wInput) menuAction { return u.update(&st, u.layout(&st, 1280, 800).seed, in) }
	update(wInput{})
	first := newSystems + len(planetspec.Premade()) // after them
	if len(u.system.Options) != first || st.Designed || st.System().Bodies() != 2 {
		t.Errorf("before designing: %v", u.system.Options)
	}
	if update(clickAt(u.design.R)) != maSystems {
		t.Error("Load doesn't open the list of systems")
	}
	s := planetspec.Default().System()
	st.Design, st.Designed = &s, true
	u.show(&st)
	if u.system.Sel != first || u.system.Options[first] != s.Home.Name || *st.System() != s {
		t.Errorf("designed: %v, chosen %d", u.system.Options, u.system.Sel)
	}
	pick := func(i int) {
		t.Helper()
		pickRow(t, &u.system, i, func(in wInput) { update(in) })
	}
	pick(0)
	if st.Designed || !st.New || st.System().Bodies() != st.Planets {
		t.Errorf("a new system chosen: %+v", st)
	}
	pick(first)
	if !st.Designed || *st.Design != s {
		t.Errorf("the design chosen again: %+v", st)
	}
	pick(1)
	if !st.Designed || *st.Design != planetspec.Premade()[0] || u.system.Sel != 1 || st.System().Moons != 2 {
		t.Errorf("the first premade system chosen: %+v", st)
	}
	update(clickAt(u.planets.more())) // the system has its own
	update(clickAt(u.size.R))
	if u.size.Open || st.Planets != 2 {
		t.Error("the planets can be changed for a system that says")
	}
	u.focus.Cur = suDesign
	if update(keys(wkTab)); u.focus.Cur != suSeed {
		t.Errorf("Tab went to %d", u.focus.Cur)
	}
}

// The map of the orbits has every one of ten or sixteen bodies on it, apart from each other and large
// enough to click.
func TestDesignerMapOfMany(t *testing.T) {
	d := openTestDesigner("")
	r := wRect{0, 0, designMap, designMap}
	for seed := range uint64(200) {
		n, least := 10, float32(2.5)
		if seed >= 100 {
			n, least = planetspec.MaxBodies, 2
		}
		d.sys = planetspec.Generate(seed, n, 1, 2)
		bodies := d.orbitMap(r)
		for n, b := range bodies {
			if b.at.X-b.r < 0 || b.at.Y-b.r < 0 || b.at.X+b.r > designMap || b.at.Y+b.r > designMap {
				t.Fatalf("seed %d: body %d is off the map: %+v", seed, n, b)
			}
			if b.r < least {
				t.Errorf("seed %d: body %d is only %.1f pixels large", seed, n, 2*b.r)
			}
			for m, o := range bodies[:n] {
				if gap := math.Hypot(float64(b.at.X-o.at.X), float64(b.at.Y-o.at.Y)) - float64(b.r+o.r); gap < 0 {
					t.Fatalf("seed %d: bodies %d and %d overlap", seed, m, n)
				}
			}
			if n > 0 && d.mapHit(r, wInput{Pressed: true, MouseX: b.at.X, MouseY: b.at.Y}) != n {
				t.Errorf("seed %d: a click on body %d finds another", seed, n)
			}
		}
	}
}

// Bodies are added, turned to, changed and removed one by one, and saved with
// the first.
func TestDesignerMoons(t *testing.T) {
	dir := t.TempDir()
	d := openTestDesigner(dir)
	for n := 1; n <= planetspec.MaxMoons; n++ {
		d.addAnywhere(typePlanet(planetspec.Barren, uint64(n)))
		if d.sys.Moons != n || d.body != n || d.seedText != strconv.FormatUint(d.sys.Moon[n-1].Seed, 10) {
			t.Fatalf("after adding body %d: %d moons, looking at %d", n+1, d.sys.Moons, d.body)
		}
		if err := d.sys.Check(); err != nil {
			t.Fatalf("body %d: %v", n+1, err)
		}
	}
	last := planetspec.MaxMoons - 1
	d.update(clickAt(d.tabs[tabLand].R))
	d.update(clickAt(d.random.R))
	d.update(clickAt(d.seed))
	d.typing(func(string, int, func(rune) bool) string { return "77" })
	if d.sys.Moon[last].Seed != 77 || d.sys.Home.Seed != 1 || d.sys.Moon[0].Seed == 77 {
		t.Errorf("a moon's seed: %+v", d.sys)
	}
	d.sys.Home.Name = "Three"
	d.update(clickAt(d.save.R))
	if got, err := planetspec.Load(d.path); err != nil || got != d.sys {
		t.Errorf("saved %+v, %v", got, err)
	}
	good := d.sys
	d.sys.Moon[1].Orbit = d.sys.Moon[0].Orbit // only a file somebody wrote can say so
	if s, bad := d.status(); !bad || s != "Planet 2 and planet 3 are too close together. Move one of them." {
		t.Errorf("status %q", s)
	}
	if d.update(clickAt(d.use.R)) != maNone {
		t.Error("a system whose bodies meet can be used")
	}
	d.sys = good
	third := d.sys.Moon[2]
	d.update(clickAt(d.bodies[2].R))
	d.update(clickAt(d.remove.R))
	if d.sys.Moons != last || d.sys.Moon[1] != third || d.body != 1 || d.sys.Check() != nil {
		t.Errorf("after removing the second moon, looking at %d: %+v", d.body, d.sys)
	}
	d.update(clickAt(d.bodies[0].R))
	d.update(clickAt(d.remove.R)) // not there for the planet
	if d.sys.Moons != last {
		t.Error("removed a moon while looking at the planet")
	}
	for tab := range numDesignTabs {
		d.tab, d.focus.Cur = tab, -1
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
	}
	d.focus.Cur = dsSave
	d.update(keys(wkBackTab))
	if d.focus.Cur != dsSliders+slBrushLevel {
		t.Errorf("Shift+Tab from Save went to %d", d.focus.Cur)
	}
}

// pickFrom opens a list and clicks the option called name.
func pickFrom(t *testing.T, d *designer, l *Dropdown, name string) {
	t.Helper()
	d.layout(1280, 800)
	d.update(clickAt(l.R))
	i := slices.Index(l.Options, name)
	if !l.Open || i < 0 {
		t.Fatalf("%q isn't in the list %v (open: %v)", name, l.Options, l.Open)
	}
	d.update(clickAt(l.ItemRect(i)))
	d.layout(1280, 800)
}

// The type of a planet, what it circles and where everybody starts are chosen
// from the screen. Whatever is chosen, nothing collides, and every choice can be
// undone and made again.
func TestDesignerSystem(t *testing.T) {
	d := openTestDesigner("")
	var was []planetspec.System
	step := func(what string, do func()) {
		t.Helper()
		was = append(was, d.sys)
		do()
		d.update(wInput{})
		if err := d.sys.Check(); err != nil || d.sys == was[len(was)-1] {
			t.Fatalf("%s: %v; %+v", what, err, d.sys)
		}
	}
	if d.show(); slices.Contains(d.kind.Options, "Gas giant") {
		t.Error("the first planet can be a gas giant")
	}
	step("a volcano", func() { pickFrom(t, d, &d.kind, "Volcano") })
	if d.sys.Home.Kind != planetspec.Volcano || d.sys.Home.Knobs == (planetspec.Knobs{}) || d.sys.Home.Seed != 1 || d.sys.Home.Name != "My planet" {
		t.Errorf("a volcano: %+v", d.sys.Home)
	}
	step("a second planet", func() { d.addAnywhere(typePlanet(planetspec.Barren, 5)) })
	step("a gas giant", func() { pickFrom(t, d, &d.kind, "Gas giant") })
	d.update(clickAt(d.tabs[tabOrbit].R))
	step("around the sun", func() { pickFrom(t, d, &d.around, "The sun") })
	d.update(clickAt(d.bodies[0].R))
	step("home around it", func() { pickFrom(t, d, &d.around, "2: Gas giant") })
	if d.sys.Parent(1) != 2 || d.sys.Parent(2) != 0 {
		t.Errorf("the home planet circles %d, the giant %d", d.sys.Parent(1), d.sys.Parent(2))
	}
	step("a third", func() { d.addAnywhere(typePlanet(planetspec.Barren, 6)) })
	step("a moon's moon", func() { d.addAnywhere(typePlanet(planetspec.Barren, 7)); pickFrom(t, d, &d.around, "3: Moon") })
	d.update(clickAt(d.bodies[2].R))
	d.show()
	if slices.Contains(d.around.Options, "4: Moon") || slices.Contains(d.around.Options, "3: Moon") {
		t.Errorf("planet 3 could circle itself: %v", d.around.Options)
	}
	step("start there", func() { d.update(clickAt(d.start.R)) })
	step("make it the first", func() { d.update(clickAt(d.first.R)) })
	if d.body != 0 || d.sys.Home.Kind != planetspec.Barren || d.sys.Moon[1].Kind != planetspec.Volcano || d.sys.Home.Name != "My planet" {
		t.Errorf("starting on the moon: %+v", d.sys)
	}
	end := d.sys
	for i := len(was) - 1; i >= 0; i-- {
		if d.sys != was[i] { // adding the fourth and moving it were two changes
			d.undo()
		}
		for d.sys != was[i] && len(d.past) > 0 {
			d.undo()
		}
		if d.sys != was[i] {
			t.Fatalf("undoing step %d doesn't lead back", i)
		}
		if d.body > d.sys.Moons {
			t.Fatalf("looking at body %d of %d", d.body, d.sys.Moons)
		}
	}
	if d.undo(); d.sys != was[0] {
		t.Error("undo goes on past the beginning")
	}
	for range len(was) + 2 {
		d.redo()
	}
	if d.sys != end {
		t.Errorf("redo ends on %+v", d.sys)
	}

	// The map: everything inside it, no two dots on each other, and a click finds each.
	d.tab = tabLand
	r := d.layout(1280, 800).orbits
	for n, b := range d.orbitMap(r) {
		if b.at.X-b.r < r.X || b.at.X+b.r > r.X+r.W || b.at.Y-b.r < r.Y || b.at.Y+b.r > r.Y+r.H {
			t.Errorf("body %d is outside the map: %+v", n, b)
		}
		for m, o := range d.orbitMap(r)[:n] {
			if rl.Vector2Distance(b.at, o.at) < b.r+o.r {
				t.Errorf("bodies %d and %d overlap on the map", n, m)
			}
		}
		if hit := d.mapHit(r, wInput{MouseX: b.at.X, MouseY: b.at.Y, Pressed: true}); hit != n {
			t.Errorf("a click on body %d of the map finds %d", n, hit)
		}
	}
}

// A name that is typed is one change to undo, not one a letter.
func TestDesignerUndoesTyping(t *testing.T) {
	d := openTestDesigner("")
	before := d.sys
	d.update(clickAt(d.name))
	for _, c := range "Isle two" {
		d.typing(putText(string(c)))
		d.update(wInput{})
	}
	if d.sys.Home.Name != "Isle two" {
		t.Fatalf("name %q", d.sys.Home.Name)
	}
	if d.undo(); d.sys != before {
		t.Errorf("one undo leaves %q", d.sys.Home.Name)
	}
}

// New landscape goes on to another seed when a match wouldn't work on the
// first, and the designer takes that seed over.
func TestNewLandscapeCanBePlayed(t *testing.T) {
	a := menuApp()
	a.quality, a.cfg.ScreenshotPath = QualityClassic, "x"
	asked := 0
	a.cfg.PreviewPlanet = func(st GameSetup, b protocol.BodyID) func() (protocol.TerrainData, error) {
		return func() (protocol.TerrainData, error) {
			asked++
			cfg := sim.DefaultConfig()
			cfg.Freq = 6
			td, _ := sim.Preview(cfg)
			if asked < 5 {
				return td, errors.New("no land: try less water")
			}
			return td, nil
		}
	}
	a.menu.push(mmSetup)
	a.openDesigner()
	d := &a.menu.design
	d.layout(1280, 800)
	frame := func() {
		if r, ok := d.preview.ask(a.designKey(), true, a.designWork); ok {
			d.found(r.key.home.spec)
		}
	}
	if frame(); asked != 1 {
		t.Fatalf("a new system tried %d seeds", asked)
	}
	d.update(clickAt(d.tabs[tabLand].R))
	d.update(clickAt(d.random.R))
	first := d.sys.Home.Seed
	frame()
	frame() // and the planet that was found isn't made once more
	if err, known := d.preview.answer(); asked != 5 || d.sys.Home.Seed == first || !known || err != nil || d.seedText != strconv.FormatUint(d.sys.Home.Seed, 10) {
		t.Errorf("tried %d seeds, ended on %d after %d, %v %v", asked, d.sys.Home.Seed, first, known, err)
	}
	if d.undo(); d.sys.Home.Seed == first || len(d.past) != 0 {
		t.Error("the search isn't one change")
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
	d.sys.Moon[0].Water += 0.05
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
					buildLookBody(buildPlanetMesh(td), q)
				}
			})
		}
	}
}

// Random system makes another one with as many planets and the same name, as one change.
func TestDesignerRandomSystem(t *testing.T) {
	d := openTestDesigner("")
	for i := range 3 {
		d.addAnywhere(typePlanet(planetspec.Ice, uint64(i)))
	}
	d.sys.Home.Name = "Keeps it"
	d.update(wInput{})
	d.update(clickAt(d.tabs[tabOrbit].R))
	d.layout(1280, 800)
	for range 20 {
		was := d.sys
		d.update(clickAt(d.other.R))
		if d.sys == was || d.sys.Bodies() != 4 || d.sys.Home.Name != "Keeps it" || d.sys.Check() != nil {
			t.Fatalf("%d planets, %q, %v", d.sys.Bodies(), d.sys.Home.Name, d.sys.Check())
		}
		next := d.sys
		if d.undo(); d.sys != was {
			t.Fatal("it isn't one change")
		}
		if d.redo(); d.sys != next {
			t.Fatal("it can't be made again")
		}
	}
}
