// Package war is the war for one player: seven linked matches against the
// computer, and what the player has won so far. It is after Galactic War in
// Planetary Annihilation: Titans: one starts with little, and every world that
// is taken brings something to fight the next one with.
//
// This is plain data and the file it is kept in. internal/warmatch makes the
// matches, internal/client shows them.
package war

import (
	"errors"
	"slices"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
)

// Group is a kind of units and buildings that is won, or barred, as a whole.
type Group uint8

const (
	Vehicles Group = iota + 1
	Ships
	Aircraft
	Advanced
	Orbital
	Missiles
	Titans
)

// Groups are all of them, in the order they are won.
var Groups = []Group{Vehicles, Ships, Aircraft, Advanced, Orbital, Missiles, Titans}

func (g Group) String() string {
	return [...]string{"", "Vehicles", "Ships", "Aircraft", "Advanced factories", "Orbital units", "Missile silos", "Titans"}[g]
}

// What wins a match. The fall of every enemy commander always does.
type Goal uint8

const (
	Commanders Goal = iota // only that
	Hold                   // or the player is still there after Mission.Minutes
	Targets                // or nothing is left of the buildings that are marked
)

// AimTime is how many seconds a silo takes to launch at what it aims at when a
// countdown ends.
const AimTime = 15

// How a computer player plays (ai.Style; the same numbers).
const (
	Balanced uint8 = iota
	Rusher
	Builder
	Flyer
)

// Enemy is a computer player against the one at the screen.
type Enemy struct {
	Income float64 // times the usual, at the usual level
	Style  uint8
	Quiet  float64 // minutes before it attacks
	Easy   bool    // slow, with small attacks, as the Easy opponent of a single match. It has to have less than the usual income
	Barred []Group
}

// Mission is one match.
type Mission struct {
	ID      string // what the file keeps
	Title   string
	Place   string // the kind of world
	Story   string // what it is about, in a sentence
	Rule    string // what is different here
	Aim     string // what to do, in a few words
	Won     string // under VICTORY, when it wasn't the commander's fall
	Goal    Goal
	Minutes float64 // Hold: how long. Targets: when their countdown ends, 0 = there is none

	Seed    uint64
	World   planetspec.System
	Enemies []Enemy
	Landing bool     // the player chooses where to land
	Opens   []Group  // what winning it brings
	Picks   []string // and one of these upgrades; none after the last
}

// Upgrade is something that stays with the player for the rest of the war.
type Upgrade struct {
	ID, Name string
	Text     string // what it does
}

// Upgrades are all of them. What they do to the match is warmatch's.
var Upgrades = []Upgrade{
	{"hands", "Quick hands", "Your commander builds 50% faster."},
	{"vanguard", "Vanguard", "Every match begins with 8 Scrappers and a Rigger at your side."},
	{"barrels", "Long barrels", "Your towers reach 25% farther and have 50% more health."},
	{"treads", "Cheap treads", "Your vehicles cost 30% less metal."},
	{"drills", "Deep drills", "Your extractors bring 50% more metal."},
	{"ally", "Old friend", "A second commander, played by the computer, fights on your side."},
	{"armor", "Thick armor", "Your bots and vehicles have 30% more health."},
	{"wings", "Ace pilots", "Your aircraft do 35% more damage and fly 15% faster."},
	{"crash", "Crash program", "Your factories work 40% faster."},
	{"stores", "Full stores", "Every match begins with 10,000 metal."},
	{"yards", "Titan yards", "Your titans cost 40% less metal."},
	{"warheads", "Cheap warheads", "Your missiles cost half the metal."},
}

// UpgradeOf is the upgrade of that ID.
func UpgradeOf(id string) (Upgrade, bool) {
	i := slices.IndexFunc(Upgrades, func(u Upgrade) bool { return u.ID == id })
	if i < 0 {
		return Upgrade{}, false
	}
	return Upgrades[i], true
}

// Level is how strong the enemies are: chosen for the war, and changed between
// two matches as the player likes.
type Level struct {
	Name   string
	Text   string
	Income float64 // of the enemies, times their usual
	Quiet  float64 // the same for how long they wait
	Easy   bool    // and all of them are as slow as an Easy opponent
}

// Levels are the choices. Usual is the one a war starts with.
var Levels = []Level{
	{"Calm", "Enemies make a third less, and wait longer before they attack", 0.65, 1.5, true},
	{"Normal", "", 1, 1, false},
	{"Hard", "Enemies make half as much again, and attack sooner", 1.5, 0.6, false},
}

const Usual = 1

// Plan is everything a match of the war follows from, so a saved match keeps it.
type Plan struct {
	Mission int
	Picks   []string // the upgrades won before it, one for each match
	Level   int
}

// Check says whether there can be such a match.
func (p Plan) Check() error {
	bad := errors.New("a match that isn't in the war")
	if p.Mission < 0 || p.Mission >= len(Missions) || p.Level < 0 || p.Level >= len(Levels) || len(p.Picks) != p.Mission {
		return bad
	}
	for i, id := range p.Picks {
		if !slices.Contains(Missions[i].Picks, id) {
			return bad
		}
	}
	return nil
}

// Match is the mission.
func (p Plan) Match() *Mission { return &Missions[p.Mission] }

// Has reports whether the player has that upgrade.
func (p Plan) Has(id string) bool { return slices.Contains(p.Picks, id) }

// Open are the groups the player can build.
func (p Plan) Open() []Group {
	var out []Group
	for i := range min(p.Mission, len(Missions)) {
		out = append(out, Missions[i].Opens...)
	}
	return out
}

// Ally reports whether the player has a friend in this match.
func (p Plan) Ally() bool { return p.Has("ally") }

// Players is how many there are, the player first, then the enemies, then the ally.
func (p Plan) Players() int {
	n := 1 + len(p.Match().Enemies)
	if p.Ally() {
		n++
	}
	return n
}

// Teams are the players' teams, in that order: 1 is the player's, 2 the enemies'.
func (p Plan) Teams() []uint8 {
	out := []uint8{1}
	for range p.Match().Enemies {
		out = append(out, 2)
	}
	if p.Ally() {
		out = append(out, 1)
	}
	return out
}
