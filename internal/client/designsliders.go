package client

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// What can be chosen for a planet in the designer (designer.go): its type, and
// the numbers behind the sliders, a page of them at a time.

// designTab is one of the pages.
type designTab int

const (
	tabOrbit designTab = iota // the whole system, with the map (systemchart.go) in place of the planet
	tabLand
	tabHills
	tabClimate
	tabMetal
	tabPlace
	numDesignTabs

	tabBelt = numDesignTabs // in place of the pages while the asteroid belt is picked: it has no button
)

func (t designTab) String() string {
	return [...]string{"System", "Land", "Hills", "Climate", "Metal", "Place", "Belt"}[t]
}

// tabShown reports whether page t has anything for the body shown.
func (d *designer) tabShown(t designTab) bool {
	return t != tabHills && t != tabMetal && t != tabPlace || !d.spec().Kind.Gas()
}

// designKinds are the types in the order of the list, the one nobody can land on last.
var designKinds = []planetspec.Kind{planetspec.Earth, planetspec.Ocean, planetspec.Lush, planetspec.Desert, planetspec.Ice, planetspec.Volcano, planetspec.Barren, planetspec.Metal, planetspec.Gas}

// kindTitles are the types' names on the screen.
var kindTitles = map[planetspec.Kind]string{
	planetspec.Earth: "Earth", planetspec.Ocean: "Water world", planetspec.Lush: "Lush forest", planetspec.Desert: "Desert", planetspec.Ice: "Ice world",
	planetspec.Volcano: "Volcano", planetspec.Barren: "Moon", planetspec.Metal: "Metal planet", planetspec.Gas: "Gas giant",
}

// designSlider is one number of a planet. What stands beside it is the number
// times unit plus zero, with sign after it.
type designSlider struct {
	label      string
	tab        designTab
	r          planetspec.Range // limits works out the others
	step       float64
	unit, zero float64
	sign       string
	at         func(*planetspec.Spec) *float64 // nil for Metal spots, which isn't one
	skip       []planetspec.Kind               // the types it says nothing about
	clock      bool                            // seconds, shown as minutes and seconds
}

// numSliders is how many designSliders there are.
const numSliders = 28

