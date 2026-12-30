package client

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	tut "github.com/IhsanKhawaja/PA-Recreation/internal/lessons"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// pupil plays a lesson without a window: it does what the lesson says next, with
// the client's own functions for what a click or key orders, and whatever a test
// makes it do in between.
type pupil struct {
	t     *testing.T
	g     *tut.Game
	run   *lessonRun
	cat   map[protocol.DefID]protocol.DefInfo
	env   map[protocol.BodyID]placeEnv
	snap  protocol.Snapshot
	marks bookmarks
	keys  ActionMap

	sel     selection
	placing protocol.DefID
	mode    orderMode
	focus   protocol.BodyID
	system  bool
	dir     mathx.Vec3
	dist    float64
	gauge   int
	cmds    []protocol.Command

	rng    *rand.Rand
	log    []string
	last   string
	metal0 bool // no metal is ever stored
}

func newPupil(t *testing.T, n int) *pupil {
	g, err := tut.New(lessons[n].id)
	if err != nil {
		t.Fatal(err)
	}
	p := &pupil{t: t, g: g, cat: map[protocol.DefID]protocol.DefInfo{}, env: map[protocol.BodyID]placeEnv{}, keys: DefaultActionMap(), focus: 1, dist: 1.85, gauge: -1, rng: rand.New(rand.NewPCG(uint64(n), 7))}
	for _, d := range g.DefCatalog() {
		p.cat[d.ID] = d
	}
	spots := map[string]LessonSpot{}
	for k, s := range g.Spots {
		spots[k] = LessonSpot(s)
	}
	m := LessonMatch{Sim: g, Terrain: g.Terrains(), Spots: spots}
	for i := range m.Terrain {
		td := &m.Terrain[i]
		surf := make([]float64, len(td.Heights))
		for i, h := range td.Heights {
			surf[i] = max(h, td.SeaLevel)
		}
		p.env[td.Body] = placeEnv{td: td, loc: geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), surface: surf}
	}
	p.run = newLessonRun(n, m)
	p.look()
	p.home()
	return p
}

func (p *pupil) look() { p.snap = p.g.SnapshotFor(localPlayer) }

// home is F1.
func (p *pupil) home() {
	p.focus, p.system, p.dist = 1, false, 1.85
	if u, ok := findCommander(p.snap, localPlayer); ok {
		p.dir = u.Pos.Norm()
	} else if z, ok := landingZoneOf(p.snap.Landing, localPlayer); ok {
		p.dir = z.Center.Norm()
	}
	p.run.tally.did[didHome]++
}

func (p *pupil) view() *lessonView {
	return &lessonView{curr: &p.snap, catalog: p.cat, terrain: p.run.match.Terrain, spots: p.run.match.Spots, keys: p.keys, marks: &p.marks,
		sel: p.sel, placing: p.placing, mode: p.mode, home: p.run.home, focus: p.focus, system: p.system, dir: p.dir, dist: p.dist, gauge: p.gauge,
		surface: func(b protocol.BodyID, q mathx.Vec3) mathx.Vec3 {
			e := p.env[b]
			return q.Norm().Scale(e.loc.Interpolate(q.Norm(), e.surface))
		},
		fits: func(d protocol.DefID, b protocol.BodyID, q mathx.Vec3) (mathx.Vec3, bool) {
			pl := p.env[b].place(p.cat[d], q, b, localPlayer, p.snap.Units, p.cat)
			for _, c := range p.env[b].td.MetalSpots {
				if p.env[b].td.Cells[c].Scale(p.env[b].surface[c]).Dist(pl.Pos) < p.cat[d].Radius+20 {
					return pl.Pos, false
				}
			}
			return pl.Pos, pl.OK
		},
		tally: p.run.tally}
}

