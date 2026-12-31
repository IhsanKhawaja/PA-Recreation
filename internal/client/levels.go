package client

import (
	"fmt"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
)

// How good the computer players are, and how much each player makes. The two have
// nothing to do with each other, as in Titans: a better computer plays better with the
// same metal and energy, and whoever wants to help or hinder somebody, themselves too,
// changes that player's rate.

// aiLevel is one choice.
type aiLevel struct {
	name  string
	says  string // what to expect
	level ai.Level
}

// aiLevels are the choices. The first is the usual one: a slot's level is an
// index into these, and 0 where nobody chose. Matches keep the index, so a new one
// goes last.
var aiLevels = []aiLevel{
	{"Normal", "reacts late, stops between units", ai.Normal},
	{"Easy", "builds slowly, stays on its planet", ai.Easy},
	{"Hard", "reacts late, hardly stops", ai.Hard},
	{"Relentless", "reacts sooner, never stops", ai.Relentless},
	{"Absurd", "reacts and spreads at once", ai.Absurd},
}

// text is l as the setup screen lists it.
func (l aiLevel) text() string { return l.name + ": " + l.says }

// Where these are in aiLevels.
const easyLevel = 1

// levelOrder is the order the lists show them in.
var levelOrder = []uint8{easyLevel, 0, 2, 3, 4}

// LevelOf is the ai.Level of a computer player in slot i.
func (st GameSetup) LevelOf(i int) uint8 { return uint8(aiLevels[st.Levels[i]].level) }

// PlayerLevels are the levels of the setup screen's players (sim.Config.Levels), in the
// order of their IDs. It counts the computer that the player watches, too.
func (st GameSetup) PlayerLevels() []uint8 {
	var out []uint8
	for i, k := range st.Slots {
		if k != SlotEmpty {
			out = append(out, st.LevelOf(i))
		}
	}
	return out
}

// Rates go from nothing to five times the usual, in tenths. A slot keeps how far its own
// is from the usual, so that 0 is where nobody chose.
const (
	lowRate  = -10
	highRate = 40
)

// rate is the rate r tenths from the usual.
func rate(r int8) float64 { return float64(10+int(r)) / 10 }

// rateText is that as the screens write it.
func rateText(r int8) string { return fmt.Sprintf("%.1fx", rate(r)) }

// IncomeOf is what slot i's player makes, times the usual.
func (st GameSetup) IncomeOf(i int) float64 { return rate(st.Rates[i]) }

// Incomes are how much the setup screen's players make, times the usual, in the
// order of their IDs; nil = the usual for all.
func (st GameSetup) Incomes() []float64 {
	var out []float64
	usual := true
	for i, k := range st.Slots {
		if k != SlotEmpty {
			out = append(out, st.IncomeOf(i))
			usual = usual && st.Rates[i] == 0
		}
	}
	if usual {
		return nil
	}
	return out
}
