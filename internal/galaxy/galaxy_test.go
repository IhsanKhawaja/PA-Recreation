package galaxy

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func plan(seed uint64, size, level int) Plan {
	return Plan{Seed: seed, Size: size, Level: level, Side: int8(seed % 4), Loadout: Loadouts[seed%uint64(len(Loadouts))].ID}
}

var day = time.Date(2027, 1, 1, 9, 30, 0, 0, time.UTC)

// Every galaxy hangs together, has a leader for each of the three sides, far from the
// start, and worlds that there can be.
func TestChart(t *testing.T) {
	for seed := range uint64(60) {
		size, level := int(seed)%len(Sizes), int(seed/5)%len(Levels)
		w := Begin(plan(seed, size, level), nil, day)
		if err := w.Check(); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if got := len(w.Left()); got != 3 || slices.Contains(w.Left(), w.Side) {
			t.Errorf("seed %d: the leaders are of %v, the player's side is %d", seed, w.Left(), w.Side)
		}
		names := map[string]bool{}
		for i, s := range w.Stars {
			if s.Far < 0 || s.X < 0 || s.X > 1 || s.Y < 0 || s.Y > Tall || names[s.Name] || len(s.Links) == 0 {
				t.Errorf("seed %d, star %d: %+v", seed, i, s)
			}
			names[s.Name] = true
			for _, j := range s.Links {
				if !slices.Contains(w.Stars[j].Links, i) {
					t.Errorf("seed %d: one can go from %d to %d and not back", seed, i, j)
				}
			}
			for j := range i {
				if o := w.Stars[j]; math.Hypot(s.X-o.X, s.Y-o.Y) < 0.3/math.Sqrt(float64(len(w.Stars)))*0.5 {
					t.Errorf("seed %d: stars %d and %d are on each other", seed, i, j)
				}
			}
			if s.Boss && (s.Far < 3 || s.Foes[0].Name == "") {
				t.Errorf("seed %d: a leader %d steps away, %+v", seed, s.Far, s.Foes)
			}
			if s.Far <= Levels[level].Free && s.Side != Nobody && !s.Boss {
				t.Errorf("seed %d: star %d beside the start is held", seed, i)
			}
			if len(s.Foes) > mostFoes {
				t.Errorf("seed %d: %d commanders at one star", seed, len(s.Foes))
			}
		}
		if !w.Stars[0].Seen || w.Stars[0].Side != Nobody || w.At != 0 {
			t.Errorf("seed %d: the start is %+v", seed, w.Stars[0])
		}
	}
}

// run plays a whole war by throwing dice, and wins every battle before the one that is to be
// lost. It looks at everything that has to hold on the way.
func run(t *testing.T, w *War, g *rand.Rand, lose int) {
	t.Helper()
	for step := 0; w.State == Going; step++ {
		if step > 2000 {
			t.Fatal("the war doesn't end")
		}
		if len(w.Techs) > w.Places() || w.Places() > MostPlaces {
			t.Fatalf("%d technologies in %d places", len(w.Techs), w.Places())
		}
		if len(w.Offer) > 0 {
			if len(w.Offer) != offers {
				t.Fatalf("only %v to choose from, with %v", w.Offer, w.All())
			}
			for i, id := range w.Offer {
				if tech, _ := TechOf(id); slices.Contains(w.Offer[:i], id) || !w.useful(tech) {
					t.Fatalf("%s in %v, with %v", id, w.Offer, w.All())
				}
			}
			if w.Open(w.Stars[w.At].Links[0]) {
				t.Fatal("one can go on without choosing")
			}
			if id := w.Offer[g.IntN(len(w.Offer))]; g.IntN(5) == 0 {
				w.Leave()
			} else if full := w.Full(id); full && w.Take(id, -1) || !w.Take(id, g.IntN(max(len(w.Techs), 1))) || w.count(id) == 0 && id != Bank {
				t.Fatalf("taking %s, full %v: %v", id, full, w.Techs)
			}
			continue
		}
		var ways []int
		for i := range w.Stars {
			if w.Open(i) && !w.Stars[i].Seen {
				ways = append(ways, i)
			}
		}
		if len(ways) == 0 {
			t.Fatal("there is nowhere to go")
		}
		i := ways[g.IntN(len(ways))]
		if way := w.Way(i); len(way) == 0 || way[len(way)-1] != i {
			t.Fatalf("no way to star %d: %v", i, way)
		}
		b, held := w.Battle(i)
		if held != (w.Stars[i].Side != Nobody) || held == w.Go(i) {
			t.Fatalf("star %d: held %v", i, held)
		}
		if !held {
			continue
		}
		if err := b.Check(); err != nil {
			t.Fatal(err)
		}
		won := w.Battles != lose
		if !w.End(b, won, 1000) || won && w.End(b, won, 1000) {
			t.Fatal("a battle counts not at all, or twice")
		}
	}
}

func TestRuns(t *testing.T) {
	for seed := range uint64(80) {
		g := rand.New(rand.NewPCG(seed, 1))
		p := plan(seed, int(seed)%len(Sizes), int(seed/5)%len(Levels))
		book := NewBook()
		w := Begin(p, book.Open, day)
		run(t, w, g, -1)
		if w.State != Won || len(w.Gained) != 3 || w.Battles < 3 || len(w.Left()) != 0 {
			t.Errorf("seed %d: %d battles, state %d, gained %v", seed, w.Battles, w.State, w.Gained)
		}
		w = Begin(p, book.Open, day)
		run(t, w, g, 2)
		if w.State != Lost || w.Battles != 2 || w.Lost != 1 {
			t.Errorf("seed %d: lost the third battle: %d won, state %d", seed, w.Battles, w.State)
		}
		if w.Open(w.Stars[w.At].Links[0]) {
			t.Errorf("seed %d: a lost war goes on", seed)
		}
	}
}

