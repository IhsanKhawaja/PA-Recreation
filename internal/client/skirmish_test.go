package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func slots(k ...SlotKind) (s [MaxSlots]SlotKind) {
	copy(s[:], k)
	return s
}

func TestDefaultSetupIsYouVersusOneAI(t *testing.T) {
	st := defaultSetup()
	if st.Slots != slots(SlotYou, SlotAI) || st.Players() != 2 || st.Spectate() || st.Metal != 0 {
		t.Errorf("default setup %+v", st)
	}
}

// The filled slots stay the first ones whatever is picked, and a match always
// has at least two players.
func TestSetSlotKeepsPlayersTogether(t *testing.T) {
	const y, a, e = SlotYou, SlotAI, SlotEmpty
	cases := []struct {
		name string
		from [MaxSlots]SlotKind
		i    int
		k    SlotKind
		want [MaxSlots]SlotKind
	}{
		{"add player 3", slots(y, a), 2, a, slots(y, a, a)},
		{"add player 4 fills 3", slots(y, a), 3, a, slots(y, a, a, a)},
		{"empty 3 empties 4", slots(y, a, a, a), 2, e, slots(y, a)},
		{"empty 4", slots(y, a, a, a), 3, e, slots(y, a, a)},
		{"watch", slots(y, a, a), 0, a, slots(a, a, a)},
		{"play again", slots(a, a), 0, y, slots(y, a)},
		{"player 1 can't be empty", slots(y, a), 0, e, slots(y, a)},
		{"player 2 can't be empty", slots(y, a, a), 1, e, slots(y, a, a)},
		{"only player 1 can be you", slots(y, a, a), 2, y, slots(y, a, a)},
	}
	for _, c := range cases {
		st := GameSetup{Slots: c.from}
		st.SetSlot(c.i, c.k)
		if st.Slots != c.want {
			t.Errorf("%s: %v, want %v", c.name, st.Slots, c.want)
		}
	}
}

func TestStartMetals(t *testing.T) {
	m := StartMetals()
	if len(m) != 3 || m[0].Amount != defs.Get(defs.Commander).Storage.Metal || m[1].Amount != 2*m[0].Amount ||
		m[2].Amount != defs.Get(defs.MetalStorage).Storage.Metal {
		t.Errorf("start metals %+v", m)
	}
	for v, want := range map[float64]string{0: "0", 999: "999", 1500: "1,500", 20000: "20,000", 1234567: "1,234,567"} {
		if got := thousands(v); got != want {
			t.Errorf("thousands(%v) = %q, want %q", v, got, want)
		}
	}
}

// Every option is set with the mouse alone, through the lists as laid out.
func TestSetupScreenMouse(t *testing.T) {
	st := defaultSetup()
	u := newSetupUI()
	l := u.layout(1280, 800)
	pick := func(d *Dropdown, i int) {
		t.Helper()
		u.update(&st, l.seed, click(d.R.X+5, d.R.Y+5))
		if !d.Open {
			t.Fatal("a click did not open the list")
		}
		r := d.ItemRect(i)
		u.update(&st, l.seed, click(r.X+5, r.Y+5))
		if d.Open {
			t.Fatal("picking a row left the list open")
		}
	}
	pick(&u.size, 2)
	pick(&u.planets, 0)
	pick(&u.metal, 1)
	pick(&u.slots[3], 3)
	pick(&u.attack, 3)
	pick(&u.styles[3], 2)
	if st.Attack != 3 || st.Styles != [MaxSlots]uint8{0, 0, 0, 2} {
		t.Errorf("first attack %d, styles %v", st.Attack, st.Styles)
	}
	if st.Size != 2 || st.Planets != 1 || st.Metal != 1 || st.Slots != slots(SlotYou, SlotAI, SlotAI, SlotAI) {
		t.Fatalf("after picking: %+v", st)
	}
	if got := st.Incomes(); !slices.Equal(got, []float64{1, 1, 1, aiLevels[3].income}) {
		t.Errorf("player 4 is an extreme AI, and they make %v", got)
	}
	if u.slots[2].Sel != 1 {
		t.Error("player 3's control does not show the AI that player 4 added")
	}
	pick(&u.slots[2], 4)
	pick(&u.slots[0], 1)
	if st.Slots != slots(SlotAI, SlotAI) || !st.Spectate() {
		t.Errorf("after emptying player 3 and watching: %v", st.Slots)
	}
	pick(&u.slots[1], 0)
	if st.Slots != slots(SlotAI, SlotAI) || st.Levels[1] != 1 || !slices.Equal(st.Incomes(), []float64{1, aiLevels[1].income}) {
		t.Errorf("an easy player 2: %v, levels %v, incomes %v", st.Slots, st.Levels, st.Incomes())
	}
	if act := u.update(&st, l.seed, click(u.start.R.X+5, u.start.R.Y+5)); act != maStart {
		t.Errorf("Start: action %v", act)
	}
	if act := u.update(&st, l.seed, click(u.back.R.X+5, u.back.R.Y+5)); act != maBack {
		t.Errorf("Back: action %v", act)
	}
}

