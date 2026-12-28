package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Menu widgets (MN-1): Slider, Toggle, Dropdown and Button as plain state plus
// a rectangle. Update takes this frame's input as plain values (wInput), so the
// logic is tested without raylib; the draw functions at the bottom are the only
// raylib users. Every widget works with the mouse and with the keyboard alone:
// focus moves with Tab / Shift+Tab (focusRing), and a focused widget is
// stepped with Left/Right, opened or activated with Enter.

// wKey is a key a widget reacts to.
type wKey uint8

const (
	wkLeft wKey = iota + 1
	wkRight
	wkUp
	wkDown
	wkEnter // Enter and Space
	wkEsc
	wkTab
	wkBackTab // Shift+Tab
)

// wRect is a screen rectangle in pixels.
type wRect struct{ X, Y, W, H float32 }

func (r wRect) contains(x, y float32) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (r wRect) rl() rl.Rectangle { return rl.NewRectangle(r.X, r.Y, r.W, r.H) }

// wInput is one frame of input: the cursor, the left button (Down = held,
// Pressed and Released = changed this frame) and the keys pressed this frame
// (including key repeats).
type wInput struct {
	MouseX, MouseY          float32
	Down, Pressed, Released bool
	Wheel                   float32 // notches, up is positive
	Keys                    []wKey
}

func (in wInput) key(k wKey) bool {
	for _, x := range in.Keys {
		if x == k {
			return true
		}
	}
	return false
}

// noMouse is in with the left button ignored (another widget has the mouse).
func (in wInput) noMouse() wInput {
	in.Down, in.Pressed, in.Released = false, false, false
	in.MouseX, in.MouseY, in.Wheel = -1, -1, 0
	return in
}

// wResult is what an Update did.
type wResult struct {
	Changed bool // the value changed
	Clicked bool // the mouse pressed on the widget (it should take focus)
	Fired   bool // a Button was activated
}

// ---------------------------------------------------------------- focus

// focusRing is keyboard focus over N widgets in tab order. Cur is -1 when
// nothing has focus.
type focusRing struct{ Cur, N int }

func newFocusRing(n int) focusRing { return focusRing{Cur: -1, N: n} }

// Update moves focus on Tab (forward) and Shift+Tab (back), wrapping.
func (f *focusRing) Update(in wInput) {
	if f.N == 0 {
		return
	}
	if in.key(wkTab) {
		f.Cur = (f.Cur + 1) % f.N
	}
	if in.key(wkBackTab) {
		if f.Cur <= 0 {
			f.Cur = f.N - 1
		} else {
			f.Cur--
		}
	}
}

// ---------------------------------------------------------------- Slider

// Slider picks a value in [Min, Max], snapped to Step (0 = continuous).
type Slider struct {
	R              wRect
	Min, Max, Step float64
	Value          float64
	Dragging       bool
}

// Frac is Value as 0..1 along the track.
func (s *Slider) Frac() float64 {
	if s.Max <= s.Min {
		return 0
	}
	return (s.Value - s.Min) / (s.Max - s.Min)
}

// Set clamps and snaps v, and reports whether Value changed.
func (s *Slider) Set(v float64) bool {
	v = math.Min(math.Max(v, s.Min), s.Max)
	if s.Step > 0 {
		v = s.Min + math.Round((v-s.Min)/s.Step)*s.Step
		v = math.Min(v, s.Max)
	}
	if v == s.Value {
		return false
	}
	s.Value = v
	return true
}

// Update handles a press or drag on the track, and Left/Right steps while focused.
func (s *Slider) Update(in wInput, focused bool) wResult {
	var res wResult
	if in.Pressed && s.R.contains(in.MouseX, in.MouseY) {
		s.Dragging, res.Clicked = true, true
	}
	if !in.Down {
		s.Dragging = false
	}
	if s.Dragging && s.R.W > 0 {
		f := float64((in.MouseX - s.R.X) / s.R.W)
		res.Changed = s.Set(s.Min + f*(s.Max-s.Min))
	}
	if focused {
		step := s.Step
		if step <= 0 {
			step = (s.Max - s.Min) / 20
		}
		if in.key(wkLeft) {
			res.Changed = s.Set(s.Value-step) || res.Changed
		}
		if in.key(wkRight) {
			res.Changed = s.Set(s.Value+step) || res.Changed
		}
	}
	return res
}

