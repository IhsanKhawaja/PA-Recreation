package client

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// What the galactic war's screen looks like (galaxyscreen.go): light on a dark map, like
// the other menus.

// betterCol is the color of technology that makes things better; what opens new ones has
// the menus' own.
var betterCol = rl.NewColor(255, 206, 128, 255)

// galaxyDay is when the war that is only looked at began.
var galaxyDay = time.Unix(0, 0)

// sideColor is a side's, in the player's choice of colors.
func (a *App) sideColor(side int8) rl.Color {
	if side < 0 {
		return lightDim
	}
	c := teamColorSet(a.settings.Gameplay.PlayerColors)[galaxy.Sides[side].Color]
	if int(c.R)+int(c.G)+int(c.B) < 360 { // too dark for a line on a dark map
		c = mixColor(c, rl.White, 0.3)
	}
	return c
}

// drawGalaxy updates and draws the screen.
func (a *App) drawGalaxy() {
	g := &a.galaxy
	u := &g.ui
	sw, sh := float32(winW()), float32(winH())
	k := g.layout(sw, sh)
	frame := float64(rl.GetFrameTime())
	u.time += frame
	a.labelGalaxy()
	if u.page == gpSetup {
		a.useGalaxy(galaxyUse{g.updateSetup(readWInput()), -1, -1, -1})
	} else {
		a.useGalaxy(g.update(readWInput(), frame))
		a.flyOn(frame)
	}
	k = g.layout(sw, sh) // on the page that came of it
	a.labelGalaxy()

	fillBox(0, 0, int32(sw)+1, int32(sh)+1, rl.NewColor(3, 6, 14, 255))
	w := g.shown()
	a.drawGalaxyMap(w, k)
	over := u.page == gpOffer || u.page == gpOver
	if over {
		fillBox(0, 0, int32(sw)+1, int32(sh)+1, rl.NewColor(2, 5, 12, 196))
	}
	head := max(int32(44*k), 22)
	glowText(faceWide, "The war", int32(44*k), int32(38*k), head, lightText, rl.Fade(lightCol, 0.5), max(int32(10*k), 4))
	if u.page == gpSetup {
		a.drawGalaxySetup(k)
	} else {
		about := galaxy.Sizes[w.Size].Name + ", " + strings.ToLower(galaxy.Levels[w.Level].Name)
		faceText(faceBody, about, int32(48*k)+faceWidth(faceWide, "The war", head)+int32(22*k), int32(52*k), max(int32(24*k), 14), lightDim)
		a.drawLeaders(w, sw, k)
		a.drawStarPanel(w, k)
		a.drawPlaces(w, k)
		switch u.page {
		case gpOffer:
			a.drawTechOffer(w, k)
		case gpOver:
			a.drawGalaxyOver(w, k)
		}
	}
	for i := range u.buttons {
		if g.usable(i) {
			lit := i == gwGo || i == gwBack && u.page == gpSetup && false
			drawButtonW(&u.buttons[i], lit)
		}
	}
	if g.note != "" {
		a.drawNotice(wRect{u.area.X, 0, u.area.W, 84 * k}, g.note, designBad, "")
	}
	tourHand.draw()
}

// labelGalaxy names the buttons.
func (a *App) labelGalaxy() {
	g := &a.galaxy
	b := &g.ui.buttons
	b[gwBack].Label, b[gwSeven].Label, b[gwRoll].Label = "Back", "Seven matches", "Another galaxy"
	b[gwNew].Label = pickS(g.ui.sure > 0, "Sure?", "New war")
	b[gwAgain].Label, b[gwLeave].Label, b[gwCancel].Label = "From the start", "Take none", "Back"
	switch g.ui.page {
	case gpSetup:
		b[gwGo].Label = "Begin the war"
	case gpOver:
		b[gwGo].Label = "New war"
	default:
		b[gwGo].Label = g.goes()
	}
}

// ---------------------------------------------------------------- the map

// dustKey names the picture of a galaxy's dust.
type dustKey struct{ seed uint64 }

const dustW, dustH = 720, 384

