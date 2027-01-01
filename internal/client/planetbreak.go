package client

import (
	"fmt"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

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
		if b.Hit != 0 && b.HitAt < a.curr.Tick+readyAhead*breakTicks && !b.Gone(a.curr.Tick) {
			if o, ok := findBody(a.curr, b.Hit); ok && !o.Gone(a.curr.Tick) { // both, where they touch
				away := o.Pos.Sub(b.Pos).Norm()
				x, y := a.breakingOf(b.ID), a.breakingOf(o.ID)
				x.site, x.met, y.site, y.met = b.Face.Back().Turn(away), true, o.Face.Back().Turn(away.Neg()), true
			}
		}
		if b.Ends == 0 {
			continue
		}
		x := a.breakingOf(b.ID)
		if x.ends == 0 && a.curr.Tick-(b.Ends-bombSeconds*breakTicks) < breakTicks {
			a.play(sfxQuake, a.nearBreak(b.ID))
		}
		x.ends = b.Ends
		if !b.Gone(a.curr.Tick) || a.sinceBreak(x, alpha) < 0 { // what is drawn is a little behind the match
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
		if x.ends != 0 {
			a.watchBreak(x, a.sinceBreak(x, alpha), frame)
		}
	}
	a.jolt = a.shake(alpha).Add(a.podJolt(alpha))
}

// nearBreak is how loud the end of body id is: everybody hears it, those who are there most.
func (a *App) nearBreak(id protocol.BodyID) float64 {
	if a.focus == id {
		return 1
	}
	return 0.4
}

// burst lets off what comes with the break.
func (a *App) burst(b *brokenBody) {
	a.play(sfxWorldEnd, a.nearBreak(b.id))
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
	a.addPlanets(a.terrain)
}

// ---------------------------------------------------------------- the camera

// Seconds around the break: the camera pulls back from pullFrom on, for pullTime, to show the
// whole planet, and goes on to another one after sendOn.
const (
	pullFrom = -1.5
	pullTime = 4.0
	pullTo   = 3.5 // body radii
	sendOn   = 9.0
)

// watchBreak looks after a camera that is on b, t seconds after it broke.
func (a *App) watchBreak(b *brokenBody, t, frame float64) {
	if a.focus != b.id || a.lookCam != nil {
		return
	}
	if want := pullTo * b.radius; !a.sys.on && t > pullFrom && t < pullFrom+pullTime && a.cam.Dist < want {
		a.cam.Dist += (want - a.cam.Dist) * (1 - math.Exp(-1.8*frame))
	}
	if t < sendOn || a.curr.GameOver || a.curr.Left() == 0 {
		return
	}
	body, pos, ok := a.nextHome()
	switch {
	case a.sys.on:
		a.setFocus(body)
	case ok:
		a.jumpTo(body, pos)
	default:
		a.setFocus(body)
	}
}

// nextHome is the planet to look at when the one in view is gone: the commander's, else the
// one with most of the player's own, else any. ok says that pos is a place to look at there.
func (a *App) nextHome() (body protocol.BodyID, pos mathx.Vec3, ok bool) {
	if u, there := findCommander(a.curr, localPlayer); there && u.Body != 0 && !bodyGone(a.curr, u.Body) {
		return u.Body, u.Pos, true
	}
	best := 0
	for i := range a.curr.Bodies {
		b := &a.curr.Bodies[i]
		if b.Gone(a.curr.Tick) {
			continue
		}
		n, at := 1, mathx.Vec3{}
		for j := range a.curr.Units {
			if u := &a.curr.Units[j]; u.Owner == localPlayer && u.Body == b.ID {
				n, at = n+1, u.Pos
			}
		}
		if n > best {
			best, body, pos, ok = n, b.ID, at, n > 1
		}
	}
	return body, pos, ok
}

