package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// props is the grass and pebbles around what the camera looks at. Finding
// them takes milliseconds and a moving camera asks every few frames, so it
// happens in the background, and the last ones stay until the next are ready.
type props struct {
	shown bool // drawn this frame
	kept  bool // rockB and grassB hold those on body of, around at
	stale bool // something was built or cleared there
	of    protocol.BodyID
	at    mathx.Vec3
	busy  bool
	done  chan propLists
	now   propLists // what rockB and grassB hold
}

// propLists is one search's result, by variant, planet-local.
type propLists struct {
	of            protocol.BodyID
	at            mathx.Vec3
	grass, stones [4][]rl.Matrix
	grassAt       [4][]fogFoot
	stonesAt      [4][]fogFoot
}

// propMove is how far the view moves before they are searched for again.
const propMove = 6.0

// updateProps takes the props that are ready and has new ones looked for when
// the view has moved far enough. With wait it also waits for those.
func (r *lookRenderer) updateProps(a *App, alpha float64, wait bool) {
	p := &r.props
	if p.done == nil {
		p.done = make(chan propLists, 1)
	}
	if p.busy {
		if wait {
			r.takeProps(<-p.done)
		} else {
			select {
			case l := <-p.done:
				r.takeProps(l)
			default:
			}
		}
	}
	b := r.bodies[a.focus]
	if b == nil || groundStyle(b.kind) > 0 || b.kind.Gas() {
		p.shown = false
		return
	}
	c := a.bodyPos(a.focus, alpha)
	at := r.focus.Sub(c)
	if !p.due(a.focus, at) {
		return
	}
	built := builtOn{}
	for i := range a.units {
		v := &a.units[i]
		if v.info.Kind == protocol.DefStructure && v.state.Body == a.focus {
			built = append(built, site{v.ground.Sub(c), v.info.Radius * 1.25})
		}
	}
	density, reach := effects.grass(), lookGrassReach
	if r.q == QualityLow {
		density, reach = 0, 180
	}
	surf, body, done := b.surf, a.focus, p.done // p may be another planet's by then
	go func() { done <- findProps(surf, body, at, reach, density, built) }()
	if wait {
		r.takeProps(<-p.done)
		p.shown = true
	}
}

// due reports whether to look for props around at on body now, and counts that
// search as begun. What is there already shows meanwhile, on its own body.
func (p *props) due(body protocol.BodyID, at mathx.Vec3) bool {
	p.shown = p.kept && p.of == body
	if p.busy || p.shown && !p.stale && at.Dist(p.at) < propMove {
		return false
	}
	p.stale, p.busy = false, true
	return true
}

// site is a building's plot, planet-local.
type site struct {
	p mathx.Vec3
	r float64
}

type builtOn []site

func (b builtOn) free(p mathx.Vec3) bool {
	for _, s := range b {
		if p.Dist(s.p) < s.r {
			return false
		}
	}
	return true
}

// findProps may run on any goroutine.
func findProps(surf *lookgen.Surface, of protocol.BodyID, at mathx.Vec3, reach, density float64, built builtOn) propLists {
	l := propLists{of: of, at: at}
	for _, s := range surf.Scatter(at, reach, density, built.free) {
		fwd := rotateAbout(mathx.Vec3{}, s.Up, s.Turn).applyDir(s.Up.AnyPerp().Norm())
		m := toMatrix(modelFrame(s.Pos, s.Up, fwd, s.Size, 1))
		setClime(&m, s.Clime)
		v, ft := s.Variant%4, footOf(surf, s.Pos)
		if s.Kind == lookgen.SpotRock {
			l.stones[v], l.stonesAt[v] = append(l.stones[v], m), append(l.stonesAt[v], ft)
		} else {
			l.grass[v], l.grassAt[v] = append(l.grass[v], m), append(l.grassAt[v], ft)
		}
	}
	return l
}

// forgetProps drops the props of a planet that is going. A search still
// running answers to the old props, which nobody reads any more.
func (r *lookRenderer) forgetProps() { r.props = props{} }

func (r *lookRenderer) takeProps(l propLists) {
	p := &r.props
	p.busy, p.kept, p.of, p.at, p.now = false, true, l.of, l.at, l
	r.lightProps()
	r.packProps()
}

// lightProps brings the props up to date with the fog and reports whether any changed.
func (r *lookRenderer) lightProps() bool {
	p := &r.props
	b := r.bodies[p.of]
	if !p.kept || b == nil {
		return false
	}
	changed := false
	for i := range p.now.grass {
		changed = resight(p.now.grass[i], p.now.grassAt[i], b.seen) || changed
		changed = resight(p.now.stones[i], p.now.stonesAt[i], b.seen) || changed
	}
	return changed
}

func (r *lookRenderer) packProps() {
	l := &r.props.now
	r.rockB.reset()
	r.grassB.reset()
	for i := range r.rocks {
		r.rockB.add(&r.rocks[i], l.stones[i])
	}
	for i := range r.tufts {
		r.grassB.add(&r.tufts[i], l.grass[i])
	}
}
