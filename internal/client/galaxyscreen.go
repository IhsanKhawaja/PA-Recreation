package client

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
)

// The galactic war's screen: the map of the galaxy, what is at the star that is picked,
// and the technology along the bottom. Before a war it shows what the war begins with,
// over the map it would have. galaxydraw.go draws it all.
//
// The wheel zooms in on the cursor and a drag moves the map, as in a match. A click picks
// a star, a second one goes there; Tab picks the next star to go to and Enter goes.

// Its pages.
type galaxyPage uint8

const (
	gpSetup galaxyPage = iota
	gpMap
	gpOffer // technology to choose, over the map
	gpOver  // how the war ended, over the map
)

// Its buttons, and with gwRow on the setup's choices.
const (
	gwNone = iota - 1
	gwBack
	gwNew    // another war, from the map: twice
	gwGo     // to the star that is picked, or to the end of the setup
	gwAgain  // the battle there from its beginning, though one was left
	gwSeven  // the seven matches
	gwRoll   // another galaxy
	gwLeave  // none of the offer
	gwCancel // no place is to be given up
	gwButtons
)

// galaxyScreen is its state.
type galaxyScreen struct {
	page    galaxyPage
	buttons [gwButtons]Button
	focus   int // of the keyboard: a button, a card or a row of the setup, by page; -1 = none
	pick    int // the star that is picked, -1 = none
	left    *savedMatch
	sure    float64 // seconds that New war waits for the second click
	want    string  // the technology of the offer that needs a place
	since   float64 // seconds since the last click on a star
	time    float64 // seconds, for what moves

	// The map's place: the middle of it in map units, and how much closer than all of it.
	x, y, zoom float32
	drag       bool
	moved      float32 // how far, in pixels: a click isn't a drag
	from       rl.Vector2

	fly   []int   // the way to where the player goes, the star it is at first
	flown float32 // how many of its steps are done

	area   wRect // of the map
	panel  wRect
	cards  [3]wRect
	places []wRect
	rows   []choiceRow
	kits   []wRect // the loadouts
	card   [3]float32

	plan    galaxy.Plan // what preview shows
	preview *galaxy.War
}

// choiceRow is one of the setup's choices: a few names side by side.
type choiceRow struct {
	title string
	names []string
	notes []string // under them, or nil
	on    int
	at    []wRect
	y     float32 // of the title
}

// openGalaxy shows the screen: the war that is going on, or what the next one begins with.
func (a *App) openGalaxy() {
	a.readGalaxy()
	if a.menu.top() != mmGalaxy {
		a.menu.push(mmGalaxy)
	}
	u := &a.galaxy.ui
	*u = galaxyScreen{focus: -1, pick: -1, x: 0.5, y: galaxy.Tall / 2, zoom: 1, since: 9}
	w := a.galaxy.book.War
	if w == nil {
		u.page = gpSetup
		return
	}
	u.page = pageOf(w)
	if u.page == gpMap {
		a.pickStar(firstWay(w))
	}
}

// pageOf is the page that w needs next.
func pageOf(w *galaxy.War) galaxyPage {
	switch {
	case w.State != galaxy.Going:
		return gpOver
	case len(w.Offer) > 0:
		return gpOffer
	}
	return gpMap
}

// firstWay is the star to suggest: one nobody holds, or the weakest that is next.
func firstWay(w *galaxy.War) int {
	best, least := -1, math.Inf(1)
	for i, s := range w.Stars {
		if s.Seen || !w.Open(i) {
			continue
		}
		v := 0.0
		for _, f := range s.Foes {
			v += f.Income
		}
		if s.Boss {
			v++
		}
		if v < least {
			best, least = i, v
		}
	}
	return best
}

// pickStar picks star i, and looks whether a battle for it was left.
func (a *App) pickStar(i int) {
	u := &a.galaxy.ui
	u.pick, u.left = i, nil
	if i >= 0 {
		u.left = a.leftBattle(i)
	}
}

