package client

// How the computer players play (levels.go says how good they are), and when
// they may first attack. A slot's style is an index into aiStyles, the match's
// Attack one into attackChoices; 0 where nobody chose. Matches saved before there
// were either have neither, and are the ones of 0.

// aiStyle is one choice.
type aiStyle struct {
	name  string
	says  string // what to expect
	style uint8  // an ai.Style; styleAny = one of the others, by the seed
}

const styleAny = 255

var aiStyles = []aiStyle{
	{"Balanced", "A bit of everything", 0},
	{"Rusher", "Small groups, early and often", 1},
	{"Builder", "Digs in, then comes with a big army", 2},
	{"Flyer", "Bombers from an early airfield", 3},
	{"Turtle", "A fortress, then big guns and an army", 4},
	{"Artillery", "Guns that creep closer and closer", 5},
	{"Swarm", "Floods of cheap units", 6},
	{"Orbital", "Laser satellites at your commander", 7},
	{"Bomber strike", "Saves up bombers for one blow", 8},
	{"Tower creep", "Laser towers, step by step", 9},
	{"Expander", "Metal first, fights late", 10},
	{"Random", "One of these, you find out which", styleAny},
}

// attackChoice is one choice of when the computers may first attack.
type attackChoice struct {
	name    string
	minutes int // attackUsual = what the computer's level says
}

const attackUsual = -1

var attackChoices = []attackChoice{
	{"Usual (Easy 10 min, Casual 6)", attackUsual},
	{"Right away", 0},
	{"After 5 minutes", 5},
	{"After 10 minutes", 10},
	{"After 15 minutes", 15},
}

const ticksPerMinute = 1200

// StyleOf is the ai.Style of a computer player in slot i.
func (st GameSetup) StyleOf(i int) uint8 {
	s := aiStyles[st.Styles[i]].style
	if s != styleAny {
		return s
	}
	h := st.Seed*31 + uint64(i) + 1 // spread out: seeds next to each other are no pattern
	h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
	h = (h ^ h>>27) * 0x94d049bb133111eb
	return aiStyles[(h^h>>31)%uint64(len(aiStyles)-1)].style
}

// FirstAttackOf is the tick before which a computer player in slot i doesn't attack.
func (st GameSetup) FirstAttackOf(i int) uint64 {
	m := attackChoices[st.Attack].minutes
	if m == attackUsual {
		m = aiLevels[st.Levels[i]].quiet
	}
	return uint64(m) * ticksPerMinute
}

// ofComputers is what of says about each of the setup screen's players, in the order
// of their IDs: 0 for a person and for the computer the player watches, and nil when
// it is 0 for all.
func ofComputers[T uint8 | uint64](st GameSetup, of func(i int) T) []T {
	var out []T
	some := false
	for i, k := range st.Slots {
		if k == SlotEmpty {
			continue
		}
		var v T
		if i > 0 && k == SlotAI {
			v = of(i)
		}
		out = append(out, v)
		some = some || v != 0
	}
	if !some {
		return nil
	}
	return out
}

// PlayerStyles are the styles of the setup screen's players (sim.Config.Styles).
func (st GameSetup) PlayerStyles() []uint8 { return ofComputers(st, st.StyleOf) }

// FirstAttacks are the ticks before which they don't attack (sim.Config.FirstAttacks).
func (st GameSetup) FirstAttacks() []uint64 { return ofComputers(st, st.FirstAttackOf) }

// Where these are in aiLevels.
const (
	easyLevel   = 1
	casualLevel = 4
)

// greet sets the opponent the first time the setup screen opens: an easy one for somebody
// who has no match on this computer yet, and otherwise the one of their last match, or the
// next level if they beat Easy or Casual.
func (a *App) greet() {
	if a.menu.greeted || a.cfg.SettingsPath == "" {
		return
	}
	a.menu.greeted = true
	a.menu.setup.Levels[1], a.menu.tip = nextOpponent(savedMatches(a.matchesDir()))
	a.menu.tipLevel = a.menu.setup.Levels[1]
}

// nextOpponent is the level to suggest after these matches, the newest first, and what to
// say about it.
func nextOpponent(played []savedMatch) (level uint8, tip string) {
	for _, m := range played {
		if len(m.Players) > 0 || m.Slots[0] != SlotYou || m.Slots[1] != SlotAI {
			continue
		}
		st, err := decodeMatch(m.Match)
		if err != nil || st.War != nil {
			continue
		}
		switch level = st.Levels[1]; {
		case m.Won && level == easyLevel:
			return casualLevel, "You beat Easy. Casual makes half as much again, and attacks after six minutes."
		case m.Won && level == casualLevel:
			return 0, "You beat Casual. Normal makes as much as you do, and attacks when it is ready."
		}
		return level, ""
	}
	if len(played) > 0 {
		return easyLevel, ""
	}
	return easyLevel, "Your first match? Easy waits ten minutes before it attacks, and comes in small groups."
}