// picture is a spiral of light with dark lanes, and far stars in it.
func (d dustKey) picture() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, dustW, dustH))
	turn := float64(d.seed%628) / 100
	arms := 2 + float64(d.seed%2)
	for y := range dustH {
		for x := range dustW {
			u, v := (float64(x)/dustW-0.5)*2, (float64(y)/dustH-0.5)*2
			r, t := math.Hypot(u, v), math.Atan2(v, u)
			arm := 0.5 + 0.5*math.Cos(arms*(t-turn-3.1*math.Log(r+0.12)))
			rough := 0.5 + 0.25*math.Sin(u*9+turn*3+2*math.Sin(v*7)) + 0.25*math.Sin(v*13-turn+1.7*math.Sin(u*11+turn))
			core := math.Exp(-r * r * 9)
			l := (arm*arm*(0.35+0.65*rough)*math.Exp(-r*r*2.1) + 0.9*core) * max(0, 1-r*r*r*0.75)
			i := img.PixOffset(x, y)
			warm := min(1, core*1.5)
			img.Pix[i] = uint8(74 + 160*warm)
			img.Pix[i+1] = uint8(104 + 100*warm)
			img.Pix[i+2] = uint8(214 - 40*warm)
			img.Pix[i+3] = uint8(min(l, 1) * 118)
		}
	}
	h := d.seed*0x9E3779B97F4A7C15 + 1
	for range 1500 { // far stars
		h ^= h << 13
		h ^= h >> 7
		h ^= h << 17
		i := img.PixOffset(int(h>>8%dustW), int(h>>32%dustH))
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 220, 232, 255
		img.Pix[i+3] = max(img.Pix[i+3], uint8(40+h>>52%150))
	}
	return img
}

// drawGalaxyMap draws the stars of w and the ways between them.
func (a *App) drawGalaxyMap(w *galaxy.War, k float32) {
	u := &a.galaxy.ui
	s := u.scale()
	rl.DrawRenderBatchActive()
	key := dustKey{w.Seed}
	t := cachedTexture(key, key.picture)
	mid := u.at(0.5, galaxy.Tall/2)
	dw, dh := s*1.24, s*1.24*dustH/dustW*1.06
	drawPicture(t, rl.NewRectangle(0, 0, dustW, dustH), rl.NewRectangle(mid.X-dw/2, mid.Y-dh/2, dw, dh), rl.White)
	size := s / 1000 // of the signs: larger when closer, but not as fast
	size = k * float32(math.Pow(float64(u.zoom), 0.45)) * min(1.25, max(0.72, 4.9/float32(math.Sqrt(float64(len(w.Stars))))))
	setup := u.page == gpSetup
	near := func(i int) bool { return !setup && w.Near(i) }
	// Whose space it is.
	reach := 0.62 * s / float32(math.Sqrt(float64(len(w.Stars))))
	for i := range w.Stars {
		if st := &w.Stars[i]; st.Side != galaxy.Nobody {
			c := a.sideColor(st.Side)
			glowDot(u.star(w, i), reach, rl.Fade(c, pickF32(st.Boss, 0.44, 0.27)))
		} else if st.Seen && !setup {
			glowDot(u.star(w, i), reach*0.8, rl.Fade(a.sideColor(w.Side), 0.2))
		}
	}
	for i := range w.Stars {
		for _, j := range w.Stars[i].Links {
			if j < i {
				continue
			}
			p, q := u.star(w, i), u.star(w, j)
			line := []rl.Vector2{p, q}
			switch both := w.Stars[i].Seen && w.Stars[j].Seen; {
			case setup:
				softLine(line, 1.3, rl.Fade(lightCol, 0.3), nil)
			case both:
				softLine(line, 6*k, rl.Fade(lightCol, 0.16), nil)
				softLine(line, 2.2, rl.Fade(lightCol, 0.95), nil)
			case w.Stars[i].Seen || w.Stars[j].Seen:
				softLine(line, 1.8, rl.Fade(lightCol, 0.6), nil)
			default:
				softLine(line, 1.3, rl.Fade(lightCol, 0.2), nil)
			}
		}
	}
	pulse := float32(0.5 + 0.5*math.Sin(u.time*2.8))
	hover := -1
	if u.page == gpMap && len(u.fly) == 0 {
		m := cursor()
		hover = u.under(w, m.X, m.Y)
	}
	text := max(int32(21*min(size*1.1, 1.35*k)), 12)
	for i := range w.Stars {
		st := &w.Stars[i]
		p := u.star(w, i)
		ink := starInk(st)
		c := a.sideColor(st.Side)
		r := 7.5 * size
		if st.Boss {
			r = 11 * size
		}
		known := setup || near(i)
		dim := pickF32(known, 1, 0.5)
		glowDot(p, r*3.4, rl.Fade(ink, 0.5*dim))
		glowDot(p, r*1.9, rl.Fade(ink, 0.9*dim))
		fillCircle(p, r*0.62, rl.Fade(mixColor(ink, rl.White, 0.65), dim))
		switch {
		case st.Boss: // a crown of two rings
			softRing(p, r*1.75, 2.4, rl.Fade(c, 0.95))
			softRing(p, r*2.3, 1.4, rl.Fade(c, 0.7))
			for n := range 4 {
				x, y := math.Sincos(float64(n)*math.Pi/2 + math.Pi/4)
				softLine([]rl.Vector2{{X: p.X + r*1.75*float32(x), Y: p.Y + r*1.75*float32(y)}, {X: p.X + r*2.85*float32(x), Y: p.Y + r*2.85*float32(y)}}, 2.4, c, nil)
			}
		case st.Side != galaxy.Nobody:
			softRing(p, r*1.75, 1.8, rl.Fade(c, 0.9*dim))
		case st.Seen && !setup || setup && i == 0:
			softRing(p, r*1.75, 1.8, rl.Fade(a.sideColor(w.Side), 0.95))
		}
		if !setup && u.page == gpMap && w.Open(i) && !st.Seen {
			softRing(p, r*(2.9+0.35*pulse), 1.4, rl.Fade(lightCol, 0.75-0.4*pulse))
		}
		if i == u.pick {
			bracket(p, r*3.5, rl.White)
		} else if i == hover {
			softRing(p, r*3.3, 1.8, rl.Fade(rl.White, 0.8))
		}
		crowded := len(w.Stars) > 36 && u.zoom < 1.7 && (setup || st.Seen) // in the largest galaxies names come as one gets closer
		if known && !crowded || i == hover || st.Boss || i == u.pick {
			down := pickF32(st.Boss, 3.1, 2.3)
			if i == u.pick {
				down = 3.9
			}
			col := rl.Fade(lightText, pickF32(known, 0.95, 0.6))
			shadowText(faceBody, st.Name, int32(p.X)-faceWidth(faceBody, st.Name, text)/2, int32(p.Y+r*down+2*k), text, col)
		}
	}
	if !setup {
		a.drawTraveler(w, size)
	}
}

