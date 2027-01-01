package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Pings in a match with other people, as in Titans: G, or the button over the map, and
// a click on the ground or on the map shows allies that place. Slash does it at once,
// where the mouse is. Everybody on the team, and whoever is out of the match, hears it and
// gets a tile at the top of the screen to click (pingtiles.go), a pin over the place in the color of whoever shows it, an arrow at the
// edge of the screen while that is out of view, and a ring on the map.

const (
	pointFor  = alertLife // ticks a shown place stays
	pointGap  = 14        // ticks between two of its rings
	pointMost = 8         // at once; the oldest goes
)

// pointed is a place somebody shows.
type pointed struct {
	body        protocol.BodyID
	pos         mathx.Vec3
	who         protocol.PlayerID // whose color it has
	name        string
	next, until uint64 // tick of the next ring, and of the end
}

func (p *pointed) color() rl.Color { return teamColors[int(p.who)%len(teamColors)] }

// pingState is what the own next ping needs.
type pingState struct {
	armed  bool       // the next click is one
	button screenRect // over the map, when there is somebody to show places to
	tiles  []pingTile // at the top of the screen
}

// canPing reports whether there is somebody to show a place to.
func (a *App) canPing() bool {
	_, online := a.onlineSim()
	return online && a.net.broke == "" && !watching && !a.curr.GameOver && !a.menuOn() && peopleOnTeam(&a.curr, localPlayer)
}

// peopleOnTeam reports whether me has an ally who isn't a computer, or somebody to share the army with. One who is out of the
// match still sees pings.
func peopleOnTeam(s *protocol.Snapshot, me protocol.PlayerID) bool {
	if me == localPlayer && partners() > 0 {
		return true
	}
	for i := range s.Players {
		if id := s.Players[i].ID; id != me && allied(id, me) && playerKinds[id] == "" {
			return true
		}
	}
	return false
}

// pingKey takes key k if it arms or gives a ping. A letter that builds something now
// does that.
func (a *App) pingKey(k int32) bool {
	arm := a.keys.Bound(ActPing, k) && !a.letterBuilds(k)
	if _, online := a.onlineSim(); !online || !arm && !a.keys.Bound(ActPoint, k) || a.pause.open() || a.input.del.open() || a.curr.GameOver {
		return false
	}
	switch {
	case !a.canPing():
		a.net.tell(newsLine{text: "Nobody on your team to ping.", left: newsTime})
	case arm && !a.ping.armed:
		a.ping.armed = true
		a.play(sfxClick, 1)
	default: // Slash, or G once more
		a.ping.armed = false
		a.point()
	}
	return true
}

// letterBuilds reports whether k picks something in the build menu or the factory panel
// that is open.
func (a *App) letterBuilds(k int32) bool {
	in := &a.input
	if a.sys.on || a.curr.Landing.On || spectating(a.curr, localPlayer) || in.mode() != modeNone && !in.menuOpen {
		return false
	}
	stack := contextStack(in.placing != "", in.menuOpen, len(in.roles.factories) > 0, false)
	return resolveKey(stack, k, a.keys, tabMenu(in.roles.tabs, in.tab), in.roles.factoryMenu).kind != actNone
}

// point shows allies the place under the mouse.
func (a *App) point() {
	if a.hover.ok {
		a.net.net.Say(netplay.Say{Allies: true, Body: a.hover.planet.body, Pos: a.hover.local})
	} else if a.sys.on {
		a.net.tell(newsLine{text: "Ping on the map.", left: newsTime})
	}
}

// pingInput takes the clicks that are for a ping, and reports whether there was one.
func (a *App) pingInput() bool {
	p := &a.ping
	p.button = screenRect{}
	if !a.canPing() {
		p.armed = false
		return false
	}
	if m := &a.mini; m.shown {
		b := m.buttons[0]
		p.button = boxAt(b.Min.X-(b.Max.X-b.Min.X)-px(4), b.Min.Y, b.Max.X-b.Min.X, b.Max.Y-b.Min.Y)
	}
	left, mouse := rl.IsMouseButtonPressed(rl.MouseButtonLeft), mousePt()
	switch {
	case left && p.button.contains(mouse):
		p.armed = !p.armed
		a.play(sfxClick, 1)
		return true
	case !p.armed:
		return false
	case a.input.rightClick || a.input.placing != "" || a.input.mode() != modeNone: // taken back, or an order has been picked since
		was := a.input.rightClick
		p.armed, a.input.rightClick = false, false
		return was
	case left && (a.mini.over || !a.input.onButton(mouse)):
		if al, ok := a.alertUnder(mouse); ok && al.Kind == alertPoint { // a click on a tile is for that
			return false
		}
		if a.point(); a.hover.ok && !shiftDown() {
			p.armed = false
		}
		return true
	}
	return false
}