// shake is how the ground in view moves under the camera while its planet breaks, in world
// units: hardly at first, most at the end, and then it dies away.
func (a *App) shake(alpha float64) mathx.Vec3 {
	for _, b := range a.broken {
		if b.id != a.focus || b.ends == 0 || a.sys.on {
			continue
		}
		t := a.sinceBreak(b, alpha)
		k := 0.0
		if t > -bombSeconds && t < 0 {
			k = math.Pow(1+t/bombSeconds, 2)
		} else if t >= 0 {
			k = 2 * math.Exp(-1.6*t)
		}
		if k < 0.01 {
			continue
		}
		k *= 0.0035 * math.Max(a.cam.Dist-0.9*b.radius, 20)
		at := func(hz, off float64) float64 {
			return k * (math.Sin(2*math.Pi*hz*t+off) + 0.6*math.Sin(2*math.Pi*1.7*hz*t+2.1*off))
		}
		return mathx.V3(at(5.1, 0.3), at(6.3, 1.9), at(4.4, 4.1))
	}
	return mathx.Vec3{}
}

// ---------------------------------------------------------------- the news

// clock is ticks as minutes and seconds, rounded up.
func breakClock(ticks int) string { return clockText(uint64((ticks+breakTicks-1)/breakTicks) * 20) }

// breakerOwner is how a line begins that is about a Worldbreaker of owner's.
func breakerOwner(owner, me protocol.PlayerID) string {
	switch {
	case owner == me:
		return "Your Worldbreaker"
	case hostile(owner, me):
		return "Enemy Worldbreaker"
	}
	return "Allied Worldbreaker"
}

// breakers raises what everybody hears of the Worldbreakers: they are seen from everywhere,
// but only by those who look.
func (t *alertTracker) breakers(prev, curr *protocol.Snapshot, me protocol.PlayerID, catalog map[protocol.DefID]protocol.DefInfo, raise func(alertKind, string, protocol.UnitState)) {
	for i := range curr.Units {
		u := &curr.Units[i]
		if catalog[u.Def].Breaks <= 0 {
			continue
		}
		if t.seenDefs != nil {
			t.seenDefs[u.Def] = true // more than "sighted"
		}
		k, ok := findUnit(prev.Units, u.ID)
		who, on := breakerOwner(u.Owner, me), bodyLabel(u.Body, *curr)
		was := protocol.UnitState{}
		if ok {
			was = prev.Units[k]
		}
		fell := func(seconds int) bool { return was.Breaks > seconds*breakTicks && u.Breaks <= seconds*breakTicks }
		switch {
		case !ok && u.Built < 1 && u.Owner != me:
			raise(alertBreaker, who+", being built on "+on, *u)
		case was.Built < 0.5 && u.Built >= 0.5 && u.Built < 1 && u.Owner != me:
			raise(alertBreaker, who+", half built on "+on, *u)
		case was.Built < 1 && u.Built >= 1:
			raise(alertBreaker, fmt.Sprintf("%s, breaks %s apart in %s", who, on, breakClock(u.Breaks)), *u)
		case fell(60):
			raise(alertBreaker, fmt.Sprintf("%s, one minute until %s breaks apart", who, on), *u)
		}
	}
	for i := range prev.Units {
		u := &prev.Units[i]
		if catalog[u.Def].Breaks <= 0 || bodyGone(*curr, u.Body) {
			continue
		}
		if _, ok := findUnit(curr.Units, u.ID); !ok {
			on := bodyLabel(u.Body, *curr)
			if b, _ := findBody(*curr, u.Body); b.Ends == 0 {
				raise(alertBreaker, breakerOwner(u.Owner, me)+", destroyed: "+on+" is safe", protocol.UnitState{Body: u.Body, Pos: u.Pos})
			}
		}
	}
	for i := range curr.Bodies {
		b := &curr.Bodies[i]
		was, ok := findBody(*prev, b.ID)
		if !ok || b.Ends == 0 {
			continue
		}
		on := bodyLabel(b.ID, *curr)
		on = strings.ToUpper(on[:1]) + on[1:]
		if was.Ends == 0 {
			raise(alertBreaker, on+" breaks apart now", protocol.UnitState{Body: b.ID, Pos: breakSite(prev, b.ID)})
		}
		if b.Gone(curr.Tick) && !was.Gone(prev.Tick) {
			raise(alertBreaker, on+" is gone", protocol.UnitState{})
			t.past = slices.DeleteFunc(t.past, func(a alert) bool { return a.Body == b.ID })
			for j := range t.active {
				if t.active[j].Body == b.ID {
					t.active[j].Body, t.active[j].Unit = 0, 0
				}
			}
			t.look, t.looked = 0, 0
		}
	}
}