// starInk is a star's own light, by what its first planet is like: nothing but a hint.
func starInk(s *galaxy.Star) rl.Color {
	switch s.World.Home.Kind {
	case planetspec.Ice:
		return rl.NewColor(150, 205, 255, 255)
	case planetspec.Volcano:
		return rl.NewColor(255, 142, 84, 255)
	case planetspec.Desert:
		return rl.NewColor(255, 214, 130, 255)
	case planetspec.Barren, planetspec.Metal:
		return rl.NewColor(214, 220, 236, 255)
	}
	return rl.NewColor(255, 240, 196, 255)
}

// bracket draws four corners around c.
func bracket(c rl.Vector2, r float32, col rl.Color) {
	for _, d := range [][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		x, y := c.X+d[0]*r, c.Y+d[1]*r
		softLine([]rl.Vector2{{X: x - d[0]*r*0.5, Y: y}, {X: x, Y: y}, {X: x, Y: y - d[1]*r*0.5}}, 2.2, col, nil)
	}
}

// drawTraveler draws the player's sign where they are, or on the way.
func (a *App) drawTraveler(w *galaxy.War, size float32) {
	u := &a.galaxy.ui
	at, dir := u.star(w, w.At), rl.Vector2{Y: 1}
	lift := 30*size + 3*size*float32(math.Sin(u.time*2.2))
	if n := len(u.fly); n > 1 {
		i := min(int(u.flown), n-2)
		t := min(u.flown-float32(i), 1)
		t = t * t * (3 - 2*t)
		p, q := u.star(w, u.fly[i]), u.star(w, u.fly[i+1])
		at = rl.Vector2Lerp(p, q, t)
		dir = rl.Vector2Normalize(rl.Vector2Subtract(q, p))
		lift = 0
		tail := rl.Vector2Subtract(at, rl.Vector2Scale(dir, 60*size))
		softLine([]rl.Vector2{tail, at}, 9*size, rl.Fade(lightCol, 0.8), func(i int) float32 { return float32(i) })
	}
	c := a.sideColor(w.Side)
	at.Y -= lift
	side := rl.Vector2{X: -dir.Y, Y: dir.X}
	pt := func(f, s float32) rl.Vector2 {
		return rl.Vector2{X: at.X + (dir.X*f+side.X*s)*size, Y: at.Y + (dir.Y*f+side.Y*s)*size}
	}
	glowDot(at, 26*size, rl.Fade(c, 0.7))
	tip, l, back, r := pt(13, 0), pt(-9, 9), pt(-4, 0), pt(-9, -9)
	for _, t := range [][3]rl.Vector2{{tip, l, back}, {tip, back, r}} {
		fillTriangle(t[0], t[1], t[2], rl.White)
		fillTriangle(t[0], t[2], t[1], rl.White)
	}
	softLine([]rl.Vector2{tip, l, back, r, tip}, 2, c, nil)
}