// The same with the keyboard alone: Tab to a control, Left/Right to change it.
func TestSetupScreenKeyboard(t *testing.T) {
	st := defaultSetup()
	u := newSetupUI()
	l := u.layout(1280, 800)
	for i := 0; i <= suSlot4; i++ {
		u.update(&st, l.seed, keys(wkTab))
	}
	u.update(&st, l.seed, keys(wkLeft)) // player 4: Empty -> AI
	if st.Players() != 4 {
		t.Fatalf("%d players after Left on player 4 (focus %d), want 4", st.Players(), u.focus.Cur)
	}
	for range 3 { // the computers' styles
		u.update(&st, l.seed, keys(wkTab))
		u.update(&st, l.seed, keys(wkRight))
	}
	if st.Styles != [MaxSlots]uint8{0, 1, 1, 1} {
		t.Errorf("styles %v after Right on each", st.Styles)
	}
	for i := range MaxSlots { // player 1's team, 2's, ...
		u.update(&st, l.seed, keys(wkTab))
		for range i {
			u.update(&st, l.seed, keys(wkEnter))
		}
	}
	if st.Teams != [MaxSlots]uint8{0, 1, 2, 0} {
		t.Errorf("teams %v after 0, 1, 2 and 3 presses", st.Teams)
	}
	u.update(&st, l.seed, keys(wkTab)) // Back
	u.update(&st, l.seed, keys(wkTab)) // Start
	if act := u.update(&st, l.seed, keys(wkEnter)); act != maStart {
		t.Errorf("Enter on Start: action %v", act)
	}
}

// Nothing overlaps and everything is on screen, open lists included, at every
// window size in Settings.
func TestSetupLayoutFits(t *testing.T) {
	for _, res := range append([]string{"1280x720"}, resolutions...) { // the first as a smaller window or screen
		w, h, ok := resolutionSize(res)
		if !ok {
			t.Fatalf("bad resolution %q", res)
		}
		u, st := newSetupUI(), defaultSetup()
		u.systems = append(u.systems, u.systems...) // as if some were saved
		u.show(&st)
		l := u.layout(int32(w), int32(h))
		rs := []wRect{l.seed, u.random.R, u.back.R, u.start.R}
		for _, d := range u.dropdowns() {
			rs = append(rs, d.d.R)
			if b := d.d.ListRect(); b.Y < 0 || b.Y+b.H > float32(h) {
				t.Errorf("%s: a list goes from y %v to %v", res, b.Y, b.Y+b.H)
			}
		}
		for i := range u.teams {
			rs = append(rs, u.teams[i].R)
		}
		for i, a := range rs {
			if a.X < l.panel.X || a.X+a.W > l.panel.X+l.panel.W || a.Y < l.panel.Y || a.Y+a.H > l.panel.Y+l.panel.H {
				t.Errorf("%s: control %d %+v leaves the panel %+v", res, i, a, l.panel)
			}
			for j, b := range rs[:i] {
				if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
					t.Errorf("%s: controls %d and %d overlap", res, i, j)
				}
			}
		}
		if l.panel.X < 0 || l.panel.Y+l.panel.H > float32(h) {
			t.Errorf("%s: panel %+v off screen", res, l.panel)
		}
	}
}

// Every slot has its own team color.
func TestSlotColorsDiffer(t *testing.T) {
	if len(teamColors) < MaxSlots+1 {
		t.Fatalf("%d team colors for %d slots", len(teamColors)-1, MaxSlots)
	}
	for i := 1; i <= MaxSlots; i++ {
		for j := 1; j < i; j++ {
			a, b := teamColors[i], teamColors[j]
			d := 0
			for _, v := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
				d += max(int(v[0]), int(v[1])) - min(int(v[0]), int(v[1]))
			}
			if d < 100 { // red and yellow, the closest pair, are 135 apart
				t.Errorf("players %d and %d: colors only %d apart", j, i, d)
			}
		}
	}
}
