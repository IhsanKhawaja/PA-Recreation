package client

import (
	"fmt"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
)

// How good the computer players are. They all think alike; what sets them apart
// is how much metal and energy they make from the same buildings.

// aiLevel is one choice.
type aiLevel struct {
	name   string
	income float64 // times the usual
	quiet  int     // minutes before it first attacks, where the match doesn't say (styles.go)
}

// aiLevels are the choices. The first is the usual one: a slot's level is an
// index into these, and 0 where nobody chose.
var aiLevels = []aiLevel{
	{"Normal AI", 1, 0},
	{"Easy AI", 0.5, 10},
	{"Hard AI", 1.5, 0},
	{"Extreme AI", 2.2, 0},
	{"Casual AI", ai.CasualIncome, 6}, // last, so that saved matches keep theirs
}

// text is l as the setup screen lists it: with what sets it apart, since a computer that
// simply has more is taken for one that cheats.
func (l aiLevel) text() string {
	if l.income == 1 {
		return l.name
	}
	return fmt.Sprintf("%s (%gx income)", l.name, l.income)
}

// levelOrder is the order the lists show them in.
var levelOrder = []uint8{easyLevel, casualLevel, 0, 2, 3}

// incomes are the incomes of the players in the slots that filled says are
// taken, in the order of their IDs, or nil when all are the usual one. ai says
// which slots a computer has.
func (st GameSetup) incomes(filled, ai func(i int) bool) []float64 {
	var out []float64
	usual := true
	for i, l := range st.Levels {
		if !filled(i) {
			continue
		}
		in := 1.0
		if ai(i) {
			in = aiLevels[l].income
		}
		out = append(out, in)
		usual = usual && in == 1
	}
	if usual {
		return nil
	}
	return out
}

// Incomes are how much the setup screen's players make, times the usual, in the
// order of their IDs; nil = the usual for all.
func (st GameSetup) Incomes() []float64 {
	return st.incomes(func(i int) bool { return st.Slots[i] != SlotEmpty }, func(i int) bool { return i > 0 && st.Slots[i] == SlotAI })
}

// IncomeOf is the same for a computer player in slot i of a lobby.
func (st GameSetup) IncomeOf(i int) float64 { return aiLevels[st.Levels[i]].income }
