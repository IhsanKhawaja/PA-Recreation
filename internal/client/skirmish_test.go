package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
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

// pickRow opens d with a click and clicks its row i.
func pickRow(t *testing.T, d *Dropdown, i int, update func(wInput)) {
	t.Helper()
	update(clickAt(d.R))
	if !d.Open {
		t.Fatal("a click did not open the list")
	}
	for d.Open && d.ItemRect(i).H == 0 {
		in := wInput{Wheel: -1, MouseX: d.R.X, MouseY: d.R.Y}
		if i < d.top {
			in.Wheel = 1
		}
		update(in)
	}
	update(clickAt(d.ItemRect(i)))
	if d.Open {
		t.Fatal("picking a row left the list open")
	}
}

// Every option is set with the mouse alone, through the screen as laid out.
func TestSetupScreenMouse(t *testing.T) {
	st, u := defaultSetup(), newSetupUI()
	var act menuAction
	update := func(in wInput) {
		act = u.update(&st, u.layout(&st, 1280, 800).seed, in)
		u.layout(&st, 1280, 800)
	}
	press := func(b *Button) { t.Helper(); update(clickAt(b.R)) }
	c := &u.teams
	update(wInput{})
	pickRow(t, &u.size, 2, update)
	pickRow(t, &u.metal, 1, update)
	pickRow(t, &u.attack, 3, update)
	for i := range MaxPlanets {
		if i > 0 {
			update(clickAt(u.planets.more()))
		} else {
			for range MaxPlanets {
				update(clickAt(u.planets.less()))
			}
		}
		if st.Planets != i+1 || st.System().Bodies() != i+1 {
			t.Fatalf("%d planets, and a system of %d, after a click on %d", st.Planets, st.System().Bodies(), i+1)
		}
	}
	if st.Size != 2 || st.Metal != 1 || st.Attack != 3 || st.Players() != 2 {
		t.Fatalf("after picking: %+v", st)
	}
	press(&c.ai[1]) // beside the player
	press(&c.add)
	if st.Slots != slots(SlotYou, SlotAI, SlotAI, SlotAI) || st.Teams != [MaxSlots]uint8{1, 2, 1, 3} || st.TeamCount != 3 {
		t.Fatalf("an ally and a third team: %v, teams %v of %d", st.Slots, st.Teams, st.TeamCount)
	}
	pickRow(t, &c.levels[3], 3, update)
	pickRow(t, &c.styles[3], 2, update)
	if got := st.PlayerLevels(); ai.Level(got[3]) != ai.Relentless || ai.Level(got[1]) != ai.Normal || st.Styles != [MaxSlots]uint8{0, 0, 0, 2} {
		t.Errorf("player 4 is a Relentless builder, and the levels are %v, styles %v", got, st.Styles)
	}
	r := c.rates[3].R
	update(clickAt(wRect{r.X + r.W - 8, r.Y, 4, r.H})) // its +, held
	for range stepperWait + 2*stepperEvery {
		update(wInput{MouseX: r.X + r.W - 6, MouseY: r.Y + 5, Down: true})
	}
	if update(wInput{MouseX: -1, MouseY: -1}); st.Rates != [MaxSlots]int8{3: 4} || !slices.Equal(st.Incomes(), []float64{1, 1, 1, 1.4}) {
		t.Errorf("rates %v after holding player 4's +, want 4 tenths more", st.Rates)
	}
	r = c.rates[0].R
	for range 60 {
		update(wInput{MouseX: r.X + r.W/2, MouseY: r.Y + 5, Wheel: -1})
	}
	if st.Rates != [MaxSlots]int8{0: lowRate, 3: 4} {
		t.Errorf("rates %v after rolling player 1's all the way down", st.Rates)
	}
	press(&c.ai[3])
	if st.Levels[4] != st.Levels[3] {
		t.Error("the next computer isn't as good as the last")
	}
	press(&c.move[4]) // from the last team to the first
	if st.Teams != [MaxSlots]uint8{1, 2, 1, 3, 1} {
		t.Errorf("teams %v after player 5 moved on", st.Teams)
	}
	press(&c.remove[1]) // the ones after move up
	if st.Slots != slots(SlotYou, SlotAI, SlotAI, SlotAI) || st.Teams != [MaxSlots]uint8{1, 1, 3, 1} || st.Styles != [MaxSlots]uint8{0, 0, 2} || st.Rates != [MaxSlots]int8{lowRate, 0, 4} || st.TeamCount != 3 {
		t.Errorf("without player 2: %v, teams %v, styles %v, rates %v", st.Slots, st.Teams, st.Styles, st.Rates)
	}
	press(&c.drop[2]) // which is empty now
	if st.Teams != [MaxSlots]uint8{1, 1, 2, 1} || st.TeamCount != 2 {
		t.Errorf("teams %v of %d without the second", st.Teams, st.TeamCount)
	}
	press(&c.drop[2]) // with a player in it
	if st.Slots != slots(SlotYou, SlotAI, SlotAI) || st.Teams != [MaxSlots]uint8{1, 1, 1} || st.TeamCount != 1 {
		t.Errorf("one team left: %v, teams %v", st.Slots, st.Teams)
	}
	if _, err := st.PlayerTeams(); err == nil {
		t.Error("a match with nobody to fight")
	}
	for range 6 {
		press(&c.add)
	}
	press(&c.remove[8])
	if st.Players() != 8 || st.TeamCount != 7 {
		t.Errorf("%d players on %d teams after adding six and taking the last away", st.Players(), st.TeamCount)
	}
	press(&c.two)
	if st.Teams != [MaxSlots]uint8{1, 1, 1, 1, 2, 2, 2, 2} || st.TeamCount != 2 {
		t.Errorf("two teams: %v", st.Teams)
	}
	press(&c.alone)
	if st.Teams != [MaxSlots]uint8{1, 2, 3, 4, 5, 6, 7, 8} {
		t.Errorf("free for all: %v", st.Teams)
	}
	if got, err := st.PlayerTeams(); got != nil || err != nil {
		t.Errorf("everybody alone is no team at all, and they are %v, %v", got, err)
	}
	if press(&c.add); st.TeamCount != 9 || st.Players() != 9 {
		t.Errorf("%d teams", st.TeamCount)
	}
	for st.Players() < MaxSlots {
		n := st.Players()
		if update(clickAt(c.count.more())); st.Players() != n+1 || st.TeamCount != n+1 {
			t.Fatalf("%d players on %d teams after adding one to %d", st.Players(), st.TeamCount, n)
		}
	}
	if update(clickAt(c.count.more())); st.Players() != MaxSlots || st.TeamCount != maxTeams || c.most <= 0 {
		t.Errorf("%d players, and the cards scroll by %.0f", st.Players(), c.most)
	}
	at := c.area
	if c.ai[1].R = c.drop[maxTeams].R; at.contains(c.ai[1].R.X, c.ai[1].R.Y) {
		t.Error("the last card shows")
	}
	if update(clickAt(c.drop[maxTeams].R)); st.TeamCount != maxTeams {
		t.Error("a click below the cards took a team away")
	}
	update(wInput{MouseX: at.X + 5, MouseY: at.Y + 5, Wheel: -100})
	if update(clickAt(c.drop[maxTeams].R)); st.TeamCount != maxTeams-1 {
		t.Error("the last team can't be scrolled to")
	}
	if update(clickAt(wRect{c.bar.X, at.Y, 2, 2})); c.scroll != 0 {
		t.Errorf("after a click on the top of the bar the cards are %.0f down", c.scroll)
	}
	update(wInput{MouseX: -1, MouseY: -1})
	for u.focus.Cur != suRow(20, rowStyle) {
		update(keys(wkTab))
	}
	if r := c.styles[20].R; r.Y < at.Y || r.Y+r.H > at.Y+at.H {
		t.Errorf("Tab went to a list that doesn't show, at %v", r)
	}
	press(&c.two)
	for st.Players() > 9 {
		update(clickAt(c.count.less()))
	}
	if a, b := len(st.members(&c.seats, 1)), len(st.members(&c.seats, 2)); a+b != 9 || st.TeamCount != 2 {
		t.Errorf("%d and %d on two teams after taking away all but 9", a, b)
	}
	pickRow(t, &c.levels[0], 1, update)
	if !st.Spectate() || st.LevelOf(0) != uint8(ai.Easy) {
		t.Error("the player doesn't watch")
	}
	if press(&u.start); act != maStart {
		t.Errorf("Start: action %v", act)
	}
	if press(&u.back); act != maBack {
		t.Errorf("Back: action %v", act)
	}
}

