package galaxy

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

// State is how a war stands.
type State uint8

const (
	Going State = iota
	Won
	Lost
)

// War is one run.
type War struct {
	Seed    uint64    `json:"seed"`
	Began   time.Time `json:"began"`
	Size    int       `json:"size"`
	Level   int       `json:"level"`
	Side    int8      `json:"side"`              // the player's
	Again   bool      `json:"again,omitempty"`   // a lost battle can be fought again
	Loadout string    `json:"loadout"`           //
	Prizes  []string  `json:"prizes,omitempty"`  // the loadout each side's fall brings, by side, "" = none
	Stars   []Star    `json:"stars"`             //
	At      int       `json:"at"`                // the star the player is at
	Techs   []string  `json:"techs,omitempty"`   // in their places, in the order they came
	Banks   int       `json:"banks,omitempty"`   // places more than the loadout's
	Offer   []string  `json:"offer,omitempty"`   // to choose one of, before anything else
	State   State     `json:"state,omitempty"`   //
	Battles int       `json:"battles,omitempty"` // won
	Lost    int       `json:"lost,omitempty"`    //
	Ticks   uint64    `json:"ticks,omitempty"`   // of all battles together
	Gained  []string  `json:"gained,omitempty"`  // the loadouts this war has brought
}

// Plan is what the player chooses before a war.
type Plan struct {
	Seed    uint64
	Size    int
	Level   int
	Side    int8
	Again   bool
	Loadout string
}

// Begin makes the war of p. open are the loadouts the player has: the leaders carry
// others, as long as there are any.
func Begin(p Plan, open []string, now time.Time) *War {
	w := &War{Seed: p.Seed, Began: now.Truncate(time.Second).UTC(), Size: p.Size, Level: p.Level, Side: p.Side, Again: p.Again, Loadout: p.Loadout}
	w.Stars = chart(p.Seed, p.Size, p.Level, p.Side)
	g := rand.New(rand.NewPCG(p.Seed, 0x7072697A65)) // "prize"
	var prizes []string
	for _, l := range Loadouts {
		if !slices.Contains(open, l.ID) {
			prizes = append(prizes, l.ID)
		}
	}
	g.Shuffle(len(prizes), func(i, j int) { prizes[i], prizes[j] = prizes[j], prizes[i] })
	w.Prizes = make([]string, len(Sides))
	for i := range Sides {
		if int8(i) != p.Side && len(prizes) > 0 {
			w.Prizes[i], prizes = prizes[0], prizes[1:]
		}
	}
	return w
}

// loadout is what w began with.
func (w *War) loadout() Loadout {
	l, _ := LoadoutOf(w.Loadout)
	return l
}

// Places is how much technology the player can keep.
func (w *War) Places() int { return min(w.loadout().Places+w.Banks, MostPlaces) }

// All is every technology the player has, the loadout's first.
func (w *War) All() []string { return slices.Concat(w.loadout().Techs, w.Techs) }

// count is how many of id the player has.
func (w *War) count(id string) (n int) {
	for _, t := range w.All() {
		if t == id {
			n++
		}
	}
	return n
}

// Open reports whether the player can go to star i now: it is known, or next to one
// that is.
func (w *War) Open(i int) bool {
	if w.State != Going || len(w.Offer) > 0 || i < 0 || i >= len(w.Stars) || i == w.At {
		return false
	}
	return w.Near(i)
}

// Near reports whether the player knows star i, or one next to it: only then is it
// known what is there.
func (w *War) Near(i int) bool {
	return w.Stars[i].Seen || slices.ContainsFunc(w.Stars[i].Links, func(j int) bool { return w.Stars[j].Seen })
}

// Way is how to go to star i: the stars passed, i the last. All but the last are
// known ones. nil = there is no way.
func (w *War) Way(i int) []int {
	from := make([]int, len(w.Stars))
	for k := range from {
		from[k] = -1
	}
	from[w.At] = w.At
	for todo := []int{w.At}; len(todo) > 0 && from[i] < 0; todo = todo[1:] {
		for _, j := range w.Stars[todo[0]].Links {
			if from[j] < 0 && (j == i || w.Stars[j].Seen) {
				from[j] = todo[0]
				todo = append(todo, j)
			}
		}
	}
	if from[i] < 0 {
		return nil
	}
	var out []int
	for k := i; k != w.At; k = from[k] {
		out = append(out, k)
	}
	slices.Reverse(out)
	return out
}

// Go moves the player to star i, if nobody holds it, and finds what is there.
func (w *War) Go(i int) bool {
	if !w.Open(i) || w.Stars[i].Side != Nobody {
		return false
	}
	w.At = i
	w.find(i)
	return true
}

// find takes star i for the player's. The first time there is technology.
func (w *War) find(i int) {
	s := &w.Stars[i]
	if s.Seen {
		return
	}
	s.Seen, s.Side, s.Foes = true, Nobody, nil
	w.Offer = w.deal(i)
}

// offers is how many technologies there are to choose from.
const offers = 3

