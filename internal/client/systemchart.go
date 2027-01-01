package client

import (
	"fmt"
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The system creator's map: the whole system from above, to scale, with its planets where a
// match finds them. As in Titans' system designer it is what the creator opens on, and a
// planet is moved by dragging it: around its orbit, closer or farther out, or over to another
// planet, which it then circles. A new one from the gallery (planetgallery.go) is in the hand
// until a click puts it down. The list of systems shows the same map without any of that.
//
// The distances around the sun are true. Those of moons all grow by the same factor, as far as
// there is room between the planets, and so do the planets themselves, or most of them would be
// dots: to scale, the whole family of a planet is a hundredth of its orbit.

const (
	chartPx    = 25.0 // how large a planet of radius 500 is drawn at least, where there is room
	chartWiden = 2.6  // how much farther out moons are drawn at most
	chartEdge  = 34   // pixels around the outermost planet
	chartMost  = 60.0 // closest, against the whole system
	chartLeast = 0.6
	catchPx    = 8 // the mouse is still on a planet this far beside it

	moonRound = 50.0  // orbits come out as multiples of this
	sunRound  = 250.0 // around the sun

	// A planet put down this close to another circles that one: on the map as a part of the
	// other's own orbit, and no farther than this.
	catchShare = 0.33
	catchFar   = 6000.0
	catchHold  = 1.3 // one that circles it already stays this much farther out
)

// chart is the map's state.
type chart struct {
	area  wRect
	x, z  float64 // what is in the middle of the area, world units from the sun
	scale float64 // pixels for a world unit
	wide  float64 // how much farther out moons are drawn
	zoom  float64 // against the whole system; 0 = not looked at yet

	drag    int // the body in the hand that is moved, 0 = none
	moved   bool
	grabbed planetspec.System // sys when it was taken
	offX    float64           // from the mouse to its middle, world units
	offZ    float64
	belt    bool // the belt is in the hand
	pan     bool
	panAt   screenPt
	over    int // the body under the mouse
	clicked int // the one clicked last, and when
	at      float64

	hand  *planetspec.Spec // a planet to put down, or nil
	angle [planetspec.MaxBodies + 1]float64
}

// chartOn reports whether the map takes the place of the planet.
func (d *designer) chartOn() bool { return d.tab == tabOrbit || d.tab == tabBelt }

// place2 is a place on the map: world units from the sun, x to the right and z down.
type place2 struct{ x, z float64 }

func (p place2) to(q place2) float64 { return math.Hypot(q.x-p.x, q.z-p.z) }

// angleOf is where on its orbit a match finds body n of s, degrees.
func (c *chart) angleOf(s *planetspec.System, n int) float64 {
	if a := s.Body(n).Angle; a != 0 {
		return a
	}
	return c.angle[n]
}

// spots are where the bodies of s are, the sun first.
func (c *chart) spots(s *planetspec.System) (out [planetspec.MaxBodies + 1]place2) {
	for n := 1; n <= s.Bodies(); n++ {
		at, b := place2{}, n
		for range planetspec.MaxBodies { // it, what it circles, what that circles
			sin, cos := math.Sincos(c.angleOf(s, b) * math.Pi / 180)
			r := c.orbit(s, b)
			at.x, at.z = at.x+r*cos, at.z+r*sin
			if b = s.Parent(b); b == 0 {
				break
			}
		}
		out[n] = at
	}
	return out
}

// orbit is how far from what it circles body n is drawn, world units.
func (c *chart) orbit(s *planetspec.System, n int) float64 {
	if s.Parent(n) == 0 {
		return s.OrbitOf(n)
	}
	return s.OrbitOf(n) * math.Max(c.wide, 1)
}

// family is how far anything that circles body n is from it, 0 for the sun.
func (c *chart) family(s *planetspec.System, n int) float64 {
	most := 0.0
	for b := 1; b <= s.Bodies(); b++ {
		if s.Parent(b) == n {
			most = math.Max(most, c.orbit(s, b)+math.Max(c.family(s, b), 1.5*s.Body(b).Radius))
		}
	}
	return most
}

// widen works out how much farther out the moons of s can be drawn: the families of two
// planets next to each other don't touch, wherever on their orbits they are.
func (c *chart) widen(s *planetspec.System) float64 {
	flat := chart{wide: 1}
	most := chartWiden
	for n := 1; n <= s.Bodies(); n++ {
		own := flat.family(s, n)
		if s.Parent(n) != 0 || own == 0 {
			continue
		}
		most = math.Min(most, (s.OrbitOf(n)-4*s.Home.Radius)/own)
		for b := 1; b <= s.Bodies(); b++ {
			if b != n && s.Parent(b) == 0 {
				most = math.Min(most, math.Abs(s.OrbitOf(b)-s.OrbitOf(n))/(own+math.Max(flat.family(s, b), s.Body(b).Radius)))
			}
		}
	}
	return math.Max(most, 1)
}

func (c *chart) reach(s *planetspec.System) float64 {
	out := math.Max(c.family(s, 0), 4*s.Home.Radius)
	if s.Belt.Count > 0 {
		out = math.Max(out, s.Belt.Orbit+beltHalf)
	}
	return out
}

// fit is the scale at which all of s is in sight.
func (c *chart) fit(s *planetspec.System) float64 {
	return math.Max(float64(min(c.area.W, c.area.H))/2-chartEdge, 20) / c.reach(s)
}

// frame brings the view to where it should be: on all of s, unless somebody looked closer. It
// takes dt seconds off the way there, all of it with dt < 0.
func (c *chart) frame(s *planetspec.System, dt float64) {
	if c.zoom == 0 {
		c.zoom, dt = 1, -1
	}
	if c.drag > 0 || c.belt || c.pan { // nothing moves under the hand
		return
	}
	k := 1.0
	if dt >= 0 {
		k = 1 - math.Exp(-9*dt)
	}
	if c.zoom <= 1 {
		c.x, c.z = c.x*(1-k), c.z*(1-k)
	}
	if c.scale == 0 {
		k = 1
	}
	c.wide += (c.widen(s) - c.wide) * k
	c.scale += (c.fit(s)*c.zoom - c.scale) * k
}

func (c *chart) toScreen(p place2) rl.Vector2 {
	return rl.NewVector2(c.area.X+c.area.W/2+float32((p.x-c.x)*c.scale), c.area.Y+c.area.H/2+float32((p.z-c.z)*c.scale))
}

func (c *chart) toPlace(x, y float32) place2 {
	return place2{c.x + float64(x-c.area.X-c.area.W/2)/c.scale, c.z + float64(y-c.area.Y-c.area.H/2)/c.scale}
}

// dot is how large body n of s is drawn.
func (c *chart) dot(s *planetspec.System, n int) float32 {
	room := math.Inf(1)
	if s.Parent(n) > 0 {
		room = 0.3 * c.orbit(s, n) * c.scale // the rest is its planet's, and what is between them
	}
	for b := 1; b <= s.Bodies(); b++ {
		if s.Parent(b) == n {
			room = math.Min(room, 0.5*c.orbit(s, b)*c.scale)
		}
	}
	r := s.Body(n).Radius
	return float32(math.Max(math.Max(r*c.scale, 3), math.Min(chartPx*math.Pow(r/500, 0.7), room)))
}

// hit is the body under the mouse, 0 for none.
func (c *chart) hit(s *planetspec.System, x, y float32) int {
	best, most := 0, float32(math.Inf(1))
	for n, p := range c.spots(s) {
		if n == 0 || n > s.Bodies() {
			continue
		}
		off := rl.Vector2Distance(c.toScreen(p), rl.NewVector2(x, y)) - c.dot(s, n)
		if off < catchPx && off < most {
			best, most = n, off
		}
	}
	return best
}

// drop is s with body n at p: around the planet that is close, or else around the sun.
func (c *chart) drop(s planetspec.System, n int, p place2) planetspec.System {
	at, was := c.spots(&s), s.Parent(n)
	to, near := 0, math.Inf(1)
	for b := 1; b <= s.Bodies(); b++ {
		if s.Within(b, n) { // it, or something that circles it
			continue
		}
		hold := math.Min(catchShare*s.OrbitOf(b)/math.Max(c.wide, 1), catchFar)
		if b == was {
			hold = math.Max(hold*catchHold, 1.25*s.OrbitOf(n))
		}
		if far := at[b].to(p) / math.Max(c.wide, 1); far < hold && far < near {
			to, near = b, far
		}
	}
	if !s.SetParent(n, to) {
		return s
	}
	b, round := s.Body(n), moonRound
	if to == 0 {
		round = sunRound
	}
	far := at[to].to(p)
	if to > 0 {
		far /= math.Max(c.wide, 1)
	}
	s.SetOrbit(n, s.OrbitRangeOf(n).Clamp(math.Round(far/round)*round))
	deg := math.Round(math.Atan2(p.z-at[to].z, p.x-at[to].x) * 180 / math.Pi)
	if deg <= 0 {
		deg += 360
	}
	b.Angle = deg
	if t, ok := s.Beside(n, round, 25*round); ok { // the others stay where they are
		s = t
	} else {
		s = s.Settle(n)
	}
	if h := &s.Home; n == 1 && to == 0 && h.Orbit == planetspec.UsualSunOrbit {
		h.Orbit = 0 // as every first planet had it before
	}
	return s
}

// take puts a planet in the hand: the next click on the map puts it into the system.
func (d *designer) take(s planetspec.Spec) {
	s.Name, s.Around, s.Orbit, s.Tilt, s.Angle, s.Back, s.Start = "", 0, 0, 0, 0, false, false
	s = s.FitMoon()
	d.tab, d.map2.hand, d.gallery.on = tabOrbit, &s, false
	d.changed()
}

// putDown is the system with what is in the hand at p, and the number that it has there.
func (d *designer) putDown(p place2) (planetspec.System, int) {
	s, c := d.sys, &d.map2
	if c.hand == nil || !s.Add(*c.hand) {
		return d.sys, 0
	}
	n := s.Bodies()
	s.SetParent(n, 0) // it belongs to no planet yet
	return c.drop(s, n, p), n
}

// addAnywhere puts s on the nearest free orbit.
func (d *designer) addAnywhere(s planetspec.Spec) {
	s.Name, s.Angle, s.Back, s.Start = "", 0, false, false
	m := d.sys.NewMoon(s.Seed)
	s.Around, s.Orbit, s.Tilt = m.Around, m.Orbit, m.Tilt
	if !d.sys.Add(s.FitMoon()) {
		return
	}
	if s.Radius > 330 { // a planet of its own
		d.sys.SetParent(d.sys.Bodies(), 0)
	}
	d.sys = d.sys.Settle(d.sys.Bodies())
	d.look(d.sys.Moons)
	d.changed()
}

// chartHand is what the mouse does on the map in a frame. pan is the right or the middle button.
type chartHand struct {
	x, y                float32
	pressed, down       bool
	panPressed, panDown bool
	wheel               float32
	free                bool // the mouse is on the map and nothing else has it
	now                 float64
	cancel              bool
}

// chartInput runs a frame of the mouse on the map.
func (d *designer) chartInput(h chartHand) {
	c := &d.map2
	if c.scale == 0 {
		return
	}
	p := c.toPlace(h.x, h.y)
	c.over = 0
	if h.free && c.drag == 0 {
		c.over = c.hit(&d.sys, h.x, h.y)
	}
	if h.free && h.wheel != 0 && c.drag == 0 {
		was := c.zoom
		c.zoom = mathx.Clamp(c.zoom*math.Pow(1.18, float64(h.wheel)), chartLeast, chartMost)
		// What is under the mouse stays there.
		k := c.zoom / was
		c.x, c.z = p.x-(p.x-c.x)/k, p.z-(p.z-c.z)/k
		c.scale *= k
	}
	switch {
	case c.pan:
		if !h.down && !h.panDown {
			c.pan = false
			break
		}
		c.x, c.z = c.x-(float64(h.x)-c.panAt.X)/c.scale, c.z-(float64(h.y)-c.panAt.Y)/c.scale
		c.panAt = screenPt{float64(h.x), float64(h.y)}
		if c.zoom <= 1 { // from here on it is looked at closer, or it would slip back
			c.zoom = 1.0001
		}
	case c.belt:
		if !h.down {
			c.belt = false
			break
		}
		if r := math.Round((p.to(place2{})+c.offX)/sunRound) * sunRound; r != d.sys.Belt.Orbit {
			if s := c.grabbed.MoveBelt(planetspec.SunOrbitRange.Clamp(r)); s != d.sys {
				d.sys = s
				d.changed()
			}
		}
	case c.drag > 0:
		if !h.down {
			c.drag = 0
			break
		}
		if to := (place2{p.x + c.offX, p.z + c.offZ}); c.moved || to.to(c.spots(&c.grabbed)[c.drag])*c.scale > 3 {
			c.moved = true
			d.sys = c.drop(c.grabbed, c.drag, to)
			d.changed()
		}
	case c.hand != nil:
		if h.cancel || h.panPressed {
			c.hand = nil
		} else if h.free && h.pressed {
			if s, n := d.putDown(p); n > 0 {
				d.sys, c.hand = s, nil
				d.look(n - 1)
				d.changed()
			}
		}
	case h.free && h.pressed && c.over > 0:
		if c.clicked == c.over && h.now-c.at < 0.35 { // twice: closer
			c.closer(&d.sys, c.over)
			c.clicked, c.at = 0, math.Inf(-1)
			break
		}
		c.clicked, c.at = c.over, h.now
		d.look(c.over - 1)
		at := c.spots(&d.sys)[c.over]
		c.drag, c.moved, c.grabbed, c.offX, c.offZ = c.over, false, d.sys, at.x-p.x, at.z-p.z
	case h.free && h.pressed && c.onBelt(&d.sys, p):
		d.tab = tabBelt
		c.belt, c.grabbed, c.offX = true, d.sys, d.sys.Belt.Orbit-p.to(place2{})
	case h.free && (h.pressed || h.panPressed):
		if h.pressed && c.clicked == 0 && h.now-c.at < 0.35 { // twice beside the planets: all of it again
			c.zoom = 1
			break
		}
		if h.pressed {
			c.clicked, c.at = 0, h.now
		}
		c.pan, c.panAt = true, screenPt{float64(h.x), float64(h.y)}
	}
}

// closer looks at body n and what circles it, or at everything again.
func (c *chart) closer(s *planetspec.System, n int) {
	if c.zoom > 3 {
		c.zoom = 1
		return
	}
	out := math.Max(1.2*c.family(s, n), 4*s.Body(n).Radius)
	at := c.spots(s)[n]
	c.x, c.z = at.x, at.z
	c.zoom = mathx.Clamp(c.reach(s)/out, 1.5, chartMost)
}

// ---------------------------------------------------------------- drawing

// drawChart draws s on c's area. sel is the body that is picked, 0 = none.
func (a *App) drawChart(c *chart, s *planetspec.System, sel int) {
	a.findAngles(c, s)
	at := c.spots(s)
	rl.BeginScissorMode(scissorPx(c.area.X), scissorPx(c.area.Y), scissorPx(c.area.W), scissorPx(c.area.H))
	defer rl.EndScissorMode()
	for n := 1; n <= s.Bodies(); n++ {
		col := rl.Fade(lightCol, 0.30)
		if n == sel {
			col = rl.Fade(lightCol, 0.95)
		} else if n == c.over {
			col = rl.Fade(lightCol, 0.6)
		}
		c.drawRing(at[s.Parent(n)], at[n], col, s.Body(n).Back)
	}
	c.drawBelt(s, c.belt || sel == 0)
	for n := 1; n <= s.Bodies(); n++ {
		c.drawMeeting(s, at[:], n)
	}
	sun := c.toScreen(place2{})
	r := float32(math.Max(2.5*s.Home.Radius*c.scale, 8))
	rl.BeginBlendMode(rl.BlendAdditive)
	glowDot(sun, r*4.5, rl.NewColor(255, 140, 50, 70))
	glowDot(sun, r*2.4, rl.NewColor(255, 180, 90, 190))
	rl.EndBlendMode()
	fillCircle(sun, r, sunCore)
	spin := a.ballSpin()
	for n := 1; n <= s.Bodies(); n++ {
		a.drawChartBody(c, s, n, at[n], spin+float64(n))
	}
	for n := 1; n <= s.Bodies(); n++ {
		p, r := c.toScreen(at[n]), c.dot(s, n)
		if s.CanStart(n) {
			softRing(p, r+4, 2, startMark)
		}
		if n == sel {
			softRing(p, r+8, 2, rl.White)
		}
		c.drawName(s, at[:], n, n == sel)
	}
}

// findAngles finds out where the bodies of s are that it says nothing about.
func (a *App) findAngles(c *chart, s *planetspec.System) {
	for n := 1; n <= s.Bodies(); n++ {
		c.angle[n] = a.seedAngle(s.Body(n), n == 1)
	}
}

// meetClock is ticks as minutes and seconds.
func meetClock(ticks int) string { return fmt.Sprintf("%d:%02d", ticks/20/60, ticks/20%60) }

// drawMeeting marks where and when body n and the one on its path hit each other.
func (c *chart) drawMeeting(s *planetspec.System, at []place2, n int) {
	m := s.Against(n)
	ticks, ok := s.Meets(n)
	if !ok || s.Body(n).Back { // once for the two
		return
	}
	mid, on := at[s.Parent(n)], at[n]
	r := mid.to(on)
	from := math.Atan2(on.z-mid.z, on.x-mid.x)
	apart := math.Mod(math.Atan2(at[m].z-mid.z, at[m].x-mid.x)-from+4*math.Pi, 2*math.Pi)
	sin, cos := math.Sincos(from + apart/2)
	p := c.toScreen(place2{mid.x + r*cos, mid.z + r*sin})
	glowDot(p, 26, rl.Fade(designBad, 0.45))
	for i := range 8 { // a burst
		sin, cos := math.Sincos(float64(i) * math.Pi / 4)
		far := float32(12)
		if i%2 == 1 {
			far = 7
		}
		softLine([]rl.Vector2{{X: p.X + 4*float32(cos), Y: p.Y + 4*float32(sin)}, {X: p.X + far*float32(cos), Y: p.Y + far*float32(sin)}}, 2, designBad, nil)
	}
	text := meetClock(ticks)
	w := float32(measureText(text, 17)) // outside of the path
	x := p.X + float32(cos)*(18+w/2)
	if x-w/2 < c.area.X+2 || x+w/2 > c.area.X+c.area.W-2 { // no room there
		x = p.X - float32(cos)*(18+w/2)
	}
	shadowText(faceBody, text, int32(x-w/2), int32(p.Y+float32(sin)*26)-8, 17, designBad)
}

// drawRing draws the orbit around mid that goes through on, brighter behind the planet, which
// goes the other way with back.
func (c *chart) drawRing(mid, on place2, col rl.Color, back bool) {
	m, p := c.toScreen(mid), c.toScreen(on)
	r := float64(rl.Vector2Distance(m, p))
	from := math.Atan2(float64(p.Y-m.Y), float64(p.X-m.X))
	n := min(max(int(r/3), 48), 1440)
	pts := make([]rl.Vector2, 0, 64)
	first := 0
	a := c.area
	flush := func() {
		if len(pts) > 1 {
			start := first
			softLine(pts, 1.5, col, func(i int) float32 {
				t := float32(start+i) / float32(n)
				if back {
					t = 1 - t
				}
				return 0.4 + 0.6*t
			})
		}
		pts = pts[:0]
	}
	for i := 0; i <= n; i++ {
		s, k := math.Sincos(from + 2*math.Pi*float64(i)/float64(n))
		q := rl.NewVector2(m.X+float32(r*k), m.Y+float32(r*s))
		if q.X < a.X-40 || q.X > a.X+a.W+40 || q.Y < a.Y-40 || q.Y > a.Y+a.H+40 {
			flush()
			continue
		}
		if len(pts) == 0 {
			first = i
		}
		pts = append(pts, q)
	}
	flush()
}

func (a *App) drawChartBody(c *chart, s *planetspec.System, n int, at place2, spin float64) {
	b, p, r := s.Body(n), c.toScreen(at), c.dot(s, n)
	if !c.area.grown(r+20).contains(p.X, p.Y) {
		return
	}
	sun := mathx.V3(-at.x, at.z, 0).Norm().Add(mathx.V3(0, 0, 0.55)) // from the sun, and a little from in front
	if !a.drawBall(a.picture(picOf(b, n == 1)), p, r, sun, spin) {
		fillCircle(p, r, kindDot(b))
	}
}

func (r wRect) grown(by float32) wRect { return wRect{r.X - by, r.Y - by, r.W + 2*by, r.H + 2*by} }

// drawName writes the number of body n, and its name if it has one, beside it: on the side
// away from what it circles, so that the names of moons don't lie on their planet.
func (c *chart) drawName(s *planetspec.System, at []place2, n int, on bool) {
	b, p := s.Body(n), c.toScreen(at[n])
	up := s.Parent(n)
	text := strconv.Itoa(n)
	if b.Called != "" {
		text += "  " + b.Called
	}
	const size = 17
	w, r := float32(measureText(text, size)), c.dot(s, n)+9
	if s.CanStart(n) || on {
		r += 4
	}
	x, y := p.X+r, p.Y-size/2
	switch far := c.toScreen(at[up]); {
	case up == 0: // below it, clear of its moons as far as they let it
		x, y = p.X-w/2, p.Y+r+1
	case far.X > p.X:
		x = p.X - r - w
	}
	col := rl.Fade(lightText, 0.75)
	if on {
		col = rl.White
	}
	shadowText(faceBody, text, int32(x), int32(y), size, col)
}

// drawSystemMap is the creator's map: the system with what is in the hand, and what is being
// done to it.
func (a *App) drawSystemMap(l designLayout, in wInput) {
	d := &a.menu.design
	c := &d.map2
	c.area = wRect{designPanelRight + 16, 12, float32(winW()) - designPanelRight - 28, float32(winH()) - 24}
	c.frame(&d.sys, a.chartTime())
	m := cursor()
	s, held := d.sys, 0
	if c.hand != nil && c.area.contains(m.X, m.Y) {
		if t, n := d.putDown(c.toPlace(m.X, m.Y)); n > 0 {
			s, held = t, n
		}
	}
	sel := d.body + 1
	if held > 0 {
		sel = held
	}
	if d.tab == tabBelt && c.hand == nil && c.drag == 0 {
		sel = 0
	}
	a.drawChart(c, &s, sel)
	n := c.drag
	if held > 0 {
		n = held
	}
	switch {
	case c.belt:
		text := fmt.Sprintf("%.0f from the sun", d.sys.Belt.Orbit)
		shadowText(faceBody, text, int32(min(m.X+18, c.area.X+c.area.W-float32(measureText(text, 18))-8)), int32(m.Y)+20, 18, rl.White)
	case n > 0 && (held > 0 || c.moved): // what it will circle, and how far out
		to := "the sun"
		if p := s.Parent(n); p > 0 {
			to = d.bodyTitleIn(&s, p)
			at := c.toScreen(c.spots(&s)[p])
			softRing(at, c.dot(&s, p)+12, 2, designGood)
		}
		text := fmt.Sprintf("%.0f from %s", s.OrbitOf(n), to)
		w := float32(measureText(text, 18))
		x := min(m.X+18, c.area.X+c.area.W-w-8)
		shadowText(faceBody, text, int32(x), int32(m.Y)+20, 18, rl.White)
	case c.hand != nil:
		textMid(faceBody, "Click where it goes", int32(c.area.X+c.area.W/2), int32(c.area.Y)+8, 20, lightText)
	}
}

// chartTime is how long the map has to move in this frame.
func (a *App) chartTime() float64 {
	if a.cfg.ScreenshotPath != "" {
		return -1
	}
	return float64(rl.GetFrameTime())
}

// chartMouse reads the mouse for the map.
func (a *App) chartMouse(l designLayout, in wInput) chartHand {
	d, m := &a.menu.design, cursor()
	c := &d.map2
	h := chartHand{x: m.X, y: m.Y, pressed: in.Pressed, down: in.Down, wheel: in.Wheel, now: rl.GetTime()}
	h.free = c.area.contains(m.X, m.Y) && !l.panel.contains(m.X, m.Y) && d.openList() == nil && d.ask == nil && !d.gallery.on
	for _, b := range []rl.MouseButton{rl.MouseButtonRight, rl.MouseButtonMiddle} {
		h.panPressed = h.panPressed || rl.IsMouseButtonPressed(b)
		h.panDown = h.panDown || rl.IsMouseButtonDown(b)
	}
	return h
}

// drawChartBack is what the map lies on: the sky if the planet that was there isn't drawn, or
// one of its own while the main menu's battle is still behind it.
func (a *App) drawChartBack(sw, sh int32) {
	if a.menu.design.backdrop {
		return
	}
	fillBox(0, 0, sw+1, sh+1, rl.NewColor(4, 6, 12, 255))
}

// planetHidden reports whether the planet behind the menu isn't to be drawn, because the map
// is there instead.
func (a *App) planetHidden() bool {
	d := &a.menu.design
	return d.backdrop && a.menu.top() == mmDesign && d.chartOn()
}