// A player can be dragged to another team by what of their row does nothing else.
func TestDragPlayerToTeam(t *testing.T) {
	st, u := defaultSetup(), newSetupUI()
	st.SetSlot(2, SlotAI)
	update := func(in wInput) { u.update(&st, u.layout(&st, 1280, 800).seed, in) }
	update(wInput{})
	c := &u.teams
	from, to := c.rowR[2], c.cards[1].r
	if st.TeamCount != 3 || c.cards[1].team != 2 {
		t.Fatalf("%d teams", st.TeamCount)
	}
	update(wInput{MouseX: from.X + 8, MouseY: from.Y + 12, Pressed: true, Down: true})
	update(wInput{MouseX: to.X + 90, MouseY: to.Y + 8, Down: true})
	if st.Teams[2] != 3 || c.held != 3 {
		t.Errorf("on team %d while it is dragged", st.Teams[2])
	}
	if update(wInput{MouseX: to.X + 90, MouseY: to.Y + 8, Released: true}); st.Teams[2] != 2 {
		t.Errorf("on team %d after the drag", st.Teams[2])
	}
	from = c.rowR[0]
	update(wInput{MouseX: from.X + 8, MouseY: from.Y + 12, Pressed: true, Down: true})
	if update(wInput{MouseX: 5, MouseY: 5, Released: true}); st.Teams[0] != 1 {
		t.Error("dropped beside the cards, and on another team")
	}
}