// drawLeaders shows who is left, along the top.
func (a *App) drawLeaders(w *galaxy.War, sw, k float32) {
	size := max(int32(25*k), 14)
	x := sw - 44*k
	left := w.Left()
	for i := len(galaxy.Sides) - 1; i >= 0; i-- {
		if int8(i) == w.Side {
			continue
		}
		c, on := a.sideColor(int8(i)), slices.Contains(left, int8(i))
		name := galaxy.Sides[i].Name
		stars := 0
		for _, s := range w.Stars {
			if s.Side == int8(i) {
				stars++
			}
		}
		note := "fallen"
		if on {
			note = fmt.Sprint(stars)
		}
		tw := float32(faceWidth(faceBody, name, size)) + 12*k + float32(faceWidth(faceBody, note, size))
		bw := tw + 78*k
		x -= bw
		r := wRect{x, 42 * k, bw - 14*k, 50 * k}
		lightPlate(r.screen(), 9, 190, 90, false)
		p := rl.Vector2{X: r.X + 26*k, Y: r.Y + r.H/2}
		if on {
			glowDot(p, 20*k, rl.Fade(c, 0.6))
			softRing(p, 11*k, 2, c)
			fillCircle(p, 5*k, c)
		} else {
			drawTick(p, 11*k, lightCol)
		}
		ty := int32(r.Y + r.H/2 - float32(size)*0.48)
		faceText(faceBody, name, int32(r.X+48*k), ty, size, pickCol(on, lightText, lightDim))
		faceText(faceBody, note, int32(r.X+60*k)+faceWidth(faceBody, name, size), ty, size, lightDim)
	}
}

func pickCol(b bool, yes, no rl.Color) rl.Color {
	if b {
		return yes
	}
	return no
}

// ---------------------------------------------------------------- the star

// kindNames are what a planet is called after what it is like.
var kindNames = map[planetspec.Kind]string{
	planetspec.Lush: "Lush", planetspec.Earth: "Green", planetspec.Desert: "Desert", planetspec.Ocean: "Ocean", planetspec.Ice: "Ice",
	planetspec.Volcano: "Lava", planetspec.Metal: "Metal", planetspec.Barren: "Barren", planetspec.Gas: "Gas giant",
}

