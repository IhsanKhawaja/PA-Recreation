package client

import (
	"fmt"
	"image"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// The war's screen in the main menu: its seven worlds as a chain across the top,
// the match to come and what has been won under it. After a win it asks for one
// of two upgrades first.

// The screen's widgets, in the order of the keyboard.
const (
	wsBack = iota
	wsLevel
	wsNew
	wsAgain
	wsStart
	wsPick1
	wsPick2
	wsCount
)

// warScreen is its state.
type warScreen struct {
	focus focusRing
	back  Button
	level Button
	fresh Button // another war
	again Button // the match to come from its beginning, though one was left
	start Button
	picks [2]wRect
	nodes []wRect
	show  int     // the match whose text is there
	sure  float64 // seconds that New war waits for the second click
	left  *savedMatch
	card  [2]float32 // how bright the two upgrades are
}

// openWar shows it, on the match to come.
func (a *App) openWar() {
	a.readWar()
	if a.menu.top() != mmWar {
		a.menu.push(mmWar)
	}
	w := &a.war
	w.ui = warScreen{focus: newFocusRing(wsCount), back: Button{Label: "Back"}, left: a.leftWarMatch()}
	w.ui.show = min(len(w.progress.Wins), len(war.Missions)-1)
}

// layout places it all on a sw × sh screen. top is where the chain is.
func (u *warScreen) layout(sw, sh int32) (top float32, about, have wRect) {
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	w := min(1640*k, float32(sw)-60*k)
	x := float32(sw)/2 - w/2
	top = float32(sh)/5 + 118*k
	u.nodes = u.nodes[:0]
	step := w / float32(len(war.Missions))
	for i := range war.Missions {
		dy := float32(math.Sin(float64(i)*1.9+0.6)) * 16 * k
		u.nodes = append(u.nodes, wRect{x + float32(i)*step, top - 62*k + dy, step, 124 * k})
	}
	y := top + 138*k
	h := min(388*k, float32(sh)-y-110*k)
	about = wRect{x, y, w * 0.585, h}
	have = wRect{x + w*0.6, y, w * 0.4, h}
	by, bh := y+h+22*k, max(56*k, 40)
	u.back.R = wRect{x, by, 200 * k, bh}
	u.level.R = wRect{x + 216*k, by, 330 * k, bh}
	u.fresh.R = wRect{x + 562*k, by, 230 * k, bh}
	u.start.R = wRect{x + w - 380*k, by, 380 * k, bh}
	u.again.R = wRect{x + w - 686*k, by, 290 * k, bh}
	cw := (w - 24*k) / 2
	for i := range u.picks {
		u.picks[i] = wRect{x + float32(i)*(cw+24*k), y + 84*k, cw, h - 84*k}
	}
	return top, about, have
}

// buttons are the ones along the bottom, by widget.
func (u *warScreen) buttons() []*Button {
	return []*Button{wsBack: &u.back, wsLevel: &u.level, wsNew: &u.fresh, wsAgain: &u.again, wsStart: &u.start}
}

// demoWar opens the screen for a picture (Config.DemoMenu): "war" (before the
// first match), "war-go" (after three), "war-pick" (an upgrade to choose) or
// "war-won".
func (a *App) demoWar(demo string) {
	n, ok := map[string]int{"war": 0, "war-go": 3, "war-pick": 4, "war-won": len(war.Missions)}[demo]
	if !ok {
		return
	}
	p := war.New()
	p.Began = p.Began.AddDate(2000, 0, 0)
	for i := range n {
		w := war.Win{Mission: war.Missions[i].ID, Ticks: uint64(14000 + 5300*i), Tries: 1 + i%2}
		if len(war.Missions[i].Picks) > 0 && (demo != "war-pick" || i < n-1) {
			w.Pick = war.Missions[i].Picks[i%2]
		}
		p.Wins = append(p.Wins, w)
	}
	if n == 3 {
		p.Tries = 1
	}
	a.war.progress, a.war.read = p, true
	a.openWar()
}

// usable reports whether widget i is there.
func (w *warState) usable(i int) bool {
	choosing := w.progress.Choosing() >= 0
	switch i {
	case wsPick1, wsPick2:
		return choosing
	case wsStart:
		return !choosing
	case wsLevel:
		return !choosing && !w.progress.Over()
	case wsNew:
		return !choosing && !w.progress.Over() && w.progress.Started()
	case wsAgain:
		return !choosing && !w.progress.Over() && w.ui.left != nil
	}
	return true
}

// update runs one frame of input: the widget that was used, or -1.
func (w *warState) update(in wInput, frame float64) int {
	u := &w.ui
	if u.sure -= frame; u.sure < 0 {
		u.sure = 0
	}
	if in.Pressed {
		u.focus.Cur = -1
	}
	step := 0
	if in.key(wkRight) {
		step = 1
	} else if in.key(wkLeft) {
		step = -1
	}
	if w.progress.Choosing() >= 0 { // left and right go between the two
		if step != 0 {
			u.focus.Cur = wsPick1 + (step+1)/2
		}
	} else {
		u.show = min(max(u.show+step, 0), len(war.Missions)-1)
	}
	u.focus.Update(in)
	for range u.focus.N {
		if (in.key(wkTab) || in.key(wkBackTab)) && !w.usable(u.focus.Cur) {
			u.focus.Update(in)
		}
	}
	if in.Pressed && w.progress.Choosing() < 0 {
		for i, r := range u.nodes {
			if r.contains(in.MouseX, in.MouseY) {
				u.show = i
			}
		}
	}
	got := -1
	for i, b := range u.buttons() {
		if w.usable(i) && b.Update(in, u.focus.Cur == i).Fired {
			got = i
		}
	}
	for i, r := range u.picks {
		if w.usable(wsPick1+i) && (r.contains(in.MouseX, in.MouseY) && in.Pressed || u.focus.Cur == wsPick1+i && in.key(wkEnter)) {
			got = wsPick1 + i
		}
	}
	if got < 0 && u.focus.Cur < 0 && in.key(wkEnter) && w.usable(wsStart) {
		got = wsStart // it is lit
	}
	return got
}

// use does what widget i is for.
func (a *App) useWar(i int) {
	w := &a.war
	u := &w.ui
	if i != wsNew {
		u.sure = 0
	}
	switch i {
	case wsBack:
		a.menu.action = maBack
	case wsLevel:
		w.progress.Level = (w.progress.Level + 1) % len(war.Levels)
		u.left = a.leftWarMatch()
		if w.progress.Started() {
			a.saveWar()
		}
	case wsNew:
		if u.sure == 0 {
			u.sure = askTime
			return
		}
		a.newWar()
		a.openWar()
	case wsAgain:
		u.left = nil
		a.menu.action = maWarStart
	case wsStart:
		if w.progress.Over() {
			a.newWar()
			a.openWar()
			return
		}
		a.menu.action = maWarStart
	case wsPick1, wsPick2:
		if n := w.progress.Choosing(); n >= 0 && w.progress.Choose(war.Missions[n].Picks[i-wsPick1]) {
			a.saveWar()
			a.play(sfxAlertInfo, 0.8)
			a.openWar()
		}
	}
}

// drawWar updates and draws the screen.
func (a *App) drawWar(sw, sh int32) {
	w := &a.war
	u := &w.ui
	k := float32(hudScaleFor(float64(sw), float64(sh)))
	_, about, have := u.layout(sw, sh)
	u.level.Label = "Enemies: " + war.Levels[w.progress.Level].Name
	u.fresh.Label = pickS(u.sure > 0, "Sure? It is lost", "New war")
	u.again.Label = "From the start"
	switch {
	case w.progress.Over():
		u.start.Label = "Start a new war"
	case u.left != nil:
		u.start.Label = "Go on from " + clockText(u.left.Ticks)
	case w.progress.Tries > 0:
		u.start.Label = "Try again"
	default:
		u.start.Label = fmt.Sprintf("Start match %d", len(w.progress.Wins)+1)
	}
	if got := w.update(readWInput(), float64(rl.GetFrameTime())); got >= 0 {
		a.useWar(got)
	}
	a.drawChain(k)
	if n := w.progress.Choosing(); n >= 0 {
		a.drawPicks(n, k)
	} else {
		drawMenuPanel(about)
		drawMenuPanel(have)
		if w.progress.Over() && u.show == len(war.Missions)-1 {
			a.drawWarWon(about, k)
		} else {
			a.drawMission(about, k)
		}
		a.drawSpoils(have, k)
	}
	for i, b := range u.buttons() {
		if w.usable(i) {
			drawButtonW(b, u.focus.Cur == i || i == wsStart && u.focus.Cur < 0)
		}
	}
	if w.note != "" {
		a.drawNotice(wRect{about.X, 0, have.X + have.W - about.X, float32(sh)/5 + 12*k}, w.note, designBad, "")
	}
}

// ---------------------------------------------------------------- its parts

// worldPaint is what a world looks like in the chain: its ground, its sea or
// other half, and how much of that there is.
var worldPaint = map[planetspec.Kind][2]rl.Color{
	planetspec.Lush:    {rl.NewColor(74, 150, 70, 255), rl.NewColor(40, 104, 150, 255)},
	planetspec.Earth:   {rl.NewColor(98, 140, 78, 255), rl.NewColor(38, 92, 156, 255)},
	planetspec.Desert:  {rl.NewColor(206, 158, 96, 255), rl.NewColor(164, 106, 62, 255)},
	planetspec.Ocean:   {rl.NewColor(84, 152, 110, 255), rl.NewColor(28, 96, 164, 255)},
	planetspec.Ice:     {rl.NewColor(222, 236, 244, 255), rl.NewColor(120, 168, 200, 255)},
	planetspec.Volcano: {rl.NewColor(74, 62, 60, 255), rl.NewColor(236, 98, 34, 255)},
	planetspec.Metal:   {rl.NewColor(150, 156, 166, 255), rl.NewColor(92, 98, 110, 255)},
	planetspec.Barren:  {rl.NewColor(140, 134, 126, 255), rl.NewColor(100, 95, 90, 255)},
}

// worldKey names the picture of a world.
type worldKey struct {
	kind planetspec.Kind
	seed uint64
	r    int32
}

// picture is a ball in the colors of its kind, lit from the left.
func (w worldKey) picture() *image.RGBA {
	r := float64(w.r)
	n := int(2*r) + 4
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	ink := worldPaint[w.kind]
	ph := float64(w.seed%17) * 0.7
	for y := range n {
		for x := range n {
			u, v := (float64(x)+0.5-float64(n)/2)/r, (float64(y)+0.5-float64(n)/2)/r
			d := math.Hypot(u, v)
			if d > 1+1/r {
				continue
			}
			z := math.Sqrt(max(0, 1-u*u-v*v))
			land := math.Sin(u*4.1+ph)*math.Cos(v*5.3-ph*1.7) + 0.6*math.Sin(z*6.1+v*3.7+ph*2.3) + 0.35*math.Sin(u*11+v*9+ph)
			c := ink[0]
			if land < -0.05 {
				c = ink[1]
			}
			light := max(0.07, -0.62*u-0.42*v+0.66*z)
			img.Pix[img.PixOffset(x, y)] = uint8(min(255, float64(c.R)*light))
			img.Pix[img.PixOffset(x, y)+1] = uint8(min(255, float64(c.G)*light))
			img.Pix[img.PixOffset(x, y)+2] = uint8(min(255, float64(c.B)*light))
			img.Pix[img.PixOffset(x, y)+3] = uint8(255 * min(1, max(0, (1-d)*r+0.5)))
		}
	}
	return img
}

// drawChain draws the seven worlds and the way between them.
func (a *App) drawChain(k float32) {
	w := &a.war
	u := &w.ui
	won := len(w.progress.Wins)
	mid := func(i int) rl.Vector2 { n := u.nodes[i]; return rl.NewVector2(n.X+n.W/2, n.Y+n.H/2) }
	r := 31 * k
	for i := 1; i < len(u.nodes); i++ {
		p, q := mid(i-1), mid(i)
		l := rl.Vector2Distance(p, q)
		d := rl.Vector2Scale(rl.Vector2Subtract(q, p), 1/l)
		from, to := rl.Vector2Add(p, rl.Vector2Scale(d, r+13*k)), rl.Vector2Subtract(q, rl.Vector2Scale(d, r+13*k))
		if i <= won {
			softLine([]rl.Vector2{from, to}, 7*k, rl.Fade(lightCol, 0.14), nil)
			softLine([]rl.Vector2{from, to}, 2, lightCol, nil)
			continue
		}
		softLine([]rl.Vector2{from, to}, 1.4, rl.Fade(lightCol, 0.3), nil)
	}
	for i, n := range u.nodes {
		m := &war.Missions[i]
		c := mid(i)
		next := i == won && w.progress.Choosing() < 0
		hot := wHot(n) && w.progress.Choosing() < 0
		if hot {
			touch(n.screen())
		}
		big := r
		if next {
			pulse := float32(0.5 + 0.5*math.Sin(rl.GetTime()*2.6))
			glowDot(c, r*2.6, rl.Fade(lightCol, 0.35+0.2*pulse))
			softRing(c, r+(9+5*pulse)*k, 1.6, rl.Fade(lightCol, 0.9-0.5*pulse))
		}
		key := worldKey{m.World.Home.Kind, m.World.Home.Seed, int32(big)}
		t := cachedTexture(key, key.picture)
		tint := rl.White
		if i > won || i == won && !next {
			tint = rl.NewColor(120, 140, 142, 150)
		}
		rl.DrawTextureV(t, rl.NewVector2(float32(math.Round(float64(c.X)-float64(t.Width)/2)), float32(math.Round(float64(c.Y)-float64(t.Height)/2))), tint)
		if i == u.show && w.progress.Choosing() < 0 || hot {
			softRing(c, r+7*k, 2, rl.Fade(rl.White, 0.9))
		} else {
			softRing(c, r+1*k, 1.2, rl.Fade(lightCol, pickF32(i <= won, 0.8, 0.35)))
		}
		if i < won {
			b := rl.NewVector2(c.X+r*0.8, c.Y-r*0.8)
			rl.DrawCircleV(b, 13*k, rl.NewColor(3, 30, 34, 235))
			drawTick(b, 11*k, lightCol)
		}
		col := lightDim
		if i <= won {
			col = lightText
		}
		name := max(int32(21*k), 13)
		shadowText(faceWide, m.Title, int32(c.X)-faceWidth(faceWide, m.Title, name)/2, int32(c.Y+r+20*k), name, col)
	}
}

func pickF32(b bool, yes, no float32) float32 {
	if b {
		return yes
	}
	return no
}

// column writes a text's parts under each other in the menus' look.
type column struct {
	x, y, w, k float32
}

func (c *column) head(s string) {
	size := max(int32(19*c.k), 12)
	faceText(faceWide, s, int32(c.x), int32(c.y), size, lightCol)
	c.y += float32(size) + 7*c.k
}

func (c *column) title(s string, size float32) {
	n := max(int32(size*c.k), 16)
	glowText(faceWide, s, int32(c.x), int32(c.y), n, lightText, rl.Fade(lightCol, 0.4), max(int32(7*c.k), 3))
	c.y += float32(n) + 12*c.k
}

// text writes s in as many lines as it takes.
func (c *column) text(s string, size float32, col rl.Color) {
	n := max(int32(size*c.k), 14)
	for _, l := range wrapFace(faceBody, s, n, int32(c.w)) {
		faceText(faceBody, l, int32(c.x), int32(c.y), n, col)
		c.y += float32(math.Round(float64(n) * 1.3))
	}
}

func (c *column) gap(h float32) { c.y += h * c.k }

// wrapFace breaks s into lines that fit w.
func wrapFace(f face, s string, size, w int32) (out []string) {
	line := ""
	for _, word := range strings.Fields(s) {
		if try := strings.TrimSpace(line + " " + word); line == "" || faceWidth(f, try, size) <= w {
			line = try
			continue
		}
		out = append(out, line)
		line = word
	}
	return append(out, line)
}

// drawMission is what there is to know about the match that is picked.
func (a *App) drawMission(r wRect, k float32) {
	w := &a.war
	i := w.ui.show
	m := &war.Missions[i]
	c := column{r.X + 32*k, r.Y + 26*k, r.W - 64*k, k}
	won := len(w.progress.Wins)
	c.head(fmt.Sprintf("Match %d   %s", i+1, m.Place))
	c.title(m.Title, 40)
	if i > won {
		c.text("Win the matches before it to learn more.", 25, lightDim)
		return
	}
	c.text(m.Story, 25, lightText)
	c.gap(10)
	c.text(m.Rule, 25, lightDim)
	c.gap(14)
	c.head("Aim")
	c.text(m.Aim+aimTail(m), 25, lightText)
	c.gap(14)
	if i < won {
		win := w.progress.Wins[i]
		c.head("Won")
		tries := "at the first try"
		if win.Tries > 1 {
			tries = fmt.Sprintf("at try %d", win.Tries)
		}
		c.text("After "+clockText(win.Ticks)+", "+tries, 25, lightText)
		return
	}
	c.head("For winning")
	c.text(forWinning(m), 25, lightText)
	if n := w.progress.Tries; n > 0 && w.progress.Level > 0 {
		c.gap(10)
		c.text(fmt.Sprintf("Lost %s. You can try as often as you like, and make the enemies weaker below.", times(n)), 23, lightDim)
	}
}

// aimTail says that the usual way to win is there too.
func aimTail(m *war.Mission) string {
	if m.Goal == war.Commanders {
		return ""
	}
	return ", or destroy the enemy commander"
}

func times(n int) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	}
	return fmt.Sprintf("%d times", n)
}