// With a leader the rest of a side goes too, and where a lost battle can be fought again
// it leaves everything as it was.
func TestLeaderFalls(t *testing.T) {
	p := plan(3, 1, 1)
	p.Again = true
	w := Begin(p, nil, day)
	side := w.Left()[0]
	boss := w.Leader(side)
	for i := range w.Stars { // next door
		w.Stars[i].Seen = w.Stars[i].Seen || i == w.Stars[boss].Links[0]
	}
	b, ok := w.Battle(boss)
	if !ok {
		t.Fatal("there is no battle for the leader")
	}
	if !w.End(b, false, 10) || w.State != Going || w.Lost != 1 || w.Stars[boss].Seen {
		t.Fatalf("after a loss: %+v", w.State)
	}
	if !w.End(b, true, 10) {
		t.Fatal("it can't be fought again")
	}
	for _, s := range w.Stars {
		if s.Side == side || s.Side == Nobody && len(s.Foes) > 0 {
			t.Errorf("%s is still held", s.Name)
		}
	}
	if len(w.Left()) != 2 || !slices.Equal(w.Gained, []string{w.Prizes[side]}) || len(w.Offer) != offers || w.At != boss {
		t.Errorf("left %v, gained %v, offer %v", w.Left(), w.Gained, w.Offer)
	}
}

// What is in the file is the war, to the last bit of every world.
func TestBookIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "galaxy.json")
	b, err := Load(path)
	if err != nil || !b.Has("armor") || len(b.Open) != 1 || b.War != nil {
		t.Fatalf("a new one: %+v, %v", b, err)
	}
	b.War = Begin(plan(9, 4, 2), b.Open, day)
	for range 3 {
		i := slices.IndexFunc(b.War.Stars, func(s Star) bool {
			return !s.Seen && s.Side == Nobody && b.War.Near(slices.IndexFunc(b.War.Stars, func(o Star) bool { return o.Name == s.Name }))
		})
		if i >= 0 && b.War.Go(i) {
			b.War.Take(b.War.Offer[0], 0)
		}
	}
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || !reflect.DeepEqual(b, c) {
		t.Fatalf("it comes back as another one: %v", err)
	}
	if info, _ := os.Stat(path); info.Size() > 300<<10 {
		t.Errorf("the file has %d bytes", info.Size())
	}
	// A file that can't be used is kept aside, and the loadouts stay.
	raw, _ := os.ReadFile(path)
	bad := strings.Replace(strings.Replace(string(raw), `"open":["armor"]`, `"open":["armor","wing","nothing"]`, 1), `"size":4`, `"size":3`, 1)
	if err := os.WriteFile(path, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err = Load(path)
	if err == nil || c.War != nil || !slices.Equal(c.Open, []string{"armor", "wing"}) {
		t.Errorf("from a broken file: %v, %v", c.Open, err)
	}
	if _, err := os.Stat(path + ".old"); err != nil {
		t.Error("the broken file is gone")
	}
}

// What a war brings is there for the next one.
func TestLoadoutsStay(t *testing.T) {
	b := NewBook()
	for n := range 4 {
		b.War = Begin(plan(uint64(20+n), 0, 1), b.Open, day)
		g := rand.New(rand.NewPCG(5, uint64(n)))
		for b.War.State == Going {
			if len(b.War.Offer) > 0 {
				b.War.Leave()
			}
			i := g.IntN(len(b.War.Stars))
			if f, ok := b.War.Battle(i); ok {
				b.End(f, true, 1)
			} else {
				b.War.Go(i)
			}
		}
	}
	if len(b.Open) != len(Loadouts) || b.Wars != 4 {
		t.Errorf("after four wars: %v, %d won", b.Open, b.Wars)
	}
}

// The tables say only things that are there.
func TestTables(t *testing.T) {
	for i, a := range Techs {
		if slices.ContainsFunc(Techs[:i], func(b Tech) bool { return b.ID == a.ID || b.Name == a.Name }) || a.Name == "" || a.Text == "" || a.Rarity <= 0 {
			t.Errorf("%+v", a)
		}
		for _, id := range append([]string{a.Over}, a.Needs...) {
			if _, ok := TechOf(id); !ok && id != "" {
				t.Errorf("%s names %q", a.ID, id)
			}
		}
	}
	for _, l := range Loadouts {
		for _, id := range l.Techs {
			if _, ok := TechOf(id); !ok {
				t.Errorf("%s has %q", l.ID, id)
			}
		}
		if l.Places < 1 || l.Places > MostPlaces {
			t.Errorf("%s has %d places", l.ID, l.Places)
		}
	}
}

// Some of a war's systems have asteroid belts, none of them near the start.
func TestBelts(t *testing.T) {
	with, all := 0, 0
	for seed := range uint64(20) {
		for i, s := range chart(seed, len(Sizes)-1, len(Levels)-1, 0) {
			if all++; s.World.Belt.Count == 0 {
				continue
			}
			with++
			if s.Far < 3 || s.World.Bodies() < 2 {
				t.Errorf("seed %d: star %d, %d steps out with %d planets, has a belt", seed, i, s.Far, s.World.Bodies())
			}
			if err := s.World.Check(); err != nil {
				t.Errorf("seed %d, star %d: %v", seed, i, err)
			}
		}
	}
	if with*20 < all || with*3 > all {
		t.Errorf("%d of %d systems have belts", with, all)
	}
}
