package client

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
)

// The signs of the galactic war's technologies: lines of light, like the upgrades' of the
// seven matches, some of which they share.

// techColor is the color of t's sign.
func techColor(t galaxy.Tech) rl.Color {
	if t.Opens || t.ID == galaxy.Bank || t.ID == galaxy.Ally {
		return lightCol
	}
	return betterCol
}

// likeUpgrade are the technologies with the sign of an upgrade of the seven matches.
var likeUpgrade = map[string]string{
	"aircraft": "wings", "hands": "hands", "vanguard": "vanguard", "barrels": "barrels", "vehicles": "treads", "drills": "drills",
	"ally": "ally", "crash": "crash", "stores": "stores", "titans": "yards", "silos": "warheads",
}

// techSigns are the technologies that have another one's sign, with what gets better in
// a corner.
var techSigns = map[string][2]string{
	"yards": {"titans", "cheap"}, "warheads": {"silos", "cheap"}, "satellites": {"orbit", "armor"},
	"masonry": {"towers", "cheap"}, "thrift": {"drills", "cheap"}, "foundry": {"guns", "cheap"}, "shells": {"guns", "arms"},
	"stride": {"star", "engines"},
}

// drawTechSign draws technology id's sign around c, r large.
func drawTechSign(id string, c rl.Vector2, r float32) {
	t, _ := galaxy.TechOf(id)
	col := techColor(t)
	if kind, how, ok := strings.Cut(id, "-"); ok { // better units: the kind, and how in a corner
		at := rl.Vector2{X: c.X - r*0.16, Y: c.Y - r*0.12}
		drawSign(kind, at, r*0.78, col)
		at = rl.Vector2{X: c.X + r*0.72, Y: c.Y + r*0.62}
		drawSign(how, at, r*0.36, rl.White)
		return
	}
	if kind, ok := strings.CutSuffix(id, "2"); ok { // all of a kind: with a star
		drawSign(kind, rl.Vector2{X: c.X - r*0.12, Y: c.Y}, r*0.86, col)
		drawSign("star", rl.Vector2{X: c.X + r*0.78, Y: c.Y - r*0.6}, r*0.3, rl.White)
		return
	}
	if of, ok := techSigns[id]; ok {
		drawSign(of[0], rl.Vector2{X: c.X - r*0.16, Y: c.Y - r*0.1}, r*0.8, col)
		drawSign(of[1], rl.Vector2{X: c.X + r*0.72, Y: c.Y + r*0.62}, r*0.36, rl.White)
		return
	}
	drawSign(id, c, r, col)
}