// tick is one tick of the match, with the lesson looking at it.
func (p *pupil) tick() move {
	if p.metal0 {
		p.g.Player(localPlayer).Metal.Stored = 0
	}
	p.g.Step(p.cmds)
	p.cmds = p.cmds[:0]
	p.look()
	p.sel = p.sel.prune(p.snap.Units, localPlayer)
	v := p.view()
	p.run.update(v, 1.0/sim.TickRate)
	if s := p.run.now(); s != nil && p.run.ticked == 0 {
		m := s.next(v)
		if line := fmt.Sprintf("%d %s: %s", p.run.step+1, s.title, m.text); line != p.last {
			p.last = line
			p.log = append(p.log, fmt.Sprintf("%5.0fs  %s", float64(p.g.Tick())/sim.TickRate, line))
		}
		if m.text == "" {
			p.t.Fatalf("no text for a move in %q\n%s", s.title, p.story())
		}
		return m
	}
	return move{}
}

func (p *pupil) story() string { return strings.Join(p.log[max(0, len(p.log)-25):], "\n") }

func (p *pupil) give(cmds ...protocol.Command) {
	p.cmds = append(p.cmds, cmds...)
	p.run.tally.orders = append(p.run.tally.orders, cmds...)
}

func (p *pupil) turn(ang float64, axis mathx.Vec3) {
	k := axis.ProjectOnPlane(p.dir).Norm()
	s, c := math.Sincos(ang)
	p.dir = p.dir.Scale(c).Add(k.Cross(p.dir).Scale(s)).Norm()
	p.run.tally.turned += ang
}

func (p *pupil) unitAt(id protocol.EntityID) *protocol.UnitState {
	for i := range p.snap.Units {
		if p.snap.Units[i].ID == id {
			return &p.snap.Units[i]
		}
	}
	return nil
}

func (p *pupil) roles() roles { return selectionRoles(p.sel, p.snap.Units, p.cat) }

// click is a left click on the map.
func (p *pupil) click(body protocol.BodyID, pos mathx.Vec3, id protocol.EntityID, shift bool) {
	if p.snap.Landing.On {
		if z, ok := landingZoneOf(p.snap.Landing, localPlayer); ok {
			if ok, _ := landingCheck(z, p.env[body].loc, body, pos); ok {
				p.give(landCommand(localPlayer, body, pos))
			}
		}
		return
	}
	ro := p.roles()
	switch {
	case p.placing != "":
		pl := p.env[body].place(p.cat[p.placing], pos, body, localPlayer, p.snap.Units, p.cat)
		if tab := slices.IndexFunc(ro.tabs, func(t builderTab) bool { return contains(p.cat[t.def.ID].Builds, p.placing) }); tab >= 0 && pl.OK {
			if c, ok := buildCommand(localPlayer, buildersOf(ro.tabs, p.placing), p.placing, body, pl.Pos, shift); ok {
				p.give(c)
			}
		}
		if !shift {
			p.placing = ""
		}
	case p.mode == modeAttack:
		if c, ok := moveCommand(localPlayer, p.sel, body, pos, true, shift); ok {
			p.give(c)
		}
		p.mode = modeNone
	default:
		p.sel = p.sel[:0]
		if u := p.unitAt(id); u != nil && u.Owner == localPlayer {
			p.sel = selection{id}
		}
	}
}

// dragBuild is a drag with a structure picked (buildline.go).
func (p *pupil) dragBuild(body protocol.BodyID, from, to mathx.Vec3, shift bool) {
	info, e := p.cat[p.placing], p.env[body]
	ro := p.roles()
	tab := slices.IndexFunc(ro.tabs, func(t builderTab) bool { return contains(p.cat[t.def.ID].Builds, p.placing) })
	if tab < 0 {
		return
	}
	first := buildSite{placement: e.place(info, from, body, localPlayer, p.snap.Units, p.cat)}
	first.facing = turnTo(first.Pos, to, info.Radius, first.facing)
	sites := e.buildLine(info, first, to, 100, body, localPlayer, p.snap.Units, p.cat, queuedSites(buildersOf(ro.tabs, p.placing), p.snap.Units, body, p.cat))
	p.give(buildCommands(localPlayer, buildersOf(ro.tabs, p.placing), p.placing, body, sites, shift)...)
	if !shift {
		p.placing = ""
	}
}