// A knob is shown as 0 to 100%, with the usual planet in the middle.
var designSliders = [numSliders]designSlider{
	{label: "Size", tab: tabLand, step: 50, unit: 1, at: func(s *planetspec.Spec) *float64 { return &s.Radius }},
	{label: "Mountains", tab: tabLand, r: planetspec.ReliefRange, step: 0.01, unit: 100, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Relief }, skip: noGround},
	{label: "Number of continents", tab: tabLand, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Scale }, skip: noGround},

	{label: "Roughness", tab: tabHills, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Rough }, skip: noGround},
	{label: "Plateaus", tab: tabHills, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Plateaus }, skip: noGround},
	{label: "Ravines", tab: tabHills, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Ravines }, skip: noGround},
	{label: "Craters", tab: tabHills, r: planetspec.CraterRange, step: 0.05, unit: 100, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Craters }, skip: noGround},

	{label: "Metal spots", tab: tabMetal, step: 2, unit: 1, skip: noGround},
	{label: "Metal in clusters", tab: tabMetal, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Clumps }, skip: noGround},
	{label: "Starts shown for", tab: tabMetal, step: 1, unit: 1, sign: " players", skip: noGround},

	{label: "Water", tab: tabClimate, r: planetspec.WaterRange, step: 0.05, unit: 100, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Water }, skip: noGround},
	{label: "Depth", tab: tabClimate, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Depth }, skip: []planetspec.Kind{planetspec.Gas, planetspec.Volcano}},
	{label: "Warmth", tab: tabClimate, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Heat }, skip: []planetspec.Kind{planetspec.Barren, planetspec.Metal, planetspec.Volcano}},
	{label: "Rain", tab: tabClimate, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Wet }, skip: []planetspec.Kind{planetspec.Barren, planetspec.Metal, planetspec.Volcano, planetspec.Gas}},
	{label: "Trees and rocks", tab: tabClimate, r: planetspec.KnobRange, step: 0.1, unit: 50, zero: 50, sign: "%", at: func(s *planetspec.Spec) *float64 { return &s.Knobs.Trees }, skip: []planetspec.Kind{planetspec.Metal, planetspec.Gas}},

	{label: "Distance", tab: tabOrbit, step: 250, unit: 1},
	{label: "Angle", tab: tabOrbit, r: planetspec.AngleRange, step: 5, unit: 1, sign: "\u00b0"},
	{label: "Tilt of the orbit", tab: tabOrbit, r: planetspec.TiltRange, step: 5, unit: 1, sign: "\u00b0", at: func(s *planetspec.Spec) *float64 { return &s.Tilt }},

	{label: "Size", tab: tabPlace, step: 5, unit: 1, skip: noGround},
	{label: "Height", tab: tabPlace, step: 0.05, unit: 100, sign: "%", skip: noGround},

	{label: "Engines", tab: tabOrbit, r: planetspec.Range{Max: planetspec.EngineRange.Max}, step: 1, unit: 1, skip: noGround},

	{label: "Asteroids", tab: tabBelt, r: planetspec.Range{Min: 1, Max: planetspec.MaxAsteroids}, step: 1, unit: 1},
	{label: "First one after", tab: tabBelt, r: planetspec.BeltFirstRange, step: 30, unit: 1, clock: true},
	{label: "Then one every", tab: tabBelt, r: planetspec.BeltEveryRange, step: 15, unit: 1, clock: true},
	{label: "Size", tab: tabBelt, r: planetspec.AsteroidRange, step: 10, unit: 1},
	{label: "Metal spots", tab: tabBelt, r: planetspec.AsteroidMetal, step: 1, unit: 1},
	{label: "Engines", tab: tabBelt, r: planetspec.EngineRange, step: 1, unit: 1},
	{label: "Distance", tab: tabBelt, r: planetspec.BeltOrbitRange, step: 250, unit: 1},
}

var noGround = []planetspec.Kind{planetspec.Gas}

// Places in designSliders of those that are special.
const (
	slSize       = 0
	slMetal      = 7
	slPlayers    = 9 // for how many the starts are shown
	slWater      = 10
	slHeat       = 12
	slOrbit      = 15
	slAngle      = 16
	slBrushSize  = 18 // of what is placed next, or of what is picked (designplace.go)
	slBrushLevel = 19
	slEngines    = 20 // how many Planet Engines it takes to move it, 0 = nothing does
	slBeltCount  = 21 // of the asteroid belt, from here to slBeltOrbit (designbelt.go)
	slBeltFirst  = 22
	slBeltEvery  = 23
	slBeltSize   = 24
	slBeltMetal  = 25
	slBeltEngine = 26
	slBeltOrbit  = 27
	sunStep      = 500 // Distance's step around the sun
	fineness     = 1000
)

func (s *designSlider) is(i int) bool { return s == &designSliders[i] }

// on reports whether it is there for planets of kind k.
func (s *designSlider) on(k planetspec.Kind) bool {
	for _, x := range s.skip {
		if x == k {
			return false
		}
	}
	return true
}

// title is its label for the body that d shows.
func (s *designSlider) title(d *designer) string {
	switch k := d.spec().Kind; {
	case s.is(slBrushLevel):
		return d.levelTitle()
	case s.is(slWater) && k == planetspec.Volcano:
		return "Lava"
	case s.is(slHeat) && k.Gas():
		return "Color"
	}
	return s.label
}