// ---------------------------------------------------------------- Toggle

// Toggle is an on/off switch.
type Toggle struct {
	R  wRect
	On bool
}

// Update flips on a click; while focused Enter flips, Left turns it off and
// Right turns it on.
func (t *Toggle) Update(in wInput, focused bool) wResult {
	var res wResult
	was := t.On
	if in.Pressed && t.R.contains(in.MouseX, in.MouseY) {
		t.On, res.Clicked = !t.On, true
	}
	if focused {
		switch {
		case in.key(wkEnter):
			t.On = !t.On
		case in.key(wkLeft):
			t.On = false
		case in.key(wkRight):
			t.On = true
		}
	}
	res.Changed = t.On != was
	return res
}

// ---------------------------------------------------------------- Button

// Button fires when clicked, or on Enter while focused.
type Button struct {
	R     wRect
	Label string
}

// Update reports Fired.
func (b *Button) Update(in wInput, focused bool) wResult {
	var res wResult
	if in.Pressed && b.R.contains(in.MouseX, in.MouseY) {
		res.Clicked, res.Fired = true, true
	}
	if focused && in.key(wkEnter) {
		res.Fired = true
	}
	return res
}

// ---------------------------------------------------------------- Dropdown

// Dropdown picks one of Options. Closed, it shows Options[Sel]. Open, the list
// hangs below it, one row of R.H per option, and Cursor is the highlighted row.
// With Most set, a longer list shows that many rows and scrolls.
type Dropdown struct {
	R       wRect
	Options []string
	Sel     int
	Open    bool
	Cursor  int
	Most    int // rows shown at once; 0 = all
	top     int // the first row shown
}

// rows is how many rows the open list shows.
func (d *Dropdown) rows() int {
	if d.Most > 0 {
		return min(d.Most, len(d.Options))
	}
	return len(d.Options)
}

// scroll moves the list so that it begins with row top, as far as it goes.
func (d *Dropdown) scroll(top int) { d.top = max(min(top, len(d.Options)-d.rows()), 0) }

// ItemRect is the rectangle of option i while the list is open, or an empty
// one if it is scrolled out of sight.
func (d *Dropdown) ItemRect(i int) wRect {
	if i < d.top || i >= d.top+d.rows() {
		return wRect{}
	}
	return wRect{d.R.X, d.R.Y + d.R.H*float32(i-d.top+1), d.R.W, d.R.H}
}

// ListRect is the whole open list.
func (d *Dropdown) ListRect() wRect {
	return wRect{d.R.X, d.R.Y + d.R.H, d.R.W, d.R.H * float32(d.rows())}
}

func (d *Dropdown) pick(i int) bool {
	d.Open = false
	if i < 0 || i >= len(d.Options) || i == d.Sel {
		return false
	}
	d.Sel = i
	return true
}

func (d *Dropdown) open() {
	d.Open, d.Cursor = true, d.Sel
	d.scroll(d.Sel - d.rows()/2)
}