func (p *pupil) rightClick(body protocol.BodyID, pos mathx.Vec3, id protocol.EntityID) {
	if p.placing != "" {
		p.placing = ""
		return
	}
	if len(transferUnits(p.sel, p.snap.Units, p.cat, body)) > 0 {
		if c, ok := transferCommand(localPlayer, p.sel, p.snap.Units, p.cat, body, pos, false); ok {
			p.give(c)
		}
	}
	_, cmds := rightClickCommands(localPlayer, p.sel, p.snap.Units, p.cat, rightClickTarget{unit: p.unitAt(id), ground: true, body: body, pos: pos}, p.mode == modeAttack, false)
	p.give(cmds...)
	p.mode = modeNone
}

// do makes the move m.
func (p *pupil) do(m move) {
	p.gauge = -1
	var at pointer
	if len(m.at) > 0 {
		at = m.at[p.rng.IntN(len(m.at))]
		if u := p.unitAt(at.id); u != nil {
			at.pos = u.Pos
		}
	}
	shift := m.mod == modShift
	switch m.do {
	case gClick, gModClick:
		switch at.kind {
		case ptBuild:
			if slices.ContainsFunc(p.roles().tabs, func(t builderTab) bool { return contains(p.cat[t.def.ID].Builds, at.def) }) {
				p.placing, p.mode = at.def, modeNone
			}
		case ptQueue:
			n := 1
			if shift {
				n = 5
			}
			if c, ok := queueCommand(localPlayer, p.roles().factories, at.def, n, false); ok {
				p.give(c)
			}
		case ptOrder:
			if c, ok := repeatCommand(localPlayer, p.sel, p.snap.Units, p.cat); ok {
				p.give(c)
			}
		default:
			if len(m.at) > 0 {
				p.click(at.body, at.pos, at.id, shift)
			}
		}
	case gPlace:
		p.dragBuild(m.at[0].body, m.at[0].pos, m.at[1].pos, shift)
	case gRightClick:
		if len(m.at) > 0 {
			p.rightClick(at.body, at.pos, at.id)
		}
	case gKey:
		p.key(m.key, m.mod)
	case gBox:
		p.sel = p.sel[:0]
		for _, q := range m.at {
			p.sel = p.sel.set([]protocol.EntityID{q.id}, true)
		}
	case gLine:
		us := formationUnits(p.sel, p.snap.Units, p.cat, at.body, false)
		e := p.env[at.body]
		spots := formationSpots([]mathx.Vec3{m.at[0].pos, m.at[1].pos}, e.td.Radius, us, formationGround{td: e.td, loc: e.loc}, true)
		p.give(formationCommands(localPlayer, us, spots, at.body, false, false)...)
		p.run.tally.did[didLine]++
	case gPull:
		axis := mathx.V3(p.rng.Float64()-0.5, p.rng.Float64()-0.5, p.rng.Float64()-0.5)
		ang := 0.4
		if len(m.at) > 0 { // along the ground to what the arrow points at
			axis, ang = p.dir.Cross(at.pos.Norm()), min(0.4, p.dir.AngleTo(at.pos.Norm()))
		}
		p.turn(ang, axis)
	case gZoomIn:
		p.dist = max(p.dist*0.85, 1.12)
	case gZoomOut:
		if p.dist *= 1.2; p.dist > 8 {
			p.system = true
		}
	case gZoomOnto:
		p.focus, p.system, p.dist = at.body, false, 3
	case gHover:
		p.gauge = at.n
	}
}

