package client

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestRuleValues(t *testing.T) {
	want := []struct {
		name   string
		bounty float64
		sudden bool
		sand   bool
	}{{"Normal", 0, false, false}, {"Bounty", 0.25, false, false}, {"Sudden death", 0, true, false}, {"Both", 0.25, true, false}, {"Sandbox", 0, false, true}, {"Alliances", 0, false, false}}
	if len(want) != len(matchRules) {
		t.Fatal(len(matchRules), "rules")
	}
	for i, w := range want {
		if b, s, x := (GameSetup{Rules: i}).RuleValues(); matchRules[i].name != w.name || x != w.sand || b != w.bounty || s != w.sudden {
			t.Errorf("%d: %q %v %v, want %v", i, matchRules[i].name, b, s, w)
		}
	}
	if st := defaultSetup(); st.Rules != 0 {
		t.Error("a rule is on from the start")
	}
}

// The rules are chosen like the rest of the left column, by mouse and by keys, and in the
// lobby too.
func TestRulesRow(t *testing.T) {
	for _, lobby := range []bool{false, true} {
		for _, size := range [][2]int32{{1280, 800}, {960, 600}, {1920, 1200}} {
			st, u := defaultSetup(), newSetupUI()
			if lobby {
				u.lobby = &lobbyUI{}
			}
			u.show(&st)
			step := func(in wInput) {
				u.layout(&st, size[0], size[1])
				u.update(&st, wRect{}, in)
			}
			l := u.layout(&st, size[0], size[1])
			if end := u.rules.R.Y + u.rules.R.H; end > u.back.R.Y-8 || l.rowH < 30 || u.attack.R.Y+u.attack.R.H >= u.rules.R.Y {
				t.Errorf("lobby %v, %v: the last row ends at %.0f, the buttons begin at %.0f, rows of %.0f", lobby, size, end, u.back.R.Y, l.rowH)
			}
			if size[0] == 1280 && l.orbits.H <= 60 {
				t.Errorf("lobby %v, %v: no room for the system's map: %.0f", lobby, size, l.orbits.H)
			}
			click := func(r wRect) { step(wInput{MouseX: r.X + 5, MouseY: r.Y + 5, Pressed: true, Down: true}) }
			click(u.rules.R)
			if !u.rules.Open {
				t.Fatal("a click doesn't open the list")
			}
			for i := range ruleNames(lobby) {
				if r := u.rules.ItemRect(i); r.H == 0 || r.Y < 0 || r.Y+r.H > float32(size[1]) {
					t.Errorf("%v: choice %d is off the screen: %v", size, i, r)
				}
			}
			click(u.rules.ItemRect(2))
			if st.Rules != 2 || u.rules.Open {
				t.Errorf("rules %d, open %v after a click on the third", st.Rules, u.rules.Open)
			}
			if step(wInput{Keys: []wKey{wkRight}}); st.Rules != 3 {
				t.Errorf("right goes to %d", st.Rules)
			}
			if at := u.order(&st); slices.Index(at, suRules) != slices.Index(at, suAttack)+1 {
				t.Error("Tab doesn't come to the rules after the first attack")
			}
		}
	}
}

// What is chosen goes to the other players and into saved matches. A match from before
// there were rules is a normal one, and so is each of the war.
func TestRulesTravel(t *testing.T) {
	for i := range matchRules {
		st := defaultSetup()
		st.Rules = i
		b, err := encodeMatch(st)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "Rules") != (i > 0) {
			t.Errorf("rule %d: %s", i, b)
		}
		got, err := decodeMatch(b)
		if err != nil || got.Rules != i || got.forMenu().Rules != i {
			t.Errorf("rule %d comes back as %d, %v", i, got.Rules, err)
		}
		if got, err = decodeMatch(movedToHost(b, 1)); err != nil || got.Rules != i {
			t.Errorf("another host has rule %d of %d, %v", got.Rules, i, err)
		}
		// The whole way through a file.
		r := &recording{about: savedMatch{Match: b, Slots: st.Slots, You: 1, Ticks: 1}}
		dir := t.TempDir()
		if err := r.save(dir, true); err != nil {
			t.Fatal(err)
		}
		files, _ := filepath.Glob(filepath.Join(dir, "*"+matchExt))
		saved, err := readMatch(files[0])
		if err != nil {
			t.Fatal(err)
		}
		if got, err := saved.about.setup(); err != nil || got.Rules != i {
			t.Errorf("a saved match has rule %d of %d, %v", got.Rules, i, err)
		}
	}
	for _, bad := range []string{`"Rules":-1`, `"Rules":6`} {
		if _, err := decodeMatch([]byte(`{"Seed":3,"Size":1,"Planets":2,` + bad + `}`)); err == nil {
			t.Error(bad, "is taken")
		}
	}
	if old, err := decodeMatch([]byte(`{"Seed":3,"Size":1,"Planets":2,"Metal":0}`)); err != nil || old.Rules != 0 {
		t.Error("an older match:", old.Rules, err)
	}
}

func TestRulesHint(t *testing.T) {
	st := defaultSetup()
	if s := st.rulesHint(2); !strings.Contains(s, "needs teams") {
		t.Errorf("sudden death between two: %q", s)
	}
	if s := st.rulesHint(3); !strings.Contains(s, "needs teams") {
		t.Errorf("both between two: %q", s)
	}
	st.SetSlot(3, SlotAI)
	st.Teams = [MaxSlots]uint8{1, 1, 2, 2}
	for i, m := range matchRules {
		if s := st.rulesHint(i); m.pacts && !strings.Contains(s, "need a free for all") || !m.pacts && s != m.says {
			t.Errorf("%s with teams: %q", m.name, s)
		}
	}
}