// shown is the war whose map is on the screen: on the setup page the one that would begin.
func (g *galaxyState) shown() *galaxy.War {
	if g.ui.page != gpSetup {
		return g.book.War
	}
	u, p := &g.ui, g.usual
	p.Loadout, p.Again = "", false // neither changes the map
	if u.preview == nil || u.plan != p {
		u.plan, u.preview = p, galaxy.Begin(p, nil, galaxyDay)
	}
	return u.preview
}

// layout places everything on a sw × sh screen.
func (g *galaxyState) layout(sw, sh float32) (k float32) {
	u := &g.ui
	k = float32(hudScaleFor(float64(sw), float64(sh)))
	m, side := 44*k, 500*k
	bh := max(58*k, 38)
	u.places = u.places[:0]
	for i := range u.buttons {
		u.buttons[i].R = wRect{}
	}
	if u.page == gpSetup {
		side = 660 * k
		u.panel = wRect{m, 130 * k, side, sh - 130*k - m}
		u.area = wRect{m + side + 30*k, 90 * k, sw - side - 2*m - 30*k, sh - 180*k - bh}
		y := u.panel.Y + u.panel.H - bh - 22*k
		x, w := u.panel.X+28*k, side-56*k
		u.buttons[gwBack].R = wRect{x, y, 0.24 * w, bh}
		u.buttons[gwGo].R = wRect{x + 0.27*w, y, 0.73 * w, bh}
		y = sh - m - bh
		u.buttons[gwSeven].R = wRect{sw - m - 260*k, y, 260 * k, bh}
		u.buttons[gwRoll].R = wRect{sw - m - 560*k, y, 280 * k, bh}
		g.layoutSetup(x, w, k)
		return k
	}
	w := g.book.War
	u.panel = wRect{sw - m - side, 130 * k, side, sh - 130*k - m - bh - 20*k}
	y := sh - m - bh
	u.buttons[gwBack].R = wRect{u.panel.X, y, 0.42 * side, bh}
	u.buttons[gwNew].R = wRect{u.panel.X + 0.45*side, y, 0.55 * side, bh}
	px, pw := u.panel.X+26*k, side-52*k
	u.buttons[gwGo].R = wRect{px, u.panel.Y + u.panel.H - bh - 24*k, pw, bh}
	u.buttons[gwAgain].R = wRect{px, u.panel.Y + u.panel.H - 2*bh - 36*k, pw, bh}
	// The places for technology, as large as the room for ten lets them be.
	size := min(104*k, (sw-side-3*m)/float32(galaxy.MostPlaces)-10*k)
	for i := range w.Places() {
		u.places = append(u.places, wRect{m + float32(i)*(size+10*k), sh - m - size, size, size})
	}
	u.area = wRect{m, 120 * k, sw - side - 3*m, sh - 120*k - m - size - 70*k}
	cw, ch := min((u.area.W-48*k)/3, 400*k), min(430*k, u.area.H-130*k)
	cx, cy := u.area.X+u.area.W/2-1.5*cw-24*k, u.area.Y+u.area.H/2-ch/2+10*k
	for i := range u.cards {
		u.cards[i] = wRect{cx + float32(i)*(cw+24*k), cy, cw, ch}
	}
	leave := wRect{u.area.X + u.area.W/2 - 120*k, cy + ch + 20*k, 240 * k, bh}
	u.buttons[gwLeave].R, u.buttons[gwCancel].R = leave, leave
	if u.page == gpOver {
		u.buttons[gwGo].R = wRect{u.area.X + u.area.W/2 - 190*k, u.area.Y + u.area.H*0.72, 380 * k, bh}
	}
	return k
}

// The setup's rows.
const (
	grSize = iota
	grLevel
	grSide
	grAgain
	grKit // the loadouts
	grCount
)