// forWinning is what a match brings.
func forWinning(m *war.Mission) string {
	if len(m.Opens) == 0 {
		return "The war"
	}
	return groupNames(m.Opens) + " for your side, and one of two upgrades"
}

func groupNames(gs []war.Group) string {
	var names []string
	for i, g := range gs {
		n := g.String()
		if i > 0 {
			n = strings.ToLower(n)
		}
		names = append(names, n)
	}
	return listed(names)
}

// drawSpoils is what the player has won so far.
func (a *App) drawSpoils(r wRect, k float32) {
	p := &a.war.progress
	c := column{r.X + 28*k, r.Y + 26*k, r.W - 56*k, k}
	c.head("What you can build")
	var open []war.Group
	for i := range p.Wins {
		open = append(open, war.Missions[i].Opens...)
	}
	names := "Bots"
	if len(open) > 0 {
		names = "Bots, " + strings.ToLower(groupNames(open))
	}
	c.text(names, 24, lightText)
	c.gap(16)
	c.head("Your upgrades")
	picks := p.Picks()
	if len(picks) == 0 {
		c.text("None yet. Every match you win brings one, and it stays for the whole war.", 24, lightDim)
	}
	size := max(int32(22*k), 13)
	for _, id := range picks {
		up, _ := war.UpgradeOf(id)
		rl.DrawCircleV(rl.NewVector2(c.x+5*k, c.y+float32(size)*0.55), 3.5*k, lightCol)
		faceText(faceBody, up.Name, int32(c.x+18*k), int32(c.y), size, lightText)
		x := int32(c.x+18*k) + faceWidth(faceBody, up.Name, size) + int32(12*k)
		note := fitFace(faceBody, shortText[id], size, int32(c.x+c.w)-x)
		faceText(faceBody, note, x, int32(c.y), size, lightDim)
		c.y += float32(size) * 1.42
	}
	if l := war.Levels[p.Level]; l.Text != "" {
		c.gap(12)
		c.text(l.Text+".", 21, lightDim)
	}
}

