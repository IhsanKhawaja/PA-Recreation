package client

import (
	"fmt"
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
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

// labDiff is how different a and b are to somebody with this vision (CIE76).
func labDiff(a, b rl.Color, vision string) float64 {
	p, q := labOf(a, colorVision[vision]), labOf(b, colorVision[vision])
	return math.Sqrt((p[0]-q[0])*(p[0]-q[0]) + (p[1]-q[1])*(p[1]-q[1]) + (p[2]-q[2])*(p[2]-q[2]))
}

// closest is the two colors of cs that differ least, and by how much.
func closest(cs []rl.Color, vision string) (best float64, a, b int) {
	best = math.Inf(1)
	for i := range cs {
		for j := range i {
			if d := labDiff(cs[i], cs[j], vision); d < best {
				best, a, b = d, j, i
			}
		}
	}
	return best, a, b
}

// Any two of the eight players' colors differ, in the clear set also for people
// with red-green color blindness, and none looks like what nobody owns.
func TestPlayerColorsTellApart(t *testing.T) {
	for _, set := range playerColorSets {
		if cs := teamColorSet(set); len(cs) != numOwners {
			t.Fatalf("%s: %d colors, want %d", set, len(cs), numOwners)
		}
	}
	for vision := range colorVision {
		cs := teamColorSet(playerColorsClear)
		if d, a, b := closest(cs, vision); d < 8 {
			t.Errorf("%s vision: the clear colors %d and %d are only %.0f apart", vision, a, b, d)
		}
		cs = cs[:9]
		if d, a, b := closest(cs[1:], vision); d < 30 {
			t.Errorf("%s vision: the clear colors of players %d and %d are only %.0f apart", vision, a+1, b+1, d)
		}
		if d, _, b := closest(cs, vision); d < 24 {
			t.Errorf("%s vision: the clear color of player %d is only %.0f from neutral", vision, b, d)
		}
	}
	if d, a, b := closest(teamColorSet(playerColorsStandard)[:9], "full"); d < 40 { // 0 is neutral
		t.Errorf("the standard colors %d and %d are only %.0f apart", a, b, d)
	}
	if d, a, b := closest(teamColorSet(playerColorsStandard)[:13], "full"); d < 28 {
		t.Errorf("with twelve players the standard colors %d and %d are only %.0f apart", a, b, d)
	}
	if d, a, b := closest(teamColorSet(playerColorsStandard), "full"); d < 20 {
		t.Errorf("the standard colors %d and %d are only %.0f apart", a, b, d)
	}
	if d, _, _ := closest(teamColorSet(playerColorsStandard)[1:9], "deutan"); d > 25 {
		t.Errorf("the standard colors are %.0f apart with deutan vision: the second set may not be needed any more", d)
	}
}

// The 2D icons have a darker white.
func TestIconTintsTellApart(t *testing.T) {
	defer func(cs []rl.Color) { teamColors = cs }(teamColors)
	teamColors = teamColorSet(playerColorsClear)
	var cs []rl.Color
	for p := range protocol.PlayerID(MaxSlots) {
		cs = append(cs, iconTint(p+1))
	}
	for vision := range colorVision {
		if d, a, b := closest(cs[:8], vision); d < 20 {
			t.Errorf("%s vision: the icons of players %d and %d are only %.0f apart", vision, a+1, b+1, d)
		}
		if d, a, b := closest(cs, vision); d < 8 {
			t.Errorf("%s vision: the icons of players %d and %d of many are only %.0f apart", vision, a+1, b+1, d)
		}
	}
}

// The unit shader has room for every player's color.
func TestUnitShaderKnowsEveryColor(t *testing.T) {
	if want := fmt.Sprintf("uniform vec3 teams[%d];", numOwners); !strings.Contains(lookUnitVS, want) {
		t.Errorf("the unit shader has no %q", want)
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
	if act := press(wkEnter); act != maWar {
		t.Errorf("second button: %v, want War", act)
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
