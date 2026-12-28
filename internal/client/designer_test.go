package client

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

func openTestDesigner(dir string) *designer {
	d := &designer{}
	d.open(planetspec.Default(), dir)
	d.layout(800)
	return d
}

func clickAt(r wRect) wInput {
	return wInput{MouseX: r.X + r.W/2, MouseY: r.Y + r.H/2, Down: true, Pressed: true}
}

// Every control is in the panel, apart from the others, and has a place in
// the tab order; the panel and the longest list fit the smallest window.
func TestDesignerLayout(t *testing.T) {
	d := openTestDesigner("")
	l := d.layout(800)
	rects := []wRect{d.saved.R, d.name, d.seed, d.random.R, d.save.R, d.back.R, d.use.R}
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
	if l.panel.Y < 0 || l.panel.Y+l.panel.H > 800 {
		t.Errorf("the panel doesn't fit: %+v", l.panel)
	}
	if end := d.saved.R.Y + d.saved.R.H*float32(maxListed+2); end > 800 {
		t.Errorf("the list of saved planets ends at %v", end)
	}
}

func TestDesignerControls(t *testing.T) {
	d := openTestDesigner("")
	for i, s := range designSliders { // each slider moves its own number, to both ends
		before := d.spec
		r := d.slider[i].R
		d.update(wInput{MouseX: r.X + r.W - 0.01, MouseY: r.Y + 5, Down: true, Pressed: true})
		if got := s.get(&d.spec); got != s.r.Max {
			t.Errorf("%s at the right end is %v, want %v", s.label, got, s.r.Max)
		}
		d.update(wInput{}) // let go
		s.set(&d.spec, s.get(&before))
		if d.spec != before {
			t.Errorf("%s changed something else: %+v", s.label, d.spec)
		}
		d.focus.Cur = dsSliders + i
		d.update(wInput{Keys: []wKey{wkRight}})
		if got := s.get(&d.spec); math.Abs(got-s.get(&before)-s.step) > 1e-9 {
			t.Errorf("%s: one step from %v gives %v", s.label, s.get(&before), got)
		}
	}
	if err := d.spec.Check(); err != nil {
		t.Error(err)
	}
	seed := d.spec.Seed
	for range 5 { // one in a million is the same
		d.update(clickAt(d.random.R))
	}
	if d.spec.Seed == seed || d.seedText == "1" {
		t.Error("Random leaves the seed")
	}
	if d.update(clickAt(d.back.R)) != maBack || d.update(clickAt(d.use.R)) != maUse {
		t.Error("Back and Use it don't fire")
	}
	d.focus.Cur = dsUse
	if d.update(wInput{Keys: []wKey{wkEnter}}) != maUse {
		t.Error("Enter on Use it doesn't fire")
	}
	d.spec.Name = ""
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
	if d.spec.Name != "My planet 7é" {
		t.Errorf("name %q", d.spec.Name)
	}
	d.typing(put(strings.Repeat("a", 50)))
	if err := d.spec.Check(); err != nil {
		t.Errorf("a long name: %v", err)
	}
	d.update(clickAt(d.seed))
	d.typing(put("2x3"))
	if d.spec.Seed != 123 {
		t.Errorf("seed %d, want 123", d.spec.Seed)
	}
	d.typing(put(strings.Repeat("9", 40)))
	if len(d.seedText) != maxSeedText || d.spec.Seed < 1e18 {
		t.Errorf("seed %q is %d", d.seedText, d.spec.Seed)
	}
}