// drawSign draws one plain sign.
func drawSign(id string, c rl.Vector2, r float32, col rl.Color) {
	if up, ok := likeUpgrade[id]; ok {
		drawUpgradeSign(up, c, r, col)
		return
	}
	wide := max(min(r*0.085, 3.2), 1.6)
	p := func(x, y float32) rl.Vector2 { return rl.Vector2{X: c.X + x*r, Y: c.Y + y*r} }
	line := func(pts ...rl.Vector2) { softLine(pts, wide, col, nil) }
	ring := func(x, y, s float32) { softRing(p(x, y), s*r, wide*0.85, col) }
	switch id {
	case "bots": // a walker from the front
		line(p(-0.42, -0.75), p(0.42, -0.75), p(0.55, -0.1), p(-0.55, -0.1), p(-0.42, -0.75))
		line(p(-0.3, -0.1), p(-0.55, 0.35), p(-0.38, 0.8), p(-0.7, 0.8))
		line(p(0.3, -0.1), p(0.55, 0.35), p(0.38, 0.8), p(0.7, 0.8))
		line(p(-0.55, -0.45), p(-0.95, -0.15))
		line(p(0.55, -0.45), p(0.95, -0.15))
	case "ships": // a hull on the water
		line(p(-0.85, 0.1), p(0.9, 0.1), p(0.6, 0.55), p(-0.6, 0.55), p(-0.85, 0.1))
		line(p(-0.35, 0.1), p(-0.25, -0.35), p(0.25, -0.35), p(0.35, 0.1))
		line(p(0, -0.35), p(0, -0.8))
		line(p(-0.95, 0.85), p(-0.5, 0.75), p(0, 0.85), p(0.5, 0.75), p(0.95, 0.85))
	case "orbit": // something around a planet
		ring(0, 0, 0.42)
		pts := make([]rl.Vector2, 41)
		for i := range pts {
			s, o := math.Sincos(2 * math.Pi * float64(i) / 40)
			x, y := float32(o)*0.98, float32(s)*0.34
			pts[i] = p(x*0.9+y*0.42, y*0.9-x*0.42)
		}
		line(pts...)
		fillCircle(p(0.86, -0.42), r*0.13, col)
	case "guns": // a shell's way
		pts := make([]rl.Vector2, 15)
		for i := range pts {
			x := float32(i)/14*1.5 - 0.6
			pts[i] = p(x, -0.75+1.55*(x-0.15)*(x-0.15)/0.5625)
		}
		line(pts...)
		line(p(-0.95, 0.75), p(-0.3, 0.75))
		line(p(-0.75, 0.75), p(-0.45, 0.1))
		ring(0.9, 0.75, 0.16)
	case "towers", "walls": // battlements
		line(p(-0.75, 0.8), p(-0.75, -0.6), p(-0.4, -0.6), p(-0.4, -0.25), p(-0.18, -0.25), p(-0.18, -0.6), p(0.18, -0.6), p(0.18, -0.25), p(0.4, -0.25), p(0.4, -0.6), p(0.75, -0.6), p(0.75, 0.8), p(-0.75, 0.8))
		if id == "towers" {
			line(p(-0.22, 0.8), p(-0.22, 0.25), p(0.22, 0.25), p(0.22, 0.8))
		} else {
			line(p(-0.75, 0.25), p(0.75, 0.25))
			line(p(0, -0.25), p(0, 0.25))
			line(p(-0.35, 0.25), p(-0.35, 0.8))
			line(p(0.35, 0.25), p(0.35, 0.8))
		}
	case "plants": // a bolt
		line(p(0.2, -0.95), p(-0.5, 0.12), p(-0.02, 0.12), p(-0.2, 0.95), p(0.5, -0.12), p(0.02, -0.12), p(0.2, -0.95))
	case "hull": // a shield with a star
		drawUpgradeSign("armor", c, r, col)
		drawSign("star", p(0, -0.05), r*0.36, col)
	case "cannon": // a star that shoots
		drawSign("star", p(-0.35, 0.1), r*0.52, col)
		line(p(0.25, -0.2), p(0.9, -0.5))
		line(p(0.3, 0.1), p(0.95, 0.1))
		line(p(0.25, 0.4), p(0.9, 0.7))
	case galaxy.Bank: // a place more
		line(p(-0.8, -0.8), p(0.8, -0.8), p(0.8, 0.8), p(-0.8, 0.8), p(-0.8, -0.8))
		line(p(-0.38, 0), p(0.38, 0))
		line(p(0, -0.38), p(0, 0.38))
	case "star":
		pts := make([]rl.Vector2, 11)
		for i := range pts {
			s, o := math.Sincos(math.Pi * float64(i) / 5)
			d := float32(1)
			if i%2 == 1 {
				d = 0.44
			}
			pts[i] = p(float32(s)*d, -float32(o)*d)
		}
		line(pts...)
	case "armor":
		drawUpgradeSign("armor", c, r, col)
	case "arms": // a hit
		for i := range 8 {
			s, o := math.Sincos(math.Pi * float64(i) / 4)
			in, out := float32(0.35), float32(1)
			if i%2 == 1 {
				out = 0.7
			}
			line(p(float32(o)*in, float32(s)*in), p(float32(o)*out, float32(s)*out))
		}
	case "engines":
		for _, x := range []float32{-0.75, 0} {
			line(p(x, -0.7), p(x+0.65, 0), p(x, 0.7))
		}
	case "cheap": // less
		ring(0, 0, 0.95)
		line(p(-0.45, 0), p(0.45, 0))
	}
}

// demoGalaxy opens the screen for a picture (Config.DemoMenu): "galaxy-new" (before a war),
// "galaxy" (after some stars), "galaxy-offer", "galaxy-full" (with a place to be given up),
// "galaxy-won", "galaxy-lost" or "galaxy-uber", the largest.
func (a *App) demoGalaxy(demo string) {
	how, ok := strings.CutPrefix(demo, "galaxy")
	if !ok {
		return
	}
	g := &a.galaxy
	g.read, g.book = true, galaxy.NewBook()
	g.usual = galaxy.Plan{Seed: 4, Level: galaxy.Usual, Loadout: "armor"}
	if how == "-uber" {
		g.usual = galaxy.Plan{Seed: 11, Size: 4, Level: 3, Side: 2, Loadout: "armor"}
	}
	if how == "-new" {
		g.book.Open, g.book.Wars = append(g.book.Open, "infantry", "siege", "general"), 1
		a.openGalaxy()
		return
	}
	w := galaxy.Begin(g.usual, g.book.Open, galaxyDay)
	g.book.War = w
	end := map[string]int{"": 7, "-uber": 26, "-offer": 4, "-full": 9, "-won": 400, "-lost": 9}[how]
	for n := 0; n < 400 && w.State == galaxy.Going; n++ {
		if len(w.Offer) > 0 {
			if how == "-offer" && w.Battles >= end || how == "-full" && len(w.Techs) >= w.Places() && w.Full(w.Offer[0]) {
				break
			}
			w.Take(w.Offer[n%len(w.Offer)], n%max(len(w.Techs), 1))
			continue
		}
		if how != "-offer" && how != "-full" && w.Battles >= end {
			if how != "-lost" {
				break
			}
		}
		i := firstWay(w)
		if b, held := w.Battle(i); held {
			g.book.End(b, how != "-lost" || w.Battles < end, uint64(13000+3100*(n%5)))
		} else {
			w.Go(i)
		}
	}
	a.openGalaxy()
	if how == "-full" {
		g.ui.want = w.Offer[0]
	}
}
