package galaxy

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Battle is everything a battle follows from, so that a saved match keeps it and
// needs no war to go on.
type Battle struct {
	War   string   `json:"war"` // which one
	Star  int      `json:"star"`
	Name  string   `json:"name"`
	Seed  uint64   `json:"seed"`
	World World    `json:"world"`
	AI    uint8    `json:"ai"` // an ai.Level
	Side  int8     `json:"side"`
	Foes  []Foe    `json:"foes"`
	Techs []string `json:"techs"`
	Bare  bool     `json:"bare,omitempty"` // no towers
}

// Key tells it from every other battle.
func (b Battle) Key() string {
	return fmt.Sprintf("%s/%d/%s", b.War, b.Star, strings.Join(b.Techs, " "))
}

// Has reports whether the player has that technology.
func (b Battle) Has(id string) bool { return slices.Contains(b.Techs, id) }

// Allies is how many fight beside the player.
func (b Battle) Allies() (n int) {
	for _, t := range b.Techs {
		if t == Ally {
			n++
		}
	}
	return n
}

// Players is how many there are: the player first, then the foes, then the allies.
func (b Battle) Players() int { return 1 + len(b.Foes) + b.Allies() }

// Teams are the players' teams, in that order.
func (b Battle) Teams() []uint8 {
	out := []uint8{1}
	for range b.Foes {
		out = append(out, 2)
	}
	for range b.Allies() {
		out = append(out, 1)
	}
	return out
}

// Check says whether there can be such a battle.
func (b Battle) Check() error {
	bad := errors.New("a battle that isn't in any war")
	if len(b.Foes) == 0 || len(b.Foes) > mostFoes || b.Allies() > 2 || int(b.AI) >= len(Levels) || b.Side < 0 || int(b.Side) >= len(Sides) {
		return bad
	}
	for _, f := range b.Foes {
		if f.Side < 0 || int(f.Side) >= len(Sides) || !(f.Income > 0 && f.Income <= 5) || f.Style > expander || !(f.Quiet >= 0 && f.Quiet <= 60) {
			return bad
		}
	}
	for _, id := range b.Techs {
		if _, ok := TechOf(id); !ok {
			return bad
		}
	}
	return b.World.Check()
}
