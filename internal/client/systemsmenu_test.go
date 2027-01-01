package client

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// systemsApp is a main menu with these systems saved, the first the newest.
func systemsApp(t *testing.T, saved ...planetspec.System) *App {
	t.Helper()
	a := menuApp()
	a.cfg.SettingsPath = filepath.Join(t.TempDir(), "settings.json")
	for i, s := range saved {
		p := filepath.Join(a.planetDir(), planetFile(s.Home.Name))
		if err := s.Save(p); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-time.Duration(i+1) * time.Minute)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

func namedSystem(name string) planetspec.System {
	s := planetspec.Default().System()
	s.Home.Name = name
	return s
}

// pressSystems is a frame of the list and what its button does.
func pressSystems(a *App, in wInput) {
	u := &a.menu.systems
	u.layout(1280, 800)
	a.menu.action = u.update(in, 0.01, &a.menu.design)
	a.menuFrame()
	if a.menu.top() == mmDesign {
		a.menu.design.layout(1280, 800)
	}
	u.layout(1280, 800)
}

func rowNames(rows []systemRow) string {
	var out []string
	for _, r := range rows {
		s := r.sys.Home.Name
		if r.draft {
			s += "*"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

// From the main menu to a system of one's own and a match on it: designed with several
// planets to start on, saved, found again, and played.
func TestSystemCreator(t *testing.T) {
	a := systemsApp(t)
	at := -1
	for i, b := range mainButtons {
		if b.act == maSystems {
			at = i
		}
	}
	if at < 0 {
		t.Fatal("the main menu has no entry for it")
	}
	a.menu.action = mainButtons[at].act
	a.menuFrame()
	u, d := &a.menu.systems, &a.menu.design
	u.layout(1280, 800)
	if a.menu.top() != mmSystems || u.tab != 1 || u.picked() == nil || u.use.Label != "Play" {
		t.Fatalf("screen %d, page %d, %s", a.menu.top(), u.tab, u.use.Label)
	}
	pressSystems(a, clickAt(u.fresh.R))
	if a.menu.top() != mmDesign || d.path != "" || d.unsaved() || d.use.Label != "Play" {
		t.Fatalf("New system: screen %d, %q", a.menu.top(), d.path)
	}
	d.addAnywhere(typePlanet(planetspec.Barren, 3))
	d.sys.SetStart(2, true)
	d.sys.SetStart(3, true)
	d.sys.Home.Name = "Mine"
	d.update(clickAt(d.save.R))
	mine := d.sys
	d.sys.Home.Water = 0.33 // and not saved
	a.menu.action = maBack
	a.menuFrame()
	if a.menu.top() != mmSystems || u.tab != 0 || rowNames(u.own) != "Mine*" || u.picked().sys != d.sys {
		t.Fatalf("back in the list: %s, page %d", rowNames(u.own), u.tab)
	}
	u.layout(1280, 800)
	pressSystems(a, clickAt(u.edit.R)) // goes on with it
	if a.menu.top() != mmDesign || d.ask != nil || d.sys.Home.Water != 0.33 {
		t.Fatalf("Edit: %+v", d.sys.Home)
	}
	d.sys = mine
	a.menu.action = maBack
	a.menuFrame()
	if rowNames(u.own) != "Mine" || u.own[0].sys != mine || mine.Starts() != 3 {
		t.Fatalf("saved %s, starts on %d", rowNames(u.own), u.own[0].sys.Starts())
	}
	pressSystems(a, clickAt(u.use.R))
	if st := &a.menu.setup; a.menu.top() != mmSetup || !st.Designed || *st.System() != mine || len(a.menu.stack) != 2 {
		t.Fatalf("Play: screens %v, %+v", a.menu.stack, st.Design)
	}
	if a.menu.ui.show(&a.menu.setup); a.menu.ui.system.Options[1] != "Mine" || a.menu.ui.system.Sel != 1 {
		t.Errorf("own systems aren't the first in the setup's list: %v", a.menu.ui.system.Options)
	}
	b, err := encodeMatch(a.menu.setup.chosen()) // what a host sends
	if err != nil {
		t.Fatal(err)
	}
	if got, err := hostedMatch(b); err != nil || *got.System() != mine {
		t.Errorf("a guest gets %+v, %v", got.System(), err)
	}
}

// From the setup screen and the lobby the list goes back there with the system picked, and
// a new one begins as the system that the match has.
func TestLoadSystemForMatch(t *testing.T) {
	for _, screen := range []mainMenuScreen{mmSetup, mmLobby} {
		a := systemsApp(t, namedSystem("First"), namedSystem("Second"))
		a.menu.push(screen)
		a.menu.setup.Planets, a.menu.setup.seedText = 5, "12"
		a.menu.setup.flipStart(2)
		made := *a.menu.setup.System()
		a.menu.action = maSystems
		a.menuFrame()
		u, d := &a.menu.systems, &a.menu.design
		if u.use.Label != "Use it" || rowNames(u.own) != "First, Second" {
			t.Fatalf("%s: %s", u.use.Label, rowNames(u.own))
		}
		u.layout(1280, 800)
		pressSystems(a, clickAt(u.fresh.R))
		if d.sys != made {
			t.Errorf("New system begins as %s", d.sys.Home.Name)
		}
		a.menuEscape()
		pressSystems(a, clickAt(u.row(1)))
		pressSystems(a, clickAt(u.use.R))
		if a.menu.top() != screen || len(a.menu.stack) != 2 || a.menu.setup.System().Home.Name != "Second" {
			t.Errorf("screens %v on %s", a.menu.stack, a.menu.setup.System().Home.Name)
		}
		a.menu.action = maSystems // it is the one that is picked now
		a.menuFrame()
		if u.picked().sys.Home.Name != "Second" {
			t.Errorf("opens on %s", u.picked().sys.Home.Name)
		}
		a.openDesigner()
		d.sys.Home.Name, d.sys.Home.Water = "Third", 0.4 // played without saving it
		a.menu.action = maUse
		a.menuFrame()
		if a.menu.top() != screen || a.menu.setup.System().Home.Name != "Third" {
			t.Errorf("Use it in the designer: screens %v on %s", a.menu.stack, a.menu.setup.System().Home.Name)
		}
	}
}

// Premade systems can be changed as a copy with a name of its own, and not deleted.
func TestEditPremade(t *testing.T) {
	taken := namedSystem("Twin Moons 2")
	a := systemsApp(t, taken)
	a.openSystems()
	u, d := &a.menu.systems, &a.menu.design
	u.layout(1280, 800)
	pressSystems(a, clickAt(u.tabs[1].R))
	if u.has(syDelete) || u.has(syRename) || u.tab != 1 {
		t.Error("a premade system can be deleted or renamed")
	}
	pressSystems(a, clickAt(u.edit.R))
	want := planetspec.Premade()[0]
	want.Home.Name = "Twin Moons 3"
	if d.sys != want || d.path != "" {
		t.Errorf("opened %+v", d.sys.Home)
	}
	a.menuEscape() // nothing changed, so there is nothing to keep
	if rowNames(u.own) != "Twin Moons 2" {
		t.Errorf("left with %s", rowNames(u.own))
	}
	long := strings.Repeat("a", planetspec.MaxName)
	if got := freeName(long, []systemRow{{sys: namedSystem(long)}}); len(got) != planetspec.MaxName || got == long {
		t.Errorf("a long name gives %q", got)
	}
}

func TestRenameAndDeleteSystems(t *testing.T) {
	a := systemsApp(t, namedSystem("One"), namedSystem("Two"), namedSystem("Three"))
	a.openSystems()
	u, d := &a.menu.systems, &a.menu.design
	u.layout(1280, 800)
	files := func() int { l, _ := filepath.Glob(filepath.Join(a.planetDir(), "*")); return len(l) }
	name := func(s string, in wInput) {
		t.Helper()
		pressSystems(a, clickAt(u.rename.R))
		if !u.naming || !a.textFocus() {
			t.Fatal("nothing to type into")
		}
		u.typing(putText(s))
		pressSystems(a, in)
	}
	pressSystems(a, clickAt(u.row(1)))
	name("Deux", keys(wkEnter))
	if rowNames(u.own) != "One, Deux, Three" || u.picked().sys.Home.Name != "Deux" || files() != 3 || u.naming {
		t.Errorf("renamed: %s, %d files", rowNames(u.own), files())
	}
	name("three", keys(wkEnter)) // taken
	if !u.naming || u.note == "" || rowNames(u.own) != "One, Deux, Three" {
		t.Errorf("a taken name: %q, %s", u.note, rowNames(u.own))
	}
	if a.menuEscape(); u.naming || a.menu.top() != mmSystems {
		t.Error("Esc leaves more than the name")
	}
	name("Dos", clickAt(u.edit.R)) // a click elsewhere takes the name and does what it does
	if a.menu.top() != mmDesign || d.sys.Home.Name != "Dos" || files() != 3 {
		t.Errorf("screen %d, %s", a.menu.top(), d.sys.Home.Name)
	}
	a.menuEscape()

	pressSystems(a, clickAt(u.remove.R))
	if files() != 3 || !u.ask {
		t.Error("one click deletes")
	}
	pressSystems(a, clickAt(u.row(0))) // another one: it isn't meant any more
	pressSystems(a, clickAt(u.remove.R))
	if files() != 3 {
		t.Error("the second click was on another system")
	}
	pressSystems(a, clickAt(u.remove.R))
	if rowNames(u.own) != "Dos, Three" || files() != 2 {
		t.Errorf("deleted: %s", rowNames(u.own))
	}

	// One that is being changed goes with its changes; one never saved can go too.
	pressSystems(a, clickAt(u.edit.R))
	d.sys.Home.Water = 0.44
	a.menuEscape()
	if rowNames(u.own) != "Dos*, Three" || u.has(syRename) {
		t.Errorf("changed: %s", rowNames(u.own))
	}
	pressSystems(a, clickAt(u.remove.R))
	pressSystems(a, clickAt(u.remove.R))
	if rowNames(u.own) != "Three" || d.unsaved() {
		t.Errorf("deleted: %s, unsaved %v", rowNames(u.own), d.unsaved())
	}
	pressSystems(a, clickAt(u.fresh.R))
	d.sys.Home.Name = "Never saved"
	a.menuEscape()
	if rowNames(u.own) != "Never saved*, Three" || u.sel[0] != 0 {
		t.Errorf("new: %s", rowNames(u.own))
	}
	pressSystems(a, clickAt(u.row(1)))
	pressSystems(a, clickAt(u.edit.R)) // asks before it drops the other
	if d.ask == nil || d.sys.Home.Name != "Never saved" {
		t.Fatal("no question")
	}
	answerWith(t, d, "Drop them")
	a.menuEscape()
	if rowNames(u.own) != "Three" || files() != 1 {
		t.Errorf("dropped: %s", rowNames(u.own))
	}
}

// All of them can be reached, however many there are, by wheel and by keys, and files that
// can't be read are counted.
func TestManySystems(t *testing.T) {
	var many []planetspec.System
	for i := range 40 {
		many = append(many, namedSystem(fmt.Sprintf("S%02d", i)))
	}
	a := systemsApp(t, many...)
	if err := os.WriteFile(filepath.Join(a.planetDir(), "x.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := a.systems(); len(got) != 40+len(planetspec.Premade()) || got[39].Home.Name != "S39" {
		t.Errorf("%d systems for the setup", len(got))
	}
	a.openSystems()
	u := &a.menu.systems
	u.layout(1280, 800)
	if u.bad != 1 || u.rows < 8 || u.rows >= 40 {
		t.Errorf("%d rows, %d bad", u.rows, u.bad)
	}
	for range 60 {
		pressSystems(a, wInput{MouseX: u.list.X + 5, MouseY: u.list.Y + 5, Wheel: -1})
	}
	if pressSystems(a, clickAt(u.row(39))); u.picked().sys.Home.Name != "S39" {
		t.Errorf("the last one by wheel: %s", u.picked().sys.Home.Name)
	}
	for range 39 {
		pressSystems(a, keys(wkUp))
	}
	if u.picked().sys.Home.Name != "S00" || u.row(0).H == 0 {
		t.Errorf("up to the first: %s", u.picked().sys.Home.Name)
	}
	for range 25 {
		pressSystems(a, keys(wkDown))
	}
	u.focus.Cur = syList
	if u.row(25).H == 0 {
		t.Error("the one that is picked is out of sight")
	}
	if pressSystems(a, keys(wkEnter)); a.menu.setup.System().Home.Name != "S25" {
		t.Errorf("Enter plays on %s", a.menu.setup.System().Home.Name)
	}
}

// Files from every version of the game that wrote some are in the list as they were.
func TestOldSystemFiles(t *testing.T) {
	a := systemsApp(t)
	if err := os.MkdirAll(a.planetDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	const body = `"seed":3,"radius":500,"water":0.1,"relief":0.06,"metal":24`
	const moon = `"seed":1,"radius":200,"water":0,"relief":0.06,"metal":4,"tilt":0`
	for v, moons := range []string{1: ``, 2: `,"moons":[{` + moon + `,"orbit":2000}]`, 3: `,"moons":[{"type":"lush",` + moon + `,"orbit":2000}]`,
		4: `,"moons":[{"around":"sun",` + moon + `,"orbit":20000}]`, 5: `,"moons":[{` + moon + `,"orbit":2000}]`, 6: `,"moons":[{` + moon + `,"orbit":2000,"start":true}]`} {
		if v == 0 {
			continue
		}
		f := fmt.Sprintf(`{"version":%d,"name":"V%d",%s%s}`, v, v, body, moons)
		if err := os.WriteFile(filepath.Join(a.planetDir(), fmt.Sprintf("v%d.json", v)), []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a.openSystems()
	u := &a.menu.systems
	if len(u.own) != 6 || u.bad != 0 {
		t.Fatalf("%s, %d can't be read", rowNames(u.own), u.bad)
	}
	for _, r := range u.own {
		if want := map[bool]int{true: 2, false: 1}[r.sys.Home.Name == "V6"]; r.sys.Starts() != want {
			t.Errorf("%s: starts on %d", r.sys.Home.Name, r.sys.Starts())
		}
	}
}

// Everything is on the panel and nothing covers anything, for every size of window.
func TestSystemsLayout(t *testing.T) {
	for _, size := range [][2]int32{{1024, 640}, {1024, 700}, {1280, 800}, {1920, 1080}} {
		for _, ten := range []bool{false, true} {
			u := newSystemsUI()
			s := namedSystem("A")
			if ten {
				s = planetspec.Generate(3, planetspec.MaxBodies, 1, 2)
			}
			u.own = []systemRow{{sys: s, path: "a.json"}}
			l := u.layout(size[0], size[1])
			parts := map[string]wRect{"yours": u.tabs[0].R, "premade": u.tabs[1].R, "list": u.list, "back": u.back.R, "new": u.fresh.R, "rename": u.rename.R, "delete": u.remove.R, "paste": u.paste.R, "copy": u.copy.R,
				"edit": u.edit.R, "use": u.use.R, "name": u.field, "map": l.orbits, "facts": l.facts}
			for n, r := range parts {
				if r.X < l.panel.X || r.Y < l.panel.Y || r.X+r.W > l.panel.X+l.panel.W || r.Y+r.H > l.panel.Y+l.panel.H || r.W < 80 || r.H < 28 {
					t.Errorf("%v: %s is at %+v", size, n, r)
				}
				for m, o := range parts {
					if n < m && r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
						t.Errorf("%v: %s lies over %s", size, n, m)
					}
				}
			}
			if l.orbits.H < 150 || u.rows < 4 {
				t.Errorf("%v: map %v high, %d rows", size, l.orbits.H, u.rows)
			}
		}
	}
}

// A system somebody sends as a code is saved with the player's own, once, under a name that
// is free, and is exactly the same system.
func TestSystemCodes(t *testing.T) {
	a := systemsApp(t)
	a.openSystems()
	u, d := &a.menu.systems, &a.menu.design
	s := planetspec.Generate(5, 4, 1, 2)
	s.Home.Name, s.Home.Called, s.Home.Parts, s.Moon[1].Angle = "Gift", "Home", 6, 120
	code, err := s.Code()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		u.take("Try this one! "+code[:40]+"\n"+code[40:]+" :)", d)
		if u.note != "" || rowNames(u.own) != "Gift" || u.tab != 0 || u.picked().sys != s {
			t.Fatalf("%q, has %s", u.note, rowNames(u.own))
		}
	}
	s.Home.Water = 0.11 // another one of that name
	if code, err = s.Code(); err != nil {
		t.Fatal(err)
	}
	u.take(code, d)
	if got := u.picked().sys; len(u.own) != 2 || got.Home.Name != "Gift 2" || got.Home.Water != 0.11 {
		t.Errorf("has %s, picked %+v", rowNames(u.own), u.picked().sys.Home)
	}
	for _, bad := range []string{"", "hello", code[:len(code)/2], code[:60] + "AAAA" + code[64:]} {
		u.note = ""
		if u.take(bad, d); u.note == "" || len(u.own) != 2 {
			t.Errorf("%.20q is taken: %q, %s", bad, u.note, rowNames(u.own))
		}
	}
}
