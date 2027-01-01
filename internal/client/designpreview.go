package client

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The planet that turns beside the designer (designer.go), and how the rest of
// the menu opens and leaves it.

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

// landscapes is how many seeds a new landscape tries until a match works on one.
const landscapes = 12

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

// shownStamps is what was placed on the planet on the screen, if it is body.
func (p *designPreview) shownStamps(body int) planetspec.Stamps {
	switch {
	case !p.has || p.key.body != body:
		return ""
	case body == 0:
		return p.key.home.spec.Stamps
	}
	return p.key.moon.Stamps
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
	st := a.menu.setup
	s := a.menu.design.sys
	s.Home.Name = "Preview" // a missing name says nothing about the planet
	st.Design, st.Designed, st.Starts = &s, true, 0
	if n := a.menu.design.players; n > 0 && n != st.Players() {
		st = st.withPlayers(n)
		st.Teams = [MaxSlots]uint8{}
	}
	return st.chosen()
}

// designFrame is a frame of the designer before anything is drawn: typing,
// and the planet.
func (a *App) designFrame() {
	d := &a.menu.design
	d.typing(typed)
	if mod := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) || rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper); mod {
		switch shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift); {
		case rl.IsKeyPressed(rl.KeyY), rl.IsKeyPressed(rl.KeyZ) && shift:
			d.redo()
		case rl.IsKeyPressed(rl.KeyZ):
			d.undo()
		}
	}
	if d.tab == tabPlace && !a.textFocus() && d.openList() == nil && d.ask == nil && !d.gallery.on && a.cfg.ScreenshotPath == "" {
		mod := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl) || rl.IsKeyDown(rl.KeyLeftSuper) || rl.IsKeyDown(rl.KeyRightSuper)
		d.keysOnPlanet(readPlaceKeys(float64(rl.GetFrameTime()), mod))
	}
	if d.chartOn() && !a.textFocus() && (d.body > 0 || d.onBelt()) && d.ask == nil && !d.gallery.on && d.map2.hand == nil && d.map2.drag == 0 && rl.IsKeyPressed(rl.KeyDelete) {
		if d.onBelt() {
			d.removeBelt()
		} else {
			d.sys.Remove(d.body - 1)
			d.look(d.body - 1)
			d.changed()
		}
		d.remember()
	}
	if a.cfg.PreviewPlanet == nil {
		return
	}
	a.takeDesign(d.preview.ask(a.designKey(), a.cfg.ScreenshotPath != "", a.designWork))
}

// designKey is what the designer shows now.
func (a *App) designKey() designKey {
	d, st := &a.menu.design, a.designSetup()
	key := designKey{home: homeKey{nowhere(st.Design.Home), st.Seed, st.Players()}, body: d.body, q: a.quality}
	if d.body > 0 {
		key.moon = nowhere(st.Design.Moon[d.body-1])
	}
	return key
}

// nowhere is s without its orbit, what moves it and its own name: with others it is no other planet.
func nowhere(s planetspec.Spec) planetspec.Spec {
	s.Around, s.Orbit, s.Tilt, s.Angle, s.Engines, s.Called = 0, 0, 0, 0, 0, ""
	return s
}

