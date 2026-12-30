package client

import (
	"math"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The Worldbreaker and the end of the planet it stands on (sim/planetbreak.go): the
// machine, and what the end does to the camera, the minimap and the saved cameras.
// planetchunks.go is how it looks.

// bombSeconds is how long the bomb takes from the surface to the core, and breakTicks how
// many of the sim's ticks are a second (sim.bombTicks, sim.TickRate; a test compares).
const (
	bombSeconds = 5
	breakTicks  = 20
)

// How fast a Worldbreaker's rings turn when it begins to charge and at the end, turns a second.
const (
	ringsSlow = 0.04
	ringsFast = 1.3
)

// charged is how far the Worldbreaker v is, 0..1 (1: its bomb is on its way down).
func (v *unitView) charged() float64 {
	if v.state.Breaks <= 0 || v.info.Breaks <= 0 {
		return 0
	}
	left := float64(v.state.Breaks)/breakTicks - bombSeconds
	return mathx.Clamp(1-left/v.info.Breaks, 0, 1)
}

// stepBreaker turns the rings, faster and faster, and lets the bomb fall.
func (a *unitAnim) stepBreaker(v *unitView, dt float64) {
	if v.state.Breaks <= 0 {
		return
	}
	k := v.charged()
	a.spin = math.Mod(a.spin+2*math.Pi*dt*(ringsSlow+(ringsFast-ringsSlow)*k*k), 12*math.Pi)
	if a.spin == 0 {
		a.spin = 1e-6
	}
	if k >= 1 {
		a.fall += dt
	}
}

// bombDrop is how far a Worldbreaker's bomb is down t seconds after it was let go.
func bombDrop(t float64) float64 { return math.Min(lookgen.BombDrop, 2.2*t*t) }

// bodyGone reports whether body id has broken apart in s.
func bodyGone(s protocol.Snapshot, id protocol.BodyID) bool {
	b, ok := findBody(s, id)
	return ok && b.Gone(s.Tick)
}

// readyAhead is how many seconds before the end the shards are made, so that nothing has to
// wait for them.
const readyAhead = 20

// followBreaks keeps a.broken in step with the snapshot: it gets a planet's pieces ready
// when its end is near, takes the whole planet away when it breaks, and looks after the
// camera. Call it once a frame, after the sim's steps.
func (a *App) followBreaks(frame, alpha float64) {
	for i := range a.curr.Units {
		if u := &a.curr.Units[i]; u.Breaks > 0 && u.Breaks <= readyAhead*breakTicks && u.Body != 0 {
			a.breakingOf(u.Body).site = u.Pos.Norm()
		}
	}
	for i := range a.curr.Bodies {
		b := &a.curr.Bodies[i]
		if b.Ends == 0 {
			continue
		}
		x := a.breakingOf(b.ID)
		x.ends = b.Ends
		if !b.Gone(a.curr.Tick) {
			continue
		}
		x.upload(true)
		if k := slices.IndexFunc(a.planets, func(pm *planetMesh) bool { return pm.body == b.ID }); k >= 0 {
			a.lift = camLift{}
			a.planets[k].unload()
			a.planets = slices.Delete(a.planets, k, k+1)
			if a.lookOn() {
				a.look.dropBody(b.ID)
				if a.focus == b.ID {
					a.look.forgetProps()
				}
			}
			if !x.burst && a.sinceBreak(x, alpha) < 1 {
				a.burst(x)
			}
			x.burst = true
		}
	}
	for _, x := range a.broken {
		x.upload(a.exactTiming())
	}
}

// burst lets off what comes with the break.
func (a *App) burst(b *brokenBody) {
	if a.lookOn() {
		a.look.fx.burstPuffs(b)
	}
}

// breakingOf is a.broken's entry for body id, a new one if there is none.
func (a *App) breakingOf(id protocol.BodyID) *brokenBody {
	for _, b := range a.broken {
		if b.id == id {
			return b
		}
	}
	td, _ := a.terrainOf(id)
	b := &brokenBody{id: id, radius: a.bodyRadius(id), kind: td.Look.Kind, sea: td.SeaLevel, site: mathx.V3(0, 1, 0)}
	a.broken = append(a.broken, b)
	if len(td.Cells) == 0 || a.rough == nil {
		return b
	}
	var surf *lookgen.Surface
	flat := !a.lookOn()
	if !flat {
		if g := a.look.bodies[id]; g != nil {
			surf = g.surf
		}
	}
	made := make(chan shattered, 1)
	b.made = made
	go func() { made <- shatter(td, surf, flat) }()
	return b
}

// mendPlanets puts back what broke in the last match: the next is on the same planets.
func (a *App) mendPlanets() {
	if len(a.broken) == 0 {
		return
	}
	a.unloadPlanets()
	for _, td := range a.terrain {
		a.addPlanet(td)
	}
}