// showPoint puts up a place that s's player shows, mine if that is the reader.
func (a *App) showPoint(s netplay.Say, mine bool) {
	if _, ok := findBody(a.curr, s.Body); !ok {
		return
	}
	if len(a.points) >= pointMost {
		a.points = a.points[1:]
	}
	name := s.Name
	if mine {
		name = "You"
	}
	a.points = append(a.points, pointed{body: s.Body, pos: s.Pos, who: s.Player, name: name, next: a.curr.Tick, until: a.curr.Tick + pointFor})
	if !mine {
		a.alerts.place(alert{Kind: alertPoint, Text: "Ping: " + s.Name, At: a.curr.Tick, Body: s.Body, Pos: s.Pos})
	}
	a.ping.tiles = addTile(a.ping.tiles, pingTile{who: s.Player, name: name, body: s.Body, pos: s.Pos, at: a.curr.Tick, born: rl.GetTime()}, tileRoom(float64(rl.GetScreenWidth())))
	a.play(alertSound[alertPoint], 0.85)
}

// pointFrame lets the places' rings begin, and takes the old ones away.
func (a *App) pointFrame() {
	kept := a.points[:0]
	for _, p := range a.points {
		if a.curr.Tick >= p.next {
			a.pulses = append(a.pulses, clickPulse{body: p.body, pos: p.pos, col: p.color(), left: pulseLife})
			p.next = a.curr.Tick + pointGap
		}
		if a.curr.Tick < p.until {
			kept = append(kept, p)
		}
	}
	a.points = kept
}

// fadeOf is how much of p's pin is left to see.
func (p *pointed) fadeOf(tick uint64) float32 {
	if tick >= p.until {
		return 0
	}
	return min(1, float32(p.until-tick)/alertFade)
}

// drawPoints draws a pin over each place that is in view. They come before the panels:
// a pin stands on the ground, so the panels lie over it, and its tile (pingtiles.go) and
// the map still show the place. With away it draws the rest, after the panels: an arrow at
// the edge of the screen toward each place out of view, and what the cursor does.
func (a *App) drawPoints(alpha float64, away bool) {
	if away && a.ping.armed {
		a.cursorText("Ping", mousePt(), visorGood)
	}
	if len(a.points) == 0 || a.sys.on {
		return
	}
	cam3, cam := a.camera3D(), a.camView()
	project := func(p mathx.Vec3) screenPt {
		s := rl.GetWorldToScreen(vec(p), cam3)
		return screenPt{float64(s.X), float64(s.Y)}
	}
	w, h := float64(rl.GetScreenWidth()), hudBottom()
	taken := a.covered(w, float64(rl.GetScreenHeight()))
	size := lineSize(17)
	for i := range a.points {
		p := &a.points[i]
		center := a.bodyPos(p.body, alpha)
		world := center.Add(p.pos)
		col, ink := rl.Fade(p.color(), p.fadeOf(a.curr.Tick)), rl.Fade(rl.White, p.fadeOf(a.curr.Tick))
		who := p.name
		pt, ang, off := edgeMarker(cam, project, world, w, h, bodyMarkerMargin)
		behind := p.body != a.focus || beyond(cam.Pos, center, world)
		if inView := !off && !behind; inView == away {
			continue
		} else if inView {
			drawPin(rl.NewVector2(float32(pt.X), float32(pt.Y)), float32(px(15)), col, ink)
			shadowText(faceBold, who, int32(pt.X)-faceWidth(faceBold, who, size)/2, int32(pt.Y-px(58))-size, size, ink)
			continue
		}
		if !off { // on the far side: the way there is over the planet's edge
			mid := project(center)
			d := math.Hypot(pt.X-mid.X, pt.Y-mid.Y)
			if ang = math.Atan2(pt.Y-mid.Y, pt.X-mid.X); d < 1 {
				ang = math.Pi / 2
			}
			edge := horizonPx(cam.Pos, center, a.bodyRadius(p.body), project)
			if p.body == a.focus {
				pt = screenPt{mid.X + math.Cos(ang)*edge, mid.Y + math.Sin(ang)*edge}
			}
			pt.X, pt.Y = mathx.Clamp(pt.X, bodyMarkerMargin, w-bodyMarkerMargin), mathx.Clamp(pt.Y, bodyMarkerMargin, h-bodyMarkerMargin)
		}
		if p.body != a.focus {
			who += ", " + bodyLabel(p.body, a.curr)
		}
		pt, label := placeMarker(pt, ang, float64(measureText(who, size)), float64(size), w, h, taken)
		taken = append(taken, label, squareAt(pt, 14))
		s, c := math.Sincos(ang)
		at := func(along, across float64) rl.Vector2 {
			return rl.NewVector2(float32(pt.X+c*along-s*across), float32(pt.Y+s*along+c*across))
		}
		for _, k := range []struct {
			by  float64
			col rl.Color
		}{{3, rl.Fade(rl.Black, 0.6*p.fadeOf(a.curr.Tick))}, {0, col}} {
			tip, l, r := at(16+k.by*1.6, 0), at(-7-k.by, 10+k.by*1.3), at(-7-k.by, -10-k.by*1.3)
			fillTriangle(tip, l, r, k.col)
			fillTriangle(tip, r, l, k.col)
		}
		shadowText(faceBold, who, int32(label.Min.X), int32(label.Min.Y), size, ink)
	}
}

