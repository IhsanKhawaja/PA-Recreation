package client

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// How a person with full red-green color blindness sees linear RGB (Machado,
// Oliveira and Fernandes 2009, severity 1).
var colorVision = map[string][3][3]float64{
	"full":   {{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
	"protan": {{0.152286, 1.052583, -0.204868}, {0.114503, 0.786281, 0.099216}, {-0.003882, -0.048116, 1.051998}},
	"deutan": {{0.367322, 0.860646, -0.227968}, {0.280085, 0.672501, 0.047413}, {-0.011820, 0.042940, 0.968881}},
}

// labOf is c in CIE Lab as seen with m.
func labOf(c rl.Color, m [3][3]float64) [3]float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	in := [3]float64{lin(c.R), lin(c.G), lin(c.B)}
	var r [3]float64
	for i := range r {
		r[i] = min(max(m[i][0]*in[0]+m[i][1]*in[1]+m[i][2]*in[2], 0), 1)
	}
	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116
	}
	x := f((0.4124*r[0] + 0.3576*r[1] + 0.1805*r[2]) / 0.95047)
	y := f(0.2126*r[0] + 0.7152*r[1] + 0.0722*r[2])
	z := f((0.0193*r[0] + 0.1192*r[1] + 0.9505*r[2]) / 1.08883)
	return [3]float64{116*y - 16, 500 * (x - y), 200 * (y - z)}
}

// closest is the smallest difference between two players' colors (CIE76).
func closest(set string, vision string) float64 {
	cs, best := teamColorSet(set)[1:], math.Inf(1)
	for i := range cs {
		for j := range i {
			a, b := labOf(cs[i], colorVision[vision]), labOf(cs[j], colorVision[vision])
			best = min(best, math.Sqrt((a[0]-b[0])*(a[0]-b[0])+(a[1]-b[1])*(a[1]-b[1])+(a[2]-b[2])*(a[2]-b[2])))
		}
	}
	return best
}

func TestPlayerColorsTellApart(t *testing.T) {
	for vision := range colorVision {
		if d := closest(playerColorsClear, vision); d < 30 {
			t.Errorf("%s vision: two of the clear colors are only %.0f apart", vision, d)
		}
	}
	if d := closest(playerColorsStandard, "deutan"); d > 25 {
		t.Errorf("the standard colors are %.0f apart with deutan vision: the second set may not be needed any more", d)
	}
}

func TestPlayerColorsSetting(t *testing.T) {
	s := DefaultSettings()
	s.Gameplay.PlayerColors = "" // a settings file from before
	if s.normalize(); s.Gameplay.PlayerColors != playerColorsStandard {
		t.Errorf("got %q", s.Gameplay.PlayerColors)
	}
	s.Gameplay.PlayerColors = playerColorsClear
	if s.normalize(); s.Gameplay.PlayerColors != playerColorsClear {
		t.Errorf("got %q", s.Gameplay.PlayerColors)
	}
}

func TestMainMenuKeys(t *testing.T) {
	m := newMainMenu(true, "")
	press := func(k wKey) menuAction { return m.mainKeys(wInput{Keys: []wKey{k}}) }
	if act := press(wkEnter); act != maNone {
		t.Errorf("Enter with no button chosen: %v", act)
	}
	press(wkDown)
	if act := press(wkEnter); act != maPlay {
		t.Errorf("first button: %v, want Play", act)
	}
	press(wkTab)
	if act := press(wkEnter); act != maOnline {
		t.Errorf("second button: %v, want Multiplayer", act)
	}
	press(wkUp)
	press(wkBackTab)
	if act := press(wkEnter); act != maQuit {
		t.Errorf("up from the top: %v, want Quit", act)
	}
	m.mainKeys(wInput{Pressed: true})
	if act := press(wkEnter); act != maNone {
		t.Errorf("Enter after a mouse click: %v, want nothing", act)
	}
}
