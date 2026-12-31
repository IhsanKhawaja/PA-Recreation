package client

import "testing"

func keys(k ...wKey) wInput { return wInput{Keys: k} }

func click(x, y float32) wInput {
	return wInput{MouseX: x, MouseY: y, Down: true, Pressed: true}
}

func TestSliderDragSnapsAndReleases(t *testing.T) {
	s := &Slider{R: wRect{100, 10, 200, 20}, Min: 0, Max: 10, Step: 1}
	s.Update(click(200, 20), false) // middle of the track
	if !s.Dragging || s.Value != 5 {
		t.Fatalf("after press: dragging %v value %v, want true 5", s.Dragging, s.Value)
	}
	// Drag past both ends (and off the track vertically): clamped.
	s.Update(wInput{MouseX: 900, MouseY: 400, Down: true}, false)
	if s.Value != 10 {
		t.Errorf("dragged right: %v, want 10", s.Value)
	}
	s.Update(wInput{MouseX: -50, MouseY: 20, Down: true}, false)
	if s.Value != 0 {
		t.Errorf("dragged left: %v, want 0", s.Value)
	}
	// 100+200*0.26 = 152: snaps to 3 (2.6 rounds up).
	s.Update(wInput{MouseX: 152, MouseY: 20, Down: true}, false)
	if s.Value != 3 {
		t.Errorf("snap: %v, want 3", s.Value)
	}
	s.Update(wInput{MouseX: 290, MouseY: 20, Released: true}, false) // button up
	if s.Dragging || s.Value != 3 {
		t.Errorf("after release: dragging %v value %v, want false 3", s.Dragging, s.Value)
	}
	s.Update(wInput{MouseX: 290, MouseY: 20, Down: false}, false)
	if s.Value != 3 {
		t.Errorf("moving with the button up changed the value to %v", s.Value)
	}
}

func TestSliderIgnoresPressOutside(t *testing.T) {
	s := &Slider{R: wRect{100, 10, 200, 20}, Max: 10, Step: 1, Value: 4}
	if r := s.Update(click(50, 20), false); r.Clicked || s.Dragging || s.Value != 4 {
		t.Errorf("press outside: %+v dragging %v value %v", r, s.Dragging, s.Value)
	}
}

func TestSliderKeysStepOnlyWhenFocused(t *testing.T) {
	s := &Slider{Min: 0, Max: 3, Step: 1, Value: 1}
	s.Update(keys(wkRight), false)
	if s.Value != 1 {
		t.Fatalf("unfocused slider moved to %v", s.Value)
	}
	if r := s.Update(keys(wkRight), true); !r.Changed || s.Value != 2 {
		t.Errorf("right: %+v value %v, want changed 2", r, s.Value)
	}
	s.Update(keys(wkRight), true)
	if r := s.Update(keys(wkRight), true); r.Changed || s.Value != 3 {
		t.Errorf("right at max: %+v value %v, want unchanged 3", r, s.Value)
	}
	s.Update(keys(wkLeft), true)
	s.Update(keys(wkLeft), true)
	s.Update(keys(wkLeft), true)
	if r := s.Update(keys(wkLeft), true); r.Changed || s.Value != 0 {
		t.Errorf("left at min: %+v value %v, want unchanged 0", r, s.Value)
	}
}

func TestToggle(t *testing.T) {
	tg := &Toggle{R: wRect{0, 0, 60, 24}}
	if r := tg.Update(click(10, 10), false); !tg.On || !r.Changed || !r.Clicked {
		t.Fatalf("click: on %v %+v", tg.On, r)
	}
	tg.Update(click(10, 10), false)
	if tg.On {
		t.Error("second click should turn it off")
	}
	tg.Update(click(500, 500), false)
	if tg.On {
		t.Error("click outside toggled it")
	}
	tg.Update(keys(wkEnter), false)
	if tg.On {
		t.Error("unfocused toggle reacted to Enter")
	}
	tg.Update(keys(wkEnter), true)
	if !tg.On {
		t.Error("Enter should flip a focused toggle")
	}
	tg.Update(keys(wkLeft), true)
	if tg.On {
		t.Error("Left should turn it off")
	}
	if r := tg.Update(keys(wkRight), true); !tg.On || !r.Changed {
		t.Errorf("Right should turn it on: %v %+v", tg.On, r)
	}
	if r := tg.Update(keys(wkRight), true); r.Changed {
		t.Error("Right on an already-on toggle is no change")
	}
}

func newDD() *Dropdown {
	return &Dropdown{R: wRect{100, 100, 200, 40}, Options: []string{"A", "B", "C"}, Sel: 1}
}

func TestDropdownMouseOpenPick(t *testing.T) {
	d := newDD()
	d.Update(click(150, 120), false)
	if !d.Open || d.Cursor != 1 {
		t.Fatalf("click should open with the cursor on the selection: open %v cursor %d", d.Open, d.Cursor)
	}
	// Option C is the third row below the header: y 100+40*3 = 220..260.
	r := d.Update(click(150, 230), false)
	if d.Open || d.Sel != 2 || !r.Changed {
		t.Errorf("pick C: open %v sel %d %+v", d.Open, d.Sel, r)
	}
}