// limits is what it can be for the body that d shows.
func (s *designSlider) limits(d *designer) planetspec.Range {
	b, home := d.spec(), d.body == 0
	switch {
	case s.is(slSize) && b.Kind.Gas():
		return planetspec.GasRadiusRange
	case s.is(slSize) && home:
		return planetspec.RadiusRange
	case s.is(slSize):
		return planetspec.MoonRadiusRange
	case s.is(slMetal) && home:
		return planetspec.MetalRange
	case s.is(slMetal):
		return planetspec.MoonMetalRange
	case s.is(slOrbit):
		return d.sys.OrbitRangeOf(d.body + 1)
	case s.is(slBrushSize):
		return d.held().Sizes()
	case s.is(slBrushLevel):
		return sliderRange(d.held())
	case s.is(slPlayers):
		return planetspec.Range{Min: 2, Max: planetspec.MostStarts}
	}
	return s.r
}

// get is the number of the body that d shows.
func (s *designSlider) get(d *designer) float64 {
	switch {
	case s.is(slMetal):
		return float64(d.spec().Metal)
	case s.is(slOrbit):
		return d.sys.OrbitOf(d.body + 1)
	case s.is(slBrushSize):
		return d.brushSize()
	case s.is(slBrushLevel):
		return d.brushLevel()
	case s.is(slPlayers):
		return float64(d.players)
	case s.is(slAngle):
		return d.map2.angleOf(&d.sys, d.body+1)
	case s.is(slEngines):
		return float64(d.spec().Engines)
	case s.tab == tabBelt:
		return s.ofBelt(&d.sys.Belt)
	}
	return *s.at(d.spec())
}

// stepOf is how far one step goes for the body that d shows.
func (s *designSlider) stepOf(d *designer) float64 {
	if s.is(slOrbit) && d.sys.Parent(d.body+1) == 0 {
		return sunStep
	}
	return s.step
}

// change is sys with v for body. A larger planet, or one elsewhere, pushes the
// others out of its way, so that nothing ever collides.
func (s *designSlider) change(sys planetspec.System, body int, v float64) planetspec.System {
	v = math.Round(v*fineness) / fineness
	b := sys.Body(body + 1)
	switch {
	case s.tab == tabBelt:
		return s.changeBelt(sys, v)
	case s.is(slEngines):
		b.Engines = int(math.Round(v))
	case s.is(slMetal):
		b.Metal = int(math.Round(v))
	case s.is(slOrbit):
		if b.Orbit = v; body == 0 && sys.Parent(1) == 0 && v == planetspec.UsualSunOrbit {
			b.Orbit = 0 // as every planet had it before
		}
		return sys.Settle(body + 1)
	case s.is(slAngle):
		if b.Angle = v; v <= 0 {
			b.Angle = planetspec.AngleRange.Max // 0 would be wherever its seed says
		}
	case s.is(slSize):
		b.Radius = v
		return sys.Settle(body + 1)
	default:
		*s.at(b) = v
	}
	return sys
}

// show is v as it stands beside the slider.
func (s *designSlider) show(v float64) string {
	switch {
	case s.clock:
		return minutes(int(math.Round(v)))
	case s.is(slEngines) && v == 0:
		return "Can't be moved"
	}
	return fmt.Sprintf("%.0f%s", v*s.unit+s.zero+0, s.sign)
}

// read is the value that was typed as text: a time is minutes, or minutes:seconds.
func (s *designSlider) read(text string) (float64, error) {
	most, rest, timed := strings.Cut(text, ":")
	if timed && !s.clock {
		return 0, strconv.ErrSyntax
	}
	v, err := strconv.ParseFloat(most, 64)
	if most == "" && timed {
		v, err = 0, nil
	}
	if err != nil {
		return 0, err
	}
	if !s.clock {
		return (v - s.zero) / s.unit, nil
	}
	v *= 60
	if rest != "" {
		sec, err := strconv.ParseFloat(rest, 64)
		if err != nil {
			return 0, err
		}
		v += sec
	}
	return math.Round(v), nil
}