func (p *pupil) key(k int32, mod modKey) {
	if k >= rl.KeyZero && k <= rl.KeyNine {
		_, slot := markOf(k, mod == modCtrl, mod == modShift || mod == modShiftAlt, mod == modAlt || mod == modShiftAlt)
		switch mod {
		case modShiftAlt:
			p.marks.spots[slot] = camSpot{saved: true, body: p.focus, system: p.system, dir: vec(p.dir), dist: p.dist}
			p.run.tally.did[didSaveSpot]++
		case modAlt:
			if s := p.marks.spots[slot]; s.saved {
				d := math.Pi
				if !s.system && !p.system && s.body == p.focus {
					d = mvec(s.dir).AngleTo(p.dir)
				}
				p.run.tally.jumped = max(p.run.tally.jumped, d)
				p.run.tally.did[didGoSpot]++
				p.focus, p.system, p.dir, p.dist = s.body, s.system, mvec(s.dir), s.dist
			}
		case modCtrl:
			if len(p.sel) > 0 {
				p.marks.groups[slot] = slices.Clone(p.sel)
				p.run.tally.did[didSaveGroup]++
			}
		default:
			if g := p.marks.groups[slot].prune(p.snap.Units, localPlayer); len(g) > 0 {
				p.sel, p.placing, p.mode = slices.Clone(g), "", modeNone
				p.run.tally.did[didPickGroup]++
			}
		}
		return
	}
	for _, act := range p.keys.ActionsFor(k) {
		switch act {
		case ActCommander:
			p.home()
		case ActNextBody:
			p.focus, p.system = nextFocus(p.focus, p.snap), false
		case ActAttackMove:
			if len(mobileUnits(p.sel, p.snap.Units, p.cat, nil)) > 0 {
				p.mode, p.placing = modeAttack, ""
			}
		}
	}
}

// odd is something the lesson didn't ask for.
func (p *pupil) odd() {
	r := p.rng
	var mine []*protocol.UnitState
	for i := range p.snap.Units {
		if p.snap.Units[i].Owner == localPlayer {
			mine = append(mine, &p.snap.Units[i])
		}
	}
	at := p.dir.Add(mathx.V3(r.Float64()-0.5, r.Float64()-0.5, r.Float64()-0.5).Scale(0.5)).Norm()
	e, ok := p.env[p.focus]
	if !ok {
		p.home()
		return
	}
	pos := at.Scale(e.loc.Interpolate(at, e.surface))
	var id protocol.EntityID
	if len(mine) > 0 {
		id = mine[r.IntN(len(mine))].ID
	}
	switch r.IntN(12) {
	case 0:
		p.sel = p.sel[:0]
	case 1:
		p.sel = selection{}
		if id != 0 {
			p.sel = selection{id}
		}
	case 2:
		p.rightClick(p.focus, pos, 0)
	case 3:
		p.click(p.focus, pos, 0, r.IntN(2) == 0)
	case 4:
		p.turn(r.Float64()*2, mathx.V3(r.Float64()-0.5, r.Float64()-0.5, r.Float64()-0.5))
	case 5:
		p.dist = 1.12 + 6*r.Float64()
	case 6:
		p.key(p.keys.Key(ActNextBody), modNone)
	case 7:
		p.system = true
	case 8:
		p.key(int32(rl.KeyOne)+int32(r.IntN(3)), modKey(r.IntN(5)))
	case 9:
		if ro := p.roles(); len(ro.tabs) > 0 {
			p.placing = p.cat[ro.tabs[0].def.ID].Builds[r.IntN(len(p.cat[ro.tabs[0].def.ID].Builds))]
			p.click(p.focus, pos, 0, r.IntN(2) == 0)
		}
	case 10:
		if c, ok := stopCommand(localPlayer, p.sel); ok {
			p.give(c)
		}
	case 11: // delete a building
		if del := deletableStructures(selection{id}, p.snap.Units, p.cat, localPlayer); len(del) > 0 {
			p.give(protocol.Command{Player: localPlayer, Kind: protocol.CmdDeleteStructures, Units: del})
		}
	}
}

// play goes on until the lesson is over, acting every pace ticks, for at most
// limit seconds of the match.
func (p *pupil) play(pace int, limit float64) {
	end := p.g.Tick() + uint64(limit*sim.TickRate)
	for i := 0; p.run.state == runOn && p.g.Tick() < end; i++ {
		m := p.tick()
		if m.text != "" && i%pace == 0 {
			p.do(m)
		}
	}
}

func eachLesson(t *testing.T, f func(t *testing.T, n int)) {
	for n := range lessons {
		t.Run(lessons[n].id, func(t *testing.T) { t.Parallel(); f(t, n) })
	}
}

func (p *pupil) wantDone(t *testing.T) {
	t.Helper()
	if p.run.state != runDone {
		t.Fatalf("after %d s: state %d at step %d\n%s", p.g.Tick()/sim.TickRate, p.run.state, p.run.step+1, p.story())
	}
	t.Logf("done after %d s of the match", p.g.Tick()/sim.TickRate)
}