// Update drives the dropdown. Closed: a click or Enter/Down (focused) opens it,
// Left/Right (focused) step the selection without opening. Open: the mouse
// hovers and clicks rows (a click anywhere else cancels), Up/Down move the
// highlight, Enter picks it, Esc or Tab cancels.
func (d *Dropdown) Update(in wInput, focused bool) wResult {
	var res wResult
	n := len(d.Options)
	if n == 0 {
		return res
	}
	if !d.Open {
		if in.Pressed && d.R.contains(in.MouseX, in.MouseY) {
			d.open()
			res.Clicked = true
			return res
		}
		if focused {
			switch {
			case in.key(wkEnter), in.key(wkDown):
				d.open()
			case in.key(wkLeft):
				res.Changed = d.pick(max(d.Sel-1, 0))
			case in.key(wkRight):
				res.Changed = d.pick(min(d.Sel+1, n-1))
			}
		}
		return res
	}
	// Open.
	if in.Wheel != 0 {
		step := 1
		if in.Wheel > 0 {
			step = -1
		}
		d.scroll(d.top + step)
	}
	for i := 0; i < n; i++ {
		if d.ItemRect(i).contains(in.MouseX, in.MouseY) {
			d.Cursor = i
		}
	}
	if in.Pressed {
		res.Clicked = d.R.contains(in.MouseX, in.MouseY) || d.ListRect().contains(in.MouseX, in.MouseY)
		for i := 0; i < n; i++ {
			if d.ItemRect(i).contains(in.MouseX, in.MouseY) {
				res.Changed = d.pick(i)
				return res
			}
		}
		d.Open = false // header or outside: cancel
		return res
	}
	switch {
	case in.key(wkUp):
		d.Cursor = max(d.Cursor-1, 0)
		d.scroll(min(d.top, d.Cursor))
	case in.key(wkDown):
		d.Cursor = min(d.Cursor+1, n-1)
		d.scroll(max(d.top, d.Cursor-d.rows()+1))
	case in.key(wkEnter):
		res.Changed = d.pick(d.Cursor)
	case in.key(wkEsc), in.key(wkTab), in.key(wkBackTab):
		d.Open = false
	}
	return res
}

// ---------------------------------------------------------------- drawing

var (
	wBG     = rl.NewColor(20, 26, 44, 220)
	wBGHot  = rl.NewColor(50, 70, 120, 235)
	wBorder = rl.NewColor(120, 150, 220, 255)
	wFocusC = rl.Yellow
	wAccent = rl.NewColor(110, 150, 240, 255)
	wListBG = rl.NewColor(12, 16, 30, 255)
	wFontPx = int32(22)
)

func wBorderFor(focused bool) rl.Color {
	if focused {
		return wFocusC
	}
	return wBorder
}

func wHot(r wRect) bool {
	m := rl.GetMousePosition()
	return r.contains(m.X, m.Y)
}

// drawButtonW draws a Button.
func drawButtonW(b *Button, focused bool) {
	bg := wBG
	if wHot(b.R) {
		bg = wBGHot
	}
	rl.DrawRectangleRec(b.R.rl(), bg)
	rl.DrawRectangleLinesEx(b.R.rl(), 1, wBorderFor(focused))
	x := int32(b.R.X+b.R.W/2) - rl.MeasureText(b.Label, wFontPx)/2
	rl.DrawText(b.Label, x, int32(b.R.Y+b.R.H/2)-wFontPx/2, wFontPx, rl.RayWhite)
}

// drawSlider draws a Slider with its value text (caller-formatted) on the right.
func drawSlider(s *Slider, focused bool, valueText string) {
	cy := s.R.Y + s.R.H/2
	track := wRect{s.R.X, cy - 3, s.R.W, 6}
	rl.DrawRectangleRec(track.rl(), wBG)
	rl.DrawRectangleRec(wRect{s.R.X, cy - 3, s.R.W * float32(s.Frac()), 6}.rl(), wAccent)
	kx := s.R.X + s.R.W*float32(s.Frac())
	knob := wRect{kx - 6, cy - 12, 12, 24}
	rl.DrawRectangleRec(knob.rl(), rl.RayWhite)
	rl.DrawRectangleLinesEx(knob.rl(), 1, wBorderFor(focused))
	if valueText != "" {
		rl.DrawText(valueText, int32(s.R.X+s.R.W)+12, int32(cy)-wFontPx/2, wFontPx, rl.RayWhite)
	}
}