// layoutSetup places the choices from x on, w wide.
func (g *galaxyState) layoutSetup(x, w, k float32) {
	u, p := &g.ui, g.usual
	var sizes, stars, levels, sides []string
	for _, s := range galaxy.Sizes {
		sizes, stars = append(sizes, s.Name), append(stars, fmt.Sprint(s.Stars))
	}
	for _, l := range galaxy.Levels {
		levels = append(levels, l.Name)
	}
	for _, s := range galaxy.Sides {
		sides = append(sides, s.Name)
	}
	u.rows = append(u.rows[:0],
		choiceRow{title: "Galaxy", names: sizes, notes: stars, on: p.Size},
		choiceRow{title: "Enemies", names: levels, on: p.Level},
		choiceRow{title: "Your side", names: sides, on: int(p.Side)},
		choiceRow{title: "A lost battle", names: []string{"Ends the war", "Can be fought again"}, on: pickI(p.Again, 1, 0)})
	room := u.buttons[gwGo].R.Y - u.panel.Y
	step := min(104*k, room*0.117)
	y := u.panel.Y + 20*k
	for i := range u.rows {
		r := &u.rows[i]
		r.y = y
		n := float32(len(r.names))
		for j := range r.names {
			r.at = append(r.at, wRect{x + float32(j)*(w+8*k)/n, y + 30*k, (w+8*k)/n - 8*k, step - 44*k})
		}
		y += step
	}
	u.kits = u.kits[:0]
	y += 30 * k
	h := (u.buttons[gwGo].R.Y - 14*k - y) / 4
	for i := range galaxy.Loadouts {
		u.kits = append(u.kits, wRect{x + float32(i%2)*(w+10*k)/2, y + float32(i/2)*h, (w+10*k)/2 - 10*k, h - 9*k})
	}
}

func pickI(b bool, yes, no int) int {
	if b {
		return yes
	}
	return no
}

// scale is how many pixels a map unit is, and at is where a place on the map is on the
// screen.
func (u *galaxyScreen) scale() float32 {
	return u.zoom * min(u.area.W/1.04, u.area.H/(galaxy.Tall+0.03))
}

func (u *galaxyScreen) at(x, y float64) rl.Vector2 {
	k := u.scale()
	return rl.Vector2{X: u.area.X + u.area.W/2 + (float32(x)-u.x)*k, Y: u.area.Y + u.area.H/2 + (float32(y)-u.y)*k}
}

func (u *galaxyScreen) star(w *galaxy.War, i int) rl.Vector2 { return u.at(w.Stars[i].X, w.Stars[i].Y) }

// zoomAt zooms by notches of the wheel, with what is under the cursor staying there.
func (u *galaxyScreen) zoomAt(x, y, notches float32) {
	k := u.scale()
	dx, dy := (x-u.area.X-u.area.W/2)/k, (y-u.area.Y-u.area.H/2)/k
	was := u.zoom
	u.zoom = min(max(u.zoom*float32(math.Pow(1.18, float64(notches))), 1), 5)
	u.x += dx * (1 - was/u.zoom)
	u.y += dy * (1 - was/u.zoom)
	u.hold()
}

// hold keeps the map on the screen.
func (u *galaxyScreen) hold() {
	rx, ry := 0.5*(1-1/u.zoom), galaxy.Tall/2*(1-1/u.zoom)
	u.x = min(max(u.x, 0.5-rx), 0.5+rx)
	u.y = min(max(u.y, galaxy.Tall/2-ry), galaxy.Tall/2+ry)
}

// under is the star under the cursor, or -1.
func (u *galaxyScreen) under(w *galaxy.War, x, y float32) int {
	if !u.area.contains(x, y) {
		return -1
	}
	best, least := -1, max(26*u.scale()/1100, 20)
	for i := range w.Stars {
		p := u.star(w, i)
		if d := float32(math.Hypot(float64(p.X-x), float64(p.Y-y))); d < least {
			best, least = i, d
		}
	}
	return best
}