// The same with the keyboard alone: Tab goes through everything that is there, once.
func TestSetupScreenKeyboard(t *testing.T) {
	st, u := defaultSetup(), newSetupUI()
	update := func(in wInput) menuAction { return u.update(&st, u.layout(&st, 1280, 800).seed, in) }
	goTo := func(f int) {
		t.Helper()
		for range suCount {
			if update(keys(wkTab)); u.focus.Cur == f {
				return
			}
		}
		t.Fatalf("Tab never gets to %d", f)
	}
	goTo(suPlanets)
	for range 5 {
		update(keys(wkRight))
	}
	goTo(suCard(1, cardAI))
	update(keys(wkEnter))
	goTo(suRow(2, rowStyle))
	update(keys(wkRight))
	goTo(suRow(2, rowRate))
	update(keys(wkLeft))
	goTo(suRow(2, rowMove))
	update(keys(wkEnter))
	if st.Planets != 7 || st.Players() != 3 || st.Styles != [MaxSlots]uint8{0, 0, 1} || st.Rates != [MaxSlots]int8{2: -1} || st.Teams != [MaxSlots]uint8{1, 2, 2} {
		t.Errorf("%d planets, %d players, styles %v, rates %v, teams %v", st.Planets, st.Players(), st.Styles, st.Rates, st.Teams)
	}
	seen := map[int]bool{}
	first := u.focus.Cur
	for {
		update(keys(wkTab))
		if seen[u.focus.Cur] || !u.has(&st, u.focus.Cur) {
			t.Fatalf("Tab went to %d", u.focus.Cur)
		}
		if seen[u.focus.Cur] = true; u.focus.Cur == first {
			break
		}
	}
	if len(seen) != len(u.order(&st)) {
		t.Errorf("Tab goes to %d of %d", len(seen), len(u.order(&st)))
	}
	update(keys(wkBackTab))
	update(keys(wkTab))
	if u.focus.Cur != first {
		t.Error("back and forth is somewhere else")
	}
	goTo(suStart)
	if act := update(keys(wkEnter)); act != maStart {
		t.Errorf("Enter on Start: action %v", act)
	}
}

// arrangements are ways to spread players over teams, empty ones too.
func arrangements() (out []GameSetup) {
	for _, players := range []int{8, 9, 20, MaxSlots} {
		st := defaultSetup()
		st.SetSlot(players-1, SlotAI)
		for teams := 1; teams <= players; teams += 1 + players/10 {
			for _, on := range []func(i int) int{
				func(i int) int { return i % teams }, func(i int) int { return min(i, teams-1) }, func(i int) int { return max(0, i-players+teams) }, func(int) int { return 0 }, func(int) int { return teams - 1 },
			} {
				s := st
				s.TeamCount = teams
				for i := range players {
					s.Teams[i] = uint8(on(i) + 1)
				}
				out = append(out, s)
			}
		}
	}
	return out
}