// beyond reports whether the ground at p is on the side of the ball around center that
// eye doesn't see.
func beyond(eye, center, p mathx.Vec3) bool {
	up := p.Sub(center)
	return up.Norm().Dot(eye.Sub(p)) < 0
}

// horizonPx is how far a ball's edge is from its middle on the screen.
func horizonPx(eye, center mathx.Vec3, r float64, project projectFunc) float64 {
	to := center.Sub(eye)
	side := to.Cross(mathx.V3(0, 1, 0))
	if side.Len() < 1e-6*to.Len() {
		side = to.Cross(mathx.V3(1, 0, 0))
	}
	a, b := project(center), project(center.Add(side.Norm().Scale(r)))
	return a.dist(b)
}

// drawPin draws a map pin that stands on p, its head r large.
func drawPin(p rl.Vector2, r float32, col, ink rl.Color) {
	head := rl.NewVector2(p.X, p.Y-2.5*r)
	dark := rl.Fade(rl.Black, 0.6*float32(col.A)/255)
	for _, k := range []struct {
		by  float32
		col rl.Color
	}{{2, dark}, {0, col}} {
		l, m := rl.NewVector2(head.X-0.86*r-k.by, head.Y+0.5*r), rl.NewVector2(head.X+0.86*r+k.by, head.Y+0.5*r)
		tip := rl.NewVector2(p.X, p.Y+1.5*k.by)
		fillTriangle(l, tip, m, k.col)
		fillTriangle(l, m, tip, k.col)
		fillCircle(head, r+k.by, k.col)
	}
	fillCircle(head, 0.42*r, ink)
}

// drawPingButton draws the button over the map.
func (a *App) drawPingButton() {
	r := a.ping.button
	if r == (screenRect{}) {
		return
	}
	hot, col := r.contains(mousePt()), visorIce
	if hot {
		touch(r)
		a.cornerTip(tipContent{Title: "Ping", Desc: keyName(a.keys.Key(ActPing)) + ", then click. " + keyName(a.keys.Key(ActPoint)) + ": under the cursor."}, r)
	}
	if a.ping.armed {
		col = visorWarm
	}
	visorPick(r, hot, a.ping.armed)
	drawPin(rl.NewVector2(float32(r.Min.X+r.Max.X)/2, float32((r.Min.Y+r.Max.Y)/2+px(9))), float32(px(5.4)), col, rl.NewColor(8, 24, 32, 255))
}

// mapPoints draws the shown places on the map.
func (d *mapDraw) mapPoints() {
	for i := range d.App.points {
		p := &d.App.points[i]
		b, ok := findMiniBody(d.mini.bodies, p.body)
		if !ok || d.size(b) < 3 {
			continue
		}
		c, r := d.at(b.at), float32(d.size(b))
		if at, ok := d.e.spot(b, p.pos.Norm()); ok { // else around the planet
			c, r = d.at(at), 0
			fillCircle(c, 3*d.s, rl.Black)
			fillCircle(c, 2.2*d.s, p.color())
		}
		for k := range 2 {
			f := float32(math.Mod(rl.GetTime()*1.2+float64(k)/2, 1))
			softRing(c, r+(3+15*f)*d.s, 2.2*d.s, rl.Fade(mixColor(p.color(), rl.White, 0.25), 1-f*f))
		}
	}
}