func TestDesignerSaves(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "planets")
	d := openTestDesigner(dir)
	d.spec.Name = "Mars II"
	d.update(clickAt(d.save.R))
	got, err := planetspec.Load(filepath.Join(dir, "mars-ii.json"))
	if err != nil || got != d.spec || d.bad {
		t.Fatalf("saved %+v, %v; %q", got, err, d.note)
	}
	d.spec.Water = 0.5 // the same planet again: no question
	d.update(clickAt(d.save.R))
	if got, _ := planetspec.Load(d.path); got.Water != 0.5 {
		t.Error("saving a second time kept the old planet")
	}

	other := openTestDesigner(dir) // another planet of that name
	other.spec.Name = "mars ii"
	other.update(clickAt(other.save.R))
	if got, _ := planetspec.Load(d.path); got != d.spec || !other.bad || !strings.Contains(other.note, "Mars II is already saved") {
		t.Errorf("replaced without asking, or said %q", other.note)
	}
	other.update(clickAt(other.save.R))
	if got, _ := planetspec.Load(d.path); got != other.spec {
		t.Error("the second press didn't replace it")
	}
	other.spec.Name = "Venus"
	other.update(clickAt(other.save.R))
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(d.path, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "junk.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	d = openTestDesigner(dir) // newest first, without the junk
	if want := []string{"New planet", "Venus", "mars ii"}; !slices.Equal(d.saved.Options, want) {
		t.Fatalf("list %v, want %v", d.saved.Options, want)
	}
	d.update(clickAt(d.saved.R))
	d.update(clickAt(d.saved.ItemRect(2)))
	if d.spec != got && d.spec.Name != "mars ii" || d.path == "" || d.saved.Sel != 2 {
		t.Errorf("picked %+v from %q", d.spec, d.path)
	}
	d.update(clickAt(d.saved.R))
	d.update(clickAt(d.saved.ItemRect(0)))
	if d.path != "" || d.spec.Name != planetspec.Default().Name {
		t.Errorf("New planet gives %+v from %q", d.spec, d.path)
	}

	nowhere := openTestDesigner("")
	nowhere.update(clickAt(nowhere.save.R))
	if !nowhere.bad {
		t.Error("saving nowhere says nothing")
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
// meanwhile is made after it, and one on the screen is not made again.
func TestDesignPreview(t *testing.T) {
	var p designPreview
	gate, made := make(chan bool), []float64{}
	build := func(k designKey) designResult {
		<-gate
		made = append(made, k.spec.Radius)
		return designResult{key: k}
	}
	want := func(r float64) designKey { return designKey{spec: planetspec.Spec{Radius: r}} }
	for r := 1.0; r <= 5; r++ {
		if _, ok := p.next(want(r), false, build); ok {
			t.Fatal("a planet before it was made")
		}
	}
	get := func(k designKey) designResult {
		for range 2000 {
			if r, ok := p.next(k, false, build); ok {
				return r
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("no planet came")
		return designResult{}
	}
	gate <- true
	if r := get(want(5)); r.key != want(1) {
		t.Errorf("first %v", r.key)
	}
	gate <- true
	if r := get(want(5)); r.key != want(5) {
		t.Errorf("then %v", r.key)
	}
	p.next(want(5), false, build)
	if p.busy || !slices.Equal(made, []float64{1, 5}) {
		t.Errorf("made %v, busy %v", made, p.busy)
	}
	go func() { gate <- true }()
	if r, ok := p.next(want(7), true, build); !ok || r.key != want(7) {
		t.Error("a screenshot doesn't wait for its planet")
	}
}

// The setup screen offers the designed planet beside the sizes.
func TestSetupWithDesign(t *testing.T) {
	st, u := defaultSetup(), newSetupUI()
	l := u.layout(1280, 800)
	u.show(&st)
	if len(u.size.Options) != 3 || st.Planet() != nil {
		t.Errorf("before designing: %v", u.size.Options)
	}
	if u.update(&st, l.seed, clickAt(u.design.R)) != maDesign {
		t.Error("Design doesn't open the designer")
	}
	s := planetspec.Default()
	st.Design, st.Designed = &s, true
	u.show(&st)
	if u.size.Sel != 3 || u.size.Options[3] != s.Name || len(SizeNames) != 3 || st.Planet() == nil {
		t.Errorf("designed: %v, chosen %d", u.size.Options, u.size.Sel)
	}
	u.update(&st, l.seed, clickAt(u.size.R))
	u.update(&st, l.seed, clickAt(u.size.ItemRect(2)))
	if st.Designed || st.Size != 2 || st.Planet() != nil {
		t.Errorf("Large chosen: %+v", st)
	}
	u.update(&st, l.seed, clickAt(u.size.R))
	u.update(&st, l.seed, clickAt(u.size.ItemRect(3)))
	if !st.Designed || st.Size != 2 {
		t.Errorf("the design chosen again: %+v", st)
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