// goes is what the button for the picked star says, "" = one can't go there.
func (g *galaxyState) goes() string {
	w, u := g.book.War, &g.ui
	switch {
	case w == nil || u.pick < 0 || !w.Open(u.pick):
		return ""
	case u.left != nil:
		return "Go on from " + clockText(u.left.Ticks)
	case w.Stars[u.pick].Side != galaxy.Nobody:
		return "Fight"
	case w.Stars[u.pick].Seen:
		return "Travel"
	}
	return "Explore"
}

// usable reports whether button i is there now.
func (g *galaxyState) usable(i int) bool {
	u := &g.ui
	if len(u.fly) > 0 {
		return false
	}
	switch i {
	case gwBack:
		return true
	case gwNew:
		return u.page == gpMap || u.page == gpOffer
	case gwGo:
		return u.page == gpSetup || u.page == gpOver || u.page == gpMap && g.goes() != ""
	case gwAgain:
		return u.page == gpMap && u.left != nil && g.goes() != ""
	case gwSeven, gwRoll:
		return u.page == gpSetup
	case gwLeave:
		return u.page == gpOffer && u.want == ""
	case gwCancel:
		return u.page == gpOffer && u.want != ""
	}
	return false
}

// galaxyUse is what a frame of input came to.
type galaxyUse struct {
	button int
	pick   int // the star to pick, -1 = none
	card   int // of the offer
	place  int // to give up
}

// update runs one frame of input on the map's pages. frame is how long it was.
func (g *galaxyState) update(in wInput, frame float64) galaxyUse {
	u, w := &g.ui, g.book.War
	out := galaxyUse{gwNone, -1, -1, -1}
	u.sure = max(u.sure-frame, 0)
	u.since += frame
	if in.Pressed {
		u.focus = -1
	}
	for i := range u.buttons {
		if g.usable(i) && u.buttons[i].Update(in, false).Fired {
			out.button = i
			return out
		}
	}
	if len(u.fly) > 0 {
		return out
	}
	switch u.page {
	case gpOver:
		if in.key(wkEnter) {
			out.button = gwGo
		}
	case gpOffer:
		n := len(w.Offer)
		if u.want != "" {
			n = len(w.Techs)
		}
		if in.key(wkRight) || in.key(wkTab) {
			u.focus = (u.focus + 1) % n
		}
		if in.key(wkLeft) || in.key(wkBackTab) {
			u.focus = (max(u.focus, 0) + n - 1) % n
		}
		hit := -1
		if in.key(wkEnter) {
			hit = u.focus
		}
		if u.want == "" {
			for i := range w.Offer {
				if in.Pressed && u.cards[i].contains(in.MouseX, in.MouseY) {
					hit = i
				}
			}
			out.card = hit
			return out
		}
		for i := range w.Techs {
			if in.Pressed && u.places[i].contains(in.MouseX, in.MouseY) {
				hit = i
			}
		}
		out.place = hit
	case gpMap:
		if in.key(wkTab) || in.key(wkBackTab) {
			out.pick = nextWay(w, u.pick, pickI(in.key(wkTab), 1, -1))
		}
		for _, d := range []struct {
			key  wKey
			x, y float64
		}{{wkLeft, -1, 0}, {wkRight, 1, 0}, {wkUp, 0, -1}, {wkDown, 0, 1}} {
			if in.key(d.key) {
				out.pick = nextToward(w, u.pick, d.x, d.y)
			}
		}
		if in.key(wkEnter) && g.usable(gwGo) {
			out.button = gwGo
			return out
		}
		g.moveMap(in, &out)
	}
	return out
}

