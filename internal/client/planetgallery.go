package client

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The gallery of the system creator, behind its +: planets to add, as in Titans' system
// designer. One of each type, those that the player saved, and those of the other systems
// there are. What is picked goes into the hand, for a place on the map (systemchart.go).

type galleryPage int

const (
	galTypes galleryPage = iota
	galMine
	galSystems
	numGalleryPages
)

// Tab order.
const (
	gaPages = iota
	gaFresh = gaPages + int(numGalleryPages)
	gaClose = gaFresh + 1
	gaCards = gaClose + 1
	gaCount = gaCards + 1
)

const (
	galCardW = 148
	galCardH = 171
	galGap   = 10
	galBall  = 52
)

// galleryCard is a planet to pick.
type galleryCard struct {
	spec  planetspec.Spec // as a moon (planetspec.System.Alone)
	title string
	path  string // its file, for one that can be deleted
}

// planetGallery is its state.
type planetGallery struct {
	on    bool
	page  galleryPage
	seeds [planetspec.Gas + 1]uint64 // of the types' landscapes, 0 = none drawn yet
	cards []galleryCard
	at    int // the card the keys are on
	top   int // the first row shown
	ask   int // the card whose Delete was clicked once, plus 1
	askAt time.Time

	dir   string // where systems are saved
	focus focusRing
	panel wRect
	grid  wRect
	cols  int
	rows  int
	pages [numGalleryPages]Button
	fresh Button
	close Button
}

// planetsDir is where planets by themselves are saved.
func planetsDir(dir string) string {
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "single")
}

// open shows the gallery.
func (g *planetGallery) open(dir string) {
	g.on, g.dir, g.focus, g.ask = true, dir, newFocusRing(gaCount), 0
	g.pages = [numGalleryPages]Button{{Label: "Types"}, {Label: "My planets"}, {Label: "From systems"}}
	g.fresh, g.close = Button{Label: "New landscapes"}, Button{Label: "Close"}
	if g.seeds == ([planetspec.Gas + 1]uint64{}) {
		g.shuffle()
	}
	g.turn(g.page)
}

func (g *planetGallery) shuffle() {
	for i := range g.seeds {
		g.seeds[i] = 1 + rand.Uint64N(999_999)
	}
}

// turn goes to page p.
func (g *planetGallery) turn(p galleryPage) {
	g.page, g.at, g.top, g.ask = p, 0, 0, 0
	g.fill()
}

// typePlanet is an ordinary planet of kind k.
func typePlanet(k planetspec.Kind, seed uint64) planetspec.Spec {
	s := planetspec.Spec{Seed: seed, Radius: 400, Metal: 20, Tilt: 0}
	switch k {
	case planetspec.Barren: // small enough for engines
		s.Radius, s.Metal, s.Engines = 240, 12, planetspec.MoonEngines(240)
	case planetspec.Metal:
		s.Radius, s.Metal = 280, 24
	case planetspec.Gas:
		s.Radius = 800
	}
	return s.Typical(k).FitMoon()
}

// fill makes the cards of the page.
func (g *planetGallery) fill() {
	g.cards = g.cards[:0]
	switch g.page {
	case galTypes:
		for _, k := range designKinds {
			g.cards = append(g.cards, galleryCard{spec: typePlanet(k, g.seeds[k]), title: kindTitles[k]})
		}
	case galMine:
		g.cards = savedPlanets(planetsDir(g.dir))
	case galSystems:
		own, _ := savedSystems(g.dir)
		var all []planetspec.System
		for _, f := range own {
			all = append(all, f.sys)
		}
		for _, s := range append(all, planetspec.Premade()...) {
			for n := 1; n <= s.Bodies(); n++ {
				title := s.Body(n).Called
				if title == "" {
					title = fmt.Sprintf("%s %d", s.Home.Name, n)
				}
				g.cards = append(g.cards, galleryCard{spec: s.Alone(n), title: title})
			}
		}
	}
	g.at = max(min(g.at, len(g.cards)-1), 0)
}