// drawToggle draws a Toggle as a pill with a knob.
func drawToggle(t *Toggle, focused bool) {
	bg := wBG
	if t.On {
		bg = wAccent
	}
	rl.DrawRectangleRec(t.R.rl(), bg)
	rl.DrawRectangleLinesEx(t.R.rl(), 1, wBorderFor(focused))
	kw := t.R.W / 2
	kx := t.R.X
	if t.On {
		kx += kw
	}
	rl.DrawRectangleRec(wRect{kx + 2, t.R.Y + 2, kw - 4, t.R.H - 4}.rl(), rl.RayWhite)
}

// drawDropdown draws the closed header; drawDropdownList draws the open list
// (call it last so it covers the widgets below).
func drawDropdown(d *Dropdown, focused bool) {
	bg := wBG
	if wHot(d.R) || d.Open {
		bg = wBGHot
	}
	rl.DrawRectangleRec(d.R.rl(), bg)
	rl.DrawRectangleLinesEx(d.R.rl(), 1, wBorderFor(focused || d.Open))
	if len(d.Options) == 0 {
		return
	}
	txt := fitText(d.Options[d.Sel], wFontPx, int32(d.R.W)-2*34)
	x := int32(d.R.X+d.R.W/2) - rl.MeasureText(txt, wFontPx)/2
	rl.DrawText(txt, x, int32(d.R.Y+d.R.H/2)-wFontPx/2, wFontPx, rl.RayWhite)
	rl.DrawText("v", int32(d.R.X+d.R.W)-24, int32(d.R.Y+d.R.H/2)-wFontPx/2, wFontPx, rl.LightGray)
}

func drawDropdownList(d *Dropdown) {
	if !d.Open {
		return
	}
	rl.DrawRectangleRec(d.ListRect().rl(), wListBG)
	for i, o := range d.Options {
		r := d.ItemRect(i)
		if r.H == 0 {
			continue
		}
		if i == d.Cursor {
			rl.DrawRectangleRec(r.rl(), wBGHot)
		}
		col := rl.RayWhite
		if i == d.Sel {
			col = rl.Yellow
		}
		o = fitText(o, wFontPx, int32(r.W)-16)
		x := int32(r.X+r.W/2) - rl.MeasureText(o, wFontPx)/2
		rl.DrawText(o, x, int32(r.Y+r.H/2)-wFontPx/2, wFontPx, col)
	}
	l := d.ListRect()
	if n := float32(len(d.Options)); d.rows() < len(d.Options) { // where in the list this is
		rl.DrawRectangleRec(wRect{l.X + l.W - 7, l.Y + l.H*float32(d.top)/n + 2, 4, l.H*float32(d.rows())/n - 4}.rl(), wAccent)
	}
	rl.DrawRectangleLinesEx(l.rl(), 1, wFocusC)
}

// readWInput gathers this frame's mouse and keys from raylib.
func readWInput() wInput {
	m := rl.GetMousePosition()
	in := wInput{
		MouseX: m.X, MouseY: m.Y,
		Down:     rl.IsMouseButtonDown(rl.MouseButtonLeft),
		Pressed:  rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		Released: rl.IsMouseButtonReleased(rl.MouseButtonLeft),
		Wheel:    rl.GetMouseWheelMove(),
	}
	add := func(wk wKey, keys ...int32) {
		for _, k := range keys {
			if rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) {
				in.Keys = append(in.Keys, wk)
				return
			}
		}
	}
	add(wkLeft, rl.KeyLeft)
	add(wkRight, rl.KeyRight)
	add(wkUp, rl.KeyUp)
	add(wkDown, rl.KeyDown)
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) || rl.IsKeyPressed(rl.KeySpace) {
		in.Keys = append(in.Keys, wkEnter)
	}
	if rl.IsKeyPressed(rl.KeyTab) {
		if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
			in.Keys = append(in.Keys, wkBackTab)
		} else {
			in.Keys = append(in.Keys, wkTab)
		}
	}
	return in
}