// moveMap is the mouse on the map.
func (g *galaxyState) moveMap(in wInput, out *galaxyUse) {
	u, w := &g.ui, g.book.War
	inside := u.area.contains(in.MouseX, in.MouseY)
	if in.Wheel != 0 && inside {
		u.zoomAt(in.MouseX, in.MouseY, in.Wheel)
	}
	if in.Pressed && inside {
		u.drag, u.moved, u.from = true, 0, rl.Vector2{X: in.MouseX, Y: in.MouseY}
	}
	if u.drag && in.Down {
		dx, dy := in.MouseX-u.from.X, in.MouseY-u.from.Y
		u.moved += float32(math.Hypot(float64(dx), float64(dy)))
		u.from = rl.Vector2{X: in.MouseX, Y: in.MouseY}
		if u.moved > 6 {
			u.x -= dx / u.scale()
			u.y -= dy / u.scale()
			u.hold()
		}
	}
	if u.drag && in.Released {
		if i := u.under(w, in.MouseX, in.MouseY); i >= 0 && u.moved <= 6 {
			if i == u.pick && u.since < doubleClick && g.usable(gwGo) {
				out.button = gwGo
			}
			out.pick, u.since = i, 0
		}
	}
	if !in.Down {
		u.drag = false
	}
}

// doubleClick is how soon the second click on a star has to come.
const doubleClick = 0.4

// nextWay is the next star the player could go to and hasn't been to, by steps of by.
func nextWay(w *galaxy.War, from, by int) int {
	n := len(w.Stars)
	for d := 1; d <= n; d++ {
		i := ((from+d*by)%n + n) % n
		if w.Open(i) && !w.Stars[i].Seen {
			return i
		}
	}
	return from
}

// nextToward is the star next to star from in the direction x, y.
func nextToward(w *galaxy.War, from int, x, y float64) int {
	if from < 0 {
		from = w.At
	}
	best, most := from, 0.35
	for _, j := range w.Stars[from].Links {
		dx, dy := w.Stars[j].X-w.Stars[from].X, w.Stars[j].Y-w.Stars[from].Y
		if c := (dx*x + dy*y) / math.Hypot(dx, dy); c > most {
			best, most = j, c
		}
	}
	return best
}

// updateSetup runs one frame of input on the setup page.
func (g *galaxyState) updateSetup(in wInput) int {
	u := &g.ui
	if in.Pressed {
		u.focus = -1
	}
	for _, i := range []int{gwBack, gwGo, gwSeven, gwRoll} {
		if u.buttons[i].Update(in, false).Fired {
			return i
		}
	}
	for i, r := range u.rows {
		for j, at := range r.at {
			if in.Pressed && at.contains(in.MouseX, in.MouseY) {
				g.choose(i, j)
			}
		}
	}
	for i, r := range u.kits {
		if in.Pressed && r.contains(in.MouseX, in.MouseY) {
			g.choose(grKit, i)
		}
	}
	if in.key(wkTab) || in.key(wkDown) {
		u.focus = (u.focus + 1) % grCount
	}
	if in.key(wkBackTab) || in.key(wkUp) {
		u.focus = (max(u.focus, 0) + grCount - 1) % grCount
	}
	step := 0
	if in.key(wkRight) {
		step = 1
	} else if in.key(wkLeft) {
		step = -1
	}
	switch {
	case step == 0 || u.focus < 0:
	case u.focus == grKit:
		at := slices.IndexFunc(galaxy.Loadouts, func(l galaxy.Loadout) bool { return l.ID == g.usual.Loadout })
		for i := at + step; i >= 0 && i < len(galaxy.Loadouts); i += step {
			if g.book.Has(galaxy.Loadouts[i].ID) {
				g.choose(grKit, i)
				break
			}
		}
	default:
		r := u.rows[u.focus]
		g.choose(u.focus, min(max(r.on+step, 0), len(r.names)-1))
	}
	if in.key(wkEnter) {
		return gwGo
	}
	return gwNone
}

// choose makes choice i of row.
func (g *galaxyState) choose(row, i int) {
	p := &g.usual
	switch row {
	case grSize:
		p.Size = i
	case grLevel:
		p.Level = i
	case grSide:
		p.Side = int8(i)
	case grAgain:
		p.Again = i == 1
	case grKit:
		if id := galaxy.Loadouts[i].ID; g.book.Has(id) {
			p.Loadout = id
		}
	}
}

