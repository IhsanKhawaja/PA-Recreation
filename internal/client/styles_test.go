package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/netplay"
)

// The names on the setup screen are the styles that the computer player knows.
func TestStylesAreTheAIs(t *testing.T) {
	want := map[string]ai.Style{"Balanced": ai.Balanced, "Rusher": ai.Rusher, "Builder": ai.Builder, "Flyer": ai.Flyer,
		"Turtle": ai.Turtle, "Artillery": ai.Artillery, "Swarm": ai.Swarm, "Orbital": ai.Orbiter, "Bomber strike": ai.Striker, "Tower creep": ai.Creeper, "Expander": ai.Expander}
	if len(aiStyles) != int(ai.NumStyles)+1 || aiStyles[ai.NumStyles].style != styleAny {
		t.Fatalf("%d choices for %d styles", len(aiStyles), ai.NumStyles)
	}
	for _, s := range aiStyles {
		if s.style != styleAny && uint8(want[s.name]) != s.style {
			t.Errorf("%s is style %d", s.name, s.style)
		}
	}
	if aiStyles[0].style != 0 || attackChoices[0].minutes != attackUsual || aiLevels[0].quiet != 0 {
		t.Error("where nobody chose, the match is not the one it was before there were styles")
	}
	if aiLevels[easyLevel].name != "Easy AI" || aiLevels[easyLevel].quiet == 0 {
		t.Errorf("easy: %+v", aiLevels[easyLevel])
	}
	if c := aiLevels[casualLevel]; c.name != "Casual AI" || c.income != ai.CasualIncome || c.quiet <= 0 || c.quiet >= aiLevels[easyLevel].quiet {
		t.Errorf("casual: %+v", c)
	}
}

// Random is every style in turn for the seeds, the same one again for the same seed and
// slot, and not the same for all the slots of a match.
func TestRandomStyle(t *testing.T) {
	st := defaultSetup()
	st.SetSlot(3, SlotAI)
	any := uint8(slices.IndexFunc(aiStyles, func(s aiStyle) bool { return s.style == styleAny }))
	st.Styles = [MaxSlots]uint8{0, any, any, any}
	seen, mixed := map[uint8]int{}, 0
	for st.Seed = range uint64(400) {
		got := st.PlayerStyles()
		if got == nil { // all balanced
			got = make([]uint8, 4)
		}
		if again := st.PlayerStyles(); again != nil && !slices.Equal(got, again) {
			t.Fatal("not the same twice")
		}
		for _, s := range got[1:] {
			seen[s]++
		}
		if got[1] != got[2] || got[2] != got[3] {
			mixed++
		}
	}
	for s := range uint8(ai.NumStyles) {
		if n := 1200 / int(ai.NumStyles); seen[s] < n*2/3 || seen[s] > n*4/3 {
			t.Errorf("style %d came up %d times of 1200", s, seen[s])
		}
	}
	if mixed < 300 {
		t.Errorf("only %d of 400 matches have different computers", mixed)
	}
}

// What the setup says about styles and attacks goes to the other players and into
// saved matches, and a match from before there was any still opens.
func TestStylesTravel(t *testing.T) {
	st := defaultSetup()
	st.Styles, st.Attack = [MaxSlots]uint8{0, 2, 4, 0}, 3
	b, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decodeMatch(b); err != nil || got.Styles != st.Styles || got.Attack != 3 {
		t.Error(got, err)
	}
	old, err := decodeMatch([]byte(`{"Seed":3,"Size":1,"Planets":2,"Metal":0,"Teams":[0,0,0,0],"Levels":[0,1,0,0]}`))
	if err != nil || old.Attack != 0 || old.Styles != [MaxSlots]uint8{} {
		t.Error("an older match:", old, err)
	}
}

// Somebody new gets an easy opponent. Whoever has played gets their last one, or the next
// level after beating Easy or Casual. Their own choice stays when the screen opens again.
func TestSetupSuggestsAnOpponent(t *testing.T) {
	a := &App{cfg: Config{SettingsPath: t.TempDir() + "/settings.json"}}
	a.menu.setup = defaultSetup()
	if a.greet(); a.menu.tip == "" || a.menu.setup.Levels[1] != easyLevel {
		t.Fatal("no suggestion")
	}
	a.menu.setup.Levels[1] = 2
	if a.greet(); a.menu.setup.Levels[1] != 2 {
		t.Error("their own choice is gone when the screen opens again")
	}

	match := func(level uint8, won bool) savedMatch {
		st := defaultSetup()
		st.Levels[1] = level
		b, err := encodeMatch(st)
		if err != nil {
			t.Fatal(err)
		}
		return savedMatch{Match: b, Slots: st.Slots, Won: won, Over: true}
	}
	watched, online := match(3, true), match(3, true)
	watched.Slots[0], online.Players = SlotAI, []netplay.Player{{}}
	for _, c := range []struct {
		name  string
		saved []savedMatch
		level uint8
		tip   bool
	}{
		{"lost to Easy", []savedMatch{match(easyLevel, false), match(0, true)}, easyLevel, false},
		{"beat Easy", []savedMatch{match(easyLevel, true)}, casualLevel, true},
		{"beat Casual", []savedMatch{match(casualLevel, true), match(easyLevel, true)}, 0, true},
		{"lost to Normal", []savedMatch{match(0, false)}, 0, false},
		{"beat Hard", []savedMatch{match(2, true)}, 2, false},
		{"only watched and played with others", []savedMatch{watched, online}, easyLevel, false},
	} {
		if level, tip := nextOpponent(c.saved); level != c.level || (tip != "") != c.tip {
			t.Errorf("%s: %s, %q", c.name, aiLevels[level].name, tip)
		}
	}
}