// drawStarPanel is what there is to know about the star that is picked.
func (a *App) drawStarPanel(w *galaxy.War, k float32) {
	u := &a.galaxy.ui
	r := u.panel
	drawMenuPanel(r)
	i := u.pick
	if i < 0 {
		i = w.At
	}
	s := &w.Stars[i]
	c := column{r.X + 30*k, r.Y + 26*k, r.W - 60*k, k}
	c.title(s.Name, 38)
	if s.Side != galaxy.Nobody {
		col := a.sideColor(s.Side)
		size := max(int32(26*k), 15)
		p := rl.Vector2{X: c.x + 9*k, Y: c.y + float32(size)*0.52}
		glowDot(p, 18*k, rl.Fade(col, 0.6))
		fillCircle(p, 6*k, col)
		who := "Held by " + galaxy.Sides[s.Side].Name
		if s.Boss {
			who = s.Foes[0].Name + " of " + galaxy.Sides[s.Side].Name
		}
		faceText(faceBody, who, int32(c.x+26*k), int32(c.y), size, lightText)
		c.y += float32(size) * 1.5
	}
	if !w.Near(i) {
		c.gap(8)
		c.text("Out of reach", 25, lightDim)
		return
	}
	if s.Side == galaxy.Nobody {
		c.text(pickS(s.Seen, "Yours", "Nobody here"), 26, pickCol(s.Seen, lightDim, lightText))
	}
	c.gap(14)
	a.drawWorlds(&c, s)
	if s.Side == galaxy.Nobody {
		return
	}
	c.gap(16)
	c.head(pickS(len(s.Foes) > 1, "Commanders", "Commander"))
	size := max(int32(25*k), 14)
	for _, f := range s.Foes {
		style := aiStyles[f.Style]
		faceText(faceBody, style.name, int32(c.x), int32(c.y), size, lightText)
		pay := fmt.Sprintf("%.2fx income", f.Income)
		faceText(faceBody, pay, int32(c.x+c.w)-faceWidth(faceBody, pay, size), int32(c.y), size, lightDim)
		c.y += float32(size) * 1.25
		if style.says != "" && len(s.Foes) < 3 {
			c.text(style.says, 22, lightDim)
		}
		c.gap(6)
	}
	if prize := w.Prizes[s.Side]; s.Boss {
		c.gap(10)
		c.head("With the leader")
		c.text(galaxy.Sides[s.Side].Name+" falls", 25, lightText)
		if l, ok := galaxy.LoadoutOf(prize); ok {
			c.text("A new start: "+l.Name, 25, betterCol)
		}
	}
}

// drawWorlds shows the planets of s in a row.
func (a *App) drawWorlds(c *column, s *galaxy.Star) {
	k := c.k
	n := s.World.Bodies()
	gap := min(c.w/float32(max(n, 4)), 104*k)
	big := 0.0
	for i := 1; i <= n; i++ {
		big = max(big, s.World.Body(i).Radius)
	}
	y := c.y + 42*k
	size := max(int32(20*k), 12)
	for i := 1; i <= n; i++ {
		b := s.World.Body(i)
		r := gap * 0.4 * float32(math.Sqrt(b.Radius/big))
		p := rl.Vector2{X: c.x + gap*(float32(i)-0.5), Y: y}
		key := worldKey{b.Kind, b.Seed, int32(max(r, 4))}
		t := cachedTexture(key, key.picture)
		drawScaled(t, rl.Vector2{X: p.X - float32(t.Width)/2, Y: p.Y - float32(t.Height)/2}, 1, rl.White)
		if n <= 5 {
			name := kindNames[b.Kind]
			faceText(faceBody, name, int32(p.X)-faceWidth(faceBody, name, size)/2, int32(y+48*k), size, lightDim)
		}
	}
	c.y = y + 74*k
}

// ---------------------------------------------------------------- technology

// drawPlaces draws the places for technology, what is in them, and what the war began
// with, which takes none.
func (a *App) drawPlaces(w *galaxy.War, k float32) {
	u := &a.galaxy.ui
	l, _ := galaxy.LoadoutOf(w.Loadout)
	size := max(int32(22*k), 13)
	y := int32(u.places[0].Y - 38*k)
	head := fmt.Sprintf("%s  %d/%d", "Technology", len(w.Techs), w.Places())
	faceText(faceWide, head, int32(u.places[0].X), y, max(int32(21*k), 12), lightCol)
	faceText(faceBody, l.Name+": "+l.Text, int32(u.places[0].X)+faceWidth(faceWide, head, max(int32(21*k), 12))+int32(30*k), y-int32(1*k), size, lightDim)
	tip := -1
	for i, r := range u.places {
		full := i < len(w.Techs)
		giving := u.want != "" && full
		hot := full && wHot(r) && (u.page != gpOffer || giving)
		on := giving && u.focus == i
		uiKey(r.screen(), keyState{hot: hot && giving, focus: on, off: !full})
		if !full {
			continue
		}
		c := rl.Vector2{X: r.X + r.W/2, Y: r.Y + r.H/2}
		if giving {
			pulse := float32(0.5 + 0.5*math.Sin(u.time*4))
			softRing(c, r.W*0.46, 1.6, rl.Fade(designBad, 0.3+0.5*pulse))
		}
		drawTechSign(w.Techs[i], c, r.W*0.3)
		if hot || on {
			tip = i
		}
	}
	if tip >= 0 {
		a.drawTechTip(w.Techs[tip], u.places[tip], k)
	}
}