// shortText are the upgrades in a few words, for the list.
var shortText = map[string]string{
	"hands": "commander builds 50% faster", "vanguard": "8 Scrappers and a Rigger at the start",
	"barrels": "towers reach 25% farther, 50% more health", "treads": "vehicles cost 30% less",
	"drills": "50% more metal from extractors", "ally": "a second commander on your side",
	"armor": "bots and vehicles have 30% more health", "wings": "aircraft hit 35% harder, fly 15% faster",
	"crash": "factories work 40% faster", "stores": "10,000 metal at the start",
	"yards": "titans cost 40% less", "warheads": "missiles cost half",
}

// drawPicks asks for the upgrade after match n.
func (a *App) drawPicks(n int, k float32) {
	u := &a.war.ui
	m := &war.Missions[n]
	mid := u.picks[1].X - 12*k
	y := u.picks[0].Y - 84*k
	textMid(faceWide, m.Title+" is yours. You can now build "+strings.ToLower(groupNames(m.Opens))+".", int32(mid), int32(y), max(int32(27*k), 15), lightText)
	textMid(faceBody, "Choose one of these for the rest of the war", int32(mid), int32(y+40*k), max(int32(25*k), 14), lightCol)
	step := min(float32(a.frameDt)*9, 1)
	if a.cfg.ScreenshotPath != "" {
		step = 1
	}
	for i, r := range u.picks {
		up, _ := war.UpgradeOf(m.Picks[i])
		on := wHot(r) || u.focus.Cur == wsPick1+i
		if on {
			touch(r.screen())
		}
		u.card[i] += (pickF32(on, 1, 0) - u.card[i]) * step
		drawMenuPanel(r)
		uiKey(r.screen(), keyState{hot: on, focus: u.focus.Cur == wsPick1+i})
		c := rl.NewVector2(r.X+r.W/2, r.Y+r.H*0.27)
		glowDot(c, (74+26*u.card[i])*k, rl.Fade(lightCol, 0.22+0.25*u.card[i]))
		drawUpgradeSign(up.ID, c, 38*k, lightCol)
		textMid(faceWide, up.Name, int32(c.X), int32(r.Y+r.H*0.50), max(int32(33*k), 18), lightText)
		size := max(int32(26*k), 15)
		for j, l := range wrapFace(faceBody, up.Text, size, int32(r.W-90*k)) {
			textMid(faceBody, l, int32(c.X), int32(r.Y+r.H*0.68)+int32(j)*size*13/10, size, lightDim)
		}
	}
}

