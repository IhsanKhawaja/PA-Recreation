package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The shade is dark under a group's text and gone at the edge of its picture, and
// its lines are light.
func TestGlassPicture(t *testing.T) {
	g := glass{w: 200, h: 100, soft: 30, inset: 15, fill: 206, tint: glassInk}
	m := g.picture()
	at := func(x, y int) (light, alpha int) {
		c := m.RGBAAt(x+int(g.pad()), y+int(g.pad()))
		return int(max(c.R, c.G, c.B)), int(c.A)
	}
	if l, a := at(100, 50); a < 200 || l > 20 {
		t.Errorf("the middle is %d dark and %d light", a, l)
	}
	for _, p := range [][2]int{{-30, 50}, {-30, -30}, {100, 129}, {229, 129}} {
		if _, a := at(p[0], p[1]); a > 6 {
			t.Errorf("there is an edge at %v: %d", p, a)
		}
	}
	g.lines, g.light, g.thick, g.arm = lineUnder|lineCorners, visorIce, 1.5, 12
	m = g.picture()
	for _, p := range [][2]int{{100, 100}, {0, 6}, {6, 0}, {199, 94}} {
		if l, a := at(p[0], p[1]); l < 120 || a < 120 {
			t.Errorf("no line at %v: %d light, alpha %d", p, l, a)
		}
	}
	if l, _ := at(100, 0); l > 30 {
		t.Errorf("a line over the top that wasn't asked for: %d", l)
	}
}

// luminance is how bright a color of 0..255 is, 0..1, as the web's guidelines have it.
func luminance(r, g, b float64) float64 {
	f := func(v float64) float64 {
		if v /= 255; v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*f(r) + 0.7152*f(g) + 0.0722*f(b)
}

// Text can be read on the shade whatever is behind it, also on sunlit snow: the
// contrast of the web's guidelines (4.5 to 1) for every color it is written in.
func TestVisorTextOnSnow(t *testing.T) {
	const fill = 206.0 / 255 // visorShade, the lightest that text stands on
	back := func(i int) float64 { return 255*(1-fill) + float64(glassInk[i])*fill }
	behind := luminance(back(0), back(1), back(2))
	for name, c := range map[string]rl.Color{"text": visorText, "dim": visorDim, "warm": visorWarm, "warn": visorWarn, "good": visorGood, "metal": metalPaint, "energy": energyHue} {
		if k := (luminance(float64(c.R), float64(c.G), float64(c.B)) + 0.05) / (behind + 0.05); k < 4.5 {
			t.Errorf("%s: contrast %.1f on snow", name, k)
		}
	}
}