// deal is what star i has to offer. It follows from the war, the star and what the
// player has by then, so that going back to a saved war changes nothing.
func (w *War) deal(i int) (out []string) {
	g := rand.New(rand.NewPCG(w.Seed, 0x6465616C<<16|uint64(i))) // "deal"
	for range offers {
		sum := 0
		for _, t := range Techs {
			if w.useful(t) && !slices.Contains(out, t.ID) {
				sum += w.odds(t, i)
			}
		}
		if sum == 0 {
			break
		}
		at := g.IntN(sum)
		for _, t := range Techs {
			if !w.useful(t) || slices.Contains(out, t.ID) {
				continue
			}
			if at -= w.odds(t, i); at < 0 {
				out = append(out, t.ID)
				break
			}
		}
	}
	return out
}

// odds is how often t turns up at star i, after Titans: the basic factories near the
// start, the complete ones far out and more as long as there is none, and a place more
// above all when every place is taken.
func (w *War) odds(t Tech, i int) int {
	far := w.Stars[i].Far
	has := func(id string) bool { return w.count(id) > 0 }
	switch {
	case slices.Contains(complete, t.ID):
		n := 1 + 2*min(far, 6)
		if !slices.ContainsFunc(complete, has) {
			n *= 2
		}
		return n
	case slices.Contains(basic, t.ID):
		return max(2*t.Rarity-2*far, t.Rarity/2)
	case t.ID == Bank && len(w.Techs) >= w.Places():
		return 8 * t.Rarity
	}
	return t.Rarity
}

// useful reports whether the player could do something with t.
func (w *War) useful(t Tech) bool {
	has := func(id string) bool { return w.count(id) > 0 }
	switch {
	case t.ID == Bank:
		return w.Banks < t.Most && w.Places() < MostPlaces
	case w.count(t.ID) >= max(t.Most, 1):
		return false
	case t.Opens && slices.ContainsFunc(Techs, func(o Tech) bool { return o.Over == t.ID && has(o.ID) }):
		return false // it is part of one that is there
	case w.loadout().Bare && slices.Contains([]string{"barrels", "walls", "masonry", "towers"}, t.ID):
		return false
	}
	return len(t.Needs) == 0 || slices.ContainsFunc(t.Needs, has)
}

// Full reports whether taking id needs a place that isn't there.
func (w *War) Full(id string) bool {
	t, ok := TechOf(id)
	return ok && id != Bank && len(w.Techs) >= w.Places() && (t.Over == "" || !slices.Contains(w.Techs, t.Over))
}

// Take takes id from the offer. drop is the place of the technology to give up for it
// when there is no other, and isn't looked at otherwise.
func (w *War) Take(id string, drop int) bool {
	if !slices.Contains(w.Offer, id) {
		return false
	}
	t, _ := TechOf(id)
	switch {
	case id == Bank:
		w.Banks++
	case w.Full(id):
		if drop < 0 || drop >= len(w.Techs) {
			return false
		}
		w.Techs = append(slices.Delete(w.Techs, drop, drop+1), id)
	default:
		if i := slices.Index(w.Techs, t.Over); t.Over != "" && i >= 0 {
			w.Techs = slices.Delete(w.Techs, i, i+1)
		}
		w.Techs = append(w.Techs, id)
	}
	w.Offer = nil
	return true
}

// Leave leaves the offer.
func (w *War) Leave() { w.Offer = nil }

// Left are the sides that still hold something.
func (w *War) Left() (out []int8) {
	for i := range Sides {
		if slices.ContainsFunc(w.Stars, func(s Star) bool { return s.Side == int8(i) && s.Boss }) {
			out = append(out, int8(i))
		}
	}
	return out
}

// Leader is where side s has its leader, or -1.
func (w *War) Leader(s int8) int {
	return slices.IndexFunc(w.Stars, func(t Star) bool { return t.Side == s && t.Boss })
}

// End notes how battle b went. It reports whether that was a battle of this war that
// was still to be fought.
func (w *War) End(b Battle, won bool, ticks uint64) bool {
	if now, ok := w.Battle(b.Star); !ok || now.Key() != b.Key() {
		return false
	}
	w.Ticks += ticks
	if !won {
		if w.Lost++; !w.Again {
			w.State = Lost
		}
		return true
	}
	w.Battles++
	side, boss := w.Stars[b.Star].Side, w.Stars[b.Star].Boss
	w.At = b.Star
	w.find(b.Star)
	if !boss {
		return true
	}
	for i := range w.Stars { // the rest of them has nobody to follow
		if t := &w.Stars[i]; t.Side == side {
			t.Side, t.Foes = Nobody, nil
		}
	}
	if int(side) < len(w.Prizes) && w.Prizes[side] != "" {
		w.Gained = append(w.Gained, w.Prizes[side])
	}
	if len(w.Left()) == 0 {
		w.State, w.Offer = Won, nil
	}
	return true
}

// Battle is the one for star i, if there is one to be fought now.
func (w *War) Battle(i int) (Battle, bool) {
	if !w.Open(i) || w.Stars[i].Side == Nobody {
		return Battle{}, false
	}
	s := w.Stars[i]
	return Battle{
		War: fmt.Sprintf("%x-%d", w.Seed, w.Began.Unix()), Star: i, Name: s.Name,
		Seed: s.World.Home.Seed%1_000_000 + 1, World: s.World, AI: Levels[w.Level].AI,
		Side: w.Side, Foes: slices.Clone(s.Foes), Techs: w.All(), Bare: w.loadout().Bare,
	}, true
}