// drawUpgradeSign draws a simple sign for an upgrade, r large.
func drawUpgradeSign(id string, c rl.Vector2, r float32, col rl.Color) {
	p := func(x, y float32) rl.Vector2 { return rl.NewVector2(c.X+x*r, c.Y+y*r) }
	line := func(pts ...rl.Vector2) { softLine(pts, 3.2, col, nil) }
	ring := func(x, y, s float32) { softRing(p(x, y), s*r, 2.6, col) }
	switch id {
	case "hands": // a wrench's head over a line that is being built
		line(p(-0.7, 0.7), p(0.2, -0.2))
		ring(0.42, -0.42, 0.32)
		line(p(-0.1, 0.75), p(0.8, 0.75))
	case "vanguard": // a wedge of units
		for _, q := range [][2]float32{{0, -0.6}, {-0.35, -0.1}, {0.35, -0.1}, {-0.7, 0.4}, {0, 0.4}, {0.7, 0.4}} {
			ring(q[0], q[1], 0.15)
		}
	case "barrels": // a tower and how far it reaches
		ring(0, 0, 0.22)
		ring(0, 0, 0.55)
		ring(0, 0, 0.9)
		line(p(0.1, -0.1), p(0.64, -0.64))
	case "treads": // a tank from the side
		line(p(-0.8, 0.5), p(-0.6, 0.15), p(0.6, 0.15), p(0.8, 0.5), p(-0.8, 0.5))
		line(p(-0.35, 0.15), p(-0.25, -0.25), p(0.25, -0.25), p(0.35, 0.15))
		line(p(0.25, -0.15), p(0.95, -0.3))
	case "drills": // a drill going down
		line(p(-0.4, -0.7), p(0.4, -0.7), p(0, 0.75), p(-0.4, -0.7))
		line(p(-0.27, -0.2), p(0.2, -0.05))
		line(p(-0.15, 0.2), p(0.1, 0.32))
	case "ally": // two together
		ring(-0.32, 0, 0.5)
		ring(0.32, 0, 0.5)
	case "armor", "crowns": // a shield
		line(p(-0.6, -0.6), p(0, -0.8), p(0.6, -0.6), p(0.5, 0.2), p(0, 0.8), p(-0.5, 0.2), p(-0.6, -0.6))
	case "wings": // an aircraft from above
		line(p(0, -0.8), p(0.85, 0.35), p(0, 0.1), p(-0.85, 0.35), p(0, -0.8))
		line(p(0, 0.1), p(0, 0.75))
	case "crash": // forward, twice
		for _, x := range []float32{-0.55, 0.05} {
			line(p(x, -0.6), p(x+0.5, 0), p(x, 0.6))
		}
	case "stores": // stacked bars
		for i := range 3 {
			y := 0.55 - 0.5*float32(i)
			line(p(-0.65, y), p(0.65, y), p(0.45, y-0.3), p(-0.45, y-0.3), p(-0.65, y))
		}
	case "yards": // a giant beside a small one
		line(p(-0.5, 0.7), p(-0.35, -0.7), p(0.25, -0.7), p(0.4, 0.7))
		line(p(-0.42, 0), p(0.33, 0))
		ring(0.78, 0.52, 0.17)
	case "warheads": // a missile
		line(p(0, -0.9), p(0.28, -0.35), p(0.28, 0.45), p(-0.28, 0.45), p(-0.28, -0.35), p(0, -0.9))
		line(p(0.28, 0.2), p(0.6, 0.75), p(-0.6, 0.75), p(-0.28, 0.2))
	}
}

// drawWarWon is the end of the war.
func (a *App) drawWarWon(r wRect, k float32) {
	c := column{r.X + 32*k, r.Y + 26*k, r.W - 64*k, k}
	ticks, tries := uint64(0), 0
	for _, w := range a.war.progress.Wins {
		ticks += w.Ticks
		tries += w.Tries
	}
	c.head("Seven worlds")
	c.title("The war is won", 46)
	c.text("Every commander who stood against you has fallen.", 26, lightText)
	c.gap(12)
	c.text(fmt.Sprintf("It took you %s of fighting in the matches you won, and %d tries for the seven of them.", longTime(ticks), tries), 25, lightDim)
	c.gap(12)
	c.text("In a new war you can choose the other upgrades, or stronger enemies.", 25, lightDim)
}

// longTime is ticks as hours and minutes.
func longTime(ticks uint64) string {
	m := ticks / 1200
	if m < 60 {
		return fmt.Sprintf("%d minutes", m)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}