// Who earns a bounty is news for everybody, once for each, but not when the match is over.
func TestBountyNews(t *testing.T) {
	defer func() { playerKinds = nil }()
	all := [4]bool{true, true, true, true}
	with := func(tick uint64, b ...float64) protocol.Snapshot {
		s := teamSnap(t, tick, all)
		for i, v := range b {
			s.Players[i].Bounty = v
		}
		return s
	}
	news := func(a, b protocol.Snapshot, me protocol.PlayerID) string {
		return strings.Join(texts(new(alertTracker).note(a, b, me, nil)), "|")
	}
	for _, c := range []struct {
		a, b protocol.Snapshot
		me   protocol.PlayerID
		want string
	}{
		{with(1), with(2, 0.25), 1, "Bounty: you make 25% more"},
		{with(1), with(2, 0.25), 2, "Bounty: Player 1 makes 25% more"},
		{with(1, 0.25), with(2, 0.5, 0, 0.25), 1, "Bounty: you make 50% more|Bounty: Player 3 makes 25% more"},
		{with(1, 0.25), with(2, 0.25), 1, ""},
	} {
		if got := news(c.a, c.b, c.me); got != c.want {
			t.Errorf("player %d hears %q, want %q", c.me, got, c.want)
		}
	}
	over := with(2, 0.25)
	over.GameOver = true
	if got := news(with(1), over, 1); got != "" {
		t.Errorf("after the end: %q", got)
	}
	playerKinds = map[protocol.PlayerID]string{1: "Hard AI"}
	if got := news(with(1), with(2, 0.25), 1); got != "Bounty: Player 1 makes 25% more" {
		t.Errorf("watching a computer: %q", got)
	}
}

func TestBountyBesideTheName(t *testing.T) {
	s := teamSnap(t, 1, [4]bool{true, true, false, true})
	s.Players[0].Bounty, s.Players[2].Bounty, s.Players[3].Bounty = 0.25, 0.25, 0.75
	got := map[protocol.PlayerID]string{}
	for _, b := range playerBoxes(nil, &s, 1) {
		got[b.id] = b.note
	}
	for id, want := range map[protocol.PlayerID]string{1: "+25%", 2: "", 3: "out", 4: "+75%"} {
		if got[id] != want {
			t.Errorf("player %d has %q, want %q", id, got[id], want)
		}
	}
}

// fallen is teamSnap with who took whom along by sudden death.
func fallen(t *testing.T, tick uint64, alive [4]bool, fell map[int]protocol.PlayerID) protocol.Snapshot {
	s := teamSnap(t, tick, alive)
	for i, by := range fell {
		s.Players[i].Fell = by
	}
	return s
}

// A team that sudden death takes out is one line, not one for each.
func TestSuddenDeathNews(t *testing.T) {
	six := func(tick uint64, out bool) protocol.Snapshot {
		s := teamSnap(t, tick, [4]bool{true, true, true, true})
		for i := range 2 {
			p := protocol.PlayerState{ID: protocol.PlayerID(5 + i), Team: 3, Alive: !out}
			if out && i == 1 {
				p.Fell = 5
			}
			s.Players = append(s.Players, p)
		}
		learnTeams(&s)
		return s
	}
	got := texts(new(alertTracker).note(six(1, false), six(2, true), 1, nil))
	if strings.Join(got, "|") != "Out of the match: all of team 3" {
		t.Errorf("%q", got)
	}
}

// What the end says to each of them.
func TestSuddenDeathEnd(t *testing.T) {
	end := fallen(t, 1200, [4]bool{true, true, false, false}, map[int]protocol.PlayerID{3: 3})
	end.GameOver, end.Winner = true, 1
	for me, want := range map[protocol.PlayerID]gameOverBanner{
		1: {title: "VICTORY", sub: "Your team won: the enemy team lost a commander after 1:00"},
		3: {title: "DEFEAT", sub: "Sudden death: your commander was destroyed - team 1 wins after 1:00"},
		4: {title: "DEFEAT", sub: "Sudden death: your ally's commander was destroyed - team 1 wins after 1:00"},
	} {
		if b, ok := gameOverFor(end, me); !ok || b.title != want.title || b.sub != want.sub {
			t.Errorf("player %d: %q %q, want %q %q", me, b.title, b.sub, want.title, want.sub)
		}
	}
	// Out while two other teams fight on: nobody of theirs does.
	on := fallen(t, 1200, [4]bool{false, false, true, true}, map[int]protocol.PlayerID{1: 1})
	on.Players = append(on.Players, protocol.PlayerState{ID: 5, Team: 3, Alive: true})
	learnTeams(&on)
	for me, want := range map[protocol.PlayerID]string{
		1: "Sudden death: your commander was destroyed after 1:00",
		2: "Sudden death: your ally's commander was destroyed after 1:00",
	} {
		if b, ok := gameOverFor(on, me); !ok || b.title != "DEFEAT" || b.sub != want {
			t.Errorf("player %d: %q %q, want %q", me, b.title, b.sub, want)
		}
	}
	if _, ok := gameOverFor(on, 3); ok {
		t.Error("the match is over for those who play on")
	}
}