func TestDropdownMouseCancel(t *testing.T) {
	for name, in := range map[string]wInput{
		"outside": click(600, 600),
		"header":  click(150, 120),
	} {
		d := newDD()
		d.Update(click(150, 120), false)
		if r := d.Update(in, false); d.Open || d.Sel != 1 || r.Changed {
			t.Errorf("%s: open %v sel %d %+v, want closed, unchanged", name, d.Open, d.Sel, r)
		}
	}
}

func TestDropdownHoverMovesCursor(t *testing.T) {
	d := newDD()
	d.Update(click(150, 120), false)
	d.Update(wInput{MouseX: 150, MouseY: 150}, false) // row A
	if d.Cursor != 0 {
		t.Errorf("hover over A: cursor %d", d.Cursor)
	}
}

func TestDropdownKeyboardOpenPickCancel(t *testing.T) {
	d := newDD()
	d.Update(keys(wkEnter), false)
	if d.Open {
		t.Fatal("unfocused dropdown opened on Enter")
	}
	d.Update(keys(wkEnter), true)
	if !d.Open {
		t.Fatal("Enter should open a focused dropdown")
	}
	d.Update(keys(wkDown), true)
	d.Update(keys(wkDown), true) // clamps at the last row
	if d.Cursor != 2 || d.Sel != 1 {
		t.Fatalf("cursor %d sel %d, want 2 and 1 (not picked yet)", d.Cursor, d.Sel)
	}
	if r := d.Update(keys(wkEnter), true); d.Open || d.Sel != 2 || !r.Changed {
		t.Errorf("Enter picks: open %v sel %d %+v", d.Open, d.Sel, r)
	}
	// Cancel with Esc keeps the selection.
	d.Update(keys(wkDown), true) // closed: Down opens
	d.Update(keys(wkUp), true)
	d.Update(keys(wkUp), true)
	d.Update(keys(wkEsc), true)
	if d.Open || d.Sel != 2 {
		t.Errorf("Esc: open %v sel %d, want closed with sel 2", d.Open, d.Sel)
	}
	// Tab also cancels (focus moves on).
	d.Update(keys(wkEnter), true)
	d.Update(keys(wkTab), true)
	if d.Open {
		t.Error("Tab should close an open dropdown")
	}
}

func TestDropdownLeftRightStepsClosed(t *testing.T) {
	d := newDD()
	if r := d.Update(keys(wkLeft), true); d.Sel != 0 || !r.Changed || d.Open {
		t.Errorf("left: sel %d open %v %+v", d.Sel, d.Open, r)
	}
	if r := d.Update(keys(wkLeft), true); d.Sel != 0 || r.Changed {
		t.Errorf("left at the first: sel %d %+v", d.Sel, r)
	}
	d.Update(keys(wkRight), true)
	d.Update(keys(wkRight), true)
	if r := d.Update(keys(wkRight), true); d.Sel != 2 || r.Changed {
		t.Errorf("right at the last: sel %d %+v", d.Sel, r)
	}
}

func TestButtonFires(t *testing.T) {
	b := &Button{R: wRect{0, 0, 50, 20}}
	if r := b.Update(click(10, 10), false); !r.Fired {
		t.Error("click should fire")
	}
	if r := b.Update(keys(wkEnter), false); r.Fired {
		t.Error("unfocused button fired on Enter")
	}
	if r := b.Update(keys(wkEnter), true); !r.Fired {
		t.Error("focused Enter should fire")
	}
}

func TestFocusRingTabsAndWraps(t *testing.T) {
	f := newFocusRing(3)
	if f.Cur != -1 {
		t.Fatalf("starts at %d, want -1", f.Cur)
	}
	for _, want := range []int{0, 1, 2, 0} {
		f.Update(keys(wkTab))
		if f.Cur != want {
			t.Fatalf("Tab: %d, want %d", f.Cur, want)
		}
	}
	f.Update(keys(wkBackTab))
	if f.Cur != 2 {
		t.Errorf("Shift+Tab from 0: %d, want 2", f.Cur)
	}
	f = newFocusRing(3)
	f.Update(keys(wkBackTab))
	if f.Cur != 2 {
		t.Errorf("Shift+Tab from none: %d, want the last (2)", f.Cur)
	}
}

func TestMenuScreenStack(t *testing.T) {
	var m mainMenu
	if m.top() != mmOff {
		t.Fatal("empty stack should be off")
	}
	m.reset(mmMain)
	m.push(mmSetup)
	if m.top() != mmSetup {
		t.Fatalf("top %v, want setup", m.top())
	}
	m.pop()
	if m.top() != mmMain {
		t.Fatalf("after Back: %v, want main", m.top())
	}
	m.pop() // Back on the root does nothing
	if m.top() != mmMain {
		t.Fatalf("pop on the root: %v, want main", m.top())
	}
	m.reset(mmOff)
	if m.top() != mmOff {
		t.Errorf("reset(off): %v", m.top())
	}
}

func TestMenuEscapeClosesDropdownBeforePopping(t *testing.T) {
	a := &App{menu: newMainMenu(true, "setup")}
	a.menu.ui.system.Open = true
	a.menuEscape()
	if a.menu.ui.system.Open || a.menu.top() != mmSetup {
		t.Fatalf("first Esc: open %v top %v, want dropdown closed, still on setup", a.menu.ui.system.Open, a.menu.top())
	}
	a.menuEscape()
	if a.menu.top() != mmMain {
		t.Errorf("second Esc: top %v, want main", a.menu.top())
	}
}