// breakSite is where the Worldbreaker on body id stands in s.
func breakSite(s *protocol.Snapshot, id protocol.BodyID) mathx.Vec3 {
	for i := range s.Units {
		if u := &s.Units[i]; u.Breaks > 0 && u.Body == id {
			return u.Pos
		}
	}
	return mathx.V3(0, 1, 0)
}

// breakLine is what the line at the top says of the Worldbreaker u, and how far along it is,
// 0..1; urgent once nothing but its destruction stops it.
func breakLine(s *protocol.Snapshot, u *protocol.UnitState, d protocol.DefInfo, me protocol.PlayerID) (text string, done float64, urgent bool) {
	on := bodyLabel(u.Body, *s)
	if u.Built < 1 {
		return fmt.Sprintf("%s on %s: %.0f%% built", breakerOwner(u.Owner, me), on, math.Floor(100*u.Built)), u.Built, false
	}
	on = strings.ToUpper(on[:1]) + on[1:]
	total := d.Breaks + bombSeconds
	return fmt.Sprintf("%s breaks apart in %s", on, breakClock(u.Breaks)), mathx.Clamp(1-float64(u.Breaks)/breakTicks/total, 0, 1), true
}

// topLine is one of the lines at the top of the screen: what will happen to a planet, and when.
type topLine struct {
	text    string
	done    float64 // how far along it is, 0..1
	left    int     // ticks, of what has a time
	urgent  bool
	hostile bool // bad news
	alert   alert
}

// topLines are all of them, in the order that they are shown in, and the most there are.
func (a *App) topLines() []topLine {
	var out []topLine
	for i := range a.curr.Units {
		u := &a.curr.Units[i]
		d := a.catalog[u.Def]
		if d.Breaks <= 0 || u.Body == 0 {
			continue
		}
		l := topLine{left: u.Breaks, hostile: true, alert: alert{Kind: alertBreaker, Body: u.Body, Pos: u.Pos, Unit: u.ID}}
		l.text, l.done, l.urgent = breakLine(&a.curr, u, d, localPlayer)
		out = append(out, l)
	}
	out = append(out, ramLines(&a.curr, localPlayer, a.catalog)...) // ram.go
	slices.SortStableFunc(out, func(p, q topLine) int {
		if p.urgent != q.urgent {
			if p.urgent {
				return -1
			}
			return 1
		}
		if p.urgent {
			return p.left - q.left
		}
		return 0
	})
	return out[:min(len(out), 3)]
}