// drawTechTip is a technology's name and what it does, over r.
func (a *App) drawTechTip(id string, r wRect, k float32) {
	t, _ := galaxy.TechOf(id)
	n, m := max(int32(25*k), 14), max(int32(22*k), 13)
	w := float32(max(faceWidth(faceWide, t.Name, n), faceWidth(faceBody, t.Text, m))) + 44*k
	h := 84 * k
	at := wRect{max(r.X, 20*k), r.Y - h - 46*k, w, h}
	lightPlate(at.screen(), 10, 244, 170, false)
	faceText(faceWide, t.Name, int32(at.X+22*k), int32(at.Y+14*k), n, lightText)
	faceText(faceBody, t.Text, int32(at.X+22*k), int32(at.Y+48*k), m, lightDim)
}

// drawTechOffer draws the cards to choose from.
func (a *App) drawTechOffer(w *galaxy.War, k float32) {
	u := &a.galaxy.ui
	mid := int32(u.area.X + u.area.W/2)
	head, y := "Choose a technology", u.cards[0].Y-64*k
	if u.want != "" {
		head = "Every place is full. Give one up below."
	}
	size := max(int32(34*k), 18)
	glowText(faceWide, head, mid-faceWidth(faceWide, head, size)/2, int32(y), size, lightText, rl.Fade(lightCol, 0.4), max(int32(8*k), 3))
	if n := len(w.Gained); n > 0 && w.Stars[w.At].Boss {
		l, _ := galaxy.LoadoutOf(w.Gained[n-1])
		textMid(faceBody, "For the next war: "+l.Name, mid, int32(y-44*k), max(int32(27*k), 15), betterCol)
	}
	step := min(float32(a.frameDt)*9, 1)
	if a.cfg.ScreenshotPath != "" {
		step = 1
	}
	for i, id := range w.Offer {
		r := u.cards[i]
		on := u.want == id || u.want == "" && (wHot(r) || u.focus == i)
		u.card[i] += (pickF32(on, 1, 0) - u.card[i]) * step
		fade := pickF32(u.want == "" || u.want == id, 1, 0.35)
		t, _ := galaxy.TechOf(id)
		drawMenuPanel(r)
		uiKey(r.screen(), keyState{hot: u.want == "" && wHot(r), on: u.want == id, focus: u.want == "" && u.focus == i})
		col := techColor(t)
		c := rl.Vector2{X: r.X + r.W/2, Y: r.Y + r.H*0.33}
		glowDot(c, (96+30*u.card[i])*k, rl.Fade(col, (0.2+0.22*u.card[i])*fade))
		drawTechSign(id, c, 62*k)
		n := max(int32(30*k), 16)
		for faceWidth(faceWide, t.Name, n) > int32(r.W-24*k) && n > 13 {
			n--
		}
		textMid(faceWide, t.Name, int32(c.X), int32(r.Y+r.H*0.63), n, rl.Fade(lightText, fade))
		m := max(int32(25*k), 14)
		for j, line := range wrapFace(faceBody, t.Text, m, int32(r.W-50*k)) {
			textMid(faceBody, line, int32(c.X), int32(r.Y+r.H*0.76)+int32(j)*m*13/10, m, rl.Fade(lightDim, fade))
		}
	}
}

// drawGalaxyOver is how the war ended.
func (a *App) drawGalaxyOver(w *galaxy.War, k float32) {
	u := &a.galaxy.ui
	mid, y := int32(u.area.X+u.area.W/2), u.area.Y+u.area.H*0.3
	head, col := "The war is won", lightCol
	if w.State == galaxy.Lost {
		head, col = "The war is lost", designBad
	}
	size := max(int32(72*k), 32)
	glowText(faceWide, head, mid-faceWidth(faceWide, head, size)/2, int32(y), size, rl.White, rl.Fade(col, 0.7), max(int32(18*k), 6))
	n := max(int32(29*k), 16)
	textMid(faceBody, fmt.Sprintf("%d battles won in %s", w.Battles, longTime(w.Ticks)), mid, int32(y+108*k), n, lightText)
	var names []string
	for _, id := range w.Gained {
		if l, ok := galaxy.LoadoutOf(id); ok {
			names = append(names, l.Name)
		}
	}
	if len(names) > 0 {
		textMid(faceBody, "For the next war: "+listed(names), mid, int32(y+156*k), n, betterCol)
	}
}

