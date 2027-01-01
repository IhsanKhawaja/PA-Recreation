package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The asteroid belt in the system creator: a page of its own for what it is, and its band on
// the map, which is taken in and out with the mouse like a planet.

// isBelt reports whether s is about the belt.
func (s *designSlider) isBelt() bool { return s.tab == tabBelt }

// beltGet is the belt's number behind slider i.
func beltGet(b *planetspec.Belt, i int) float64 {
	switch i {
	case slBeltCount:
		return float64(b.Count)
	case slBeltOrbit:
		return b.Orbit
	case slBeltFirst:
		return float64(b.First)
	case slBeltEvery:
		return float64(b.Every)
	case slBeltSize:
		return b.Radius
	}
	return float64(b.Engines)
}

// beltChange is sys with v for it. The first asteroid brings the usual belt with it, and with
// the last one it is gone.
func beltChange(sys planetspec.System, i int, v float64) planetspec.System {
	b := &sys.Belt
	n := int(math.Round(v))
	switch i {
	case slBeltCount:
		switch {
		case n == 0:
			*b = planetspec.Belt{}
		case b.Count == 0:
			sys.AddBelt(n, sys.Home.Seed)
		default:
			b.Count = n
		}
	case slBeltOrbit:
		return sys.BeltAt(v)
	case slBeltFirst:
		b.First = n
	case slBeltEvery:
		b.Every = n
	case slBeltSize:
		b.Radius = v
	default:
		b.Engines = n
	}
	return sys
}

// beltAbout says when its asteroids come.
func beltAbout(b *planetspec.Belt) string {
	switch b.Count {
	case 0:
		return "No asteroid belt"
	case 1:
		return "One asteroid, after " + meetClock(20*b.First)
	}
	return fmt.Sprintf("%d asteroids, the last one after %s", b.Count, meetClock(20*b.Comes(b.Count-1)))
}

// onBelt reports whether p is on the belt's band, and not over a planet.
func (c *chart) onBelt(s *planetspec.System, p place2) bool {
	return s.Belt.Count > 0 && c.over == 0 && math.Abs(p.to(place2{})-s.Belt.Orbit)*c.scale < math.Max(beltHalf*c.scale, 7)
}

// drawBelt draws the belt's band on the map, brighter with on.
func (c *chart) drawBelt(s *planetspec.System, on bool) {
	b := s.Belt
	if b.Count == 0 {
		return
	}
	mid, half := b.Orbit*c.scale, math.Max(beltHalf*c.scale, 5)
	k := float32(0.75)
	if on {
		k = 1
	}
	in := c.area.grown(60)
	flat := func(r, t float64) (rl.Vector2, bool) {
		sin, cos := math.Sincos(t)
		p := c.toScreen(place2{r * cos / c.scale, r * sin / c.scale})
		return p, in.contains(p.X, p.Y)
	}
	if mid < 1500 {
		softRing(c.toScreen(place2{}), float32(mid), float32(2.6*half), rl.Fade(mapStone, 0.10*k))
	}
	n := int(mathx.Clamp(mid/3, 64, 1440))
	pts := make([]rl.Vector2, 0, n+1)
	flush := func() {
		if len(pts) > 1 {
			softLine(pts, float32(2.6*half), rl.Fade(mapStone, 0.10*k), nil)
		}
		pts = pts[:0]
	}
	for i := 0; i <= n && mid >= 1500; i++ {
		p, ok := flat(mid, 2*math.Pi*float64(i)/float64(n))
		if !ok {
			flush()
			continue
		}
		pts = append(pts, p)
	}
	flush()
	stones := int32(mathx.Clamp(2.2*mid, 200, 2600))
	for i := range stones {
		off := hash1(i, 32) + hash1(i, 33) - 1
		p, ok := flat(mid+half*off, 2*math.Pi*(float64(i)+0.8*hash1(i, 31))/float64(stones))
		if !ok {
			continue
		}
		size := (1 + 2*float32(math.Pow(hash1(i, 34), 4))) * float32(math.Min(1+half/40, 3))
		fillRect(rl.NewRectangle(p.X-size/2, p.Y-size/2, size, size), rl.Fade(mapStone, k*float32(0.35+0.55*hash1(i, 35))))
	}
}

// drawBand draws the belt on the small map of the orbits: r from mid, half to each side.
func drawBand(mid rl.Vector2, r, half float32) {
	softRing(mid, r, 2.2*half, rl.Fade(mapStone, 0.13))
	n := int32(mathx.Clamp(float64(2.4*r), 90, 700))
	for i := range n {
		s, c := math.Sincos(2 * math.Pi * (float64(i) + 0.8*hash1(i, 31)) / float64(n))
		far := float64(r) + float64(half)*(hash1(i, 32)+hash1(i, 33)-1)
		k := 1 + 1.6*float32(math.Pow(hash1(i, 34), 3))
		fillRect(rl.NewRectangle(mid.X+float32(far*c)-k/2, mid.Y+float32(far*s)-k/2, k, k), rl.Fade(mapStone, float32(0.4+0.5*hash1(i, 35))))
	}
}

// withBelt is text about the planets of s, for a list, with the belt if there is one.
func withBelt(s *planetspec.System, text string) string {
	if s.Belt.Is() {
		text += ", belt"
	}
	return text
}