// drawBreakLines draws a line of text for each Worldbreaker, each Planet Engine that is being built and each
// body that is going to hit another, at the top of the screen for as long as there is: a click goes
// there. It must come after drawAlerts, whose boxes it adds to.
func (a *App) drawBreakLines() {
	if a.curr.Landing.On || a.curr.GameOver && a.overShown() {
		return
	}
	y := px(170)
	for n, l := range a.topLines() {
		size := visorSize(26)
		w := math.Ceil((float64(faceWidth(faceBold, l.text, size))+px(64))/16) * 16 // in steps: the clock runs
		r := boxAt(math.Round((float64(rl.GetScreenWidth())-w)/2), y, w, px(46))
		col := visorWarn
		if !l.hostile {
			col = visorIce
		}
		if r.contains(mousePt()) {
			touch(boxAt(300, float64(200*(n+1)), 0, 0))
		}
		if l.urgent {
			if l.hostile {
				col = mixColor(alertColor[alertBreaker], rl.White, 0.25)
			}
			if l.left < 30*breakTicks {
				col = mixColor(col, rl.White, 0.35+0.35*math.Sin(float64(a.curr.Tick)*0.6))
			}
		}
		visorNote(r, rl.White)
		if l.done > 0 {
			bar := boxAt(r.Min.X+px(16), r.Max.Y-px(9), (w-px(32))*mathx.Clamp(l.done, 0, 1), px(3))
			fillRect(rl.NewRectangle(float32(r.Min.X+px(16)), float32(bar.Min.Y), float32(w-px(32)), float32(px(3))), rl.NewColor(255, 255, 255, 28))
			fillRect(rl.NewRectangle(float32(bar.Min.X), float32(bar.Min.Y), float32(bar.Max.X-bar.Min.X), float32(px(3))), col)
		}
		textMid(faceBold, l.text, int32((r.Min.X+r.Max.X)/2), int32((r.Min.Y+r.Max.Y)/2)-size*52/100, size, col)
		a.alertBoxes = append(a.alertBoxes, alertBox{r, l.alert})
		y += px(52)
	}
}

// brokeWith is the planet whose end decided a match that was over at tick, both if two ran into
// each other, "" if it was something else.
func brokeWith(s *protocol.Snapshot, tick uint64) string {
	on := ""
	for i := range s.Bodies {
		if b := &s.Bodies[i]; b.Ends != 0 && tick >= b.Ends && tick <= b.Ends+2 {
			if on != "" {
				return on + " and " + bodyLabel(b.ID, *s)
			}
			on = bodyLabel(b.ID, *s)
			on = strings.ToUpper(on[:1]) + on[1:]
		}
	}
	return on
}

// breakHint is what a player is told who is about to place a Worldbreaker on body.
func breakHint(s *protocol.Snapshot, body protocol.BodyID, me protocol.PlayerID) string {
	text := "Destroys " + bodyLabel(body, *s)
	if u, ok := findCommander(*s, me); ok && u.Body == body {
		return text + ", with your commander on it"
	}
	return text
}

// rubble marks on the map what is left of a planet, and with a ring one that a Worldbreaker or a
// Planet Engine stands on.
func (d *mapDraw) rubble() {
	for _, b := range d.mini.bodies {
		r := float32(d.size(b))
		if b.id == 0 || r < 3 {
			continue
		}
		c := d.at(b.at)
		if b.gone {
			for i := range int32(11) {
				s, k := math.Sincos(float64(i)*2.4 + 0.6)
				far := float64(r) * (0.25 + 0.75*hash1(i, 21))
				p := rl.NewVector2(c.X+float32(k*far), c.Y+float32(s*far*0.8))
				fillPoly(p, 5, r*float32(0.08+0.13*hash1(i, 22)), float32(i*37), rl.NewColor(112, 98, 88, 255))
			}
			continue
		}
		for i := range d.curr.Units {
			u := &d.curr.Units[i]
			if u.Body != b.id || d.catalog[u.Def].Breaks <= 0 && !d.catalog[u.Def].Engine {
				continue
			}
			beat, col := 0.5+0.5*math.Sin(rl.GetTime()*3), visorWarn
			if u.Built >= 1 {
				beat, col = 0.5+0.5*math.Sin(rl.GetTime()*7), alertColor[alertBreaker]
			}
			out := r + float32(2.5+2.5*beat)*d.s
			fillRing(c, out, out+2.2*d.s, 0, 360, 48, rl.Fade(col, float32(0.55+0.45*beat)))
			break
		}
	}
}