// designWork is making it.
func (a *App) designWork() designWork {
	key, st, p := a.designKey(), a.designSetup(), &a.menu.design.preview
	verdict, known := p.verdict, p.said && p.judged == key.home
	home, show := a.cfg.PreviewPlanet(st, 1), a.cfg.PreviewPlanet(st, protocol.BodyID(key.body+1))
	var others []func() (protocol.TerrainData, error) // the same planet with other seeds
	var seeds []uint64
	if d := &a.menu.design; d.search && key.body == 0 {
		d.search = false
		for range landscapes {
			t := *st.Design
			t.Home.Seed = rand.Uint64N(1_000_000)
			try := st
			try.Design = &t
			seeds, others = append(seeds, t.Home.Seed), append(others, a.cfg.PreviewPlanet(try, 1))
		}
	}
	return func(stale func() bool, say func(error)) designResult {
		r := designResult{key: key, err: verdict}
		if key.body == 0 {
			r.td, r.err = show()
			for i := 0; r.err != nil && i < len(others) && !stale(); i++ {
				if td, err := others[i](); err == nil {
					r.td, r.err, r.key.home.spec.Seed = td, nil, seeds[i]
				}
			}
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
		r.pm = buildPlanetMesh(r.td)
		if key.q != QualityClassic && !stale() {
			r.body = buildLookBody(r.pm, key.q)
		}
		return r
	}
}

// takeDesign shows a planet that has just been finished, unless the graphics
// quality has changed since.
func (a *App) takeDesign(r designResult, ok bool) {
	switch {
	case ok && r.key.q == a.quality:
		a.menu.design.found(r.key.home.spec)
		a.showDesign(r)
	case ok:
		a.menu.design.preview.has = false
	}
}

// found takes over the seed that the search for a new landscape ended on, if
// the planet is still the one it was for.
func (d *designer) found(s planetspec.Spec) {
	if mine := nowhere(d.sys.Home); mine.Seed != s.Seed {
		seed := s.Seed
		mine.Name, mine.Seed = s.Name, s.Seed
		if mine != s || d.typedIn == dsSeed {
			return
		}
		d.sys.Home.Seed, d.last.Home.Seed = seed, seed // one change, with the click on the button
		if d.body == 0 {
			d.seedText = strconv.FormatUint(seed, 10)
		}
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
	if !a.menu.design.backdrop || !a.menu.design.still && a.menu.design.tab != tabPlace {
		a.cam.Orbit(frame*speed, 0)
	}
	if !a.menu.design.backdrop {
		return
	}
	a.cam.Dist = mathx.Clamp(designDist(a.bodyRadius(a.focus))*max(a.menu.design.zoom, 0.1), a.cam.MinDist, a.cam.MaxDist)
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

// systems are the systems to choose from for a match: those made here, the
// newest first, then the premade ones.
func (a *App) systems() (out []planetspec.System) {
	own, _ := savedSystems(a.planetDir())
	for _, f := range own {
		out = append(out, f.sys)
	}
	return append(out, planetspec.Premade()...)
}

// openDesigner opens the designer where it was left, or on a new planet.
func (a *App) openDesigner() {
	d := &a.menu.design
	s, base, path := d.sys, d.base, d.path
	if s == (planetspec.System{}) {
		s = a.freshSystem()
		base = s
	}
	d.players = max(a.menu.setup.Players(), 2)
	d.open(s, a.planetDir())
	d.base, d.path = base, path
	if a.matchScreen() < 0 {
		d.use.Label = "Play"
	}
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
	a.openSystems()
	a.openDesigner()
	d.question(fmt.Sprintf("%s isn't saved.", d.title()), designAnswer{"Save", func() { d.store(quit) }}, designAnswer{label: "Cancel"}, designAnswer{"Quit", quit})
}

// useDesign is the designer's Use it: the setup plays on this planet.
func (a *App) useDesign() { a.useSystem(a.menu.design.sys) }

// textFocus reports whether the keys go to a text field of the menu.
func (a *App) textFocus() bool {
	switch a.menu.top() {
	case mmDesign:
		at := a.menu.design.focus.Cur
		return at == dsName || at == dsCalled || at == dsSeed || at >= dsSliders && at < dsSave
	case mmSetup, mmLobby:
		return a.menu.seedFocus
	case mmOnline:
		return a.menu.online.typing()
	case mmSystems:
		return a.menu.systems.naming
	}
	return false
}

// beltDemo is the premade system with an asteroid belt.
func beltDemo() planetspec.System {
	all := planetspec.Premade()
	return all[max(slices.IndexFunc(all, func(s planetspec.System) bool { return s.Belt.Is() }), 0)]
}

// demoDesign opens the designer for a screenshot (Config.DemoMenu):
// "designer", "designer-moon" (its second moon), "designer-close" (two moons
// too close together), "designer-islands" (a planet that is refused),
// "designer-orbits", "-hills", "-climate" (pages) and "-gas" (its second body)
// for a system around a gas giant, "designer-ten", "-ten-orbits" and "-ten-around" for one with ten bodies,
// "designer-map", "-map-ten", "-hand" (a planet about to be put down) and "-gallery" for the large map,
// "designer-belt", "-belt-new" (without one yet), "-belt-many", "-belt-land" (on the small map) for the asteroid belt and "designer-engines" for what moves a moon,
// "designer-parts", "-metal" and "-select" for a planet of four equal parts,
// "designer-small", "systems", "systems-premade" and "systems-belt" (the list of them), "designer-unsaved" (the question before changes are
// dropped), "setup-designed" or "setup-belt" (the setup screen with a designed system).
func (m *mainMenu) demoDesign(demo string) {
	s := planetspec.Spec{Name: "Highlands", Seed: 2, Radius: 500, Water: 0.3, Relief: 0.09, Metal: 30}.System()
	s.Add(planetspec.Moon{Kind: planetspec.Barren, Seed: 5, Radius: 250, Water: 0.2, Relief: 0.08, Metal: 12, Orbit: 2000, Tilt: 15})
	s.Add(planetspec.Moon{Kind: planetspec.Barren, Seed: 8, Radius: 350, Water: 0.4, Relief: 0.05, Metal: 18, Orbit: 4000, Tilt: -10})
	body := 0
	m.design.tab = tabLand
	switch demo {
	case "designer", "designer-unsaved":
	case "designer-map", "designer-gallery", "designer-hand", "designer-map-ten":
		s, m.design.tab = planetspec.Premade()[6], tabOrbit
		if demo == "designer-map-ten" {
			s = planetspec.Generate(3, planetspec.MaxBodies, 1, 2)
		}
		s.Home.Called, s.Moon[1].Called = "Dustfall", "Deepwater"
		s.SetStart(3, true)
	case "designer-parts", "designer-metal", "designer-select":
		s.Home.Parts, s.Home.Called = 4, "Evenwood"
		if demo == "designer-metal" {
			m.design.tab, m.design.players = tabMetal, 4
		}
	case "designer-moon":
		body = 2
	case "designer-close":
		body, s.Moon[1].Orbit = 2, 2250
	case "designer-islands":
		s = planetspec.Spec{Name: "Archipelago", Seed: 3, Radius: 650, Water: 0.7, Relief: 0.05, Metal: 30}.System()
	case "designer-orbits", "designer-gas", "designer-hills", "designer-climate":
		s = planetspec.Premade()[4]
		m.design.tab = map[string]designTab{"designer-orbits": tabOrbit, "designer-hills": tabHills, "designer-climate": tabClimate}[demo]
		if demo == "designer-gas" {
			body = 1
		}
	case "designer-place":
		var err error
		if s, err = planetspec.Load(os.Getenv("ORBITFALL_SYSTEM")); err != nil {
			return
		}
		m.design.tab = tabPlace
	case "designer-ten", "designer-ten-orbits", "designer-ten-around": // ten bodies, the last page with its list open
		s = planetspec.Generate(3, planetspec.MaxBodies, 1, 2)
		if demo != "designer-ten" {
			m.design.tab, body = tabOrbit, 5
		}
	case "designer-belt", "designer-belt-new", "designer-belt-many", "designer-belt-land", "designer-engines":
		s, m.design.tab = beltDemo(), tabOrbit
		switch demo {
		case "designer-belt-new":
			s.Belt = planetspec.Belt{}
		case "designer-belt-many":
			s = planetspec.Generate(3, planetspec.MaxBodies, 1, 2)
		case "designer-belt-land":
			m.design.tab = tabLand
		case "designer-engines":
			body = 1
		}
	case "designer-small":
		s = planetspec.Spec{Name: "Pebble", Seed: 5, Radius: 300, Water: 0.2, Relief: 0.12, Metal: 20}.System()
	case "setup-designed", "setup-systems", "setup-belt":
		if demo == "setup-belt" {
			s = beltDemo()
		}
		m.push(mmSetup)
		m.setup.Design, m.setup.Designed = &s, true
		m.design.sys = s
		return
	case "systems", "systems-premade", "systems-belt": // the list, with three that somebody made
		u := newSystemsUI()
		for i, name := range []string{"Highlands", "Three Kings", "Long Way Home"} {
			t := planetspec.Generate(uint64(3+i), 2+3*i, 1, 2)
			t.Home.Name = name
			t.SetStart(3, i > 0)
			u.own = append(u.own, systemRow{sys: t, path: name})
		}
		u.sel[0], u.tab = 1, 0
		if demo == "systems-premade" {
			u.sel[1], u.tab = 6, 1
		} else if demo == "systems-belt" {
			u.sel[1], u.tab = len(u.pre)-1, 1
		}
		m.systems = u
		m.push(mmSystems)
		return
	default:
		return
	}
	m.push(mmSystems)
	m.push(mmDesign)
	tab := m.design.tab
	m.design.open(s, "")
	m.design.tab = tab
	m.design.look(body)
	switch demo {
	case "designer-belt", "designer-belt-many":
		m.design.pickBelt()
	case "designer-gallery":
		m.design.gallery.open("")
	case "designer-select": // three things placed in every part, and one of them picked
		d, at := &m.design, mathx.Vec3{}
		d.tab, d.sys.Home.Water = tabPlace, 0.1
		for i, p := range []planetspec.Stamp{{Tool: planetspec.Trees, Size: 50, Level: 1}, {Tool: planetspec.Plateau, Size: 60, Level: 0.6}, {Tool: planetspec.Platform, Size: 55, Level: 0.2, Style: planetspec.Ramps2}} {
			p.At = mathx.V3(0.25-0.25*float64(i), 0.55-0.3*float64(i), 1).Norm()
			if i == 2 {
				at = p.At
			}
			d.lay(p)
		}
		d.brush.tool = toolSelect
		d.pick(d.nearest(at))
	case "designer-hand":
		m.design.take(typePlanet(planetspec.Lush, 5))
	}
	if demo == "designer-ten-around" {
		m.design.around.Open = true
	}
	if demo == "designer-unsaved" {
		m.design.sys.Home.Water = 0.4
		m.design.begin(newPlanet())
	}
}