// A player who does what the lesson says finishes it, in about the time that the
// list of lessons gives.
func TestLessonsFollowed(t *testing.T) {
	eachLesson(t, func(t *testing.T, n int) {
		p := newPupil(t, n)
		p.play(16, float64(lessons[n].minutes)*60*2+60)
		p.wantDone(t)
		for i, s := range p.run.skip {
			if s {
				t.Errorf("step %d was skipped", i+1)
			}
		}
	})
}

// A player who only watches loses nothing but time: every lesson can still be
// finished after five minutes of nothing.
func TestLessonsWait(t *testing.T) {
	eachLesson(t, func(t *testing.T, n int) {
		p := newPupil(t, n)
		for range 300 * sim.TickRate {
			p.tick()
		}
		if p.run.state != runOn {
			t.Fatalf("state %d after waiting", p.run.state)
		}
		p.play(40, 1200)
		p.wantDone(t)
	})
}

// A player who does everything in the wrong order, takes back orders and deletes
// buildings for two minutes is led on from there.
func TestLessonsWrongOrder(t *testing.T) {
	seeds := 4
	if testing.Short() {
		seeds = 1
	}
	eachLesson(t, func(t *testing.T, n int) {
		for seed := range seeds {
			p := newPupil(t, n)
			p.rng = rand.New(rand.NewPCG(uint64(seed), 99))
			for i := 0; i < 120*sim.TickRate && p.run.state == runOn; i++ {
				m := p.tick()
				if i%10 == 0 && p.rng.IntN(3) > 0 {
					p.odd()
				} else if i%10 == 5 && m.text != "" && p.rng.IntN(4) == 0 {
					p.do(m)
				}
			}
			if p.run.state == runLost {
				continue // it sent the commander to its death: "Try again"
			}
			p.play(16, 1200)
			p.wantDone(t)
		}
	})
}

// A player without a store of metal builds from the income alone.
func TestLessonsBroke(t *testing.T) {
	eachLesson(t, func(t *testing.T, n int) {
		p := newPupil(t, n)
		p.metal0 = true
		p.play(16, 1800)
		p.wantDone(t)
	})
}

// Every lesson can be skipped through, from any step.
func TestLessonsSkipped(t *testing.T) {
	for n := range lessons {
		p := newPupil(t, n)
		for range len(lessons[n].steps) {
			p.tick()
			p.run.skipStep(p.view())
		}
		if p.run.state != runDone {
			t.Errorf("%s: state %d after skipping every step", lessons[n].id, p.run.state)
		}
	}
}

// When the commander dies the lesson is lost, and a new one can be finished.
func TestLessonsLost(t *testing.T) {
	for n := range lessons {
		p := newPupil(t, n)
		for range 100 {
			if m := p.tick(); m.text != "" {
				p.do(m)
			}
		}
		if c := p.g.Unit(p.g.Player(localPlayer).Commander); c != nil {
			c.Health = 0
		} else {
			t.Fatalf("%s: no commander after 100 ticks", lessons[n].id)
		}
		for range 5 {
			p.tick()
		}
		if p.run.state != runLost {
			t.Errorf("%s: state %d without a commander", lessons[n].id, p.run.state)
		}
	}
}

// Every name and key in a text is one the game knows, whatever the player has
// bound, and the lessons are those of internal/lessons.
func TestLessonTexts(t *testing.T) {
	cat := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range (&sim.World{}).DefCatalog() {
		cat[d.ID] = d
	}
	check := func(where, s string) {
		if _, unknown := lessonText(s, DefaultActionMap(), cat); len(unknown) > 0 {
			t.Errorf("%s: nothing stands for %q", where, unknown)
		}
		if strings.ContainsAny(s, "–—") {
			t.Errorf("%s: a dash in %q", where, s)
		}
	}
	if len(lessons) != len(tut.All) {
		t.Fatalf("%d lessons, %d matches", len(lessons), len(tut.All))
	}
	for i, l := range lessons {
		if l.id != tut.All[i] {
			t.Errorf("lesson %d is %q, its match %q", i+1, l.id, tut.All[i])
		}
		check(l.id, l.end)
		for _, s := range l.steps {
			check(l.id, s.title)
			check(l.id, s.why)
			check(l.id, s.hint)
		}
	}
	keys := DefaultActionMap()
	if err := keys.Rebind(ActAttackMove, rl.KeyG); err != nil {
		t.Fatal(err)
	}
	ps, _ := lessonText("Press [attack_move], then {bot_factory}.", keys, cat)
	if want := []piece{{"Press ", false}, {"G", true}, {", then Bot Factory.", false}}; !slices.Equal(ps, want) {
		t.Errorf("got %v", ps)
	}
	if spotField != tut.SpotField || spotOutpost != tut.SpotOutpost || spotEnemy != tut.SpotEnemy {
		t.Error("the spots have other names in internal/lessons")
	}
}