// savedPlanets are those saved in dir by themselves, the newest first.
func savedPlanets(dir string) (out []galleryCard) {
	if dir == "" {
		return nil
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	when := map[string]time.Time{}
	for _, p := range names {
		s, err := planetspec.LoadPlanet(p)
		if err != nil {
			continue
		}
		if st, err := os.Stat(p); err == nil {
			when[p] = st.ModTime()
		}
		out = append(out, galleryCard{spec: s, title: s.Called, path: p})
	}
	slices.SortStableFunc(out, func(a, b galleryCard) int { return when[b.path].Compare(when[a.path]) })
	return out
}

// keepPlanet saves body n of s by itself in dir, and says what came of it.
func keepPlanet(s planetspec.System, n int, dir string) (note string, bad bool) {
	dir = planetsDir(dir)
	if dir == "" {
		return "No settings folder to save in", true
	}
	p := s.Alone(n)
	saved := savedPlanets(dir)
	for _, c := range saved {
		if nowhere(c.spec) == nowhere(p) && c.spec.Engines == p.Engines && (p.Called == "" || p.Called == c.spec.Called) {
			return c.title + " is in My planets already", false
		}
	}
	if strings.TrimSpace(p.Called) == "" {
		p.Called = kindTitles[p.Kind]
	}
	rows := make([]systemRow, len(saved))
	for i, c := range saved {
		rows[i].sys.Home.Name = c.title
	}
	p.Called = freeName(p.Called, rows)
	if err := p.SavePlanet(filepath.Join(dir, planetFile(p.Called))); err != nil {
		return "The planet couldn't be saved: " + err.Error(), true
	}
	return p.Called + " is in My planets now", false
}

// layout places everything right of the creator's panel.
func (g *planetGallery) layout(beside wRect, sw, sh int32) {
	x := beside.X + beside.W + 20
	room := float32(sw) - x - 30
	g.cols = max(int((room-44+galGap)/(galCardW+galGap)), 1)
	g.cols = min(g.cols, 5)
	w := float32(g.cols*(galCardW+galGap)-galGap) + 44
	g.panel = wRect{x, beside.Y, w, beside.H}
	top := g.panel.Y + 16
	bw := (w - 44 - 2*8) / float32(numGalleryPages)
	for i := range g.pages {
		g.pages[i].R = wRect{x + 22 + float32(i)*(bw+8), top, bw, 42}
	}
	by := g.panel.Y + g.panel.H - 18 - 44
	g.fresh.R = wRect{x + 22, by, 190, 44}
	g.close.R = wRect{x + w - 22 - 130, by, 130, 44}
	g.grid = wRect{x + 22, top + 42 + 14, w - 44, by - 12 - top - 42 - 14}
	g.rows = max(int((g.grid.H+galGap)/(galCardH+galGap)), 1)
}

func (g *planetGallery) lines() int { return (len(g.cards) + g.cols - 1) / max(g.cols, 1) }

func (g *planetGallery) scroll(top int) { g.top = max(min(top, g.lines()-g.rows), 0) }

// card is where card i is, empty if it is scrolled out of sight.
func (g *planetGallery) card(i int) wRect {
	line := i/g.cols - g.top
	if line < 0 || line >= g.rows {
		return wRect{}
	}
	return wRect{g.grid.X + float32(i%g.cols)*(galCardW+galGap), g.grid.Y + float32(line)*(galCardH+galGap), galCardW, galCardH}
}

// deleteKey is where the Delete of card i is.
func (g *planetGallery) deleteKey(i int) wRect {
	r := g.card(i)
	if r.H == 0 || g.cards[i].path == "" {
		return wRect{}
	}
	return wRect{r.X + r.W - 30, r.Y + 6, 24, 24}
}

// update runs a frame of input. It returns the card that was picked, or nil, and whether that
// was with the keys, which have no place on the map to give it.
func (g *planetGallery) update(in wInput) (pick *galleryCard, byKey bool) {
	if g.ask > 0 && time.Since(g.askAt) > time.Duration(askTime*float64(time.Second)) {
		g.ask = 0
	}
	if in.Pressed && !g.panel.contains(in.MouseX, in.MouseY) {
		g.on = false
		return nil, false
	}
	g.focus.Update(in)
	if in.Pressed {
		g.focus.Cur = -1
	}
	if g.close.Update(in, g.focus.Cur == gaClose).Fired {
		g.on = false
		return nil, false
	}
	for i := range g.pages {
		if g.pages[i].Update(in, g.focus.Cur == gaPages+i).Fired && galleryPage(i) != g.page {
			g.turn(galleryPage(i))
			return nil, false
		}
	}
	if g.page == galTypes && g.fresh.Update(in, g.focus.Cur == gaFresh).Fired {
		g.shuffle()
		g.fill()
		return nil, false
	}
	if in.Wheel != 0 {
		if in.Wheel > 0 {
			g.scroll(g.top - 1)
		} else {
			g.scroll(g.top + 1)
		}
	}
	for i := range g.cards {
		if !in.Pressed {
			break
		}
		if g.deleteKey(i).contains(in.MouseX, in.MouseY) {
			if g.ask != i+1 {
				g.ask, g.askAt = i+1, time.Now()
				return nil, false
			}
			os.Remove(g.cards[i].path)
			g.ask = 0
			g.fill()
			g.scroll(g.top)
			return nil, false
		}
		if g.card(i).contains(in.MouseX, in.MouseY) {
			return &g.cards[i], false
		}
	}
	if step := g.step(in); step != 0 && len(g.cards) > 0 {
		if g.focus.Cur != gaCards {
			g.focus.Cur = gaCards
		} else {
			g.at = max(min(g.at+step, len(g.cards)-1), 0)
		}
		line := g.at / g.cols
		g.scroll(max(min(g.top, line), line-g.rows+1))
	}
	if g.focus.Cur == gaCards && in.key(wkEnter) && g.at < len(g.cards) {
		return &g.cards[g.at], true
	}
	return nil, false
}

// step is how far the arrow keys go through the cards.
func (g *planetGallery) step(in wInput) int {
	switch {
	case in.key(wkLeft):
		return -1
	case in.key(wkRight):
		return 1
	case in.key(wkUp):
		return -g.cols
	case in.key(wkDown):
		return g.cols
	}
	return 0
}

// drawGallery runs and draws the gallery.
func (a *App) drawGallery(l designLayout, in wInput, sw, sh int32) {
	d := &a.menu.design
	g := &d.gallery
	g.layout(l.panel, sw, sh)
	if pick, byKey := g.update(in); pick != nil {
		if byKey {
			g.on = false
			d.tab = tabOrbit
			d.addAnywhere(pick.spec)
		} else {
			d.take(pick.spec)
		}
		d.show()
		d.remember()
	}
	if !g.on {
		return
	}
	uiPanel(g.panel.screen())
	for i := range g.pages {
		uiButton(g.pages[i].R.screen(), g.pages[i].Label, wFontPx, keyState{hot: wHot(g.pages[i].R), focus: g.focus.Cur == gaPages+i, on: galleryPage(i) == g.page})
	}
	if g.page == galTypes {
		drawButtonW(&g.fresh, g.focus.Cur == gaFresh)
	}
	drawButtonW(&g.close, g.focus.Cur == gaClose)
	if len(g.cards) == 0 {
		textMid(faceBody, "Planets you save show up here", int32(g.grid.X+g.grid.W/2), int32(g.grid.Y)+30, wFontPx, lightDim)
	}
	spin := a.ballSpin()
	for i := range g.cards {
		r, c := g.card(i), &g.cards[i]
		if r.H == 0 {
			continue
		}
		hot := wHot(r)
		uiKey(r.screen(), keyState{hot: hot, focus: g.focus.Cur == gaCards && g.at == i})
		at := rl.NewVector2(r.X+r.W/2, r.Y+74)
		size := float32(mathx.Clamp(galBall*(0.55+0.45*c.spec.Radius/600), 26, galBall+6))
		if !a.drawBall(a.picture(picOf(&c.spec, false)), at, size, mathx.V3(-0.55, 0.5, 0.75), spin+float64(i)) {
			softRing(at, size, 1.5, rl.Fade(kindDot(&c.spec), 0.7))
		}
		col := lightText
		if hot {
			col = rl.White
		}
		textMid(faceBody, fitText(c.title, 19, galCardW-12), int32(at.X), int32(r.Y)+138, 19, col)
		if k := g.deleteKey(i); k.H > 0 && (hot || g.ask == i+1) {
			if g.ask == i+1 {
				textMid(faceBody, "Delete?", int32(at.X), int32(r.Y)+8, 18, designBad)
			}
			c := rl.NewVector2(k.X+k.W/2, k.Y+k.H/2)
			x := designBad
			if !wHot(k) {
				x = lightDim
			}
			softLine([]rl.Vector2{{X: c.X - 6, Y: c.Y - 6}, {X: c.X + 6, Y: c.Y + 6}}, 2.4, x, nil)
			softLine([]rl.Vector2{{X: c.X + 6, Y: c.Y - 6}, {X: c.X - 6, Y: c.Y + 6}}, 2.4, x, nil)
		}
	}
	if n := float32(g.lines()); g.lines() > g.rows {
		h := float32(g.rows)*(galCardH+galGap) - galGap
		fillRound(wRect{g.panel.X + g.panel.W - 13, g.grid.Y + h*float32(g.top)/n, 4, h * float32(g.rows) / n}.rl(), 1, 4, uiText(true))
	}
}
