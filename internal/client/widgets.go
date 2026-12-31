package client

import (
	"math"
	"strconv"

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

// ---------------------------------------------------------------- Stepper

// Stepper is a whole number between a - and a +. Held down, they go on by themselves.
type Stepper struct {
	R               wRect
	Value, Min, Max int

	dir  int // which one is held: -1, 1, or 0 = neither
	held int // frames
}

const (
	stepperWait  = 24 // frames until a held one goes on
	stepperEvery = 4  // frames between two steps then
)

// less and more are where the - and the + are.
func (s *Stepper) less() wRect { return wRect{s.R.X, s.R.Y, s.R.W * 0.28, s.R.H} }
func (s *Stepper) more() wRect {
	w := s.R.W * 0.28
	return wRect{s.R.X + s.R.W - w, s.R.Y, w, s.R.H}
}

// Update steps on a press of - or +, on Left and Right while focused, and with the wheel
// over it.
func (s *Stepper) Update(in wInput, focused bool) wResult {
	var res wResult
	by := 0
	over := s.R.contains(in.MouseX, in.MouseY)
	switch {
	case in.Pressed && over:
		res.Clicked = true
		if s.dir, s.held = 0, 0; s.less().contains(in.MouseX, in.MouseY) {
			s.dir = -1
		} else if s.more().contains(in.MouseX, in.MouseY) {
			s.dir = 1
		}
		by = s.dir
	case !in.Down:
		s.dir = 0
	case s.dir != 0:
		if s.held++; s.held >= stepperWait && (s.held-stepperWait)%stepperEvery == 0 {
			by = s.dir
		}
	}
	if over && in.Wheel != 0 {
		by += int(math.Copysign(1, float64(in.Wheel)))
	}
	if focused {
		if in.key(wkLeft) {
			by--
		}
		if in.key(wkRight) {
			by++
		}
	}
	if v := min(max(s.Value+by, s.Min), s.Max); v != s.Value {
		s.Value, res.Changed = v, true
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

// ---------------------------------------------------------------- Strip

// Strip picks one of the numbers 1 to N, all of them in a row.
type Strip struct {
	R   wRect
	N   int
	Sel int // from 0
}

// ItemRect is number i+1's.
func (s *Strip) ItemRect(i int) wRect {
	const gap = 3
	w := (s.R.W + gap) / float32(s.N)
	return wRect{s.R.X + float32(i)*w, s.R.Y, w - gap, s.R.H}
}

// Update picks the number that is clicked; while focused Left and Right go to the next.
func (s *Strip) Update(in wInput, focused bool) (res wResult) {
	was := s.Sel
	for i := range s.N {
		if in.Pressed && s.ItemRect(i).contains(in.MouseX, in.MouseY) {
			s.Sel, res.Clicked = i, true
		}
	}
	if focused && in.key(wkLeft) {
		s.Sel = max(s.Sel-1, 0)
	}
	if focused && in.key(wkRight) {
		s.Sel = min(s.Sel+1, s.N-1)
	}
	res.Changed = s.Sel != was
	return res
}

// ---------------------------------------------------------------- Dropdown

// Dropdown picks one of Options. Closed, it shows Options[Sel]. Open, the list
// hangs below it, one row of R.H per option, and Cursor is the highlighted row.
// With Most set, a longer list shows that many rows and scrolls. With Bottom set,
// the list goes above it when it would end below that.
type Dropdown struct {
	R       wRect
	Options []string
	Sel     int
	Open    bool
	Cursor  int
	Says    []string // what the open list says for each option, where that is more than its name
	ListW   float32  // how wide it is then, to the left; 0 = as wide as the closed one
	Most    int      // rows shown at once; 0 = all
	Px      int32    // text size; 0 = wFontPx
	Bottom  float32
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
	l := d.ListRect()
	return wRect{l.X, l.Y + d.R.H*float32(i-d.top), l.W, d.R.H}
}

// ListRect is the whole open list.
func (d *Dropdown) ListRect() wRect {
	w := max(d.ListW, d.R.W)
	l := wRect{d.R.X + d.R.W - w, d.R.Y + d.R.H, w, d.R.H * float32(d.rows())}
	if d.Bottom > 0 && l.Y+l.H > d.Bottom && d.R.Y >= l.H {
		l.Y = d.R.Y - l.H
	}
	return l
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

// wFontPx is the widgets' text size.
var wFontPx = int32(22)

func wHot(r wRect) bool {
	m := cursor()
	return r.contains(m.X, m.Y)
}

func (r wRect) screen() screenRect {
	return boxAt(float64(r.X), float64(r.Y), float64(r.W), float64(r.H))
}

// uiText is the color of text on a panel, and of a label beside it: a little
// green in the menus.
func uiText(dim bool) rl.Color {
	switch {
	case inMenus && dim:
		return lightDim
	case inMenus:
		return lightText
	case dim:
		return visorDim
	}
	return visorText
}

// uiPanel draws the back of a menu.
func uiPanel(r screenRect) {
	if inMenus {
		lightPlate(r, 14, 214, 120, false)
		return
	}
	visorPane(r, rl.White)
}

// uiKey draws a button without its text.
func uiKey(r screenRect, s keyState) {
	if s.hot && !s.off {
		touch(r)
	}
	if inMenus {
		fill, edge := uint8(120), uint8(140)
		switch {
		case s.off:
			fill, edge = 60, 50
		case s.focus:
			fill, edge = 150, 255
		case s.hot, s.on:
			fill, edge = 170, 220
		}
		lightPlate(r, 9, fill, edge, (s.hot || s.on) && !s.off)
		return
	}
	visorKey(r, s)
}

// uiButton draws a button with its text in the middle.
func uiButton(r screenRect, label string, size int32, s keyState) {
	uiKey(r, s)
	col := uiText(s.off)
	if (s.hot || s.on) && !s.off {
		col = rl.White
	}
	if s.off {
		col.A = 130
	}
	size2 := size
	label = fitText(label, size2, int32(r.Max.X-r.Min.X)-12)
	x, y := int32((r.Min.X+r.Max.X)/2)-measureText(label, size2)/2, int32((r.Min.Y+r.Max.Y)/2)-size2*47/100
	if !inMenus {
		drawText(label, x, y+1, size2, rl.NewColor(0, 0, 0, 170))
		if s.on {
			col = mixColor(visorWarm, rl.White, 0.35)
		}
	}
	drawText(label, x, y, size2, col)
}

// uiWell draws the back of a field that text is typed into, or of a slider.
func uiWell(r screenRect, focused bool) {
	if inMenus {
		edge := uint8(110)
		if focused {
			edge = 255
		}
		lightPlate(r, 7, 235, edge, false)
		return
	}
	visorWell(r)
	if focused {
		visorBar(boxAt(r.Min.X+6, r.Max.Y-4, r.Max.X-r.Min.X-12, 2), visorWarm)
	}
}

// drawButtonW draws a Button.
func drawButtonW(b *Button, focused bool) {
	uiButton(b.R.screen(), b.Label, wFontPx, keyState{hot: wHot(b.R), focus: focused})
}

// uiTrack draws a slider's track, f (0..1) of it lit, and its knob.
func uiTrack(x, cy, w, f float64, focused bool) {
	if inMenus {
		line := func(to float64) []rl.Vector2 {
			return []rl.Vector2{{X: float32(x), Y: float32(cy)}, {X: float32(x + w*to), Y: float32(cy)}}
		}
		softLine(line(1), 2, rl.Fade(lightCol, 0.3), nil)
		softLine(line(f), 9, rl.Fade(lightCol, 0.2), nil)
		softLine(line(f), 3, lightCol, nil)
		c := rl.NewVector2(float32(x+w*f), float32(cy))
		glowDot(c, 24, rl.Fade(lightCol, 0.6))
		rl.DrawCircleV(c, 7, rl.White)
		if focused {
			softRing(c, 13, 1.6, rl.White)
		}
		return
	}
	line := func(to float64) []rl.Vector2 {
		return []rl.Vector2{{X: float32(x), Y: float32(cy)}, {X: float32(x + w*to), Y: float32(cy)}}
	}
	softLine(line(1), 2, rl.Fade(visorIce, 0.35), nil)
	softLine(line(f), 3, visorIce, nil)
	knob := visorText
	if focused {
		knob = visorWarm
	}
	rl.DrawRectangleRec(rl.NewRectangle(float32(x+w*f)-2, float32(cy)-10, 4, 20), knob)
}

// drawSlider draws a Slider with its value text (caller-formatted) on the right.
func drawSlider(s *Slider, focused bool, valueText string) {
	if wHot(s.R) {
		touch(s.R.screen())
	}
	cy := s.R.Y + s.R.H/2
	uiTrack(float64(s.R.X), float64(cy), float64(s.R.W), s.Frac(), focused)
	if valueText != "" {
		drawText(valueText, int32(s.R.X+s.R.W)+14, int32(cy)-wFontPx*47/100, wFontPx, uiText(false))
	}
}

// rateColor marks a rate that isn't the usual one.
var rateColor = rl.NewColor(255, 214, 120, 255)

// drawStepper draws a Stepper with its value as text of that size, in rateColor if marked.
func drawStepper(s *Stepper, focused bool, text string, px int32, marked bool) {
	uiKey(s.R.screen(), keyState{focus: focused})
	for i, r := range [2]wRect{s.less(), s.more()} {
		col := uiText(true)
		if can := s.Value > s.Min && i == 0 || s.Value < s.Max && i == 1; !can {
			col = rl.Fade(col, 0.35)
		} else if wHot(r) {
			touch(r.screen())
			col = rl.White
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		softLine([]rl.Vector2{{X: x - 4, Y: y}, {X: x + 4, Y: y}}, 2, col, nil)
		if i == 1 {
			softLine([]rl.Vector2{{X: x, Y: y - 4}, {X: x, Y: y + 4}}, 2, col, nil)
		}
	}
	col := uiText(false)
	if marked {
		col = rateColor
	}
	drawText(text, int32(s.R.X+s.R.W/2)-measureText(text, px)/2, int32(s.R.Y+s.R.H/2)-px*47/100, px, col)
}

// drawToggle draws a Toggle as a slot with a knob.
func drawToggle(t *Toggle, focused bool) {
	if wHot(t.R) {
		touch(t.R.screen())
	}
	uiKey(t.R.screen(), keyState{on: t.On, focus: focused})
	kw := t.R.W / 2
	kx := t.R.X
	if t.On {
		kx += kw
	}
	rl.DrawRectangleRounded(wRect{kx + 4, t.R.Y + 4, kw - 8, t.R.H - 8}.rl(), 0.4, 6, uiText(false))
}

func (d *Dropdown) px() int32 {
	if d.Px > 0 {
		return d.Px
	}
	return wFontPx
}

// drawDropdown draws the closed header; drawDropdownList draws the open list
// (call it last so it covers the widgets below).
func drawDropdown(d *Dropdown, focused bool) {
	uiKey(d.R.screen(), keyState{hot: wHot(d.R) || d.Open, focus: focused && !d.Open})
	if len(d.Options) == 0 {
		return
	}
	px, mid, room := d.px(), d.R.X+d.R.W/2, int32(d.R.W)-2*34
	cx, cy := d.R.X+d.R.W-20, d.R.Y+d.R.H/2
	if d.Px > 0 { // a small one: beside the sign, not in the middle
		cx, mid, room = d.R.X+d.R.W-13, d.R.X+(d.R.W-18)/2, int32(d.R.W)-32
	}
	txt := fitText(d.Options[d.Sel], px, room)
	x, y := int32(mid)-measureText(txt, px)/2, int32(d.R.Y+d.R.H/2)-px*47/100
	drawText(txt, x, y, px, uiText(false))
	softLine([]rl.Vector2{{X: cx - 6, Y: cy - 3}, {X: cx, Y: cy + 3}, {X: cx + 6, Y: cy - 3}}, 2, uiText(true), nil)
}

// drawStrip draws a Strip.
func drawStrip(s *Strip, focused bool) {
	for i := range s.N {
		r := s.ItemRect(i)
		uiButton(r.screen(), strconv.Itoa(i+1), 20, keyState{hot: wHot(r), on: i == s.Sel, focus: focused && i == s.Sel})
	}
}

func drawDropdownList(d *Dropdown) {
	if !d.Open {
		return
	}
	l := d.ListRect()
	box := l.screen()
	if inMenus {
		lightPlate(box, 9, 250, 200, false)
	} else {
		visorPane(box, rl.White)
	}
	for i, o := range d.Options {
		r := d.ItemRect(i)
		if r.H == 0 {
			continue
		}
		if i == d.Cursor {
			uiKey(wRect{r.X + 4, r.Y + 3, r.W - 8, r.H - 6}.screen(), keyState{hot: true})
		}
		col := uiText(true)
		if i == d.Sel || i == d.Cursor {
			col = rl.White
		}
		if i < len(d.Says) {
			o = d.Says[i]
		}
		o = fitText(o, d.px(), int32(r.W)-48)
		w := measureText(o, d.px())
		x := int32(r.X+r.W/2) - w/2
		drawText(o, x, int32(r.Y+r.H/2)-d.px()*47/100, d.px(), col)
		if i == d.Sel { // what it is now
			c := rl.NewVector2(float32(x)-13, r.Y+r.H/2)
			glowDot(c, 11, rl.Fade(col, 0.6))
			rl.DrawCircleV(c, 3.5, col)
		}
	}
	if n := float32(len(d.Options)); d.rows() < len(d.Options) { // where in the list this is
		rl.DrawRectangleRounded(wRect{l.X + l.W - 8, l.Y + l.H*float32(d.top)/n + 5, 3, l.H*float32(d.rows())/n - 10}.rl(), 1, 4, uiText(true))
	}
}

// readWInput gathers this frame's mouse and keys from raylib.
func readWInput() wInput {
	m := cursor()
	in := wInput{
		MouseX: m.X, MouseY: m.Y,
		Down:     rl.IsMouseButtonDown(rl.MouseButtonLeft),
		Pressed:  rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		Released: rl.IsMouseButtonReleased(rl.MouseButtonLeft),
		Wheel:    rl.GetMouseWheelMove(),
	}
	if t := &tourHand; t.on {
		in.Down, in.Pressed, in.Released = t.down, t.pressed, t.released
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
