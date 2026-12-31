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
	if aiStyles[0].style != 0 || attackChoices[0].minutes != 0 {
		t.Error("where nobody chose, the match is not the one it was before there were styles")
	}
}

// The levels are Titans', in its order, and each stands for the computer player's own.
func TestLevelsAreTheAIs(t *testing.T) {
	want := []string{"Easy", "Normal", "Hard", "Relentless", "Absurd"}
	levels := []ai.Level{ai.Easy, ai.Normal, ai.Hard, ai.Relentless, ai.Absurd}
	if len(aiLevels) != int(ai.NumLevels) || len(levelOrder) != len(aiLevels) {
		t.Fatalf("%d choices, %d listed, for %d levels", len(aiLevels), len(levelOrder), ai.NumLevels)
	}
	for i, l := range levelOrder {
		if c := aiLevels[l]; c.name != want[i] || c.level != levels[i] {
			t.Errorf("line %d is %+v, want %s", i, c, want[i])
		}
	}
	if aiLevels[0].name != "Normal" || aiLevels[easyLevel].name != "Easy" {
		t.Error("the usual one or Easy is another")
	}
}

// A level changes nobody's income, and a rate changes only its own player's.
func TestRates(t *testing.T) {
	st := defaultSetup()
	st.SetSlot(2, SlotAI)
	for l := range aiLevels {
		if st.Levels[1] = uint8(l); st.Incomes() != nil {
			t.Errorf("%s makes %v", aiLevels[l].name, st.Incomes())
		}
	}
	st.Rates = [MaxSlots]int8{5, 0, lowRate, 7}
	if got := st.Incomes(); !slices.Equal(got, []float64{1.5, 1, 0}) {
		t.Errorf("incomes %v", got)
	}
	if rateText(0) != "1.0x" || rateText(highRate) != "5.0x" || rateText(-3) != "0.7x" {
		t.Error(rateText(0), rateText(highRate), rateText(-3))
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
	st.Styles, st.Attack, st.Rates = [MaxSlots]uint8{0, 2, 4, 0}, 3, [MaxSlots]int8{40, -10, 0, 3}
	b, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decodeMatch(b); err != nil || got.Styles != st.Styles || got.Attack != 3 || got.Rates != st.Rates {
		t.Error(got, err)
	}
	old, err := decodeMatch([]byte(`{"Seed":3,"Size":1,"Planets":2,"Metal":0,"Teams":[0,0,0,0],"Levels":[0,1,0,0]}`))
	if err != nil || old.Attack != 0 || old.Rates != [MaxSlots]int8{} || old.Styles != [MaxSlots]uint8{} {
		t.Error("an older match:", old, err)
	}
}

// Somebody new gets an easy opponent. Whoever has played gets their last one. Their own choice stays when the screen opens again.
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
		{"beat Easy", []savedMatch{match(easyLevel, true)}, easyLevel, false},
		{"lost to Normal", []savedMatch{match(0, false)}, 0, false},
		{"beat Hard", []savedMatch{match(2, true)}, 2, false},
		{"only watched and played with others", []savedMatch{watched, online}, easyLevel, false},
	} {
		if level, tip := nextOpponent(c.saved); level != c.level || (tip != "") != c.tip {
			t.Errorf("%s: %s, %q", c.name, aiLevels[level].name, tip)
		}
	}
}