// Nothing overlaps and everything is on screen, open lists included, at every
// window size in Settings, however the players are spread, in the lobby too.
func TestSetupLayoutFits(t *testing.T) {
	for _, res := range append([]string{"1280x720"}, resolutions...) { // the first as a smaller window or screen
		w, h, ok := resolutionSize(res)
		if !ok {
			t.Fatalf("bad resolution %q", res)
		}
		for n, st := range append(arrangements(), defaultSetup()) {
			for _, lobby := range []*lobbyUI{nil, {}} {
				u := newSetupUI()
				u.systems = append(u.systems, u.systems...) // as if some were saved
				if u.lobby = lobby; lobby != nil {
					for i, k := range st.Slots {
						lobby.now.Slots[i].Kind = map[SlotKind]netplay.SlotKind{SlotAI: netplay.SlotAI, SlotEmpty: netplay.SlotClosed}[k]
					}
				}
				u.show(&st)
				l := u.layout(&st, int32(w), int32(h))
				rs := []wRect{l.seed, u.random.R, u.back.R, u.start.R, u.design.R, u.planets.R, l.orbits, u.teams.alone.R, u.teams.two.R, u.teams.add.R}
				c := &u.teams
				seen := func(r wRect) bool { // the rest has to be scrolled to
					return c.most == 0 || r.Y >= c.area.Y && r.Y+r.H <= c.area.Y+c.area.H
				}
				for _, d := range u.dropdowns() {
					if !u.has(&st, d.focus) || d.focus >= suRows && !seen(d.d.R) {
						continue
					}
					rs = append(rs, d.d.R)
					if b := d.d.ListRect(); b.Y < 0 || b.Y+b.H > float32(h) || b.X < 0 {
						t.Errorf("%s, %d: a list is at %+v", res, n, b)
					}
				}
				st.Starts = 2
				if b, m := u.land.R, l.orbits; u.has(&st, suLand) && (b.X < m.X || b.X+b.W > m.X+m.W || b.Y < m.Y || b.Y+b.H > m.Y+m.H/2) {
					t.Errorf("%s, %d: how the computers choose isn't in the map's corner: %+v, %+v", res, n, b, m)
				}
				st.Starts = 0
				for i := range MaxSlots {
					for f, b := range map[int]*Button{rowMove: &c.move[i], rowRemove: &c.remove[i]} {
						if u.has(&st, suRow(i, f)) && seen(b.R) {
							rs = append(rs, b.R)
						}
					}
				}
				for t := 1; t <= st.TeamCount; t++ {
					for f, b := range []*Button{&c.ai[t], &c.person[t], &c.drop[t]} {
						if u.has(&st, suCard(t, f)) && seen(b.R) {
							rs = append(rs, b.R)
						}
					}
				}
				apart := func(rs []wRect, in wRect) {
					t.Helper()
					for i, a := range rs {
						if a.X < in.X || a.X+a.W > in.X+in.W || a.Y < in.Y || a.Y+a.H > in.Y+in.H || a.H < 20 {
							t.Fatalf("%s, %d, lobby %v: %d %+v leaves %+v", res, n, lobby != nil, i, a, in)
						}
						for j, b := range rs[:i] {
							if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
								t.Fatalf("%s, %d, lobby %v: %d and %d overlap: %+v, %+v", res, n, lobby != nil, i, j, a, b)
							}
						}
					}
				}
				apart(rs, l.panel)
				var cards []wRect
				for _, k := range c.cards {
					cards = append(cards, k.r)
				}
				all := l.cards
				if c.most > 0 {
					all.H += c.most
				}
				apart(cards, all)
				if n < 8*5 && st.Players() <= 8 && c.most > 0 {
					t.Errorf("%s, %d: eight players scroll", res, n)
				}
				if l.panel.X < 0 || l.panel.Y+l.panel.H+50 > float32(h) { // the hint is below
					t.Errorf("%s: panel %+v off screen", res, l.panel)
				}
			}
		}
	}
}

// Whoever has no team gets one of their own, in a match saved before there were cards or
// with players missing.
func TestEverybodyGetsATeam(t *testing.T) {
	st := defaultSetup()
	st.SetSlot(3, SlotAI)
	st.Teams, st.TeamCount = [MaxSlots]uint8{0, 1, 1, 0, 5}, 0
	s := setupSeats(&st)
	if st.settle(&s); st.Teams != [MaxSlots]uint8{2, 1, 1, 3} || st.TeamCount != 3 {
		t.Errorf("teams %v of %d", st.Teams, st.TeamCount)
	}
}

// Every slot has its own team color.
func TestSlotColorsDiffer(t *testing.T) {
	if len(teamColors) < MaxSlots+1 {
		t.Fatalf("%d team colors for %d slots", len(teamColors)-1, MaxSlots)
	}
	for i := 1; i <= 8; i++ { // TestPlayerColorsTellApart has the others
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