// ---------------------------------------------------------------- before a war

func (a *App) drawGalaxySetup(k float32) {
	g := &a.galaxy
	u := &g.ui
	drawMenuPanel(u.panel)
	size, small := max(int32(23*k), 13), max(int32(19*k), 11)
	for i, r := range u.rows {
		faceText(faceWide, r.title, int32(r.at[0].X), int32(r.y), max(int32(19*k), 12), lightCol)
		for j, at := range r.at {
			uiKey(at.screen(), keyState{hot: wHot(at), on: j == r.on, focus: j == r.on && u.focus == i})
			col := lightText
			if i == grSide {
				c := a.sideColor(int8(j))
				p := rl.Vector2{X: at.X + 20*k, Y: at.Y + at.H/2}
				glowDot(p, 18*k, rl.Fade(c, 0.7))
				fillCircle(p, 6.5*k, c)
			}
			y := at.Y + at.H/2 - float32(size)*0.48
			if r.notes != nil {
				y -= float32(small) * 0.5
				faceText(faceBody, r.notes[j], int32(at.X+at.W/2)-faceWidth(faceBody, r.notes[j], small)/2, int32(y+float32(size)*1.02), small, lightDim)
			}
			n := size
			for faceWidth(faceBody, r.names[j], n) > int32(at.W-8*k) && n > 10 {
				n--
			}
			faceText(faceBody, r.names[j], int32(at.X+at.W/2)-faceWidth(faceBody, r.names[j], n)/2+pick32(i == grSide, int32(9*k), 0), int32(y), n, col)
		}
	}
	faceText(faceWide, "Begin with", int32(u.kits[0].X), int32(u.kits[0].Y-28*k), max(int32(19*k), 12), lightCol)
	for i, r := range u.kits {
		l := galaxy.Loadouts[i]
		has := g.book.Has(l.ID)
		on := has && g.usual.Loadout == l.ID
		uiKey(r.screen(), keyState{hot: has && wHot(r), on: on, focus: on && u.focus == grKit, off: !has})
		c := rl.Vector2{X: r.X + r.H*0.5, Y: r.Y + r.H/2}
		x := int32(r.X + r.H*0.98)
		if !has {
			drawLock(c, r.H*0.22, rl.Fade(lightDim, 0.7))
			faceText(faceBody, "A leader holds it", x, int32(r.Y+r.H/2-float32(size)*0.48), size, rl.Fade(lightDim, 0.7))
			continue
		}
		drawTechSign(l.Techs[0], c, r.H*0.27)
		faceText(faceBody, l.Name, x, int32(r.Y+r.H*0.13), size, rl.White)
		for j, line := range wrapFace(faceBody, l.Text, small, int32(r.X+r.W)-x-int32(8*k)) {
			if j < 2 {
				faceText(faceBody, line, x, int32(r.Y+r.H*0.13)+size*11/10+int32(j)*small*11/10, small, lightDim)
			}
		}
	}
	if g.book.Wars > 0 {
		note := fmt.Sprintf("%d %s won", g.book.Wars, pickS(g.book.Wars == 1, "war", "wars"))
		faceText(faceBody, note, int32(u.panel.X+u.panel.W)-faceWidth(faceBody, note, size), int32(u.panel.Y-36*k), size, betterCol)
	}
}

func pick32(b bool, yes, no int32) int32 {
	if b {
		return yes
	}
	return no
}

// drawLock is a padlock, r large.
func drawLock(c rl.Vector2, r float32, col rl.Color) {
	p := func(x, y float32) rl.Vector2 { return rl.Vector2{X: c.X + x*r, Y: c.Y + y*r} }
	softLine([]rl.Vector2{p(-0.8, 0), p(0.8, 0), p(0.8, 1.1), p(-0.8, 1.1), p(-0.8, 0)}, 2, col, nil)
	arc := []rl.Vector2{p(-0.5, 0)}
	for i := range 9 {
		s, o := math.Sincos(math.Pi * float64(i) / 8)
		arc = append(arc, p(-0.5*float32(o), -0.45-0.5*float32(s)))
	}
	softLine(append(arc, p(0.5, 0)), 2, col, nil)
}