func TestLessonDefs(t *testing.T) {
	cat := map[protocol.DefID]bool{}
	for _, d := range (&sim.World{}).DefCatalog() {
		cat[d.ID] = true
	}
	for _, d := range []protocol.DefID{metalDef, plantDef, factoryDef, riggerDef, scrapperDef, lobberDef, launcherDef, landerDef} {
		if !cat[d] {
			t.Errorf("no %q in the catalog", d)
		}
	}
}

// The list fits every window, and starts on the lesson to play next.
func TestLessonList(t *testing.T) {
	for _, s := range [][2]int32{{1280, 800}, {1920, 1080}, {2560, 1440}, {1024, 640}} {
		l := lessonList{focus: newFocusRing(len(lessons) + 1)}
		p := l.layout(s[0], s[1])
		if b := l.back.R; p.X < 0 || p.Y < 0 || b.Y+b.H > float32(s[1]) || b.Y < p.Y+p.H {
			t.Errorf("%v: panel %v, back %v", s, p, b)
		}
		for i, r := range l.rows {
			if row, _ := l.update(wInput{MouseX: r.X + 5, MouseY: r.Y + 5, Pressed: true}); row != i {
				t.Errorf("%v: a click on row %d gave %d", s, i, row)
			}
		}
	}
	if n := nextLesson(nil, nil); n != 0 {
		t.Errorf("a new player starts with lesson %d", n+1)
	}
	if n := nextLesson([]string{"camera", "factory"}, nil); n != 1 {
		t.Errorf("after 1 and 3 comes lesson %d", n+1)
	}
	if n := nextLesson([]string{"camera"}, &lessonRun{n: 4}); n != 4 {
		t.Errorf("a lesson that was left is suggested, not %d", n+1)
	}
}

// The settings keep what is done, in order and once, and forget what isn't a lesson.
func TestTutorialSettings(t *testing.T) {
	s := DefaultSettings()
	s.Tutorial.Done = []string{"army", "camera", "army", "chess"}
	s.normalize()
	if want := []string{"camera", "army"}; !slices.Equal(s.Tutorial.Done, want) {
		t.Errorf("done %v, want %v", s.Tutorial.Done, want)
	}
	if s.Tutorial.Offer {
		t.Error("offered to somebody who has played before")
	}
}

// The lessons teach the drag: one makes all the energy plants, and the factory's
// front is turned away from the base.
func TestLessonsDrag(t *testing.T) {
	p := newPupil(t, 1)
	drags := 0
	for p.run.state == runOn && p.g.Tick() < 200*sim.TickRate {
		m := p.tick()
		if m.text != "" && p.g.Tick()%16 == 0 {
			if m.do == gPlace {
				drags++
			}
			p.do(m)
		}
	}
	p.wantDone(t)
	if drags != 1 {
		t.Errorf("%d drags for the energy plants", drags)
	}
	p = newPupil(t, 2)
	p.play(16, 300)
	f := p.view().ownFactory(nil)
	if f == nil {
		t.Fatal("no factory")
	}
	up := f.Pos.Norm()
	out := f.Pos.Sub(p.run.home).ProjectOnPlane(up).Norm()
	if a := out.AngleTo(f.Forward); a > 0.2 {
		t.Errorf("the factory's front is %.2f off the way out", a)
	}
}