// useGalaxy does what a frame of input came to.
func (a *App) useGalaxy(use galaxyUse) {
	g := &a.galaxy
	u, w := &g.ui, g.book.War
	if use.button != gwNew && use.button != gwNone {
		u.sure = 0
	}
	if use.pick >= 0 && use.pick != u.pick {
		a.pickStar(use.pick)
	}
	switch use.button {
	case gwBack:
		if !a.galaxyBack() {
			a.menu.action = maBack
		}
	case gwNew:
		if u.sure == 0 {
			u.sure = askTime
			return
		}
		g.ui = galaxyScreen{page: gpSetup, focus: -1, pick: -1, x: 0.5, y: galaxy.Tall / 2, zoom: 1}
	case gwAgain:
		u.left = nil
		a.goToStar()
	case gwGo:
		switch u.page {
		case gpSetup:
			a.beginGalaxy()
		case gpOver:
			g.ui = galaxyScreen{page: gpSetup, focus: -1, pick: -1, x: 0.5, y: galaxy.Tall / 2, zoom: 1}
		default:
			a.goToStar()
		}
	case gwSeven:
		a.menu.action = maSeven
	case gwRoll:
		g.usual.Seed = (g.usual.Seed*6364136223846793005 + 1442695040888963407) % 1_000_000
	case gwLeave:
		w.Leave()
		a.afterOffer()
	case gwCancel:
		u.want, u.focus = "", -1
	}
	switch {
	case use.card >= 0 && use.card < len(w.Offer):
		if id := w.Offer[use.card]; w.Full(id) {
			u.want, u.focus = id, -1
		} else if w.Take(id, -1) {
			a.afterOffer()
		}
	case use.place >= 0 && u.want != "" && w.Take(u.want, use.place):
		a.afterOffer()
	}
}

// galaxyBack is Back and Esc: from the setup to the war that is still there, from giving up
// a place to the offer. It reports whether there was such a step.
func (a *App) galaxyBack() bool {
	g := &a.galaxy
	w := g.book.War
	switch {
	case g.ui.want != "":
		g.ui.want, g.ui.focus = "", -1
		return true
	case g.ui.page == gpSetup && w != nil && w.State == galaxy.Going:
		a.openGalaxy()
		return true
	}
	return false
}

// afterOffer goes on with the map.
func (a *App) afterOffer() {
	u := &a.galaxy.ui
	a.saveGalaxy()
	a.play(sfxAlertInfo, 0.8)
	u.want, u.focus, u.page = "", -1, pageOf(a.galaxy.book.War)
	if u.page == gpMap {
		a.pickStar(firstWay(a.galaxy.book.War))
	}
}

// goToStar sets out for the star that is picked.
func (a *App) goToStar() {
	g := &a.galaxy
	w, u := g.book.War, &g.ui
	if u.pick < 0 || !w.Open(u.pick) {
		return
	}
	u.fly, u.flown = append([]int{w.At}, w.Way(u.pick)...), 0
	g.note = ""
}

// flySpeed is how many steps of the way the player's sign makes in a second.
const flySpeed = 2.6

// flyOn moves it. At the end of the way there is a battle, or whatever there is to find.
func (a *App) flyOn(frame float64) {
	g := &a.galaxy
	u, w := &g.ui, g.book.War
	if len(u.fly) == 0 {
		return
	}
	n := float32(len(u.fly) - 1)
	u.flown += float32(frame) * flySpeed * max(1, n/3) // a long way in the time of a short one
	if u.flown < n {
		return
	}
	u.fly, u.flown = nil, 0
	if w.Stars[u.pick].Side != galaxy.Nobody {
		a.menu.action = maBattle
		return
	}
	if w.Go(u.pick) {
		a.saveGalaxy()
		a.play(sfxAlertInfo, 0.8)
	}
	if u.page = pageOf(w); u.page == gpMap {
		a.pickStar(firstWay(w))
	}
}
